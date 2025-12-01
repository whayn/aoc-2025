package main

import (
	"aoc-2025/utils"
	"fmt"
	"log"
	"strconv"
)

//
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

func main() {
	lines, err := utils.ReadInputFile("day01/input")

	if err != nil {
		log.Fatal(err)
	}

	dial := 50
	counter := 0

	for _, line := range lines {
		// Important, we have to parse the text as : [Direction][Amount]. Eg L10 or R5
		direction := line[0]
		amount, _ := strconv.Atoi(line[1:])

		// Now we can update the dial with the above formula
		switch direction {
		case 'L':
			dial = ((dial-amount)%100 + 100) % 100
		case 'R':
			dial = (dial + amount) % 100
		default:
			log.Fatalf("Unknown direction: %s", direction)
		}

		// Check if we hit 0
		if dial == 0 {
			counter++
		}
	}

	fmt.Printf("Password: %d\n", counter)
}
