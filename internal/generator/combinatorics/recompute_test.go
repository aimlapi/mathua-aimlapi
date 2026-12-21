package combinatorics

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// These tests recompute each generated answer from the numbers printed in the
// question, using local implementations that do not call the generator helpers.
func refChoose(n, r int) int {
	if r < 0 || r > n {
		return 0
	}
	if r > n-r {
		r = n - r
	}
	out := 1
	for i := 0; i < r; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refOnto(m, n int) int {
	total := 0
	for j := 0; j <= n; j++ {
		term := refChoose(n, j) * refPow(n-j, m)
		if j%2 == 0 {
			total += term
		} else {
			total -= term
		}
	}
	return total
}

func refStirling(n, k int) int {
	if k == 0 || n < k {
		return 0
	}
	if k == 1 || n == k {
		return 1
	}
	return k*refStirling(n-1, k) + refStirling(n-1, k-1)
}

func refBell(n int) int {
	total := 0
	for k := 0; k <= n; k++ {
		total += refStirling(n, k)
	}
	return total
}

func refPartition(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for part := 1; part <= n; part++ {
		for sum := part; sum <= n; sum++ {
			dp[sum] += dp[sum-part]
		}
	}
	return dp[n]
}

func refExactPartitions(n, k int) int {
	if k == 0 {
		if n == 0 {
			return 1
		}
		return 0
	}
	if n < k || n <= 0 {
		return 0
	}
	return refExactPartitions(n-1, k-1) + refExactPartitions(n-k, k)
}

func refDistinctPartitions(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for part := 1; part <= n; part++ {
		for sum := n; sum >= part; sum-- {
			dp[sum] += dp[sum-part]
		}
	}
	return dp[n]
}

func mustInts(t *testing.T, q string, re *regexp.Regexp) []int {
	t.Helper()
	m := re.FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("question did not match %s: %s", re, q)
	}
	out := make([]int, len(m)-1)
	for i := 1; i < len(m); i++ {
		v, err := strconv.Atoi(m[i])
		if err != nil {
			t.Fatalf("bad number %q in %q: %v", m[i], q, err)
		}
		out[i-1] = v
	}
	return out
}

