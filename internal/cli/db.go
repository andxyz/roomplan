package cli

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/prompt"
)

func addDBFlag(cmd *cobra.Command, db *string) {
	cmd.Flags().StringVar(db, "db", "", "file of the history store (default $ROOMPLAN_DB or roomplan.db)")
	cmd.RegisterFlagCompletionFunc("db", completeFiles(".db"))
}

func dbPath(flag, dir string) string {
	return cmp.Or(flag, os.Getenv("ROOMPLAN_DB"), filepath.Join(dir, "roomplan.db"))
}

func mayOpenStore(ask *prompt.Prompt, db string) (bool, error) {
	if _, err := os.Stat(db); errors.Is(err, fs.ErrNotExist) {
		return ask.Confirm("Make the history store " + db + "?")
	}
	return true, nil
}
