package plan

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var seedPattern = regexp.MustCompile(`^[a-z0-9]{6}$`)

func (p *Plan) Validate() error {
	return errors.Join(p.ValidateTrip(), p.ValidateStudents(), p.ValidateHotels())
}

func (p *Plan) ValidateTrip() error {
	var problems []error
	if p.Schema != Schema {
		problems = append(problems, fmt.Errorf("schema is %d, but this version of roomplan reads schema %d", p.Schema, Schema))
	}
	if strings.TrimSpace(p.Name) == "" {
		problems = append(problems, errors.New("the trip has no name"))
	}
	if _, err := time.Parse("2006-01", p.Month); err != nil {
		problems = append(problems, fmt.Errorf("month %q does not have the form YYYY-MM", p.Month))
	}
	if !seedPattern.MatchString(p.Seed) {
		problems = append(problems, fmt.Errorf("seed %q does not have 6 characters from a-z and 0-9", p.Seed))
	}
	return errors.Join(problems...)
}

func (p *Plan) ValidateStudents() error {
	if len(p.Students) == 0 {
		return errors.New("the plan has no students")
	}
	var problems []error
	seen := map[string]bool{}
	for i, name := range p.Students {
		key := NameKey(name)
		if key == "" {
			problems = append(problems, fmt.Errorf("student %d has no name", i+1))
		} else if seen[key] {
			problems = append(problems, fmt.Errorf("student %q is in the list more than once", name))
		}
		seen[key] = true
	}
	return errors.Join(problems...)
}

func (p *Plan) ValidateHotels() error {
	if len(p.Hotels) == 0 {
		return errors.New("the plan has no hotels")
	}
	var problems []error
	seen := map[string]bool{}
	for i, h := range p.Hotels {
		if strings.TrimSpace(h.Name) == "" {
			problems = append(problems, fmt.Errorf("hotel %d has no name", i+1))
		} else if seen[h.Name] {
			problems = append(problems, fmt.Errorf("hotel %q is in the plan more than once", h.Name))
		}
		seen[h.Name] = true
		for _, r := range h.Rooms {
			if r.Size < 1 || r.Count < 1 {
				problems = append(problems, fmt.Errorf("hotel %q has a room with size %d and count %d, but both must be 1 or more", h.Name, r.Size, r.Count))
			}
		}
		if h.Stayed {
			if !h.HasOutcome() {
				problems = append(problems, fmt.Errorf("hotel %q has stayed = true, but its outcome does not fit its rooms", h.Name))
			}
			if i > 0 && !p.Hotels[i-1].Stayed {
				problems = append(problems, fmt.Errorf("hotel %q has stayed = true, but hotel %q before it does not", h.Name, p.Hotels[i-1].Name))
			}
		} else if h.Beds() < len(p.Students) {
			problems = append(problems, fmt.Errorf("hotel %q has %d beds for %d students", h.Name, h.Beds(), len(p.Students)))
		}
	}
	return errors.Join(problems...)
}

func NameKey(name string) string { // two names with the same key are the same student
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}
