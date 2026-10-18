package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/publicsite"
)

const sitemapPageSize = 1000
const sitemapMaxPages = 100 // Explicit capacity guard: never silently truncate.
const sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
const sitemapApexPublished = `published AND (NOT $1 OR username !~ $2 OR username=ANY($3))`

type sitemapLocation struct {
	Location string `xml:"loc"`
}
type sitemapURLs struct {
	XMLName   xml.Name          `xml:"urlset"`
	Namespace string            `xml:"xmlns,attr"`
	URLs      []sitemapLocation `xml:"url"`
}
type sitemapIndex struct {
	XMLName   xml.Name          `xml:"sitemapindex"`
	Namespace string            `xml:"xmlns,attr"`
	Sitemaps  []sitemapLocation `xml:"sitemap"`
}

// Only published, public identifiers enter these documents. No customer/owner
// names, addresses, booking IDs, request Host or query string is serialized.
func registerDiscoveryMetadata(mux *http.ServeMux, a *httpapi.Auth) {
	if a == nil || a.Shop == nil {
		return
	}
	origin, err := url.Parse(a.Origin)
	if err != nil || origin.Host == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.ForceQuery || strings.Contains(a.Origin, "#") || (origin.Scheme != "https" && origin.Scheme != "http") {
		return
	}
	unavailable := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "Discovery metadata is temporarily unavailable.", 503)
	}
	write := func(w http.ResponseWriter, r *http.Request, contentType string, body []byte) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(200)
		if r.Method != "HEAD" {
			_, _ = w.Write(body)
		}
	}
	writeXML := func(w http.ResponseWriter, r *http.Request, document any) {
		body, e := xml.Marshal(document)
		if e != nil {
			unavailable(w, r)
			return
		}
		write(w, r, "application/xml; charset=utf-8", append([]byte(xml.Header), body...))
	}
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		site := publicsite.From(r.Context())
		base := a.Origin
		if site.Tenant {
			if !site.Published {
				write(w, r, "text/plain; charset=utf-8", []byte("User-agent: *\nDisallow: /\n"))
				return
			}
			if site.TenantOrigin != "" {
				base = site.TenantOrigin
			}
		}
		// Let crawlers read noindex on transactional pages. robots is not an
		// authorization boundary and must not hide those directives from crawlers.
		body := "User-agent: *\nDisallow: /v1/\nSitemap: " + base + "/sitemap.xml\n"
		write(w, r, "text/plain; charset=utf-8", []byte(body))
	})
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		site := publicsite.From(r.Context())
		if site.Tenant {
			if !site.Published {
				http.NotFound(w, r)
				return
			}
			canonical := a.Origin
			if site.TenantOrigin != "" {
				canonical = site.TenantOrigin
			}
			if canonical != site.RequestOrigin {
				http.Redirect(w, r, canonical+"/sitemap.xml", http.StatusTemporaryRedirect)
				return
			}
			writeXML(w, r, sitemapURLs{Namespace: sitemapNamespace, URLs: []sitemapLocation{{Location: site.ProfileURL}}})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var count int
		// Bounded counting still distinguishes overflow from an empty catalogue.
		e := a.Shop.DB.QueryRow(ctx, `SELECT count(*) FROM (SELECT id FROM businesses WHERE `+sitemapApexPublished+` LIMIT $4) b`, a.Sites != nil, publicsite.UsernamePattern(), publicsite.ReservedUsernames(), sitemapMaxPages*sitemapPageSize+1).Scan(&count)
		if e != nil || count > sitemapMaxPages*sitemapPageSize {
			unavailable(w, r)
			return
		}
		out := sitemapIndex{Namespace: sitemapNamespace, Sitemaps: []sitemapLocation{{Location: a.Origin + "/sitemap-pages.xml"}}}
		for page := 1; page <= (count+sitemapPageSize-1)/sitemapPageSize; page++ {
			out.Sitemaps = append(out.Sitemaps, sitemapLocation{Location: fmt.Sprintf("%s/sitemap-profiles.xml?page=%d", a.Origin, page)})
		}
		writeXML(w, r, out)
	})
	mux.HandleFunc("GET /sitemap-pages.xml", func(w http.ResponseWriter, r *http.Request) {
		if publicsite.From(r.Context()).Tenant {
			http.NotFound(w, r)
			return
		}
		out := sitemapURLs{Namespace: sitemapNamespace}
		for _, path := range []string{"/landing/", "/pricing/", "/help/", "/discover/"} {
			out.URLs = append(out.URLs, sitemapLocation{Location: a.Origin + path})
		}
		writeXML(w, r, out)
	})
	mux.HandleFunc("GET /sitemap-profiles.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if publicsite.From(r.Context()).Tenant {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		page, e := strconv.Atoi(q.Get("page"))
		if e != nil || len(q) != 1 || len(q["page"]) != 1 || page < 1 || page > sitemapMaxPages {
			http.Error(w, "Invalid sitemap page.", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		rows, e := a.Shop.DB.Query(ctx, `SELECT username FROM businesses WHERE `+sitemapApexPublished+` ORDER BY id LIMIT $4 OFFSET $5`, a.Sites != nil, publicsite.UsernamePattern(), publicsite.ReservedUsernames(), sitemapPageSize, (page-1)*sitemapPageSize)
		if e != nil {
			unavailable(w, r)
			return
		}
		defer rows.Close()
		out := sitemapURLs{Namespace: sitemapNamespace}
		for rows.Next() {
			var username string
			if e = rows.Scan(&username); e != nil {
				unavailable(w, r)
				return
			}
			// Sitemaps are host scoped. Each DNS-safe tenant advertises its own
			// sitemap in its robots file; never mix sibling hosts in this URL set.
			if a.Sites != nil && a.Sites.TenantOrigin(username) != "" {
				continue
			}
			out.URLs = append(out.URLs, sitemapLocation{Location: a.Origin + "/business/@" + url.PathEscape(username)})
		}
		if rows.Err() != nil {
			unavailable(w, r)
			return
		}
		writeXML(w, r, out)
	})
}
