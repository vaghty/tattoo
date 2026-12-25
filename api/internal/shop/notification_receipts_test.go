package shop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestNotificationReceiptSessionExpiresWhileLocked(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	if !strings.Contains(dsn, "@127.0.0.1:") || !strings.Contains(dsn, "/barbers_test?") {
		t.Fatal("disposable loopback database required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc, err := identity.New(db, bytes.Repeat([]byte{25}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	svc.UseTestCode("123456")
	for offset, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			phone := fmt.Sprintf("+989%09d", (time.Now().UnixNano()+int64(offset))%1_000_000_000)
			challenge, e := svc.Request(ctx, realm, phone, phone)
			if e != nil {
				t.Fatal(e)
			}
			session, e := svc.Verify(ctx, realm, challenge.ID, "123456")
			if e != nil {
				t.Fatal(e)
			}
			install := identity.NewID("install")
			var gen, id int64
			e = db.QueryRow(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,$2,$3,'fcm',$4,true) RETURNING generation`, install, realm, session.ID, "receipt-synthetic-"+realm).Scan(&gen)
			if e != nil {
				t.Fatal(e)
			}
			table, column, _ := notificationTable(realm)
			e = db.QueryRow(ctx, "INSERT INTO "+table+"("+column+",kind,title,body,href,event_key) VALUES($1,'appointment.confirmed','test','test','/', $2) RETURNING id", session.Principal, identity.NewID("event")).Scan(&id)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, session.ID); e != nil {
				t.Fatal(e)
			}
			holder, e := db.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer holder.Rollback(context.Background())
			var holderPID int32
			e = holder.QueryRow(ctx, `SELECT pg_backend_pid() FROM auth_sessions WHERE id=$1 FOR UPDATE`, session.ID).Scan(&holderPID)
			if e != nil {
				t.Fatal(e)
			}
			type result struct {
				count int64
				e     error
			}
			done := make(chan result, 1)
			s := Store{DB: db}
			go func() {
				n, e := s.AcknowledgeBindingNotifications(ctx, session, install, []string{fmt.Sprint(id)}, &gen)
				done <- result{n, e}
			}()
			deadline := time.Now().Add(1500 * time.Millisecond)
			for {
				var waiting bool
				e = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, holderPID).Scan(&waiting)
				if e != nil {
					t.Fatal(e)
				}
				if waiting {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("ack never blocked on actual row")
				}
				time.Sleep(10 * time.Millisecond)
			}
			for {
				var expired bool
				e = db.QueryRow(ctx, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, session.ID).Scan(&expired)
				if e != nil {
					t.Fatal(e)
				}
				if expired {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if e = holder.Commit(ctx); e != nil {
				t.Fatal(e)
			}
			r := <-done
			if !errors.Is(r.e, identity.ErrSession) || r.count != 0 {
				t.Errorf("expired receipt admitted: %d %v", r.count, r.e)
			}
			var count int
			e = db.QueryRow(ctx, `SELECT count(*) FROM notification_receipts WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&count)
			if e != nil || count != 0 {
				t.Errorf("expired receipt durable count=%d %v", count, e)
			}
		})
	}
}
