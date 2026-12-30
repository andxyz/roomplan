package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const examplePlan = "../../testdata/example.toml"

func TestValidate(t *testing.T) {
	out, _, err := run(t, "validate", examplePlan)
	if err != nil {
		t.Fatal(err)
	}
	if want := examplePlan + " is valid. Students: 21. Hotels: 3.\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

const (
	emptyDraft    = "schema = 1\ndraft = true\nname = \"Trip\"\nmonth = \"2027-01\"\nseed = \"k7m2xq\"\nstudents = [\"Avery\"]\n"
	finishedDraft = emptyDraft + "hotels = [{ name = \"First hotel\", rooms = [{ size = 1, count = 1 }] }]\n"
)

func TestDraft(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.toml")
	for text, want := range map[string]string{
		emptyDraft:    "Still to correct:\nthe plan has no hotels",
		finishedDraft: "Nothing is missing. Remove draft = true to finish it.",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, _, err := run(t, "validate", path); err != nil || !strings.HasPrefix(out, path+" is a draft.") || !strings.HasSuffix(out, want+"\n") {
			t.Errorf("validate: got error %v and output %q, want %q", err, out, want)
		}
		if out, _, err := run(t, "solve", path, "--no-history"); err == nil || out != "" || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("solve: got error %v and output %q, want %q", err, out, want)
		}
	}
}

func TestPlanFileCompletion(t *testing.T) {
	out, _, err := run(t, "__complete", "validate", "../../testdata/ex")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, examplePlan+"\n") {
		t.Errorf("completion does not offer the example plan:\n%s", out)
	}
}
