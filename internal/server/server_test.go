package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/cli"
	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/solver"
)

type answer struct { // the JSON of each route
	Version  string         `json:"version"`
	Plan     plan.Plan      `json:"plan"`
	Problems []string       `json:"problems"`
	Seed     string         `json:"seed"`
	Saved    bool           `json:"saved"`
	Hotels   []solver.Hotel `json:"hotels"`
	Lines    []string       `json:"lines"`
}

func newServer(t *testing.T) *Server {
	t.Helper()
	return &Server{DB: filepath.Join(t.TempDir(), "roomplan.db")}
}

func call(t *testing.T, s *Server, method, path string, body any) (int, answer) {
	t.Helper()
	text, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(string(text))))
	var a answer
	if w.Header().Get("Content-Type") == "application/json" {
		if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
			t.Fatalf("%v in:\n%s", err, w.Body)
		}
	}
	return w.Code, a
}

func example(t *testing.T, file string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("../../testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func examplePlan(t *testing.T, file string) *plan.Plan {
	t.Helper()
	p, err := plan.Read(strings.NewReader(example(t, file)))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func wantLines(t *testing.T, status int, a answer, want string) {
	t.Helper()
	if status != http.StatusUnprocessableEntity || len(a.Lines) != 1 || !strings.HasPrefix(a.Lines[0], want) {
		t.Errorf("got status %d with the lines %q, want 422 with one line %q", status, a.Lines, want)
	}
}

func TestVersion(t *testing.T) {
	if status, a := call(t, newServer(t), "GET", "/api/version", nil); status != http.StatusOK || !strings.HasPrefix(a.Version, "roomplan ") {
		t.Errorf("got status %d and version %q", status, a.Version)
	}
}

func TestRead(t *testing.T) {
	s, text := newServer(t), example(t, "example.toml")
	read := func(text string) (int, answer) {
		t.Helper()
		return call(t, s, "POST", "/api/read", map[string]string{"text": text})
	}

	status, a := read(text)
	if status != http.StatusOK || len(a.Plan.Students) != 21 || len(a.Plan.Hotels) != 3 || len(a.Problems) != 0 {
		t.Errorf("example: got status %d and %+v", status, a)
	}

	status, a = read(strings.Replace(text, `"Blake"`, `"Avery"`, 1))
	if want := []string{`student "Avery" is in the list more than once`}; status != http.StatusOK || !reflect.DeepEqual(a.Problems, want) {
		t.Errorf("repeated name: got status %d and the problems %q", status, a.Problems)
	}

	status, a = read("schema = 1\nname = Winter\n")
	wantLines(t, status, a, "toml: line 2")
}

func TestRooms(t *testing.T) {
	s := newServer(t)
	rooms := func(p *plan.Plan, action string) (int, answer) {
		t.Helper()
		return call(t, s, "POST", "/api/rooms", map[string]any{"plan": p, "action": action})
	}

	status, a := rooms(examplePlan(t, "example.toml"), "show")
	if status != http.StatusOK || a.Saved || a.Seed != "k7m2xq" {
		t.Errorf("show: got status %d, saved %t and seed %q", status, a.Saved, a.Seed)
	}
	for i, h := range examplePlan(t, "example-rooms.toml").Hotels {
		var got plan.Outcome
		for _, r := range a.Hotels[i].Rooms {
			got = append(got, r.Students)
		}
		if !reflect.DeepEqual(got, h.Outcome) {
			t.Errorf("%s: got %v, want %v", h.Name, got, h.Outcome)
		}
	}
	if _, err := os.Stat(s.DB); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("show made a history store: %v", err)
	}

	status, a = rooms(examplePlan(t, "example.toml"), "reshuffle")
	if status != http.StatusOK || a.Seed == "k7m2xq" || !regexp.MustCompile(`^[a-z0-9]{6}$`).MatchString(a.Seed) {
		t.Errorf("reshuffle: got status %d and seed %q", status, a.Seed)
	}

	if status, a = rooms(examplePlan(t, "example.toml"), "save"); status != http.StatusOK || !a.Saved {
		t.Errorf("save: got status %d and saved %t", status, a.Saved)
	}
	if list, err := cli.Run(strings.NewReader(""), "history", "list", "--db", s.DB); err != nil || !strings.Contains(string(list), "Winter trip") {
		t.Errorf("history after save: %v\n%s", err, list)
	}

	short := examplePlan(t, "example.toml")
	short.Hotels[2].Rooms[0].Count = 6
	status, a = rooms(short, "show")
	wantLines(t, status, a, `hotel "Third hotel" has 18 beds for 21 students`)

	if status, _ = rooms(examplePlan(t, "example.toml"), "delete"); status != http.StatusBadRequest {
		t.Errorf("unknown action: got status %d", status)
	}
}

func TestBadRequests(t *testing.T) {
	s := newServer(t)
	for _, c := range []struct {
		method, path string
		body         any
		want         int
	}{
		{"POST", "/api/read", []int{1}, http.StatusBadRequest},
		{"POST", "/api/read", map[string]string{"text": strings.Repeat("#", 1<<20)}, http.StatusBadRequest},
		{"GET", "/api/rooms", nil, http.StatusNotFound},
		{"GET", "/api/missing", nil, http.StatusNotFound},
	} {
		if status, _ := call(t, s, c.method, c.path, c.body); status != c.want {
			t.Errorf("%s %s: got status %d, want %d", c.method, c.path, status, c.want)
		}
	}
}
