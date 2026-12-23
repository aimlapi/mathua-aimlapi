package calculus

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestFuzzCauchyBounds(t *testing.T) {
	g := &cauchySeqGen{}
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: float64(i % 2)})
		var c, k int
		switch {
		case strings.HasPrefix(p.Question, "For"):
			seen["reciprocal"] = true
			if _, err := fmt.Sscanf(p.Question, "For $a_n=%d/n$ and $\\varepsilon=1/%d$", &c, &k); err != nil {
				t.Fatal(err)
			}
			n, err := strconv.Atoi(p.Answer)
			if err != nil || n <= 1 || 2*c*k >= n || 2*c*k < n-1 {
				t.Fatalf("invalid strict bound: %+v", p)
			}
		case strings.HasPrefix(p.Question, "The bounded"):
			seen["oscillation"] = true
			if _, err := fmt.Sscanf(p.Question, "The bounded sequence $a_n=%d", &c); err != nil {
				t.Fatal(err)
			}
			if p.Answer != strconv.Itoa(c-(-c)) {
				t.Fatalf("invalid consecutive distance: %+v", p)
			}
		case strings.HasPrefix(p.Question, "Let $s_n"):
			seen["geometric"] = true
			var denominator int
			if _, err := fmt.Sscanf(p.Question, "Let $s_n=\\sum_{j=1}^n %d/2^j$. For $\\varepsilon=1/%d$", &c, &denominator); err != nil {
				t.Fatal(err)
			}
			n, err := strconv.Atoi(p.Answer)
			epsilon := 1 / float64(denominator)
			if err != nil || n <= 1 || math.Ldexp(float64(c), -n) > epsilon || math.Ldexp(float64(c), 1-n) <= epsilon {
				t.Fatalf("invalid geometric bound: %+v", p)
			}
		case strings.HasPrefix(p.Question, "Let $a_n"):
			seen["irrational"] = true
			if _, err := fmt.Sscanf(p.Question, "Let $a_n$ be the truncation of $\\sqrt{%d}", &k); err != nil {
				t.Fatal(err)
			}
			root := int(math.Sqrt(float64(k)))
			if root*root == k || p.Answer != fmt.Sprintf("sqrt(%d)", k) {
				t.Fatalf("invalid irrational limit: %+v", p)
			}
		default:
			t.Fatalf("unexpected question: %s", p.Question)
		}
	}
	if len(seen) != 4 {
		t.Fatalf("missing question families: %v", seen)
	}
}
