package smsverifykit

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifyResponse(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"accepted", `{"Code":"OK","Model":{"VerifyResult":"PASS"}}`, true},
		{"rejected", `{"Code":"OK","Model":{"VerifyResult":"FAIL"}}`, false},
		{"service error", `{"Code":"ERROR","Model":{"VerifyResult":"PASS"}}`, false},
		{"missing model", `{"Code":"OK"}`, false},
		{"missing result", `{"Code":"OK","Model":{}}`, false},
		{"wrong type", `{"Code":"OK","Model":{"VerifyResult":true}}`, false},
		{"invalid JSON", `not-json`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("Action") != "CheckSmsVerifyCode" {
					t.Error("unexpected verification action")
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			got := NewClient(Config{Endpoint: srv.URL}).Verify("10000000000", "0000")
			if got.OK != tc.want || got.Pass != tc.want {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}
