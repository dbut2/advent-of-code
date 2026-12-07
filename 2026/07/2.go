package main

import (
	"fmt"
	"strings"

	"github.com/dbut2/advent-of-code/pkg/harness"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) string {
	var xs, ys []string

	for _, line := range input {
		parts := strings.Split(line, " ")

		switch parts[2] {
		case "at":
			pos := Ints(parts[3])
			xs = append(xs, fmt.Sprintf("%s_x = %d", parts[0], pos[0]))
			ys = append(ys, fmt.Sprintf("%s_y = %d", parts[0], pos[1]))
		case "between":
			xs = append(xs, fmt.Sprintf("2*%s_x - %s_x - %s_x = 0", parts[0], parts[3], parts[5]))
			ys = append(ys, fmt.Sprintf("2*%s_y - %s_y - %s_y = 0", parts[0], parts[3], parts[5]))
		default:
			d := Ints(parts[2])
			xs = append(xs, fmt.Sprintf("%s_x - %s_x = %d", parts[0], parts[4], d[0]))
			ys = append(ys, fmt.Sprintf("%s_y - %s_y = %d", parts[0], parts[4], d[1]))
		}
	}

	return strings.Join(xs, "\n") + "\n\n" + strings.Join(ys, "\n")
}

func main() {
	h := harness.New(solve, harness.WithNoSubmit[[]string, string]())
	h.Run()
}
