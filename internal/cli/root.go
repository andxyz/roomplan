package cli

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "roomplan",
		Short:        "Decide which students share a hotel room on a school trip",
		SilenceUsage: true,
	}
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)
	root.AddCommand(newHistoryCommand(), newSetupCommand(), newSolveCommand(), newTemplateCommand(), newValidateCommand(), newVersionCommand())
	return root
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			if info, ok := debug.ReadBuildInfo(); ok {
				fmt.Fprintln(cmd.OutOrStdout(), "roomplan", info.Main.Version) // go build sets this from the git tag or commit
			}
		},
	}
}
