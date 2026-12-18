//go:build linux && cgo

package mtproto

/*
#include <stdint.h>
*/
import "C"

import (
	"log/slog"
	"sync"
)

var connectionWaiters sync.Map

//export goNtgConnectionChange
func goNtgConnectionChange(chatID C.int64_t, state, kind C.int) {
	stateName := nativeConnectionStateName(int(state))
	if int(state) == ntgConnectionFailed || int(state) == ntgConnectionTimeout || int(state) == ntgConnectionClosed {
		slog.Warn("NTgCalls connection state changed", "chat_id", int64(chatID), "state", stateName, "kind", int(kind))
	} else {
		slog.Info("NTgCalls connection state changed", "chat_id", int64(chatID), "state", stateName, "kind", int(kind))
	}
	notifyNativeConnectionChange(int64(chatID), int(state))
}

func notifyNativeConnectionChange(chatID int64, state int) {
	value, ok := connectionWaiters.Load(int64(chatID))
	if !ok {
		return
	}
	select {
	case value.(chan int) <- int(state):
	default:
	}
}

//export goNtgStreamEnd
func goNtgStreamEnd(chatID C.int64_t, streamType, device C.int) {
	slog.Info("NTgCalls stream ended", "chat_id", int64(chatID),
		"stream_type", nativeStreamTypeName(int(streamType)), "device", nativeStreamDeviceName(int(device)))
	if int(streamType) == 0 && int(device) == 0 {
		cancelNativeAudioMonitor(int64(chatID))
	}
}

func nativeConnectionStateName(state int) string {
	switch state {
	case ntgConnectionConnecting:
		return "connecting"
	case ntgConnectionConnected:
		return "connected"
	case ntgConnectionFailed:
		return "failed"
	case ntgConnectionTimeout:
		return "timeout"
	case ntgConnectionClosed:
		return "closed"
	default:
		return "unknown"
	}
}

func nativeStreamTypeName(streamType int) string {
	switch streamType {
	case 0:
		return "audio"
	case 1:
		return "video"
	default:
		return "unknown"
	}
}

func nativeStreamDeviceName(device int) string {
	switch device {
	case 0:
		return "microphone"
	case 1:
		return "speaker"
	case 2:
		return "camera"
	case 3:
		return "screen"
	default:
		return "unknown"
	}
}
