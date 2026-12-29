package roster

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/andxyz/roomplan/internal/plan"
)

const StudentsTemplate = `name
Avery Example
Blake Example
`

const HotelsTemplate = `hotel,room_size,room_count
First hotel,2,10
First hotel,1,1
Second hotel,2,6
Second hotel,3,3
Third hotel,3,7
`

func Students(path string) ([]string, error) {
	var names []string
	if strings.EqualFold(filepath.Ext(path), ".csv") {
		rows, err := readCSV(path, "name")
		for _, row := range rows {
			names = append(names, row[0])
		}
		return names, err
	}
	text, err := readText(path)
	for line := range strings.Lines(text) {
		if name := strings.TrimSpace(line); name != "" && name[0] != '#' {
			names = append(names, name)
		}
	}
	return names, err
}

func Hotels(path string) ([]plan.Hotel, error) {
	rows, err := readCSV(path, "hotel", "room_size", "room_count")
	if err != nil {
		return nil, err
	}
	var hotels []plan.Hotel
	for _, row := range rows {
		size, sizeErr := strconv.Atoi(row[1])
		count, countErr := strconv.Atoi(row[2])
		if sizeErr != nil || countErr != nil {
			return nil, fmt.Errorf("hotel %q: room_size %q and room_count %q must be whole numbers", row[0], row[1], row[2])
		}
		i := slices.IndexFunc(hotels, func(h plan.Hotel) bool { return h.Name == row[0] })
		if i < 0 {
			i = len(hotels)
			hotels = append(hotels, plan.Hotel{Name: row[0]})
		}
		hotels[i].Rooms = append(hotels[i].Rooms, plan.Rooms{Size: size, Count: count})
	}
	return hotels, nil
}

func readText(path string) (string, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(text) { // an old Excel format, which breaks names such as Zoë
		return "", errors.New("the file is not UTF-8 text. In Excel, save it as CSV UTF-8")
	}
	return strings.TrimPrefix(string(text), "\ufeff"), nil // Excel writes a byte order mark
}

func readCSV(path string, columns ...string) ([][]string, error) {
	text, err := readText(path)
	if err != nil {
		return nil, err
	}
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.New("the file is empty")
	}
	index := make([]int, len(columns))
	for i, column := range columns {
		index[i] = slices.IndexFunc(records[0], func(title string) bool { return strings.EqualFold(strings.TrimSpace(title), column) })
		if index[i] < 0 {
			return nil, fmt.Errorf("the first row has no column %q", column)
		}
	}
	var rows [][]string
	for _, record := range records[1:] {
		row := make([]string, len(columns))
		for i := range columns {
			row[i] = strings.TrimSpace(record[index[i]])
		}
		if strings.Join(row, "") != "" { // Google Sheets can export empty rows
			rows = append(rows, row)
		}
	}
	return rows, nil
}
