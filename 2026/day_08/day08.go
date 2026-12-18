package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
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

	// Part 1
	startTime := time.Now()

	var seed string
	var startPos, length int
	fmt.Sscanf(inputLines[0], "Seed: %s", &seed)
	fmt.Sscanf(inputLines[1], "Password start: %d", &startPos)
	fmt.Sscanf(inputLines[2], "Password length: %d", &length)
	startPos--

	password := []rune(seed)

	for n := 1; len(password) < startPos+length; {
		for i := 0; i < n; i++ {
			pos := (n + n - i) - 2
			password = append(password, password[pos])
		}
		n++
	}

	fmt.Printf("Part 1: %s (%v)\n", string(password[startPos:startPos+length]), time.Since(startTime))

	// Part 2
	startTime = time.Now()
	startPos = startPos + 100000000000000
	password = make([]rune, length)
	for i := 0; i < length; i++ {
		password[i] = findCharAt(seed, startPos+i)
	}
	fmt.Printf("Part 2: %s (%v)\n", string(password), time.Since(startTime))

}

func findCharAt(seed string, pos int) rune {
	for pos >= len(seed) {
		t := pos - len(seed)                      // Remove the seed portion of the position, so we can correctly calculate block
		n := int(1+math.Sqrt(float64(1+8*t))) / 2 // Calculate the block number in the triangle sequence
		i := t - n*(n-1)/2                        // Calculate the position within the current block of the triangle sequence
		pos = (n + n - i) - 2                     // Like part 1, calculate the mirrored position within the block
	}

	return rune(seed[pos])
}
