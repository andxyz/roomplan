package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/roster"
)

func newTemplateCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:       "template students|hotels",
		Short:     "Print a CSV template for Google Sheets",
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []cobra.Completion{"students", "hotels"},
		RunE: func(cmd *cobra.Command, args []string) error {
			text := roster.StudentsTemplate
			if args[0] == "hotels" {
				text = roster.HotelsTemplate
			}
			if path == "" {
				fmt.Fprint(cmd.OutOrStdout(), text)
				return nil
			}
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) // the file can be a filled-in template
			if err != nil {
				return err
			}
			_, err = f.WriteString(text)
			return errors.Join(err, f.Close())
		},
	}
	cmd.Flags().StringVarP(&path, "output", "o", "", "write the template to this new file")
	cmd.RegisterFlagCompletionFunc("output", completeFiles(".csv"))
	return cmd
}
