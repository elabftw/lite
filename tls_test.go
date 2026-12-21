// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInstanceTransport(t *testing.T) {
	t.Setenv("http_proxy", "")
	if err := validateInstanceURL("https://example.org/lab"); err != nil {
		t.Fatal(err)
	}
	if err := validateInstanceURL("http://localhost:8080"); (err != nil) != requireVerifiedHTTPS {
		t.Fatalf("unexpected HTTP validation result: %v", err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	// Simulate a saved connection with verification disabled.
	client := elabftwHTTPClient(false, false)
	defer client.CloseIdleConnections()
	resp, err := client.Get(server.URL)
	if resp != nil {
		resp.Body.Close()
	}
	if (err != nil) != requireVerifiedHTTPS {
		t.Fatalf("unexpected self-signed certificate result: %v", err)
	}
}

func TestInstanceRedirects(t *testing.T) {
	if !requireVerifiedHTTPS {
		t.Skip("release policy only")
	}
	check := elabftwHTTPClient(false, true).CheckRedirect
	if check == nil {
		t.Fatal("missing redirect policy")
	}
	original := httptest.NewRequest(http.MethodGet, "https://example.org/api/v2/info", nil)
	via := []*http.Request{original}
	for _, target := range []string{"http://example.org/", "https://other.example.org/", "https://example.org:8443/"} {
		if check(httptest.NewRequest(http.MethodGet, target, nil), via) == nil {
			t.Errorf("accepted redirect to %s", target)
		}
	}
	if err := check(httptest.NewRequest(http.MethodGet, "https://example.org/next", nil), via); err != nil {
		t.Fatal(err)
	}
}
