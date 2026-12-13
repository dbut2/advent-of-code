package main

import (
	"fmt"
	"slices"
	"strings"

	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input []string) int {
	ranges := [][2]int{{2026, 2026}}
	slices.Reverse(input)

	for _, line := range input {
		parts := strings.Split(line, " ")

		var prevRanges [][2]int
		for _, r := range ranges {
			runR := r
			switch {
			case parts[2] == "acc":
				runR = [2]int{r[0] - Int(parts[4]), r[1] - Int(parts[4])}
			case parts[4] == "acc":
				runR = [2]int{Int(parts[2]) - r[1], Int(parts[2]) - r[0]}
			}

			skipR := [2]int{1, 0}
			if len(parts) == 9 {
				skipR = r
				switch parts[7] {
				case ">":
					runR[0] = max(runR[0], Int(parts[8])+1)
					skipR[1] = min(skipR[1], Int(parts[8]))
				case "<":
					runR[1] = min(runR[1], Int(parts[8])-1)
					skipR[0] = max(skipR[0], Int(parts[8]))
				}
			}

			for _, pr := range [][2]int{runR, skipR} {
				if pr[0] <= pr[1] {
					prevRanges = append(prevRanges, pr)
				}
			}
		}

		slices.SortFunc(prevRanges, func(a, b [2]int) int {
			return a[0] - b[0]
		})
		ranges = nil
		for _, r := range prevRanges {
			if len(ranges) > 0 && r[0] <= ranges[len(ranges)-1][1]+1 {
				ranges[len(ranges)-1][1] = max(ranges[len(ranges)-1][1], r[1])
				continue
			}
			ranges = append(ranges, r)
		}
	}

	count := 0
	for _, r := range ranges {
		count += r[1] - r[0] + 1
	}

	return count
}

func main() {
	h := New(solve)
	h.Expect(1, 40)
	h.Run()
}

// hack: resolve unused import for quicker first run
func init() {
	_ = Sum[int]
	_ = fmt.Println
}
