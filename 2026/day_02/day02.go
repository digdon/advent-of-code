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

	startTime := time.Now()

	patternPosMap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	program := inputLines[0]

	// Part 1
	distance := 0
	currPos := 0

	for _, c := range program {
		nextPos := patternPosMap[c]

		if nextPos > currPos {
			distance += nextPos - currPos
		} else {
			value := nextPos - currPos + len(patternPosMap)
			distance += value
		}

		currPos = nextPos
	}

	fmt.Println("Part 1:", distance)

	// Part 2
	// Start by counting the number of waypoints of each colour
	colourCountMap := map[rune]int{}

	for _, c := range program {
		colourCountMap[c]++
	}

	// Now we process the waypoints in an order we know will maximize the distances
	distance, currPos = 0, 0
	for _, c := range "rvbgyo" {
		colourCount, ok := colourCountMap[c]

		if !ok {
			continue
		}

		// For each colour set in the program, we first work out how far away it is from the previous one
		nextPos := patternPosMap[c]
		firstJump := 0

		if nextPos > currPos {
			firstJump = nextPos - currPos
		} else {
			firstJump = nextPos - currPos + len(patternPosMap)
		}

		// Once we've worked out the distance to the "first" waypoint of the block, we then know the remaining count are all the maximum
		// distance away, so calculate that and add
		distance += firstJump + ((colourCount - 1) * len(patternPosMap))
		currPos = nextPos
	}

	fmt.Println("Part 2:", distance)

	fmt.Println("Execution Time:", time.Since(startTime))
}
