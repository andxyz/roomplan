package solver

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/andxyz/roomplan/internal/plan"
)

const Version = 2 // raise this when a change gives different rooms for the same plan and history

type Hotel struct {
	Name    string   `json:"name"`
	Rooms   []Room   `json:"rooms"`
	Repeats []Repeat `json:"repeats,omitzero"` // nil for an outcome from the history store
}

type Room struct {
	Position int      `json:"position"`
	Size     int      `json:"size"`
	Students []string `json:"students"`
}

type Repeat struct {
	Students    [2]string `json:"students"`
	TimesBefore int       `json:"times_before"`
}

type Pair [2]string

type History map[Pair]int

func NewPair(a, b string) Pair {
	a, b = plan.NameKey(a), plan.NameKey(b)
	return Pair{min(a, b), max(a, b)}
}

func Solve(p *plan.Plan, history History, kept ...Hotel) []Hotel { // kept holds the first hotels, whose rooms do not change
	together := History{}
	maps.Copy(together, history)
	students := slices.Sorted(slices.Values(p.Students)) // the order of the names in the file has no effect
	hotels := slices.Clone(kept)
	for i := range hotels {
		hotels[i].Repeats = together.add(hotels[i].Rooms)
	}
	for i, h := range p.Hotels[len(kept):] {
		seed := sha256.Sum256(fmt.Appendf(nil, "%s %d", p.Seed, len(kept)+i+1))
		hotel := Hotel{Name: h.Name, Rooms: fillRooms(students, h, together, rand.New(rand.NewChaCha8(seed)))}
		hotel.Repeats = together.add(hotel.Rooms)
		hotels = append(hotels, hotel)
	}
	return hotels
}

func (h History) add(rooms []Room) []Repeat {
	repeats := []Repeat{}
	for _, room := range rooms {
		for i, a := range room.Students {
			for _, b := range room.Students[i+1:] {
				pair := NewPair(a, b)
				if h[pair] > 0 {
					repeats = append(repeats, Repeat{Students: [2]string{a, b}, TimesBefore: h[pair]})
				}
				h[pair]++
			}
		}
	}
	return repeats
}

func fillRooms(students []string, hotel plan.Hotel, together History, rng *rand.Rand) []Room {
	empty := len(students) // the index of an empty bed, which costs 0 with each student
	cost := make([][]int, empty+1)
	for i := range cost {
		cost[i] = make([]int, empty+1)
	}
	for i, a := range students {
		for j, b := range students {
			times := together[NewPair(a, b)]
			cost[i][j] = times * times
		}
	}
	var sizes []int
	for _, r := range hotel.Rooms {
		sizes = append(sizes, slices.Repeat([]int{r.Size}, r.Count)...)
	}

	var rooms []Room
	for i, beds := range search(cost, sizes, rng) {
		room := Room{Position: i + 1, Size: len(beds), Students: []string{}}
		slices.Sort(beds)
		for _, student := range beds {
			if student != empty {
				room.Students = append(room.Students, students[student])
			}
		}
		rooms = append(rooms, room)
	}
	return rooms
}
