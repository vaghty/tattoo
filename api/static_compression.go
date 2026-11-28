package main

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// A negative weight means the client didn't mention this coding.
func encodingWeight(header, coding string) float64 {
	wildcard := -1.0
	for _, item := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(item, ";")
		name = strings.TrimSpace(name)
		if !strings.EqualFold(name, coding) && name != "*" {
			continue
		}
		weight := 1.0
		for _, param := range strings.Split(params, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(param), "=")
			if ok && strings.EqualFold(key, "q") {
				q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if err != nil || !(q >= 0 && q <= 1) {
					weight = 0
				} else {
					weight = q
				}
			}
		}
		if name != "*" {
			return weight
		}
		wildcard = weight
	}
	if coding == "identity" {
		return -1
	}
	return wildcard
}

func acceptsGzip(header string) bool {
	q := encodingWeight(header, "gzip")
	return q > 0 && q >= encodingWeight(header, "identity")
}

// Serve a build-time sidecar with the MIME type of the original asset. Dynamic
// tenant HTML is handled separately, after its per-request data is injected.
func compressedFile(w http.ResponseWriter, r *http.Request, file string) bool {
	w.Header().Add("Vary", "Accept-Encoding")
	if strings.HasSuffix(r.URL.Path, "/index.html") || r.Header.Get("Range") != "" {
		return false
	}
	switch filepath.Ext(file) {
	case ".js", ".css", ".html", ".json", ".svg", ".xml", ".txt", ".webmanifest":
	default:
		return false
	}
	header := r.Header.Get("Accept-Encoding")
	br, gz := encodingWeight(header, "br"), encodingWeight(header, "gzip")
	identity := encodingWeight(header, "identity")
	type variant struct {
		name, extension string
		weight          float64
	}
	order := [2]variant{{"br", ".br", br}, {"gzip", ".gz", gz}}
	if gz > br {
		order[0], order[1] = order[1], order[0]
	}
	for _, v := range order {
		if v.weight <= 0 || v.weight < identity {
			continue
		}
		f, err := os.Open(file + v.extension)
		if err != nil {
			continue
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			f.Close()
			continue
		}
		defer f.Close()
		w.Header().Set("Content-Encoding", v.name)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(file)))
		http.ServeContent(w, r, file, info.ModTime(), f)
		return true
	}
	return false
}
