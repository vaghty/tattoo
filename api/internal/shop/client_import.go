package shop

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

const MaxContactImportBatch = 100

type ClientImportInput struct {
	Contacts []ClientContactInput `json:"contacts"`
}
type ClientImportItem struct {
	Index  int    `json:"index"`
	Status string `json:"status"`
	ID     string `json:"id,omitempty"`
	Reason string `json:"reason,omitempty"`
}
type ClientImportResult struct {
	Items      []ClientImportItem `json:"items"`
	Created    int                `json:"created"`
	Existing   int                `json:"existing"`
	Duplicates int                `json:"duplicates"`
	Invalid    int                `json:"invalid"`
}

// Bounded, insert-only batches. Reimports cannot overwrite provider aliases,
// private details, archived state, notes or consent. No identity or SMS is made.
func (s Store) ImportClients(ctx context.Context, actor int64, key string, in ClientImportInput) (postgres.Result, error) {
	if len(in.Contacts) == 0 || len(in.Contacts) > MaxContactImportBatch {
		return postgres.Result{}, ErrInvalid
	}
	body, err := json.Marshal(in)
	if err != nil {
		return postgres.Result{}, err
	}
	return s.command(ctx, actor, key, "client.import", s.Identity.ClientNoteDigest("import-v1\x00"+string(body)), func(tx pgx.Tx) (any, error) {
		w, err := read(ctx, tx, actor, true)
		if err != nil {
			return nil, err
		}
		if w.ID == "" {
			return nil, ErrIncomplete
		}
		out := ClientImportResult{Items: make([]ClientImportItem, len(in.Contacts))}
		var ids, names []string
		var keys, phones, profiles [][]byte
		first := map[string]int{}
		rowKeys := make([]string, len(in.Contacts))
		for i, c := range in.Contacts {
			item := ClientImportItem{Index: i, Status: "invalid"}
			pk, phone, e := s.Identity.ProtectContact(c.Phone)
			switch {
			case !validText(c.Name, 100, true):
				item.Reason = "invalid_name"
			case e != nil:
				item.Reason = "invalid_phone"
			case !validClientProfile(c.Profile):
				item.Reason = "invalid_details"
			default:
				rowKeys[i] = string(pk)
				if _, ok := first[string(pk)]; ok {
					item.Status = "duplicate"
					out.Duplicates++
				} else {
					first[string(pk)] = i
					id := identity.NewID("cli")
					profile, _ := json.Marshal(c.Profile)
					protected, e := s.Identity.ProtectClientProfile(w.ID, id, profile)
					if e != nil {
						return nil, e
					}
					ids = append(ids, id)
					names = append(names, c.Name)
					keys = append(keys, pk)
					phones = append(phones, phone)
					profiles = append(profiles, protected)
					item.Status = "existing"
				}
			}
			if item.Status == "invalid" {
				out.Invalid++
			}
			out.Items[i] = item
		}
		if len(ids) == 0 {
			return out, nil
		}
		// Two set-based queries regardless of batch size. A concurrent customer
		// booking can win a unique phone; it is reported as existing, not replaced.
		rows, err := tx.Query(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher,profile_cipher)
 SELECT v.id,$1,v.name,v.phone_key,v.phone_cipher,v.profile_cipher
 FROM unnest($2::text[],$3::text[],$4::bytea[],$5::bytea[],$6::bytea[]) AS v(id,name,phone_key,phone_cipher,profile_cipher)
 ON CONFLICT(business_id,phone_key) DO NOTHING RETURNING id,phone_key`, w.ID, ids, names, keys, phones, profiles)
		if err != nil {
			return nil, err
		}
		created := map[string]bool{}
		var added []string
		for rows.Next() {
			var id string
			var pk []byte
			if err = rows.Scan(&id, &pk); err != nil {
				rows.Close()
				return nil, err
			}
			created[string(pk)] = true
			added = append(added, id)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		rows, err = tx.Query(ctx, `SELECT id,phone_key FROM shop_clients WHERE business_id=$1 AND phone_key=ANY($2::bytea[])`, w.ID, keys)
		if err != nil {
			return nil, err
		}
		found := map[string]string{}
		for rows.Next() {
			var id string
			var pk []byte
			if err = rows.Scan(&id, &pk); err != nil {
				rows.Close()
				return nil, err
			}
			found[string(pk)] = id
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		for i := range out.Items {
			item := &out.Items[i]
			if item.Status == "invalid" {
				continue
			}
			item.ID = found[rowKeys[i]]
			if item.Status == "duplicate" {
				continue
			}
			if created[rowKeys[i]] {
				item.Status = "created"
				out.Created++
			} else {
				out.Existing++
			}
		}
		if len(added) > 0 {
			_, err = tx.Exec(ctx, `INSERT INTO shop_events(business_id,actor_id,kind,resource_id) SELECT $1,$2,'client.imported',unnest($3::text[])`, w.ID, actor, added)
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	})
}
