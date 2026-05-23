# Understanding Go with Data Structures

This directory contains Go programs demonstrating various data structures and algorithms.

## Programs

### 1. Reverse Words Greater Than 5
**File:** `01_reverse_words_greater_than_5.go`

Reverses only the words that have length >= 5 characters.

**Example:**
```
Input:  "ashu is bestid"
Output: "ashu is ditseh"
```

**Data Structures Used:** Slice, String manipulation

---

### 2. Valid Walk
**File:** `02_valid_walk.go`

Determines if a walk on a grid takes exactly 10 minutes and returns you to the starting point.

**Example:**
```
Input:  ['n', 's', 'n', 's', 'e', 'w', 'e', 'w', 'n', 's']
Output: true (returns to start in 10 steps)
```

**Data Structures Used:** Map, Slice

---

### 3. Replace with Parentheses
**File:** `03_replace_with_parentheses.go`

Replaces each character with:
- `(` if it appears only once (case insensitive)
- `)` if it appears more than once

**Example:**
```
Input:  "Success"
Output: "()()())"
        S=1→(, u=1→(, c=3→), c→), e=1→(, s=2→), s→)
```

**Data Structures Used:** Map (hash table), String manipulation

---

### 4. Substring in Array
**File:** `04_substring_in_array.go`

Finds all strings from array1 that are substrings of any string in array2, returns sorted result.

**Example:**
```
array1: ["arp", "live", "strong"]
array2: ["lively", "alive", "harp", "sharp", "armstrong"]
Output: ["arp", "live", "strong"]
```

**Data Structures Used:** Slice, String manipulation, Sorting

---

### 5. Invert Binary Tree
**File:** `05_invert_binary_tree.go`

Inverts a binary tree using level order traversal (BFS). Swaps left and right children at each node.

**Example:**
```
Before:    4              After:     4
         /   \                     /   \
        2     7                   7     2
       / \   / \                 / \   / \
      1   3 6   9               9   6 3   1
```

**Data Structures Used:** Queue (slice), Binary Tree, BFS

---

### 6. Sum of Digits Raised to Consecutive Powers (Eureka Numbers)
**File:** `06_sum_dig_pow.go`

Finds all "Eureka numbers" in a range where the sum of digits raised to consecutive powers equals the number itself.

**Formula:** `digit[0]^1 + digit[1]^2 + digit[2]^3 + ... = number`

**Examples:**
```
89  = 8^1 + 9^2 = 8 + 81 = 89 ✓
135 = 1^1 + 3^2 + 5^3 = 1 + 9 + 125 = 135 ✓
598 = 5^1 + 9^2 + 8^3 = 5 + 81 + 512 = 598 ✓

SumDigPow(1, 100) → [1, 2, 3, 4, 5, 6, 7, 8, 9, 89]
SumDigPow(10, 150) → [89, 135]
```

**Data Structures Used:** uint64 (for large numbers), String conversion

---

## Running the Programs

```bash
# Run individual programs
go run 01_reverse_words_greater_than_5.go
go run 02_valid_walk.go
go run 03_replace_with_parentheses.go
go run 04_substring_in_array.go
go run 05_invert_binary_tree.go
go run 06_sum_dig_pow.go
```
