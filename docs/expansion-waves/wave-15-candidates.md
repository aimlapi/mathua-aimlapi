# Wave 15 candidate ledger

Status: implemented on 2026-12-21.

Wave 15 adds 50 concepts in the `functional_analysis` domain and the `fa` course. Every id was checked
against the existing corpus before installation. The first ten form the pilot review order.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| functional_analysis | university | 50 | 50 | +0 | `fa` |
| **Total** | | | | **+0** | |

## Subdomains

| Subdomain | Concepts |
|---|---:|
| `fa.banach_algebras` | 10 |
| `fa.compact_fredholm` | 10 |
| `fa.distributions_sobolev` | 10 |
| `fa.spectral_theory` | 10 |
| `fa.topological_vs` | 10 |

## Candidate concepts

### `fa.banach_algebras`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `fa.banach_algebras.banach_algebra` | Banach algebras | `ra.metric.banach`, `abstract.rings.def` | product_three, linear, choose_k |
| `fa.banach_algebras.units_group` | Invertible group of a Banach algebra | `fa.banach_algebras.banach_algebra` | power, product_three, difference |
| `fa.banach_algebras.spectrum` | Spectrum of an element | `fa.banach_algebras.units_group` | subsets, linear, double_plus |
| `fa.banach_algebras.resolvent` | Resolvent set and resolvent | `fa.banach_algebras.spectrum` | grid, shift_linear, sum_n |
| `fa.banach_algebras.spectral_radius` | Spectral radius formula | `fa.banach_algebras.spectrum` | exponential, geo_sum, power |
| `fa.banach_algebras.gelfand_transform` | Gelfand transform | `fa.banach_algebras.banach_algebra`, `fa.banach_algebras.spectrum` | functions, sum_n, pairs |
| `fa.banach_algebras.characters` | Characters and maximal ideals | `fa.banach_algebras.gelfand_transform`, `abstract.rings.prime_ideal` | choose_k, symmetric, linear |
| `fa.banach_algebras.functional_calculus` | Holomorphic functional calculus | `fa.banach_algebras.gelfand_transform`, `complex.adv.analytic` | poly_dim, sum_sq, quadratic |
| `fa.banach_algebras.cstar_algebra` | C-star algebras | `fa.banach_algebras.banach_algebra`, `complex.ops.conjugate` | vector_norm, product_three, symmetric |
| `fa.banach_algebras.gelfand_naimark` | Gelfand-Naimark theorem | `fa.banach_algebras.cstar_algebra`, `fa.banach_algebras.characters` | subsets, functions, grid |

### `fa.compact_fredholm`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `fa.compact_fredholm.compact_operators` | Compact operators | `ra.metric.bounded_operator` | vector_norm, grid, sum_n |
| `fa.compact_fredholm.finite_rank` | Finite-rank approximation | `fa.compact_fredholm.compact_operators` | grid, difference, double_plus |
| `fa.compact_fredholm.riesz_schauder` | Riesz-Schauder theory | `fa.compact_fredholm.compact_operators`, `ra.metric.open_mapping` | subsets, sum_three, poly_dim |
| `fa.compact_fredholm.essential_spectrum` | Essential spectrum | `fa.compact_fredholm.compact_operators`, `fa.banach_algebras.spectrum` | difference, sum_n, linear |
| `fa.compact_fredholm.fredholm_operators` | Fredholm operators | `fa.compact_fredholm.essential_spectrum` | grid, difference, pairs |
| `fa.compact_fredholm.fredholm_index` | Fredholm index | `fa.compact_fredholm.fredholm_operators` | index, linear, double_plus |
| `fa.compact_fredholm.hilbert_schmidt` | Hilbert-Schmidt operators | `fa.compact_fredholm.compact_operators`, `ra.metric.hilbert` | sum_sq, squares, grid |
| `fa.compact_fredholm.trace_class` | Trace-class operators | `fa.compact_fredholm.hilbert_schmidt` | sum_n, geo_sum, product_three |
| `fa.compact_fredholm.schatten_classes` | Schatten classes | `fa.compact_fredholm.trace_class` | power, sum_sq, exponential |
| `fa.compact_fredholm.compact_svd` | Singular value decomposition of compact operators | `fa.compact_fredholm.compact_operators`, `ra.metric.hilbert` | squares, double_plus, sum_three |

