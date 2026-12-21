# Wave 16 candidate ledger

Status: implemented on 2026-12-21.

Wave 16 adds 50 concepts in the `differential_geometry` domain and the `diffgeo` course. Every id was checked
against the existing corpus before installation. The first ten form the pilot review order.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| differential_geometry | university | 50 | 50 | +0 | `diffgeo` |
| **Total** | | | | **+0** | |

## Subdomains

| Subdomain | Concepts |
|---|---:|
| `diffgeo.bundles` | 10 |
| `diffgeo.curvature` | 10 |
| `diffgeo.lie` | 5 |
| `diffgeo.lie_algebras` | 5 |
| `diffgeo.manifolds` | 10 |
| `diffgeo.riemannian` | 10 |

## Candidate concepts

### `diffgeo.bundles`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.bundles.vector_bundles` | Vector bundles | `diffgeo.manifolds.tangent_map`, `diffgeo.manifolds.cotangent_bundle` | linear, product_three, grid |
| `diffgeo.bundles.sections_frames` | Sections and local frames | `diffgeo.bundles.vector_bundles` | functions, grid, sum_three |
| `diffgeo.bundles.principal` | Principal G-bundles | `diffgeo.bundles.vector_bundles`, `abstract.group.quotient_group` | grid, pairs, disjoint |
| `diffgeo.bundles.associated` | Associated bundles and representations | `diffgeo.bundles.principal`, `abstract.rep.representation` | product_three, linear, sum_three |
| `diffgeo.bundles.connection` | Ehresmann connections on principal bundles | `diffgeo.bundles.principal`, `diffgeo.manifolds.tangent_map` | difference, linear, pairs |
| `diffgeo.bundles.curvature_form` | Curvature forms on bundles | `diffgeo.bundles.connection`, `calc.vec.connection_form` | grid, skew_dim, sum_three |
| `diffgeo.bundles.holonomy` | Holonomy of connections | `diffgeo.riemannian.parallel_transport`, `diffgeo.bundles.curvature_form` | linear, vector_norm, pairs |
| `diffgeo.bundles.characteristic_classes` | Characteristic classes introduction | `diffgeo.bundles.principal`, `cat.functors.functor` | subsets, choose_k, pairs |
| `diffgeo.bundles.chern_classes` | Chern classes and Chern-Weil theory | `diffgeo.bundles.characteristic_classes`, `diffgeo.bundles.curvature_form`, `complex.adv.analytic` | sum_n, grid, power |
| `diffgeo.bundles.euler_class` | Euler class and Gauss-Bonnet | `diffgeo.bundles.characteristic_classes`, `diffgeo.curvature.gauss_bonnet` | disjoint, choose_k, quadratic |

### `diffgeo.curvature`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.curvature.tensor` | Curvature tensor on a manifold | `diffgeo.riemannian.levi_civita`, `calc.vec.riemann_tensor` | riemann_components, quadratic, skew_dim |
| `diffgeo.curvature.sectional` | Sectional curvature | `diffgeo.curvature.tensor`, `linalg.ml.bilinear_rank` | quadratic, symmetric, grid |
| `diffgeo.curvature.ricci` | Ricci curvature | `diffgeo.curvature.tensor` | symmetric, riemann_components, linear |
| `diffgeo.curvature.scalar` | Scalar curvature | `diffgeo.curvature.ricci` | riemann_components, grid, sum_n |
| `diffgeo.curvature.bianchi` | Bianchi identities | `diffgeo.curvature.tensor`, `calc.vec.identities` | sum_three, pairs, skew_dim |
| `diffgeo.curvature.jacobi` | Jacobi fields | `diffgeo.riemannian.geodesics`, `diffgeo.curvature.tensor` | linear, quadratic, vector_norm |
| `diffgeo.curvature.second_fundamental` | Second fundamental form | `diffgeo.manifolds.immersions_submersions`, `diffgeo.riemannian.metric` | grid, symmetric, pairs |
| `diffgeo.curvature.minimal` | Minimal submanifolds and mean curvature | `diffgeo.curvature.second_fundamental`, `calc.vec.minimal_surface` | sum_n, vector_norm, quadratic |
| `diffgeo.curvature.gauss_bonnet` | Gauss-Bonnet theorem | `diffgeo.curvature.sectional`, `calc.vec.greens_theorem`, `topo.diff.degree` | sum_n, disjoint, riemann_components |
| `diffgeo.curvature.comparison` | Comparison theorems and Bonnet-Myers | `diffgeo.curvature.jacobi`, `diffgeo.curvature.ricci`, `topo.compact` | choose_k, sum_sq, grid |

### `diffgeo.lie`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.lie.matrix_groups` | Matrix Lie groups | `abstract.group.def`, `linalg.matrix.concept`, `diffgeo.manifolds.smooth_atlas` | skew_dim, symmetric, grid |
| `diffgeo.lie.groups` | Abstract Lie groups | `diffgeo.lie.matrix_groups`, `topo.basics.spaces` | grid, pairs, linear |
| `diffgeo.lie.exponential_group` | Exponential map of a Lie group | `diffgeo.lie.groups`, `diffgeo.lie.algebras` | exponential, power, sum_n |
| `diffgeo.lie.homomorphisms` | Lie group homomorphisms and Lie functor | `diffgeo.lie.groups`, `diffgeo.lie.algebras`, `cat.functors.functor` | functions, pairs, linear |
| `diffgeo.lie.lies_theorems` | Lie's three theorems | `diffgeo.lie.homomorphisms`, `diffgeo.lie.algebras` | functions, grid, subsets |

