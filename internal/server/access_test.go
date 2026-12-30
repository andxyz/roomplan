package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestKnownHost(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost:7666":      true,
		"127.0.0.1:7666":      true,
		"[::1]:7666":          true,
		"192.168.1.20:7666":   true,
		"Sams-Mac.local:7666": true,
		"sams-mac.home:7666":  true,
		"sams-mac":            true,

		"evil.example:7666":          false,
		"localhost.evil.example":     false,
		"127.0.0.1.evil.example":     false,
		"sams-mac.evil.example:7666": false,
		"":                           false,
	} {
		if got := knownHost(host, "Sams-Mac.home"); got != want {
			t.Errorf("%q: got %t, want %t", host, got, want)
		}
	}
	if knownHost("", "") {
		t.Error("an empty host passes on a computer without a name")
	}
}

func TestRequestsFromOtherSites(t *testing.T) {
	handler := newServer(t).Handler()
	for _, c := range []struct {
		name, method, host string
		headers            map[string]string
		want               int
	}{
		{"own page", "POST", "localhost:7666", map[string]string{"Origin": "http://localhost:7666", "Sec-Fetch-Site": "same-origin"}, http.StatusBadRequest},
		{"other site", "POST", "localhost:7666", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"other site in an old browser", "POST", "localhost:7666", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		{"other name for this computer", "GET", "evil.example:7666", nil, http.StatusForbidden},
	} {
		r := httptest.NewRequest(c.method, "/api/rooms", nil)
		r.Host = c.host
		for name, value := range c.headers {
			r.Header.Set(name, value)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: got status %d, want %d", c.name, w.Code, c.want)
		}
	}
}
