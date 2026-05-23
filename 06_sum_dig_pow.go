package main

import (
	"fmt"
	"math"
	"strconv"
)

/*
PROBLEM: Sum of Digits Raised to Consecutive Powers (Eureka Numbers)

Find all numbers between a and b (inclusive) where the sum of its digits raised to
consecutive powers equals the number itself.

Formula: digit[0]^1 + digit[1]^2 + digit[2]^3 + ... = number

Examples:
- 89 = 8^1 + 9^2 = 8 + 81 = 89 ✓
- 135 = 1^1 + 3^2 + 5^3 = 1 + 9 + 125 = 135 ✓
- 598 = 5^1 + 9^2 + 8^3 = 5 + 81 + 512 = 598 ✓

Task:
Given two positive integers a and b, return all numbers n where a ≤ n ≤ b
and the sum of digits raised to consecutive powers equals n.

Test Cases:
SumDigPow(1, 10) → [1, 2, 3, 4, 5, 6, 7, 8, 9]
SumDigPow(1, 100) → [1, 2, 3, 4, 5, 6, 7, 8, 9, 89]
SumDigPow(10, 150) → [89, 135]
SumDigPow(50, 150) → [89, 135]
*/

// SumDigPow finds all numbers between a and b where sum of digits raised to consecutive powers equals the number
func SumDigPow(a, b uint64) []uint64 {
	var ans []uint64
	for i := a; i <= b; i++ {
		if conv(strconv.FormatUint(i, 10)) {
			ans = append(ans, i)
		}
	}
	return ans
}

// conv checks if a number (as string) equals the sum of its digits raised to consecutive powers
func conv(st string) bool {
	var sum uint64

	for i := 0; i < len(st); i++ {
		digit := uint64(st[i] - '0')
		power := uint64(math.Pow(float64(digit), float64(i+1)))
		sum += power
	}

	return strconv.FormatUint(sum, 10) == st
}

func main() {
	fmt.Println("Sum of Digits Raised to Consecutive Powers (Eureka Numbers)")
	fmt.Println()

	result1 := SumDigPow(1, 10)
	fmt.Printf("SumDigPow(1, 10) = %v\n", result1)

	result2 := SumDigPow(1, 100)
	fmt.Printf("SumDigPow(1, 100) = %v\n", result2)

	result3 := SumDigPow(10, 150)
	fmt.Printf("SumDigPow(10, 150) = %v\n", result3)

	result4 := SumDigPow(50, 150)
	fmt.Printf("SumDigPow(50, 150) = %v\n", result4)

	// Example breakdown of 89:
	fmt.Println("\nExample: Why 89 is a Eureka number")
	fmt.Println("8^1 + 9^2 = 8 + 81 = 89 ✓")
}
