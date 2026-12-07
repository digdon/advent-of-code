package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ButtonType int

const (
	NUMBER = iota
	MULTIPLY
	DIVIDE
	MODIFY
	OCTAL
	BACKSPACE
)

type Button struct {
	kind      ButtonType
	primary   int
	secondary int
}

type state struct {
	depth     int
	valueRune []rune
}

func main() {
	// input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	input := "[2] [*6] [0->9] [/2] [5] [1->9] [oct] [bksp] [*7]"

	startTime := time.Now()

	buttons := parseButton(input)

	// Part 1 - parse buttons and collect values, but only to depth of 3
	part1(0, 0, buttons)
	sum := 0
	for num := range part1Numbers {
		sum += num
	}
	fmt.Printf("Part 1: %d (%v)\n", sum, time.Since(startTime))

	// Part 2 - parse buttons and collect all values, but only up to 4 digits in length - recursive approach
	startTime = time.Now()
	seenValues := map[int]bool{}
	part2Recurse(0, buttons, seenValues)
	sum = 0
	for num := range seenValues {
		sum += num
	}
	fmt.Printf("Part 2 (recursive): %d (%v)\n", sum, time.Since(startTime))

	// Part 2 - parse buttons and collect all values, but only up to 4 digits in length - queue approach
	startTime = time.Now()
	values := part2Queue(buttons)
	sum = 0
	for num := range values {
		sum += num
	}
	fmt.Printf("Part 2 (queue): %d (%v)\n", sum, time.Since(startTime))
}

var part1Numbers = map[int]bool{}

func part1(depth int, value int, buttons []Button) {
	if depth > 3 {
		return
	} else {
		part1Numbers[value] = true
	}

	// Press a button
	for _, button := range buttons {
		newValue := pressButton(value, button)
		part1(depth+1, newValue, buttons)
	}
}

func part2Recurse(value int, buttons []Button, seenValues map[int]bool) {
	if value >= 10000 {
		return
	}
	if seenValues[value] {
		return
	}
	seenValues[value] = true

	for _, button := range buttons {
		newValue := pressButton(value, button)
		part2Recurse(newValue, buttons, seenValues)
	}
}

func part2Queue(buttons []Button) map[int]bool {
	queuedValues := []int{0}
	seenValues := map[int]bool{}

	for len(queuedValues) > 0 {
		value := queuedValues[0]
		queuedValues = queuedValues[1:]

		if seenValues[value] {
			continue
		} else {
			seenValues[value] = true
		}

		for _, button := range buttons {
			newValue := pressButton(value, button)

			if newValue < 10000 {
				queuedValues = append(queuedValues, newValue)
			}
		}
	}

	return seenValues
}

func pressButton(value int, button Button) int {
	switch button.kind {
	case OCTAL:
		temp, err := strconv.ParseInt(strconv.Itoa(value), 10, 64)
		if err != nil {
			panic(err)
		}
		value, err = strconv.Atoi(strconv.FormatInt(temp, 8))
		if err != nil {
			panic(err)
		}

	case BACKSPACE:
		value /= 10

	case MULTIPLY:
		value *= button.primary

	case DIVIDE:
		if value != 0 {
			value /= button.primary
		}

	case MODIFY:
		strVal := strconv.Itoa(value)
		for i, r := range strVal {
			if int(r-'0') == button.primary {
				strVal = strVal[:i] + strconv.Itoa(button.secondary) + strVal[i+1:]
			}
		}
		value, _ = strconv.Atoi(strVal)

	default:
		value = value*10 + button.primary
	}
	return value
}

func parseButton(input string) []Button {
	buttonDefs := []rune(input)
	buttonList := []Button{}

	for pos := 0; pos < len(buttonDefs); pos++ {
		if buttonDefs[pos] == '[' {
			start := pos + 1
			end := start
			for end < len(buttonDefs) && buttonDefs[end] != ']' {
				end++
			}
			if end < len(buttonDefs) {
				// Extract the button definition
				buttonDef := string(buttonDefs[start:end])
				if buttonDef == "oct" {
					buttonList = append(buttonList, Button{kind: OCTAL})
				} else if buttonDef == "bksp" {
					buttonList = append(buttonList, Button{kind: BACKSPACE})
				} else if strings.HasPrefix(buttonDef, "*") {
					// Multiply button
					// Extract the number after '*'
					var num int
					fmt.Sscanf(buttonDef, "*%d", &num)
					buttonList = append(buttonList, Button{kind: MULTIPLY, primary: num})
				} else if strings.HasPrefix(buttonDef, "/") {
					// Divide button
					var num int
					fmt.Sscanf(buttonDef, "/%d", &num)
					buttonList = append(buttonList, Button{kind: DIVIDE, primary: num})
				} else if strings.Contains(buttonDef, "->") {
					// Modify button
					var primary, secondary int
					fmt.Sscanf(buttonDef, "%d->%d", &primary, &secondary)
					buttonList = append(buttonList, Button{kind: MODIFY, primary: primary, secondary: secondary})
				} else {
					// Number button
					var num int
					fmt.Sscanf(buttonDef, "%d", &num)
					buttonList = append(buttonList, Button{kind: NUMBER, primary: num})
				}

				pos = end
			}
		}
	}

	return buttonList
}
