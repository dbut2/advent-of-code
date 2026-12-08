package main

import (
	"slices"
	"strings"

	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) string {
	seed := strings.Fields(input[0])[1]
	start, length := Int(strings.Fields(input[1])[2]), Int(strings.Fields(input[2])[2])

	for i := 0; len(seed) < start+length; i++ {
		seed = seed + rev(seed[i:i+i+1])
	}

	return seed[start-1 : start+length-1]
}

func rev(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

func main() {
	h := New(solve)
	h.Expect(1, "dceacbed")
	h.Run()
}
