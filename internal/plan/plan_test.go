package plan

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func validPlan() *Plan {
	return &Plan{
		Schema:   1,
		Name:     "Winter trip",
		Month:    "2027-01",
		Seed:     "k7m2xq",
		Students: Students{"Avery", `Zoë "Zed" O'Neil`, "Blake"},
		Hotels: []Hotel{
			{Name: "First hotel", Rooms: []Rooms{{Size: 2, Count: 1}, {Size: 1, Count: 1}}},
			{Name: "Second hotel", Rooms: []Rooms{{Size: 4, Count: 1}}},
		},
	}
}

func TestSaveAndLoadGiveTheSamePlan(t *testing.T) {
	want := validPlan()
	path := filepath.Join(t.TempDir(), want.FileName())
	if err := want.Save(path, false); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "students = [\n  \"Avery\",\n") {
		t.Errorf("the file does not have one student per line:\n%s", text)
	}
}

func TestSaveWritesOneRoomPerLine(t *testing.T) {
	want := validPlan()
	want.Students[2] = "Bla\vke \\ 🏨" // a control character needs an escape that TOML knows
	want.Hotels[0].Outcome = Outcome{{want.Students[1], want.Students[2]}, {}}
	path := filepath.Join(t.TempDir(), "plan.toml")
	if err := want.Save(path, false); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const rooms = `outcome = [
  ["Zoë \"Zed\" O'Neil", "Bla\u000bke \\ 🏨"],
  [],
]

[[hotels.rooms]]
`
	if !strings.Contains(string(text), rooms) || strings.Count(string(text), "outcome") != 1 {
		t.Errorf("the file does not have one room per line, for hotel 1 only:\n%s", text)
	}
}

func TestSaveReplacesAFileOnlyOnRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.toml")
	if err := os.WriteFile(path, []byte(strings.Repeat("old text\n", 100)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validPlan().Save(path, false); !errors.Is(err, fs.ErrExist) {
		t.Errorf("got error %v, want fs.ErrExist", err)
	}
	if err := validPlan().Save(path, true); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Error(err)
	}
}

func TestValidate(t *testing.T) {
	if err := validPlan().Validate(); err != nil {
		t.Fatalf("the valid plan has an error: %v", err)
	}
	tests := []struct {
		name   string
		change func(*Plan)
		want   string
	}{
		{"schema", func(p *Plan) { p.Schema = 2 }, "schema is 2"},
		{"trip name", func(p *Plan) { p.Name = " " }, "the trip has no name"},
		{"month form", func(p *Plan) { p.Month = "2027-1" }, `month "2027-1"`},
		{"month range", func(p *Plan) { p.Month = "2027-13" }, `month "2027-13"`},
		{"seed length", func(p *Plan) { p.Seed = "k7m2x" }, `seed "k7m2x"`},
		{"seed characters", func(p *Plan) { p.Seed = "K7M2XQ" }, `seed "K7M2XQ"`},
		{"no students", func(p *Plan) { p.Students = nil }, "no students"},
		{"same student", func(p *Plan) { p.Students[2] = " AVERY " }, `student " AVERY " is in the list more than once`},
		{"student without a name", func(p *Plan) { p.Students[1] = " " }, "student 2 has no name"},
		{"hotel without a name", func(p *Plan) { p.Hotels[1].Name = "" }, "hotel 2 has no name"},
		{"no hotels", func(p *Plan) { p.Hotels = nil }, "no hotels"},
		{"same hotel", func(p *Plan) { p.Hotels[1].Name = "First hotel" }, `hotel "First hotel" is in the plan more than once`},
		{"room size", func(p *Plan) { p.Hotels[0].Rooms[1].Size = 0 }, "size 0 and count 1"},
		{"room count", func(p *Plan) { p.Hotels[0].Rooms[1].Count = -1 }, "size 1 and count -1"},
		{"stayed without rooms", func(p *Plan) { p.Hotels[0].Stayed = true }, `hotel "First hotel" has stayed = true, but its outcome does not fit its rooms`},
		{"stayed with a full room", func(p *Plan) { p.Hotels[0].Stayed, p.Hotels[0].Outcome = true, Outcome{{"A"}, {"B", "C"}} }, "does not fit its rooms"},
		{"stayed too early", func(p *Plan) { p.Hotels[1].Stayed, p.Hotels[1].Outcome = true, Outcome{{"A"}} }, `hotel "First hotel" before it does not`},
		{"too few beds", func(p *Plan) { p.Hotels[1].Rooms[0].Size = 2 }, `hotel "Second hotel" has 2 beds for 3 students`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validPlan()
			tt.change(p)
			err := p.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want %q", err, tt.want)
			}
		})
	}
}

