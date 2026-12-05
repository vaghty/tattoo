package media

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// NormalizeRequestAttachment returns only same-origin display-safe media.
// The customer-provided type and filename are never authoritative.
func NormalizeRequestAttachment(ctx context.Context, data []byte) ([]byte, string, error) {
	if len(data) < 12 || len(data) > MaxUpload {
		return nil, "", ErrInvalid
	}
	sniff := http.DetectContentType(data)
	if sniff == "image/jpeg" || sniff == "image/png" {
		raw, mime, _, _, err := Normalize(data)
		return raw, mime, err
	}
	if string(data[4:8]) == "ftyp" || sniff == "video/mp4" {
		raw, mime, _, _, err := normalizeVideo(ctx, data)
		if err == nil || err != ErrInvalid {
			return raw, mime, err
		}
		return normalizeRequestAudio(ctx, data, "mov")
	}
	switch {
	case sniff == "audio/mpeg" || bytes.HasPrefix(data, []byte("ID3")) || (data[0] == 255 && data[1]&224 == 224):
		return normalizeRequestAudio(ctx, data, "mp3")
	case bytes.HasPrefix(data, []byte("OggS")):
		return normalizeRequestAudio(ctx, data, "ogg")
	case bytes.HasPrefix(data, []byte{0x1a, 0x45, 0xdf, 0xa3}):
		return normalizeRequestAudio(ctx, data, "matroska")
	case string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE":
		return normalizeRequestAudio(ctx, data, "wav")
	default:
		return nil, "", ErrInvalid
	}
}

func normalizeRequestAudio(ctx context.Context, raw []byte, demuxer string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "request-audio-")
	if err != nil {
		return nil, "", ErrStorage
	}
	defer os.RemoveAll(dir)
	input, out := filepath.Join(dir, "input"), filepath.Join(dir, "output.m4a")
	if err = os.WriteFile(input, raw, 0600); err != nil {
		return nil, "", ErrStorage
	}
	args := []string{"-v", "error", "-max_alloc", "33554432", "-protocol_whitelist", "file", "-f", demuxer}
	if demuxer == "mov" {
		args = append(args, "-enable_drefs", "0")
	}
	args = append(args, "-i", input)
	probe, err := exec.CommandContext(ctx, "ffprobe", append(args, "-show_entries", "format=duration:stream=codec_type", "-of", "json")...).Output()
	if err != nil {
		return nil, "", invalidVideo(err)
	}
	var result struct {
		Format  struct{ Duration string }
		Streams []struct {
			Type string `json:"codec_type"`
		}
	}
	if json.Unmarshal(probe, &result) != nil || len(result.Streams) != 1 || result.Streams[0].Type != "audio" {
		return nil, "", ErrInvalid
	}
	duration, err := strconv.ParseFloat(result.Format.Duration, 64)
	// Some browsers' WebM audio has no duration metadata. Output is capped at
	// 60 seconds by the decoder; known longer or invalid durations are rejected.
	if result.Format.Duration != "" && result.Format.Duration != "N/A" && (err != nil || !(duration > 0 && duration <= 60.5)) {
		return nil, "", ErrInvalid
	}
	err = exec.CommandContext(ctx, "ffmpeg", append(args, "-nostdin", "-xerror", "-t", "60", "-map", "0:a:0", "-threads", "1",
		"-c:a", "aac", "-ac", "1", "-ar", "44100", "-b:a", "64k", "-map_metadata", "-1", "-map_chapters", "-1", "-movflags", "+faststart", "-fs", "5242880", out)...).Run()
	if err != nil {
		return nil, "", invalidVideo(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, "", ErrStorage
	}
	if len(data) < 32 || len(data) > MaxUpload {
		return nil, "", ErrInvalid
	}
	return data, "audio/mp4", nil
}
