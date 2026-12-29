package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/prompt"
	"github.com/andxyz/roomplan/internal/roster"
	"github.com/andxyz/roomplan/internal/store"
)

func newSetupCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Answer questions about a trip and write its plan file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !isInteractive(cmd) {
				return errors.New("setup asks questions, so it needs a terminal")
			}
			s := setup{
				Prompt: prompt.New(cmd.InOrStdin(), cmd.OutOrStdout()),
				out:    cmd.OutOrStdout(),
				plan:   &plan.Plan{Schema: plan.Schema, Seed: plan.NewSeed()},
			}
			err := s.run()
			if errors.Is(err, io.EOF) {
				return errors.New("setup stopped before the last question")
			}
			return err
		},
	}
}

type setup struct {
	*prompt.Prompt
	out  io.Writer
	plan *plan.Plan
}

func (s *setup) run() error {
	if err := s.askTrip(); err != nil {
		return err
	}
	if err := s.askStudents(); err != nil {
		return err
	}
	if err := s.askHotels(); err != nil {
		return err
	}
	path := s.plan.FileName()
	if err := s.plan.Save(path, false); err != nil {
		return err
	}
	fmt.Fprintf(s.out, "\nWrote %s\n", path)
	db := dbPath("", ".")
	open, err := mayOpenStore(s.Prompt, db)
	if err != nil {
		return err
	}
	if open {
		history, err := store.Open(db)
		if err != nil {
			return err
		}
		history.Close()
	}
	fmt.Fprintf(s.out, "\nNext, run: roomplan solve %s\n", path)
	return nil
}

func (s *setup) askTrip() (err error) {
	for s.plan.Name == "" {
		if s.plan.Name, err = s.Ask("Name of the trip:"); err != nil {
			return err
		}
	}
	thisMonth := time.Now().Format("2006-01")
	for {
		month, err := s.Ask("Month of the trip [" + thisMonth + "]:")
		if err != nil {
			return err
		}
		s.plan.Month = cmp.Or(month, thisMonth)
		if s.accept(s.plan.ValidateTrip()) {
			return nil
		}
	}
}

func (s *setup) askStudents() error {
	for {
		path, err := s.askPath("\nStudents: type the path of a .csv or .txt file, or press Enter to type the names:")
		if err != nil {
			return err
		}
		if path == "" {
			err = s.typeStudents()
			if err != nil {
				return err
			}
		} else {
			s.plan.Students, err = roster.Students(path)
		}
		if s.accept(cmp.Or(err, s.plan.ValidateStudents())) {
			fmt.Fprintf(s.out, "The trip has %d students.\n", len(s.plan.Students))
			return nil
		}
	}
}

func (s *setup) typeStudents() error {
	s.plan.Students = nil
	for {
		name, err := s.Ask("  Student, or Enter to finish:")
		if err != nil || name == "" {
			return err
		}
		before := s.plan.Students
		s.plan.Students = append(before, name)
		if !s.accept(s.plan.ValidateStudents()) {
			s.plan.Students = before
		}
	}
}

func (s *setup) askHotels() error {
	for {
		path, err := s.askPath("\nHotels: type the path of a .csv file, or press Enter to type the hotels:")
		if err != nil {
			return err
		}
		if path == "" {
			err = s.typeHotels()
			if err != nil {
				return err
			}
		} else {
			s.plan.Hotels, err = roster.Hotels(path)
		}
		if s.accept(cmp.Or(err, s.plan.ValidateHotels())) {
			for _, h := range s.plan.Hotels {
				fmt.Fprintf(s.out, "%s has %d beds for %d students.\n", h.Name, h.Beds(), len(s.plan.Students))
			}
			return nil
		}
	}
}

func (s *setup) typeHotels() error {
	s.plan.Hotels = nil
	for {
		name, err := s.Ask("  Hotel, or Enter to finish:")
		if err != nil || name == "" {
			return err
		}
		text, err := s.Ask("  Rooms, for example 10x2 1x1 for 10 rooms of 2 and 1 room of 1:")
		if err != nil {
			return err
		}
		rooms, err := parseRooms(text)
		before := s.plan.Hotels
		s.plan.Hotels = append(before, plan.Hotel{Name: name, Rooms: rooms})
		if !s.accept(cmp.Or(err, s.plan.ValidateHotels())) {
			s.plan.Hotels = before
		}
	}
}

func parseRooms(text string) ([]plan.Rooms, error) {
	var rooms []plan.Rooms
	for _, word := range strings.Fields(text) {
		var r plan.Rooms
		if _, err := fmt.Sscanf(word, "%dx%d", &r.Count, &r.Size); err != nil {
			return nil, fmt.Errorf("%q does not have the form 10x2", word)
		}
		rooms = append(rooms, r)
	}
	return rooms, nil
}

func (s *setup) accept(problem error) bool { // shows the problem, so that the caller can ask again
	if problem != nil {
		fmt.Fprintln(s.out, problem)
	}
	return problem == nil
}

func (s *setup) askPath(question string) (string, error) {
	path, err := s.Ask(question)
	if rest, ok := strings.CutPrefix(path, "~/"); ok { // no shell expands this path
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, rest)
	}
	return path, err
}
