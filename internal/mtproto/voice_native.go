//go:build linux && cgo

package mtproto

/*
#cgo linux LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct ntg_instance ntg_instance;
typedef int ntg_result;
typedef struct {
	int media_source;
	uint32_t sample_rate;
	uint8_t channel_count;
	char *input;
	bool keep_open;
} ntg_audio_description;
typedef enum {
	NTG_STREAM_MODE_CAPTURE,
	NTG_STREAM_MODE_PLAYBACK
} ntg_stream_mode;
typedef struct {
	ntg_audio_description *microphone;
	ntg_audio_description *speaker;
	void *camera;
	void *screen;
} ntg_media_description;
typedef struct {
	int state;
	int kind;
} ntg_connection_info;

typedef ntg_instance *(*instance_create_fn)(void);
typedef void (*instance_destroy_fn)(ntg_instance *);
typedef ntg_result (*create_call_fn)(ntg_instance *, int64_t, char **);
typedef ntg_result (*connect_fn)(ntg_instance *, int64_t, const char *, bool);
typedef void (*connection_change_callback_fn)(ntg_instance *, int64_t, ntg_connection_info, void *);
typedef ntg_result (*register_connection_change_callback_fn)(ntg_instance *, connection_change_callback_fn, void *);
typedef void (*stream_end_callback_fn)(ntg_instance *, int64_t, int, int, void *);
typedef ntg_result (*register_stream_end_callback_fn)(ntg_instance *, stream_end_callback_fn, void *);
typedef ntg_result (*set_stream_sources_fn)(ntg_instance *, int64_t, ntg_stream_mode, ntg_media_description);
typedef ntg_result (*time_fn)(ntg_instance *, int64_t, ntg_stream_mode, uint64_t *);
typedef ntg_result (*stop_fn)(ntg_instance *, int64_t);
typedef ntg_result (*pause_fn)(ntg_instance *, int64_t, bool *);
typedef ntg_result (*resume_fn)(ntg_instance *, int64_t, bool *);
typedef const char *(*last_error_fn)(void);
typedef void (*string_free_fn)(char *);

extern void goNtgConnectionChange(int64_t chat_id, int state, int kind);
extern void goNtgStreamEnd(int64_t chat_id, int stream_type, int device);

static void ntgcalls_connection_change(ntg_instance *instance, int64_t chat_id, ntg_connection_info info, void *user_data) {
	goNtgConnectionChange(chat_id, info.state, info.kind);
}

static void ntgcalls_stream_end(ntg_instance *instance, int64_t chat_id, int stream_type, int device, void *user_data) {
	goNtgStreamEnd(chat_id, stream_type, device);
}

static void *ntgcalls_library;
static char ntgcalls_load_error_buffer[1024];
static instance_create_fn ntgcalls_instance_create;
static instance_destroy_fn ntgcalls_instance_destroy;
static create_call_fn ntgcalls_create_call;
static connect_fn ntgcalls_connect;
static register_connection_change_callback_fn ntgcalls_register_connection_change_callback;
static register_stream_end_callback_fn ntgcalls_register_stream_end_callback;
static set_stream_sources_fn ntgcalls_set_stream_sources;
static time_fn ntgcalls_time;
static stop_fn ntgcalls_stop;
static pause_fn ntgcalls_pause;
static resume_fn ntgcalls_resume;
static last_error_fn ntgcalls_last_error;
static string_free_fn ntgcalls_string_free;

static int ntgcalls_load(void) {
	if (ntgcalls_library) {
		return 0;
	}
	const char *path = getenv("NTGCALLS_LIBRARY");
	if (path && *path) {
		ntgcalls_library = dlopen(path, RTLD_NOW | RTLD_LOCAL);
	} else {
		ntgcalls_library = dlopen("libntgcalls.so", RTLD_NOW | RTLD_LOCAL);
		if (!ntgcalls_library) {
			ntgcalls_library = dlopen(".deps/ntgcalls/lib/libntgcalls.so", RTLD_NOW | RTLD_LOCAL);
		}
	}
	if (!ntgcalls_library) {
		snprintf(ntgcalls_load_error_buffer, sizeof(ntgcalls_load_error_buffer), "%s", dlerror());
		return -1;
	}
#define NTGCALLS_SYMBOL(field, name) \
	*(void **)(&field) = dlsym(ntgcalls_library, name); \
	if (!field) { \
		snprintf(ntgcalls_load_error_buffer, sizeof(ntgcalls_load_error_buffer), "missing symbol %s: %s", name, dlerror()); \
		dlclose(ntgcalls_library); \
		ntgcalls_library = NULL; \
		return -1; \
	}
	NTGCALLS_SYMBOL(ntgcalls_instance_create, "ntg_instance_create")
	NTGCALLS_SYMBOL(ntgcalls_instance_destroy, "ntg_instance_destroy")
	NTGCALLS_SYMBOL(ntgcalls_create_call, "ntg_create_call")
	NTGCALLS_SYMBOL(ntgcalls_connect, "ntg_connect")
	NTGCALLS_SYMBOL(ntgcalls_register_connection_change_callback, "ntg_on_connection_change_callback")
	NTGCALLS_SYMBOL(ntgcalls_register_stream_end_callback, "ntg_on_stream_end_callback")
	NTGCALLS_SYMBOL(ntgcalls_set_stream_sources, "ntg_set_stream_sources")
	NTGCALLS_SYMBOL(ntgcalls_time, "ntg_time")
	NTGCALLS_SYMBOL(ntgcalls_stop, "ntg_stop")
	NTGCALLS_SYMBOL(ntgcalls_pause, "ntg_pause")
	NTGCALLS_SYMBOL(ntgcalls_resume, "ntg_resume")
	NTGCALLS_SYMBOL(ntgcalls_last_error, "ntg_last_error")
	NTGCALLS_SYMBOL(ntgcalls_string_free, "ntg_string_free")
#undef NTGCALLS_SYMBOL
	return 0;
}

static const char *ntgcalls_load_error(void) {
	return ntgcalls_load_error_buffer;
}

static ntg_instance *ntgcalls_new_instance(void) {
	return ntgcalls_instance_create();
}

static int ntgcalls_register_connection_callback(ntg_instance *instance) {
	return ntgcalls_register_connection_change_callback(instance, ntgcalls_connection_change, NULL);
}

static int ntgcalls_register_stream_end(ntg_instance *instance) {
	return ntgcalls_register_stream_end_callback(instance, ntgcalls_stream_end, NULL);
}

static void ntgcalls_destroy_instance(ntg_instance *instance) {
	ntgcalls_instance_destroy(instance);
}

static int ntgcalls_make_call(ntg_instance *instance, int64_t chat_id, char **out) {
	return ntgcalls_create_call(instance, chat_id, out);
}

static int ntgcalls_connect_call(ntg_instance *instance, int64_t chat_id, const char *params) {
	return ntgcalls_connect(instance, chat_id, params, false);
}

static int ntgcalls_play_file(ntg_instance *instance, int64_t chat_id, const char *path) {
	ntg_audio_description audio = {1, 48000, 2, (char *)path, false};
	ntg_media_description media = {&audio, NULL, NULL, NULL};
	return ntgcalls_set_stream_sources(instance, chat_id, NTG_STREAM_MODE_CAPTURE, media);
}

static int ntgcalls_capture_time(ntg_instance *instance, int64_t chat_id, uint64_t *seconds) {
	return ntgcalls_time(instance, chat_id, NTG_STREAM_MODE_CAPTURE, seconds);
}

static int ntgcalls_stop_call(ntg_instance *instance, int64_t chat_id) {
	return ntgcalls_stop(instance, chat_id);
}

static int ntgcalls_pause_call(ntg_instance *instance, int64_t chat_id, bool *paused) {
	return ntgcalls_pause(instance, chat_id, paused);
}

static int ntgcalls_resume_call(ntg_instance *instance, int64_t chat_id, bool *resumed) {
	return ntgcalls_resume(instance, chat_id, resumed);
}

static const char *ntgcalls_error(void) {
	const char *message = ntgcalls_last_error ? ntgcalls_last_error() : NULL;
	return message && *message ? message : "unknown NTgCalls error";
}

static void ntgcalls_free_string(char *value) {
	if (value) {
		ntgcalls_string_free(value);
	}
}
*/
import "C"

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unsafe"
)

