// Package informationtheory generates the Wave 22 Information Theory domain.
// Every family computes a numeric quantity so the numeric grader can check every answer.

package informationtheory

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
	{id: "info.meas.joint_conditional", label: "Joint and conditional Shannon entropy", kinds: [3]string{"grid", "disjoint", "difference"}},
	{id: "info.meas.chain_rules", label: "Chain rules for entropy and information", kinds: [3]string{"sum_n", "sum_three", "linear"}},
	{id: "info.meas.mutual_information", label: "Mutual information and symmetry", kinds: [3]string{"difference", "pairs", "linear_two"}},
	{id: "info.meas.conditional_mi", label: "Conditional mutual information and chain rule", kinds: [3]string{"sum_three", "difference", "pairs"}},
	{id: "info.meas.kl_gibbs", label: "Kullback-Leibler divergence and Gibbs' inequality", kinds: [3]string{"pairs", "difference", "grid"}},
	{id: "info.meas.jensen_logsum", label: "Jensen and log-sum inequalities in information theory", kinds: [3]string{"sum_three", "linear_two", "quadratic"}},
	{id: "info.meas.conditioning_reduces", label: "Conditioning reduces entropy and subadditivity", kinds: [3]string{"difference", "disjoint", "sum_n"}},
	{id: "info.meas.data_processing", label: "Markov chains and the data-processing inequality", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "info.meas.fano_inequality", label: "Fano's inequality and error bounds", kinds: [3]string{"power_minus", "difference", "linear"}},
	{id: "info.meas.entropy_rate", label: "Entropy rate of stationary stochastic processes", kinds: [3]string{"linear", "grid", "power"}},
	{id: "info.src.aep", label: "Asymptotic equipartition property", kinds: [3]string{"subsets", "power", "exponential"}},
	{id: "info.src.typical_sets", label: "Typical sets and volume bounds", kinds: [3]string{"power", "difference", "subsets"}},
	{id: "info.src.prefix_codes", label: "Uniquely decodable and prefix-free codes", kinds: [3]string{"power", "exponential", "geo_sum"}},
	{id: "info.src.kraft_mcmillan", label: "Kraft and McMillan codeword-length inequalities", kinds: [3]string{"power", "geo_sum", "sum_n"}},
	{id: "info.src.shannon_source", label: "Shannon's noiseless source coding theorem", kinds: [3]string{"linear", "difference", "power"}},
	{id: "info.src.huffman_optimality", label: "Optimality and redundancy of Huffman coding", kinds: [3]string{"sum_n", "linear_two", "pairs"}},
	{id: "info.src.shannon_fano_elias", label: "Shannon-Fano-Elias and arithmetic coding", kinds: [3]string{"power", "linear", "difference"}},
	{id: "info.src.lempel_ziv", label: "Dictionary parsing and Lempel-Ziv compression", kinds: [3]string{"sum_n", "poly_dim", "power"}},
	{id: "info.src.universal_redundancy", label: "Universal source coding and minimax redundancy", kinds: [3]string{"linear_two", "poly_dim", "choose_k"}},
	{id: "info.src.shannon_source_markov", label: "Block source coding for Markov sources", kinds: [3]string{"grid", "power", "linear"}},
	{id: "info.chan.dmc", label: "Discrete memoryless channels and transition matrices", kinds: [3]string{"grid", "pairs", "functions"}},
	{id: "info.chan.bsc_bec", label: "Binary symmetric and binary erasure channels", kinds: [3]string{"subsets", "difference", "power"}},
	{id: "info.chan.capacity_def", label: "Information channel capacity optimization", kinds: [3]string{"grid", "linear_two", "pairs"}},
	{id: "info.chan.symmetric_channels", label: "Weakly symmetric channels and uniform capacity", kinds: [3]string{"factorial", "grid", "power"}},
	{id: "info.chan.joint_typicality", label: "Jointly typical sequences and packing lemma", kinds: [3]string{"power", "subsets", "exponential"}},
	{id: "info.chan.coding_achievability", label: "Shannon's noisy-channel coding achievability", kinds: [3]string{"exponential", "power", "difference"}},
	{id: "info.chan.coding_converse", label: "Channel coding converse via Fano's inequality", kinds: [3]string{"difference", "linear", "power_minus"}},
	{id: "info.chan.feedback_capacity", label: "Feedback invariance of memoryless channel capacity", kinds: [3]string{"linear", "pairs", "difference"}},
	{id: "info.chan.source_channel_sep", label: "Source-channel separation theorem", kinds: [3]string{"pairs", "linear_two", "difference"}},
	{id: "info.chan.error_exponents", label: "Random-coding error exponents and reliability function", kinds: [3]string{"exponential", "quadratic", "difference"}},
	{id: "info.cont.differential_entropy", label: "Differential entropy of continuous random variables", kinds: [3]string{"linear", "pairs", "difference"}},
	{id: "info.cont.gaussian_max_ent", label: "Gaussian maximizes differential entropy", kinds: [3]string{"symmetric", "grid", "quadratic"}},
	{id: "info.cont.quantization_ent", label: "Uniform quantization and differential entropy limit", kinds: [3]string{"power", "linear", "multiples"}},
	{id: "info.cont.awgn_channel", label: "Additive white Gaussian noise channel", kinds: [3]string{"linear_two", "quadratic", "pairs"}},
	{id: "info.cont.shannon_hartley", label: "Bandlimited channels and the Shannon-Hartley theorem", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "info.cont.power_bandwidth", label: "Power-bandwidth tradeoff and Shannon limit", kinds: [3]string{"difference", "linear_two", "quadratic"}},
	{id: "info.cont.parallel_gaussian", label: "Parallel Gaussian channels and water-filling", kinds: [3]string{"sum_three", "difference", "linear_two"}},
	{id: "info.cont.colored_gaussian", label: "Colored Gaussian noise and spectral water-filling", kinds: [3]string{"grid", "sum_n", "linear"}},
	{id: "info.cont.mimo_capacity", label: "Multi-antenna MIMO Gaussian channels", kinds: [3]string{"grid", "rank_index", "pairs"}},
	{id: "info.cont.epi", label: "Entropy power inequality", kinds: [3]string{"disjoint", "sum_sq", "quadratic"}},
	{id: "info.adv.rate_distortion", label: "Lossy compression and the rate-distortion function", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "info.adv.rd_binary_gaussian", label: "Binary and Gaussian rate-distortion curves", kinds: [3]string{"quadratic", "difference", "linear_two"}},
	{id: "info.adv.blahut_arimoto", label: "Blahut-Arimoto alternating optimization", kinds: [3]string{"grid", "linear", "geo_sum"}},
	{id: "info.adv.fisher_debruijn", label: "Fisher information and de Bruijn's identity", kinds: [3]string{"quadratic", "sum_sq", "pairs"}},
	{id: "info.adv.max_entropy_dist", label: "Maximum-entropy distributions under moment constraints", kinds: [3]string{"exponential", "linear_two", "sum_three"}},
	{id: "info.adv.method_of_types", label: "Method of types and empirical distributions", kinds: [3]string{"half_cube", "choose_k", "poly_dim"}},
	{id: "info.adv.sanov_theorem", label: "Sanov's theorem and large-deviation exponents", kinds: [3]string{"choose_k", "power", "difference"}},
	{id: "info.adv.mac_capacity", label: "Multiple-access channel capacity region", kinds: [3]string{"disjoint", "sum_three", "pairs"}},
	{id: "info.adv.slepian_wolf", label: "Distributed source coding and Slepian-Wolf theorem", kinds: [3]string{"disjoint", "difference", "linear_two"}},
	{id: "info.adv.broadcast_degraded", label: "Degraded broadcast channels and superposition coding", kinds: [3]string{"pairs", "subsets", "linear"}},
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
