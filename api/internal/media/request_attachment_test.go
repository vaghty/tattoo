package media

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNormalizeCustomBookingAttachmentVideoAndVoice(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Skip("requires FFmpeg and FFprobe")
		}
	}
	ctx := t.Context()
	samples := []struct {
		name, mime string
		args       []string
	}{
		{"voice.wav", "audio/mp4", []string{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=16000", "-t", "0.2"}},
		{"voice.webm", "audio/mp4", []string{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=16000", "-t", "0.2", "-c:a", "libopus"}},
		{"clip.mp4", "video/mp4", []string{"-f", "lavfi", "-i", "color=c=black:s=64x64:r=10", "-t", "0.3", "-an", "-threads", "1", "-c:v", "libx264", "-pix_fmt", "yuv420p"}},
	}
	for _, sample := range samples {
		t.Run(sample.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), sample.name)
			cmd := exec.CommandContext(ctx, "ffmpeg", append(append([]string{"-nostdin", "-v", "error"}, sample.args...), path)...)
			if b, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("generate synthetic media: %v: %s", e, b)
			}
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			result, mime, e := NormalizeRequestAttachment(ctx, raw)
			if e != nil || mime != sample.mime || len(result) <= 12 || len(result) > MaxUpload || !bytes.Equal(result[4:8], []byte("ftyp")) {
				t.Fatal(mime, len(result), e)
			}
		})
	}
}
