# Wave 14 candidate ledger

Status: implemented on 2026-12-21.

Wave 14 adds 50 concepts in the `algebraic_geometry` domain and the `ag` course. Every id was
checked against the existing corpus before installation. The first ten form the pilot review
order.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| algebraic_geometry | university | 50 | 50 | +0 | `ag` |
| **Total** | | | | **+0** | |

## Subdomains

| Subdomain | Concepts |
|---|---:|
| `ag.affine` | 10 |
| `ag.curves` | 10 |
| `ag.local_geometry` | 10 |
| `ag.projective` | 10 |
| `ag.sheaves_schemes` | 10 |

## Candidate concepts

### `ag.affine`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `ag.affine.variety` | Affine algebraic sets | `abstract.rings.polynomial`, `topo.basics.spaces` | monomials_leq, two_linear_affine, linear_affine |
| `ag.affine.zariski` | Zariski topology on affine space | `ag.affine.variety` | closed_subsets_line, line_avoid_roots, affine_points |
| `ag.affine.coordinate_ring` | Coordinate rings of affine varieties | `ag.affine.variety`, `abstract.rings.ideal` | quotient_basis_dim, monomials_exact, linear_affine |
| `ag.affine.nullstellensatz` | Hilbert Nullstellensatz | `ag.affine.coordinate_ring` | two_linear_affine, affine_points, line_avoid_roots |
| `ag.affine.irreducible` | Irreducible varieties and components | `ag.affine.coordinate_ring`, `abstract.rings.prime_ideal` | line_arrangement_components, variety_dim, monomials_exact |
| `ag.affine.morphisms` | Polynomial maps and morphisms | `ag.affine.coordinate_ring`, `cat.basics.category` | poly_maps_fp, composition_degree, affine_points |
| `ag.affine.hypersurface` | Affine hypersurfaces | `ag.affine.variety` | variety_dim, cross_points, monomials_leq |
| `ag.affine.linear_variety` | Linear varieties and affine subspaces | `ag.affine.variety` | solution_dim, linear_affine, two_linear_affine |
| `ag.affine.vanishing_ideal` | Vanishing ideals and ideal-variety correspondence | `ag.affine.nullstellensatz` | interpolation_dim, quotient_basis_dim, monomials_leq |
| `ag.affine.groebner_geometry` | Groebner bases and normal forms | `ag.affine.coordinate_ring`, `abstract.rings.groebner` | quotient_basis_dim, monomials_leq, monomials_exact |

### `ag.curves`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `ag.curves.curve` | Algebraic curves | `ag.projective.projective_variety`, `ag.local_geometry.smooth` | plane_curve_genus, projective_points, bezout_degree |
| `ag.curves.valuations` | Valuations and local rings on curves | `ag.curves.curve`, `ag.local_geometry.local_ring` | vanishing_order_sum, local_ring_dim, branches_count |
| `ag.curves.weil_divisor` | Weil divisors | `ag.curves.curve` | effective_divisor_count, divisor_degree_sum, vanishing_order_sum |
| `ag.curves.cartier_divisor` | Cartier divisors and line bundles | `ag.curves.weil_divisor`, `abstract.rings.localization` | divisor_degree_sum, effective_divisor_count, h0_line_bundle_sum |
| `ag.curves.linear_equivalence` | Linear equivalence and divisor class groups | `ag.curves.weil_divisor` | divisor_degree_sum, effective_divisor_count, canonical_degree |
| `ag.curves.genus` | Genus of a curve | `ag.curves.curve`, `ag.curves.linear_equivalence` | plane_curve_genus, canonical_degree, riemann_roch_l |
| `ag.curves.riemann_roch` | Riemann-Roch theorem | `ag.curves.genus`, `ag.curves.cartier_divisor` | riemann_roch_l, canonical_degree, effective_divisor_count |
| `ag.curves.elliptic` | Elliptic curves as group varieties | `ag.curves.genus`, `ag.curves.riemann_roch` | torsion_points, plane_curve_genus, bezout_degree |
| `ag.curves.differentials` | Canonical divisors and differentials | `ag.curves.riemann_roch` | holomorphic_differentials, canonical_degree, riemann_roch_l |
| `ag.curves.singular_curve` | Singular curves and geometric genus | `ag.curves.genus`, `ag.local_geometry.normalization` | singular_genus, arrangement_singularities, branches_count |

