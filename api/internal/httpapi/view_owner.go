package httpapi

import (
	"net/http"
	"vaghty.com/barbers/internal/identity"
)

// Optional display proof only. Never used to authorize a request. Exactly two
// authenticated GET success paths opt in; old clients incur no extra query.
func (a Auth) attestViewOwner(w http.ResponseWriter, r *http.Request, s identity.Session) {
	if r.Method != http.MethodGet || r.Header.Get("X-Vaghty-View") != "summary" || s.Realm != "customer" {
		return
	}
	if id, err := a.Service.CustomerViewOwner(r.Context(), s); err == nil && id != "" {
		w.Header().Set("X-Vaghty-View-Owner", id)
	}
}
