package main

import (
	"fmt"
	"strings"

	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) int {
	acc := 2026

	for _, line := range input {
		parts := strings.Split(line, " ")

		if len(parts) == 9 {
			switch parts[7] {
			case ">":
				if Int(parts[8]) > acc {
					continue
				}
			case "<":
				if Int(parts[8]) < acc {
					continue
				}
			}
		}

		var lhs, rhs int

		switch {
		case parts[2] == "acc":
			lhs = acc
			rhs = Int(parts[4])
		case parts[4] == "acc":
			lhs = Int(parts[2])
			rhs = acc
		}

		sign := 1
		if parts[3] == "-" {
			sign = -1
		}

		acc = lhs + rhs*sign
	}

	return acc
}

func main() {
	h := New(solve)
	h.Expect(1, 3545)
	h.Run()
}

// hack: resolve unused import for quicker first run
func init() {
	_ = Sum[int]
	_ = fmt.Println
}
