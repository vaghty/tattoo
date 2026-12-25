package sms

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const fixturePhone = "09123456001"

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}
func wire(status int, body string) Transport {
	return Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return response(status, body), nil
	})}}
}

func TestSendRejectsAmbiguousResponseIdentity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"missing receptor", 200, `{"return":{"status":200},"entries":[{"messageid":37,"status":1}]}`},
		{"different receptor", 200, `{"return":{"status":200},"entries":[{"messageid":37,"status":1,"receptor":"09123456002"}]}`},
		{"nonpositive ID", 200, `{"return":{"status":200},"entries":[{"messageid":0,"status":10,"receptor":"09123456001"}]}`},
		{"negative vendor cost", 200, `{"return":{"status":200},"entries":[{"messageid":37,"status":10,"receptor":"09123456001","cost":-1}]}`},
		{"HTTP failure contradicts vendor retry", 503, `{"return":{"status":418},"entries":null}`},
		{"HTTP failure contradicts vendor rejected", 500, `{"return":{"status":411},"entries":null}`},
		{"HTTP error success envelope", 503, `{"return":{"status":200},"entries":[{"messageid":37,"status":1,"receptor":"09123456001"}]}`},
		{"error envelope contains accepted message", 200, `{"return":{"status":418},"entries":[{"messageid":37,"status":1,"receptor":"09123456001"}]}`},
		{"trailing envelope", 200, `{"return":{"status":418}} {"return":{"status":200}}`},
		{"over-limit trailing padding", 200, `{"return":{"status":200},"entries":[{"messageid":37,"status":1,"receptor":"09123456001"}]}` + strings.Repeat(" ", 2<<20)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := wire(tc.status, tc.body).Send(context.Background(), 17, fixturePhone, "سلام")
			if !errors.Is(err, ErrUnavailable) || d.ID != 0 || d.State != "" {
				t.Fatal("ambiguous response was finalized", d.State, d.ID, err)
			}
		})
	}
}
func TestSendCorrelatesDocumentedIranMobileEncodings(t *testing.T) {
	for _, echoed := range []string{"09123456001", "+989123456001", "00989123456001", "9123456001"} {
		t.Run(echoed, func(t *testing.T) {
			d, e := wire(200, `{"return":{"status":200},"entries":[{"messageid":37,"status":1,"receptor":"`+echoed+`","cost":0}]}`).Send(context.Background(), 17, fixturePhone, "سلام")
			if e != nil || d.ID != 37 || d.State != "accepted" || d.Cost == nil || *d.Cost != 0 {
				t.Fatal("valid correlated result lost", d.State, d.ID, e)
			}
		})
	}
}
func TestExplicitConsistentVendorRejectionsKeepExistingPolicy(t *testing.T) {
	for _, tc := range []struct {
		http, vendor int
		want         string
	}{{418, 418, "retry"}, {200, 418, "retry"}, {451, 451, "retry"}, {411, 411, "rejected"}} {
		body := `{"return":{"status":` + strconv.Itoa(tc.vendor) + `},"entries":null}`
		d, e := wire(tc.http, body).Send(context.Background(), 17, fixturePhone, "سلام")
		if e != nil || d.State != tc.want {
			t.Fatal(tc, d.State, e)
		}
	}
}
func TestOTPRejectsMissingOrWrongEchoAndNeverResends(t *testing.T) {
	for _, entry := range []string{
		`{"messageid":37,"status":5}`,
		`{"messageid":37,"status":5,"receptor":"09123456002"}`,
		`{"messageid":37,"status":5,"receptor":"09123456001","cost":-1}`,
	} {
		calls := 0
		sender := Kavenegar{Key: "fixture", Template: "approved", DomainTemplate: "approved-bound", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if !strings.HasSuffix(r.URL.Path, "/verify/lookup.json") {
				t.Fatal("not lookup")
			}
			return response(200, `{"return":{"status":200},"entries":[`+entry+`]}`), nil
		})}}
		err := sender.SendForOrigin(context.Background(), fixturePhone, "012345", "https://vaghty.com")
		if !errors.Is(err, ErrDelivery) || calls != 1 {
			t.Fatal("uncorrelated OTP accepted or reattempted", err, calls)
		}
	}
}
func TestSingleStatusRequiresExactIdentity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		external int64
		entry    string
	}{
		{"different external", 37, `{"messageid":38,"status":10}`},
		{"conflicting local in known result", 37, `{"messageid":37,"localid":"18","status":10}`},
		{"different local", 0, `{"messageid":37,"localid":"18","status":10}`},
		{"missing local", 0, `{"messageid":37,"status":10}`},
		{"invalid vendor ID", 0, `{"messageid":0,"localid":"17","status":10}`},
		{"invalid local JSON", 0, `{"messageid":37,"localid":{"id":"17"},"status":10}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, e := wire(200, `{"return":{"status":200},"entries":[`+tc.entry+`]}`).Status(context.Background(), 17, tc.external)
			if !errors.Is(e, ErrUnavailable) || d.ID != 0 || d.State != "" {
				t.Fatal("wrong status identity finalized", d.ID, d.State, e)
			}
		})
	}
}
func TestStatusPreservesCorrectKnownAndLocalMappings(t *testing.T) {
	for _, tc := range []struct {
		external int64
		entry    string
		want     string
	}{
		{37, `{"messageid":37,"status":10}`, "delivered"},
		{0, `{"messageid":37,"localid":"17","status":4}`, "accepted"},
		{0, `{"messageid":37,"localid":17,"status":100}`, "unknown"},
		{0, `{"messageid":37,"localid":17,"status":10}`, "delivered"},
	} {
		d, e := wire(200, `{"return":{"status":200},"entries":[`+tc.entry+`]}`).Status(context.Background(), 17, tc.external)
		if e != nil || d.ID != 37 || d.State != tc.want {
			t.Fatal("valid inquiry result lost", d.ID, d.State, e)
		}
	}
}
func TestStatusManyQuarantinesDuplicatesAndCrossGroupConflicts(t *testing.T) {
	items := []Inquiry{{Local: 1, External: 51}, {Local: 2}, {Local: 3}, {Local: 4}, {Local: 5}, {Local: 6}, {Local: 7}, {Local: 8, External: 58}, {Local: 9, External: 59}}
	calls := 0
	tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if e := r.ParseForm(); e != nil {
			t.Fatal(e)
		}
		if strings.HasSuffix(r.URL.Path, "/sms/status.json") {
			if r.Form.Get("messageid") != "51,58,59" {
				t.Fatal("wrong known ids")
			}
			return response(200, `{"return":{"status":200},"entries":[{"messageid":59,"status":10},{"messageid":51,"status":10},{"messageid":58,"localid":123,"status":10}]}`), nil
		}
		if !strings.HasSuffix(r.URL.Path, "/sms/statuslocalmessageid.json") || r.Form.Get("localid") != "2,3,4,5,6,7" {
			t.Fatal("wrong unknown ids")
		}
		return response(200, `{"return":{"status":200},"entries":[
			{"messageid":53,"localid":"3","status":10},
			{"messageid":52,"localid":"2","status":4},
			{"messageid":53,"localid":"2","status":10},
			{"messageid":54,"localid":"4","status":10},
			{"messageid":0,"localid":"5","status":10},
			{"messageid":51,"localid":"6","status":10},
			{"messageid":54,"localid":"99","status":4},
			{"messageid":57,"localid":"7","status":4}
		]}`), nil
	})}}
	got, e := tr.StatusMany(context.Background(), items)
	// Local 2 duplicated, contaminates vendor 53 and local 3;
	// foreign local 99 contradicts local 4, local 5 has zero ID,
	// local 6 conflicts with known 1, known 8 has mismatched local.
	if e != nil || calls != 2 || len(got) != 2 || got[7].ID != 57 || got[9].ID != 59 {
		t.Fatal("unsafe or lost batch outcomes", got, calls, e)
	}
}
func TestStatusManyInvalidInputNeverCallsTransport(t *testing.T) {
	for _, items := range [][]Inquiry{
		{{Local: 0}}, {{Local: -1}}, {{Local: 1, External: -1}}, {{Local: 1}, {Local: 1, External: 2}}, {{Local: 1, External: 2}, {Local: 2, External: 2}},
	} {
		calls := 0
		tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
			calls++
			return response(200, `{"return":{"status":200},"entries":[]}`), nil
		})}}
		_, e := tr.StatusMany(context.Background(), items)
		if !errors.Is(e, ErrUnavailable) || calls != 0 {
			t.Fatal("invalid batch made request", calls, e)
		}
	}
}
func TestInjectedClientCannotFollowCredentialBearingRedirect(t *testing.T) {
	calls := 0
	tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			x := response(307, `{}`)
			x.Header.Set("Location", "https://untrusted.invalid/capture")
			return x, nil
		}
		// This fake transport never emits network I/O; any second request is failure.
		return response(200, `{"return":{"status":200},"entries":[{"messageid":37,"status":1,"receptor":"09123456001"}]}`), nil
	})}}
	if _, e := tr.Send(context.Background(), 17, fixturePhone, "سلام"); !errors.Is(e, ErrUnavailable) || calls != 1 {
		t.Fatal("redirect followed", calls, e)
	}
}
func TestMalformedDestinationNeverReachesBillableEndpoint(t *testing.T) {
	for _, phone := range []string{"", "09123456001,09123456002", "02112345678", "0912345600a", "091234560010"} {
		calls := 0
		tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
			calls++
			return response(200, `{"return":{"status":200},"entries":[]}`), nil
		})}}
		d, e := tr.Send(context.Background(), 17, phone, "سلام")
		if e != nil || d.State != "rejected" || d.Code != 411 || calls != 0 {
			t.Fatal("invalid destination not rejected locally", d.State, d.Code, calls, e)
		}
		if _, e = tr.lookupOTP(context.Background(), phone, "012345", "approved", ""); !errors.Is(e, ErrUnavailable) || calls != 0 {
			t.Fatal("invalid OTP destination reached transport", calls, e)
		}
	}
}

func TestKnownRosterFencesVendorIDWhenKnownInquiryOmitsIt(t *testing.T) {
	calls := 0
	tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if strings.HasSuffix(r.URL.Path, "/sms/status.json") {
			return response(200, `{"return":{"status":200},"entries":[]}`), nil
		}
		return response(200, `{"return":{"status":200},"entries":[{"messageid":37,"localid":18,"status":10},{"messageid":39,"localid":19,"status":4}]}`), nil
	})}}
	got, e := tr.StatusMany(context.Background(), []Inquiry{{Local: 17, External: 37}, {Local: 18}, {Local: 19}})
	if e != nil || calls != 2 || len(got) != 1 || got[19].ID != 39 {
		t.Fatal("omitted known identity leaked to unresolved local", got, calls, e)
	}
}

func TestSendSegmentAndLocalIDBoundsBeforeSubmission(t *testing.T) {
	for _, tc := range []struct {
		id   int64
		body string
		want int
	}{{0, "سلام", 400}, {-1, "سلام", 400}, {17, strings.Repeat("😀", 1100), 413}, {17, string([]byte{0xff}), 413}, {17, strings.Repeat("ا", 1801), 413}} {
		calls := 0
		tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
			calls++
			return response(200, `{"return":{"status":200},"entries":[]}`), nil
		})}}
		d, e := tr.Send(context.Background(), tc.id, fixturePhone, tc.body)
		if e != nil || d.State != "rejected" || d.Code != tc.want || calls != 0 {
			t.Fatal("unsafe local payload was submitted", d.State, d.Code, calls, e)
		}
	}
}

func TestSegmentAccountingUsesConservativeUTF16Boundary(t *testing.T) {
	for _, tc := range []struct {
		body  string
		count int
	}{{"", 0}, {"ا", 1}, {strings.Repeat("ا", 70), 1}, {strings.Repeat("ا", 71), 2}, {strings.Repeat("ا", 134), 2}, {strings.Repeat("ا", 135), 3}, {strings.Repeat("😀", 35), 1}, {strings.Repeat("😀", 36), 2}, {strings.Repeat("ا", 68) + "\n\u200c", 1}, {strings.Repeat("ا", 68) + "\n\u200chttps://vaghty.com", 2}} {
		if got := Segments(tc.body); got != tc.count {
			t.Fatal("wrong segment count", got, tc.count)
		}
	}
}

func TestBatchKnownAndLocalInquiryBoundaryAndReordering(t *testing.T) {
	items := make([]Inquiry, 500)
	for i := range items {
		items[i] = Inquiry{Local: int64(i + 1)}
	}
	calls := 0
	tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if e := r.ParseForm(); e != nil {
			t.Fatal(e)
		}
		n := strings.Split(r.Form.Get("localid"), ",")
		if len(n) != 500 || n[0] != "1" || n[499] != "500" {
			t.Fatal("wrong inquiry boundary")
		}
		// Reverse order, omit most rows, preserve 64-bit IDs without float rounding.
		return response(200, `{"return":{"status":200},"entries":[{"messageid":9007199254740993,"localid":"500","status":10},{"messageid":41,"localid":1,"status":4}]}`), nil
	})}}
	got, e := tr.StatusMany(context.Background(), items)
	if e != nil || calls != 1 || len(got) != 2 || got[500].ID != 9007199254740993 || got[1].ID != 41 {
		t.Fatal("reordered partial results not independently preserved", got, e, calls)
	}
	tooMany := append(items, Inquiry{Local: 501})
	if _, e := tr.StatusMany(context.Background(), tooMany); !errors.Is(e, ErrUnavailable) || calls != 1 {
		t.Fatal("overbound request reached transport", e, calls)
	}
}

func TestContradictoryJSONFieldsDoNotBecomeAcceptedOrRetry(t *testing.T) {
	for _, body := range []string{
		`{"return":{"status":200},"return":{"status":418},"entries":null}`,
		`{"return":{"Status":200,"status":418},"entries":null}`,
		`{"return":{"status":418},"entries":[{"messageid":37,"status":1,"receptor":"09123456001"}],"entries":null}`,
		`{"return":{"status":200},"entries":[{"messageid":37,"messageid":38,"status":10,"receptor":"09123456001"}]}`,
		`{"return":{"status":200},"entries":[{"messageid":37,"status":10,"receptor":"09123456002","Receptor":"09123456001"}]}`,
		`{"return":{"ſtatus":200,"status":418},"entries":null}`,
	} {
		d, e := wire(200, body).Send(context.Background(), 17, fixturePhone, "سلام")
		if !errors.Is(e, ErrUnavailable) || d.ID != 0 || d.State != "" {
			t.Fatal("contradictory JSON accepted", d.ID, d.State, e)
		}
	}
}

func TestUnknownBalanceIsNotZero(t *testing.T) {
	for _, raw := range []string{"{}", `{"remaincredit":null}`, "null"} {
		n, e := wire(200, `{"return":{"status":200},"entries":`+raw+`}`).Balance(context.Background())
		if !errors.Is(e, ErrUnavailable) || n != 0 {
			t.Fatal("missing balance presented as factual", n, e)
		}
	}
	n, e := wire(200, `{"return":{"status":200},"entries":{"remaincredit":0}}`).Balance(context.Background())
	if e != nil || n != 0 {
		t.Fatal("observed zero balance lost", n, e)
	}
}

// Independent reviewer regression: cross-group contradictory explicit ownership.
func TestIndependentStatusManyQuarantineContradictoryExplicitLocalAcrossGroups(t *testing.T) {
	for _, tc := range []struct{ name, known, unknown string }{
		{"known entry claims unresolved requested local",
			`{"return":{"status":200},"entries":[{"messageid":51,"localid":"2","status":10}]}`,
			`{"return":{"status":200},"entries":[{"messageid":52,"localid":"2","status":10},{"messageid":53,"localid":"3","status":4}]}`},
		{"unrequested external row claims unresolved local",
			`{"return":{"status":200},"entries":[{"messageid":51,"localid":"1","status":10},{"messageid":99,"localid":"2","status":10}]}`,
			`{"return":{"status":200},"entries":[{"messageid":52,"localid":"2","status":10},{"messageid":53,"localid":"3","status":4}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				calls++
				if strings.HasSuffix(req.URL.Path, "/status.json") {
					return response(200, tc.known), nil
				}
				return response(200, tc.unknown), nil
			})}}
			out, err := tr.StatusMany(context.Background(), []Inquiry{{Local: 1, External: 51}, {Local: 2}, {Local: 3}})
			if err != nil || calls != 2 || out[3].ID != 53 {
				t.Fatalf("expected uncontaminated local 3: out=%+v calls=%d err=%v", out, calls, err)
			}
			if d, ok := out[2]; ok {
				t.Fatalf("local 2 finalized vendor %d from contradictory two explicitly attributed vendor IDs", d.ID)
			}
		})
	}
}

func TestUnexpectedLocalGroupClaimQuarantinesKnownRoster(t *testing.T) {
	tr := Transport{Key: "fixture", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/status.json") {
			return response(200, `{"return":{"status":200},"entries":[{"messageid":37,"status":10}]}`), nil
		}
		return response(200, `{"return":{"status":200},"entries":[{"messageid":38,"localid":17,"status":10},{"messageid":39,"localid":18,"status":4}]}`), nil
	})}}
	got, e := tr.StatusMany(context.Background(), []Inquiry{{Local: 17, External: 37}, {Local: 18}})
	if e != nil || len(got) != 1 || got[18].ID != 39 {
		t.Fatal("unexpected local-group claim did not quarantine known local", got, e)
	}
}
