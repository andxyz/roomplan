package solver

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
)

type testCase struct {
	Name     string
	Seed     string
	Students int
	Hotels   []string // the rooms of each hotel, for example 10x2 1x1 for 10 rooms of 2 and 1 room of 1
}

func (c testCase) plan() *plan.Plan {
	p := &plan.Plan{Schema: plan.Schema, Name: c.Name, Month: "2027-01", Seed: c.Seed}
	for n := range c.Students {
		p.Students = append(p.Students, fmt.Sprintf("Student %02d", n+1))
	}
	for i, rooms := range c.Hotels {
		h := plan.Hotel{Name: fmt.Sprint("Hotel ", i+1)}
		for word := range strings.FieldsSeq(rooms) {
			var r plan.Rooms
			fmt.Sscanf(word, "%dx%d", &r.Count, &r.Size) // a wrong form leaves a 0, which Validate refuses
			h.Rooms = append(h.Rooms, r)
		}
		p.Hotels = append(p.Hotels, h)
	}
	return p
}

func readTestdata(t *testing.T, name string, value any) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestCases(t *testing.T) {
	var cases []testCase
	readTestdata(t, "cases.json", &cases)
	names := map[string]bool{}
	for _, c := range cases {
		names[c.Name] = true
	}
	if len(names) != 100 {
		t.Errorf("got %d different names, want 100", len(names))
	}
	var verified struct {
		SolverVersion int `json:"solver_version"`
		Cases         map[string]struct{ Cost []int }
	}
	readTestdata(t, "verified.json", &verified)
	if verified.SolverVersion != Version {
		t.Fatalf("verified.json is for solver version %d, not %d. Run: mise run verify_solver", verified.SolverVersion, Version)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if c.Students < 20 || c.Students > 40 {
				t.Errorf("got %d students, want 20 to 40", c.Students)
			}
			if len(c.Hotels) < 2 || len(c.Hotels) > 10 {
				t.Errorf("got %d hotels, want 2 to 10", len(c.Hotels))
			}
			p := c.plan()
			if err := p.Validate(); err != nil {
				t.Fatal(err)
			}
			hotels := Solve(p, nil)
			checkEachStudentHasOneBed(t, p, hotels)
			want := verified.Cases[c.Name].Cost
			if len(want) != len(hotels) {
				t.Fatalf("verified.json has %d hotels, want %d. Run: mise run verify_solver", len(want), len(hotels))
			}
			for i, h := range hotels {
				got := 0
				for _, r := range h.Repeats {
					got += r.TimesBefore * r.TimesBefore
				}
				if got > want[i] {
					t.Errorf("%s: got cost %d, want %d or less", h.Name, got, want[i])
				}
			}
		})
	}
}
