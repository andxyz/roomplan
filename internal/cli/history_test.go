package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/store"
)

func TestHistory(t *testing.T) {
	t.Setenv("ROOMPLAN_DB", filepath.Join(t.TempDir(), "roomplan.db"))
	solveAndSave(t, copyExample(t))
	history := func(args ...string) string {
		t.Helper()
		out, _, err := run(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	if out := history("history", "list"); !regexp.MustCompile(`\n1 +2027-01 +Winter trip +k7m2xq +20`).MatchString(out) {
		t.Errorf("list:\n%s", out)
	}

	solved, err := os.ReadFile("testdata/solve.txt")
	if err != nil {
		t.Fatal(err)
	}
	rooms, _, _ := strings.Cut(strings.TrimPrefix(string(solved), "Seed k7m2xq\n"), "\nRepeated pairs")
	if out, want := history("history", "show", "1"), "2027-01 Winter trip, seed k7m2xq\n"+rooms; out != want {
		t.Errorf("show: got\n%s\nwant\n%s", out, want)
	}
	if out := history("history", "show", "1", "--format", "json"); strings.Contains(out, "repeats") {
		t.Errorf("show has repeats, but the store does not know them:\n%s", out)
	}

	if out := history("history", "pairs", "avery"); !strings.Contains(out, "\n1      Avery, Gray\n") || strings.Count(out, "Avery") != 4 {
		t.Errorf("pairs:\n%s", out)
	}
	var pairs []store.PairCount
	if err := json.Unmarshal([]byte(history("history", "pairs", "--format", "json")), &pairs); err != nil || len(pairs) != 46 {
		t.Errorf("pairs: got %d pairs and error %v, want 46 pairs", len(pairs), err)
	}

	if out := history("__complete", "history", "show", ""); !strings.Contains(out, "1\t2027-01 Winter trip\n") {
		t.Errorf("completion of show:\n%s", out)
	}
	if out := history("__complete", "history", "pairs", ""); !strings.HasPrefix(out, "Avery\nBlake\n") {
		t.Errorf("completion of pairs:\n%s", out)
	}
}

func TestHistoryWithoutAStoreMakesNoFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, _, err := run(t, "history", "list"); err == nil {
		t.Error("got no error")
	}
	if _, _, err := run(t, "__complete", "history", "show", ""); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat("roomplan.db"); err == nil {
		t.Error("history made a store")
	}
}
