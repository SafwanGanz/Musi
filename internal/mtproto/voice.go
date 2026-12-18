package mtproto

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotd/td/constant"
	"github.com/gotd/td/telegram/peers"
	"github.com/gotd/td/tg"
)

var ErrNoActiveGroupCall = errors.New("no active group video chat")

func (u *Userbot) ActiveCall(ctx context.Context, chatID int64) (bool, error) {
	api, manager, err := u.waitClient(ctx)
	if err != nil {
		return false, err
	}
	_, err = u.resolveActiveCall(ctx, api, manager, chatID)
	if errors.Is(err, ErrNoActiveGroupCall) {
		return false, nil
	}
	return err == nil, err
}

func (u *Userbot) JoinAndPlay(ctx context.Context, chatID int64, path string) error {
	if u.Voice == nil {
		return fmt.Errorf("group-call media engine is unavailable")
	}
	api, manager, err := u.waitClient(ctx)
	if err != nil {
		return err
	}

	u.callMu.Lock()
	defer u.callMu.Unlock()

	call, err := u.resolveActiveCall(ctx, api, manager, chatID)
	if err != nil {
		return err
	}
	u.mu.RLock()
	current := u.calls[chatID]
	u.mu.RUnlock()
	if current != nil && current.ID == call.ID && current.AccessHash == call.AccessHash {
		if err := u.Voice.PlayFile(chatID, path); err != nil {
			return err
		}
		return u.Voice.MonitorAudio(chatID, path)
	}
	if current != nil {
		if err := u.leaveCall(ctx, api, chatID, current); err != nil {
			return fmt.Errorf("leave previous group call: %w", err)
		}
	}

	localParams, err := u.Voice.CreateCall(chatID)
	if err != nil {
		return err
	}
	if err := u.Voice.PlayFile(chatID, path); err != nil {
		return errors.Join(err, u.Voice.Stop(chatID))
	}
	updates, err := api.PhoneJoinGroupCall(ctx, &tg.PhoneJoinGroupCallRequest{
		Call:         call,
		JoinAs:       &tg.InputPeerSelf{},
		Params:       tg.DataJSON{Data: localParams},
		Muted:        false,
		VideoStopped: true,
	})
	if err != nil {
		return errors.Join(fmt.Errorf("join group video chat: %w", err), u.Voice.Stop(chatID))
	}
	remoteParams, err := groupCallConnectionParams(updates)
	if err != nil {
		_, leaveErr := api.PhoneLeaveGroupCall(ctx, &tg.PhoneLeaveGroupCallRequest{Call: call})
		return errors.Join(err, u.Voice.Stop(chatID), leaveErr)
	}
	if err := u.Voice.Connect(chatID, remoteParams); err != nil {
		return errors.Join(err, u.cleanupFailedJoin(ctx, api, chatID, call))
	}
	u.mu.Lock()
	u.calls[chatID] = call
	u.mu.Unlock()
	return u.Voice.MonitorAudio(chatID, path)
}

func (u *Userbot) PlayFile(chatID int64, path string) error {
	if u.Voice == nil {
		return fmt.Errorf("group-call media engine is unavailable")
	}
	u.mu.RLock()
	call := u.calls[chatID]
	u.mu.RUnlock()
	if call == nil {
		return fmt.Errorf("user account is not connected to a group video chat")
	}
	if err := u.Voice.PlayFile(chatID, path); err != nil {
		return err
	}
	return u.Voice.MonitorAudio(chatID, path)
}

func (u *Userbot) Pause(chatID int64) error {
	if u.Voice == nil {
		return fmt.Errorf("group-call media engine is unavailable")
	}
	return u.Voice.Pause(chatID)
}

func (u *Userbot) Resume(chatID int64) error {
	if u.Voice == nil {
		return fmt.Errorf("group-call media engine is unavailable")
	}
	return u.Voice.Resume(chatID)
}

func (u *Userbot) Leave(ctx context.Context, chatID int64) error {
	u.callMu.Lock()
	defer u.callMu.Unlock()

	api, _, err := u.waitClient(ctx)
	if err != nil {
		return err
	}
	u.mu.RLock()
	call := u.calls[chatID]
	u.mu.RUnlock()
	if call == nil {
		return nil
	}
	return u.leaveCall(ctx, api, chatID, call)
}

