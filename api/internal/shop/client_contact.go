package shop

import (
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/postgres"
)

type ClientProfile struct {
	Email          string `json:"email"`
	AlternatePhone string `json:"alternate_phone"`
	Company        string `json:"company"`
	Address        string `json:"address"`
	Birthday       string `json:"birthday"`
	Description    string `json:"description"`
}
type ClientContactInput struct {
	Name    string        `json:"name"`
	Phone   string        `json:"phone"`
	Profile ClientProfile `json:"profile"`
}
type ClientActivity struct {
	Kind string    `json:"kind"`
	At   time.Time `json:"created_at"`
}

func validContactText(value string, limit int, multiline bool) bool {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > limit {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) && !(multiline && (r == '\n' || r == '\t')) {
			return false
		}
	}
	return true
}
func validClientProfile(p ClientProfile) bool {
	if !validContactText(p.Email, 254, false) || !validContactText(p.AlternatePhone, 40, false) || !validContactText(p.Company, 100, false) || !validContactText(p.Address, 500, true) || !validContactText(p.Description, 1000, true) {
		return false
	}
	if p.Email != "" {
		address, err := mail.ParseAddress(p.Email)
		if err != nil || address.Address != p.Email {
			return false
		}
	}
	if p.AlternatePhone != "" {
		for _, r := range p.AlternatePhone {
			if !unicode.IsDigit(r) && !strings.ContainsRune("+()- .", r) {
				return false
			}
		}
	}
	if p.Birthday != "" {
		at, err := time.Parse("2006-01-02", p.Birthday)
		if err != nil || at.Format("2006-01-02") != p.Birthday || at.Year() < 1900 || at.After(time.Now().In(Tehran)) {
			return false
		}
	}
	return true
}

// This edits only the owner's CRM contact, never the customer's login/profile.
// The combined update gives a single version and exact-command recovery path.
func (s Store) SaveClientContact(ctx context.Context, actor int64, key, id string, version int64, in ClientContactInput) (postgres.Result, error) {
	if !validClientID(id) || version < 1 || !validText(in.Name, 100, true) || !validClientProfile(in.Profile) {
		return postgres.Result{}, ErrInvalid
	}
	pk, phone, err := s.Identity.ProtectContact(in.Phone)
	if err != nil {
		return postgres.Result{}, ErrInvalid
	}
	encoded, err := json.Marshal(in)
	if err != nil {
		return postgres.Result{}, err
	}
	return s.command(ctx, actor, key, "client.contact", struct {
		ID      string
		Version int64
		Digest  string
	}{id, version, s.Identity.ClientNoteDigest("contact-v1\x00" + string(encoded))}, func(tx pgx.Tx) (any, error) {
		var business string
		var current int64
		err := tx.QueryRow(ctx, `SELECT c.business_id,c.version FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE b.owner_id=$1 AND c.id=$2 FOR UPDATE OF c`, actor, id).Scan(&business, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMissing
		}
		if err != nil {
			return nil, err
		}
		if current != version {
			return nil, ErrStale
		}
		body, _ := json.Marshal(in.Profile)
		cipher, err := s.Identity.ProtectClientProfile(business, id, body)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `UPDATE shop_clients SET name=$3,phone_key=$4,phone_cipher=$5,profile_cipher=$6,version=version+1 WHERE business_id=$1 AND id=$2`, business, id, in.Name, pk, phone, cipher)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return nil, ErrContact
		}
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "version": current + 1}, event(ctx, tx, actor, business, "client.contact.saved", id)
	})
}
