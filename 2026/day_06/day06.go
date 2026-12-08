package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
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

	// Build the graph
	graph := buildGraph(inputLines)

	// Part 1 - identify centre node
	part1Start := time.Now()
	centerNode, minEcc := -1, math.MaxInt
	for node := range graph {
		ecc := calcEccentricity(graph, node)
		if ecc < minEcc {
			minEcc = ecc
			centerNode = node
		}
	}

	fmt.Printf("Part 1: %d (%v)\n", centerNode, time.Since(part1Start))

	fmt.Printf("Execution time: %v\n", time.Since(startTime))

}

func buildGraph(inputLines []string) map[int]map[int]struct{} {
	graph := map[int]map[int]struct{}{}

	for _, line := range inputLines {
		parts := strings.Split(line, "-")
		sourceLight, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}

		sourceConnections, ok := graph[sourceLight]
		if !ok {
			sourceConnections = map[int]struct{}{}
			graph[sourceLight] = sourceConnections
		}

		connParts := strings.SplitSeq(parts[1], ",")

		for str := range connParts {
			connLight, err := strconv.Atoi(str)
			if err != nil {
				panic(err)
			}

			sourceConnections[connLight] = struct{}{}

			connConnections, ok := graph[connLight]
			if !ok {
				connConnections = map[int]struct{}{}
				graph[connLight] = connConnections
			}
			connConnections[sourceLight] = struct{}{}
		}

	}

	return graph
}

type path struct {
	node   int
	length int
}

func calcEccentricity(graph map[int]map[int]struct{}, start int) int {
	visited := map[int]int{}
	queue := []path{{node: start, length: 0}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if _, ok := visited[current.node]; ok {
			continue
		}

		visited[current.node] = current.length

		for n := range graph[current.node] {
			if _, ok := visited[n]; !ok {
				queue = append(queue, path{node: n, length: current.length + 1})
			}
		}
	}

	delete(visited, start)

	maxLength := 0
	for _, length := range visited {
		if length > maxLength {
			maxLength = length
		}
	}

	return maxLength
}

// func buildRectangle(graph map[int]map[int]struct{}) {
// 	// Start by looking for a corner node, which will have exactly two neighbors
// 	startCorner := -1
// 	for node, neighbors := range graph {
// 		if len(neighbors) == 2 {
// 			fmt.Printf("Corner node found: %d\n", node)
// 			startCorner = node
// 			break
// 		}
// 	}

// 	// From this corner, find an edge and follow it
// 	x, y := 0, 0
// 	grid := map[point]int{}
// 	visited := map[int]struct{}{}
// 	visited[startCorner] = struct{}{}
// 	grid[point{x: x, y: y}] = startCorner
// 	current := slices.Collect(maps.Keys(graph[startCorner]))[0]

// 	for current > -1 {
// 		visited[current] = struct{}{}

// 		// Check current neighbours for an edge

// 	}
// }

type point struct {
	x, y int
}

var directions = [][]int{
	{1, 0},
	{0, 1},
	{-1, 0},
	{0, -1},
}

// func buildRectangle(graph map[int]map[int]struct{}, centre int) {
// 	x, y := 0, 0
// 	grid := map[point]int{}
// 	visited := map[int]struct{}{}

// 	grid[point{x: x, y: y}] = centre
// 	visited[centre] = struct{}{}

// 	// Find two adjacent nodes that can see the same different neighbour (that's not the centre)
// 	nList := slices.Collect(maps.Keys(graph[centre]))

// }
