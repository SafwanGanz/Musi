//go:build linux && cgo

package mtproto

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type nativeAudioMonitor struct {
	cancel context.CancelFunc
}

var nativeAudioMonitors sync.Map

func startNativeAudioMonitor(engine *VoiceEngine, chatID int64, pcmBytes int64) {
	cancelNativeAudioMonitor(chatID)
	ctx, cancel := context.WithCancel(context.Background())
	monitor := &nativeAudioMonitor{cancel: cancel}
	nativeAudioMonitors.Store(chatID, monitor)

	go func() {
		defer nativeAudioMonitors.CompareAndDelete(chatID, monitor)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		const pcmBytesPerSecond = 48000 * 2 * 2
		expectedSeconds := uint64((pcmBytes + pcmBytesPerSecond - 1) / pcmBytesPerSecond)
		var previous uint64
		stalledIntervals := 0
		stallReported := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				seconds, err := engine.CaptureTime(chatID)
				if err != nil {
					slog.Warn("read NTgCalls audio progress", "chat_id", chatID, "error", err)
					return
				}
				estimatedBytes := int64(seconds) * pcmBytesPerSecond
				if estimatedBytes > pcmBytes {
					estimatedBytes = pcmBytes
				}
				slog.Info("NTgCalls PCM capture progress", "chat_id", chatID,
					"capture_seconds", seconds, "estimated_pcm_bytes_submitted", estimatedBytes,
					"source_pcm_bytes", pcmBytes, "estimated_10ms_frames_submitted", seconds*100)
				if seconds == previous && seconds < expectedSeconds {
					stalledIntervals++
					if stalledIntervals >= 3 && !stallReported {
						slog.Warn("NTgCalls PCM capture time stopped advancing", "chat_id", chatID,
							"capture_seconds", seconds, "source_pcm_bytes", pcmBytes)
						stallReported = true
					}
				} else {
					stalledIntervals = 0
					stallReported = false
				}
				previous = seconds
				if seconds >= expectedSeconds {
					return
				}
			}
		}
	}()
}

func cancelNativeAudioMonitor(chatID int64) {
	if value, ok := nativeAudioMonitors.LoadAndDelete(chatID); ok {
		value.(*nativeAudioMonitor).cancel()
	}
}

func cancelAllNativeAudioMonitors() {
	nativeAudioMonitors.Range(func(key, value any) bool {
		if nativeAudioMonitors.CompareAndDelete(key, value) {
			value.(*nativeAudioMonitor).cancel()
		}
		return true
	})
}
