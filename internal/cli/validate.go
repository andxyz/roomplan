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
			state := "valid"
			if p.Draft {
				state = "a draft"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is %s. Students: %d. Hotels: %d.\n", args[0], state, len(p.Students), len(p.Hotels))
			if p.Draft {
				fmt.Fprintln(cmd.OutOrStdout(), draftText(p))
			}
			return nil
		},
	}
}

func draftText(p *plan.Plan) string {
	if err := p.Validate(); err != nil {
		return "Still to correct:\n" + err.Error()
	}
	return "Nothing is missing. Remove draft = true to finish it."
}

func completeFiles(extension string) cobra.CompletionFunc { // fish does not support cobra.ShellCompDirectiveFilterFileExt
	return func(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		files, _ := filepath.Glob(toComplete + "*" + extension)
		return files, cobra.ShellCompDirectiveDefault // the shell completes all files when this list is empty
	}
}
