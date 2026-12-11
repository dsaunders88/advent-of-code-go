package main

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/dsaunders88/advent-of-code-2025/utils/data"
)

const INPUT_FILE string = "2026/03/input.txt"

func main() {
	fmt.Println("  **")
	fmt.Println("  /\\ --------------------------")
	fmt.Println(" / °\\ 2026: Day 03 Solutions ~~")
	fmt.Println("/° ・\\ ------------------------")

	var total1, total2 int

	input := data.ReadAsLines(INPUT_FILE)
	numRows := len(input)
	locations := make([][]int, numRows) // also eq row length

	// grid of `#` location indexes
	for i, row := range input {
		pattern := regexp.MustCompile(`#`)
		found := pattern.FindAllStringIndex(row, -1)

		for _, f := range found {
			locations[i] = append(locations[i], f[0])
		}
	}

	for i, row := range locations {
		// skip empty rows & last row
		if len(row) == 0 || i == len(locations)-1 {
			continue
		}

		for j, cell := range row {
			// skip last cell in row
			if j == len(locations)-1 {
				continue
			}

			// part 2 - rotated squares - only look past current row
			for i2, nextRow := range locations[i+1:] {
				nextRowIdx := i + i2 + 1

				for _, nextCell := range nextRow {
					// only look past current cell index for next point to try in lower rows
					if nextCell > cell {
						// coords of the next cell to try to find square
						secondPoint := [2]int{nextRowIdx, nextCell}
						// row, cell distance on graph between first and second points
						xyDistance := [2]int{nextCell - cell, i2 + 1}
						// from second point, check down using "rotated" xy distance for hypothetical 3rd point
						thirdPointCheck := [2]int{secondPoint[0] + xyDistance[0], secondPoint[1] - xyDistance[1]}
						// boundary check
						if thirdPointCheck[0] < len(locations) && thirdPointCheck[1] >= 0 {
							if slices.Contains(locations[thirdPointCheck[0]], thirdPointCheck[1]) {
								// rotate xy dist again
								fourthPointCheck := [2]int{thirdPointCheck[0] - xyDistance[1], thirdPointCheck[1] - xyDistance[0]}
								// row must be in matrix
								if fourthPointCheck[1] >= 0 {
									if slices.Contains(locations[fourthPointCheck[0]], fourthPointCheck[1]) {
										total2++
									}
								}
							}
						}
					}
				}
			}

			// part 1
			// compare current cell index to all next (to the right) in same row
			for _, next := range row[j+1:] {
				// for two pairs, see if these idices exist in the row i+length down
				length := next - cell
				checkRowIdx := i + length

				// make sure check row doesn't go beyond bounds of matrix and isn't empty
				if checkRowIdx < numRows && len(locations[checkRowIdx]) > 0 {
					checkRow := locations[checkRowIdx]
					if slices.Contains(checkRow, cell) && slices.Contains(checkRow, next) {
						total1++
						// add to part 2
						total2++
					}
				}
			}
		}
	}

	fmt.Println("Part 1:", total1)
	fmt.Println("Part 2:", total2)
}
