package cli

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/andxyz/roomplan/internal/roster"
)

func TestTemplatesReadBack(t *testing.T) {
	dir := t.TempDir()
	for _, kind := range []string{"students", "hotels"} {
		if _, _, err := run(t, "template", kind, "-o", filepath.Join(dir, kind+".csv")); err != nil {
			t.Fatal(err)
		}
	}
	if students, err := roster.Students(filepath.Join(dir, "students.csv")); err != nil || len(students) != 2 {
		t.Errorf("got students %v and error %v", students, err)
	}
	if hotels, err := roster.Hotels(filepath.Join(dir, "hotels.csv")); err != nil || len(hotels) != 3 {
		t.Errorf("got hotels %v and error %v", hotels, err)
	}
	if _, _, err := run(t, "template", "hotels", "-o", filepath.Join(dir, "students.csv")); !errors.Is(err, fs.ErrExist) {
		t.Errorf("existing file: got error %v, want fs.ErrExist", err)
	}
}
