package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/SafwanGanz/Musi/internal/core"
)

type Engine interface {
	PrepareTrack(context.Context, int64, string) (core.Track, error)
	EnqueueTrack(int64, core.Track, bool) bool
	Snapshot(int64) core.State
	Skip(int64) core.State
	Stop(int64, bool) core.State
	Pause(int64, bool) core.State
}

type VoiceChat interface {
	ActiveCall(context.Context, int64) (bool, error)
	JoinAndPlay(context.Context, int64, string) error
	PlayFile(int64, string) error
	Pause(int64) error
	Resume(int64) error
	Leave(context.Context, int64) error
}

type Bot struct {
	Token  string
	Engine Engine
	Voice  VoiceChat
	Owners map[int64]struct{}
	Client *http.Client
	offset int64
}

func New(token string, engine Engine, voice VoiceChat, owners map[int64]struct{}) *Bot {
	return &Bot{Token: token, Engine: engine, Voice: voice, Owners: owners,
		Client: &http.Client{Timeout: 35 * time.Second}}
}

type update struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		MessageID int64 `json:"message_id"`
		Chat      struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
		} `json:"chat"`
		From *struct {
			ID int64 `json:"id"`
		} `json:"from"`
		Text string `json:"text"`
	} `json:"message"`
	Callback *struct {
		ID   string `json:"id"`
		From struct {
			ID int64 `json:"id"`
		} `json:"from"`
		Data    string `json:"data"`
		Message *struct {
			Chat struct {
				ID int64 `json:"id"`
			} `json:"chat"`
		} `json:"message"`
	} `json:"callback_query"`
}

