package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The limit concepts mix questions with one exact answer and questions that
// classify a theorem. A classification cannot be typed into a maths field, so
// those shapes are multiple choice and every pool contains both answers.

// limitChoice builds a multiple choice problem with an explanation, since a
// classification answer cannot be typed into a maths field.
func limitChoice(question, answer, explanation string, distractors ...string) generator.Problem {
	p := generator.MultipleChoice(question, answer, distractors...)
	p.Explanation = explanation
	return p
}

type limitInfinityGen struct{}

func (g *limitInfinityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		k := randRange(ctx.Difficulty, 2, 9)
		c := randRange(ctx.Difficulty, 2, 5)
		a := k * c
		b := randRange(ctx.Difficulty, 1, 9)
		d := randRange(ctx.Difficulty, 1, 9)
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question: fmt.Sprintf("What is \\(\\lim_{x\\to\\infty} \\frac{%dx^{%d}%+d}{%dx^{%d}%+d}\\)?", a, p, b, c, p, d),
			Answer:   strconv.Itoa(k),
			Explanation: fmt.Sprintf(
				"Both polynomials have degree %d, so the limit is the ratio of the leading coefficients: %d divided by %d is %d. The lower-order terms cannot change the end behaviour.",
				p, a, c, k),
		}
	case 1:
		p := randRange(ctx.Difficulty, 1, 3)
		c := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("What is \\(\\lim_{x\\to\\infty} \\frac{%d}{x^{%d}}\\)?", c, p),
			Answer:      "0",
			Explanation: fmt.Sprintf("As \\(x\\) grows, \\(x^{%d}\\) grows without bound, so %d divided by it shrinks to 0.", p, c),
		}
	default:
		c := randRange(ctx.Difficulty, 2, 9)
		k := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("What is \\(\\lim_{x\\to\\infty} \\left(%d + \\frac{%d}{x}\\right)\\)?", c, k),
			Answer:      strconv.Itoa(c),
			Explanation: fmt.Sprintf("The fraction \\(%d/x\\) tends to 0, so the expression tends to the constant %d.", k, c),
		}
	}
}

type limitAlgebraGen struct{}

func (g *limitAlgebraGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 9)
	b := randRange(ctx.Difficulty, 2, 6)
	c := randRange(ctx.Difficulty, 2, 5)
	switch rand.Intn(5) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("If \\(\\lim f(x)=%d\\) and \\(\\lim g(x)=%d\\), what is \\(\\lim (f(x)+g(x))\\)?", a, b),
			Answer:      strconv.Itoa(a + b),
			Explanation: "The limit of a sum is the sum of the limits, provided both limits exist: " + strconv.Itoa(a) + " plus " + strconv.Itoa(b) + ".",
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("If \\(\\lim f(x)=%d\\) and \\(\\lim g(x)=%d\\), what is \\(\\lim f(x)g(x)\\)?", a, b),
			Answer:      strconv.Itoa(a * b),
			Explanation: "The limit of a product is the product of the limits: " + strconv.Itoa(a) + " times " + strconv.Itoa(b) + ".",
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("If \\(\\lim f(x)=%d\\), what is \\(\\lim %df(x)\\)?", a, c),
			Answer:      strconv.Itoa(c * a),
			Explanation: fmt.Sprintf("A constant multiple factors out of a limit, so the answer is %d times %d.", c, a),
		}
	case 3:
		return generator.Problem{
			Question:    fmt.Sprintf("If \\(\\lim f(x)=%d\\) and \\(\\lim g(x)=%d\\), what is \\(\\lim \\frac{f(x)}{g(x)}\\)?", b*a, b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("The denominator's limit is %d, which is nonzero, so the quotient rule applies: %d divided by %d is %d.", b, b*a, b, a),
		}
	default:
		return limitChoice(
			"If \\(\\lim g(x)=0\\), is it always true that \\(\\lim \\frac{f(x)}{g(x)} = \\frac{\\lim f(x)}{\\lim g(x)}\\)?",
			"no",
			"Dividing by zero is undefined, and the quotient rule requires the denominator's limit to be nonzero.",
			"yes",
		)
	}
}

type asymptotesGen struct{}