### `fa.distributions_sobolev`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `fa.distributions_sobolev.test_functions` | Test functions | `ra.measure.lebesgue`, `calc.multi.weak_derivative` | vanish, poly_dim, sum_n |
| `fa.distributions_sobolev.distributions` | Distributions | `fa.distributions_sobolev.test_functions` | linear, choose_k, pairs |
| `fa.distributions_sobolev.distributional_derivative` | Distributional derivatives | `fa.distributions_sobolev.distributions` | order_mult, difference, linear |
| `fa.distributions_sobolev.tempered_distributions` | Tempered distributions | `fa.distributions_sobolev.distributions`, `calc.multi.fourier` | poly_dim, double_plus, grid |
| `fa.distributions_sobolev.fourier_tempered` | Fourier transform of tempered distributions | `fa.distributions_sobolev.tempered_distributions` | double_plus, sum_n, pairs |
| `fa.distributions_sobolev.sobolev_spaces` | Sobolev spaces on domains | `calc.multi.sobolev`, `fa.distributions_sobolev.distributional_derivative` | reg, squares, grid |
| `fa.distributions_sobolev.sobolev_embedding` | Sobolev embedding theorem | `fa.distributions_sobolev.sobolev_spaces` | reg, poly_dim, linear |
| `fa.distributions_sobolev.rellich_kondrachov` | Rellich-Kondrachov theorem | `fa.distributions_sobolev.sobolev_embedding`, `topo.compact` | multiples, difference, choose_k |
| `fa.distributions_sobolev.lax_milgram` | Lax-Milgram theorem | `fa.distributions_sobolev.sobolev_spaces`, `ra.metric.riesz_representation` | quadratic, vector_norm, symmetric |
| `fa.distributions_sobolev.semigroups_hille_yosida` | Strongly continuous semigroups and Hille-Yosida | `fa.spectral_theory.unbounded_operators`, `ra.measure.dominated_convergence` | exponential, geo_sum, sum_n |

### `fa.spectral_theory`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `fa.spectral_theory.adjoint_operator` | Adjoint operators | `ra.metric.bounded_operator`, `linalg.func.adjoint` | vector_norm, pairs, grid |
| `fa.spectral_theory.self_adjoint` | Self-adjoint operators | `fa.spectral_theory.adjoint_operator`, `linalg.symmetric.spectral` | symmetric, squares, linear |
| `fa.spectral_theory.normal_operators` | Normal operators | `fa.spectral_theory.self_adjoint` | vector_norm, product_three, sum_three |
| `fa.spectral_theory.unitary_operators` | Unitary operators | `fa.spectral_theory.normal_operators`, `complex.adv.polar` | vector_norm, double_plus, squares |
| `fa.spectral_theory.symmetric_domain` | Symmetric operators and domain conditions | `fa.spectral_theory.adjoint_operator`, `linalg.func.invariant` | difference, quadratic, grid |
| `fa.spectral_theory.spectral_self_adjoint` | Spectral theorem for bounded self-adjoint operators | `fa.spectral_theory.self_adjoint`, `ra.metric.hilbert` | sum_sq, choose_k, linear |
| `fa.spectral_theory.spectral_normal` | Spectral theorem for normal operators | `fa.spectral_theory.normal_operators` | functions, squares, sum_n |
| `fa.spectral_theory.projection_valued` | Projection-valued measures | `fa.spectral_theory.spectral_self_adjoint` | subsets, choose_k, symmetric |
| `fa.spectral_theory.unbounded_operators` | Unbounded operators | `fa.spectral_theory.adjoint_operator` | linear, vector_norm, double_plus |
| `fa.spectral_theory.stone_theorem` | Stone's theorem | `fa.spectral_theory.projection_valued`, `complex.adv.exponential` | exponential, double_plus, pairs |

### `fa.topological_vs`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `fa.topological_vs.locally_convex` | Locally convex spaces | `ra.metric.banach`, `topo.basics.spaces` | linear, disjoint, choose_k |
| `fa.topological_vs.seminorms` | Seminorms and gauges | `fa.topological_vs.locally_convex` | symmetric, vector_norm, grid |
| `fa.topological_vs.frechet` | Frechet spaces | `fa.topological_vs.seminorms`, `ra.metric.complete` | product_three, sum_n, power |
| `fa.topological_vs.dual_pairs` | Dual pairs | `linalg.func.dual`, `fa.topological_vs.locally_convex` | pairs, functions, grid |
| `fa.topological_vs.weak_topology` | Weak topology | `fa.topological_vs.dual_pairs`, `ra.metric.weak_convergence` | subsets, double_plus, linear |
| `fa.topological_vs.weak_star_topology` | Weak-star topology | `fa.topological_vs.dual_pairs` | functions, pairs, sum_n |
| `fa.topological_vs.alaoglu` | Banach-Alaoglu theorem | `fa.topological_vs.weak_star_topology`, `topo.compact.tychonoff` | double_plus, subsets, product_three |
| `fa.topological_vs.krein_milman` | Krein-Milman theorem | `fa.topological_vs.alaoglu`, `topo.basics.spaces` | choose_k, sum_three, disjoint |
| `fa.topological_vs.extreme_points` | Extreme points and faces | `fa.topological_vs.krein_milman` | difference, choose_k, pairs |
| `fa.topological_vs.reflexive` | Reflexive Banach spaces | `fa.topological_vs.alaoglu`, `ra.metric.banach` | quadratic, functions, subsets |

## Pilot order

1. `fa.topological_vs.locally_convex`
2. `fa.topological_vs.seminorms`
3. `fa.topological_vs.frechet`
4. `fa.topological_vs.dual_pairs`
5. `fa.topological_vs.weak_topology`
6. `fa.topological_vs.weak_star_topology`
7. `fa.topological_vs.alaoglu`
8. `fa.topological_vs.krein_milman`
9. `fa.topological_vs.extreme_points`
10. `fa.topological_vs.reflexive`
