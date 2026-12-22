# Wave 29 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| data_structures_algorithms | 105 | `dsa2` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `dsa.ds.amortized_aggregate` | Amortized analysis: aggregate and accounting methods | `data_structures_algorithms.data_structures` | `dsa.foundations.cost`, `dsa.arrays.invariant` |
| `dsa.ds.potential_method` | Potential method for amortized bounds | `data_structures_algorithms.data_structures` | `dsa.ds.amortized_aggregate` |
| `dsa.ds.dynamic_arrays` | Dynamic arrays and geometric table doubling | `data_structures_algorithms.data_structures` | `dsa.ds.potential_method` |
| `dsa.ds.deque_circular` | Circular buffers, deques and monotonic queues | `data_structures_algorithms.data_structures` | `dsa.arrays.invariant` |
| `dsa.ds.skip_lists` | Skip lists and randomized level towers | `data_structures_algorithms.data_structures` | `dsa.search.binary`, `prob.dist.binomial` |
| `dsa.ds.treaps` | Randomized treaps and split-merge operations | `data_structures_algorithms.data_structures` | `dsa.trees.bst`, `dsa.sorting.heap` |
| `dsa.ds.avl_rotations` | AVL tree height balance and rotations | `data_structures_algorithms.data_structures` | `dsa.trees.balanced` |
| `dsa.ds.red_black_trees` | Red-black trees and black-height invariants | `data_structures_algorithms.data_structures` | `dsa.trees.balanced` |
| `dsa.ds.order_statistic_trees` | Order-statistic augmented search trees | `data_structures_algorithms.data_structures` | `dsa.ds.red_black_trees` |
| `dsa.ds.interval_trees` | Interval trees and overlap queries | `data_structures_algorithms.data_structures` | `dsa.ds.order_statistic_trees` |
| `dsa.ds.b_trees` | B-trees and external-memory branching | `data_structures_algorithms.data_structures` | `dsa.trees.balanced` |
| `dsa.ds.b_plus_trees` | B+ trees and sequential leaf range scans | `data_structures_algorithms.data_structures` | `dsa.ds.b_trees` |
| `dsa.ds.splay_trees` | Splay trees and self-adjusting access | `data_structures_algorithms.data_structures` | `dsa.ds.potential_method`, `dsa.trees.bst` |
| `dsa.ds.d_ary_heaps` | d-ary heaps and meldable leftist heaps | `data_structures_algorithms.data_structures` | `dsa.sorting.heap` |
| `dsa.ds.binomial_heaps` | Binomial trees and binomial heaps | `data_structures_algorithms.data_structures` | `dsa.sorting.heap` |
| `dsa.ds.fibonacci_heaps` | Fibonacci heaps and O(1) amortized decrease-key | `data_structures_algorithms.data_structures` | `dsa.ds.binomial_heaps`, `dsa.ds.potential_method` |
| `dsa.ds.pairing_heaps` | Pairing heaps and multi-pass merging | `data_structures_algorithms.data_structures` | `dsa.ds.binomial_heaps` |
| `dsa.ds.dsu_ackermann` | Inverse Ackermann analysis of disjoint-set union | `data_structures_algorithms.data_structures` | `dsa.sets.unionfind`, `dsa.ds.potential_method` |
| `dsa.ds.dsu_rollback` | Rollback union-find and dynamic connectivity offline | `data_structures_algorithms.data_structures` | `dsa.ds.dsu_ackermann` |
| `dsa.ds.link_cut_trees` | Heavy-light decomposition and link-cut trees | `data_structures_algorithms.data_structures` | `dsa.ds.splay_trees` |
| `dsa.hp.universal_hashing` | Universal hash families and collision bounds | `data_structures_algorithms.hashing_probabilistic` | `dsa.hashing`, `prob.expect.total` |
| `dsa.hp.k_independent` | k-wise independent hash functions | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.perfect_hashing` | Two-level FKS static perfect hashing | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.open_addressing` | Linear, quadratic and double-hashing probes | `data_structures_algorithms.hashing_probabilistic` | `dsa.hashing` |
| `dsa.hp.robin_hood` | Robin Hood hashing and probe-distance variance | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.open_addressing` |
| `dsa.hp.cuckoo_hashing` | Cuckoo hashing and O(1) worst-case lookup | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.consistent_hashing` | Consistent hashing on a hash ring | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.bloom_filters` | Bloom filters and false-positive tradeoffs | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.counting_cuckoo_filter` | Counting Bloom and cuckoo membership filters | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.bloom_filters`, `dsa.hp.cuckoo_hashing` |
| `dsa.hp.count_min_sketch` | Count-Min sketch for heavy hitters | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.count_sketch` | Count Sketch and median-of-signed estimates | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.count_min_sketch` |
| `dsa.hp.flajolet_martin` | Distinct counting and trailing-zero estimators | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.hyperloglog` | HyperLogLog stochastic averaging | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.flajolet_martin` |
| `dsa.hp.minhash` | MinHash sketches and Jaccard similarity | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.universal_hashing` |
| `dsa.hp.lsh` | Locality-sensitive hashing for nearest neighbors | `data_structures_algorithms.hashing_probabilistic` | `dsa.hp.minhash` |
| `dsa.rs.prefix_sums` | One- and two-dimensional prefix sums and difference arrays | `data_structures_algorithms.range_spatial` | `dsa.arrays.invariant` |
| `dsa.rs.fenwick_bit` | Fenwick trees (binary indexed trees) | `data_structures_algorithms.range_spatial` | `dsa.rs.prefix_sums` |
| `dsa.rs.fenwick_2d` | Range-update Fenwick trees and 2D BITs | `data_structures_algorithms.range_spatial` | `dsa.rs.fenwick_bit` |
| `dsa.rs.segment_tree` | Segment trees for associative range queries | `data_structures_algorithms.range_spatial` | `dsa.rs.prefix_sums`, `dsa.trees.bst` |
| `dsa.rs.lazy_propagation` | Segment trees with lazy range propagation | `data_structures_algorithms.range_spatial` | `dsa.rs.segment_tree` |
| `dsa.rs.segment_beats` | Dynamic and implicit sparse segment trees | `data_structures_algorithms.range_spatial` | `dsa.rs.lazy_propagation` |
| `dsa.rs.sparse_table` | Sparse tables and O(1) idempotent RMQ | `data_structures_algorithms.range_spatial` | `dsa.rs.prefix_sums` |
| `dsa.rs.cartesian_rmq` | Cartesian trees and linear-space LCA-RMQ reduction | `data_structures_algorithms.range_spatial` | `dsa.rs.sparse_table`, `dsa.trees.bst` |
| `dsa.rs.sqrt_decomp` | Square-root decomposition and Mo's offline algorithm | `data_structures_algorithms.range_spatial` | `dsa.rs.prefix_sums` |
| `dsa.rs.persistent_segtree` | Path copying and persistent segment trees | `data_structures_algorithms.range_spatial` | `dsa.rs.segment_tree` |
| `dsa.rs.wavelet_trees` | Wavelet trees for rank, quantile and range counting | `data_structures_algorithms.range_spatial` | `dsa.rs.persistent_segtree` |
| `dsa.rs.kd_trees` | k-d trees for multidimensional point search | `data_structures_algorithms.range_spatial` | `dsa.trees.bst` |
| `dsa.rs.quadtrees_octrees` | Quadtrees and octrees for spatial subdivision | `data_structures_algorithms.range_spatial` | `dsa.rs.kd_trees` |
| `dsa.rs.range_trees` | Orthogonal range trees and fractional cascading | `data_structures_algorithms.range_spatial` | `dsa.rs.kd_trees` |
| `dsa.rs.r_trees` | R-trees and bounding-box spatial indexes | `data_structures_algorithms.range_spatial` | `dsa.ds.b_trees`, `dsa.rs.kd_trees` |
| `dsa.rs.euler_tour_trees` | Euler tour flattening and subtree range queries | `data_structures_algorithms.range_spatial` | `dsa.rs.fenwick_bit`, `dsa.graphs.traversal` |
| `dsa.rs.binary_lifting` | Binary lifting and O(log n) lowest common ancestor | `data_structures_algorithms.range_spatial` | `dsa.rs.sparse_table`, `dsa.graphs.traversal` |
| `dsa.str.tries` | Prefix tries and compressed radix trees | `data_structures_algorithms.strings` | `dsa.trees.bst` |
| `dsa.str.kmp_prefix` | Prefix function and Knuth-Morris-Pratt matching | `data_structures_algorithms.strings` | `dsa.arrays.invariant` |
| `dsa.str.z_algorithm` | Z-array and linear-time pattern search | `data_structures_algorithms.strings` | `dsa.str.kmp_prefix` |
| `dsa.str.rabin_karp` | Polynomial rolling hashes and Rabin-Karp matching | `data_structures_algorithms.strings` | `dsa.hp.universal_hashing` |
| `dsa.str.boyer_moore` | Boyer-Moore bad-character and good-suffix shifts | `data_structures_algorithms.strings` | `dsa.str.kmp_prefix` |
| `dsa.str.aho_corasick` | Aho-Corasick multi-pattern automaton | `data_structures_algorithms.strings` | `dsa.str.tries`, `dsa.str.kmp_prefix` |
| `dsa.str.manacher` | Manacher's linear-time palindromic substrings | `data_structures_algorithms.strings` | `dsa.str.z_algorithm` |
| `dsa.str.suffix_array` | Suffix arrays and prefix-doubling construction | `data_structures_algorithms.strings` | `dsa.sorting.merge` |
| `dsa.str.sa_is` | Induced sorting and linear-time suffix arrays | `data_structures_algorithms.strings` | `dsa.str.suffix_array` |
| `dsa.str.lcp_kasai` | LCP arrays and Kasai's linear-time algorithm | `data_structures_algorithms.strings` | `dsa.str.suffix_array` |
| `dsa.str.suffix_trees` | Suffix trees and Ukkonen's online construction | `data_structures_algorithms.strings` | `dsa.str.tries`, `dsa.str.lcp_kasai` |
| `dsa.str.suffix_automaton` | Suffix automaton and endpos equivalence classes | `data_structures_algorithms.strings` | `dsa.str.suffix_trees`, `discrete.automata.fsm` |
| `dsa.str.bwt` | Burrows-Wheeler transform and LF-mapping | `data_structures_algorithms.strings` | `dsa.str.suffix_array` |
| `dsa.str.fm_index` | FM-index and backward compressed string search | `data_structures_algorithms.strings` | `dsa.str.bwt`, `dsa.rs.wavelet_trees` |
| `dsa.str.edit_distance_dp` | Levenshtein edit distance and Hirschberg linear space | `data_structures_algorithms.strings` | `discrete.algorithms.dynamic_programming` |
| `dsa.str.lyndon_duval` | Lyndon words and Duval's factorization | `data_structures_algorithms.strings` | `dsa.str.kmp_prefix` |
| `dsa.str.bitap_approx` | Bit-parallel string matching and k-mismatch search | `data_structures_algorithms.strings` | `dsa.str.edit_distance_dp` |
| `dsa.gf.bellman_ford` | Bellman-Ford and negative-cycle detection | `data_structures_algorithms.graph_flow` | `dsa.graphs.shortest`, `graph.bellman_ford` |
| `dsa.gf.floyd_warshall` | Floyd-Warshall all-pairs shortest paths | `data_structures_algorithms.graph_flow` | `dsa.gf.bellman_ford` |
| `dsa.gf.johnson_apsp` | Johnson's reweighting for sparse all-pairs shortest paths | `data_structures_algorithms.graph_flow` | `dsa.gf.bellman_ford`, `dsa.graphs.shortest` |
| `dsa.gf.topo_dag_dp` | Topological sorting and DAG dynamic programming | `data_structures_algorithms.graph_flow` | `dsa.graphs.traversal`, `graph.topological_sort` |
| `dsa.gf.tarjan_scc` | Tarjan and Kosaraju strongly connected components | `data_structures_algorithms.graph_flow` | `dsa.graphs.traversal`, `graph.strong_connectivity` |
| `dsa.gf.bridges_articulation` | Bridges, articulation points and biconnected components | `data_structures_algorithms.graph_flow` | `dsa.gf.tarjan_scc`, `graph.bridge` |
| `dsa.gf.two_sat` | Implication graphs and linear-time 2-SAT | `data_structures_algorithms.graph_flow` | `dsa.gf.tarjan_scc`, `discrete.complexity.sat` |
| `dsa.gf.mst_boruvka` | Cut property, Boruvka MST and cycle elimination | `data_structures_algorithms.graph_flow` | `dsa.graphs.mst` |
| `dsa.gf.ford_fulkerson` | Residual networks and Ford-Fulkerson max flow | `data_structures_algorithms.graph_flow` | `dsa.graphs.traversal`, `graph.max_flow` |
| `dsa.gf.edmonds_karp` | Edmonds-Karp shortest augmenting paths | `data_structures_algorithms.graph_flow` | `dsa.gf.ford_fulkerson` |
| `dsa.gf.dinic_flow` | Level graphs and Dinic's blocking-flow algorithm | `data_structures_algorithms.graph_flow` | `dsa.gf.edmonds_karp` |
| `dsa.gf.push_relabel` | Push-relabel preflow max-flow algorithms | `data_structures_algorithms.graph_flow` | `dsa.gf.dinic_flow` |
| `dsa.gf.min_cost_max_flow` | Successive shortest paths for min-cost max-flow | `data_structures_algorithms.graph_flow` | `dsa.gf.dinic_flow`, `dsa.gf.johnson_apsp` |
| `dsa.gf.hopcroft_karp` | Hopcroft-Karp bipartite matching in O(E sqrt(V)) | `data_structures_algorithms.graph_flow` | `dsa.gf.dinic_flow`, `graph.matching` |
| `dsa.gf.hungarian_matching` | Hungarian algorithm for weighted bipartite assignment | `data_structures_algorithms.graph_flow` | `dsa.gf.hopcroft_karp`, `graph.assignment` |
| `dsa.gf.blossom_edmonds` | Edmonds' blossom algorithm for general matching | `data_structures_algorithms.graph_flow` | `dsa.gf.hopcroft_karp` |
| `dsa.gf.eulerian_hierholzer` | Hierholzer's algorithm for Eulerian tours | `data_structures_algorithms.graph_flow` | `dsa.graphs.traversal`, `discrete.graphs.eulerian` |
| `dsa.gf.spfa_dial` | 0-1 BFS, Dial's buckets and A* heuristic search | `data_structures_algorithms.graph_flow` | `dsa.graphs.shortest`, `dsa.ds.deque_circular` |
| `dsa.ga.orientation_predicates` | Cross-product orientation and segment intersection | `data_structures_algorithms.geometry_advanced` | `linalg.det.2x2`, `dsa.foundations.cost` |
| `dsa.ga.convex_hull` | Convex hull: Graham scan and Andrew's monotone chain | `data_structures_algorithms.geometry_advanced` | `dsa.ga.orientation_predicates`, `dsa.sorting.merge` |
| `dsa.ga.rotating_calipers` | Rotating calipers: diameter and minimum bounding box | `data_structures_algorithms.geometry_advanced` | `dsa.ga.convex_hull` |
| `dsa.ga.sweep_line` | Bentley-Ottmann sweep-line segment intersections | `data_structures_algorithms.geometry_advanced` | `dsa.ga.orientation_predicates`, `dsa.ds.red_black_trees` |
| `dsa.ga.closest_pair` | Divide-and-conquer closest pair of points | `data_structures_algorithms.geometry_advanced` | `dsa.foundations.recurrences`, `dsa.ga.orientation_predicates` |
| `dsa.ga.point_in_polygon` | Polygon area, point-in-polygon and ear clipping | `data_structures_algorithms.geometry_advanced` | `dsa.ga.orientation_predicates` |
| `dsa.ga.half_plane_inter` | Half-plane intersection and linear programming in 2D | `data_structures_algorithms.geometry_advanced` | `dsa.ga.convex_hull` |
| `dsa.ga.voronoi_delaunay` | Voronoi diagrams, Delaunay triangulations and duality | `data_structures_algorithms.geometry_advanced` | `dsa.ga.convex_hull`, `dsa.ga.sweep_line` |
| `dsa.ga.fft_poly_mult` | FFT polynomial multiplication and NTT | `data_structures_algorithms.geometry_advanced` | `sigctrl.tr.fft`, `dsa.foundations.recurrences` |
| `dsa.ga.randomized_algs` | Las Vegas and Monte Carlo randomized algorithms | `data_structures_algorithms.geometry_advanced` | `dsa.sorting.quick`, `prob.expect.total` |
| `dsa.ga.karger_min_cut` | Karger's randomized contraction for global min-cut | `data_structures_algorithms.geometry_advanced` | `dsa.ga.randomized_algs`, `dsa.sets.unionfind` |
| `dsa.ga.approx_vertex_cover` | Approximation ratios: vertex cover and metric TSP | `data_structures_algorithms.geometry_advanced` | `discrete.complexity.np_complete`, `dsa.graphs.mst` |
| `dsa.ga.greedy_set_cover` | Set cover harmonic approximation and PTAS knapsack | `data_structures_algorithms.geometry_advanced` | `dsa.ga.approx_vertex_cover`, `optim.knapsack` |
| `dsa.ga.online_competitive` | Online algorithms and competitive analysis | `data_structures_algorithms.geometry_advanced` | `dsa.foundations.cost` |
| `dsa.ga.streaming_reservoir` | Streaming algorithms: reservoir and Misra-Gries | `data_structures_algorithms.geometry_advanced` | `dsa.hp.count_min_sketch` |
| `dsa.ga.cache_oblivious` | External-memory I/O model and cache-oblivious layout | `data_structures_algorithms.geometry_advanced` | `dsa.ds.b_trees` |
| `dsa.ga.parallel_work_span` | Parallel work-span model and Brent's theorem | `data_structures_algorithms.geometry_advanced` | `dsa.foundations.recurrences` |
| `dsa.ga.bitmask_meet_middle` | Meet-in-the-middle and bitmask dynamic programming | `data_structures_algorithms.geometry_advanced` | `discrete.algorithms.dynamic_programming`, `discrete.sets.powerset` |
