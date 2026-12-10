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
