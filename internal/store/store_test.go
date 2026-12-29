package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/solver"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "roomplan.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func save(t *testing.T, s *Store, name string, hotels ...solver.Hotel) {
	t.Helper()
	if err := s.SaveOutcome(&plan.Plan{Name: name, Month: "2027-01", Seed: "k7m2xq"}, hotels); err != nil {
		t.Fatal(err)
	}
}

func hotel(name string, rooms ...[]string) solver.Hotel {
	h := solver.Hotel{Name: name}
	for i, students := range rooms {
		h.Rooms = append(h.Rooms, solver.Room{Position: i + 1, Size: 3, Students: students})
	}
	return h
}

func checkPairs(t *testing.T, s *Store, exceptName string, want ...PairCount) {
	t.Helper()
	got, err := s.PairCounts("2027-01", exceptName)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
		t.Errorf("got pairs %v, want %v", got, want)
	}
}

func TestOpenKeepsTheDataOfAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roomplan.db")
	for range 2 {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		save(t, s, "Trip", hotel("First hotel", []string{"Avery", "Blake"}))
		var version int
		if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != len(migrations) {
			t.Errorf("got schema version %d and error %v, want version %d", version, err, len(migrations))
		}
		s.Close()
	}
}

func TestOutcomeReadsBack(t *testing.T) {
	s := open(t)
	want := []solver.Hotel{
		hotel("First hotel", []string{"Avery", "Blake"}, []string{}, []string{"Casey"}),
		hotel("Second hotel", []string{"Avery", "Blake", "Casey"}),
	}
	save(t, s, "Trip", want...)
	save(t, s, "Other trip", hotel("Third hotel", []string{"Avery"}))
	outcomes, err := s.Outcomes()
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 2 || outcomes[0].Name != "Trip" || outcomes[0].Seed != "k7m2xq" || outcomes[0].SolverVersion != solver.Version {
		t.Fatalf("got outcomes %+v", outcomes)
	}
	if !reflect.DeepEqual(outcomes[0].Hotels, want) {
		t.Errorf("got hotels %+v, want %+v", outcomes[0].Hotels, want)
	}
}

func TestSecondSaveReplacesTheOutcome(t *testing.T) {
	s := open(t)
	save(t, s, "Trip", hotel("First hotel", []string{"Avery", "Blake"}), hotel("Second hotel", []string{"Avery", "Blake"}))
	save(t, s, "Trip", hotel("First hotel", []string{"Avery", "Casey"}))
	outcomes, err := s.Outcomes()
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || outcomes[0].ID != 1 || len(outcomes[0].Hotels) != 1 {
		t.Errorf("got outcomes %+v", outcomes)
	}
	checkPairs(t, s, "", PairCount{[2]string{"Avery", "Casey"}, 1})
}

func TestFailedSaveKeepsTheOutcome(t *testing.T) {
	s := open(t)
	save(t, s, "Trip", hotel("First hotel", []string{"Avery", "Blake"}))
	twice := []solver.Hotel{hotel("First hotel", []string{"Casey", "Casey"})}
	if err := s.SaveOutcome(&plan.Plan{Name: "Trip", Month: "2027-01"}, twice); err == nil {
		t.Fatal("got no error for a student who is in a room twice")
	}
	checkPairs(t, s, "", PairCount{[2]string{"Avery", "Blake"}, 1})
}

func TestPairCounts(t *testing.T) {
	s := open(t)
	save(t, s, "Trip A", hotel("First hotel", []string{"Zoë", "Blake", "Casey"}))
	save(t, s, "Trip B", hotel("First hotel", []string{"BLAKE", "ZOË"}, []string{"Casey"})) // the last spelling stays
	checkPairs(t, s, "",
		PairCount{[2]string{"BLAKE", "ZOË"}, 2},
		PairCount{[2]string{"BLAKE", "Casey"}, 1},
		PairCount{[2]string{"Casey", "ZOË"}, 1})
	checkPairs(t, s, "Trip A", PairCount{[2]string{"BLAKE", "ZOË"}, 1})
}
