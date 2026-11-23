package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMonitoringSamples(t *testing.T) {
	for _, tc := range []struct {
		name, body    string
		present, fail bool
	}{
		{"ok", `{"status":"success","data":{"resultType":"vector","result":[{"value":[1,"0.125"]}]}}`, true, false},
		{"quiet", `{"status":"success","data":{"resultType":"vector","result":[{"value":[1,"NaN"]}]}}`, false, false},
		{"missing", `{"status":"success","data":{"resultType":"vector","result":[]}}`, false, false},
		{"broken", `{}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("query") != monitoringQueries["p95"] {
					t.Error("unexpected query")
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			v, ok, err := monitoringSample(context.Background(), server.Client(), server.URL, monitoringQueries["p95"])
			if (err != nil) != tc.fail || ok != tc.present || ok && v != 0.125 {
				t.Fatalf("sample=%v present=%v err=%v", v, ok, err)
			}
		})
	}
}