func (g *asymptotesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		a := randRange(ctx.Difficulty, 2, 9)
		c := randRange(ctx.Difficulty, 1, 5)
		return generator.Problem{
			Question:    fmt.Sprintf("What is the vertical asymptote of \\(f(x)=\\frac{%d}{x%+d}\\)?", c, -a),
			Answer:      fmt.Sprintf("x=%d", a),
			Explanation: fmt.Sprintf("The denominator is zero at \\(x=%d\\) and the numerator is not, so the graph runs to infinity there.", a),
		}
	case 1:
		k := randRange(ctx.Difficulty, 2, 6)
		c := randRange(ctx.Difficulty, 2, 5)
		a := k * c
		b := randRange(ctx.Difficulty, 1, 9)
		d := randRange(ctx.Difficulty, 1, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("What is the horizontal asymptote of \\(f(x)=\\frac{%dx%+d}{%dx%+d}\\)?", a, b, c, d),
			Answer:      fmt.Sprintf("y=%d", k),
			Explanation: fmt.Sprintf("Both numerator and denominator are linear, so the end behaviour is the ratio of the leading coefficients: %d over %d is %d.", a, c, k),
		}
	case 2:
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question:    fmt.Sprintf("What is the horizontal asymptote of \\(f(x)=\\frac{1}{x^{%d}}\\)?", p),
			Answer:      "y=0",
			Explanation: "The denominator grows without bound, so the values approach zero from above: the horizontal asymptote is the x-axis.",
		}
	case 3:
		return limitChoice(
			"Can the graph of a function cross its horizontal asymptote?",
			"yes",
			"An asymptote describes end behaviour, not a barrier. A function may cross the line and still approach it as x grows.",
			"no",
		)
	case 4:
		return limitChoice(
			"Does \\(f(x)=\\frac{x^{2}+1}{x-3}\\) have a horizontal asymptote?",
			"no",
			"The numerator has higher degree than the denominator, so the values grow without bound in both directions.",
			"yes",
		)
	default:
		a := randRange(ctx.Difficulty, 2, 7)
		return generator.Problem{
			Question:    fmt.Sprintf("What is the vertical asymptote of \\(f(x)=\\frac{x+1}{x%+d}\\)?", -a),
			Answer:      fmt.Sprintf("x=%d", a),
			Explanation: fmt.Sprintf("The denominator vanishes at \\(x=%d\\), and the numerator there is %d, which is not zero, so the line is a vertical asymptote.", a, 1-a),
		}
	}
}

type lhopitalGen struct{}

func (g *lhopitalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 2, 7)
	switch rand.Intn(6) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} \\frac{\\sin(%dx)}{x}\\) using L'Hôpital's rule.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Both numerator and denominator tend to 0. Differentiating gives \\(%d\\cos(%dx)\\) over 1, which tends to %d.", k, k, k),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} \\frac{e^{%dx}-1}{x}\\) using L'Hôpital's rule.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("This is 0 over 0. Differentiating gives \\(%de^{%dx}\\) over 1, which tends to %d.", k, k, k),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} \\frac{\\ln(1+%dx)}{x}\\) using L'Hôpital's rule.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("This is 0 over 0. The derivative of the numerator is \\(%d/(1+%dx)\\), which tends to %d over 1.", k, k, k),
		}
	case 3:
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to\\infty} \\frac{x^{%d}}{e^{%dx}}\\) using L'Hôpital's rule.", p, k),
			Answer:      "0",
			Explanation: "The exponential grows faster than any power, so after finitely many applications the numerator becomes a constant and the denominator keeps its exponential factor: the limit is 0.",
		}
	case 4:
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} \\frac{1-\\cos(%dx)}{x^{2}}\\) using L'Hôpital's rule.", k),
			Answer:      fmt.Sprintf("%d/2", k*k),
			Explanation: fmt.Sprintf("Two applications: the first gives \\(%d\\sin(%dx)/(2x)\\) after rewriting, the second leaves \\(%d\\cos(%dx)/2\\), which is %d/2 at zero.", k, k, k*k, k, k*k),
		}
	default:
		return limitChoice(
			"Does L'Hôpital's rule apply directly to a limit of the form \\(1/0\\)?",
			"no",
			"The rule requires an indeterminate form such as 0/0 or infinity over infinity. A nonzero numerator over a vanishing denominator diverges.",
			"yes",
		)
	}
}

type squeezeGen struct{}

func (g *squeezeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		p := randRange(ctx.Difficulty, 1, 3)
		c := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} %dx^{%d}\\sin(1/x)\\).", c, p),
			Answer:      "0",
			Explanation: fmt.Sprintf("The sine factor is bounded between -1 and 1, so the expression lies between \\(-%dx^{%d}\\) and \\(%dx^{%d}\\). Both bounds tend to 0, so the limit is 0.", c, p, c, p),
		}
	case 1:
		k := randRange(ctx.Difficulty, 2, 7)
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} x\\cos(%d/x)\\).", k),
			Answer:      "0",
			Explanation: fmt.Sprintf("The cosine factor stays between -1 and 1, so the expression is trapped between \\(-x\\) and \\(x\\), and both tend to 0 as \\(x\\to 0\\)."),
		}
	case 2:
		k := randRange(ctx.Difficulty, 2, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Find \\(\\lim_{x\\to 0} \\frac{\\sin(%dx)}{x}\\) by squeezing between cosines.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("For small \\(x\\), \\(\\cos(%dx)\\) traps \\(\\sin(%dx)/x\\) between two cosines, and both tend to %d as \\(x\\to 0\\).", k, k, k),
		}
	case 3:
		return limitChoice(
			"If \\(g(x)\\le f(x)\\le h(x)\\) and \\(\\lim g=\\lim h=L\\), must \\(\\lim f\\) exist?",
			"yes",
			"The two bounds force the value: for any tolerance, f is trapped within it once both bounds are close enough to L.",
			"no",
		)
	default:
		return limitChoice(
			"If \\(\\lim g=1\\) and \\(\\lim h=2\\), can the squeeze theorem conclude that \\(\\lim f\\) exists?",
			"no",
			"The bounds must agree. A growing gap to cover tells you nothing about where f settles.",
			"yes",
		)
	}
}

