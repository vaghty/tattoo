package reviews

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const MaxBlockRules = 500

// Words transliterates only canonical Arabic/Persian script variants needed
// for moderation, applies compatibility decomposition, removes marks and
// zero-width formats, and treats punctuation as boundaries.
func Words(input string) []string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(input) {
		switch r {
		case 'ي', 'ى':
			r = 'ی'
		case 'ك':
			r = 'ک'
		case 'ـ':
			continue
		}
		if unicode.Is(unicode.M, r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}

func RuleKey(s string) (string, bool) {
	if !validText(s, 80) {
		return "", false
	}
	terms := Words(s)
	key := strings.Join(terms, "")
	n := utf8.RuneCountInString(key)
	return key, n >= 2 && n <= 80 && len(terms) <= 12
}

// Whole token windows, including inserted spaces, are matched instead of
// arbitrary substrings: a rule for «بد» never matches «بدن».
func blocked(text string, keys map[string]bool) bool {
	if len(keys) == 0 {
		return false
	}
	words := Words(text)
	for i := range words {
		var joined strings.Builder
		for j := i; j < len(words) && j < i+80; j++ {
			joined.WriteString(words[j])
			if joined.Len() > 320 {
				break
			}
			if keys[joined.String()] {
				return true
			}
		}
	}
	return false
}

func validText(text string, max int) bool {
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > max {
		return false
	}
	for _, r := range text {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}

func cleanComment(text string) string {
	// Keep typographic word joiners, but never store overrides and other format
	// controls that could make the public text misleading.
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) && r != '\u200c' && r != '\u200d' {
			return -1
		}
		return r
	}, text))
}

func Reason(raw string) (string, bool) {
	text := cleanComment(raw)
	return text, validText(raw, 500) && utf8.RuneCountInString(text) >= 8
}
