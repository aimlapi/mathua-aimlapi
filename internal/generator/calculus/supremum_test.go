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
			scan := func(pattern string, args ...any) {
				t.Helper()
				if n, err := fmt.Sscanf(p.Question, pattern, args...); err != nil || n != len(args) {
					t.Fatalf("cannot read parameters from %q: %v", p.Question, err)
				}
			}
			var want string
			switch {
			case strings.Contains(p.Question, "supremum of \\(\\{") && strings.Contains(p.Question, "/n"):
				scan("Find the supremum of \\(\\{%d-%d/n", &a, &b)
				want = strconv.Itoa(a)
				seen["sequence sup"] = true
				for _, epsilon := range []float64{0.01, 1, 100} {
					n := math.Floor(float64(b)/epsilon) + 1
					x := float64(a) - float64(b)/n
					if !(float64(a)-epsilon < x && x < float64(a)) {
						t.Fatalf("failed supremum witness for %q at epsilon %g", p.Question, epsilon)
					}
				}
			case strings.Contains(p.Question, "infimum of \\(\\{"):
				scan("Find the infimum of \\(\\{%d+%d/n", &a, &b)
				want = strconv.Itoa(a)
				seen["sequence inf"] = true
				for _, epsilon := range []float64{0.01, 1, 100} {
					n := math.Floor(float64(b)/epsilon) + 1
					x := float64(a) + float64(b)/n
					if !(float64(a) < x && x < float64(a)+epsilon) {
						t.Fatalf("failed infimum witness for %q at epsilon %g", p.Question, epsilon)
					}
				}
			case strings.Contains(p.Question, "supremum of \\(("):
				scan("Find the supremum of \\((%d,%d)", &a, &b)
				if a >= b {
					t.Fatalf("empty interval: %s", p.Question)
				}
				want = strconv.Itoa(b)
				seen["open"] = true
			case strings.Contains(p.Question, "infimum of \\(["):
				scan("Find the infimum of \\([%d,%d]", &a, &b)
				if a >= b {
					t.Fatalf("empty interval: %s", p.Question)
				}
				want = strconv.Itoa(a)
				seen["closed"] = true
			case strings.Contains(p.Question, "finite real supremum"):
				want = "no"
				seen["unbounded"] = true
			case strings.Contains(p.Question, "have a rational upper bound"):
				want = "yes"
				seen["rational upper bound"] = true
			case strings.Contains(p.Question, "supremum in"):
				want = "no"
				seen["rational existence"] = true
			case strings.Contains(p.Question, "real supremum of"):
				scan("Find the real supremum of \\(\\{q\\in\\mathbb{Q}:q^2<%d", &a)
				root := math.Sqrt(float64(a))
				if a <= 0 || root == math.Trunc(root) {
					t.Fatalf("invalid rational cut: %s", p.Question)
				}
				want = fmt.Sprintf("sqrt(%d)", a)
				seen["radical"] = true
			default:
				scan("Find the supremum of \\(\\{%dx/(x+%d)", &a, &b)
				want = strconv.Itoa(a)
				seen["function"] = true
				for _, epsilon := range []float64{0.01, 1, 100} {
					x := float64(a*b)/epsilon + 1
					value := float64(a) * x / (x + float64(b))
					if !(float64(a)-epsilon < value && value < float64(a)) {
						t.Fatalf("failed function witness for %q at epsilon %g", p.Question, epsilon)
					}
				}
			}
			if p.Answer != want || p.Explanation == "" {
				t.Fatalf("question %q: answer %q, want %q", p.Question, p.Answer, want)
			}
		}
		wantKinds := 7
		if difficulty >= 0.5 {
			wantKinds = 9
		}
		if len(seen) != wantKinds {
			t.Fatalf("difficulty %g: saw %v, want %d kinds", difficulty, seen, wantKinds)
		}
	}
}
