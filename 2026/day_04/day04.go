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

	// Part 1 - this was my original approach. It worked, but only for part 1
	// for _, line := range inputLines {
	// 	process([]rune(line), []rune{})
	// }

	// insCount := 0
	// for _, line := range inputLines {
	// 	insCount += len(foundPatterns[line])
	// }

	// fmt.Printf("Part 1: %d (%v)\n", insCount, time.Since(startTime))

	// Part 1
	instCount := 0
	for _, line := range inputLines {
		instCount += len(generateSequence([]rune(line)))
	}
	fmt.Printf("Part 1: %d (%v)\n", instCount, time.Since(startTime))

	// Part 2 - getting the full sequence
	// startTime = time.Now()

	barcode := []rune{}

	for _, line := range inputLines {
		barcode = append(barcode, []rune(line)...)
	}

	startTime = time.Now()
	seq := generateSequence(barcode)
	fmt.Printf("Part 2: %d (%v)\n", len(seq), time.Since(startTime))

	// Part 2 - sequence length only - no-mem
	startTime = time.Now()
	fmt.Printf("Part 2 no-mem: %d (%v)\n", generateSequenceNoMem(barcode), time.Since(startTime))
}

func generateSequence(barcode []rune) string {
	for n := 1; n <= len(barcode); n++ {
		// This defines the length of each segment we're going to create and check

		// Create a seq of the specified length
		seq := make([]rune, n)
		for i := range seq {
			seq[i] = '?'
		}

		// Now we compare the sequence with the barcode. We do it in an interesting way, though.
		// We start with the first element in the sequence, comparing it to every n'th item in the barcode.
		// Sequence elements start as a ?, but as soon as we find a non-? value in the barcode along the way,
		// we substitute it in the sequence for comparison the rest of the way.
		passed := true
		for sPos := 0; sPos < len(seq) && passed; sPos++ {
			for tPos := sPos; tPos < len(barcode); tPos += n {
				if barcode[tPos] != '?' && barcode[tPos] != seq[sPos] {
					if seq[sPos] == '?' && barcode[tPos] != '?' {
						seq[sPos] = barcode[tPos]
					} else {
						passed = false
						break
					}
				}
			}
		}

		if passed {
			return string(seq)
		}
	}
	return ""
}

func generateSequenceNoMem(barcode []rune) int {
	for n := 1; n <= len(barcode); n++ {
		// This defines the length of each segment we're going to create and check

		// Now we compare the sequence with the barcode. We do it in an interesting way, though.
		// We start with the first element in the sequence, comparing it to every n'th item in the barcode.
		// Sequence elements start as a ?, but as soon as we find a non-? value in the barcode along the way,
		// we substitute it in the sequence for comparison the rest of the way.
		passed := true
		for sPos := 0; sPos < n && passed; sPos++ {
			seq := '?'
			for tPos := sPos; tPos < len(barcode); tPos += n {
				if barcode[tPos] != '?' && barcode[tPos] != seq {
					if seq == '?' && barcode[tPos] != '?' {
						seq = barcode[tPos]
					} else {
						passed = false
						break
					}
				}
			}
		}

		if passed {
			return n
		}
	}

	return 0
}

var foundPatterns map[string]string = make(map[string]string)

// Original recursive approach for generating sequences that match the target pattern
// Too slow for part 2
func process(target []rune, current []rune) {
	for _, c := range "roygbv" {
		current = append(current, c)

		if len(current) > len(target) {
			// This isn't valid, so we'll immediately stop processing this branch
			return
		}

		// Check to see that the current sequence at least matches the beginning of the target
		partMatch := true
		for i, c := range current {
			if target[i] != '?' && target[i] != c {
				partMatch = false
				break
			}
		}

		if !partMatch {
			// Current sequence does not match the beginning of the target, backtrack
			current = current[:len(current)-1]
			continue
		}

		// Current sequence matches start of target, check to see if it matches the entire target
		fullMatch := true
		for tPos := 0; tPos < len(target) && fullMatch; {
			for cPos := 0; cPos < len(current) && tPos < len(target); cPos, tPos = cPos+1, tPos+1 {
				if target[tPos] != '?' && target[tPos] != current[cPos] {
					fullMatch = false
					break
				}
			}
		}

		if fullMatch {
			// fmt.Printf("Found a match for %s using %s\n", string(target), string(current))
			found, ok := foundPatterns[string(target)]
			if !ok || len(current) < len(found) {
				foundPatterns[string(target)] = string(current)
			}
			return
		}

		// If entire target is not matched, continue building the sequence
		process(target, current)

		// Backtrack after processing this branch
		current = current[:len(current)-1]
	}
}
