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
	for _, format := range []string{"text", "json"} {
		out, _, err := runWithInput(t, text, "solve", "-", "--no-history", "--format", format)
		if err != nil {
			t.Fatal(err)
		}
		golden(t, "repeats."+format, out)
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
	if exported.Seed != "000000" || len(exported.Students) != 21 || len(exported.Hotels[2].Outcome) != 7 {
		t.Errorf("got plan %+v", exported)
	}
	if _, _, err := run(t, "solve", path, "--seed", "000000", "--export"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("second export: got error %v, want fs.ErrExist", err)
	}
}

func TestExportHoldsTheRooms(t *testing.T) {
	path := copyExample(t)
	if _, _, err := run(t, "solve", path, "--no-history", "--export"); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(filepath.Dir(path), "2027-01-roomplan_k7m2xq.toml"))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "../../../testdata/example-rooms.toml", string(text))
}

func TestSolveSessionRerolls(t *testing.T) {
	path := copyExample(t)
	solveAndSave(t, path)
	db := filepath.Join(filepath.Dir(path), "roomplan.db")
	before, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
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
	if after, err := os.ReadFile(db); err != nil || !slices.Equal(after, before) {
		t.Errorf("the session changed the store, error %v", err)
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

func TestSolveFrom(t *testing.T) {
	path := copyExample(t)
	db := filepath.Join(filepath.Dir(path), "roomplan.db")
	if _, _, err := run(t, "solve", path, "--from", "2"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("without a store: got error %v, want fs.ErrNotExist", err)
	}
	solveAndSave(t, path)
	before, err := readStore(db, (*store.Store).Outcomes)
	if err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	withoutAvery := strings.Replace(string(text), "  \"Avery\",\n", "", 1)
	if err := os.WriteFile(path, []byte(withoutAvery), 0o644); err != nil {
		t.Fatal(err)
	}
	solveAndSave(t, path, "--from", "2", "--reroll")
	after, err := readStore(db, (*store.Store).Outcomes)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after[0].Hotels[0], before[0].Hotels[0]) {
		t.Errorf("got hotel 1 %v, want %v", after[0].Hotels[0], before[0].Hotels[0])
	}
	for _, h := range after[0].Hotels[1:] {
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

func loadRoomsExample(t *testing.T) *plan.Plan {
	t.Helper()
	p, err := plan.Load("../../testdata/example-rooms.toml")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func solvePlan(t *testing.T, p *plan.Plan, db string, flags ...string) []solver.Hotel {
	t.Helper()
	path := filepath.Join(t.TempDir(), "plan.toml")
	if err := p.Save(path, false); err != nil {
		t.Fatal(err)
	}
	out, _, err := run(t, append([]string{"solve", path, "--db", db, "--format", "json"}, flags...)...)
	if err != nil {
		t.Fatal(err)
	}
	var outcome struct{ Hotels []solver.Hotel }
	if err := json.Unmarshal([]byte(out), &outcome); err != nil {
		t.Fatal(err)
	}
	return outcome.Hotels
}

func checkRooms(t *testing.T, got solver.Hotel, want plan.Hotel, same bool) {
	t.Helper()
	outcome := plan.Outcome{}
	for _, r := range got.Rooms {
		outcome = append(outcome, r.Students)
	}
	if reflect.DeepEqual(outcome, want.Outcome) != same {
		t.Errorf("%s: got rooms %v, and the file has %v. Want the same rooms: %v", got.Name, outcome, want.Outcome, same)
	}
}

func TestSolveKeepsTheRoomsOfTheFile(t *testing.T) {
	db := filepath.Join(t.TempDir(), "roomplan.db")
	other := loadRoomsExample(t)
	other.Name = "Autumn trip"
	solvePlan(t, other, db, "--save") // the pairs of the file are now in the history of another trip
	p := loadRoomsExample(t)
	for i, h := range solvePlan(t, p, db) {
		checkRooms(t, h, p.Hotels[i], true)
	}
}

func TestSolveMakesNewRoomsFromTheFirstOutcomeThatDoesNotFit(t *testing.T) {
	p := loadRoomsExample(t)
	slices.Reverse(p.Hotels[0].Outcome[:10]) // other rooms than the solver makes for this seed
	slices.Reverse(p.Hotels[2].Outcome)
	p.Hotels[1].Outcome = p.Hotels[1].Outcome[1:]
	for i, h := range solvePlan(t, p, filepath.Join(t.TempDir(), "roomplan.db")) {
		checkRooms(t, h, p.Hotels[i], i == 0)
	}
}

func TestSolveKeepsAStayedHotel(t *testing.T) {
	db := filepath.Join(t.TempDir(), "roomplan.db")
	p := loadRoomsExample(t)
	p.Hotels[0].Stayed = true
	p.Students = p.Students[1:] // Avery goes home
	for _, flags := range [][]string{nil, {"--reroll"}, {"--seed", "000000"}} {
		hotels := solvePlan(t, p, db, flags...)
		checkRooms(t, hotels[0], p.Hotels[0], true)
		for i, h := range hotels[1:] {
			checkRooms(t, h, p.Hotels[i+1], false)
			for _, r := range h.Rooms {
				if slices.Contains(r.Students, "Avery") {
					t.Errorf("%v: Avery is in room %d of %s", flags, r.Position, h.Name)
				}
			}
		}
	}
}

func TestNewSeedKeepsNoOtherRooms(t *testing.T) {
	p := loadRoomsExample(t)
	for i, h := range solvePlan(t, p, filepath.Join(t.TempDir(), "roomplan.db"), "--reroll") {
		checkRooms(t, h, p.Hotels[i], false)
	}
}

func TestFromKeepsTheRoomsOfTheFile(t *testing.T) {
	p := loadRoomsExample(t)
	db := filepath.Join(t.TempDir(), "roomplan.db") // it does not exist, so the rooms come from the file
	hotels := solvePlan(t, p, db, "--from", "2", "--reroll")
	checkRooms(t, hotels[0], p.Hotels[0], true)
	checkRooms(t, hotels[1], p.Hotels[1], false)
}

func TestSessionRerollKeepsOnlyTheStayedHotels(t *testing.T) {
	p := loadRoomsExample(t)
	p.Hotels[0].Stayed = true
	path := filepath.Join(t.TempDir(), "plan.toml")
	if err := p.Save(path, false); err != nil {
		t.Fatal(err)
	}
	if out, _, err := runInTerminal(t, "r\ne\nq\n", "solve", path, "--no-history"); err != nil {
		t.Fatalf("%v. Output:\n%s", err, out)
	}
	exported, err := plan.Load(filepath.Join(filepath.Dir(path), filesBeside(t, path)[0]))
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range exported.Hotels {
		if h.Stayed != (i == 0) || reflect.DeepEqual(h.Outcome, p.Hotels[i].Outcome) != (i == 0) {
			t.Errorf("got hotel %d: %+v", i+1, h)
		}
	}
}

func TestSaveFollowsANewName(t *testing.T) {
	path := copyExample(t)
	dir := filepath.Dir(path)
	if _, _, err := run(t, "solve", path, "--save", "--export"); err != nil {
		t.Fatal(err)
	}
	exported := filepath.Join(dir, "2027-01-roomplan_k7m2xq.toml")
	p, err := plan.Load(exported)
	if err != nil {
		t.Fatal(err)
	}
	if p.SavedAs == nil || *p.SavedAs != p.Trip() {
		t.Fatalf("got saved_as %v", p.SavedAs)
	}
	first := p.Hotels[0].Outcome

	p.Name, p.Hotels[0].Outcome, p.Hotels[1].Outcome, p.Hotels[2].Outcome = "Ski trip", nil, nil, nil
	if err := p.Save(exported, true); err != nil {
		t.Fatal(err)
	}
	out, _, err := run(t, "solve", exported, "--format", "json")
	if err != nil || !strings.Contains(out, `"saved": false`) {
		t.Errorf("a renamed trip must not count as saved. Got error %v and output:\n%s", err, out)
	}
	solveAndSave(t, exported)
	saved, err := readStore(filepath.Join(dir, "roomplan.db"), (*store.Store).Outcomes)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || saved[0].ID != 1 || saved[0].Name != "Ski trip" {
		t.Errorf("got outcomes %+v", saved)
	}
	for i, r := range saved[0].Hotels[0].Rooms { // the same seed gives the same rooms, because the trip does not avoid its own pairs
		if !slices.Equal(r.Students, first[i]) {
			t.Errorf("got room %v, want %v", r, first[i])
		}
	}
}

func TestSavedField(t *testing.T) {
	path := copyExample(t)
	for _, tt := range []struct {
		flags []string
		want  bool
	}{
		{nil, false},
		{[]string{"--save"}, true},
		{nil, true},
		{[]string{"--reroll"}, false},
		{[]string{"--no-history"}, false},
	} {
		out, _, err := run(t, append([]string{"solve", path, "--format", "json"}, tt.flags...)...)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(out, `"saved": true`); got != tt.want {
			t.Errorf("solve %v: got saved %v, want %v", tt.flags, got, tt.want)
		}
	}
}

func TestExportHoldsTheStayedHotel(t *testing.T) {
	path := copyExample(t)
	solveAndSave(t, path)
	if _, _, err := run(t, "solve", path, "--from", "2", "--export"); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(filepath.Dir(path), "2027-01-roomplan_k7m2xq.toml"))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "../../../testdata/example-stayed.toml", string(text))
}
