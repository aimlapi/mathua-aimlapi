package calculus

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var (
	errorPropPowerQ = regexp.MustCompile(`y=x\^\{(\d+)\}.*x=(\d+)\\pm ([0-9.]+)`)
	errorPropRootQ  = regexp.MustCompile(`y=\\sqrt\{x\}.*x=(\d+)\\pm ([0-9.]+)`)
	errorPropRecipQ = regexp.MustCompile(`y=1/x.*x=(\d+)\\pm ([0-9.]+)`)
	intervalQ       = regexp.MustCompile(`\[(-?\d+),(-?\d+)\]`)
	questionFx      = regexp.MustCompile(`\\\(f\(x\)=(.+?)\\\)`)
	polyTokenRx     = regexp.MustCompile(`[+-]?\d*x(?:\^\d+)?|[+-]?\d+`)
	secondAtQ       = regexp.MustCompile(`f''\((-?\d+)\)`)
)

// polyCoeffs parses a polynomial written by formatPoly, for example
// "2x^3-3x^2+6x-2". The optimizer tests use it to recompute answers from the
// rendered stem instead of trusting a generator intermediate.
func polyCoeffs(t *testing.T, f string) map[int]int {
	t.Helper()
	coeffs := map[int]int{}
	for _, token := range polyTokenRx.FindAllString(f, -1) {
		if strings.Contains(token, "x") {
			body := token[:strings.Index(token, "x")]
			coef := 1
			switch body {
			case "", "+":
				coef = 1
			case "-":
				coef = -1
			default:
				v, err := strconv.Atoi(body)
				if err != nil {
					t.Fatalf("bad coefficient in %q token %q: %v", f, token, err)
				}
				coef = v
			}
			exp := 1
			if i := strings.Index(token, "^"); i >= 0 {
				v, err := strconv.Atoi(token[i+1:])
				if err != nil {
					t.Fatalf("bad exponent in %q token %q: %v", f, token, err)
				}
				exp = v
			}
			coeffs[exp] += coef
			continue
		}
		v, err := strconv.Atoi(token)
		if err != nil {
			t.Fatalf("bad constant in %q token %q: %v", f, token, err)
		}
		coeffs[0] += v
	}
	return coeffs
}

func evalCoeffs(coeffs map[int]int, x int) int {
	total := 0
	for exp, coef := range coeffs {
		total += coef * int(math.Pow(float64(x), float64(exp)))
	}
	return total
}

func polyStringFromQuestion(t *testing.T, q string) string {
	t.Helper()
	m := questionFx.FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("question does not contain f(x)=...: %q", q)
	}
	return m[1]
}

func TestDerivErrorPropKPForms(t *testing.T) {
	gen := &derivErrorPropGen{}
	const draws = 200
	for kp := 1; kp <= 3; kp++ {
		seen := map[string]bool{}
		for i := 0; i < draws; i++ {
			p := gen.Generate(generator.GeneratorContext{
				Difficulty: 0.2 + 0.8*(float64(i%10)/9),
				KPOrdinal:  kp,
			})
			if p.KPOrdinal != kp {
				t.Fatalf("kp%d: returned KPOrdinal %d", kp, p.KPOrdinal)
			}
			if p.Question == "" || p.Answer == "" || p.Explanation == "" {
				t.Fatalf("kp%d: empty field: %+v", kp, p)
			}
			if !strings.Contains(p.Question, "enter a decimal") {
				t.Fatalf("kp%d: question lacks decimal instruction: %q", kp, p.Question)
			}
			got, err := strconv.ParseFloat(p.Answer, 64)
			if err != nil {
				t.Fatalf("kp%d: answer %q is not a decimal: %v", kp, p.Answer, err)
			}
			if got <= 0 {
				t.Fatalf("kp%d: error magnitude must be positive, got %q", kp, p.Answer)
			}
			var want float64
			switch kp {
			case 1:
				m := errorPropPowerQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1: unexpected question %q", p.Question)
				}
				n, _ := strconv.Atoi(m[1])
				x0, _ := strconv.Atoi(m[2])
				dx, _ := strconv.ParseFloat(m[3], 64)
				want = float64(n*intPow(x0, n-1)) * dx
			case 2:
				m := errorPropRootQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2: unexpected question %q", p.Question)
				}
				x0, _ := strconv.Atoi(m[1])
				dx, _ := strconv.ParseFloat(m[2], 64)
				root := math.Sqrt(float64(x0))
				if root != math.Trunc(root) || x0 <= 0 {
					t.Fatalf("kp2: x=%d is not a positive perfect square", x0)
				}
				want = dx / (2 * root)
			case 3:
				m := errorPropRecipQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3: unexpected question %q", p.Question)
				}
				x0, _ := strconv.Atoi(m[1])
				dx, _ := strconv.ParseFloat(m[2], 64)
				if x0 <= 0 {
					t.Fatalf("kp3: reciprocal point x=%d must be nonzero", x0)
				}
				want = dx / float64(x0*x0)
			}
			if math.Abs(got-want) > 5e-5 {
				t.Fatalf("kp%d: answer %q does not match recomputed %.6f for %q", kp, p.Answer, want, p.Question)
			}
			seen[p.Question] = true
		}
		if len(seen) < 8 {
			t.Errorf("kp%d: only %d distinct questions in %d draws, want at least 8", kp, len(seen), draws)
		}
	}
}

