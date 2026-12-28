package harness

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dbut2/advent-of-code/pkg/benchmark"
	"github.com/dbut2/advent-of-code/pkg/lists"
	"github.com/dbut2/advent-of-code/pkg/space"
	"github.com/dbut2/advent-of-code/pkg/sti"
	aocstrings "github.com/dbut2/advent-of-code/pkg/strings"
)

// Harness manages running each days' challenge code, including parsing the
// input before calling solve, and managing test expectations from examples.
type Harness[T any, U comparable] struct {
	preProcessor PreProcessor[T]
	solve        func(T) U
	silent       bool
	noSubmit     bool
	metadata     metadata
}

// New returns a new Harness for solve. Input is parsed with the default
// PreProcessor for T unless one is set with WithPreProcessor.
func New[T any, U comparable](solve func(T) U) *Harness[T, U] {
	return &Harness[T, U]{
		solve:    solve,
		metadata: getMetadata(),
	}
}

// WithPreProcessor sets the PreProcessor used to parse input for solve.
func (h *Harness[T, U]) WithPreProcessor(p PreProcessor[T]) *Harness[T, U] {
	h.preProcessor = p
	return h
}

// WithSilence stops Run from printing the answer.
func (h *Harness[T, U]) WithSilence() *Harness[T, U] {
	h.silent = true
	return h
}

// WithNoSubmit stops Run from submitting the answer.
func (h *Harness[T, U]) WithNoSubmit() *Harness[T, U] {
	h.noSubmit = true
	return h
}

type metadata struct {
	workdir         string
	year, day, part int
}

var solutionPath = regexp.MustCompile(`(\d{4})/(\d{2})/(\d)\.go$`)

func getMetadata() metadata {
	// Solutions call New directly or through a wrapper like std.New, so the depth varies.
	for skip := 1; ; skip++ {
		_, file, _, ok := runtime.Caller(skip)
		if !ok {
			panic("harness: New was not called from a YYYY/DD/P.go solution file")
		}

		parts := solutionPath.FindStringSubmatch(file)
		if parts == nil {
			continue
		}

		return metadata{
			workdir: filepath.Dir(file),
			year:    sti.Int(parts[1]),
			day:     sti.Int(parts[2]),
			part:    sti.Int(parts[3]),
		}
	}
}

// PreProcessor converts the raw puzzle input into the type solve accepts.
type PreProcessor[T any] func(string) T

// Then returns a PreProcessor that feeds the output of p through f.
func (p PreProcessor[T]) Then[V any](f func(T) V) PreProcessor[V] {
	return func(s string) V { return f(p(s)) }
}

// each lifts f to work over a slice, for use with Then.
func each[T, V any](f func(T) V) func([]T) []V {
	return func(s []T) []V { return lists.Map(s, f) }
}

// SplitSequence trims and splits the input on the seq string sequence
func SplitSequence(seq string) PreProcessor[[]string] {
	return func(s string) []string { return strings.Split(strings.TrimSpace(s), seq) }
}

// SplitNewlines is the default processing that splits the input on newlines
func SplitNewlines() PreProcessor[[]string] { return SplitSequence("\n") }

// Groups splits the input into blank-line separated groups of lines.
func Groups() PreProcessor[[][]string] {
	return SplitSequence("\n\n").Then(each(func(g string) []string { return strings.Split(g, "\n") }))
}

// Ints process the input to a slice of ints for each line
func Ints() PreProcessor[[][]int] { return SplitNewlines().Then(each(aocstrings.Ints)) }

// Grid processes the input as a grid of bytes
func Grid() PreProcessor[space.Grid[byte]] { return SplitNewlines().Then(space.NewGridFromInput) }

// GridList processes the input as blank-line separated grids of bytes
func GridList() PreProcessor[[]space.Grid[byte]] { return Groups().Then(each(space.NewGridFromInput)) }

// DoubleSection splits the input into its two blank-line separated sections.
func DoubleSection() PreProcessor[[2]string] {
	return SplitSequence("\n\n").Then(func(s []string) [2]string { return [2]string(s) })
}

// DoubleSectionLines splits the input into two sections, each split into lines.
func DoubleSectionLines() PreProcessor[[2][]string] {
	return DoubleSection().Then(func(p [2]string) [2][]string {
		return [2][]string{SplitNewlines()(p[0]), SplitNewlines()(p[1])}
	})
}

func defaultPreProcessor[T any]() (p PreProcessor[T]) {
	switch dst := any(&p).(type) {
	case *PreProcessor[string]:
		*dst = strings.TrimSpace
	case *PreProcessor[[]string]:
		*dst = SplitNewlines()
	case *PreProcessor[[][]string]:
		*dst = Groups()
	case *PreProcessor[[2]string]:
		*dst = DoubleSection()
	case *PreProcessor[[2][]string]:
		*dst = DoubleSectionLines()
	case *PreProcessor[[]int]:
		*dst = aocstrings.Ints
	case *PreProcessor[[][]int]:
		*dst = Ints()
	case *PreProcessor[space.Grid[byte]]:
		*dst = Grid()
	case *PreProcessor[[][]byte]:
		*dst = Grid().Then(func(g space.Grid[byte]) [][]byte { return g })
	case *PreProcessor[[]space.Grid[byte]]:
		*dst = GridList()
	default:
		panic(fmt.Sprintf("harness: no default PreProcessor for %v, set one with WithPreProcessor", reflect.TypeFor[T]()))
	}
	return p
}

