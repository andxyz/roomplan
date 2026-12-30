package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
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
	var from int
	cmd := &cobra.Command{
		Use:               "solve <plan.toml>",
		Short:             "Put the students of a plan into rooms",
		Long:              "Put the students of a plan into rooms. The file name - reads the plan from standard input.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFiles(".toml"),
		RunE: func(cmd *cobra.Command, args []string) error {
			var p *plan.Plan
			var err error
			if args[0] == "-" {
				p, err = plan.Read(cmd.InOrStdin())
			} else {
				p, err = plan.Load(args[0])
			}
			if err != nil {
				return err
			}
			if p.Draft {
				return fmt.Errorf("the plan is a draft, so solve does not make rooms. %s", draftText(p))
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
			if err := s.keepRooms(from, seed != "" || reroll); err != nil {
				return err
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
				return writeJSON(cmd.OutOrStdout(), struct {
					Schema        int            `json:"schema"`
					Seed          string         `json:"seed"`
					SolverVersion int            `json:"solver_version"`
					Saved         bool           `json:"saved"`
					Hotels        []solver.Hotel `json:"hotels"`
				}{1, p.Seed, solver.Version, s.saved, s.hotels})
			}
			s.writeText()
			return nil
		},
	}
	cmd.Flags().StringVar(&seed, "seed", "", "use this seed in place of the seed in the plan file")
	cmd.Flags().BoolVar(&reroll, "reroll", false, "use a new random seed")
	cmd.Flags().BoolVar(&save, "save", false, "save the outcome to the history store")
	cmd.Flags().BoolVar(&export, "export", false, "write the plan file with the seed and the rooms of this outcome")
	cmd.Flags().IntVar(&from, "from", 1, "keep the rooms of the hotels before this hotel number")
	cmd.Flags().BoolVar(&noHistory, "no-history", false, "do not read or write the history store")
	cmd.MarkFlagsMutuallyExclusive("seed", "reroll")
	cmd.MarkFlagsMutuallyExclusive("save", "no-history")
	cmd.MarkFlagsMutuallyExclusive("from", "no-history")
	addDBFlag(cmd, &db)
	addFormatFlag(cmd, &asJSON)
	return cmd
}

type session struct {
	cmd      *cobra.Command
	prompt   *prompt.Prompt // nil when roomplan must not ask a question
	plan     *plan.Plan
	dir      string
	db       string          // empty with --no-history
	outcomes []store.Outcome // nil without a history store
	history  solver.History
	kept     []solver.Hotel // the first hotels, whose rooms come from the plan file or the history store
	stayed   int            // how many of the kept hotels keep their rooms with a new seed too
	hotels   []solver.Hotel
	saved    bool // the history store has exactly these rooms for this trip
}

func (s *session) readHistory() error {
	pairs, err := readStore(s.db, func(history *store.Store) (pairs []store.PairCount, err error) {
		if s.outcomes, err = history.Outcomes(); err != nil {
			return nil, err
		}
		return history.PairCounts(s.plan.SavedTrip())
	})
	if errors.Is(err, fs.ErrNotExist) {
		s.cmd.PrintErrln("There is no history store at", s.db)
		return nil
	}
	s.history = solver.History{}
	for _, p := range pairs {
		s.history[solver.NewPair(p.Students[0], p.Students[1])] = p.Times
	}
	return err
}

func (s *session) keepRooms(from int, newSeed bool) error {
	hotels := s.plan.Hotels
	if from < 1 || from > len(hotels) {
		return fmt.Errorf("--from is %d, but the plan has hotels 1 to %d", from, len(hotels))
	}
	var saved []solver.Hotel
	for i, h := range hotels {
		if !h.Stayed && i >= from-1 {
			break
		}
		if h.HasOutcome() {
			s.kept = append(s.kept, s.hotelOfFile(h))
			continue
		}
		if saved == nil {
			var err error
			if saved, err = s.savedHotels(from); err != nil {
				return err
			}
		}
		s.kept = append(s.kept, saved[i])
	}
	s.stayed = len(s.kept)
	for _, h := range hotels[s.stayed:] {
		if newSeed || !s.plan.OutcomeFits(h) {
			break // a later hotel avoids the pairs of this one, so its rooms are out of date too
		}
		s.kept = append(s.kept, s.hotelOfFile(h))
	}
	return nil
}

func (s *session) hotelOfFile(h plan.Hotel) solver.Hotel {
	spelling := map[string]string{} // the list of students can have a new spelling of a name
	for _, name := range s.plan.Students {
		spelling[plan.NameKey(name)] = name
	}
	hotel := solver.Hotel{Name: h.Name}
	for i, size := range h.RoomSizes() {
		room := solver.Room{Position: i + 1, Size: size, Students: []string{}}
		for _, name := range h.Outcome[i] {
			room.Students = append(room.Students, cmp.Or(spelling[plan.NameKey(name)], name))
		}
		hotel.Rooms = append(hotel.Rooms, room)
	}
	return hotel
}

func (s *session) savedHotels(from int) ([]solver.Hotel, error) {
	if s.outcomes == nil {
		return nil, fmt.Errorf("--from is %d, but the plan file has no rooms for the hotels before it, and there is no history store: %w", from, fs.ErrNotExist)
	}
	i := slices.IndexFunc(s.outcomes, func(o store.Outcome) bool { return o.Trip == s.plan.SavedTrip() })
	if i < 0 || len(s.outcomes[i].Hotels) < from-1 {
		return nil, fmt.Errorf("--from is %d, but the history store does not have the rooms of the hotels before it", from)
	}
	return s.outcomes[i].Hotels, nil
}

func (s *session) solve() {
	s.hotels = solver.Solve(s.plan, s.history, s.kept...)
	for i, h := range s.hotels {
		outcome := make(plan.Outcome, len(h.Rooms))
		for j, r := range h.Rooms {
			outcome[j] = r.Students
		}
		s.plan.Hotels[i].Outcome = outcome
		s.plan.Hotels[i].Stayed = i < s.stayed && s.plan.Hotels[i].HasOutcome()
	}
	s.saved = s.plan.SavedTrip() == s.plan.Trip() && slices.ContainsFunc(s.outcomes, func(o store.Outcome) bool {
		return o.Trip == s.plan.Trip() && slices.EqualFunc(o.Hotels, s.hotels, sameRooms)
	})
	if s.saved {
		s.plan.SavedAs = new(s.plan.Trip())
	}
}

func sameRooms(a, b solver.Hotel) bool { // the store does not keep the order of the names in a room
	return a.Name == b.Name && slices.EqualFunc(a.Rooms, b.Rooms, func(a, b solver.Room) bool {
		return a.Size == b.Size && slices.Equal(nameKeys(a.Students), nameKeys(b.Students))
	})
}

func nameKeys(names []string) []string {
	keys := make([]string, len(names))
	for i, name := range names {
		keys[i] = plan.NameKey(name)
	}
	slices.Sort(keys)
	return keys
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
			s.kept = s.kept[:s.stayed]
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
	if s.prompt != nil {
		if open, err := mayOpenStore(s.prompt, s.db); !open {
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
	s.plan.SavedAs = new(s.plan.Trip())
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
	repeats := ""
	for _, h := range s.hotels {
		for _, r := range h.Repeats {
			repeats += fmt.Sprintf("\n  %s: %s and %s (times before: %d)", h.Name, r.Students[0], r.Students[1], r.TimesBefore)
		}
	}
	fmt.Fprintf(out, "\nRepeated pairs:%s\n", cmp.Or(repeats, " none"))
}
