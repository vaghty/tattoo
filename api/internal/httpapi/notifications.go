package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterNotifications(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	s := a.Shop
	a.RegisterPrivateBookingDetails(mux)
	var mu sync.Mutex
	connections := map[string]int{}
	for _, realm := range []string{"provider", "customer"} {
	failure := func(w http.ResponseWriter, r *http.Request, e error) {
		if errors.Is(e, identity.ErrRate) || errors.Is(e, identity.ErrSession) {
			a.fail(w, r, e)
		} else {
			shopFail(w, r, e)
		}
	}
	mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/"+realm+"/"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			session, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, session)
		})))
	}
	mount("GET", "notifications", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var before int64
		var e error
		if v := r.URL.Query().Get("before"); v != "" {
			before, e = strconv.ParseInt(v, 10, 64)
			if e != nil || before < 1 {
				failure(w, r, shop.ErrInvalid)
				return
			}
		}
		unread := r.URL.Query().Get("unread")
		if unread != "" && unread != "0" && unread != "1" {
			failure(w, r, shop.ErrInvalid)
			return
		}
		out, e := s.RealmNotifications(r.Context(), realm, session.Principal, before, unread == "1")
		if e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "notifications/read", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			IDs []string `json:"ids"`
			All bool     `json:"all"`
		}
		if !Decode(w, r, &in) {
			return
		}
		count, e := s.RealmReadNotifications(r.Context(), realm, session.Principal, in.IDs, in.All)
		if e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, 200, map[string]int{"unread_count": count})
	})
	mount("POST", "notifications/ack", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
 var in struct { IDs []string `json:"ids"`; Installation string `json:"installation_id"` }
 if !Decode(w,r,&in) {return}
 count,e:=s.AcknowledgeNotifications(r.Context(),session,in.Installation,in.IDs)
 if e!=nil {failure(w,r,e);return}
 JSON(w,200,map[string]int64{"acknowledged":count})
 })
	mount("GET", "notification-devices", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		devices, e := s.NotificationDevices(r.Context(), session)
		if e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, 200, map[string]any{"mock_enabled": s.NotificationMock, "remote_enabled": a.Push != nil, "devices": devices})
	})
	mount("POST", "notification-devices", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in shop.NotificationDevice
		if !Decode(w, r, &in) {
			return
		}
		if e := s.RegisterNotificationDevice(r.Context(), session, in); e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, 200, map[string]bool{"registered": true})
	})
	mount("DELETE", "notification-devices", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			InstallationID string `json:"installation_id"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if e := s.DeleteNotificationDevice(r.Context(), session, in.InstallationID); e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, 200, map[string]bool{"registered": false})
	})
	if realm == "provider" {
	mount("POST", "notifications/test", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, e := s.MockNotification(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"))
		if e != nil {
			failure(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	}
	mount("GET", "notifications/stream", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		mu.Lock()
		if connections[realm+":"+strconv.FormatInt(session.Principal, 10)] >= 6 {
			mu.Unlock()
			a.fail(w, r, identity.ErrRate)
			return
		}
		connections[realm+":"+strconv.FormatInt(session.Principal, 10)]++
		mu.Unlock()
		defer func() {
			mu.Lock()
			connections[realm+":"+strconv.FormatInt(session.Principal, 10)]--
			if connections[realm+":"+strconv.FormatInt(session.Principal, 10)] == 0 {
				delete(connections, realm+":"+strconv.FormatInt(session.Principal, 10))
			}
			mu.Unlock()
		}()
		rc := http.NewResponseController(w)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Accel-Buffering", "no")
		write := func(message string) bool {
			if e := rc.SetWriteDeadline(time.Now().Add(10 * time.Second)); e != nil {
				return false
			}
			if _, e := fmt.Fprint(w, message); e != nil {
				return false
			}
			if e := rc.Flush(); e != nil {
				return false
			}
			return rc.SetWriteDeadline(time.Time{}) == nil
		}
		if !write("retry: 5000\n\n") {
			return
		}
		last := ""
		poll := time.NewTicker(3 * time.Second)
		defer poll.Stop()
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()
		lifetime := time.NewTimer(10 * time.Minute)
		defer lifetime.Stop()
		for {
			current, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if e != nil || current.Principal != session.Principal {
				write("event: session-expired\ndata: {}\n\n")
				return
			}
			revision, e := s.RealmNotificationRevision(r.Context(), realm, session.Principal)
			if e != nil {
				return
			}
			if revision != last {
				payload, _ := json.Marshal(map[string]string{"revision": revision})
				if !write("event: invalidate\ndata: " + string(payload) + "\n\n") {
					return
				}
				last = revision
			}
			select {
			case <-r.Context().Done():
				return
			case <-lifetime.C:
				return
			case <-poll.C:
			case <-heartbeat.C:
				if !write(": heartbeat\n\n") {
					return
				}
			}
		}
	})
	}
}
