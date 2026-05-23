package main

import (
	"fmt"
	"strings"
)

/*
PROBLEM: Reverse Words Greater Than or Equal to 5 Characters

Given a string, reverse only the words that have 5 or more characters.
Words with fewer than 5 characters should remain unchanged.

Examples:
- "ashu is bestid" → "ashu is ditseb"
  (only "bestid" is >= 5 chars, so it gets reversed)
- "hello world" → "olleh dlrow"
  (both "hello" and "world" are >= 5 chars)
- "hi there friend" → "hi ereht dneirf"
  ("hi" stays, "there" and "friend" are reversed)

Task:
Write a function that takes a string and returns a new string with only
words of length >= 5 reversed, while preserving the original word order.
*/

// Reverse reverses a string
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ReverseWordsGreaterThan5 reverses words with length >= 5
func ReverseWordsGreaterThan5(str string) string {
	as := ""
	var s []string

	// Split the string into words
	for i := 0; i < len(str); i++ {
		if string(str[i]) == " " {
			s = append(s, as)
			as = ""
		} else {
			as = as + string(str[i])
		}
	}
	// Add the last word
	s = append(s, as)

	// Reverse words with length >= 5
	var ans []string
	for i := 0; i < len(s); i++ {
		if len(s[i]) >= 5 {
			t := Reverse(s[i])
			ans = append(ans, t)
		} else {
			ans = append(ans, s[i])
		}
	}

	// Join the words back
	result := strings.Join(ans, " ")
	return result
}

func main() {
	str := "ashu is bestid"
	result := ReverseWordsGreaterThan5(str)
	fmt.Println("Original:", str)
	fmt.Println("Result:", result)
	// Output: ashu is ditseh (only "bestid" is reversed because it's >= 5 chars)
}
