package main

import (
	"strings"

	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) string {
	seed := strings.Fields(input[0])[1]
	start, length := Int(strings.Fields(input[1])[2]), Int(strings.Fields(input[2])[2])

	start += 100000000000000

	password := ""
	for i := range length {
		pos := start - 1 + i

		for pos >= len(seed) {
			size, chunkStart := 1, len(seed)
			for chunkStart+size <= pos {
				chunkStart += size
				size++
			}

			offset := pos - chunkStart
			copyFrom := size - 1
			pos = copyFrom + (size - 1 - offset)
		}

		password += string(seed[pos])
	}

	return password
}

func main() {
	h := New(solve)
	h.Expect(1, "edebcaac")
	h.Run()
}