func recomputeCombinatorics(t *testing.T, id string, p generator.Problem) int {
	t.Helper()
	q := p.Question
	switch id {
	case "discrete.combinatorics.vandermonde":
		// Evaluate \(\sum_{i=0}^{R} \binom{A}{i}\binom{B}{R-i}\)...
		m := mustInts(t, q, regexp.MustCompile(`\\sum_\{i=0\}\^\{(\d+)\} \\binom\{(\d+)\}\{i\}\\binom\{(\d+)\}\{(\d+)-i\}`))
		r, a, b := m[0], m[1], m[2]
		sum := 0
		for i := 0; i <= r; i++ {
			sum += refChoose(a, i) * refChoose(b, r-i)
		}
		return sum
	case "discrete.combinatorics.double_counting":
		if re := regexp.MustCompile(`How many of the subsets of a set with (\d+) elements contain a particular one`); re.MatchString(q) {
			n := mustInts(t, q, re)[0]
			return refPow(2, n-1)
		}
		if re := regexp.MustCompile(`How many (\d+)-element subsets of a set with (\d+) elements contain a particular one`); re.MatchString(q) {
			m := mustInts(t, q, re)
			return refChoose(m[1]-1, m[0]-1)
		}
		n := mustInts(t, q, regexp.MustCompile(`Sum the sizes of every subset of a set with (\d+) elements`))[0]
		return n * refPow(2, n-1)
	case "discrete.combinatorics.surjections":
		if re := regexp.MustCompile(`functions from a set with (\d+) elements onto a set with (\d+) elements`); re.MatchString(q) {
			m := mustInts(t, q, re)
			return refOnto(m[0], m[1])
		}
		if re := regexp.MustCompile(`functions from a set with (\d+) elements to a set with (\d+) elements miss one particular image`); re.MatchString(q) {
			m := mustInts(t, q, re)
			return refPow(m[1]-1, m[0])
		}
		m := mustInts(t, q, regexp.MustCompile(`functions from a set with (\d+) elements to a set with (\d+) elements are not onto`))
		return refPow(m[1], m[0]) - refOnto(m[0], m[1])
	case "discrete.combinatorics.stirling_second":
		m := mustInts(t, q, regexp.MustCompile(`set of (\d+) distinct items be split into exactly (\d+) non-empty groups`))
		return refStirling(m[0], m[1])
	case "discrete.combinatorics.bell":
		if re := regexp.MustCompile(`set of (\d+) distinct items be split into non-empty groups`); re.MatchString(q) {
			return refBell(mustInts(t, q, re)[0])
		}
		if re := regexp.MustCompile(`Bell number B\((\d+)\)`); re.MatchString(q) {
			return refBell(mustInts(t, q, re)[0])
		}
		return refBell(mustInts(t, q, regexp.MustCompile(`A poem has (\d+) lines`))[0])
	case "discrete.combinatorics.integer_partitions":
		if re := regexp.MustCompile(`How many ways can (\d+) be written as a sum of positive integers`); re.MatchString(q) {
			return refPartition(mustInts(t, q, re)[0])
		}
		if re := regexp.MustCompile(`In how many ways can (\d+) be written as a sum of exactly (\d+) positive integers`); re.MatchString(q) {
			m := mustInts(t, q, re)
			return refExactPartitions(m[0], m[1])
		}
		return refDistinctPartitions(mustInts(t, q, regexp.MustCompile(`How many partitions of (\d+) use distinct parts`))[0])
	case "discrete.combinatorics.lattice_paths":
		matches := regexp.MustCompile(`\((\d+),(\d+)\)`).FindAllStringSubmatch(q, -1)
		if len(matches) == 0 {
			t.Fatalf("no endpoint in %s", q)
		}
		m := matches[len(matches)-1]
		first, _ := strconv.Atoi(m[1])
		second, _ := strconv.Atoi(m[2])
		return refChoose(first+second, first)
	case "discrete.combinatorics.compositions":
		m := mustInts(t, q, regexp.MustCompile(`How many ways can (\d+) be written as a sum of exactly (\d+) positive integers, if the order`))
		return refChoose(m[0]-1, m[1]-1)
	}
	t.Fatalf("no recomputation for %s: %s", id, q)
	return 0
}

func TestCombinatoricsAnswersRecomputeFromQuestion(t *testing.T) {
	rand.Seed(20261221)
	gens := map[string]generator.Generator{
		"discrete.combinatorics.vandermonde":        &vandermondeGen{},
		"discrete.combinatorics.double_counting":    &doubleCountingGen{},
		"discrete.combinatorics.surjections":        &surjectionGen{},
		"discrete.combinatorics.stirling_second":    &stirlingSecondGen{},
		"discrete.combinatorics.bell":               &bellGen{},
		"discrete.combinatorics.integer_partitions": &integerPartitionGen{},
		"discrete.combinatorics.lattice_paths":      &latticePathGen{},
		"discrete.combinatorics.compositions":       &compositionGen{},
	}
	for id, gen := range gens {
		t.Run(id, func(t *testing.T) {
			for i := 0; i < 300; i++ {
				ctx := generator.GeneratorContext{Difficulty: rand.Float64()}
				if i%3 != 0 {
					ctx.KPOrdinal = 1 + i%3
				}
				p := gen.Generate(ctx)
				want := recomputeCombinatorics(t, id, p)
				if p.Answer != fmt.Sprintf("%d", want) {
					t.Fatalf("answer %q, recomputed %d\nquestion: %s\nfacts: %v", p.Answer, want, p.Question, p.Facts)
				}
				if p.Facts == nil || len(p.Facts) == 0 {
					t.Fatalf("no facts published\nquestion: %s", p.Question)
				}
			}
		})
	}
}
