package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	var inputLines []string
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		inputLines = append(inputLines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Println(err)
		os.Exit(1)
	}

	part1(inputLines)
	part2(inputLines)
}

func part1(inputLines []string) {
	startTime := time.Now()

	squareCount := 0

	for row := 0; row < len(inputLines)-1; row++ {
		// Start by scanning the line, looking for tree (#) chars
		line := inputLines[row]
		for col := 0; col < len(line)-1; col++ {
			if line[col] == '.' {
				// Not of interest, skip
				continue
			}

			// Found a tree. Now scan along to see if there's another one
			for nextCol := col + 1; nextCol < len(line); nextCol++ {
				if line[nextCol] == '.' {
					continue
				}

				// Found another tree. Calculate distance to the first
				diff := nextCol - col

				// Now check for matching points in a lower row
				if row+diff < len(inputLines) {
					nextLine := inputLines[row+diff]
					if nextLine[col] == '#' && nextLine[nextCol] == '#' {
						// Found a square!
						squareCount++
					}
				}
			}
		}
	}

	fmt.Printf("Part 1: %d (%v)\n", squareCount, time.Since(startTime))
}

func part2(inputLines []string) {
	startTime := time.Now()

	squareCount := 0

	for p1Row := 0; p1Row < len(inputLines)-1; p1Row++ {
		// Start by scanning the line, looking for tree (#) chars
		line := inputLines[p1Row]
		for p1Col := 0; p1Col < len(line)-1; p1Col++ {
			if line[p1Col] == '.' {
				// Not of interest, skip
				continue
			}

			// Found a tree. From here, we scan (almost) all of the remaining points to see if we can find any others,
			// at any orientation. The trick we're using here is that the first tree is the top left (p1), so the next
			// one we're looking for is the top right (p2), which must be at the same row or lower, and always to the
			// right of the p1.
			for p2Row := p1Row; p2Row < len(inputLines)-1; p2Row++ {
				nextLine := inputLines[p2Row]
				for p2Col := p1Col + 1; p2Col < len(nextLine); p2Col++ {
					if nextLine[p2Col] == '#' {
						if isSquare(p1Row, p1Col, p2Row, p2Col, inputLines) {
							squareCount++
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part 2:%d (%v)\n", squareCount, time.Since(startTime))
}

func isSquare(p1Row, p1Col, p2Row, p2Col int, inputLines []string) bool {

	diffRow := p2Row - p1Row
	diffCol := p2Col - p1Col

	p3Row, p3Col := p1Row+diffCol, p1Col-diffRow
	p4Row, p4Col := p3Row+diffRow, p3Col+diffCol

	// We only need to check that p3 and p4 are not beyond the bottom (since they cannot be above
	// the top) and p3 and p4 are not beyond the left edge (since they cannot be to the right of the grid)
	if p3Row >= len(inputLines) || p4Row >= len(inputLines) || p3Col < 0 || p4Col < 0 {
		return false
	}

	return inputLines[p3Row][p3Col] == '#' && inputLines[p4Row][p4Col] == '#'
}
