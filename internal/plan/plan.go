package plan

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/BurntSushi/toml"
)

const Schema = 1

type Plan struct {
	Schema   int      `toml:"schema" json:"schema"`
	Draft    bool     `toml:"draft,omitempty" json:"draft,omitempty"`
	Name     string   `toml:"name" json:"name"`
	Month    string   `toml:"month" json:"month"`
	Seed     string   `toml:"seed" json:"seed"`
	Students Students `toml:"students" json:"students"`
	Hotels   []Hotel  `toml:"hotels" json:"hotels"`
}

type Students []string

type Hotel struct {
	Name    string  `toml:"name" json:"name"`
	Outcome Outcome `toml:"outcome,omitempty" json:"outcome,omitempty"`
	Rooms   []Rooms `toml:"rooms" json:"rooms"`
}

type Outcome [][]string // the names in each room, in room order

type Rooms struct {
	Size  int `toml:"size" json:"size"`
	Count int `toml:"count" json:"count"`
}

func (h Hotel) Beds() int {
	beds := 0
	for _, r := range h.Rooms {
		beds += r.Size * r.Count
	}
	return beds
}

func (s Students) MarshalTOML() ([]byte, error) { return marshalLines(s) }
func (o Outcome) MarshalTOML() ([]byte, error)  { return marshalLines(o) }

func marshalLines[E any](list []E) ([]byte, error) { // the encoder writes an array on one line, which is hard to edit
	var b bytes.Buffer
	b.WriteString("[\n")
	for _, item := range list {
		line, err := toml.Marshal(map[string]E{"x": item})
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "  %s,\n", bytes.TrimSpace(bytes.TrimPrefix(line, []byte("x = "))))
	}
	b.WriteString("]")
	return b.Bytes(), nil
}

func Decode(r io.Reader) (*Plan, error) { // the plan can have problems, and Validate lists them
	var p Plan
	meta, err := toml.NewDecoder(r).Decode(&p)
	if err != nil {
		return nil, err
	}
	var problems []error
	for _, key := range meta.Undecoded() {
		problems = append(problems, fmt.Errorf("unknown key %q", key))
	}
	if len(problems) > 0 && !p.Draft {
		problems = append(problems, p.Validate())
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return &p, nil
}

func Read(r io.Reader) (*Plan, error) { // only a draft can have problems
	p, err := Decode(r)
	if err == nil && !p.Draft {
		err = p.Validate()
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func Load(path string) (*Plan, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s is not a valid plan file:\n%w", path, err)
	}
	return p, nil
}

func (p *Plan) Save(path string, replace bool) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !replace {
		flags |= os.O_EXCL
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return err
	}
	fmt.Fprintln(f, "# roomplan plan file. Edit the students and the rooms, then run: roomplan solve <file>")
	enc := toml.NewEncoder(f)
	enc.Indent = ""
	return errors.Join(enc.Encode(p), f.Close())
}

func (p *Plan) FileName() string {
	return fmt.Sprintf("%s-roomplan_%s.toml", p.Month, p.Seed)
}

func NewSeed() string {
	const alphabet = "0123456789abcdefghjkmnpqrstvwxyz" // no i, l, o or u, so a person can read a seed aloud
	seed := make([]byte, 6)
	rand.Read(seed)
	for i, b := range seed {
		seed[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(seed)
}
