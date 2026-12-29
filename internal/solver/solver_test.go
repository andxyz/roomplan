package solver

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
)

func example(t testing.TB) *plan.Plan {
	t.Helper()
	p, err := plan.Load("../../testdata/example.toml")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fourStudents(hotels int) *plan.Plan {
	p := &plan.Plan{Seed: "k7m2xq", Students: plan.Students{"Avery", "Blake", "Casey", "Devon"}}
	for i := range hotels {
		p.Hotels = append(p.Hotels, plan.Hotel{Name: fmt.Sprint("Hotel ", i+1), Rooms: []plan.Rooms{{Size: 2, Count: 2}}})
	}
	return p
}

func checkEachStudentHasOneBed(t *testing.T, p *plan.Plan, hotels []Hotel) {
	t.Helper()
	want := slices.Sorted(slices.Values(p.Students))
	for i, h := range hotels {
		var got []string
		beds := 0
		for _, r := range h.Rooms {
			if len(r.Students) > r.Size {
				t.Errorf("%s: room %d has %d beds for %v", h.Name, r.Position, r.Size, r.Students)
			}
			got = append(got, r.Students...)
			beds += r.Size
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got students %v, want %v", h.Name, got, want)
		}
		if beds != p.Hotels[i].Beds() {
			t.Errorf("%s: got %d beds, want %d", h.Name, beds, p.Hotels[i].Beds())
		}
	}
}

func TestExampleHasNoRepeats(t *testing.T) {
	p := example(t)
	for n := range 100 {
		p.Seed = fmt.Sprintf("%06d", n)
		hotels := Solve(p, nil)
		checkEachStudentHasOneBed(t, p, hotels)
		for _, h := range hotels {
			if len(h.Repeats) > 0 {
				t.Errorf("seed %s, %s: got repeats %v", p.Seed, h.Name, h.Repeats)
			}
		}
	}
}

func TestSevenHotelsWithRoomsOf3HaveNoRepeats(t *testing.T) {
	p := example(t)
	p.Hotels = slices.Repeat(p.Hotels[2:], 7)
	for n := range 20 {
		p.Seed = fmt.Sprintf("%06d", n)
		for i, h := range Solve(p, nil) {
			if len(h.Repeats) > 0 {
				t.Errorf("seed %s, hotel %d: got repeats %v", p.Seed, i+1, h.Repeats)
			}
		}
	}
}

func TestMoreBedsThanStudents(t *testing.T) {
	p := example(t)
	p.Students = p.Students[:10]
	checkEachStudentHasOneBed(t, p, Solve(p, nil))
}

func TestFourthHotelRepeatsTwoPairs(t *testing.T) {
	hotels := Solve(fourStudents(4), nil) // 4 students have only 3 different pairings
	for i, want := range []int{0, 0, 0, 2} {
		if got := len(hotels[i].Repeats); got != want {
			t.Errorf("%s: got %d repeats, want %d", hotels[i].Name, got, want)
		}
	}
}

func TestSeedSetsTheOutcome(t *testing.T) {
	p := example(t)
	first := Solve(p, nil)
	slices.Reverse(p.Students)
	if !reflect.DeepEqual(Solve(p, nil), first) {
		t.Error("the same seed with the names in a different order gives different rooms")
	}
	p.Seed = "000000"
	if reflect.DeepEqual(Solve(p, nil), first) {
		t.Error("a different seed gives the same rooms")
	}
}

func TestChangeToALaterHotelKeepsTheEarlierHotels(t *testing.T) {
	p := example(t)
	before := Solve(p, nil)
	p.Hotels[2].Rooms = []plan.Rooms{{Size: 4, Count: 6}}
	if !reflect.DeepEqual(Solve(p, nil)[:2], before[:2]) {
		t.Error("a change to hotel 3 changes hotel 1 or 2")
	}
}

func TestKeptHotel(t *testing.T) {
	p := example(t)
	before := Solve(p, nil)
	if !reflect.DeepEqual(Solve(p, nil, before[0]), before) {
		t.Error("the same plan with hotel 1 kept gives different rooms")
	}
	p.Students = p.Students[1:]
	after := Solve(p, nil, before[0])
	if !reflect.DeepEqual(after[0], before[0]) {
		t.Errorf("got hotel 1 %v, want %v", after[0], before[0])
	}
	checkEachStudentHasOneBed(t, p, after[1:])
	for _, h := range after {
		if len(h.Repeats) > 0 {
			t.Errorf("%s: got repeats %v", h.Name, h.Repeats)
		}
	}
}

func TestHistoryKeepsPairsApart(t *testing.T) {
	tests := []struct {
		name    string
		history History
		want    Pair
	}{
		{
			"free choice",
			History{NewPair("AVERY", "Blake"): 1, NewPair("Avery", "Casey"): 1},
			NewPair("Avery", "Devon"),
		},
		{
			"two pairs again before one pair a third time",
			History{NewPair("Avery", "Blake"): 2, NewPair("Avery", "Casey"): 1, NewPair("Blake", "Devon"): 1, NewPair("Avery", "Devon"): 2},
			NewPair("Avery", "Casey"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := fourStudents(1)
			for n := range 20 {
				p.Seed = fmt.Sprintf("%06d", n)
				for _, r := range Solve(p, tt.history)[0].Rooms {
					if r.Students[0] == "Avery" && NewPair(r.Students[0], r.Students[1]) != tt.want {
						t.Errorf("seed %s: Avery rooms with %s", p.Seed, r.Students[1])
					}
				}
			}
		})
	}
}

func TestOutcomeStaysTheSame(t *testing.T) {
	var got []string
	for _, h := range Solve(fourStudents(4), nil) {
		got = append(got, fmt.Sprint(h.Rooms[0].Students, h.Rooms[1].Students))
	}
	want := []string{
		"[Avery Blake] [Casey Devon]",
		"[Blake Devon] [Avery Casey]",
		"[Blake Casey] [Avery Devon]",
		"[Avery Casey] [Blake Devon]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q. If the change is correct, raise Version", got, want)
	}
}

func BenchmarkExample(b *testing.B) {
	p := example(b)
	for b.Loop() {
		Solve(p, nil)
	}
}
