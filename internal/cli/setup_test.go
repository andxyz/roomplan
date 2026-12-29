package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/roster"
)

func runSetup(t *testing.T, answers ...string) (p *plan.Plan, out string) {
	t.Helper()
	out, _, err := runInTerminal(t, strings.Join(answers, "\n")+"\n", "setup")
	if err != nil {
		t.Fatalf("%v. Output:\n%s", err, out)
	}
	files, _ := filepath.Glob("*-roomplan_*.toml")
	if len(files) != 1 {
		t.Fatalf("got plan files %v, want 1. Output:\n%s", files, out)
	}
	if p, err = plan.Load(files[0]); err != nil {
		t.Fatal(err)
	}
	return p, out
}

func TestSetupWithTypedAnswers(t *testing.T) {
	t.Chdir(t.TempDir())
	p, out := runSetup(t,
		"", "Winter trip", "January", "2027-01",
		"", "Avery", "avery", "Blake", "Casey", "",
		"", "First hotel", "1x2", "First hotel", "one", "First hotel", "1x2, 1x1", "Second hotel", "1x3", "",
		"n",
	)
	want := &plan.Plan{
		Schema:   1,
		Name:     "Winter trip",
		Month:    "2027-01",
		Seed:     p.Seed,
		Students: plan.Students{"Avery", "Blake", "Casey"},
		Hotels: []plan.Hotel{
			{Name: "First hotel", Rooms: []plan.Rooms{{Size: 2, Count: 1}, {Size: 1, Count: 1}}},
			{Name: "Second hotel", Rooms: []plan.Rooms{{Size: 3, Count: 1}}},
		},
	}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("got %+v, want %+v", p, want)
	}
	for _, problem := range []string{
		`month "January" does not have the form YYYY-MM`,
		`student "avery" is in the list more than once`,
		`hotel "First hotel" has 2 beds for 3 students`,
		`hotel "First hotel" has a room with size 0 and count 0`,
	} {
		if !strings.Contains(out, problem) {
			t.Errorf("output does not contain %q:\n%s", problem, out)
		}
	}
	if _, err := os.Stat("roomplan.db"); err == nil {
		t.Error("setup made a history store after the answer n")
	}
}

func TestSetupWithFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("HOME", ".")
	for name, text := range map[string]string{
		"twice.txt":    "Avery\nBlake\nAvery\n",
		"students.txt": "Avery\nBlake\n",
		"hotels.csv":   roster.HotelsTemplate,
	} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, out := runSetup(t, "Winter trip", "", "missing.txt", "twice.txt", "~/students.txt", "hotels.csv", "y")
	if len(p.Students) != 2 || len(p.Hotels) != 3 || p.Month != time.Now().Format("2006-01") {
		t.Errorf("got plan %+v", p)
	}
	for _, want := range []string{"missing.txt: no such file", `student "Avery" is in the list more than once`, "roomplan solve " + p.FileName()} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
	if _, err := os.Stat("roomplan.db"); err != nil {
		t.Error(err)
	}
}

func TestSetupNeedsAllAnswers(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, _, err := run(t, "setup"); err == nil || !strings.Contains(err.Error(), "needs a terminal") {
		t.Errorf("without a terminal: got error %v", err)
	}
	if _, _, err := runInTerminal(t, "Winter trip\n", "setup"); err == nil || !strings.Contains(err.Error(), "setup stopped") {
		t.Errorf("input ends early: got error %v", err)
	}
}
