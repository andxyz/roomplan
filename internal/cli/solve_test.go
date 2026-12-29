package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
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
	out, _, err := run(t, "solve", examplePlan)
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
	out, _, err := runWithInput(t, string(text), "solve", "-", "--format", "json")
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
