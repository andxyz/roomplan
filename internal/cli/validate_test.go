package cli

import (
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

func TestPlanFileCompletion(t *testing.T) {
	out, _, err := run(t, "__complete", "validate", "../../testdata/ex")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, examplePlan+"\n") {
		t.Errorf("completion does not offer the example plan:\n%s", out)
	}
}
