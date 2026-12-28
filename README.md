# aoc
### Advent of Code

Advent of Code solutions for some of 2019-2026, mostly in Go

Go solutions are run with `go run` on the **file**, e.g.
```shell
$ go run ./2026/01/1.go
```

You'll need your `AOC_SESSION` env var set to your Advent of Code session cookie. It's used to fetch your input if there isn't already an `input.txt` in that day's folder, and to submit your answer.

Yes, running a solution submits the answer if you haven't already solved that part. To stop that, use `New(solve).WithNoSubmit()` in the file. With that and your own `input.txt` the session isn't needed.

Only solutions for the current year are guaranteed to be runnable. Most of 2024 and 2025 still runs, except for a few that haven't kept up with changes to the packages, and 2025 day 10 part 2 needs [lp_solve](https://lpsolve.sourceforge.net/) installed. Almost nothing from 2023 and earlier builds any more, those solutions exist just for reference at this point.

### Utility Packages

Included are some utility functions and packages to increase efficiency of solving.

Notable examples:
- **Harness**: Framework for running each challenge, handling input and managing expectations of test example input and output.
- **Lists**: Implementation of stack, queue, linked list, and doubly linked list.
- **Math**: Generic mathematical functions replacing the use of the builtins `float64` functions.
- **Space**: Data structures for dealing with 2D and 3D spacial problems with integer based coordinate systems.
- **Algorithms**: Implementations of well known cs algorithms such as Dijkstra's.

The packages found in this repo are free to use or reference. It's recommended to pin to a commit if you are importing as there are frequent breaking changes, especially during the challenge.

<!--- advent_readme_stars table --->
## 2026 Results

| Day | Part 1 | Part 2 |
| :---: | :---: | :---: |
| [Day 1](https://adventofcode.com/2026/day/1) | ⭐ | ⭐ |
| [Day 2](https://adventofcode.com/2026/day/2) | ⭐ | ⭐ |
| [Day 3](https://adventofcode.com/2026/day/3) | ⭐ | ⭐ |
| [Day 4](https://adventofcode.com/2026/day/4) | ⭐ | ⭐ |
| [Day 5](https://adventofcode.com/2026/day/5) | ⭐ | ⭐ |
| [Day 6](https://adventofcode.com/2026/day/6) | ⭐ | ⭐ |
| [Day 7](https://adventofcode.com/2026/day/7) | ⭐ | ⭐ |
| [Day 8](https://adventofcode.com/2026/day/8) | ⭐ | ⭐ |
| [Day 9](https://adventofcode.com/2026/day/9) | ⭐ | ⭐ |
| [Day 10](https://adventofcode.com/2026/day/10) | ⭐ |   |
| [Day 11](https://adventofcode.com/2026/day/11) | ⭐ | ⭐ |
<!--- advent_readme_stars table --->
