package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOfflineListAttestsOnlyOwnPublicCustomerID(t *testing.T) {
	f := newSecurityFixture(t)
	for _, tc := range []struct {
		path, realm string
		optIn, want bool
	}{
		{"/v1/customer/bookings", "customer", true, true},
		{"/v1/customer/booking-requests?cursor=", "customer", true, true},
		{"/v1/customer/bookings", "customer", false, false},
		{"/v1/customer/profile", "customer", true, false},
		{"/v1/provider/booking-requests", "provider", true, false},
		{"/v1/customer/bookings", "provider", true, false},
		{"/v1/customer/bookings", "", true, false},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.path, nil).WithContext(f.ctx)
		if current, ok := f.sessions[tc.realm]; ok {
			r.AddCookie(&http.Cookie{Name: tc.realm + "_session", Value: current.Access})
		}
		if tc.optIn {
			r.Header.Set("X-Vaghty-View", "summary")
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		proof := w.Header().Get("X-Vaghty-View-Owner")
		if tc.want && (w.Code != 200 || proof == "" || proof != f.profiles["customer"].ID) {
			t.Fatalf("%s status=%d; wrong/missing public actor", tc.path, w.Code)
		}
		if !tc.want && proof != "" {
			t.Fatalf("%s unexpected owner header", tc.path)
		}
	}
}