type VoiceEngine struct {
	mu     sync.Mutex
	handle *C.ntg_instance
	closed bool
}

const (
	ntgConnectionConnecting = iota
	ntgConnectionConnected
	ntgConnectionFailed
	ntgConnectionTimeout
	ntgConnectionClosed
)

const ntgPCMReadBlockBytes = 48000 * 2 * 2 / 10

func NewVoiceEngine() (*VoiceEngine, error) {
	if C.ntgcalls_load() != 0 {
		return nil, fmt.Errorf("load NTgCalls: %s", C.GoString(C.ntgcalls_load_error()))
	}
	handle := C.ntgcalls_new_instance()
	if handle == nil {
		return nil, fmt.Errorf("create NTgCalls instance: %s", C.GoString(C.ntgcalls_error()))
	}
	if code := C.ntgcalls_register_connection_callback(handle); code != 0 {
		C.ntgcalls_destroy_instance(handle)
		return nil, fmt.Errorf("register NTgCalls connection callback: %d: %s", int(code), C.GoString(C.ntgcalls_error()))
	}
	if code := C.ntgcalls_register_stream_end(handle); code != 0 {
		C.ntgcalls_destroy_instance(handle)
		return nil, fmt.Errorf("register NTgCalls stream-end callback: %d: %s", int(code), C.GoString(C.ntgcalls_error()))
	}
	return &VoiceEngine{handle: handle}, nil
}

func (v *VoiceEngine) CreateCall(chatID int64) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return "", err
	}
	var params *C.char
	if code := C.ntgcalls_make_call(v.handle, C.int64_t(chatID), &params); code != 0 {
		return "", v.commandError("create group call", code)
	}
	defer C.ntgcalls_free_string(params)
	if params == nil {
		return "", fmt.Errorf("NTgCalls returned empty join parameters")
	}
	return C.GoString(params), nil
}