func (u *Userbot) LeaveAll(ctx context.Context) error {
	u.callMu.Lock()
	defer u.callMu.Unlock()

	api, _, err := u.waitClient(ctx)
	if err != nil {
		return err
	}
	u.mu.RLock()
	calls := make(map[int64]*tg.InputGroupCall, len(u.calls))
	for chatID, call := range u.calls {
		calls[chatID] = call
	}
	u.mu.RUnlock()
	var result error
	for chatID, call := range calls {
		result = errors.Join(result, u.leaveCall(ctx, api, chatID, call))
	}
	return result
}

func (u *Userbot) resolveActiveCall(ctx context.Context, api *tg.Client, manager *peers.Manager, chatID int64) (*tg.InputGroupCall, error) {
	peer, err := manager.ResolveTDLibID(ctx, constant.TDLibPeerID(chatID))
	if err != nil {
		return nil, fmt.Errorf("resolve group for MTProto user: %w", err)
	}
	var ref tg.InputGroupCallClass
	switch p := peer.(type) {
	case peers.Chat:
		full, err := p.FullRaw(ctx)
		if err != nil {
			return nil, fmt.Errorf("get group details: %w", err)
		}
		ref = full.Call
	case peers.Channel:
		if p.IsBroadcast() {
			return nil, fmt.Errorf("playback requires a group or supergroup, not a broadcast channel")
		}
		full, err := p.FullRaw(ctx)
		if err != nil {
			return nil, fmt.Errorf("get supergroup details: %w", err)
		}
		ref = full.Call
	default:
		return nil, fmt.Errorf("group video chats are not supported for peer type %T", peer)
	}
	call, ok := ref.(*tg.InputGroupCall)
	if !ok {
		return nil, ErrNoActiveGroupCall
	}
	info, err := api.PhoneGetGroupCall(ctx, &tg.PhoneGetGroupCallRequest{Call: call, Limit: 1})
	if err != nil {
		return nil, fmt.Errorf("check group video chat status: %w", err)
	}
	group, ok := info.Call.(*tg.GroupCall)
	if !ok || (group.ScheduleDate != 0 && len(info.Participants) == 0) {
		return nil, ErrNoActiveGroupCall
	}
	return call, nil
}

func (u *Userbot) waitClient(ctx context.Context) (*tg.Client, *peers.Manager, error) {
	if u.ready == nil {
		return nil, nil, fmt.Errorf("MTProto userbot was not initialized")
	}
	select {
	case <-u.ready:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	u.mu.RLock()
	defer u.mu.RUnlock()
	if u.api == nil || u.peers == nil {
		return nil, nil, fmt.Errorf("MTProto userbot is not connected")
	}
	return u.api, u.peers, nil
}

func (u *Userbot) leaveCall(ctx context.Context, api *tg.Client, chatID int64, call *tg.InputGroupCall) error {
	var stopErr error
	if u.Voice != nil {
		stopErr = u.Voice.Stop(chatID)
	}
	_, leaveErr := api.PhoneLeaveGroupCall(ctx, &tg.PhoneLeaveGroupCallRequest{Call: call})
	if leaveErr == nil {
		u.mu.Lock()
		delete(u.calls, chatID)
		u.mu.Unlock()
	}
	return errors.Join(stopErr, leaveErr)
}

func (u *Userbot) cleanupFailedJoin(ctx context.Context, api *tg.Client, chatID int64, call *tg.InputGroupCall) error {
	var stopErr error
	if u.Voice != nil {
		stopErr = u.Voice.Stop(chatID)
	}
	_, leaveErr := api.PhoneLeaveGroupCall(ctx, &tg.PhoneLeaveGroupCallRequest{Call: call})
	return errors.Join(stopErr, leaveErr)
}

func groupCallConnectionParams(updates tg.UpdatesClass) (string, error) {
	var values []tg.UpdateClass
	switch result := updates.(type) {
	case *tg.Updates:
		values = result.Updates
	case *tg.UpdatesCombined:
		values = result.Updates
	case *tg.UpdateShort:
		values = []tg.UpdateClass{result.Update}
	default:
		return "", fmt.Errorf("unexpected group-call join response %T", updates)
	}
	for _, update := range values {
		if connection, ok := update.(*tg.UpdateGroupCallConnection); ok && !connection.Presentation {
			if strings.TrimSpace(connection.Params.Data) != "" {
				return connection.Params.Data, nil
			}
		}
	}
	return "", fmt.Errorf("Telegram returned no group-call connection parameters")
}
