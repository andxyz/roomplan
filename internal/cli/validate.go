package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
)

func newValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "validate <plan.toml>",
		Short:             "Check a plan file",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFiles(".toml"),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := plan.Load(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is valid. Students: %d. Hotels: %d.\n", args[0], len(p.Students), len(p.Hotels))
			return nil
		},
	}
}

func completeFiles(extension string) cobra.CompletionFunc { // fish does not support cobra.ShellCompDirectiveFilterFileExt
	return func(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		files, _ := filepath.Glob(toComplete + "*" + extension)
		return files, cobra.ShellCompDirectiveDefault // the shell completes all files when this list is empty
	}
}
