// Package gametheory generates the Wave 21 Game Theory and Mechanism Design domain.
// Every family computes a numeric quantity so the numeric grader can check every answer.

package gametheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type waveGen struct {
	id, label string
	kinds     [3]string
}

var waveConcepts = []waveGen{
	{id: "games.nf.strategic_form", label: "Normal-form games and payoff matrices", kinds: [3]string{"grid", "pairs", "product_three"}},
	{id: "games.nf.strict_dominance", label: "Strict dominance and dominant-strategy equilibria", kinds: [3]string{"difference", "grid", "linear"}},
	{id: "games.nf.weak_dominance", label: "Weak dominance and iterated elimination", kinds: [3]string{"factorial", "difference", "subsets"}},
	{id: "games.nf.best_response", label: "Best-response correspondences", kinds: [3]string{"functions", "pairs", "grid"}},
	{id: "games.nf.pure_nash", label: "Pure-strategy Nash equilibrium", kinds: [3]string{"grid", "pairs", "binom_small"}},
	{id: "games.nf.mixed_strategies", label: "Mixed strategies and expected payoffs", kinds: [3]string{"linear_two", "sum_three", "pairs"}},
	{id: "games.nf.indifference_support", label: "Indifference principle and support enumeration", kinds: [3]string{"subsets", "rank_index", "linear"}},
	{id: "games.nf.nash_existence", label: "Nash's existence theorem for finite games", kinds: [3]string{"power", "product_three", "subsets"}},
	{id: "games.nf.correlated_equilibrium", label: "Correlated equilibrium and linear constraints", kinds: [3]string{"grid", "linear_two", "choose_k"}},
	{id: "games.nf.potential_congestion", label: "Potential games and congestion equilibria", kinds: [3]string{"sum_n", "quadratic", "disjoint"}},
	{id: "games.ef.game_trees", label: "Extensive-form games and information sets", kinds: [3]string{"exponential", "power", "geo_sum"}},
	{id: "games.ef.backward_induction", label: "Backward induction in perfect-information games", kinds: [3]string{"geo_sum", "difference", "linear"}},
	{id: "games.ef.subgame_perfect", label: "Subgame-perfect Nash equilibrium", kinds: [3]string{"subsets", "exponential", "pairs"}},
	{id: "games.ef.credible_threats", label: "Commitment, credible threats and Stackelberg leadership", kinds: [3]string{"quadratic", "linear_two", "difference"}},
	{id: "games.ef.finitely_repeated", label: "Finitely repeated games and unraveling", kinds: [3]string{"power", "linear", "geo_sum"}},
	{id: "games.ef.infinitely_repeated", label: "Infinitely repeated games and discounted payoffs", kinds: [3]string{"geo_sum", "linear_two", "exponential"}},
	{id: "games.ef.grim_trigger", label: "Trigger strategies and patience thresholds", kinds: [3]string{"difference", "linear", "quadratic"}},
	{id: "games.ef.folk_theorem", label: "Folk theorem for repeated games", kinds: [3]string{"pairs", "grid", "linear_two"}},
	{id: "games.ef.rubinstein_bargaining", label: "Alternating-offer Rubinstein bargaining", kinds: [3]string{"linear_two", "difference", "pairs"}},
	{id: "games.ef.behavioral_kuhn", label: "Perfect recall and Kuhn's equivalence theorem", kinds: [3]string{"functions", "power", "product_three"}},
	{id: "games.inc.bayesian_games", label: "Bayesian games and private types", kinds: [3]string{"grid", "product_three", "pairs"}},
	{id: "games.inc.bayes_nash", label: "Bayesian Nash equilibrium", kinds: [3]string{"functions", "grid", "linear_two"}},
	{id: "games.inc.signaling_games", label: "Signaling games and Spence education", kinds: [3]string{"pairs", "linear", "difference"}},
	{id: "games.inc.perfect_bayesian", label: "Perfect Bayesian equilibrium and belief updating", kinds: [3]string{"subsets", "functions", "pairs"}},
	{id: "games.inc.separating_pooling", label: "Separating, pooling and hybrid signaling equilibria", kinds: [3]string{"disjoint", "difference", "linear_two"}},
	{id: "games.inc.cheap_talk", label: "Cheap talk and Crawford-Sobel partitions", kinds: [3]string{"sum_n", "poly_dim", "difference"}},
	{id: "games.inc.screening_selection", label: "Screening menus and adverse selection", kinds: [3]string{"linear_two", "difference", "grid"}},
	{id: "games.inc.moral_hazard", label: "Moral hazard and hidden-action contracts", kinds: [3]string{"pairs", "quadratic", "linear"}},
	{id: "games.inc.global_games", label: "Global games and equilibrium selection", kinds: [3]string{"double_plus", "linear", "difference"}},
	{id: "games.inc.reputation_incomplete", label: "Reputation building under incomplete information", kinds: [3]string{"exponential", "power", "linear"}},
	{id: "games.coop.tu_games", label: "Transferable-utility coalitional games", kinds: [3]string{"subsets", "power_minus", "choose_k"}},
	{id: "games.coop.core_imputations", label: "Imputations and the core of a coalitional game", kinds: [3]string{"subsets", "difference", "sum_three"}},
	{id: "games.coop.bondareva_shapley", label: "Balanced collections and the Bondareva-Shapley theorem", kinds: [3]string{"choose_k", "subsets", "linear_two"}},
	{id: "games.coop.shapley_value", label: "Shapley value and marginal contributions", kinds: [3]string{"factorial", "choose_k", "sum_n"}},
	{id: "games.coop.banzhaf_index", label: "Weighted voting games and Banzhaf power index", kinds: [3]string{"subsets", "power", "choose_k"}},
	{id: "games.coop.nucleolus", label: "Excess vectors and the nucleolus", kinds: [3]string{"power_minus", "difference", "linear"}},
	{id: "games.coop.convex_games", label: "Supermodular convex cooperative games", kinds: [3]string{"binom_small", "choose_k", "subsets"}},
	{id: "games.coop.stable_matching", label: "Two-sided matching and Gale-Shapley deferred acceptance", kinds: [3]string{"grid", "pairs", "sum_n"}},
	{id: "games.coop.top_trading_cycles", label: "House allocation and top trading cycles", kinds: [3]string{"factorial", "injections", "pairs"}},
	{id: "games.coop.coalition_formation", label: "Hedonic games and coalition structure stability", kinds: [3]string{"subsets", "sum_three", "choose_k"}},
	{id: "games.mech.social_choice", label: "Social choice rules and Condorcet paradox", kinds: [3]string{"factorial", "binom_small", "triple_choose"}},
	{id: "games.mech.arrow_impossibility", label: "Arrow's impossibility theorem", kinds: [3]string{"factorial", "injections", "choose_k"}},
	{id: "games.mech.gibbard_satterthwaite", label: "Strategy-proofness and Gibbard-Satterthwaite", kinds: [3]string{"functions", "factorial", "difference"}},
	{id: "games.mech.revelation_principle", label: "Direct mechanisms and the revelation principle", kinds: [3]string{"functions", "pairs", "grid"}},
	{id: "games.mech.vickrey_second_price", label: "Second-price Vickrey and ascending English auctions", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "games.mech.first_price_dutch", label: "First-price sealed-bid and Dutch auctions", kinds: [3]string{"linear_two", "difference", "poly_dim"}},
	{id: "games.mech.revenue_equivalence", label: "Revenue equivalence theorem", kinds: [3]string{"pairs", "linear", "sum_n"}},
	{id: "games.mech.myerson_optimal", label: "Virtual valuations and Myerson optimal auctions", kinds: [3]string{"difference", "linear_two", "quadratic"}},
	{id: "games.mech.vcg_mechanisms", label: "Vickrey-Clarke-Groves mechanisms", kinds: [3]string{"sum_three", "difference", "choose_k"}},
	{id: "games.mech.budget_balance_ms", label: "Myerson-Satterthwaite bilateral trade impossibility", kinds: [3]string{"pairs", "difference", "linear_two"}},
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := limit(2, 22)
		ans := ipow(2, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d independent binary choices. How many total configurations are possible? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d choices is selected or not, so there are 2 to the %d = %d configurations.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := limit(2, 8)
		b := limit(2, 8)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A finite state model for %s has %d input slots and each slot takes one of %d values. How many functions are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d values independently, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := limit(2, 16)
		b := limit(2, 16)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A paired construction for %s offers %d choices in the first slot and %d choices in the second. How many ordered pairs are possible? (enter a number)", label, a, b), ans, fmt.Sprintf("Independent choices multiply, giving %d times %d = %d ordered pairs.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := limit(2, 12)
		b := limit(1, 20)
		n := limit(2, 25)
		ans := a*n + b
		return mk(kind, label, kp, fmt.Sprintf("A quantitative rule for %s has value %d times a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter value %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := limit(1, 7)
		b := limit(1, 20)
		n := limit(2, 18)
		ans := a*n*n + b
		return mk(kind, label, kp, fmt.Sprintf("A quadratic model for %s has value %d times the square of a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := limit(5, 45)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A finite sum associated with %s adds the integers from 1 through %d. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum formula gives %d times %d plus 1 divided by 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := limit(3, 22)
		ans := n * (n + 1) * (2*n + 1) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite energy count for %s adds the squares of the first %d positive integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is %d times %d plus 1 times twice %d plus 1 divided by 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := limit(6, 22)
		k := limit(2, 5)
		ans := choose(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite set in %s has %d labeled elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choosing %d elements from %d gives the binomial coefficient %d choose %d, which is %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := limit(2, 8)
		n := limit(2, 9)
		ans := ipow(b, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite encoding for %s uses words of length %d over an alphabet of %d symbols. How many words are possible? (enter a number)", label, n, b), ans, fmt.Sprintf("Each of the %d positions has %d choices, giving %d to the %d = %d words.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := limit(12, 120)
		d := limit(2, 9)
		ans := n / d
		return mk(kind, label, kp, fmt.Sprintf("In a finite index set of size %d used for %s, how many positive indices up to %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("The divisible indices are the multiples of %d up to %d, and there are %d such multiples.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := limit(2, 24)
		b := limit(2, 24)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Two disjoint parts of a model for %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := limit(8, 32)
		k := limit(1, 5)
		ans := n - k
		return mk(kind, label, kp, fmt.Sprintf("A model for %s has %d degrees of freedom and %d independent constraints are imposed. How many remain? (enter a number)", label, n, k), ans, fmt.Sprintf("Each independent constraint removes one degree of freedom, so %d minus %d = %d remains.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := limit(2, 14)
		b := limit(2, 14)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A finite array in a model for %s has %d rows and %d columns. How many entries does it contain? (enter a number)", label, a, b), ans, fmt.Sprintf("The array fills %d rows of %d entries, giving %d times %d = %d entries.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := limit(2, 22)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A symmetric table is fixed by its diagonal and upper triangle, giving %d times %d plus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "skew":
		n := limit(2, 20)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A skew-symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A skew-symmetric table is fixed by its strict upper triangle, giving %d times %d minus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := limit(2, 25)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("A polynomial space associated with %s allows degree at most %d. What is its dimension? (enter a number)", label, n), ans, fmt.Sprintf("Coefficients run from degree 0 through degree %d, giving %d plus 1 = %d basis monomials.", n, n, ans), map[string]int{"n": n})
	case "rank_index":
		a := limit(4, 18)
		b := limit(1, 4)
		ans := a - b
		return mk(kind, label, kp, fmt.Sprintf("A finite linear model for %s has domain dimension %d and kernel dimension %d. What is its rank? (enter a number)", label, a, b), ans, fmt.Sprintf("Rank equals domain dimension minus kernel dimension, so %d minus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "double_plus":
		n := limit(2, 25)
		ans := 2*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite index band for %s runs from minus %d through %d. How many indices does it contain? (enter a number)", label, n, n), ans, fmt.Sprintf("There are %d negative indices, one zero index and %d positive indices, giving 2 times %d plus 1 = %d indices.", n, n, n, ans), map[string]int{"n": n})
	case "exponential":
		a := limit(2, 7)
		n := limit(2, 8)
		ans := ipow(a, n)
		return mk(kind, label, kp, fmt.Sprintf("An iterated construction for %s branches into %d branches for %d stages. How many leaves are produced? (enter a number)", label, a, n), ans, fmt.Sprintf("Each of the %d stages multiplies the count by %d, giving %d to the %d = %d leaves.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := limit(2, 6)
		n := limit(2, 8)
		ans := (ipow(a, n) - 1) / (a - 1)
		return mk(kind, label, kp, fmt.Sprintf("A geometric sum for %s adds the powers of %d from exponent 0 through exponent %d minus 1. What is the total? (enter a number)", label, a, n), ans, fmt.Sprintf("The geometric sum is one plus %d and so on through %d to the %d minus 1, which equals %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "binom_small":
		n := limit(4, 24)
		ans := choose(n, 2)
		return mk(kind, label, kp, fmt.Sprintf("A finite choice model for %s selects an unordered pair from %d labeled items. How many pairs are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of unordered pairs from %d items is %d times %d minus 1 divided by 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := limit(3, 18)
		ans := n * (n + 1) * (n + 2) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite simplex count for %s chooses a triple of nonnegative integers summing to %d. How many triples are there? (enter a number)", label, n), ans, fmt.Sprintf("Stars and bars for a triple summing to %d gives %d plus 2 choose 2, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := limit(2, 22)
		ans := n*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d modes in each of two directions and one distinguished zero mode. How many modes are there in total? (enter a number)", label, n), ans, fmt.Sprintf("The two directions contribute %d times %d modes and the distinguished mode adds one, giving %d modes.", n, n, ans), map[string]int{"n": n})
	case "sum_three":
		a := limit(1, 12)
		b := limit(1, 12)
		c := limit(1, 12)
		ans := a + b + c
		return mk(kind, label, kp, fmt.Sprintf("A decomposition for %s has three pieces of sizes %d, %d and %d. What is the total size? (enter a number)", label, a, b, c), ans, fmt.Sprintf("The sizes add across the three pieces, so the total is %d plus %d plus %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := limit(2, 9)
		b := limit(2, 9)
		c := limit(2, 9)
		ans := a * b * c
		return mk(kind, label, kp, fmt.Sprintf("A finite family for %s has three independent label sets of sizes %d, %d and %d. How many combined labels are possible? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "factorial":
		n := limit(3, 12)
		ans := fact(n)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s orders %d distinct labeled items in a row. How many orderings are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of orderings is %d factorial, which equals %d.", n, ans), map[string]int{"n": n})
	case "injections":
		n := limit(4, 14)
		k := limit(2, 4)
		ans := falling(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite assignment model for %s maps %d distinct inputs injectively into %d outputs. How many assignments are possible? (enter a number)", label, k, n), ans, fmt.Sprintf("The inputs receive distinct outputs, giving %d times %d minus 1 and so on for %d factors, which equals %d.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "sum_odd":
		n := limit(2, 24)
		ans := n * n
		return mk(kind, label, kp, fmt.Sprintf("A finite decomposition for %s sums the first %d positive odd integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d odd integers equals %d squared, which is %d.", n, n, ans), map[string]int{"n": n})
	case "triple_choose":
		n := limit(5, 22)
		ans := choose(n, 3)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s selects an unordered triple from %d labeled modes. How many triples are possible? (enter a number)", label, n), ans, fmt.Sprintf("Choosing an unordered triple from %d modes gives %d choose 3, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "linear_two":
		a := limit(2, 10)
		n := limit(2, 20)
		b := limit(2, 10)
		m := limit(2, 14)
		ans := a*n + b*m
		return mk(kind, label, kp, fmt.Sprintf("A two-variable contribution to %s equals %d times first count plus %d times second count. What is the total when the counts are %d and %d? (enter a number)", label, a, b, n, m), ans, fmt.Sprintf("Substitute the counts: %d times %d plus %d times %d = %d.", a, n, b, m, ans), map[string]int{"a": a, "n": n, "b": b, "m": m})
	case "power_minus":
		b := limit(2, 7)
		n := limit(3, 8)
		ans := ipow(b, n) - n
		return mk(kind, label, kp, fmt.Sprintf("A finite state space for %s has %d to the %d states and excludes %d forbidden states. How many allowed states remain? (enter a number)", label, b, n, n), ans, fmt.Sprintf("Subtract the %d forbidden states from %d to the %d, leaving %d allowed states.", n, b, n, ans), map[string]int{"b": b, "n": n})
	}
	return mk(kind, g.label, kp, "Unknown family", 0, "No family was selected.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func choose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func mk(kind, label string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}
