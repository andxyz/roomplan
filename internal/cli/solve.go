package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/prompt"
	"github.com/andxyz/roomplan/internal/solver"
)

func newSolveCommand() *cobra.Command {
	var seed string
	var reroll, export, asJSON bool
	cmd := &cobra.Command{
		Use:               "solve <plan.toml>",
		Short:             "Put the students of a plan into rooms",
		Long:              "Put the students of a plan into rooms. The file name - reads the plan from standard input.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFiles(".toml"),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := readPlan(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}
			if seed != "" {
				p.Seed = seed
			}
			if reroll {
				p.Seed = plan.NewSeed()
			}
			if err := p.ValidateTrip(); err != nil {
				return err
			}
			s := session{cmd: cmd, plan: p, dir: filepath.Dir(args[0])}
			s.solve()
			if !asJSON && !export && isInteractive(cmd) {
				s.prompt = prompt.New(cmd.InOrStdin(), cmd.OutOrStdout())
				return s.interact()
			}
			if export {
				if err := s.export(); err != nil {
					return err
				}
			}
			if asJSON {
				return s.writeJSON()
			}
			s.writeText()
			return nil
		},
	}
	cmd.Flags().StringVar(&seed, "seed", "", "use this seed in place of the seed in the plan file")
	cmd.Flags().BoolVar(&reroll, "reroll", false, "use a new random seed")
	cmd.Flags().BoolVar(&export, "export", false, "write the plan file with the seed of this outcome")
	cmd.MarkFlagsMutuallyExclusive("seed", "reroll")
	addFormatFlag(cmd, &asJSON)
	return cmd
}

func readPlan(path string, stdin io.Reader) (*plan.Plan, error) {
	if path == "-" {
		return plan.Read(stdin)
	}
	return plan.Load(path)
}

type session struct {
	cmd    *cobra.Command
	prompt *prompt.Prompt // nil when roomplan must not ask a question
	plan   *plan.Plan
	dir    string
	hotels []solver.Hotel
}

func (s *session) solve() {
	s.hotels = solver.Solve(s.plan, nil)
}

func (s *session) interact() error {
	s.writeText()
	for {
		answer, err := s.prompt.Ask("\n[r] Reroll   [e] Export plan file   [q] Quit:")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch strings.ToLower(answer) {
		case "r":
			s.plan.Seed = plan.NewSeed()
			s.solve()
			s.writeText()
		case "e":
			if err := s.export(); err != nil {
				return err
			}
		case "q":
			return nil
		}
	}
}

func (s *session) export() error {
	path := filepath.Join(s.dir, s.plan.FileName())
	err := s.plan.Save(path, false)
	if errors.Is(err, fs.ErrExist) && s.prompt != nil {
		replace, promptErr := s.prompt.Confirm(path + " exists. Replace it?")
		if !replace {
			return promptErr
		}
		err = s.plan.Save(path, true)
	}
	if err != nil {
		return err
	}
	s.cmd.PrintErrln("Wrote", path)
	return nil
}

func (s *session) writeText() {
	out := s.cmd.OutOrStdout()
	fmt.Fprintln(out, "Seed", s.plan.Seed)
	writeHotels(out, s.hotels)
	fmt.Fprint(out, "\nRepeated pairs:")
	repeats := 0
	for _, h := range s.hotels {
		for _, r := range h.Repeats {
			fmt.Fprintf(out, "\n  %s: %s and %s (times before: %d)", h.Name, r.Students[0], r.Students[1], r.TimesBefore)
			repeats++
		}
	}
	if repeats == 0 {
		fmt.Fprint(out, " none")
	}
	fmt.Fprintln(out)
}

func (s *session) writeJSON() error {
	return writeJSON(s.cmd.OutOrStdout(), struct {
		Schema        int            `json:"schema"`
		Seed          string         `json:"seed"`
		SolverVersion int            `json:"solver_version"`
		Hotels        []solver.Hotel `json:"hotels"`
	}{1, s.plan.Seed, solver.Version, s.hotels})
}
