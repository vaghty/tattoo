package httpapi

import (
	"encoding/json"
	"net/http"
	staff "vaghty.com/barbers/internal/admin"
)

func (a *Admin) registerManagement(mount func(string, string, string, http.HandlerFunc)) {
	a.registerAgentCommerce(mount)
	a.registerSubscriptionCommerce(mount)
	mount("PATCH", "/businesses/{id}/profile", "businesses.profile.write", func(w http.ResponseWriter, r *http.Request) {
		if !a.ProfileCorrectionsEnabled {
			Fail(w, r, 503, "admin.profile_disabled", "ویرایش پروفایل در این محیط فعال نیست.")
			return
		}
		var in staff.ProfileCorrection
		if !Decode(w, r, &in) {
			return
		}
		out, err := a.Service.CorrectProfile(r.Context(), adminPrincipal(r), r.PathValue("id"), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if err != nil {
			a.fail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/businesses/{id}/subscriptions", "subscription.read", func(w http.ResponseWriter, r *http.Request) {
		out, err := a.Service.GrantHistory(r.Context(), adminPrincipal(r), r.PathValue("id"), r.URL.Query().Get("cursor"), RequestID(r.Context()))
		if err != nil {
			a.fail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/businesses/{id}/pro-grants", "businesses.manage", func(w http.ResponseWriter, r *http.Request) {
		var in staff.ProGrantInput
		if !Decode(w, r, &in) {
			return
		}
		out, err := a.Service.GrantPro(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), r.PathValue("id"), RequestID(r.Context()), in)
		if err != nil {
			a.fail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/management/stats", "businesses.manage", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.ManagementStats(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})

	mount("POST", "/auth/password/change", "", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Current string `json:"current_password"`
			Next    string `json:"new_password"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if e := a.Service.ChangePassword(r.Context(), adminPrincipal(r), in.Current, in.Next, RequestID(r.Context())); e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]bool{"changed": true})
	})
	mount("GET", "/agents", "agents.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.Agents(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]any{"items": out})
	})
	mount("POST", "/agents", "agents.manage", func(w http.ResponseWriter, r *http.Request) {
		var in staff.StaffInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.SaveAgent(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/agent/overview", "agent.overview.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.AgentOverview(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/businesses/{id}/workspace", "businesses.manage", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.BusinessWorkspace(r.Context(), adminPrincipal(r), r.PathValue("id"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/businesses/manage", "businesses.manage", func(w http.ResponseWriter, r *http.Request) {
		var in staff.BusinessInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.ManageBusiness(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("POST", "/customers/manage", "customers.manage", func(w http.ResponseWriter, r *http.Request) {
		var in staff.CustomerInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.ManageCustomer(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
