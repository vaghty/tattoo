package media

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

func normalizeUpload(ctx context.Context, data []byte, allowVideo bool) ([]byte, string, int, int, error) {
	if allowVideo && http.DetectContentType(data) == "video/mp4" {
		return normalizeVideo(ctx, data)
	}
	return Normalize(data)
}

// Remux bounded H.264/AAC clips with metadata and external references disabled.
// Moving the MP4 index ahead of the media helps browsers start playback quickly.
func normalizeVideo(ctx context.Context, data []byte) ([]byte, string, int, int, error) {
	if len(data) > MaxUpload || len(data) == 0 {
		return nil, "", 0, 0, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "media-")
	if err != nil {
		return nil, "", 0, 0, err
	}
	defer os.RemoveAll(dir)
	source, output := filepath.Join(dir, "input.mp4"), filepath.Join(dir, "output.mp4")
	if err = os.WriteFile(source, data, 0600); err != nil {
		return nil, "", 0, 0, err
	}

	input := []string{"-v", "error", "-max_alloc", "33554432", "-protocol_whitelist", "file", "-enable_drefs", "0", "-f", "mov", "-i", source}
	raw, err := exec.CommandContext(ctx, "ffprobe", append(input,
		"-show_entries", "format=duration:stream=codec_name,codec_type,width,height,pix_fmt",
		"-of", "json")...).Output()
	if err != nil {
		return nil, "", 0, 0, invalidVideo(err)
	}
	var info struct {
		Format  struct{ Duration string }
		Streams []struct {
			Codec         string `json:"codec_name"`
			Type          string `json:"codec_type"`
			Pixel         string `json:"pix_fmt"`
			Width, Height int
		}
	}
	if json.Unmarshal(raw, &info) != nil {
		return nil, "", 0, 0, ErrInvalid
	}
	duration, err := strconv.ParseFloat(info.Format.Duration, 64)
	if err != nil || !(duration > 0 && duration <= 60) || len(info.Streams) > 8 {
		return nil, "", 0, 0, ErrInvalid
	}

	var width, height int
	audio := false
	for _, stream := range info.Streams {
		switch stream.Type {
		case "video":
			if width != 0 || stream.Codec != "h264" || stream.Pixel != "yuv420p" ||
				stream.Width < 1 || stream.Height < 1 || stream.Width > 1920 || stream.Height > 1920 ||
				stream.Width*stream.Height > 1920*1080 {
				return nil, "", 0, 0, ErrInvalid
			}
			width, height = stream.Width, stream.Height
		case "audio":
			if audio || stream.Codec != "aac" {
				return nil, "", 0, 0, ErrInvalid
			}
			audio = true
		}
	}
	if width == 0 {
		return nil, "", 0, 0, ErrInvalid
	}
	err = exec.CommandContext(ctx, "ffmpeg", append(input, "-nostdin", "-xerror", "-map", "0:v:0", "-map", "0:a:0?",
		"-c", "copy", "-map_metadata", "-1", "-map_chapters", "-1", "-movflags", "+faststart",
		"-fs", strconv.Itoa(MaxUpload+1), output)...).Run()
	if err != nil {
		return nil, "", 0, 0, invalidVideo(err)
	}
	outputInfo, err := os.Stat(output)
	if err != nil {
		return nil, "", 0, 0, err
	}
	if outputInfo.Size() == 0 || outputInfo.Size() > MaxUpload {
		return nil, "", 0, 0, ErrInvalid
	}
	file, err := os.ReadFile(output)
	return file, "video/mp4", width, height, err
}

func invalidVideo(err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return ErrInvalid
	}
	slog.Error("video tooling unavailable", "error", err)
	return ErrStorage
}
