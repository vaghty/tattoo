package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestPublicUsernameStaticShell(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real Postgres needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	service, err := identity.New(db, bytes.Repeat([]byte{57}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, err := service.Request(ctx, "provider", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := service.Verify(ctx, "provider", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	id := identity.NewID("biz")
	var username string
	if err = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true) RETURNING username`, id, session.Principal).Scan(&username); err != nil {
		t.Fatal(err)
	}
	alias := "old_" + username[7:]
	if _, err = db.Exec(ctx, `INSERT INTO business_usernames(username,business_id) VALUES($1,$2)`, alias, id); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err = os.Mkdir(filepath.Join(directory, "business"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "business", "index.html"), []byte("public-profile-shell"), 0600); err != nil {
		t.Fatal(err)
	}
	store := &shop.Store{DB: db, Identity: service}
	handler := routes(func(context.Context) error { return nil }, directory, &httpapi.Auth{Service: service, Shop: store, Origin: "https://app.test"})
	for _, tc := range []struct {
		path   string
		status int
	}{{"/business/@" + username, 200}, {"/business/%40" + username, 200}, {"/business/@" + username + "/", 307}, {"/business/@" + alias, 307}, {"/business/@unknown_handle", 404}, {"/business/@" + username + "/private", 404}, {"/v1/unknown", 404}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
		if tc.status == 200 && w.Body.String() != "public-profile-shell" {
			t.Fatal("incorrect shell")
		}
		if tc.status == 307 && w.Header().Get("Location") != "/business/@"+username {
			t.Fatal("incorrect canonical redirect")
		}
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{username, alias} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/business/@"+name, nil))
		if w.Code != 404 {
			t.Fatal("unpublished route exposed", w.Code)
		}
	}
}
