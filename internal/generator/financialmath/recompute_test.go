package financialmath

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var waveIDs = []string{
	"finmath.fi.compounding",
	"finmath.fi.pv_cashflows",
	"finmath.fi.bond_pricing",
	"finmath.fi.ytm",
	"finmath.fi.duration",
	"finmath.fi.convexity_immunization",
	"finmath.fi.spot_rates",
	"finmath.fi.forward_rates",
	"finmath.fi.interest_rate_swaps",
	"finmath.fi.fra_futures",
	"finmath.port.return_risk",
	"finmath.port.mean_variance",
	"finmath.port.efficient_frontier",
	"finmath.port.capm",
	"finmath.port.sharpe_sortino",
	"finmath.port.apt_factors",
	"finmath.port.utility_risk_aversion",
	"finmath.port.certainty_equivalent",
	"finmath.port.kelly_criterion",
	"finmath.port.risk_parity",
	"finmath.disc.forwards_futures",
	"finmath.disc.options_payoffs",
	"finmath.disc.put_call_parity",
	"finmath.disc.one_step_binomial",
	"finmath.disc.risk_neutral",
	"finmath.disc.multi_step_binomial",
	"finmath.disc.ftap_first",
	"finmath.disc.ftap_second",
	"finmath.disc.american_options",
	"finmath.disc.discrete_dividends",
	"finmath.bs.gbm",
	"finmath.bs.pde_derivation",
	"finmath.bs.closed_form",
	"finmath.bs.girsanov_numeraire",
	"finmath.bs.delta_gamma",
	"finmath.bs.vega_theta_rho",
	"finmath.bs.delta_gamma_hedging",
	"finmath.bs.implied_volatility",
	"finmath.bs.feynman_kac",
	"finmath.bs.merton_dividends",
	"finmath.rr.vasicek_cir",
	"finmath.rr.hull_white",
	"finmath.rr.hjm_framework",
	"finmath.rr.exotics_barrier",
	"finmath.rr.asian_options",
	"finmath.rr.local_vol_dupire",
	"finmath.rr.stochastic_vol_heston",
	"finmath.rr.credit_merton",
	"finmath.rr.credit_intensity",
	"finmath.rr.monte_carlo_pricing",
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refChoose(n, k int) int {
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

func refFact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func refFalling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func factInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad fact %s=%q: %v", key, raw, err)
	}
	return v
}

func recomputeWave(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return factInt(t, facts, k) }
	switch kind {
	case "subsets":
		return refPow(2, get("n"))
	case "functions":
		return refPow(get("b"), get("a"))
	case "pairs":
		return get("a") * get("b")
	case "linear":
		return get("a")*get("n") + get("b")
	case "quadratic":
		return get("a")*get("n")*get("n") + get("b")
	case "sum_n":
		return get("n") * (get("n") + 1) / 2
	case "sum_sq":
		return get("n") * (get("n") + 1) * (2*get("n") + 1) / 6
	case "choose_k":
		return refChoose(get("n"), get("k"))
	case "power":
		return refPow(get("b"), get("n"))
	case "multiples":
		return get("n") / get("d")
	case "disjoint":
		return get("a") + get("b")
	case "difference":
		return get("n") - get("k")
	case "grid":
		return get("a") * get("b")
	case "symmetric":
		return get("n") * (get("n") + 1) / 2
	case "skew":
		return get("n") * (get("n") - 1) / 2
	case "poly_dim":
		return get("n") + 1
	case "rank_index":
		return get("a") - get("b")
	case "double_plus":
		return 2*get("n") + 1
	case "exponential":
		return refPow(get("a"), get("n"))
	case "geo_sum":
		return (refPow(get("a"), get("n")) - 1) / (get("a") - 1)
	case "binom_small":
		return refChoose(get("n"), 2)
	case "half_cube":
		return get("n") * (get("n") + 1) * (get("n") + 2) / 6
	case "square_shift":
		return get("n")*get("n") + 1
	case "sum_three":
		return get("a") + get("b") + get("c")
	case "product_three":
		return get("a") * get("b") * get("c")
	case "factorial":
		return refFact(get("n"))
	case "injections":
		return refFalling(get("n"), get("k"))
	case "sum_odd":
		return get("n") * get("n")
	case "triple_choose":
		return refChoose(get("n"), 3)
	case "linear_two":
		return get("a")*get("n") + get("b")*get("m")
	case "power_minus":
		return refPow(get("b"), get("n")) - get("n")
	}
	t.Fatalf("unknown kind %q", kind)
	return 0
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeWave(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d: answer %q, recomputed %d (facts %v, question %q)", id, kp, p.Answer, want, p.Facts, p.Question)
				}
				if p.Explanation == "" || p.Question == "" {
					t.Fatalf("%s kp%d: empty question or explanation", id, kp)
				}
			}
		}
	}
}

func TestWaveOrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for draw := 0; draw < 200; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < 5 {
				t.Errorf("%s kp%d: %d distinct questions in 200 draws", id, kp, len(seen))
			}
		}
	}
}
