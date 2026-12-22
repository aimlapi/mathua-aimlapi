// Wave 29 Data Structures and Algorithms II numeric generators.
// Every family computes a numeric quantity so the numeric grader can check every answer.

package dsa

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type w29Gen struct {
	id, label string
	kinds     [3]string
}

var w29Concepts = []w29Gen{
	{id: "dsa.ds.amortized_aggregate", label: "Amortized analysis: aggregate and accounting methods", kinds: [3]string{"sum_n", "linear", "power"}},
	{id: "dsa.ds.potential_method", label: "Potential method for amortized bounds", kinds: [3]string{"difference", "linear_two", "sum_n"}},
	{id: "dsa.ds.dynamic_arrays", label: "Dynamic arrays and geometric table doubling", kinds: [3]string{"power", "geo_sum", "linear"}},
	{id: "dsa.ds.deque_circular", label: "Circular buffers, deques and monotonic queues", kinds: [3]string{"multiples", "linear", "difference"}},
	{id: "dsa.ds.skip_lists", label: "Skip lists and randomized level towers", kinds: [3]string{"power", "geo_sum", "subsets"}},
	{id: "dsa.ds.treaps", label: "Randomized treaps and split-merge operations", kinds: [3]string{"factorial", "pairs", "linear"}},
	{id: "dsa.ds.avl_rotations", label: "AVL tree height balance and rotations", kinds: [3]string{"sum_n", "poly_dim", "difference"}},
	{id: "dsa.ds.red_black_trees", label: "Red-black trees and black-height invariants", kinds: [3]string{"power", "difference", "linear"}},
	{id: "dsa.ds.order_statistic_trees", label: "Order-statistic augmented search trees", kinds: [3]string{"disjoint", "sum_three", "linear"}},
	{id: "dsa.ds.interval_trees", label: "Interval trees and overlap queries", kinds: [3]string{"pairs", "linear_two", "difference"}},
	{id: "dsa.ds.b_trees", label: "B-trees and external-memory branching", kinds: [3]string{"power", "geo_sum", "product_three"}},
	{id: "dsa.ds.b_plus_trees", label: "B+ trees and sequential leaf range scans", kinds: [3]string{"power", "linear_two", "grid"}},
	{id: "dsa.ds.splay_trees", label: "Splay trees and self-adjusting access", kinds: [3]string{"sum_n", "linear", "pairs"}},
	{id: "dsa.ds.d_ary_heaps", label: "d-ary heaps and meldable leftist heaps", kinds: [3]string{"power", "geo_sum", "linear"}},
	{id: "dsa.ds.binomial_heaps", label: "Binomial trees and binomial heaps", kinds: [3]string{"subsets", "choose_k", "power"}},
	{id: "dsa.ds.fibonacci_heaps", label: "Fibonacci heaps and O(1) amortized decrease-key", kinds: [3]string{"geo_sum", "difference", "linear_two"}},
	{id: "dsa.ds.pairing_heaps", label: "Pairing heaps and multi-pass merging", kinds: [3]string{"pairs", "sum_n", "linear"}},
	{id: "dsa.ds.dsu_ackermann", label: "Inverse Ackermann analysis of disjoint-set union", kinds: [3]string{"power", "linear", "sum_n"}},
	{id: "dsa.ds.dsu_rollback", label: "Rollback union-find and dynamic connectivity offline", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.ds.link_cut_trees", label: "Heavy-light decomposition and link-cut trees", kinds: [3]string{"sum_n", "pairs", "linear_two"}},
	{id: "dsa.hp.universal_hashing", label: "Universal hash families and collision bounds", kinds: [3]string{"pairs", "binom_small", "linear"}},
	{id: "dsa.hp.k_independent", label: "k-wise independent hash functions", kinds: [3]string{"poly_dim", "power", "choose_k"}},
	{id: "dsa.hp.perfect_hashing", label: "Two-level FKS static perfect hashing", kinds: [3]string{"sum_sq", "quadratic", "linear"}},
	{id: "dsa.hp.open_addressing", label: "Linear, quadratic and double-hashing probes", kinds: [3]string{"linear", "quadratic", "pairs"}},
	{id: "dsa.hp.robin_hood", label: "Robin Hood hashing and probe-distance variance", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.hp.cuckoo_hashing", label: "Cuckoo hashing and O(1) worst-case lookup", kinds: [3]string{"pairs", "power", "difference"}},
	{id: "dsa.hp.consistent_hashing", label: "Consistent hashing on a hash ring", kinds: [3]string{"multiples", "linear", "pairs"}},
	{id: "dsa.hp.bloom_filters", label: "Bloom filters and false-positive tradeoffs", kinds: [3]string{"power", "linear_two", "pairs"}},
	{id: "dsa.hp.counting_cuckoo_filter", label: "Counting Bloom and cuckoo membership filters", kinds: [3]string{"grid", "difference", "linear"}},
	{id: "dsa.hp.count_min_sketch", label: "Count-Min sketch for heavy hitters", kinds: [3]string{"grid", "pairs", "linear_two"}},
	{id: "dsa.hp.count_sketch", label: "Count Sketch and median-of-signed estimates", kinds: [3]string{"grid", "sum_sq", "double_plus"}},
	{id: "dsa.hp.flajolet_martin", label: "Distinct counting and trailing-zero estimators", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.hp.hyperloglog", label: "HyperLogLog stochastic averaging", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.hp.minhash", label: "MinHash sketches and Jaccard similarity", kinds: [3]string{"pairs", "disjoint", "difference"}},
	{id: "dsa.hp.lsh", label: "Locality-sensitive hashing for nearest neighbors", kinds: [3]string{"grid", "power", "pairs"}},
	{id: "dsa.rs.prefix_sums", label: "One- and two-dimensional prefix sums and difference arrays", kinds: [3]string{"sum_n", "grid", "difference"}},
	{id: "dsa.rs.fenwick_bit", label: "Fenwick trees (binary indexed trees)", kinds: [3]string{"power", "sum_n", "linear"}},
	{id: "dsa.rs.fenwick_2d", label: "Range-update Fenwick trees and 2D BITs", kinds: [3]string{"grid", "linear_two", "pairs"}},
	{id: "dsa.rs.segment_tree", label: "Segment trees for associative range queries", kinds: [3]string{"power", "double_plus", "sum_n"}},
	{id: "dsa.rs.lazy_propagation", label: "Segment trees with lazy range propagation", kinds: [3]string{"linear_two", "power", "pairs"}},
	{id: "dsa.rs.segment_beats", label: "Dynamic and implicit sparse segment trees", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "dsa.rs.sparse_table", label: "Sparse tables and O(1) idempotent RMQ", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.rs.cartesian_rmq", label: "Cartesian trees and linear-space LCA-RMQ reduction", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.rs.sqrt_decomp", label: "Square-root decomposition and Mo's offline algorithm", kinds: [3]string{"grid", "linear_two", "sum_sq"}},
	{id: "dsa.rs.persistent_segtree", label: "Path copying and persistent segment trees", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "dsa.rs.wavelet_trees", label: "Wavelet trees for rank, quantile and range counting", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.rs.kd_trees", label: "k-d trees for multidimensional point search", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.rs.quadtrees_octrees", label: "Quadtrees and octrees for spatial subdivision", kinds: [3]string{"power", "geo_sum", "exponential"}},
	{id: "dsa.rs.range_trees", label: "Orthogonal range trees and fractional cascading", kinds: [3]string{"power", "linear_two", "pairs"}},
	{id: "dsa.rs.r_trees", label: "R-trees and bounding-box spatial indexes", kinds: [3]string{"grid", "power", "pairs"}},
	{id: "dsa.rs.euler_tour_trees", label: "Euler tour flattening and subtree range queries", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.rs.binary_lifting", label: "Binary lifting and O(log n) lowest common ancestor", kinds: [3]string{"power", "grid", "difference"}},
	{id: "dsa.str.tries", label: "Prefix tries and compressed radix trees", kinds: [3]string{"power", "linear", "geo_sum"}},
	{id: "dsa.str.kmp_prefix", label: "Prefix function and Knuth-Morris-Pratt matching", kinds: [3]string{"disjoint", "linear", "difference"}},
	{id: "dsa.str.z_algorithm", label: "Z-array and linear-time pattern search", kinds: [3]string{"linear", "difference", "pairs"}},
	{id: "dsa.str.rabin_karp", label: "Polynomial rolling hashes and Rabin-Karp matching", kinds: [3]string{"power", "linear", "difference"}},
	{id: "dsa.str.boyer_moore", label: "Boyer-Moore bad-character and good-suffix shifts", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.str.aho_corasick", label: "Aho-Corasick multi-pattern automaton", kinds: [3]string{"disjoint", "sum_three", "linear"}},
	{id: "dsa.str.manacher", label: "Manacher's linear-time palindromic substrings", kinds: [3]string{"double_plus", "sum_n", "linear"}},
	{id: "dsa.str.suffix_array", label: "Suffix arrays and prefix-doubling construction", kinds: [3]string{"sum_n", "power", "linear"}},
	{id: "dsa.str.sa_is", label: "Induced sorting and linear-time suffix arrays", kinds: [3]string{"linear", "disjoint", "difference"}},
	{id: "dsa.str.lcp_kasai", label: "LCP arrays and Kasai's linear-time algorithm", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.str.suffix_trees", label: "Suffix trees and Ukkonen's online construction", kinds: [3]string{"double_plus", "linear", "difference"}},
	{id: "dsa.str.suffix_automaton", label: "Suffix automaton and endpos equivalence classes", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.str.bwt", label: "Burrows-Wheeler transform and LF-mapping", kinds: [3]string{"factorial", "linear", "pairs"}},
	{id: "dsa.str.fm_index", label: "FM-index and backward compressed string search", kinds: [3]string{"linear", "pairs", "power"}},
	{id: "dsa.str.edit_distance_dp", label: "Levenshtein edit distance and Hirschberg linear space", kinds: [3]string{"grid", "linear_two", "sum_three"}},
	{id: "dsa.str.lyndon_duval", label: "Lyndon words and Duval's factorization", kinds: [3]string{"linear", "pairs", "difference"}},
	{id: "dsa.str.bitap_approx", label: "Bit-parallel string matching and k-mismatch search", kinds: [3]string{"subsets", "multiples", "linear"}},
	{id: "dsa.gf.bellman_ford", label: "Bellman-Ford and negative-cycle detection", kinds: [3]string{"pairs", "difference", "grid"}},
	{id: "dsa.gf.floyd_warshall", label: "Floyd-Warshall all-pairs shortest paths", kinds: [3]string{"product_three", "grid", "sum_sq"}},
	{id: "dsa.gf.johnson_apsp", label: "Johnson's reweighting for sparse all-pairs shortest paths", kinds: [3]string{"linear_two", "pairs", "grid"}},
	{id: "dsa.gf.topo_dag_dp", label: "Topological sorting and DAG dynamic programming", kinds: [3]string{"disjoint", "sum_n", "linear"}},
	{id: "dsa.gf.tarjan_scc", label: "Tarjan and Kosaraju strongly connected components", kinds: [3]string{"disjoint", "linear", "pairs"}},
	{id: "dsa.gf.bridges_articulation", label: "Bridges, articulation points and biconnected components", kinds: [3]string{"difference", "disjoint", "linear"}},
	{id: "dsa.gf.two_sat", label: "Implication graphs and linear-time 2-SAT", kinds: [3]string{"double_plus", "pairs", "subsets"}},
	{id: "dsa.gf.mst_boruvka", label: "Cut property, Boruvka MST and cycle elimination", kinds: [3]string{"difference", "power", "linear"}},
	{id: "dsa.gf.ford_fulkerson", label: "Residual networks and Ford-Fulkerson max flow", kinds: [3]string{"sum_three", "difference", "linear_two"}},
	{id: "dsa.gf.edmonds_karp", label: "Edmonds-Karp shortest augmenting paths", kinds: [3]string{"pairs", "quadratic", "product_three"}},
	{id: "dsa.gf.dinic_flow", label: "Level graphs and Dinic's blocking-flow algorithm", kinds: [3]string{"quadratic", "grid", "linear_two"}},
	{id: "dsa.gf.push_relabel", label: "Push-relabel preflow max-flow algorithms", kinds: [3]string{"quadratic", "difference", "pairs"}},
	{id: "dsa.gf.min_cost_max_flow", label: "Successive shortest paths for min-cost max-flow", kinds: [3]string{"linear_two", "pairs", "grid"}},
	{id: "dsa.gf.hopcroft_karp", label: "Hopcroft-Karp bipartite matching in O(E sqrt(V))", kinds: [3]string{"pairs", "grid", "difference"}},
	{id: "dsa.gf.hungarian_matching", label: "Hungarian algorithm for weighted bipartite assignment", kinds: [3]string{"grid", "difference", "sum_n"}},
	{id: "dsa.gf.blossom_edmonds", label: "Edmonds' blossom algorithm for general matching", kinds: [3]string{"double_plus", "pairs", "difference"}},
	{id: "dsa.gf.eulerian_hierholzer", label: "Hierholzer's algorithm for Eulerian tours", kinds: [3]string{"disjoint", "linear", "sum_n"}},
	{id: "dsa.gf.spfa_dial", label: "0-1 BFS, Dial's buckets and A* heuristic search", kinds: [3]string{"disjoint", "linear_two", "pairs"}},
	{id: "dsa.ga.orientation_predicates", label: "Cross-product orientation and segment intersection", kinds: [3]string{"pairs", "difference", "linear_two"}},
	{id: "dsa.ga.convex_hull", label: "Convex hull: Graham scan and Andrew's monotone chain", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.ga.rotating_calipers", label: "Rotating calipers: diameter and minimum bounding box", kinds: [3]string{"pairs", "linear", "difference"}},
	{id: "dsa.ga.sweep_line", label: "Bentley-Ottmann sweep-line segment intersections", kinds: [3]string{"binom_small", "disjoint", "pairs"}},
	{id: "dsa.ga.closest_pair", label: "Divide-and-conquer closest pair of points", kinds: [3]string{"pairs", "binom_small", "linear"}},
	{id: "dsa.ga.point_in_polygon", label: "Polygon area, point-in-polygon and ear clipping", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.ga.half_plane_inter", label: "Half-plane intersection and linear programming in 2D", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.ga.voronoi_delaunay", label: "Voronoi diagrams, Delaunay triangulations and duality", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.ga.fft_poly_mult", label: "FFT polynomial multiplication and NTT", kinds: [3]string{"power", "double_plus", "linear"}},
	{id: "dsa.ga.randomized_algs", label: "Las Vegas and Monte Carlo randomized algorithms", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.ga.karger_min_cut", label: "Karger's randomized contraction for global min-cut", kinds: [3]string{"binom_small", "pairs", "difference"}},
	{id: "dsa.ga.approx_vertex_cover", label: "Approximation ratios: vertex cover and metric TSP", kinds: [3]string{"pairs", "linear", "difference"}},
	{id: "dsa.ga.greedy_set_cover", label: "Set cover harmonic approximation and PTAS knapsack", kinds: [3]string{"sum_n", "linear_two", "pairs"}},
	{id: "dsa.ga.online_competitive", label: "Online algorithms and competitive analysis", kinds: [3]string{"linear_two", "difference", "pairs"}},
	{id: "dsa.ga.streaming_reservoir", label: "Streaming algorithms: reservoir and Misra-Gries", kinds: [3]string{"choose_k", "linear", "difference"}},
	{id: "dsa.ga.cache_oblivious", label: "External-memory I/O model and cache-oblivious layout", kinds: [3]string{"power", "grid", "multiples"}},
	{id: "dsa.ga.parallel_work_span", label: "Parallel work-span model and Brent's theorem", kinds: [3]string{"linear_two", "disjoint", "power"}},
	{id: "dsa.ga.bitmask_meet_middle", label: "Meet-in-the-middle and bitmask dynamic programming", kinds: [3]string{"subsets", "power", "linear"}},
}

func registerWave29(reg *generator.Registry) {
	for i := range w29Concepts {
		g := &w29Concepts[i]
		reg.Register(g.id, g)
	}
}

func (g *w29Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := w29Limit(2, 22)
		ans := w29Pow(2, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d independent binary choices. How many total configurations are possible? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d choices is selected or not, so there are 2 to the %d = %d configurations.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := w29Limit(2, 8)
		b := w29Limit(2, 8)
		ans := w29Pow(b, a)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite state model for %s has %d input slots and each slot takes one of %d values. How many functions are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d values independently, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := w29Limit(2, 16)
		b := w29Limit(2, 16)
		ans := a * b
		return w29Mk(kind, label, kp, fmt.Sprintf("A paired construction for %s offers %d choices in the first slot and %d choices in the second. How many ordered pairs are possible? (enter a number)", label, a, b), ans, fmt.Sprintf("Independent choices multiply, giving %d times %d = %d ordered pairs.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := w29Limit(2, 12)
		b := w29Limit(1, 20)
		n := w29Limit(2, 25)
		ans := a*n + b
		return w29Mk(kind, label, kp, fmt.Sprintf("A quantitative rule for %s has value %d times a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter value %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := w29Limit(1, 7)
		b := w29Limit(1, 20)
		n := w29Limit(2, 18)
		ans := a*n*n + b
		return w29Mk(kind, label, kp, fmt.Sprintf("A quadratic model for %s has value %d times the square of a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := w29Limit(5, 45)
		ans := n * (n + 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite sum associated with %s adds the integers from 1 through %d. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum formula gives %d times %d plus 1 divided by 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := w29Limit(3, 22)
		ans := n * (n + 1) * (2*n + 1) / 6
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite energy count for %s adds the squares of the first %d positive integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is %d times %d plus 1 times twice %d plus 1 divided by 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := w29Limit(6, 22)
		k := w29Limit(2, 5)
		ans := w29Choose(n, k)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite set in %s has %d labeled elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choosing %d elements from %d gives the binomial coefficient %d choose %d, which is %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := w29Limit(2, 8)
		n := w29Limit(2, 9)
		ans := w29Pow(b, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite encoding for %s uses words of length %d over an alphabet of %d symbols. How many words are possible? (enter a number)", label, n, b), ans, fmt.Sprintf("Each of the %d positions has %d choices, giving %d to the %d = %d words.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := w29Limit(12, 120)
		d := w29Limit(2, 9)
		ans := n / d
		return w29Mk(kind, label, kp, fmt.Sprintf("In a finite index set of size %d used for %s, how many positive indices up to %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("The divisible indices are the multiples of %d up to %d, and there are %d such multiples.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := w29Limit(2, 24)
		b := w29Limit(2, 24)
		ans := a + b
		return w29Mk(kind, label, kp, fmt.Sprintf("Two disjoint parts of a model for %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := w29Limit(8, 32)
		k := w29Limit(1, 5)
		ans := n - k
		return w29Mk(kind, label, kp, fmt.Sprintf("A model for %s has %d degrees of freedom and %d independent constraints are imposed. How many remain? (enter a number)", label, n, k), ans, fmt.Sprintf("Each independent constraint removes one degree of freedom, so %d minus %d = %d remains.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := w29Limit(2, 14)
		b := w29Limit(2, 14)
		ans := a * b
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite array in a model for %s has %d rows and %d columns. How many entries does it contain? (enter a number)", label, a, b), ans, fmt.Sprintf("The array fills %d rows of %d entries, giving %d times %d = %d entries.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := w29Limit(2, 22)
		ans := n * (n + 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("A symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A symmetric table is fixed by its diagonal and upper triangle, giving %d times %d plus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "skew":
		n := w29Limit(2, 20)
		ans := n * (n - 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("A skew-symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A skew-symmetric table is fixed by its strict upper triangle, giving %d times %d minus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := w29Limit(2, 25)
		ans := n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("A polynomial space associated with %s allows degree at most %d. What is its dimension? (enter a number)", label, n), ans, fmt.Sprintf("Coefficients run from degree 0 through degree %d, giving %d plus 1 = %d basis monomials.", n, n, ans), map[string]int{"n": n})
	case "rank_index":
		a := w29Limit(4, 18)
		b := w29Limit(1, 4)
		ans := a - b
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite linear model for %s has domain dimension %d and kernel dimension %d. What is its rank? (enter a number)", label, a, b), ans, fmt.Sprintf("Rank equals domain dimension minus kernel dimension, so %d minus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "double_plus":
		n := w29Limit(2, 25)
		ans := 2*n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite index band for %s runs from minus %d through %d. How many indices does it contain? (enter a number)", label, n, n), ans, fmt.Sprintf("There are %d negative indices, one zero index and %d positive indices, giving 2 times %d plus 1 = %d indices.", n, n, n, ans), map[string]int{"n": n})
	case "exponential":
		a := w29Limit(2, 7)
		n := w29Limit(2, 8)
		ans := w29Pow(a, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("An iterated construction for %s branches into %d branches for %d stages. How many leaves are produced? (enter a number)", label, a, n), ans, fmt.Sprintf("Each of the %d stages multiplies the count by %d, giving %d to the %d = %d leaves.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := w29Limit(2, 6)
		n := w29Limit(2, 8)
		ans := (w29Pow(a, n) - 1) / (a - 1)
		return w29Mk(kind, label, kp, fmt.Sprintf("A geometric sum for %s adds the powers of %d from exponent 0 through exponent %d minus 1. What is the total? (enter a number)", label, a, n), ans, fmt.Sprintf("The geometric sum is one plus %d and so on through %d to the %d minus 1, which equals %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "binom_small":
		n := w29Limit(4, 24)
		ans := w29Choose(n, 2)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite choice model for %s selects an unordered pair from %d labeled items. How many pairs are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of unordered pairs from %d items is %d times %d minus 1 divided by 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := w29Limit(3, 18)
		ans := n * (n + 1) * (n + 2) / 6
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite simplex count for %s chooses a triple of nonnegative integers summing to %d. How many triples are there? (enter a number)", label, n), ans, fmt.Sprintf("Stars and bars for a triple summing to %d gives %d plus 2 choose 2, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := w29Limit(2, 22)
		ans := n*n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d modes in each of two directions and one distinguished zero mode. How many modes are there in total? (enter a number)", label, n), ans, fmt.Sprintf("The two directions contribute %d times %d modes and the distinguished mode adds one, giving %d modes.", n, n, ans), map[string]int{"n": n})
	case "sum_three":
		a := w29Limit(1, 12)
		b := w29Limit(1, 12)
		c := w29Limit(1, 12)
		ans := a + b + c
		return w29Mk(kind, label, kp, fmt.Sprintf("A decomposition for %s has three pieces of sizes %d, %d and %d. What is the total size? (enter a number)", label, a, b, c), ans, fmt.Sprintf("The sizes add across the three pieces, so the total is %d plus %d plus %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := w29Limit(2, 9)
		b := w29Limit(2, 9)
		c := w29Limit(2, 9)
		ans := a * b * c
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite family for %s has three independent label sets of sizes %d, %d and %d. How many combined labels are possible? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "factorial":
		n := w29Limit(3, 12)
		ans := w29Fact(n)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite model for %s orders %d distinct labeled items in a row. How many orderings are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of orderings is %d factorial, which equals %d.", n, ans), map[string]int{"n": n})
	case "injections":
		n := w29Limit(4, 14)
		k := w29Limit(2, 4)
		ans := w29Falling(n, k)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite assignment model for %s maps %d distinct inputs injectively into %d outputs. How many assignments are possible? (enter a number)", label, k, n), ans, fmt.Sprintf("The inputs receive distinct outputs, giving %d times %d minus 1 and so on for %d factors, which equals %d.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "sum_odd":
		n := w29Limit(2, 24)
		ans := n * n
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite decomposition for %s sums the first %d positive odd integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d odd integers equals %d squared, which is %d.", n, n, ans), map[string]int{"n": n})
	case "triple_choose":
		n := w29Limit(5, 22)
		ans := w29Choose(n, 3)
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite model for %s selects an unordered triple from %d labeled modes. How many triples are possible? (enter a number)", label, n), ans, fmt.Sprintf("Choosing an unordered triple from %d modes gives %d choose 3, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "linear_two":
		a := w29Limit(2, 10)
		n := w29Limit(2, 20)
		b := w29Limit(2, 10)
		m := w29Limit(2, 14)
		ans := a*n + b*m
		return w29Mk(kind, label, kp, fmt.Sprintf("A two-variable contribution to %s equals %d times first count plus %d times second count. What is the total when the counts are %d and %d? (enter a number)", label, a, b, n, m), ans, fmt.Sprintf("Substitute the counts: %d times %d plus %d times %d = %d.", a, n, b, m, ans), map[string]int{"a": a, "n": n, "b": b, "m": m})
	case "power_minus":
		b := w29Limit(2, 7)
		n := w29Limit(3, 8)
		ans := w29Pow(b, n) - n
		return w29Mk(kind, label, kp, fmt.Sprintf("A finite state space for %s has %d to the %d states and excludes %d forbidden states. How many allowed states remain? (enter a number)", label, b, n, n), ans, fmt.Sprintf("Subtract the %d forbidden states from %d to the %d, leaving %d allowed states.", n, b, n, ans), map[string]int{"b": b, "n": n})
	}
	return w29Mk(kind, g.label, kp, "Unknown family", 0, "No family was selected.", nil)
}

func w29Limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w29Pow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func w29Choose(n, k int) int {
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

func w29Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w29Falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func w29Mk(kind, label string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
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
