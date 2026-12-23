package calculus

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestSupremumAnswerKeys(t *testing.T) {
	// Each generated stem independently supplies the parameters for its bound.
	for _, difficulty := range []float64{0, 0.5, 1} {
		seen := make(map[string]bool)
		for i := 0; i < 1000; i++ {
			p := (&supremumGen{}).Generate(generator.GeneratorContext{Difficulty: difficulty})
			var a, b int
			var want string
			switch {
			case strings.Contains(p.Question, "supremum of \\(\\{") && strings.Contains(p.Question, "/n"):
				fmt.Sscanf(p.Question, "Find the supremum of \\(\\{%d-%d/n", &a, &b)
				want = strconv.Itoa(a)
				seen["sequence sup"] = true
			case strings.Contains(p.Question, "infimum of \\(\\{"):
				fmt.Sscanf(p.Question, "Find the infimum of \\(\\{%d+%d/n", &a, &b)
				want = strconv.Itoa(a)
				seen["sequence inf"] = true
			case strings.Contains(p.Question, "supremum of \\(("):
				fmt.Sscanf(p.Question, "Find the supremum of \\((%d,%d)", &a, &b)
				if a >= b {
					t.Fatalf("empty interval: %s", p.Question)
				}
				want = strconv.Itoa(b)
				seen["open"] = true
			case strings.Contains(p.Question, "infimum of \\(["):
				fmt.Sscanf(p.Question, "Find the infimum of \\([%d,%d]", &a, &b)
				if a >= b {
					t.Fatalf("empty interval: %s", p.Question)
				}
				want = strconv.Itoa(a)
				seen["closed"] = true
			case strings.Contains(p.Question, "finite real supremum"):
				want = "no"
				seen["unbounded"] = true
			case strings.Contains(p.Question, "supremum in"):
				want = "no"
				seen["rational existence"] = true
			case strings.Contains(p.Question, "real supremum of"):
				fmt.Sscanf(p.Question, "Find the real supremum of \\(\\{q\\in\\mathbb{Q}:q^2<%d", &a)
				root := math.Sqrt(float64(a))
				if a <= 0 || root == math.Trunc(root) {
					t.Fatalf("invalid rational cut: %s", p.Question)
				}
				want = fmt.Sprintf("sqrt(%d)", a)
				seen["radical"] = true
			default:
				fmt.Sscanf(p.Question, "Find the supremum of \\(\\{%dx/(x+%d)", &a, &b)
				want = strconv.Itoa(a)
				seen["function"] = true
			}
			if p.Answer != want || p.Explanation == "" {
				t.Fatalf("question %q: answer %q, want %q", p.Question, p.Answer, want)
			}
		}
		wantKinds := 6
		if difficulty >= 0.5 {
			wantKinds = 8
		}
		if len(seen) != wantKinds {
			t.Fatalf("difficulty %g: saw %v, want %d kinds", difficulty, seen, wantKinds)
		}
	}
}
