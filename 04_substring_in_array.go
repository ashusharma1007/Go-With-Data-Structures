package main

import (
	"fmt"
	"sort"
	"strings"
)

/*
PROBLEM: Which are in?

Given two arrays of strings a1 and a2, return a sorted array r in lexicographical
order of the strings of a1 which are substrings of strings of a2.

Important:
- Array a1 may contain duplicates; return only unique matches
- Return results in lexicographical (alphabetical) order
- If no matches found, return empty array

Examples:
a1 = ["arp", "live", "strong"]
a2 = ["lively", "alive", "harp", "sharp", "armstrong"]
Result: ["arp", "live", "strong"]
  - "arp" is substring of "harp" and "sharp"
  - "live" is substring of "lively" and "alive"
  - "strong" is substring of "armstrong"

a1 = ["tarp", "mice", "bull"]
a2 = ["lively", "alive", "harp", "sharp", "armstrong"]
Result: []
  - No strings from a1 are substrings of any string in a2

a1 = ["duplicates", "duplicates", "wh", "wh"]
a2 = ["something duplicates", "where"]
Result: ["duplicates", "wh"]
  - Duplicates in a1 are removed from result
*/

// InArray returns a sorted array of unique strings from array1 that are substrings of any string in array2
// Handles duplicates in array1 by using a map to track already processed strings
func InArray(array1 []string, array2 []string) []string {
	ans := []string{}
	seen := make(map[string]bool)

	for i := 0; i < len(array1); i++ {
		// Skip if already processed
		if seen[array1[i]] {
			continue
		}

		for j := 0; j < len(array2); j++ {
			if strings.Contains(array2[j], array1[i]) {
				ans = append(ans, array1[i])
				seen[array1[i]] = true
				break
			}
		}
	}

	sort.Strings(ans)
	return ans
}

func main() {
	array1 := []string{"arp", "live", "strong"}
	array2 := []string{"lively", "alive", "harp", "sharp", "armstrong"}

	result := InArray(array1, array2)
	fmt.Printf("array1: %v\n", array1)
	fmt.Printf("array2: %v\n", array2)
	fmt.Printf("Result: %v\n", result)

	// Example with duplicates in array1
	array3 := []string{"duplicates", "duplicates", "wh", "wh", "or"}
	array4 := []string{"something duplicates", "where", "or not"}
	result2 := InArray(array3, array4)
	fmt.Printf("\narray3: %v\n", array3)
	fmt.Printf("array4: %v\n", array4)
	fmt.Printf("Result: %v\n", result2)
	fmt.Printf("(Duplicates removed - only unique matches)\n")

	// Example with no matches
	array5 := []string{"tarp", "mice", "bull"}
	array6 := []string{"lively", "alive", "harp", "sharp", "armstrong"}
	result3 := InArray(array5, array6)
	fmt.Printf("\narray5: %v\n", array5)
	fmt.Printf("array6: %v\n", array6)
	fmt.Printf("Result: %v\n", result3)
}
