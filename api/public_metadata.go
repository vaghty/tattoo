package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"vaghty.com/barbers/internal/publicsite"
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

func publicProfileHTML(shell []byte, origin string, profile shop.Workspace, sites ...publicsite.Site) ([]byte, error) {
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
	if len(sites) > 0 && sites[0].ProfileURL != "" {
		canonical = html.EscapeString(sites[0].ProfileURL)
	}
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
	if len(sites) > 0 {
		return siteHTML(out, sites[0])
	}
	return out, nil
}

func servePublicProfile(w http.ResponseWriter, r *http.Request, file, origin string, profile shop.Workspace, sites ...publicsite.Site) {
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
	body, err := publicProfileHTML(shell, origin, profile, sites...)
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	writeDynamicHTML(w, r, body)
}

// JSON's standard HTML escaping prevents script termination in the inert data
// block. Only configured origins and registry identities enter this context.
func siteHTML(shell []byte, site publicsite.Site) ([]byte, error) {
	end := bytes.Index(shell, []byte("</head>"))
	if len(shell) > maxPublicShellBytes || end < 0 {
		return nil, errors.New("site shell unavailable")
	}
	data, err := json.Marshal(site)
	if err != nil {
		return nil, err
	}
	tag := append([]byte(`<script id="vaghty-site" type="application/json">`), data...)
	tag = append(tag, []byte(`</script>`)...)
	out := make([]byte, 0, len(shell)+len(tag))
	out = append(out, shell[:end]...)
	out = append(out, tag...)
	out = append(out, shell[end:]...)
	return out, nil
}

func serveSiteShell(w http.ResponseWriter, r *http.Request, file string, site publicsite.Site) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "Accept-Encoding")
	f, err := os.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	shell, err := io.ReadAll(io.LimitReader(f, maxPublicShellBytes+1))
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	body, err := siteHTML(shell, site)
	if err != nil {
		http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
		return
	}
	writeDynamicHTML(w, r, body)
}

var htmlGzipWriters = sync.Pool{New: func() any {
	writer, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	return writer
}}

func writeDynamicHTML(w http.ResponseWriter, r *http.Request, body []byte) {
	// Precompressed sidecars contain generic metadata. Compress the transformed
	// representation instead, with no ETag/Last-Modified or shared response cache.
	if acceptsGzip(r.Header.Get("Accept-Encoding")) {
		var compressed bytes.Buffer
		writer := htmlGzipWriters.Get().(*gzip.Writer)
		writer.Reset(&compressed)
		_, _ = writer.Write(body)
		_ = writer.Close()
		writer.Reset(io.Discard)
		htmlGzipWriters.Put(writer)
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
