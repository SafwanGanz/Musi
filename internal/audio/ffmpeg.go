package audio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/SafwanGanz/Musi/internal/core"
)

type Processor struct {
	Binary string
	Dir    string
}

func (p Processor) Process(ctx context.Context, track core.Track) (string, error) {
	binary := p.Binary
	if binary == "" {
		binary = "ffmpeg"
	}
	inputURL := track.AudioURL
	if inputURL == "" {
		inputURL = track.URL
	}
	if inputURL == "" {
		return "", fmt.Errorf("track URL is missing")
	}
	if err := os.MkdirAll(p.Dir, 0700); err != nil {
		return "", err
	}
	output := filepath.Join(p.Dir, strings.TrimSpace(track.ID)+".pcm")
	cmd := exec.CommandContext(ctx, binary,
		"-y", "-v", "error",
		"-i", inputURL,
		"-vn", "-ac", "2", "-ar", "48000",
		"-c:a", "pcm_s16le", "-f", "s16le",
		output)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	inputType := "local"
	if strings.HasPrefix(inputURL, "http://") || strings.HasPrefix(inputURL, "https://") {
		inputType = "remote"
	}
	slog.Info("running external command", "command", binary, "operation", "transcode",
		"input_type", inputType, "output", output)
	started := time.Now()
	if err := cmd.Run(); err != nil {
		commandError := strings.TrimSpace(strings.ReplaceAll(stderr.String(), inputURL, "[redacted]"))
		exitStatus := -1
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			exitStatus = exitError.ExitCode()
		}
		slog.Error("external command failed", "command", binary, "operation", "transcode",
			"duration", time.Since(started), "exit_status", exitStatus, "error", err, "stderr", commandError)
		return "", fmt.Errorf("ffmpeg failed: %w: %s", err, commandError)
	}
	info, err := os.Stat(output)
	if err != nil {
		return "", fmt.Errorf("stat decoded PCM output: %w", err)
	}
	if info.Size() == 0 || info.Size()%4 != 0 {
		return "", fmt.Errorf("invalid PCM output size %d: expected non-empty interleaved stereo s16le", info.Size())
	}
	const pcmBytesPerSecond = 48000 * 2 * 2
	// NTgCalls v3.0.7 reads PCM in 100 ms blocks and drops partial blocks.
	const ntgcallsReadBlockBytes = pcmBytesPerSecond / 10
	pcmBytes := info.Size()
	paddingBytes := (ntgcallsReadBlockBytes - pcmBytes%ntgcallsReadBlockBytes) % ntgcallsReadBlockBytes
	if paddingBytes > 0 {
		file, err := os.OpenFile(output, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return "", fmt.Errorf("open PCM output for frame padding: %w", err)
		}
		written, writeErr := file.Write(make([]byte, int(paddingBytes)))
		closeErr := file.Close()
		if writeErr != nil {
			return "", fmt.Errorf("pad PCM output to NTgCalls read block: %w", writeErr)
		}
		if written != int(paddingBytes) {
			return "", fmt.Errorf("pad PCM output to NTgCalls read block: %w", io.ErrShortWrite)
		}
		if closeErr != nil {
			return "", fmt.Errorf("close padded PCM output: %w", closeErr)
		}
	}
	pcmDuration := float64(pcmBytes) / pcmBytesPerSecond
	slog.Info("external command completed", "command", binary, "operation", "transcode",
		"duration", time.Since(started), "exit_status", 0, "pcm_format", "s16le",
		"sample_rate_hz", 48000, "channels", 2, "channel_layout", "interleaved_stereo",
		"pcm_bytes", pcmBytes+paddingBytes, "audio_pcm_bytes", pcmBytes,
		"ntgcalls_padding_bytes", paddingBytes, "pcm_duration_seconds", pcmDuration)
	return output, nil
}
