package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"vaghty.com/barbers/internal/shop"
)

const maxPublicShellBytes = 2 << 20

// These patterns operate only on the trusted, bounded exported head. No user
// input is parsed as markup or used as a replacement expression.
var publicTitleTag = regexp.MustCompile(`(?is)<title\b[^>]*>.*?</title\s*>`)
var publicHeadTag = regexp.MustCompile(`(?is)<(?:meta|link)\b[^>]*>`)
var publicMetaName = regexp.MustCompile(`(?i)\b(?:name|property)\s*=\s*["'](?:description|robots|og:[^"']*|twitter:[^"']*)["']`)
var publicCanonicalRel = regexp.MustCompile(`(?i)\brel\s*=\s*["']canonical["']`)

func publicText(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	runes := []rune(value)
	if len(runes) > limit {
		value = string(runes[:limit])
	}
	return value
}

func publicProfileHTML(shell []byte, origin string, profile shop.Workspace) ([]byte, error) {
	u, err := url.Parse(origin)
	// Empty query/fragment delimiters still change the concatenated public URL.
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(origin, "#") || !profile.Published {
		return nil, errors.New("public metadata configuration unavailable")
	}
	end := bytes.Index(shell, []byte("</head>"))
	start := bytes.Index(shell, []byte("<head>"))
	if len(shell) > maxPublicShellBytes || start < 0 || end < start {
		return nil, errors.New("public shell unavailable")
	}
	name := publicText(profile.Document.Name, 120)
	if name == "" {
		name = "صفحهٔ آرایشگاه"
	}
	title := html.EscapeString(name + " | وقتی")
	description := html.EscapeString(publicText(strings.Join([]string{name, profile.Document.Neighborhood, profile.Document.Bio}, " "), 240))
	canonical := html.EscapeString(origin + "/business/@" + url.PathEscape(profile.Username))
	image := html.EscapeString(origin + "/icon-512.png")
	head := publicTitleTag.ReplaceAllString(string(shell[start:end]), "")
	head = publicHeadTag.ReplaceAllStringFunc(head, func(tag string) string {
		if publicMetaName.MatchString(tag) || publicCanonicalRel.MatchString(tag) {
			return ""
		}
		return tag
	})
	tags := `<title>` + title + `</title><meta name="description" content="` + description + `"/><link rel="canonical" href="` + canonical + `"/><meta name="robots" content="index,follow"/><meta property="og:type" content="website"/><meta property="og:title" content="` + title + `"/><meta property="og:description" content="` + description + `"/><meta property="og:url" content="` + canonical + `"/><meta property="og:image" content="` + image + `"/><meta name="twitter:card" content="summary"/>`
	out := make([]byte, 0, len(shell)+len(tags))
	out = append(out, shell[:start]...)
	out = append(out, head...)
	out = append(out, tags...)
	out = append(out, shell[end:]...)
	return out, nil
}

func servePublicProfile(w http.ResponseWriter, r *http.Request, file, origin string, profile shop.Workspace) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "Accept-Encoding")
	f, err := os.Open(file)
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	defer f.Close()
	shell, err := io.ReadAll(io.LimitReader(f, maxPublicShellBytes+1))
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	body, err := publicProfileHTML(shell, origin, profile)
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	// Precompressed sidecars contain generic metadata. Compress the transformed
	// representation instead, with no ETag/Last-Modified or shared response cache.
	if acceptsGzip(r.Header.Get("Accept-Encoding")) {
		var compressed bytes.Buffer
		writer, _ := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
		_, _ = writer.Write(body)
		_ = writer.Close()
		body = compressed.Bytes()
		w.Header().Set("Content-Encoding", "gzip")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}
