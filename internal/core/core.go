package core

import (
	"context"
	"fmt"
	"sync"
)

type Track struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Duration    int    `json:"duration"`
	URL         string `json:"url"`
	AudioURL    string `json:"audio_url,omitempty"`
	RequestedBy int64  `json:"requested_by"`
}

type State struct {
	NowPlaying *Track
	Queue      []Track
	History    []Track
	Paused     bool
	Active     bool
}

type GroupManager struct {
	mu     sync.RWMutex
	groups map[int64]*groupState
}

type groupState struct {
	State
	cancel context.CancelFunc
}

func NewGroupManager() *GroupManager {
	return &GroupManager{groups: make(map[int64]*groupState)}
}

func (m *GroupManager) Snapshot(chatID int64) State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.groups[chatID]
	if !ok {
		return State{}
	}
	return clone(s.State)
}

func (m *GroupManager) Enqueue(chatID int64, track Track, playNow bool) State {
	state, _ := m.EnqueueWithStatus(chatID, track, playNow)
	return state
}

func (m *GroupManager) EnqueueWithStatus(chatID int64, track Track, playNow bool) (State, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.ensure(chatID)
	if s.NowPlaying == nil || playNow {
		if s.NowPlaying != nil {
			s.Queue = append([]Track{*s.NowPlaying}, s.Queue...)
		}
		s.NowPlaying = &track
		s.Active = true
		return clone(s.State), true
	} else {
		s.Queue = append(s.Queue, track)
	}
	return clone(s.State), false
}

func (m *GroupManager) Skip(chatID int64) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.ensure(chatID)
	if s.NowPlaying != nil {
		s.History = append(s.History, *s.NowPlaying)
	}
	if len(s.Queue) == 0 {
		s.NowPlaying = nil
		s.Active = false
		s.Paused = false
	} else {
		s.NowPlaying = &s.Queue[0]
		s.Queue = s.Queue[1:]
	}
	return clone(s.State)
}

func (m *GroupManager) Stop(chatID int64, end bool) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.ensure(chatID)
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.NowPlaying = nil
	s.Active = false
	s.Paused = false
	if end {
		s.Queue = nil
	}
	return clone(s.State)
}

func (m *GroupManager) SetPaused(chatID int64, paused bool) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.ensure(chatID)
	s.Paused = paused
	return clone(s.State)
}

func (m *GroupManager) SetCancel(chatID int64, cancel context.CancelFunc) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensure(chatID).cancel = cancel
}

func (m *GroupManager) ensure(chatID int64) *groupState {
	s, ok := m.groups[chatID]
	if !ok {
		s = &groupState{}
		m.groups[chatID] = s
	}
	return s
}

func clone(s State) State {
	out := s
	out.Queue = append([]Track(nil), s.Queue...)
	out.History = append([]Track(nil), s.History...)
	if s.NowPlaying != nil {
		v := *s.NowPlaying
		out.NowPlaying = &v
	}
	return out
}

func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return "unknown"
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
