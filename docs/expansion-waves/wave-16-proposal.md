# Wave 16 proposal

Status: implemented on 2026-12-21.

Wave 16 raises the corpus from 3,230 to 3,280 concepts and creates the Differential Geometry and Lie
Theory domain, `differential_geometry`, with one university course, `diffgeo`.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| differential_geometry | university | 0 | 50 | +50 | `diffgeo` |
| **Total** | | | | **+50** | |

## Why Differential Geometry and Lie Theory

Differential geometry and Lie theory connect the coordinate calculus in `calc3`, the manifold
material in `topology` and the multilinear algebra in `linear_algebra` to the global geometry
used in mathematical physics. The existing corpus teaches differential forms, Christoffel symbols,
the Riemann tensor, connection forms, geodesics, minimal surfaces, tangent bundles and flows as
coordinate calculations. It does not develop smooth manifolds intrinsically, Riemannian geometry,
curvature comparison, vector and principal bundles or Lie groups and Lie algebras.

The new domain builds on those coordinate and topological prerequisites without repeating them.
Its lessons treat smooth atlases, intrinsic tangent and cotangent constructions, metrics,
connections, curvature, characteristic classes and Lie theory as global objects.

## Subdomains

The planned wave had five ten-concept topics. Lie theory spans two MSC codes, so the Lie topic is
recorded as two five-concept subdomains, `diffgeo.lie` for Lie groups and `diffgeo.lie_algebras`
for Lie algebras and root systems. The other four topics stay at ten concepts each, for six
subdomains and 50 concepts in total.

1. `diffgeo.manifolds` - smooth atlases and transitions, smooth maps, tangent maps, immersions
   and submersions, submanifolds, smooth partitions of unity, cotangent bundle, tensor bundles,
   Lie derivative and Frobenius theorem.
2. `diffgeo.riemannian` - Riemannian metrics, musical isomorphisms, length and distance,
   Levi-Civita connection, parallel transport, geodesics, exponential map, normal coordinates,
   metric completeness and Hopf-Rinow.
3. `diffgeo.curvature` - curvature tensor, sectional, Ricci and scalar curvature, Bianchi
   identities, Jacobi fields, second fundamental form, minimal submanifolds, Gauss-Bonnet and
   comparison theorems with Bonnet-Myers.
4. `diffgeo.bundles` - vector bundles, sections and frames, principal G-bundles, associated
   bundles, Ehresmann connections, curvature forms, holonomy, characteristic classes intro,
   Chern classes and the Euler class.
5. `diffgeo.lie` - matrix Lie groups, abstract Lie groups, exponential map, Lie group
   homomorphisms and Lie's three theorems.
6. `diffgeo.lie_algebras` - Lie algebras and bracket, Baker-Campbell-Hausdorff, adjoint
   representation, Killing form and semisimple algebras, root systems and Cartan matrices.

## Prerequisites and overlap boundary

The domain is anchored in `topo.diff.tangent_bundle`, `topo.manifolds.boundary`,
`calc.vec.differential_form`, `calc.vec.christoffel`, `calc.vec.covariant_derivative`,
`calc.vec.riemann_tensor`, `calc.vec.connection_form`, `linalg.ml.bilinear_rank`,
`abstract.group.def` and `abstract.rep.representation`. Coordinate differential forms, wedge
products, the exterior derivative, Christoffel symbols, the Riemann tensor, connection forms,
geodesics and minimal surfaces stay in `calc3`; the new domain starts at intrinsic manifolds,
Riemannian structures, bundles and Lie theory.

## Quality gates

- 50 concepts split across the six recorded subdomains (10, 10, 10, 10, 5 and 5).
- Three section-aligned numeric families per concept, 150 families in total across 23 used
  reusable numeric kinds.
- At least five distinct questions per ordinal in twelve draws and a recorded variety floor.
- Independent fact-based recomputation of every answer.
- A lesson over 1 KB with one H1, three aligned H2 sections, a theorem, a proof, a worked
  example, a counterexample and a common-mistake section.
- A three-entry knowledge-point shard with nine subgoals.
- A unique lesson-ledger row and a deliberate course target set that reaches all 50 concepts.
- Encompasses coverage at or above the 50 percent floor through new enrichment links.
- No baseline exemption. The post-Stage-1 3,030-concept additive baseline stays frozen.
- Mastery band width stays 3.

## Review order

The first ten are the smooth manifold foundation:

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

## Alternatives considered

**Extend `calc3` only.** Adding more coordinate calculations would not deliver intrinsic
manifolds, global Riemannian geometry or Lie theory. The new domain keeps the coordinate
prerequisites in `calc3` and adds a distinct global theory.

**Keep Lie theory in one subdomain.** A single `diffgeo.lie` subdomain would merge Lie groups
and Lie algebras under one MSC code, while the ledger records Wave 16 under MSC 22 and MSC 17
separately. Splitting the topic into two five-concept subdomains keeps the ledger mapping
unambiguous and preserves the total of 50 concepts.

**Add 100 concepts now.** A 100-concept first wave would double the review load before the new
domain has a measured defect record. The 50-concept contract is retained.
