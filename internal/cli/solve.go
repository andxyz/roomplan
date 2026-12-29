package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/prompt"
	"github.com/andxyz/roomplan/internal/solver"
	"github.com/andxyz/roomplan/internal/store"
)

func newSolveCommand() *cobra.Command {
	var seed, db string
	var reroll, save, export, noHistory, asJSON bool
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
			if !noHistory {
				s.db = dbPath(db, s.dir)
				if err := s.readHistory(); err != nil {
					return err
				}
			}
			s.solve()
			if !asJSON && !save && !export && isInteractive(cmd) {
				s.prompt = prompt.New(cmd.InOrStdin(), cmd.OutOrStdout())
				if err := s.interact(); !errors.Is(err, io.EOF) {
					return err
				}
				return nil
			}
			if save {
				if err := s.save(); err != nil {
					return err
				}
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
	cmd.Flags().BoolVar(&save, "save", false, "save the outcome to the history store")
	cmd.Flags().BoolVar(&export, "export", false, "write the plan file with the seed of this outcome")
	cmd.Flags().BoolVar(&noHistory, "no-history", false, "do not read or write the history store")
	cmd.MarkFlagsMutuallyExclusive("seed", "reroll")
	cmd.MarkFlagsMutuallyExclusive("save", "no-history")
	addDBFlag(cmd, &db)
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
	cmd     *cobra.Command
	prompt  *prompt.Prompt // nil when roomplan must not ask a question
	plan    *plan.Plan
	dir     string
	db      string // empty with --no-history
	history solver.History
	hotels  []solver.Hotel
	saved   bool
}

func (s *session) readHistory() error {
	if _, err := os.Stat(s.db); errors.Is(err, fs.ErrNotExist) {
		s.cmd.PrintErrln("There is no history store at", s.db)
		return nil
	}
	history, err := store.Open(s.db)
	if err != nil {
		return err
	}
	defer history.Close()
	pairs, err := history.PairCounts(s.plan.Month, s.plan.Name)
	s.history = solver.History{}
	for _, p := range pairs {
		s.history[solver.NewPair(p.Students[0], p.Students[1])] = p.Times
	}
	return err
}

func (s *session) solve() {
	s.hotels = solver.Solve(s.plan, s.history)
}

func (s *session) interact() error {
	menu := "\n[s] Save outcome   [r] Reroll   [e] Export plan file   [q] Quit:"
	if s.db == "" {
		menu = "\n[r] Reroll   [e] Export plan file   [q] Quit:"
	}
	s.writeText()
	for {
		answer, err := s.prompt.Ask(menu)
		if err != nil {
			return err
		}
		switch strings.ToLower(answer) {
		case "s":
			if s.db == "" {
				continue
			}
			if err := s.save(); err != nil {
				return err
			}
			if !s.saved {
				continue
			}
			export, err := s.prompt.Confirm("Export the plan file?")
			if export {
				return s.export()
			}
			return err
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

func (s *session) save() error {
	if _, err := os.Stat(s.db); errors.Is(err, fs.ErrNotExist) && s.prompt != nil {
		create, err := s.prompt.Confirm("Make the history store " + s.db + "?")
		if !create {
			return err
		}
	}
	history, err := store.Open(s.db)
	if err != nil {
		return err
	}
	defer history.Close()
	if err := history.SaveOutcome(s.plan, s.hotels); err != nil {
		return err
	}
	s.saved = true
	s.cmd.PrintErrln("Saved the outcome to", s.db)
	return nil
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
		Saved         bool           `json:"saved"`
		Hotels        []solver.Hotel `json:"hotels"`
	}{1, s.plan.Seed, solver.Version, s.saved, s.hotels})
}
