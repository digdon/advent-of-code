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

	part1(graph)
	part2(graph)

	fmt.Printf("Execution time: %v\n", time.Since(startTime))
}

func part1(graph map[int][]int) {
	startTime := time.Now()

	centerNode, minEcc := -1, math.MaxInt
	for node := range graph {
		ecc := calcEccentricity(graph, node)
		if ecc < minEcc {
			minEcc = ecc
			centerNode = node
		}
	}

	fmt.Printf("Part 1: %d (%v)\n", centerNode, time.Since(startTime))
}

type Anchor struct {
	node  int
	point Point
}

func part2(graph map[int][]int) {
	startTime := time.Now()

	p2026 := Point{}
	anchors := []Anchor{
		{node: 1, point: Point{x: 47, y: 30}},
		{node: 2, point: Point{x: 29, y: 59}},
		{node: 3, point: Point{x: 56, y: 35}},
	}

	// Find all corners (degree 2)
	var corners []int
	for node := range graph {
		if len(graph[node]) == 2 {
			corners = append(corners, node)
		}
	}

	// Work out paths between all corners
	cornerPaths := map[[2]int][]int{}
	for _, c1 := range corners {
		maxLen, maxCorner := 0, -1 // Keep track of the longest path and the corresponding corner
		for _, c2 := range corners {
			if c1 == c2 {
				continue
			}
			path := findPath(graph, c1, c2)
			cornerPaths[[2]int{c1, c2}] = path
			cornerPaths[[2]int{c2, c1}] = reversePath(path)
			if len(path) > maxLen {
				maxLen = len(path)
				maxCorner = c2
			}
		}

		// We're assuming that the longest path is the diagonal and we aren't interested in that
		delete(cornerPaths, [2]int{c1, maxCorner})
		delete(cornerPaths, [2]int{maxCorner, c1})
	}

	// Each pair of corners is a rotation and/or flip of the graph
	for k := range cornerPaths {
		fmt.Printf("Processing corner pair %v\n", k)

		// This gives us the top left and top right corners
		tl, tr := k[0], k[1]
		bl, br := -1, -1

		// Find the bottom left and bottom right corners based on the top left and top right corners
		for _, c := range corners {
			if c != tl && c != tr {
				if cornerPaths[[2]int{tl, c}] != nil {
					bl = c
				}
				if cornerPaths[[2]int{tr, c}] != nil {
					br = c
				}
			}
		}

		// Now start processing "rows" from left-to-right, top-to-bottom, to build the x/y grid
		grid := map[int]Point{}
		y := 0
		plotLine(cornerPaths[[2]int{tl, tr}], grid, y)
		y++

		for ; y < len(cornerPaths[[2]int{tl, bl}])-1; y++ {
			left := cornerPaths[[2]int{tl, bl}][y]
			right := cornerPaths[[2]int{tr, br}][y]
			path := findPath(graph, left, right)
			plotLine(path, grid, y)
		}

		plotLine(cornerPaths[[2]int{bl, br}], grid, y)

		// Now we compare the positions of the anchor nodes with the calculated grid positions
		diffX, diffY := abs(anchors[0].point.x-grid[anchors[0].node].x), abs(anchors[0].point.y-grid[anchors[0].node].y)
		consistent := true
		for i := 1; i < len(anchors); i++ {
			anchor := anchors[i]
			if pos, ok := grid[anchor.node]; ok {
				tempDiffX, tempDiffY := abs(pos.x-anchor.point.x), abs(pos.y-anchor.point.y)

				if diffX == 0 && diffY == 0 {
					diffX, diffY = tempDiffX, tempDiffY
				} else if diffX != tempDiffX || diffY != tempDiffY {
					consistent = false
					break
				}
			}
		}
		if consistent {
			p2026 = Point{grid[2026].x + diffX, grid[2026].y + diffY}
			break
		}
	}

	fmt.Printf("Part 2: %d,%d (%v)\n", p2026.x, p2026.y, time.Since(startTime))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func plotLine(path []int, grid map[int]Point, y int) {
	for i, node := range path {
		grid[node] = Point{x: i, y: y}
	}
}

type Point struct {
	x, y int
}

func reversePath(p []int) []int {
	reversed := make([]int, len(p))
	for i, v := range p {
		reversed[len(p)-1-i] = v
	}
	return reversed
}

func buildGraph(inputLines []string) map[int][]int {
	graph := map[int][]int{}

	for _, line := range inputLines {
		parts := strings.Split(line, "-")
		sourceLight, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}

		sourceConnections, ok := graph[sourceLight]
		if !ok {
			sourceConnections = []int{}
			graph[sourceLight] = sourceConnections
		}

		connParts := strings.SplitSeq(parts[1], ",")

		for str := range connParts {
			connLight, err := strconv.Atoi(str)
			if err != nil {
				panic(err)
			}

			sourceConnections = append(sourceConnections, connLight)
			graph[sourceLight] = sourceConnections

			connConnections, ok := graph[connLight]
			if !ok {
				connConnections = []int{}
				graph[connLight] = connConnections
			}
			graph[connLight] = append(graph[connLight], sourceLight)
		}

	}

	return graph
}

type path struct {
	node   int
	length int
}

func calcEccentricity(graph map[int][]int, start int) int {
	maxLength := 0
	visited := map[int]struct{}{}
	queue := []path{{node: start, length: 0}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if _, ok := visited[current.node]; ok {
			continue
		}

		visited[current.node] = struct{}{}

		if current.length > maxLength {
			maxLength = current.length
		}

		for _, n := range graph[current.node] {
			if _, ok := visited[n]; !ok {
				queue = append(queue, path{node: n, length: current.length + 1})
			}
		}
	}

	return maxLength
}

func findPath(graph map[int][]int, start, end int) []int {
	visited := map[int]struct{}{}
	queue := []path{{node: start, length: 0}}
	parent := map[int]int{}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.node == end {
			path := []int{}
			for n := end; n != start; n = parent[n] {
				path = append([]int{n}, path...)
			}
			path = append([]int{start}, path...)
			return path
		}

		if _, ok := visited[current.node]; ok {
			continue
		}

		visited[current.node] = struct{}{}

		for _, n := range graph[current.node] {
			if _, ok := visited[n]; !ok {
				queue = append(queue, path{node: n, length: current.length + 1})
				parent[n] = current.node
			}
		}
	}

	return nil // if no path found
}
