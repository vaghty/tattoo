package shop

import (
	"context"
	"strings"
	"unicode/utf8"
)

const (
	discoverMaxQuery = 100
	discoverMaxTerms = 12

	// Use the Persian and digit folds already used by client search. Discover
	// also treats common location punctuation and half-spaces as word breaks.
	discoverLettersFrom = "آأإٱABCDEFGHIJKLMNOPQRSTUVWXYZ"
	discoverLettersTo   = "ااااabcdefghijklmnopqrstuvwxyz"
	discoverSeparators  = "،,؛;.:/\\-–—()[]«»"
	discoverIgnored     = "\u0640\u064b\u064c\u064d\u064e\u064f\u0650\u0651\u0652\u0653\u0654\u0655\u0656\u0657\u0658\u0659\u065a\u065b\u065c\u065d\u065e\u065f\u0670\u200d\u200e\u200f\u202a\u202b\u202c\u202d\u202e\u2066\u2067\u2068\u2069\ufeff"
	discoverFoldFrom    = clientFoldFrom + discoverLettersFrom + discoverSeparators + discoverIgnored

	discoverBaseSQL    = `SELECT id,version,document,username,business_type,custom_requests_enabled FROM businesses WHERE published AND id>$1`
	discoverPageSQL    = ` ORDER BY id LIMIT 20`
	discoverEntrySQL   = `SELECT b.id,b.version,b.document,b.username,CASE WHEN b.business_type='salon' THEN b.custom_requests_enabled END,COALESCE(b.business_type,''),COALESCE(m.id,'') FROM (`
	discoverAvatarsSQL = `) b
		LEFT JOIN shop_media_profile p ON p.business_id=b.id
		LEFT JOIN shop_media m ON (m.business_id,m.id)=(b.id,p.avatar_media_id) AND m.mime IN ('image/jpeg','image/png')
		ORDER BY b.id`
)

var discoverFoldTo = clientFoldTo + discoverLettersTo + strings.Repeat(" ", utf8.RuneCountInString(discoverSeparators))

// The same substitutions are bound to PostgreSQL translate. Like translate,
// delete input runes whose replacements are omitted at the end of the map.
var discoverFold = func() map[rune]rune {
	to := []rune(discoverFoldTo)
	fold := make(map[rune]rune, utf8.RuneCountInString(discoverFoldFrom))
	for i, r := range []rune(discoverFoldFrom) {
		if i < len(to) {
			fold[r] = to[i]
		} else {
			fold[r] = -1
		}
	}
	return fold
}()

func discoverTerms(query string) ([]string, error) {
	if len(query) > discoverMaxQuery*utf8.UTFMax || !utf8.ValidString(query) || !validText(query, discoverMaxQuery, false) {
		return nil, ErrInvalid
	}
	query = strings.Map(func(r rune) rune {
		if replacement, ok := discoverFold[r]; ok {
			return replacement
		}
		return r
	}, query)
	terms := strings.Fields(query)
	if len(terms) > discoverMaxTerms {
		return nil, ErrInvalid
	}
	return terms, nil
}

// DiscoveryEntry extends the public workspace projection only for directory
// listings. The public media endpoint still verifies access on every read.
type DiscoveryEntry struct {
	Workspace
	AvatarMediaID string `json:"avatar_media_id,omitempty"`
}

// Discover lists only published shops, applying literal whole-word location
// matches before keyset pagination. The unfiltered path retains its existing
// published index query and never normalizes each row.
func (s Store) Discover(ctx context.Context, neighborhood, cursor string) ([]DiscoveryEntry, error) {
	items := []DiscoveryEntry{}
	terms, err := discoverTerms(neighborhood)
	if err != nil {
		return nil, err
	}
	statement := discoverBaseSQL
	args := []any{cursor}
	if len(terms) > 0 {
		statement += ` AND string_to_array(translate(document->>'neighborhood',$2,$3),' ') @> $4::text[]`
		args = append(args, discoverFoldFrom, discoverFoldTo, terms)
	} else if strings.TrimSpace(neighborhood) != "" {
		// Punctuation or formatting alone should not become an unfiltered search.
		return items, nil
	}
	// Select at most 20 eligible businesses before looking up their avatars.
	rows, err := s.DB.Query(ctx, discoverEntrySQL+statement+discoverPageSQL+discoverAvatarsSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry DiscoveryEntry
		entry.Workspace, err = publicWorkspaceRow(rows, &entry.AvatarMediaID)
		if err != nil {
			return nil, err
		}
		items = append(items, entry)
	}
	return items, rows.Err()
}
