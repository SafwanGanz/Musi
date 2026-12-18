package audio

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/SafwanGanz/Musi/internal/core"
)

func TestProcessorProducesRaw48kStereoPCM(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "input.wav")
	cmd := exec.Command(ffmpeg, "-y", "-v", "error", "-f", "lavfi", "-i",
		"sine=frequency=440:duration=1.01", "-ac", "2", "-ar", "48000",
		"-c:a", "pcm_s16le", input)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create test audio: %v: %s", err, output)
	}

	output, err := (Processor{Binary: ffmpeg, Dir: filepath.Join(dir, "out")}).Process(
		context.Background(),
		core.Track{ID: "test", URL: input},
	)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	const expectedBytes = 211200
	if info.Size() != expectedBytes {
		t.Fatalf("got %d bytes, want %d bytes aligned to NTgCalls' 100 ms read blocks", info.Size(), expectedBytes)
	}
}