func (v *VoiceEngine) Connect(chatID int64, params string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return err
	}
	events := make(chan int, 8)
	if _, loaded := connectionWaiters.LoadOrStore(chatID, events); loaded {
		return fmt.Errorf("a connection attempt is already waiting for group %d", chatID)
	}
	defer connectionWaiters.Delete(chatID)

	value := C.CString(params)
	defer C.free(unsafe.Pointer(value))
	if code := C.ntgcalls_connect_call(v.handle, C.int64_t(chatID), value); code != 0 {
		return v.commandError("connect group call", code)
	}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case state := <-events:
			switch state {
			case ntgConnectionConnected:
				return nil
			case ntgConnectionFailed, ntgConnectionTimeout, ntgConnectionClosed:
				return fmt.Errorf("group-call connection failed with state %d", state)
			case ntgConnectionConnecting:
			}
		case <-timer.C:
			return fmt.Errorf("timed out waiting for group-call connection")
		}
	}
}

func (v *VoiceEngine) PlayFile(chatID int64, path string) error {
	if filepath.Ext(path) != ".pcm" {
		return fmt.Errorf("NTgCalls file input requires raw PCM, got %q", filepath.Ext(path))
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("open audio source: %w", err)
	}
	if info.Size() == 0 || info.Size()%ntgPCMReadBlockBytes != 0 {
		return fmt.Errorf("invalid PCM source size %d: expected non-empty 100 ms-aligned interleaved stereo s16le", info.Size())
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return err
	}
	slog.Info("register native PCM audio source", "chat_id", chatID, "file", filepath.Base(path),
		"pcm_bytes", info.Size(), "sample_rate_hz", 48000, "channels", 2,
		"bits_per_sample", 16, "format", "s16le", "channel_layout", "interleaved_stereo")
	value := C.CString(path)
	defer C.free(unsafe.Pointer(value))
	if code := C.ntgcalls_play_file(v.handle, C.int64_t(chatID), value); code != 0 {
		return v.commandError("start audio stream", code)
	}
	slog.Info("native PCM audio source registered", "chat_id", chatID, "file", filepath.Base(path),
		"pcm_bytes", info.Size(), "sample_rate_hz", 48000, "channels", 2,
		"bits_per_sample", 16, "format", "s16le", "channel_layout", "interleaved_stereo",
		"frame_bytes", 1920, "frame_duration_ms", 10, "read_block_bytes", ntgPCMReadBlockBytes)
	return nil
}

func (v *VoiceEngine) MonitorAudio(chatID int64, path string) error {
	if filepath.Ext(path) != ".pcm" {
		return fmt.Errorf("NTgCalls progress monitoring requires raw PCM, got %q", filepath.Ext(path))
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat PCM source for monitoring: %w", err)
	}
	if info.Size() == 0 || info.Size()%ntgPCMReadBlockBytes != 0 {
		return fmt.Errorf("invalid PCM source size %d: expected non-empty 100 ms-aligned interleaved stereo s16le", info.Size())
	}
	startNativeAudioMonitor(v, chatID, info.Size())
	return nil
}

func (v *VoiceEngine) CaptureTime(chatID int64) (uint64, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return 0, err
	}
	var seconds C.uint64_t
	if code := C.ntgcalls_capture_time(v.handle, C.int64_t(chatID), &seconds); code != 0 {
		return 0, v.commandError("read audio capture time", code)
	}
	return uint64(seconds), nil
}

func (v *VoiceEngine) Stop(chatID int64) error {
	cancelNativeAudioMonitor(chatID)
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return err
	}
	if code := C.ntgcalls_stop_call(v.handle, C.int64_t(chatID)); code != 0 {
		return v.commandError("stop group call", code)
	}
	return nil
}

func (v *VoiceEngine) Pause(chatID int64) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return err
	}
	var paused C.bool
	if code := C.ntgcalls_pause_call(v.handle, C.int64_t(chatID), &paused); code != 0 {
		return v.commandError("pause audio stream", code)
	}
	return nil
}

func (v *VoiceEngine) Resume(chatID int64) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.checkOpen(); err != nil {
		return err
	}
	var resumed C.bool
	if code := C.ntgcalls_resume_call(v.handle, C.int64_t(chatID), &resumed); code != 0 {
		return v.commandError("resume audio stream", code)
	}
	return nil
}

func (v *VoiceEngine) Close() error {
	cancelAllNativeAudioMonitors()
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil
	}
	C.ntgcalls_destroy_instance(v.handle)
	v.handle = nil
	v.closed = true
	return nil
}

func (v *VoiceEngine) checkOpen() error {
	if v.closed || v.handle == nil {
		return fmt.Errorf("NTgCalls engine is closed")
	}
	return nil
}

func (v *VoiceEngine) commandError(operation string, code C.int) error {
	return fmt.Errorf("%s: NTgCalls returned %d: %s", operation, int(code), C.GoString(C.ntgcalls_error()))
}
