package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
)

func newValidateCommand() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:               "validate <plan.toml>",
		Short:             "Check a plan file",
		Long:              "Check a plan file. The file name - reads the plan from standard input.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFiles(".toml"),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, name := cmd.InOrStdin(), "standard input"
			if args[0] != "-" {
				f, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer f.Close()
				in, name = f, args[0]
			}
			p, err := plan.Decode(in)
			if err != nil {
				return fmt.Errorf("%s is not a valid plan file:\n%w", name, err)
			}
			problems := p.Validate()
			if asJSON {
				if err := writeJSON(cmd.OutOrStdout(), planJSON(p, problems)); err != nil {
					return err
				}
			}
			if problems != nil && !p.Draft {
				return fmt.Errorf("%s is not a valid plan file:\n%w", name, problems)
			}
			if asJSON {
				return nil
			}
			state := "valid"
			if p.Draft {
				state = "a draft"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is %s. Students: %d. Hotels: %d.\n", name, state, len(p.Students), len(p.Hotels))
			if p.Draft {
				fmt.Fprintln(cmd.OutOrStdout(), draftText(p))
			}
			return nil
		},
	}
	addFormatFlag(cmd, &asJSON)
	return cmd
}

type checkedPlan struct {
	Plan     plan.Plan `json:"plan"`
	Problems []string  `json:"problems"`
}

func planJSON(p *plan.Plan, problems error) checkedPlan { // a list that the file does not have is [] and not null
	checked := checkedPlan{Plan: *p, Problems: []string{}}
	checked.Plan.Students = append(plan.Students{}, p.Students...)
	checked.Plan.Hotels = append([]plan.Hotel{}, p.Hotels...)
	for i, h := range p.Hotels {
		checked.Plan.Hotels[i].Rooms = append([]plan.Rooms{}, h.Rooms...)
	}
	if problems != nil {
		checked.Problems = strings.Split(problems.Error(), "\n")
	}
	return checked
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