### `diffgeo.lie_algebras`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.lie.algebras` | Lie algebras and Lie bracket | `diffgeo.lie.matrix_groups`, `abstract.group.def` | skew_dim, binom_small, sum_three |
| `diffgeo.lie.bch` | Baker-Campbell-Hausdorff formula | `diffgeo.lie.exponential_group`, `diffgeo.lie.algebras` | sum_three, pairs, product_three |
| `diffgeo.lie.adjoint` | Adjoint and coadjoint representations | `diffgeo.lie.algebras`, `abstract.rep.representation` | linear, grid, pairs |
| `diffgeo.lie.killing_form` | Killing form and semisimple Lie algebras | `diffgeo.lie.adjoint`, `diffgeo.lie.algebras` | symmetric, grid, vector_norm |
| `diffgeo.lie.root_systems` | Root systems and Cartan matrices | `diffgeo.lie.killing_form`, `linalg.eigen.concept` | pairs, skew_dim, choose_k |

### `diffgeo.manifolds`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.manifolds.smooth_atlas` | Smooth atlases and transition maps | `topo.diff.tangent_bundle`, `topo.manifolds.boundary` | grid, functions, difference |
| `diffgeo.manifolds.smooth_maps` | Smooth maps and diffeomorphisms | `diffgeo.manifolds.smooth_atlas`, `topo.diff.degree` | functions, pairs, squares |
| `diffgeo.manifolds.tangent_map` | Tangent maps and differentials | `diffgeo.manifolds.smooth_maps`, `calc.vec.parametric_derivative` | linear, vector_norm, pairs |
| `diffgeo.manifolds.immersions_submersions` | Immersions and submersions | `diffgeo.manifolds.tangent_map`, `calc.multi.inverse_function`, `topo.diff.transversality` | rank_index, difference, grid |
| `diffgeo.manifolds.submanifolds` | Embedded submanifolds and level sets | `diffgeo.manifolds.immersions_submersions`, `calc.multi.implicit_function` | difference, quadratic, grid |
| `diffgeo.manifolds.partitions_unity` | Smooth partitions of unity | `diffgeo.manifolds.smooth_atlas`, `topo.diff.tubular`, `topo.compact` | subsets, sum_n, choose_k |
| `diffgeo.manifolds.cotangent_bundle` | Cotangent bundle | `diffgeo.manifolds.tangent_map`, `calc.vec.differential_form` | grid, linear, pairs |
| `diffgeo.manifolds.tensor_forms` | Tensor bundles and differential forms | `diffgeo.manifolds.cotangent_bundle`, `linalg.ml.tensor_space`, `calc.vec.pullback` | product_three, grid, symmetric |
| `diffgeo.manifolds.lie_derivative` | Lie derivative and flows | `diffgeo.manifolds.tangent_map`, `topo.diff.flow` | linear, vector_norm, sum_n |
| `diffgeo.manifolds.frobenius` | Frobenius theorem and distributions | `diffgeo.manifolds.lie_derivative`, `calc.vec.closed_exact`, `topo.diff.transversality` | choose_k, difference, grid |

### `diffgeo.riemannian`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `diffgeo.riemannian.metric` | Riemannian metrics | `diffgeo.manifolds.cotangent_bundle`, `linalg.ml.bilinear_rank` | symmetric, grid, vector_norm |
| `diffgeo.riemannian.musical_iso` | Musical isomorphisms | `diffgeo.riemannian.metric` | pairs, functions, vector_norm |
| `diffgeo.riemannian.length_distance` | Length and distance | `diffgeo.riemannian.metric`, `calc.vec.arc_length` | sum_n, linear, quadratic |
| `diffgeo.riemannian.levi_civita` | Levi-Civita connection | `diffgeo.riemannian.metric`, `calc.vec.christoffel`, `calc.vec.covariant_derivative` | grid, symmetric, linear |
| `diffgeo.riemannian.parallel_transport` | Parallel transport | `diffgeo.riemannian.levi_civita`, `topo.diff.flow` | linear, vector_norm, pairs |
| `diffgeo.riemannian.geodesics` | Geodesics on Riemannian manifolds | `diffgeo.riemannian.parallel_transport`, `calc.vec.geodesic` | sum_sq, quadratic, vector_norm |
| `diffgeo.riemannian.exponential_map` | Exponential map of a Riemannian manifold | `diffgeo.riemannian.geodesics`, `calc.multi.inverse_function` | exponential, power, double_plus |
| `diffgeo.riemannian.normal_coordinates` | Normal coordinates and Gauss lemma | `diffgeo.riemannian.exponential_map`, `diffgeo.riemannian.metric` | linear, quadratic, grid |
| `diffgeo.riemannian.completeness` | Metric completeness of Riemannian manifolds | `diffgeo.riemannian.length_distance`, `ra.metric.complete` | subsets, sum_n, choose_k |
| `diffgeo.riemannian.hopf_rinow` | Hopf-Rinow theorem | `diffgeo.riemannian.completeness`, `diffgeo.riemannian.normal_coordinates`, `topo.compact` | choose_k, disjoint, grid |

## Pilot order

1. `diffgeo.manifolds.smooth_atlas`
2. `diffgeo.manifolds.smooth_maps`
3. `diffgeo.manifolds.tangent_map`
4. `diffgeo.manifolds.immersions_submersions`
5. `diffgeo.manifolds.submanifolds`
6. `diffgeo.manifolds.partitions_unity`
7. `diffgeo.manifolds.cotangent_bundle`
8. `diffgeo.manifolds.tensor_forms`
9. `diffgeo.manifolds.lie_derivative`
10. `diffgeo.manifolds.frobenius`
