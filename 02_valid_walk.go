package main

import "fmt"

/*
PROBLEM: Valid 10 Minute Walk

You live in the city of Cartesia where all roads are laid out in a perfect grid.
You arrived ten minutes too early to an appointment, so you decided to take the
opportunity to go for a short walk.

The city provides its citizens with a Walk Generating App on their phones.
Everytime you press the button it sends you an array of one-letter strings
representing directions to walk (e.g. ['n', 's', 'w', 'e']).

You always walk only a single block for each letter (direction) and you know it
takes you one minute to traverse one city block.

Task:
Create a function that will return true if the walk the app gives you will take
you exactly ten minutes (you don't want to be early or late!) and will, of course,
return you to your starting point. Return false otherwise.

Note: You will always receive a valid array containing a random assortment of
direction letters ('n', 's', 'e', or 'w'). It will never give you an empty array.

Examples:
['n','s','n','s','n','s','n','s','n','s'] → true
  (10 steps, returns to start)
['n','n','n','s','n','s','n','s','n','s'] → false
  (10 steps but doesn't return to start)
['n','s','e','w'] → false
  (returns to start but only 4 minutes)
*/

// IsValidWalk checks if a walk takes exactly 10 minutes and returns to start
func IsValidWalk(walk []rune) bool {
	// Must be exactly 10 blocks (10 minutes)
	if len(walk) != 10 {
		return false
	}

	// Count each direction
	mp := make(map[rune]int)
	for _, val := range walk {
		mp[val]++
	}

	// Check if north/south balance and east/west balance
	if mp['n'] == mp['s'] && mp['e'] == mp['w'] {
		return true
	}

	return false
}

// Alternative solution without map
func IsValidWalkV2(walk []rune) bool {
	if len(walk) != 10 {
		return false
	}

	vertical := 0   // n=+1, s=-1
	horizontal := 0 // e=+1, w=-1

	for _, dir := range walk {
		switch dir {
		case 'n':
			vertical++
		case 's':
			vertical--
		case 'e':
			horizontal++
		case 'w':
			horizontal--
		}
	}

	// Back at origin if both are 0
	return vertical == 0 && horizontal == 0
}

func main() {
	// Valid walk: returns to start in 10 minutes
	walk1 := []rune{'n', 's', 'n', 's', 'e', 'w', 'e', 'w', 'n', 's'}
	fmt.Printf("Walk %v is valid: %v\n", string(walk1), IsValidWalk(walk1))

	// Invalid: doesn't return to start
	walk2 := []rune{'n', 'n', 'n', 's', 'e', 'w', 'e', 'w', 'n', 's'}
	fmt.Printf("Walk %v is valid: %v\n", string(walk2), IsValidWalk(walk2))

	// Invalid: not 10 minutes
	walk3 := []rune{'n', 's', 'e', 'w'}
	fmt.Printf("Walk %v is valid: %v\n", string(walk3), IsValidWalk(walk3))

	// Test alternative version
	fmt.Printf("\nUsing V2 - Walk 1 is valid: %v\n", IsValidWalkV2(walk1))
}
