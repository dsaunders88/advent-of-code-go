package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/dsaunders88/advent-of-code-2025/utils/data"
)

const INPUT_FILE string = "2026/02/input.txt"

func main() {
	fmt.Println("  **")
	fmt.Println("  /\\ --------------------------")
	fmt.Println(" / °\\ 2026: Day 02 Solutions ~~")
	fmt.Println("/° ・\\ ------------------------")

	var total1, total2 int

	input := data.ReadAsString(INPUT_FILE)
	instructions := strings.Split(input, "")

	// lookup map of symbol: waypoint index
	waypointsLookup := map[string]int{}
	for i, part := range strings.Split("roygbv", "") {
		waypointsLookup[part] = i
	}

	// part 2 - set up map of idx:symbol
	allPointsRef := map[int]string{}

	current := 0
	for i, next := range instructions {
		total1 += getDistance(current, waypointsLookup[next])
		current = waypointsLookup[next]
		// part 2
		allPointsRef[i] = next
	}

	// part 2 - new ordered instructions
	lastPoint := "r"
	// while points exist in map, loop through everything to find farthest distance
	for len(allPointsRef) > 0 {
		var nextFarthestIdx, farthest int
		for i, symbol := range allPointsRef {
			distance := getDistance(waypointsLookup[lastPoint], waypointsLookup[symbol])
			if distance >= farthest {
				farthest = distance
				nextFarthestIdx = i
			}
		}
		total2 += farthest
		lastPoint = allPointsRef[nextFarthestIdx]
		// remove the highest entry from the map
		delete(allPointsRef, nextFarthestIdx)
	}

	fmt.Println("Part 1:", total1)
	fmt.Println("Part 2:", total2)
}

// The distance between two waypoints
func getDistance(current, next int) int {
	switch {
	case next == current:
		return 6
	case next < current:
		reset := math.Abs(float64(6 - current))
		return int(reset) + next
	default:
		return next - current
	}
}