func TestDerivOptimizationKPForms(t *testing.T) {
	gen := &derivOptimizationGen{}
	const draws = 150
	for kp := 1; kp <= 3; kp++ {
		seen := map[string]bool{}
		for i := 0; i < draws; i++ {
			p := gen.Generate(generator.GeneratorContext{
				Difficulty: 0.2 + 0.8*(float64(i%10)/9),
				KPOrdinal:  kp,
			})
			if p.KPOrdinal != kp {
				t.Fatalf("kp%d: returned KPOrdinal %d", kp, p.KPOrdinal)
			}
			answer, err := strconv.Atoi(p.Answer)
			if err != nil {
				t.Fatalf("kp%d: answer %q is not an integer: %v", kp, p.Answer, err)
			}
			f := polyStringFromQuestion(t, p.Question)
			coeffs := polyCoeffs(t, f)
			switch kp {
			case 1:
				m := intervalQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1: missing interval in %q", p.Question)
				}
				l, _ := strconv.Atoi(m[1])
				r, _ := strconv.Atoi(m[2])
				if l >= r {
					t.Fatalf("kp1: empty interval [%d,%d]", l, r)
				}
				a, b := coeffs[2], coeffs[1]
				if a == 0 || (-b)%(2*a) != 0 {
					t.Fatalf("kp1: expected integer vertex for %q, coefficients a=%d b=%d", f, a, b)
				}
				vertex := -b / (2 * a)
				values := []int{evalCoeffs(coeffs, l), evalCoeffs(coeffs, r)}
				if l <= vertex && vertex <= r {
					values = append(values, evalCoeffs(coeffs, vertex))
				}
				isMax := strings.Contains(p.Question, "global maximum value")
				want := values[0]
				for _, v := range values[1:] {
					if (isMax && v > want) || (!isMax && v < want) {
						want = v
					}
				}
				if answer != want {
					t.Fatalf("kp1: answer %d, recomputed %d for %q", answer, want, p.Question)
				}
			case 2:
				// f'(x) has roots r1<r2 and leading coefficient 2 keeps the
				// cubic increasing outside [r1,r2], so r1 is the local max and
				// r2 the local min. Recover the roots by scanning the derivative.
				var extrema []int
				for x := -20; x <= 20; x++ {
					d := 3*coeffs[3]*x*x + 2*coeffs[2]*x + coeffs[1]
					if d == 0 {
						extrema = append(extrema, x)
					}
				}
				if len(extrema) != 2 {
					t.Fatalf("kp2: expected two integer critical points for %q, got %v", f, extrema)
				}
				isMax := strings.Contains(p.Question, "local maximum")
				target := extrema[1]
				if isMax {
					target = extrema[0]
				}
				want := evalCoeffs(coeffs, target)
				if strings.Contains(p.Question, "x-coordinate") {
					want = target
				}
				if answer != want {
					t.Fatalf("kp2: answer %d, recomputed %d for %q (extrema %v)", answer, want, p.Question, extrema)
				}
			case 3:
				if strings.Contains(p.Question, "inflection point") {
					// f''=6 c3 x + 2 c2 = 0.
					if coeffs[3] == 0 || (-2*coeffs[2])%(6*coeffs[3]) != 0 {
						t.Fatalf("kp3: expected integer inflection point for %q", f)
					}
					want := (-2 * coeffs[2]) / (6 * coeffs[3])
					if answer != want {
						t.Fatalf("kp3: answer %d, recomputed %d for %q", answer, want, p.Question)
					}
					continue
				}
				m := secondAtQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3: missing f''(x) point in %q", p.Question)
				}
				at, _ := strconv.Atoi(m[1])
				want := 6*coeffs[3]*at + 2*coeffs[2]
				if answer != want {
					t.Fatalf("kp3: answer %d, recomputed %d for %q", answer, want, p.Question)
				}
			}
			seen[p.Question] = true
		}
		if len(seen) < 10 {
			t.Errorf("kp%d: only %d distinct questions in %d draws, want at least 10", kp, len(seen), draws)
		}
	}
}
