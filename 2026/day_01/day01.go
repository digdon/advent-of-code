package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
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

	// Count the items
	countMap := map[int]int{}

	for _, line := range inputLines {
		value, err := strconv.Atoi(line)
		if err != nil {
			log.Println(err)
			os.Exit(1)
		}
		countMap[value]++
	}

	// Now build a slice of items from the count map
	var items []item
	for k, v := range countMap {
		items = append(items, item{value: k, count: v})
	}

	// Sort the slice, by count in descending order
	sort.Slice(items, func(i, j int) bool {
		return items[i].count > items[j].count
	})

	fmt.Println(items)

	// Part 1 - Calculate result
	part1Result := 1

	for i := range 3 {
		part1Result *= items[i].value
	}

	fmt.Println("Part 1 Result:", part1Result)

	// Part 2 - calculate result
	part2Result := 1
	length := len(items)

	for i := range 3 {
		part2Result *= items[length-1-i].value
	}

	fmt.Println("Part 2 Result:", part2Result)

	fmt.Println("Execution Time:", time.Since(startTime))
}

type item struct {
	value int
	count int
}
