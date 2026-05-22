package main

import "fmt"

// IsValidWalk checks if a walk takes exactly 10 minutes and returns to start
// You live in Cartesia where roads are in a perfect grid.
// Each direction takes 1 minute to walk one block.
// Return true if walk is exactly 10 minutes AND returns you to starting point.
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