### `ag.local_geometry`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `ag.local_geometry.function_field` | Function fields of varieties | `ag.affine.coordinate_ring`, `ag.affine.irreducible` | variety_dim, monomials_exact, interpolation_dim |
| `ag.local_geometry.rational_map` | Rational maps and birational equivalence | `ag.local_geometry.function_field` | composition_degree, poly_maps_fp, projective_points |
| `ag.local_geometry.blowup` | Blowing up and exceptional divisors | `ag.local_geometry.rational_map`, `ag.affine.variety` | projective_points, blowup_charts, composition_degree |
| `ag.local_geometry.dimension` | Dimension of varieties | `ag.local_geometry.function_field` | variety_dim, solution_dim, local_ring_dim |
| `ag.local_geometry.tangent_space` | Zariski tangent space | `ag.affine.coordinate_ring`, `ag.local_geometry.dimension` | tangent_dim, solution_dim, local_ring_dim |
| `ag.local_geometry.smooth` | Smooth and singular points | `ag.local_geometry.tangent_space` | arrangement_singularities, tangent_dim, cross_points |
| `ag.local_geometry.local_ring` | Local rings of varieties | `ag.local_geometry.tangent_space`, `abstract.rings.local` | local_ring_dim, tangent_dim, vanishing_order_sum |
| `ag.local_geometry.multiplicity` | Intersection multiplicity | `ag.local_geometry.local_ring` | vanishing_order_sum, bezout_degree, arrangement_singularities |
| `ag.local_geometry.normalization` | Normalization of curves and varieties | `ag.local_geometry.smooth`, `abstract.rings.integral_closure` | branches_count, plane_curve_genus, arrangement_singularities |
| `ag.local_geometry.singular_locus` | Singular locus and Jacobian ideal | `ag.local_geometry.smooth`, `ag.local_geometry.multiplicity` | arrangement_singularities, tangent_dim, variety_dim |

### `ag.projective`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `ag.projective.space` | Projective space | `ag.affine.variety`, `topo.basics.spaces` | projective_points, affine_points, line_avoid_roots |
| `ag.projective.charts` | Affine charts of projective space | `ag.projective.space` | affine_points, projective_points, linear_affine |
| `ag.projective.projective_subspaces` | Projective subspaces and incidence | `ag.projective.space` | solution_dim, projective_points, two_linear_affine |
| `ag.projective.homogeneous_ideal` | Homogeneous ideals and graded coordinate rings | `ag.projective.space`, `abstract.rings.ideal` | monomials_exact, quotient_basis_dim, monomials_leq |
| `ag.projective.projective_variety` | Projective varieties | `ag.projective.homogeneous_ideal` | projective_points, closed_subsets_line, linear_affine |
| `ag.projective.homogenization` | Homogenization and dehomogenization | `ag.projective.projective_variety` | homogenized_monomials, projective_points, line_avoid_roots |
| `ag.projective.bezout` | Bezout theorem | `ag.projective.projective_variety` | bezout_degree, composition_degree, projective_points |
| `ag.projective.segre` | Segre embeddings | `ag.projective.space`, `ag.projective.homogeneous_ideal` | segre_ambient, affine_points, monomials_exact |
| `ag.projective.veronese` | Veronese embeddings | `ag.projective.space`, `ag.projective.homogeneous_ideal` | veronese_ambient, monomials_exact, projective_points |
| `ag.projective.quadrics` | Conics and quadrics | `ag.projective.projective_variety`, `abstract.rings.polynomial` | quadratic_monomials, projective_points, bezout_degree |

### `ag.sheaves_schemes`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `ag.sheaves_schemes.presheaf` | Presheaves on topological spaces | `cat.functors.contravariant`, `topo.basics.open_closed` | discrete_sheaf_sections, constant_stalk, monomials_exact |
| `ag.sheaves_schemes.sheaf` | Sheaves and gluing | `ag.sheaves_schemes.presheaf` | discrete_sheaf_sections, sheaf_gluing_count, fiber_product_points_fq |
| `ag.sheaves_schemes.stalks` | Stalks and germs | `ag.sheaves_schemes.sheaf` | constant_stalk, vanishing_order_sum, local_ring_dim |
| `ag.sheaves_schemes.sheafification` | Sheafification | `ag.sheaves_schemes.stalks` | sheaf_gluing_count, constant_stalk, discrete_sheaf_sections |
| `ag.sheaves_schemes.ringed_space` | Ringed spaces | `ag.sheaves_schemes.sheaf`, `topo.basics.spaces` | ringed_space_sections, discrete_sheaf_sections, quotient_basis_dim |
| `ag.sheaves_schemes.spec` | Spectrum of a ring | `abstract.rings.prime_ideal`, `cat.basics.category` | spec_prime_factors, affine_points, closed_subsets_line |
| `ag.sheaves_schemes.scheme` | Schemes and affine schemes | `ag.sheaves_schemes.spec`, `ag.sheaves_schemes.ringed_space` | scheme_points_fq, projective_points, affine_points |
| `ag.sheaves_schemes.fiber_product` | Fiber products of schemes | `ag.sheaves_schemes.scheme`, `cat.limits.pullback` | fiber_product_points_fq, affine_points, projective_points |
| `ag.sheaves_schemes.coherent_sheaves` | Coherent sheaves | `ag.sheaves_schemes.scheme`, `abstract.rings.noetherian` | h0_line_bundle_sum, cohomology_h0_p1, monomials_leq |
| `ag.sheaves_schemes.sheaf_cohomology` | Sheaf cohomology | `ag.sheaves_schemes.coherent_sheaves`, `ag.curves.cartier_divisor` | cohomology_h0_p1, cohomology_h1_p1, h0_line_bundle_sum |

## Pilot order

1. `ag.affine.variety`
2. `ag.affine.zariski`
3. `ag.affine.coordinate_ring`
4. `ag.affine.nullstellensatz`
5. `ag.affine.irreducible`
6. `ag.affine.morphisms`
7. `ag.affine.hypersurface`
8. `ag.affine.linear_variety`
9. `ag.affine.vanishing_ideal`
10. `ag.affine.groebner_geometry`
