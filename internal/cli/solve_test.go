package cli

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/solver"
	"github.com/andxyz/roomplan/internal/store"
)

func copyExample(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(examplePlan)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "plan.toml")
	if err := os.WriteFile(path, text, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func filesBeside(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.Name() != filepath.Base(path) {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestSolveText(t *testing.T) {
	out, _, err := run(t, "solve", examplePlan, "--no-history")
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "solve.txt", out)
}

func TestSolveJSONFromStandardInput(t *testing.T) {
	text, err := os.ReadFile(examplePlan)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := runWithInput(t, string(text), "solve", "-", "--format", "json", "--no-history")
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "solve.json", out)
}

func TestSolveShowsRepeatsAndEmptyRooms(t *testing.T) {
	const text = `schema = 1
name = "Pair"
month = "2027-01"
seed = "k7m2xq"
students = ["Avery", "Blake"]
hotels = [
  { name = "First hotel", rooms = [{ size = 2, count = 1 }] },
  { name = "Second hotel", rooms = [{ size = 2, count = 1 }] },
  { name = "Third hotel", rooms = [{ size = 1, count = 3 }] },
]
`
	out, _, err := runWithInput(t, text, "solve", "-")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\n  Second hotel: Avery and Blake (times before: 1)\n", " (1)    empty\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestSolveSeedFlags(t *testing.T) {
	out, _, err := run(t, "solve", examplePlan, "--seed", "000000")
	if err != nil || !strings.HasPrefix(out, "Seed 000000\n") {
		t.Errorf("--seed: got error %v and output:\n%s", err, out)
	}
	out, _, err = run(t, "solve", examplePlan, "--reroll")
	if err != nil || strings.HasPrefix(out, "Seed k7m2xq\n") {
		t.Errorf("--reroll: got error %v and output:\n%s", err, out)
	}
	if _, _, err = run(t, "solve", examplePlan, "--seed", "abc"); err == nil {
		t.Error("--seed abc: got no error")
	}
}

func TestSolveExport(t *testing.T) {
	path := copyExample(t)
	if _, _, err := run(t, "solve", path, "--seed", "000000", "--export"); err != nil {
		t.Fatal(err)
	}
	exported, err := plan.Load(filepath.Join(filepath.Dir(path), "2027-01-roomplan_000000.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if exported.Seed != "000000" || len(exported.Students) != 21 {
		t.Errorf("got plan %+v", exported)
	}
	if _, _, err := run(t, "solve", path, "--seed", "000000", "--export"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("second export: got error %v, want fs.ErrExist", err)
	}
}

func TestSolveSessionRerolls(t *testing.T) {
	path := copyExample(t)
	out, _, err := runInTerminal(t, "r\nr\nq\n", "solve", path)
	if err != nil {
		t.Fatal(err)
	}
	seeds := map[string]bool{}
	for _, seed := range regexp.MustCompile(`Seed \w{6}`).FindAllString(out, -1) {
		seeds[seed] = true
	}
	if len(seeds) != 3 {
		t.Errorf("got seeds %v, want 3 seeds", seeds)
	}
	if files := filesBeside(t, path); len(files) > 0 {
		t.Errorf("the session wrote %v", files)
	}
}

func TestSolveSessionExports(t *testing.T) {
	path := copyExample(t)
	out, _, err := runInTerminal(t, "e\ne\nn\ne\ny\n", "solve", path) // the end of the input also ends the session
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out, "Replace it?"); got != 2 {
		t.Errorf("got %d questions about the existing file, want 2:\n%s", got, out)
	}
	if files := filesBeside(t, path); len(files) != 1 || files[0] != "2027-01-roomplan_k7m2xq.toml" {
		t.Errorf("the session wrote %v", files)
	}
}

func solveAndSave(t *testing.T, path string, flags ...string) map[solver.Pair]bool {
	t.Helper()
	out, _, err := run(t, append([]string{"solve", path, "--save", "--format", "json"}, flags...)...)
	if err != nil {
		t.Fatal(err)
	}
	var outcome struct {
		Saved  bool
		Hotels []solver.Hotel
	}
	if err := json.Unmarshal([]byte(out), &outcome); err != nil || !outcome.Saved {
		t.Fatalf("got error %v and output:\n%s", err, out)
	}
	pairs := map[solver.Pair]bool{}
	for _, h := range outcome.Hotels {
		for _, r := range h.Rooms {
			for i, a := range r.Students {
				for _, b := range r.Students[i+1:] {
					pairs[solver.NewPair(a, b)] = true
				}
			}
		}
	}
	return pairs
}

func savedOutcomes(t *testing.T, db string) []store.Outcome {
	t.Helper()
	s, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	outcomes, err := s.Outcomes()
	if err != nil {
		t.Fatal(err)
	}
	return outcomes
}

func TestSolveAvoidsThePairsOfAnotherPlan(t *testing.T) {
	tripA := copyExample(t)
	p, err := plan.Load(tripA)
	if err != nil {
		t.Fatal(err)
	}
	p.Name = "Spring trip"
	tripB := filepath.Join(filepath.Dir(tripA), "spring.toml")
	if err := p.Save(tripB, false); err != nil {
		t.Fatal(err)
	}
	pairsA, pairsB := solveAndSave(t, tripA), solveAndSave(t, tripB)
	for pair := range pairsB {
		if pairsA[pair] {
			t.Errorf("%v room together on both trips", pair)
		}
	}
}

func TestSecondSolveOfAPlanIgnoresItsOwnOutcome(t *testing.T) {
	path := copyExample(t)
	first := solveAndSave(t, path)
	for pair := range solveAndSave(t, path) {
		if !first[pair] {
			t.Errorf("%v room together only in the second outcome", pair)
		}
	}
	if got := savedOutcomes(t, filepath.Join(filepath.Dir(path), "roomplan.db")); len(got) != 1 {
		t.Errorf("got %d outcomes, want 1", len(got))
	}
}

func TestStorePath(t *testing.T) {
	path := copyExample(t)
	fromEnv, fromFlag := filepath.Join(t.TempDir(), "env.db"), filepath.Join(t.TempDir(), "flag.db")
	t.Setenv("ROOMPLAN_DB", fromEnv)
	solveAndSave(t, path)
	solveAndSave(t, path, "--db", fromFlag)
	for _, db := range []string{fromEnv, fromFlag} {
		if _, err := os.Stat(db); err != nil {
			t.Error(err)
		}
	}
	if files := filesBeside(t, path); len(files) > 0 {
		t.Errorf("found %v beside the plan file", files)
	}
}

func TestSolveSessionSaves(t *testing.T) {
	const exported = "2027-01-roomplan_k7m2xq.toml"
	tests := []struct {
		name, input string
		flags, want []string
	}{
		{"save and export", "s\ny\ny\n", nil, []string{exported, "roomplan.db"}},
		{"save", "s\ny\nn\n", nil, []string{"roomplan.db"}},
		{"no store", "s\nn\nq\n", nil, nil},
		{"no history", "s\nq\n", []string{"--no-history"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := copyExample(t)
			out, _, err := runInTerminal(t, tt.input, append([]string{"solve", path}, tt.flags...)...)
			if err != nil {
				t.Fatal(err)
			}
			if got := filesBeside(t, path); !slices.Equal(got, tt.want) {
				t.Errorf("got files %v, want %v. Output:\n%s", got, tt.want, out)
			}
		})
	}
}

func TestRerollKeepsTheStore(t *testing.T) {
	path := copyExample(t)
	solveAndSave(t, path)
	db := filepath.Join(filepath.Dir(path), "roomplan.db")
	before, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := runInTerminal(t, "r\nr\nq\n", "solve", path); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(db); err != nil || !slices.Equal(after, before) {
		t.Errorf("the session changed the store, error %v", err)
	}
}

func TestSolveFrom(t *testing.T) {
	path := copyExample(t)
	db := filepath.Join(filepath.Dir(path), "roomplan.db")
	if _, _, err := run(t, "solve", path, "--from", "2"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("without a store: got error %v, want fs.ErrNotExist", err)
	}
	solveAndSave(t, path)
	before := savedOutcomes(t, db)[0].Hotels

	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	withoutAvery := strings.Replace(string(text), "  \"Avery\",\n", "", 1)
	if err := os.WriteFile(path, []byte(withoutAvery), 0o644); err != nil {
		t.Fatal(err)
	}
	solveAndSave(t, path, "--from", "2", "--reroll")
	after := savedOutcomes(t, db)[0].Hotels
	if !reflect.DeepEqual(after[0], before[0]) {
		t.Errorf("got hotel 1 %v, want %v", after[0], before[0])
	}
	for _, h := range after[1:] {
		for _, r := range h.Rooms {
			if slices.Contains(r.Students, "Avery") {
				t.Errorf("%s: Avery is in room %d", h.Name, r.Position)
			}
		}
	}

	if _, _, err := run(t, "solve", path, "--from", "4"); err == nil || !strings.Contains(err.Error(), "hotels 1 to 3") {
		t.Errorf("--from 4: got error %v", err)
	}
	other := strings.Replace(withoutAvery, "Winter trip", "Spring trip", 1)
	if _, _, err := runWithInput(t, other, "solve", "-", "--db", db, "--from", "2"); err == nil || !strings.Contains(err.Error(), "does not have the rooms") {
		t.Errorf("plan without a saved outcome: got error %v", err)
	}
}