// parse runs the PreProcessor over s, falling back to the default for T.
func (h *Harness[T, U]) parse(s string) T {
	if h.preProcessor == nil {
		h.preProcessor = defaultPreProcessor[T]()
	}
	return h.preProcessor(s)
}

func (h *Harness[T, U]) run(s string) U {
	return h.solve(h.parse(s))
}

// Run will execute the harness with the main input.
func (h *Harness[T, U]) Run() {
	out := h.run(h.getInput())
	if !h.silent {
		fmt.Println(out)
	}
	if !h.noSubmit && !h.hasCompleted() {
		fmt.Println(h.submitAnswer(out))
	}
}

func (h *Harness[T, U]) path(name string) string {
	return filepath.Join(h.metadata.workdir, name)
}

// getInput returns the cached input.txt, fetching and caching it if missing.
func (h *Harness[T, U]) getInput() string {
	data, err := os.ReadFile(h.path("input.txt"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err.Error())
	}
	if len(data) > 0 {
		return string(data)
	}

	input := h.fetchInput()
	if err := os.WriteFile(h.path("input.txt"), []byte(input), 0644); err != nil {
		panic(err.Error())
	}
	return input
}

func (h *Harness[T, U]) getTestInput(n int) string {
	data, err := os.ReadFile(h.path(fmt.Sprintf("test%d.txt", n)))
	if err != nil {
		panic(err.Error())
	}
	return string(data)
}

// getAnswers returns every answer submitted for this day, across both parts.
func (h *Harness[T, U]) getAnswers() []string {
	data, err := os.ReadFile(h.path("answers.txt"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err.Error())
	}
	return slices.DeleteFunc(strings.Split(string(data), "\n"), func(s string) bool { return s == "" })
}

func (h *Harness[T, U]) addAnswer(v U) {
	f, err := os.OpenFile(h.path("answers.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err.Error())
	}
	defer f.Close()

	if _, err := fmt.Fprintln(f, v); err != nil {
		panic(err.Error())
	}
}

func (h *Harness[T, U]) hasAnswered(v U) bool {
	return slices.Contains(h.getAnswers(), fmt.Sprint(v))
}

// request sends an authenticated request to adventofcode.com and returns the
// response body. Any non-200 response panics, so error pages are never cached
// or parsed as answers.
func (h *Harness[T, U]) request(method, path string, form url.Values) string {
	session := os.Getenv("AOC_SESSION")
	if session == "" {
		panic("harness: AOC_SESSION is not set")
	}

	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequest(method, "https://adventofcode.com"+path, body)
	if err != nil {
		panic(err.Error())
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err.Error())
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("harness: %s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(data))))
	}

	return string(data)
}

func (h *Harness[T, U]) fetchInput() string {
	return h.request(http.MethodGet, fmt.Sprintf("/%d/day/%d/input", h.metadata.year, h.metadata.day), nil)
}

var submitResult = regexp.MustCompile(`(?s)<article><p>(.+?)</p></article>`)

func (h *Harness[T, U]) submitAnswer(answer U) string {
	if h.hasAnswered(answer) {
		return fmt.Sprintf("already submitted %v, not submitting again", answer)
	}

	page := h.request(http.MethodPost, fmt.Sprintf("/%d/day/%d/answer", h.metadata.year, h.metadata.day), url.Values{
		"level":  {strconv.Itoa(h.metadata.part)},
		"answer": {fmt.Sprint(answer)},
	})

	m := submitResult.FindStringSubmatch(page)
	if m == nil {
		panic("harness: no result found in submit response")
	}

	// Only record answers AoC actually judged ("That's (not) the right answer"),
	// not ones turned away for answering too recently or for the wrong level.
	if strings.Contains(m[1], "the right answer") {
		h.addAnswer(answer)
	}

	return m[1]
}

// hasCompleted reports whether this part is already solved, by counting the
// answers shown on the day's puzzle page.
func (h *Harness[T, U]) hasCompleted() bool {
	page := h.request(http.MethodGet, fmt.Sprintf("/%d/day/%d", h.metadata.year, h.metadata.day), nil)
	return strings.Count(page, "Your puzzle answer was") >= h.metadata.part
}

// Expect will set a required assertion on the output of solve for a test input.
func (h *Harness[T, U]) Expect(n int, expected U) {
	if out := h.run(h.getTestInput(n)); out != expected {
		panic(fmt.Sprintf("test %d failed\nexpected: %v\n     got: %v", n, expected, out))
	}
}

// Benchmark is a utility to run a benchmark on solve using the main input. It
// runs for a number of iterations (int), a duration, or a custom Condition.
func (h *Harness[T, U]) Benchmark[C benchmark.Condition | int | time.Duration](cond C) {
	var c benchmark.Condition
	switch v := any(cond).(type) {
	case benchmark.Condition:
		c = v
	case int:
		c = benchmark.Count(v)
	case time.Duration:
		c = benchmark.Time(v)
	}

	input := h.parse(h.getInput())
	benchmark.Run(func() {
		h.solve(input)
	}, c)
}
