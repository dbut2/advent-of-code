package main

import (
	"github.com/dbut2/advent-of-code/pkg/harness"
)

func solve(input []string) int {
	count := 0

	for _, line := range input {
		for length := 1; length <= len(line); length++ {
			seen := make([]rune, length)

			valid := true
			for i, char := range line {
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
	}

	return count
}

func main() {
	h := harness.New(solve)
	h.Expect(1, 16)
	h.Run()
}
