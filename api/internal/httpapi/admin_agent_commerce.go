package httpapi

import (
	"encoding/json"
	"net/http"
	"vaghty.com/barbers/internal/money"
)

func (a *Admin) registerAgentCommerce(mount func(string, string, string, http.HandlerFunc)) {
	mount("GET", "/agent/referrals", "agent.links.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.AgentReferrals(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]any{"items": out})
	})
	mount("POST", "/agent/referrals", "agent.links.read", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.CreateAgentReferral(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in.Code)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/agent/wallet", "agent.payouts.read", func(w http.ResponseWriter, r *http.Request) {
		id, e := a.Service.AgentFinanceActor(r.Context(), adminPrincipal(r), false)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		out, e := a.Service.Finance.Wallet(r.Context(), "provider", id)
		if e != nil {
			moneyFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/agent/identity", "agent.payouts.read", func(w http.ResponseWriter, r *http.Request) {
		var in money.Identity
		if !Decode(w, r, &in) {
			return
		}
		id, e := a.Service.AgentFinanceActor(r.Context(), adminPrincipal(r), true)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		out, e := a.Service.Finance.SubmitKYC(r.Context(), id, r.Header.Get("Idempotency-Key"), in)
		if e != nil {
			moneyFail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("POST", "/agent/withdraw", "agent.payouts.read", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Amount string `json:"amount_rial"`
		}
		if !Decode(w, r, &in) {
			return
		}
		id, e := a.Service.AgentFinanceActor(r.Context(), adminPrincipal(r), true)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		out, e := a.Service.Finance.Withdraw(r.Context(), id, r.Header.Get("Idempotency-Key"), in.Amount)
		if e != nil {
			moneyFail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
