package dsa

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var w29IDs = []string{
	"dsa.ds.amortized_aggregate",
	"dsa.ds.potential_method",
	"dsa.ds.dynamic_arrays",
	"dsa.ds.deque_circular",
	"dsa.ds.skip_lists",
	"dsa.ds.treaps",
	"dsa.ds.avl_rotations",
	"dsa.ds.red_black_trees",
	"dsa.ds.order_statistic_trees",
	"dsa.ds.interval_trees",
	"dsa.ds.b_trees",
	"dsa.ds.b_plus_trees",
	"dsa.ds.splay_trees",
	"dsa.ds.d_ary_heaps",
	"dsa.ds.binomial_heaps",
	"dsa.ds.fibonacci_heaps",
	"dsa.ds.pairing_heaps",
	"dsa.ds.dsu_ackermann",
	"dsa.ds.dsu_rollback",
	"dsa.ds.link_cut_trees",
	"dsa.hp.universal_hashing",
	"dsa.hp.k_independent",
	"dsa.hp.perfect_hashing",
	"dsa.hp.open_addressing",
	"dsa.hp.robin_hood",
	"dsa.hp.cuckoo_hashing",
	"dsa.hp.consistent_hashing",
	"dsa.hp.bloom_filters",
	"dsa.hp.counting_cuckoo_filter",
	"dsa.hp.count_min_sketch",
	"dsa.hp.count_sketch",
	"dsa.hp.flajolet_martin",
	"dsa.hp.hyperloglog",
	"dsa.hp.minhash",
	"dsa.hp.lsh",
	"dsa.rs.prefix_sums",
	"dsa.rs.fenwick_bit",
	"dsa.rs.fenwick_2d",
	"dsa.rs.segment_tree",
	"dsa.rs.lazy_propagation",
	"dsa.rs.segment_beats",
	"dsa.rs.sparse_table",
	"dsa.rs.cartesian_rmq",
	"dsa.rs.sqrt_decomp",
	"dsa.rs.persistent_segtree",
	"dsa.rs.wavelet_trees",
	"dsa.rs.kd_trees",
	"dsa.rs.quadtrees_octrees",
	"dsa.rs.range_trees",
	"dsa.rs.r_trees",
	"dsa.rs.euler_tour_trees",
	"dsa.rs.binary_lifting",
	"dsa.str.tries",
	"dsa.str.kmp_prefix",
	"dsa.str.z_algorithm",
	"dsa.str.rabin_karp",
	"dsa.str.boyer_moore",
	"dsa.str.aho_corasick",
	"dsa.str.manacher",
	"dsa.str.suffix_array",
	"dsa.str.sa_is",
	"dsa.str.lcp_kasai",
	"dsa.str.suffix_trees",
	"dsa.str.suffix_automaton",
	"dsa.str.bwt",
	"dsa.str.fm_index",
	"dsa.str.edit_distance_dp",
	"dsa.str.lyndon_duval",
	"dsa.str.bitap_approx",
	"dsa.gf.bellman_ford",
	"dsa.gf.floyd_warshall",
	"dsa.gf.johnson_apsp",
	"dsa.gf.topo_dag_dp",
	"dsa.gf.tarjan_scc",
	"dsa.gf.bridges_articulation",
	"dsa.gf.two_sat",
	"dsa.gf.mst_boruvka",
	"dsa.gf.ford_fulkerson",
	"dsa.gf.edmonds_karp",
	"dsa.gf.dinic_flow",
	"dsa.gf.push_relabel",
	"dsa.gf.min_cost_max_flow",
	"dsa.gf.hopcroft_karp",
	"dsa.gf.hungarian_matching",
	"dsa.gf.blossom_edmonds",
	"dsa.gf.eulerian_hierholzer",
	"dsa.gf.spfa_dial",
	"dsa.ga.orientation_predicates",
	"dsa.ga.convex_hull",
	"dsa.ga.rotating_calipers",
	"dsa.ga.sweep_line",
	"dsa.ga.closest_pair",
	"dsa.ga.point_in_polygon",
	"dsa.ga.half_plane_inter",
	"dsa.ga.voronoi_delaunay",
	"dsa.ga.fft_poly_mult",
	"dsa.ga.randomized_algs",
	"dsa.ga.karger_min_cut",
	"dsa.ga.approx_vertex_cover",
	"dsa.ga.greedy_set_cover",
	"dsa.ga.online_competitive",
	"dsa.ga.streaming_reservoir",
	"dsa.ga.cache_oblivious",
	"dsa.ga.parallel_work_span",
	"dsa.ga.bitmask_meet_middle",
}

func w29RefPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func w29RefChoose(n, k int) int {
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

func w29RefFact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w29RefFalling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func w29FactInt(t *testing.T, facts map[string]string, key string) int {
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

func recomputeWave29(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return w29FactInt(t, facts, k) }
	switch kind {
	case "subsets":
		return w29RefPow(2, get("n"))
	case "functions":
		return w29RefPow(get("b"), get("a"))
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
		return w29RefChoose(get("n"), get("k"))
	case "power":
		return w29RefPow(get("b"), get("n"))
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
		return w29RefPow(get("a"), get("n"))
	case "geo_sum":
		return (w29RefPow(get("a"), get("n")) - 1) / (get("a") - 1)
	case "binom_small":
		return w29RefChoose(get("n"), 2)
	case "half_cube":
		return get("n") * (get("n") + 1) * (get("n") + 2) / 6
	case "square_shift":
		return get("n")*get("n") + 1
	case "sum_three":
		return get("a") + get("b") + get("c")
	case "product_three":
		return get("a") * get("b") * get("c")
	case "factorial":
		return w29RefFact(get("n"))
	case "injections":
		return w29RefFalling(get("n"), get("k"))
	case "sum_odd":
		return get("n") * get("n")
	case "triple_choose":
		return w29RefChoose(get("n"), 3)
	case "linear_two":
		return get("a")*get("n") + get("b")*get("m")
	case "power_minus":
		return w29RefPow(get("b"), get("n")) - get("n")
	}
	t.Fatalf("unknown kind %q", kind)
	return 0
}

func TestWave29AnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range w29IDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeWave29(t, p.Facts)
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

func TestWave29OrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range w29IDs {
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
