package main

import (
	"aoc-2025/utils"
	"fmt"
	"log"
	"math"
	"strconv"
)

// Let's do some planning.
// We start on the 50th point
// Every time we hit 0 we add one to the counter
// Its cycling between 0-99
// We could just do modulo 100 but go % is a remainder operator not a true modulo
// Which means negative numbers will give negative results
// We can try and do something like ((m % 100) + 100) % 100
// It won't do anything for positive numbers, but for negative numbers it will add 100 first and then do modulo again
// So for example, -5 % 100 = -5, then -5 + 100 = 95, then 95 % 100 = 95
// That should work
// Let's try it out
//
// In this second part, we now have to count bith when we end up on zero, or when the dial passes over zero
// Following the Intermediate Value Theorem in calculus
// Which states that for any value between two points, the continuous function must cross that value
// So, when turning left, if our new dial position is greater than our old dial position, we must have passed over zero
// Similarly, when turning right, if our new dial position is less than our old dial position, we must have passed over zero
//
// But I missed something important
// "Be careful: if the dial were pointing at 50, a single rotation like R1000 would cause the dial to point at 0 ten times before returning back to 50!"
// So we have to account for that as well
// We can do that by calculating how many times we pass over zero in each turn
//
//
// Final solution :
// Let's keep track of the absolute cumulative position, starting at 50.
// Every time we cross a multiple of 100, we have hit/passed over zero.
// We simply compare the integer division (current / 100) of the previous and current cumulative positions to determine how many
// times we've crossed zero in the move.
//
// Issue is go integer division truncates towards zero, so we need to adjust for negative numbers.
// We can do this by using math.Floor on the float64 division of the cumulative position by 100.

func main() {
	lines, err := utils.ReadInputFile("day01/input")

	if err != nil {
		log.Fatal(err)
	}

	virtualPos := 50
	counter := 0

	for _, line := range lines {
		// We have to parse the text as : [Direction][Amount]. Eg L10 or R5
		direction := line[0]
		amount, _ := strconv.Atoi(line[1:])

		var change int
		switch direction {
		case 'L':
			change = -amount
		case 'R':
			change = amount
		default:
			log.Fatalf("Unknown direction: %d", direction)
		}

		// prevRotation := math.Floor(float64(virtualPos) / 100.0)
		var prevRotation float64
		if change < 0 {
			prevRotation = math.Ceil(float64(virtualPos) / 100.0)
		} else {
			prevRotation = math.Floor(float64(virtualPos) / 100.0)
		}

		virtualPos += change

		var currRotation float64
		if change < 0 {
			currRotation = math.Ceil(float64(virtualPos) / 100.0)
		} else {
			currRotation = math.Floor(float64(virtualPos) / 100.0)
		}

		crossings := int(math.Abs(currRotation - prevRotation))
		counter += crossings
	}

	fmt.Printf("Password: %d\n", counter)
}
