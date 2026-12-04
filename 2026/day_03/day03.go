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

	for row := 0; row < len(inputLines)-1; row++ {
		// Start by scanning the line, looking for tree (#) chars
		line := inputLines[row]
		for col := 0; col < len(line)-1; col++ {
			if line[col] == '.' {
				// Not of interest, skip
				continue
			}

			// Found a tree. From here, we scan all of the remaining points to see if we can find any others,
			// at any orientation. The trick we're using here is that the first tree is the top left, so the next
			// one we're looking for is the top right, which must be at the same row or lower, and always to the
			// right of the first one.
			for nextRow, colStart := row, col+1; nextRow < len(inputLines)-1; nextRow++ {
				nextLine := inputLines[nextRow]
				for nextCol := colStart; nextCol < len(nextLine); nextCol++ {
					if nextLine[nextCol] == '#' {
						if isSquare(row, col, nextRow, nextCol, inputLines) {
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

	if p3Row < 0 || p3Row >= len(inputLines) ||
		p3Col < 0 || p3Col >= len(inputLines[p3Row]) ||
		p4Row < 0 || p4Row >= len(inputLines) ||
		p4Col < 0 || p4Col >= len(inputLines[p4Row]) {
		return false
	}

	if inputLines[p3Row][p3Col] == '#' && inputLines[p4Row][p4Col] == '#' {
		return true
	}

	return false
}
