package media

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
)

const MaxUpload = 5 << 20

// Normalize rejects unsupported encodings before allocating decoded pixels and strips metadata.
func Normalize(raw []byte) ([]byte, string, int, int, error) {
	if len(raw) == 0 || len(raw) > MaxUpload {
		return nil, "", 0, 0, ErrInvalid
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, "", 0, 0, ErrInvalid
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", 0, 0, ErrInvalid
	}
	var b bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 85})
	} else {
		err = png.Encode(&b, img)
	}
	if err != nil || b.Len() > MaxUpload {
		return nil, "", 0, 0, ErrInvalid
	}
	return b.Bytes(), "image/" + format, cfg.Width, cfg.Height, nil
}
