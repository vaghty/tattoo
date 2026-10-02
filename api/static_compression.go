package main

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func acceptsGzip(value string) bool {
	for _, part := range strings.Split(value, ",") {
		bits := strings.Split(strings.TrimSpace(part), ";")
		if strings.TrimSpace(bits[0]) != "gzip" {
			continue
		}
		quality := 1.0
		for _, p := range bits[1:] {
			k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
			if ok && k == "q" {
				q, e := strconv.ParseFloat(v, 64)
				if e != nil {
					return false
				}
				quality = q
			}
		}
		return quality > 0 && quality <= 1
	}
	return false
}

// Compression is paid once at build time, not for each concurrent request.
func compressedFile(w http.ResponseWriter, r *http.Request, file string) bool {
	w.Header().Add("Vary", "Accept-Encoding")
	if strings.HasSuffix(r.URL.Path, "/index.html") || !acceptsGzip(r.Header.Get("Accept-Encoding")) || r.Header.Get("Range") != "" {
		return false
	}
	info, e := os.Stat(file + ".gz")
	if e != nil || !info.Mode().IsRegular() {
		return false
	}
	w.Header().Set("Content-Encoding", "gzip")
	if contentType := mime.TypeByExtension(filepath.Ext(file)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	http.ServeFile(w, r, file+".gz")
	return true
}
