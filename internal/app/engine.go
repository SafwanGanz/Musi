package app

import (
	"context"
	"os"

	"github.com/SafwanGanz/Musi/internal/audio"
	"github.com/SafwanGanz/Musi/internal/core"
	"github.com/SafwanGanz/Musi/internal/source"
)

type Engine struct {
	Groups    *core.GroupManager
	Resolver  source.Resolver
	Processor audio.Processor
}

func NewEngine(downloadDir string) *Engine {
	return &Engine{
		Groups:    core.NewGroupManager(),
		Resolver:  source.Resolver{},
		Processor: audio.Processor{Dir: downloadDir},
	}
}

func (e *Engine) PrepareTrack(ctx context.Context, userID int64, query string) (core.Track, error) {
	track, err := e.Resolver.Resolve(ctx, query, userID)
	if err != nil {
		return core.Track{}, err
	}
	path, err := e.Processor.Process(ctx, track)
	if err != nil {
		return core.Track{}, err
	}
	track.AudioURL = path
	return track, nil
}

func (e *Engine) EnqueueTrack(chatID int64, track core.Track, playNow bool) bool {
	_, started := e.Groups.EnqueueWithStatus(chatID, track, playNow)
	return started
}

func (e *Engine) ResolveAndPrepare(ctx context.Context, chatID, userID int64, query string, playNow bool) (core.Track, bool, error) {
	track, err := e.PrepareTrack(ctx, userID, query)
	if err != nil {
		return core.Track{}, false, err
	}
	return track, e.EnqueueTrack(chatID, track, playNow), nil
}

func (e *Engine) Snapshot(chatID int64) core.State {
	return e.Groups.Snapshot(chatID)
}

func (e *Engine) Skip(chatID int64) core.State {
	return e.Groups.Skip(chatID)
}

func (e *Engine) Stop(chatID int64, end bool) core.State {
	return e.Groups.Stop(chatID, end)
}

func (e *Engine) Pause(chatID int64, paused bool) core.State {
	return e.Groups.SetPaused(chatID, paused)
}

func (e *Engine) ResolveAndProcess(ctx context.Context, chatID, userID int64, query string) (string, core.Track, error) {
	track, err := e.Resolver.Resolve(ctx, query, userID)
	if err != nil {
		return "", core.Track{}, err
	}
	e.Groups.Enqueue(chatID, track, false)
	path, err := e.Processor.Process(ctx, track)
	if err != nil {
		return "", track, err
	}
	return path, track, nil
}

func (e *Engine) Cleanup() error {
	return os.RemoveAll(e.Processor.Dir)
}
