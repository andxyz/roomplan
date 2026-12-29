package cli

import (
	"cmp"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func addDBFlag(cmd *cobra.Command, db *string) {
	cmd.Flags().StringVar(db, "db", "", "file of the history store (default $ROOMPLAN_DB or roomplan.db)")
	cmd.RegisterFlagCompletionFunc("db", completeFiles(".db"))
}

func dbPath(flag, dir string) string {
	return cmp.Or(flag, os.Getenv("ROOMPLAN_DB"), filepath.Join(dir, "roomplan.db"))
}
