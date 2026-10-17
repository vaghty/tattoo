package shop

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"vaghty.com/barbers/internal/identity"
)

type ClientSearch struct {
	Query    string
	Archived string
	Cursor   string
	ID       string
}

// The same explicit folds drive Go input normalization and PostgreSQL names.
// Phone digits remain encrypted; phone search uses the existing keyed contact.
const clientFoldFrom = "يىك۰۱۲۳۴۵۶۷۸۹٠١٢٣٤٥٦٧٨٩\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\u200c"
const clientFoldTo = "ییک01234567890123456789                   "

func normalizeClientQuery(value string) string {
	from, to := []rune(clientFoldFrom), []rune(clientFoldTo)
	value = strings.Map(func(r rune) rune {
		for i, old := range from {
			if r == old {
				return to[i]
			}
		}
		return r
	}, value)
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func validClientID(value string) bool {
	if len(value) != 30 || !strings.HasPrefix(value, "cli_") {
		return false
	}
	for _, r := range value[4:] {
		if !strings.ContainsRune("0123456789ABCDEFGHJKMNPQRSTVWXYZ", r) {
			return false
		}
	}
	return true
}

func phoneQuery(value string) bool {
	digit := false
	for _, r := range value {
		if r >= '0' && r <= '9' {
			digit = true
		} else if r != '+' && r != '-' && r != '(' && r != ')' && r != ' ' {
			return false
		}
	}
	return digit
}

type clientCursor struct {
	After string `json:"after"`
	Scope string `json:"scope"`
}

func (s Store) clientCursorScope(actor int64, query, archived string) string {
	body, _ := json.Marshal([]any{actor, query, archived})
	return s.Identity.SignBookingQuote(append([]byte("client-search-query-v1\x00"), body...))
}

func (s Store) decodeClientCursor(value, scope string, legacy bool) (string, error) {
	if value == "" {
		return "", nil
	}
	if legacy && validClientID(value) {
		return value, nil
	}
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return "", ErrInvalid
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || !s.Identity.VerifyBookingQuote(append([]byte("client-search-cursor-v1\x00"), body...), parts[1]) {
		return "", ErrInvalid
	}
	var cursor clientCursor
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&cursor); err != nil || cursor.Scope != scope || !validClientID(cursor.After) {
		return "", ErrInvalid
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return "", ErrInvalid
	}
	return cursor.After, nil
}

// SearchClients applies filters before the 50-row page boundary. Pagination is
// stable ascending-ID keyset pagination; a refresh sees new rows before a cursor.
func (s Store) SearchClients(ctx context.Context, actor int64, in ClientSearch) (ClientList, error) {
	out := ClientList{Items: []Client{}}
	if utf8.RuneCountInString(in.Query) > 100 || len(in.Cursor) > 512 || (in.ID != "" && (!validClientID(in.ID) || strings.TrimSpace(in.Query) != "" || in.Cursor != "")) {
		return out, ErrInvalid
	}
	for _, r := range in.Query {
		if unicode.IsControl(r) {
			return out, ErrInvalid
		}
	}
	if in.Archived == "" {
		in.Archived = "all"
	}
	if in.Archived != "all" && in.Archived != "active" && in.Archived != "archived" {
		return out, ErrInvalid
	}
	query := normalizeClientQuery(in.Query)
	var phoneKey []byte
	invalidPhone := false
	scopeQuery := "name:" + query
	if phoneQuery(query) {
		phone, err := identity.Phone(query)
		if err != nil {
			invalidPhone = true // Partial phone is an honest empty result, not fuzzy lookup.
		} else {
			phoneKey, _, err = s.Identity.ProtectContact(phone)
			if err != nil {
				return out, err
			}
			query, scopeQuery = "", "phone:"+phone
		}
	}
	scope := s.clientCursorScope(actor, scopeQuery, in.Archived)
	after, err := s.decodeClientCursor(in.Cursor, scope, query == "" && phoneKey == nil && in.Archived == "all" && in.ID == "")
	if err != nil {
		return out, err
	}
	if invalidPhone {
		return out, nil
	}
	statement, args := clientSearchSQL(actor, after, in.Archived, query, phoneKey, in.ID)
	rows, err := s.DB.Query(ctx, statement, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Client
		var encrypted []byte
		if err = rows.Scan(&c.ID, &c.Name, &encrypted, &c.Version, &c.Archived); err != nil {
			return out, err
		}
		c.Phone, err = s.Identity.ReadContact(encrypted)
		if err != nil {
			return out, err
		}
		out.Items = append(out.Items, c)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	if len(out.Items) > 50 {
		out.Items = out.Items[:50]
		body, _ := json.Marshal(clientCursor{After: out.Items[49].ID, Scope: scope})
		out.Next = base64.RawURLEncoding.EncodeToString(body) + "." + s.Identity.SignBookingQuote(append([]byte("client-search-cursor-v1\x00"), body...))
	}
	return out, nil
}

func clientSearchSQL(actor int64, after, archived, query string, phoneKey []byte, id string) (string, []any) {
	statement := `SELECT c.id,c.name,c.phone_cipher,c.version,c.archived FROM shop_clients c WHERE c.business_id=(SELECT id FROM businesses WHERE owner_id=$1) AND c.id>$2 AND ($3::text='all' OR c.archived=($3='archived'))`
	args := []any{actor, after, archived}
	if id != "" {
		statement += ` AND c.id=$4`
		args = append(args, id)
	} else if phoneKey != nil {
		statement += ` AND c.phone_key=$4`
		args = append(args, phoneKey)
	} else if query != "" {
		statement += ` AND strpos(trim(regexp_replace(lower(translate(c.name,$4,$5)),' +',' ','g')),$6)>0`
		args = append(args, clientFoldFrom, clientFoldTo, query)
	}
	return statement + ` ORDER BY c.id LIMIT 51`, args
}
