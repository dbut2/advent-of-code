package main

import (
	"fmt"
	"strings"

	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) string {
	locs := map[string]Cell{}

	q := NewQueue[string]()
	for _, line := range input {
		q.Push(line)
	}

	for line := range q.Seq {
		parts := strings.Split(line, " ")

		if parts[2] == "at" {
			locs[parts[0]] = Cell(Ints(parts[3]))
			if parts[0] == "SHOVEL" {
				break
			}
			continue
		}

		if parts[2] == "between" {
			depA := parts[3]
			depB := parts[5]

			a, okA := locs[depA]
			b, okB := locs[depB]

			if !okA || !okB {
				q.Push(line)
				continue
			}

			locs[parts[0]] = Cell{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
			if parts[0] == "SHOVEL" {
				break
			}
		} else {

			dep := parts[4]
			v, ok := locs[dep]
			if !ok {
				q.Push(line)
				continue
			}

			locs[parts[0]] = v.Move(Direction(Ints(parts[2])))
			if parts[0] == "SHOVEL" {
				break
			}
		}
	}

	return fmt.Sprintf("%d,%d", locs["SHOVEL"][0], locs["SHOVEL"][1])
}

func main() {
	h := New(solve)
	h.Expect(1, "10185,13797")
	h.Run()
}