type supremumGen struct{}

func (g *supremumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, -8, 8)
	b := randRange(ctx.Difficulty, 2, 9)
	kind := rand.Intn(6)
	if ctx.Difficulty >= 0.5 {
		kind = rand.Intn(8)
	}
	switch kind {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Find the supremum of \\(\\{%d-%d/n : n=1,2,\\ldots\\}\\).", a, b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("Every element is below %d. For every \\(\\varepsilon>0\\), choose an integer \\(n>%d/\\varepsilon\\). Then \\(%d-\\varepsilon<%d-%d/n\\), so %d is the least upper bound. The sequence converges to this bound without attaining it.", a, b, a, a, b, a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Find the infimum of \\(\\{%d+%d/n : n=1,2,\\ldots\\}\\).", a, b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("Every element exceeds %d. For every \\(\\varepsilon>0\\), choose an integer \\(n>%d/\\varepsilon\\). Then \\(%d+%d/n<%d+\\varepsilon\\), so %d is the greatest lower bound, never attained.", a, b, a, b, a, a),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Find the supremum of \\((%d,%d)\\).", a, a+b),
			Answer:      strconv.Itoa(a + b),
			Explanation: fmt.Sprintf("The right endpoint %d is an upper bound. For every \\(\\varepsilon>0\\), subtract \\(\\min(\\varepsilon/2,%d/2)\\) from it to obtain an interval element strictly greater than \\(%d-\\varepsilon\\). Thus it is the supremum but not a maximum.", a+b, b, a+b),
		}
	case 3:
		return generator.Problem{
			Question:    fmt.Sprintf("Find the infimum of \\([%d,%d]\\).", a, a+b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("The left endpoint %d is a lower bound and belongs to the interval. For every \\(\\varepsilon>0\\), this endpoint is itself less than \\(%d+\\varepsilon\\), so it is both the infimum and minimum.", a, a),
		}
	case 4:
		return limitChoice(
			fmt.Sprintf("Does \\(\\{%d+%dn:n=1,2,\\ldots\\}\\) have a finite real supremum?", a, b),
			"no",
			fmt.Sprintf("Given any real candidate bound M, choose a positive integer n greater than \\((M-(%d))/%d\\). The resulting element exceeds M, so there is no upper bound and no finite supremum.", a, b),
			"yes",
		)
	case 5:
		if rand.Intn(2) == 0 {
			return limitChoice(
				"Does \\(\\{q\\in\\mathbb{Q}:q^2<2\\}\\) have a rational upper bound?",
				"yes",
				"The rational number 2 is an upper bound because every element is below the real supremum \\(\\sqrt{2}\\). But density gives a smaller rational upper bound between any rational upper bound and \\(\\sqrt{2}\\), so no least rational upper bound exists.",
				"no",
			)
		}
		return limitChoice(
			"Does \\(\\{q\\in\\mathbb{Q}:q^2<2\\}\\) have a supremum in \\(\\mathbb{Q}\\)?",
			"no",
			"Rational numbers are dense in the reals. For every \\(\\varepsilon>0\\), there is a rational q strictly between \\(\\max(0,\\sqrt{2}-\\varepsilon)\\) and \\(\\sqrt{2}\\). Thus the real supremum is \\(\\sqrt{2}\\). Every rational upper bound is strictly greater than it and has a smaller rational upper bound by density. There is no least rational upper bound.",
			"yes",
		)
	case 6:
		// Use nonsquare radicands so this remains a radical exercise.
		k := []int{2, 3, 5, 6, 7, 8, 10, 11}[rand.Intn(8)]
		return generator.Problem{
			Question:    fmt.Sprintf("Find the real supremum of \\(\\{q\\in\\mathbb{Q}:q^2<%d\\}\\).", k),
			Answer:      fmt.Sprintf("sqrt(%d)", k),
			Explanation: fmt.Sprintf("Every element is less than \\(\\sqrt{%d}\\). For every \\(\\varepsilon>0\\), density supplies a rational between \\(\\max(0,\\sqrt{%d}-\\varepsilon)\\) and \\(\\sqrt{%d}\\). This proves the real supremum is \\(\\sqrt{%d}\\), which is irrational and not attained.", k, k, k, k),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Find the supremum of \\(\\{%dx/(x+%d):x>0\\}\\).", b, b),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("The gap from %d is \\(\\frac{%d}{x+%d}>0\\), so %d is an upper bound. For every \\(\\varepsilon>0\\), choose \\(x>%d/\\varepsilon\\). The gap is then less than epsilon. Taking x=n gives a sequence in the set converging to %d. In general, an upper bound is the supremum if and only if a sequence of set elements converges to it: choose an element within 1/n for each n using the epsilon condition, and conversely use convergence to find an element within any positive epsilon. Hence %d is the unattained supremum.", b, b*b, b, b, b*b, b, b),
		}
	}
}
