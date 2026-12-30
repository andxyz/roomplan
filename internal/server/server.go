package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/andxyz/roomplan/internal/cli"
	"github.com/andxyz/roomplan/internal/plan"
)

type Server struct {
	DB string // the file of the history store

	command sync.Mutex // held while a command runs, because the history store is one file
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/version", s.version)
	mux.HandleFunc("POST /api/read", s.read)
	mux.HandleFunc("POST /api/rooms", s.rooms)
	mux.Handle("GET /api/", http.NotFoundHandler())
	mux.HandleFunc("GET /", s.file)
	return checkHost(http.NewCrossOriginProtection().Handler(mux))
}

func Version() string {
	out, _ := cli.Run(strings.NewReader(""), "version") // the command has no error
	return strings.TrimSpace(string(out))
}

func (s *Server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": Version()})
}

func (s *Server) file(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "This program has no web app in it.", http.StatusNotFound)
}

func (s *Server) read(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	out, err := s.run(strings.NewReader(body.Text), "validate", "-", "--format", "json")
	if len(out) > 0 {
		err = nil // a plan with problems gives JSON and an error, and the JSON has the problems
	}
	writeAnswer(w, out, err)
}

var actionFlags = map[string][]string{"show": {}, "reshuffle": {"--reroll"}, "save": {"--save"}}

func (s *Server) rooms(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Plan   plan.Plan `json:"plan"`
		Action string    `json:"action"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	flags, ok := actionFlags[body.Action]
	if !ok {
		http.Error(w, "the action is show, reshuffle or save", http.StatusBadRequest)
		return
	}
	var file bytes.Buffer
	if err := body.Plan.Write(&file); err != nil {
		writeProblem(w, err)
		return
	}
	args := slices.Concat([]string{"solve", "-", "--format", "json", "--db", s.DB}, flags)
	out, err := s.run(&file, args...)
	writeAnswer(w, out, err)
}

func (s *Server) run(in io.Reader, args ...string) ([]byte, error) {
	s.command.Lock()
	defer s.command.Unlock()
	return cli.Run(in, args...)
}

func readJSON(w http.ResponseWriter, r *http.Request, body any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(body); err != nil {
		http.Error(w, "the request is not JSON of at most 1 MB", http.StatusBadRequest)
		return false
	}
	return true
}

func writeAnswer(w http.ResponseWriter, out []byte, err error) {
	if err != nil {
		writeProblem(w, err)
		return
	}
	writeJSON(w, http.StatusOK, json.RawMessage(out))
}

func writeProblem(w http.ResponseWriter, err error) { // the page shows these lines to the teacher
	lines := strings.Split(strings.TrimSpace(err.Error()), "\n")
	lines = slices.DeleteFunc(lines, func(line string) bool { return line == "standard input is not a valid plan file:" })
	writeJSON(w, http.StatusUnprocessableEntity, map[string][]string{"lines": lines})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
