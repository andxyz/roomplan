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
	finishedDraft = emptyDraft + "[[hotels]]\nname = \"First hotel\"\nrooms = [{ size = 1, count = 1 }]\n"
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

func TestValidateJSON(t *testing.T) {
	example, err := os.ReadFile(examplePlan)
	if err != nil {
		t.Fatal(err)
	}
	twoProblems := strings.NewReplacer(`"Blake"`, `"avery"`, "count = 7", "count = 6").Replace(string(example))
	tests := []struct {
		file, input, want string
	}{
		{"validate-example.json", string(example), ""},
		{"validate-draft.json", emptyDraft, ""},
		{"validate-rooms.json", finishedDraft + "outcome = [[\"Avery\"]]\n", ""},
		{"validate-problems.json", twoProblems, `hotel "Third hotel" has 18 beds for 21 students`},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			out, _, err := runWithInput(t, tt.input, "validate", "-", "--format", "json")
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("got error %v, want %q", err, tt.want)
			}
			golden(t, tt.file, out)
		})
	}
}

func TestValidatePrintsNoJSONForAFileItCannotRead(t *testing.T) {
	out, _, err := runWithInput(t, "schema = 1\nname = Winter\n", "validate", "-", "--format", "json")
	if err == nil || out != "" || !strings.Contains(err.Error(), "standard input is not a valid plan file:\ntoml: line 2") {
		t.Errorf("got error %v and output %q", err, out)
	}
}

func TestValidateShowsUnknownKeysWithTheOtherProblems(t *testing.T) {
	_, _, err := runWithInput(t, "schema = 1\nstudent = []\n", "validate", "-")
	if err == nil || !strings.Contains(err.Error(), `unknown key "student"`) || !strings.Contains(err.Error(), "the plan has no hotels") {
		t.Errorf("got error %v", err)
	}
}

func TestPlanFileCompletion(t *testing.T) {
	out, _, err := run(t, "__complete", "validate", "../../testdata/ex")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, examplePlan+"\n") {
		t.Errorf("completion does not offer the example plan:\n%s", out)
	}
}
