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
	Schema   int      `toml:"schema"`
	Draft    bool     `toml:"draft,omitempty"`
	Name     string   `toml:"name"`
	Month    string   `toml:"month"`
	Seed     string   `toml:"seed"`
	Students Students `toml:"students"`
	Hotels   []Hotel  `toml:"hotels"`
}

type Students []string

type Hotel struct {
	Name  string  `toml:"name"`
	Rooms []Rooms `toml:"rooms"`
}

type Rooms struct {
	Size  int `toml:"size"`
	Count int `toml:"count"`
}

func (h Hotel) Beds() int {
	beds := 0
	for _, r := range h.Rooms {
		beds += r.Size * r.Count
	}
	return beds
}

func (s Students) MarshalTOML() ([]byte, error) { // the encoder writes an array on one line, which is hard to edit
	var b bytes.Buffer
	b.WriteString("[\n")
	for _, name := range s {
		fmt.Fprintf(&b, "  %q,\n", name)
	}
	b.WriteString("]")
	return b.Bytes(), nil
}

func Decode(r io.Reader) (*Plan, error) { // an error for an unknown key still comes with the plan
	var p Plan
	meta, err := toml.NewDecoder(r).Decode(&p)
	if err != nil {
		return nil, err
	}
	var problems []error
	for _, key := range meta.Undecoded() {
		problems = append(problems, fmt.Errorf("unknown key %q", key))
	}
	return &p, errors.Join(problems...)
}

func Read(r io.Reader) (*Plan, error) { // a draft can have problems, and Validate lists them
	p, err := Decode(r)
	if p != nil && !p.Draft {
		err = errors.Join(err, p.Validate())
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
