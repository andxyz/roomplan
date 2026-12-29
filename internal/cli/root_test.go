package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetIn(strings.NewReader(""))
	root.SetOut(&out)
	root.SetErr(&errOut)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

func TestHelpListsCommands(t *testing.T) {
	out, _, err := run(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"completion", "validate", "version"} {
		if !strings.Contains(out, "\n  "+name) {
			t.Errorf("help does not list %q:\n%s", name, out)
		}
	}
}

func TestCompletionFishPrintsScript(t *testing.T) {
	out, _, err := run(t, "completion", "fish")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "complete -c roomplan") {
		t.Errorf("no fish completion for roomplan in:\n%s", out)
	}
}
