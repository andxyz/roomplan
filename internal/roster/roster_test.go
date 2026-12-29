package roster

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/andxyz/roomplan/internal/plan"
)

func write(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStudents(t *testing.T) {
	tests := []struct {
		name, file, text string
		want             []string
	}{
		{"text", "names.txt", "# Class 7B\r\nAvery Example\r\n\r\n  Zoë Example  \r\nBlake", []string{"Avery Example", "Zoë Example", "Blake"}},
		{"csv from Excel", "names.CSV", "\ufeffNAME\r\nAvery\r\nBlake\r\n", []string{"Avery", "Blake"}},
		{"csv with more columns", "names.csv", "class,Name ,notes\n7B,\"Example, Avery\",\"a \"\"note\"\"\"\n,,\n7C,Blake,\n", []string{"Example, Avery", "Blake"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Students(write(t, tt.file, tt.text))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHotels(t *testing.T) {
	got, err := Hotels(write(t, "hotels.csv", "room_count,hotel,room_size\n10,First hotel,2\n7,Second hotel,3\n1,First hotel,1\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []plan.Hotel{
		{Name: "First hotel", Rooms: []plan.Rooms{{Size: 2, Count: 10}, {Size: 1, Count: 1}}},
		{Name: "Second hotel", Rooms: []plan.Rooms{{Size: 3, Count: 7}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestErrors(t *testing.T) {
	students := func(path string) error { _, err := Students(path); return err }
	hotels := func(path string) error { _, err := Hotels(path); return err }
	tests := []struct {
		name string
		read func(string) error
		text string
		want string
	}{
		{"no name column", students, "student\nAvery\n", `no column "name"`},
		{"empty file", students, "", "the file is empty"},
		{"not UTF-8", students, "name\nZo\xeb\n", "not UTF-8"},
		{"size in words", hotels, "hotel,room_size,room_count\nFirst hotel,two,10\n", `room_size "two"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.read(write(t, "file.csv", tt.text))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want %q", err, tt.want)
			}
		})
	}
}
