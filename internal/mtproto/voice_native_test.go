//go:build linux && cgo

package mtproto

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVoiceEngineRejectsOpusContainerAsPCM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "compressed.opus")
	if err := os.WriteFile(path, []byte{1, 2, 3, 4}, 0600); err != nil {
		t.Fatal(err)
	}
	err := (&VoiceEngine{}).PlayFile(12345, path)
	if err == nil || !strings.Contains(err.Error(), "requires raw PCM") {
		t.Fatalf("got error %v, want raw PCM format error", err)
	}
}

func TestVoiceEngineCreateCall(t *testing.T) {
	if os.Getenv("NTGCALLS_LIBRARY") == "" {
		if _, err := os.Stat("../../.deps/ntgcalls/lib/libntgcalls.so"); err != nil {
			t.Skip("NTgCalls library is not configured")
		}
		t.Chdir("../..")
	}
	engine, err := NewVoiceEngine()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := engine.Close(); err != nil {
			t.Error(err)
		}
	})
	params, err := engine.CreateCall(12345)
	if err != nil {
		t.Fatal(err)
	}
	if params == "" {
		t.Fatal("NTgCalls returned empty join parameters")
	}
}
