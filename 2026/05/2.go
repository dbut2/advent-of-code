package main

import (
	"fmt"
	"strings"

	"github.com/dbut2/advent-of-code/pkg/harness"
	"github.com/dbut2/advent-of-code/pkg/lists"
	"github.com/dbut2/advent-of-code/pkg/sets"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input string) int {
	parts := strings.Split(input, " ")

	seen := sets.SetOf(0)
	queue := lists.Queue[int]{0}
	sum := 0

	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		sum += n

		for _, part := range parts {
			next := math(n, part)
			if next > 9999 || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}

	return sum
}

func math(n int, input string) int {
	s := input[1:strings.Index(input, "]")]

	switch {
	case s == "oct":
		s2 := fmt.Sprintf("%o", n)
		n = Int(s2)
	case s == "bksp":
		n /= 10
	case strings.Contains(s, "->"):
		parts := strings.Split(s, "->")
		s2 := fmt.Sprint(n)
		n = Int(strings.ReplaceAll(s2, parts[0], parts[1]))
	case s[0] == '*':
		f := Int(s[1:])
		n *= f
	case s[0] == '/':
		f := Int(s[1:])
		n /= f
	default:
		n = Int(fmt.Sprint(n) + s)
	}

	return n
}

func main() {
	h := harness.New(solve)
	h.Expect(2, 35332647)
	h.Run()
}
