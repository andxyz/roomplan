package solver

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	tries       = 1000
	swapsPerTry = 3 // random swaps that change the best rooms for the next try
)

func search(cost [][]int, sizes []int, rng *rand.Rand) [][]int {
	empty := len(cost) - 1
	var beds, roomOf []int // the student in each bed, and the room of each bed
	for room, size := range sizes {
		for range size {
			beds = append(beds, min(len(beds), empty))
			roomOf = append(roomOf, room)
		}
	}
	rooms := make([][]int, len(sizes)) // each room is a window on beds
	first := 0
	for room, size := range sizes {
		rooms[room] = beds[first : first+size]
		first += size
	}
	swap := func(i, j int) { beds[i], beds[j] = beds[j], beds[i] }
	costIn := func(student, room int) int {
		sum := 0
		for _, other := range rooms[room] {
			sum += cost[student][other]
		}
		return sum
	}
	swapCost := func(i, j int) int {
		a, b, roomA, roomB := beds[i], beds[j], roomOf[i], roomOf[j]
		before := costIn(a, roomA) + costIn(b, roomB)
		after := costIn(a, roomB) + costIn(b, roomA) - 2*cost[a][b] // a and b change places, so they do not meet
		return after - before
	}

	rng.Shuffle(len(beds), swap)
	best := slices.Clone(beds)
	bestCost := math.MaxInt
	for range tries {
		for improved := true; improved; {
			improved = false
			for i := range beds {
				for j := i + 1; j < len(beds); j++ {
					if roomOf[i] != roomOf[j] && swapCost(i, j) < 0 {
						swap(i, j)
						improved = true
					}
				}
			}
		}
		total := 0
		for bed, student := range beds {
			total += costIn(student, roomOf[bed])
		}
		if total <= bestCost { // rooms with the same cost can lead to better rooms
			copy(best, beds)
			bestCost = total
		}
		if bestCost == 0 {
			break
		}
		copy(beds, best)
		for range swapsPerTry {
			swap(rng.IntN(len(beds)), rng.IntN(len(beds)))
		}
	}
	copy(beds, best)
	return rooms
}