func TestValidateAcceptsAStayedHotelForOtherStudents(t *testing.T) {
	p := validPlan()
	p.Hotels[0].Stayed = true
	p.Hotels[0].Outcome = Outcome{{"Avery", "Casey"}, {}} // Casey left the trip
	p.Students = append(p.Students, "Devon")              // and hotel 1 has 3 beds only
	if err := p.Validate(); err != nil {
		t.Error(err)
	}
}

func TestOutcomeFits(t *testing.T) {
	p := validPlan()
	p.Students = Students{"Avery", "Blake", "Casey"}
	for _, tt := range []struct {
		name    string
		outcome Outcome
		want    bool
	}{
		{"fits", Outcome{{"Avery", " BLAKE"}, {"Casey"}}, true},
		{"no outcome", nil, false},
		{"a room is missing", Outcome{{"Avery", "Blake"}}, false},
		{"a room is too full", Outcome{{"Avery"}, {"Blake", "Casey"}}, false},
		{"a student is missing", Outcome{{"Avery", "Blake"}, {}}, false},
		{"a student has two beds", Outcome{{"Avery", "Blake"}, {"Avery"}}, false},
		{"another person", Outcome{{"Avery", "Blake"}, {"Devon"}}, false},
	} {
		h := p.Hotels[0]
		h.Outcome = tt.outcome
		if got := p.OutcomeFits(h); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestReadReportsAllProblems(t *testing.T) {
	_, err := Read(strings.NewReader("schema = 1\nname = \"Trip\"\nmonth = \"May\"\nseed = \"k7m2xq\"\nstudent = [\"Avery\"]\n"))
	if err == nil {
		t.Fatal("got no error")
	}
	for _, want := range []string{`unknown key "student"`, `month "May"`, "no students", "no hotels"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not contain %q:\n%v", want, err)
		}
	}
}

func TestReadAcceptsAnUnfinishedDraft(t *testing.T) {
	const draft = "schema = 1\ndraft = true\nname = \"Trip\"\nstudents = [\"Avery\", \"avery\"]\n"
	p, err := Read(strings.NewReader(draft))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Draft || p.Name != "Trip" || len(p.Students) != 2 {
		t.Errorf("got %+v", p)
	}
	for text, want := range map[string]string{
		draft + "student = []\n":           `unknown key "student"`,
		draft + "hotels = \"First hotel\"": "hotels",
		"draft = \"yes\"\n":                "draft",
	} {
		if _, err := Read(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got error %v, want %q for:\n%s", err, want, text)
		}
	}
}

func TestSaveWritesDraftOnlyWhenItIsTrue(t *testing.T) {
	p := validPlan()
	for _, draft := range []bool{false, true} {
		p.Draft = draft
		path := filepath.Join(t.TempDir(), "plan.toml")
		if err := p.Save(path, false); err != nil {
			t.Fatal(err)
		}
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(text), "schema = 1\ndraft = true\nname = "); got != draft {
			t.Errorf("draft %v gives the file:\n%s", draft, text)
		}
	}
}

func TestReadShowsTheLineOfASyntaxError(t *testing.T) {
	_, err := Read(strings.NewReader("schema = 1\nname = Winter\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("got error %v, want line 2", err)
	}
}

func TestNewSeedIsValid(t *testing.T) {
	p := validPlan()
	for range 100 {
		p.Seed = NewSeed()
		if err := p.ValidateTrip(); err != nil || strings.ContainsAny(p.Seed, "ilou") {
			t.Fatalf("seed %q: %v", p.Seed, err)
		}
	}
}
