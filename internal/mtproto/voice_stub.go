//go:build !linux || !cgo

package mtproto

import "fmt"

type VoiceEngine struct{}

func NewVoiceEngine() (*VoiceEngine, error) {
	return nil, fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) CreateCall(int64) (string, error) {
	return "", fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) Connect(int64, string) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) PlayFile(int64, string) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) MonitorAudio(int64, string) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) CaptureTime(int64) (uint64, error) {
	return 0, fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) Stop(int64) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) Pause(int64) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) Resume(int64) error {
	return fmt.Errorf("NTgCalls requires Linux with CGO enabled")
}

func (*VoiceEngine) Close() error {
	return nil
}
