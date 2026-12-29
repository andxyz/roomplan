package cli

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var update = flag.Bool("update", false, "write the golden files")

func TestMain(m *testing.M) {
	os.Unsetenv("ROOMPLAN_DB") // a developer can have a real history store
	m.Run()
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s. Got:\n%s", path, got)
	}
}

func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return runWithInput(t, "", args...)
}

func runInTerminal(t *testing.T, input string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	real := isInteractive
	isInteractive = func(*cobra.Command) bool { return true }
	defer func() { isInteractive = real }()
	return runWithInput(t, input, args...)
}

func runWithInput(t *testing.T, input string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetIn(strings.NewReader(input))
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
	for _, name := range []string{"completion", "history", "setup", "solve", "template", "validate", "version"} {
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
