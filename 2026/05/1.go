package main

import (
	"fmt"
	"strings"

	"github.com/dbut2/advent-of-code/pkg/harness"
	"github.com/dbut2/advent-of-code/pkg/sets"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input string) int {
	seen := sets.Set[int]{}

	parts := append(strings.Fields(input), "")

	for i := range parts {
		for j := range parts {
			for k := range parts {
				seen.Add(math(parts[i] + parts[j] + parts[k]))
			}
		}
	}

	val := 0
	for v := range seen.Seq {
		val += v
	}
	return val
}

func math(input string) int {
	n := 0

	buf := ""

	clear := func() {
		s := buf[1 : len(buf)-1]

		switch {
		case s == "oct":
			s2 := fmt.Sprintf("%o", n)
			n = Int(s2)
		case s == "bksp":
			s2 := fmt.Sprint(n)
			s2 = s2[:len(s2)-1]
			if s2 == "" {
				s2 = "0"
			}
			n = Int(s2)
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

		buf = ""
	}

	for _, char := range input {
		buf += string(char)
		if char == ']' {
			clear()
		}
	}

	return n
}

func main() {
	h := harness.New(solve)
	h.Expect(1, 4268)
	h.Run()
}
