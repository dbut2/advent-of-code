package harness_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestSolutionsReachInput(t *testing.T) {
	for _, file := range []string{"2024/02/1.go", "2025/01/1.go", "2026/01/1.go"} {
		t.Run(file, func(t *testing.T) {
			cmd := exec.Command("go", "run", file)
			cmd.Dir = "../.."
			cmd.Env = append(os.Environ(), "AOC_SESSION=")
			out, _ := cmd.CombinedOutput()
			if !strings.Contains(string(out), "AOC_SESSION is not set") {
				t.Fatalf("%s stopped before asking for the session:\n%s", file, out)
			}
		})
	}
}
