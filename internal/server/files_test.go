package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(s *Server, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+path, nil))
	return w
}

func TestFiles(t *testing.T) {
	s := newServer(t)
	s.Files = fstest.MapFS{
		"200.html":                {Data: []byte("the page")},
		"_app/version.json":       {Data: []byte("{}")},
		"_app/immutable/start.js": {Data: []byte("the script")},
	}
	const always, year = "no-cache", "public, max-age=31536000, immutable"
	for _, c := range []struct {
		path, body, contentType, cache string
	}{
		{"/", "the page", "text/html", always},
		{"/students", "the page", "text/html", always},
		{"/_app/version.json", "{}", "application/json", always},
		{"/_app/immutable/start.js", "the script", "text/javascript", year},
	} {
		w := get(s, c.path)
		if w.Code != http.StatusOK || w.Body.String() != c.body {
			t.Errorf("%s: got status %d and %q", c.path, w.Code, w.Body)
		}
		if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, c.contentType) {
			t.Errorf("%s: got the type %q", c.path, got)
		}
		if got := w.Header().Get("Cache-Control"); got != c.cache {
			t.Errorf("%s: got the cache rule %q", c.path, got)
		}
	}
	for _, path := range []string{"/_app/immutable/missing.js", "/_app/immutable", "/api/missing"} {
		if w := get(s, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d", path, w.Code)
		}
	}
}

func TestNoFiles(t *testing.T) {
	s := newServer(t)
	if w := get(s, "/"); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "mise run web_build") {
		t.Errorf("got status %d and %q", w.Code, w.Body)
	}
	if w := get(s, "/api/version"); w.Code != http.StatusOK {
		t.Errorf("the version: got status %d", w.Code)
	}
}