func (b *Bot) Run(ctx context.Context) error {
	if b.Token == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	for ctx.Err() == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates", b.Token)+
				fmt.Sprintf("?timeout=30&offset=%d", b.offset), nil)
		if err != nil {
			return err
		}
		resp, err := b.Client.Do(req)
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
			}
			continue
		}
		var envelope struct {
			OK     bool     `json:"ok"`
			Result []update `json:"result"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
		resp.Body.Close()
		if decodeErr != nil {
			continue
		}
		if !envelope.OK {
			continue
		}
		for _, item := range envelope.Result {
			if item.UpdateID >= b.offset {
				b.offset = item.UpdateID + 1
			}
			b.handle(ctx, item)
		}
	}
	return nil
}

func (b *Bot) handle(ctx context.Context, item update) {
	if item.Callback != nil {
		b.answerCallback(ctx, item.Callback.ID)
		chatID := int64(0)
		if item.Callback.Message != nil {
			chatID = item.Callback.Message.Chat.ID
		}
		switch item.Callback.Data {
		case "pause":
			b.setPaused(ctx, chatID, true)
		case "resume":
			b.setPaused(ctx, chatID, false)
		case "skip":
			b.skip(ctx, chatID)
		case "stop":
			b.stop(ctx, chatID, false)
		}
		return
	}
	if item.Message == nil {
		return
	}
	chatID := item.Message.Chat.ID
	userID := int64(0)
	if item.Message.From != nil {
		userID = item.Message.From.ID
	}
	fields := strings.Fields(item.Message.Text)
	if len(fields) == 0 {
		return
	}
	command := strings.ToLower(strings.Trim(fields[0], "@"))
	if i := strings.IndexByte(command, '@'); i >= 0 {
		command = command[:i]
	}
	query := strings.TrimSpace(strings.TrimPrefix(item.Message.Text, fields[0]))
	switch command {
	case "/start", "/help":
		b.sendMessage(ctx, chatID, "Musi is ready. Use /play <query>, /pause, /resume, /skip, /stop, /end, /join, or /leave.")
	case "/ping":
		b.sendMessage(ctx, chatID, "Pong")
	case "/stats":
		state := b.Engine.Snapshot(chatID)
		b.sendMessage(ctx, chatID, fmt.Sprintf("Active: %t | Queue: %d | Paused: %t", state.Active, len(state.Queue), state.Paused))
	case "/np":
		_ = b.SendNowPlaying(ctx, chatID)
	case "/play", "/playnow":
		if !b.authorized(userID) {
			b.sendMessage(ctx, chatID, "You do not have permission to control playback.")
			return
		}
		if query == "" {
			b.sendMessage(ctx, chatID, "Usage: /play <track name or URL>")
			return
		}
		if b.Voice == nil {
			b.sendReply(ctx, chatID, item.Message.MessageID, "Voice chat playback is not configured.")
			return
		}
		active, err := b.Voice.ActiveCall(ctx, chatID)
		if err != nil {
			slog.Error("check active group video chat", "error", err)
			b.sendReply(ctx, chatID, item.Message.MessageID, "I couldn't check the group's video chat. Please try again.")
			return
		}
		if !active {
			b.sendReply(ctx, chatID, item.Message.MessageID, "Please start a group video chat first, then send /play again.")
			return
		}
		track, err := b.Engine.PrepareTrack(ctx, userID, query)
		if err != nil {
			slog.Error("playback command failed", "command", command, "error", err)
			b.sendReply(ctx, chatID, item.Message.MessageID, "Error: "+err.Error())
			return
		}
		state := b.Engine.Snapshot(chatID)
		startsNow := state.NowPlaying == nil || command == "/playnow"
		if startsNow {
			if err := b.Voice.JoinAndPlay(ctx, chatID, track.AudioURL); err != nil {
				slog.Error("join group video chat and start playback", "error", err)
				b.sendReply(ctx, chatID, item.Message.MessageID, "Could not join and play in the video chat: "+err.Error())
				return
			}
		}
		b.Engine.EnqueueTrack(chatID, track, command == "/playnow")
		if startsNow {
			b.sendMessage(ctx, chatID, "Now playing: "+track.Title)
		} else {
			b.sendMessage(ctx, chatID, "Queued: "+track.Title)
		}
		_ = b.SendNowPlaying(ctx, chatID)
	case "/pause":
		b.setPaused(ctx, chatID, true)
	case "/resume":
		b.setPaused(ctx, chatID, false)
	case "/skip":
		b.skip(ctx, chatID)
	case "/stop", "/end":
		b.stop(ctx, chatID, command == "/end")
	case "/join":
		b.sendMessage(ctx, chatID, "Use /play <track name or URL> to join the active video chat and start playback.")
	case "/leave":
		if b.Voice == nil {
			b.sendMessage(ctx, chatID, "Voice chat playback is not configured.")
			return
		}
		if err := b.Voice.Leave(ctx, chatID); err != nil {
			slog.Error("leave group video chat", "error", err)
			b.sendMessage(ctx, chatID, "Could not leave the video chat: "+err.Error())
			return
		}
		b.sendMessage(ctx, chatID, "Left the video chat.")
	}
}

func (b *Bot) setPaused(ctx context.Context, chatID int64, paused bool) {
	state := b.Engine.Snapshot(chatID)
	if state.NowPlaying == nil {
		b.sendMessage(ctx, chatID, "Nothing is playing.")
		return
	}
	b.Engine.Pause(chatID, paused)
	if b.Voice == nil {
		b.Engine.Pause(chatID, !paused)
		b.sendMessage(ctx, chatID, "Voice chat playback is not configured.")
		return
	}
	var err error
	if paused {
		err = b.Voice.Pause(chatID)
	} else {
		err = b.Voice.Resume(chatID)
	}
	if err != nil {
		b.Engine.Pause(chatID, !paused)
		slog.Error("update group-call playback state", "paused", paused, "error", err)
		b.sendMessage(ctx, chatID, "Could not update playback: "+err.Error())
		return
	}
	_ = b.SendNowPlaying(ctx, chatID)
}

func (b *Bot) skip(ctx context.Context, chatID int64) {
	state := b.Engine.Skip(chatID)
	if b.Voice == nil {
		b.sendMessage(ctx, chatID, "Voice chat playback is not configured.")
		return
	}
	if state.NowPlaying == nil {
		if err := b.Voice.Leave(ctx, chatID); err != nil {
			slog.Error("leave group video chat after queue ended", "error", err)
		}
		_ = b.SendNowPlaying(ctx, chatID)
		return
	}
	if err := b.Voice.PlayFile(chatID, state.NowPlaying.AudioURL); err != nil {
		b.Engine.Stop(chatID, false)
		if leaveErr := b.Voice.Leave(ctx, chatID); leaveErr != nil {
			slog.Error("leave group video chat after next-track failure", "error", leaveErr)
		}
		slog.Error("start next queued track", "error", err)
		b.sendMessage(ctx, chatID, "Could not play the next track: "+err.Error())
		return
	}
	_ = b.SendNowPlaying(ctx, chatID)
}

func (b *Bot) stop(ctx context.Context, chatID int64, end bool) {
	b.Engine.Stop(chatID, end)
	if b.Voice != nil {
		if err := b.Voice.Leave(ctx, chatID); err != nil {
			slog.Error("leave group video chat after stopping playback", "error", err)
			b.sendMessage(ctx, chatID, "Playback stopped, but I couldn't leave the video chat: "+err.Error())
			return
		}
	}
	b.sendMessage(ctx, chatID, "Playback stopped.")
}

func (b *Bot) authorized(userID int64) bool {
	if len(b.Owners) == 0 {
		return true
	}
	_, ok := b.Owners[userID]
	return ok
}

func (b *Bot) SendNowPlaying(ctx context.Context, chatID int64) error {
	state := b.Engine.Snapshot(chatID)
	if state.NowPlaying == nil {
		return b.sendMessage(ctx, chatID, "Nothing is playing.")
	}
	text := fmt.Sprintf("Now playing: %s (%s)\nQueue: %d", state.NowPlaying.Title,
		core.FormatDuration(state.NowPlaying.Duration), len(state.Queue))
	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
		"reply_markup": map[string]any{"inline_keyboard": [][]map[string]string{
			{{"text": "Pause", "callback_data": "pause"}, {"text": "Resume", "callback_data": "resume"}},
			{{"text": "Skip", "callback_data": "skip"}, {"text": "Stop", "callback_data": "stop"}},
		}},
	}
	return b.post(ctx, "sendMessage", payload)
}

func (b *Bot) sendMessage(ctx context.Context, chatID int64, text string) error {
	return b.post(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": text})
}

func (b *Bot) sendReply(ctx context.Context, chatID, messageID int64, text string) error {
	return b.post(ctx, "sendMessage", map[string]any{
		"chat_id": chatID, "text": text, "reply_to_message_id": messageID,
	})
}

func (b *Bot) answerCallback(ctx context.Context, callbackID string) {
	_ = b.post(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": callbackID})
}

func (b *Bot) post(ctx context.Context, method string, payload map[string]any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/%s", b.Token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("Telegram API %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	return nil
}
