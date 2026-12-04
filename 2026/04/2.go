package main

import (
	"strings"

	"github.com/dbut2/advent-of-code/pkg/harness"
)

func solve(input string) int {
	input = strings.ReplaceAll(input, "\n", "")

	count := 0
	for length := 1; length <= len(input); length++ {
		seen := make([]rune, length)

		valid := true
		for i, char := range input {
			if char == '?' {
				continue
			}

			if seen[i%length] != 0 && seen[i%length] != char {
				valid = false
				break
			}
			seen[i%length] = char
		}

		if valid {
			count += length
			break
		}
	}

	return count
}

func main() {
	h := harness.New(solve)
	h.Expect(2, 16)
	h.Run()
}
