package main

import (
	"github.com/dbut2/advent-of-code/pkg/harness"
)

func solve(input string) int {
	m := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	counts := map[rune]int{}
	for _, c := range input {
		counts[c]++
	}

	curr := 0
	for _, c := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		for range counts[c] {
			curr += 6 - ((curr - m[c] + 6) % 6)
		}
	}

	return curr
}

func main() {
	h := harness.New(solve)
	h.Expect(2, 32)
	h.Run()
}
