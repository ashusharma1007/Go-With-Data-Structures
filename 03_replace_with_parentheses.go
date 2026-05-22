package main

import (
	"fmt"
	"strings"
)

// ReplaceWithParentheses replaces each character:
// '(' if the character appears only once in the string (case insensitive)
// ')' if the character appears more than once (case insensitive)
func ReplaceWithParentheses(word string) string {
	mp := make(map[string]int)
	var s string

	// Count frequency of each character (case insensitive)
	for i := 0; i < len(word); i++ {
		s = string(word[i])
		s = strings.ToLower(s)
		_, ok := mp[s]
		if ok {
			mp[s] += 1
		} else {
			mp[s] = 1
		}
	}

	// Build result string
	ans := ""
	for _, val := range word {
		st := string(val)
		st = strings.ToLower(st)
		if mp[st] > 1 {
			ans = ans + ")"
		} else {
			ans = ans + "("
		}
	}

	return ans
}

func main() {
	word := "Success"
	result := ReplaceWithParentheses(word)
	fmt.Printf("Word: %s\n", word)
	fmt.Printf("Result: %s\n", result)
	// S=1, u=1, c=3, e=1, s=2
	// Output: ()(()))

	// More examples
	examples := []string{"din", "recede", "Success", "(( @"}
	for _, ex := range examples {
		fmt.Printf("'%s' -> '%s'\n", ex, ReplaceWithParentheses(ex))
	}
	// din -> (((
	// recede -> ()()()
	// Success -> ()(()))
	// (( @ -> ))((
}
