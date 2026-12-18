package shop

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

type StudioQuestion struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Required bool     `json:"required"`
	Choices  []string `json:"choices,omitempty"`
}
type StudioForm struct {
	Version   int64            `json:"version"`
	Confirmed bool             `json:"confirmed"`
	Questions []StudioQuestion `json:"questions"`
}
type StudioSubmission struct {
	Version int64             `json:"version"`
	Answers map[string]string `json:"answers"`
}
type StudioSnapshot struct {
	Form       StudioForm       `json:"form"`
	Submission StudioSubmission `json:"submission"`
}

var promptID = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_-]{0,47}$")

func (f *StudioForm) valid() bool {
	if f == nil || len(f.Questions) < 1 || len(f.Questions) > 16 {
		return false
	}
	ids := map[string]bool{"reference": true}
	for _, q := range f.Questions {
		if ids[q.ID] || !promptID.MatchString(q.ID) || !validText(q.Label, 160, true) {
			return false
		}
		ids[q.ID] = true
		switch q.Kind {
		case "short", "long":
			if len(q.Choices) > 0 {
				return false
			}
		case "choice":
			if len(q.Choices) < 2 || len(q.Choices) > 10 {
				return false
			}
			seen := map[string]bool{}
			for _, v := range q.Choices {
				if seen[v] || strings.TrimSpace(v) != v || !validText(v, 80, true) {
					return false
				}
				seen[v] = true
			}
		default:
			return false
		}
	}
	return true
}
func (f *StudioForm) accepts(in StudioSubmission, files []CustomAttachmentInput) bool {
	if !f.valid() || !f.Confirmed || f.Version <= 0 || in.Version != f.Version || len(files) != 1 {
		return false
	}
	n := 0
	for _, q := range f.Questions {
		v, ok := in.Answers[q.ID]
		if ok {
			n++
		}
		limit := 160
		if q.Kind == "long" {
			limit = 1000
			v = strings.ReplaceAll(v, "\n", " ")
		}
		if !utf8.ValidString(v) || !validText(v, limit, q.Required) || (q.Kind == "choice" && v != "" && !slices.Contains(q.Choices, v)) {
			return false
		}
	}
	if n != len(in.Answers) {
		return false
	}
	a := files[0]
	if len(a.Data) > MaxRequestAttachmentBytes {
		return false
	}
	cfg, format, e := image.DecodeConfig(bytes.NewReader(a.Data))
	if e != nil || (format != "jpeg" && format != "png") || a.MIME != "image/"+format || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 12000000/cfg.Height {
		return false
	}
	_, _, e = image.Decode(bytes.NewReader(a.Data))
	return e == nil
}
