package media

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestNormalizeRemovesEmbeddedPhotoMetadata(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := range 12 {
		for x := range 16 {
			img.Set(x, y, color.RGBA{R: 32, G: 94, B: 132, A: 255})
		}
	}
	var rawPNG, rawJPEG bytes.Buffer
	if err := png.Encode(&rawPNG, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&rawJPEG, img, nil); err != nil {
		t.Fatal(err)
	}
	const note = "Synthetic photo metadata"
	// Embedded standard metadata, rather than bytes appended after the file.
	// Use a complete tEXt chunk immediately before IEND.
	pngBytes := rawPNG.Bytes()
	textChunk := append([]byte("tEXt"), []byte("Comment\x00"+note)...)
	withText := append([]byte{}, pngBytes[:len(pngBytes)-12]...)
	withText = binary.BigEndian.AppendUint32(withText, uint32(len(textChunk)-4))
	withText = append(withText, textChunk...)
	withText = binary.BigEndian.AppendUint32(withText, crc32.ChecksumIEEE(textChunk))
	withText = append(withText, pngBytes[len(pngBytes)-12:]...)

	jpegBytes := rawJPEG.Bytes()
	withComment := append([]byte{}, jpegBytes[:2]...)
	withComment = append(withComment, 0xff, 0xfe) // COM marker
	withComment = binary.BigEndian.AppendUint16(withComment, uint16(len(note)+2))
	withComment = append(withComment, note...)
	withComment = append(withComment, jpegBytes[2:]...)

	for _, tc := range []struct {
		mime string
		raw  []byte
	}{
		{"image/png", withText},
		{"image/jpeg", withComment},
	} {
		t.Run(tc.mime, func(t *testing.T) {
			if _, _, err := image.Decode(bytes.NewReader(tc.raw)); err != nil {
				t.Fatalf("embedded-metadata fixture must be a valid image: %v", err)
			}
			result, mime, width, height, err := Normalize(tc.raw)
			if err != nil || mime != tc.mime || width != 16 || height != 12 {
				t.Fatalf("normalize = %q %dx%d, err=%v", mime, width, height, err)
			}
			if !bytes.Contains(tc.raw, []byte(note)) || bytes.Contains(result, []byte(note)) {
				t.Fatal("embedded metadata survived normalization")
			}
			decoded, _, err := image.Decode(bytes.NewReader(result))
			if err != nil || decoded.Bounds() != img.Bounds() {
				t.Fatalf("normalized output did not retain the photo dimensions: %v", err)
			}
		})
	}
}
