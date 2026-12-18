package httpapi

import (
	"crypto/sha256"
	"errors"
	"io"
	"net/http"

	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/shop"
)

var errRequestAttachmentSize = errors.New("attachment limit")

func parseCustomBookingRequest(w http.ResponseWriter, r *http.Request) (shop.CustomBookingRequestInput, error) {
	r.Body = http.MaxBytesReader(w, r.Body, shop.MaxRequestAttachmentBytes+(64<<10))
	var in shop.CustomBookingRequestInput
	reader, err := r.MultipartReader()
	if err != nil {
		return in, shop.ErrInvalid
	}
	seen := map[string]bool{}
	remaining := int64(shop.MaxRequestAttachmentBytes)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return in, err
		}
		name := part.FormName()
		switch name {
		case "username", "note", "brief":
			if part.FileName() != "" || seen[name] {
				return in, shop.ErrInvalid
			}
			seen[name] = true
			limit := int64(8000)
			if name == "brief" {
				limit = 65536
			}
			if name == "username" {
				limit = 120
			}
			raw, err := io.ReadAll(io.LimitReader(part, limit+1))
			if err != nil {
				return in, err
			}
			if int64(len(raw)) > limit {
				return in, shop.ErrInvalid
			}
			if name == "username" {
				in.Username = string(raw)
			} else if name == "brief" {
				in.Brief = string(raw)
			} else {
				in.Note = string(raw)
			}
		case "attachment":
			if part.FileName() == "" || len(in.Attachments) >= shop.MaxRequestAttachments {
				return in, shop.ErrInvalid
			}
			raw, err := io.ReadAll(io.LimitReader(part, remaining+1))
			if err != nil {
				return in, err
			}
			remaining -= int64(len(raw))
			if remaining < 0 {
				return in, errRequestAttachmentSize
			}
			hash := sha256.Sum256(raw)
			data, mime, err := media.NormalizeRequestAttachment(r.Context(), raw)
			if err != nil {
				return in, err
			}
			in.Attachments = append(in.Attachments, shop.CustomAttachmentInput{MIME: mime, Data: data, Source: hash})
		default:
			return in, shop.ErrInvalid
		}
		if err = part.Close(); err != nil {
			return in, err
		}
	}
	if !seen["username"] || !seen["note"] {
		return in, shop.ErrInvalid
	}
	return in, nil
}
