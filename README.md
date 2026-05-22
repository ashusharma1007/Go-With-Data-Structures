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

## Running the Programs

```bash
# Run individual programs
go run 01_reverse_words_greater_than_5.go
go run 02_valid_walk.go
go run 03_replace_with_parentheses.go
```
