package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"strconv"
	"time"
)

const CommercialFinanceMetricsSQL = `SELECT projection FROM subscription_finance_metrics_projection($1,$2,$3,$4)`

var ErrCommercialFinanceMetrics = errors.New("commercial finance metrics evidence unavailable")
var metricAmount = regexp.MustCompile(`^(0|[1-9][0-9]{0,29})$`)

type CommercialFinancialCounts struct {
	SuccessfulSales   int64  `json:"successful_sales"`
	ActiveSubscribers int64  `json:"active_subscribers"`
	GrossCapturedRial string `json:"gross_captured_rial"`
	DiscountsRial     string `json:"discounts_rial"`
}
type CommercialFinancialGroup struct {
	OfferID  string `json:"offer_id"`
	Revision string `json:"revision,omitempty"`
	CommercialFinancialCounts
}
type CommercialFinancialMetrics struct {
	AsOf  time.Time `json:"as_of"`
	Scope string    `json:"scope"`
	CommercialFinancialCounts
	BreakdownComplete bool                       `json:"breakdown_complete"`
	ByOffer           []CommercialFinancialGroup `json:"by_offer"`
	ByRevision        []CommercialFinancialGroup `json:"by_revision"`
}

func validMetricAmount(raw string) (*big.Int, bool) {
	if !metricAmount.MatchString(raw) {
		return nil, false
	}
	n, ok := new(big.Int).SetString(raw, 10)
	return n, ok && new(big.Int).Mod(new(big.Int).Set(n), big.NewInt(10)).Sign() == 0
}
func validFinancialCounts(v CommercialFinancialCounts) bool {
	if v.SuccessfulSales < 0 || v.SuccessfulSales > 9007199254740991 || v.ActiveSubscribers < 0 || v.ActiveSubscribers > v.SuccessfulSales {
		return false
	}
	gross, ok := validMetricAmount(v.GrossCapturedRial)
	if !ok {
		return false
	}
	discounts, ok := validMetricAmount(v.DiscountsRial)
	if !ok {
		return false
	}
	if v.SuccessfulSales == 0 {
		return gross.Sign() == 0 && discounts.Sign() == 0
	}
	return gross.Cmp(new(big.Int).Mul(big.NewInt(v.SuccessfulSales), big.NewInt(10))) >= 0 && new(big.Int).Add(gross, discounts).Cmp(new(big.Int).Mul(big.NewInt(v.SuccessfulSales), big.NewInt(int64(MaxCommercialPriceRial)))) <= 0
}
func ReadCommercialFinanceMetrics(ctx context.Context, q CommercialProjectionQuerier, session string, token, device []byte, idle int64) (CommercialFinancialMetrics, error) {
	fail := func() (CommercialFinancialMetrics, error) {
		return CommercialFinancialMetrics{}, ErrCommercialFinanceMetrics
	}
	if q == nil || len(session) == 0 || len(session) > 128 || len(token) != 32 || len(device) != 32 || idle < 1 || idle > 3600 {
		return fail()
	}
	var raw []byte
	if e := q.QueryRow(ctx, CommercialFinanceMetricsSQL, session, token, device, idle).Scan(&raw); e != nil || len(raw) > 65536 {
		return fail()
	}
	if !exactProjectionFields(raw, []string{"as_of", "scope", "successful_sales", "active_subscribers", "gross_captured_rial", "discounts_rial", "breakdown_complete", "by_offer", "by_revision"}, nil) {
		return fail()
	}
	var out CommercialFinancialMetrics
	// Explicit JSON field names for raw rows; each row gets independent shape validation.
	var fields struct {
		ByOffer    []json.RawMessage `json:"by_offer"`
		ByRevision []json.RawMessage `json:"by_revision"`
	}
	if json.Unmarshal(raw, &out) != nil || json.Unmarshal(raw, &fields) != nil || !validCommercialTime(out.AsOf) || out.Scope != "dynamic_catalogue" || !validFinancialCounts(out.CommercialFinancialCounts) || out.ByOffer == nil || out.ByRevision == nil || len(out.ByOffer) > 100 || len(out.ByRevision) > 100 {
		return fail()
	}
	if !out.BreakdownComplete {
		if len(out.ByOffer) != 0 || len(out.ByRevision) != 0 {
			return fail()
		}
		return out, nil
	}
	// Gross, discount and count are additive across groups; active subscribers
	// are distinct across each scope and need not add to the global unique total.
	offers := map[string]CommercialFinancialGroup{}
	type aggregate struct {
		sales, active   int64
		gross, discount *big.Int
	}
	revise := map[string]*aggregate{}
	for kind, list := range [][]CommercialFinancialGroup{out.ByOffer, out.ByRevision} {
		rawList := fields.ByOffer
		keys := []string{"offer_id", "successful_sales", "active_subscribers", "gross_captured_rial", "discounts_rial"}
		if kind == 1 {
			rawList = fields.ByRevision
			keys = append(keys, "revision")
		}
		seen := map[string]bool{}
		gross, discount := new(big.Int), new(big.Int)
		var sales, active int64
		for i, g := range list {
			id := g.OfferID
			if kind == 1 {
				r, e := strconv.ParseInt(g.Revision, 10, 64)
				if e != nil || r < 1 || strconv.FormatInt(r, 10) != g.Revision {
					return fail()
				}
				id += ":" + g.Revision
			}
			if seen[id] || !commercialID(g.OfferID) || !exactProjectionFields(rawList[i], keys, nil) || !validFinancialCounts(g.CommercialFinancialCounts) || g.SuccessfulSales < 1 || g.SuccessfulSales > out.SuccessfulSales-sales || g.ActiveSubscribers > out.ActiveSubscribers {
				return fail()
			}
			seen[id] = true
			sales += g.SuccessfulSales
			active += g.ActiveSubscribers
			if kind == 0 {
				offers[g.OfferID] = g
			} else {
				base, ok := offers[g.OfferID]
				if !ok || g.ActiveSubscribers > base.ActiveSubscribers {
					return fail()
				}
				a := revise[g.OfferID]
				if a == nil {
					a = &aggregate{gross: new(big.Int), discount: new(big.Int)}
					revise[g.OfferID] = a
				}
				if g.SuccessfulSales > base.SuccessfulSales-a.sales {
					return fail()
				}
				a.sales += g.SuccessfulSales
				a.active += g.ActiveSubscribers
				n, _ := validMetricAmount(g.GrossCapturedRial)
				a.gross.Add(a.gross, n)
				n, _ = validMetricAmount(g.DiscountsRial)
				a.discount.Add(a.discount, n)
			}
			x, _ := validMetricAmount(g.GrossCapturedRial)
			gross.Add(gross, x)
			x, _ = validMetricAmount(g.DiscountsRial)
			discount.Add(discount, x)
		}
		if sales != out.SuccessfulSales || active < out.ActiveSubscribers || gross.String() != out.GrossCapturedRial || discount.String() != out.DiscountsRial {
			return fail()
		}
	}
	for id, g := range offers {
		a := revise[id]
		if a == nil || a.sales != g.SuccessfulSales || a.active < g.ActiveSubscribers || a.gross.String() != g.GrossCapturedRial || a.discount.String() != g.DiscountsRial {
			return fail()
		}
	}
	return out, nil
}
