package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/dsaunders88/advent-of-code-2025/utils/data"
)

const INPUT_FILE string = "2026/01/input.txt"

type Crate struct {
	id     int
	number int
}

func main() {
	fmt.Println("  **")
	fmt.Println("  /\\ --------------------------")
	fmt.Println(" / °\\ 2026: Day 01 Solutions ~~")
	fmt.Println("/° ・\\ ------------------------")

	var total1, total2 int

	input := data.ReadAsString(INPUT_FILE)

	// map of ids, times appeared
	common := map[int]*Crate{}

	for row := range strings.SplitSeq(input, "\n") {
		id, _ := strconv.Atoi(row)
		if val, ok := common[id]; ok {
			common[id].number = val.number + 1
		} else {
			common[id] = &Crate{id, 1}
		}
	}

	// sort values by total appearance
	list := slices.SortedFunc(maps.Values(common), func(a, b *Crate) int {
		return cmp.Compare(b.number, a.number)
	})

	// first 3
	total1 = 1
	for _, v := range list[:3] {
		total1 *= v.id
	}

	// last 3
	total2 = 1
	for _, v := range list[len(list)-3:] {
		total2 *= v.id
	}

	fmt.Println("Part 1:", total1)
	fmt.Println("Part 2:", total2)
}
