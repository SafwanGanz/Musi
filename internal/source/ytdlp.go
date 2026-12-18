package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/SafwanGanz/Musi/internal/core"
)

type Resolver struct {
	Binary string
}

type videoMetadata struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Webpage  string  `json:"webpage_url"`
	URL      string  `json:"url"`
}

func decodeVideoMetadata(data []byte) (videoMetadata, error) {
	var result struct {
		videoMetadata
		Entries []videoMetadata `json:"entries"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return videoMetadata{}, fmt.Errorf("decode yt-dlp result: %w", err)
	}
	video := result.videoMetadata
	if len(result.Entries) > 0 {
		video = result.Entries[0]
	}
	if video.Title == "" {
		return videoMetadata{}, fmt.Errorf("track not found")
	}
	if video.URL == "" {
		return videoMetadata{}, fmt.Errorf("yt-dlp returned no playable audio URL")
	}
	return video, nil
}

func (r Resolver) Resolve(ctx context.Context, query string, requestedBy int64) (core.Track, error) {
	binary := r.Binary
	if binary == "" {
		binary = "yt-dlp"
	}
	target := strings.TrimSpace(query)
	if target == "" {
		return core.Track{}, fmt.Errorf("a search query or URL is required")
	}
	inputType := "search"
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "ytsearch1:" + target
	} else if _, err := url.ParseRequestURI(target); err != nil {
		return core.Track{}, fmt.Errorf("invalid URL: %w", err)
	} else {
		inputType = "url"
	}
	cmd := exec.CommandContext(ctx, binary,
		"--no-playlist", "--skip-download", "--dump-single-json",
		"--no-warnings", "--format", "bestaudio", target)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	slog.Info("running external command", "command", binary, "operation", "resolve", "input_type", inputType)
	started := time.Now()
	if err := cmd.Run(); err != nil {
		commandError := strings.TrimSpace(strings.ReplaceAll(stderr.String(), target, "[redacted]"))
		slog.Error("external command failed", "command", binary, "operation", "resolve",
			"duration", time.Since(started), "error", err, "stderr", commandError)
		return core.Track{}, fmt.Errorf("yt-dlp resolve failed: %w: %s", err, commandError)
	}
	slog.Info("external command completed", "command", binary, "operation", "resolve", "duration", time.Since(started))
	result, err := decodeVideoMetadata(stdout.Bytes())
	if err != nil {
		slog.Error("yt-dlp result decoding failed", "error", err)
		return core.Track{}, err
	}
	slog.Info("audio source resolved", "track_id", result.ID, "duration_seconds", result.Duration, "input_type", inputType)
	sourceURL := result.Webpage
	if sourceURL == "" {
		sourceURL = target
	}
	return core.Track{ID: result.ID, Title: result.Title,
		Duration: int(result.Duration), URL: sourceURL,
		AudioURL:    result.URL,
		RequestedBy: requestedBy}, nil
}
