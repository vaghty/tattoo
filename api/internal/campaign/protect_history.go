package campaign

import (
	"context"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

// ProtectHistory is restartable and bounded. It changes payload storage only;
// local IDs, segments, opt-out links, delivery and financial history stay intact.
func (s *Store) ProtectHistory(ctx context.Context) error {
	for {
		changed := 0
		e := postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
			rows, e := tx.Query(ctx, `SELECT id,campaign_id,client_id,message FROM sms_recipients WHERE body_cipher IS NULL AND message<>'' ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 100`)
			if e != nil {
				return e
			}
			type item struct {
				id                     int64
				campaign, client, text string
			}
			items := []item{}
			for rows.Next() {
				var x item
				if e = rows.Scan(&x.id, &x.campaign, &x.client, &x.text); e != nil {
					rows.Close()
					return e
				}
				items = append(items, x)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return e
			}
			for _, x := range items {
				cipher, e := s.Identity.ProtectSMS("campaign:"+x.campaign+":"+x.client, x.text)
				if e != nil {
					return e
				}
				if _, e = tx.Exec(ctx, `UPDATE sms_recipients SET body_cipher=$2,message='' WHERE id=$1`, x.id, cipher); e != nil {
					return e
				}
				changed++
			}
			rows, e = tx.Query(ctx, `SELECT id,message FROM sms_campaigns WHERE message_cipher IS NULL AND message<>'' ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 100`)
			if e != nil {
				return e
			}
			type draft struct{ id, text string }
			drafts := []draft{}
			for rows.Next() {
				var x draft
				if e = rows.Scan(&x.id, &x.text); e != nil {
					rows.Close()
					return e
				}
				drafts = append(drafts, x)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return e
			}
			for _, x := range drafts {
				cipher, e := s.Identity.ProtectSMS("draft:"+x.id, x.text)
				if e != nil {
					return e
				}
				if _, e = tx.Exec(ctx, `UPDATE sms_campaigns SET message_cipher=$2,message='' WHERE id=$1`, x.id, cipher); e != nil {
					return e
				}
				changed++
			}
			return nil
		})
		if e != nil {
			return e
		}
		if changed == 0 {
			return nil
		}
	}
}
