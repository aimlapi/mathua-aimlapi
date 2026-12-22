/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 proof-band lesson verification (`MathuaFormal.Lessons.ProofBand`).
Formalizes key theorem statements and counterexamples taught in proof-band
lessons across `real_analysis`, `abstract_algebra` and `topology`.
-/
import Mathlib.Topology.Compactness.Compact
import Mathlib.Topology.Separation.Hausdorff
import Mathlib.Topology.Instances.Real.Lemmas
import Mathlib.Data.Rat.Floor
import Mathlib.Algebra.Group.Basic
import Mathlib.Algebra.Ring.Basic
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.NormNum

open Set Filter Topology

namespace MathuaFormal.Lessons.ProofBand

/-! ### 1. `ra.order.archimedean` -/

theorem archimedean_nat_gt (x : ℝ) : ∃ n : ℕ, x < (n : ℝ) :=
  exists_nat_gt x

theorem archimedean_inv_small (ε : ℝ) (hε : 0 < ε) :
    ∃ n : ℕ, (1 : ℝ) / ((n : ℝ) + 1) < ε := by
  rcases exists_nat_gt (1 / ε) with ⟨n, hn⟩
  refine ⟨n, ?_⟩
  rw [div_lt_iff₀ (by positivity)]
  have h1 : 1 < (n : ℝ) * ε := (div_lt_iff₀ hε).mp hn
  nlinarith

/-! ### 2. `ra.order.density` -/

theorem rationals_dense_in_reals (x y : ℝ) (hxy : x < y) :
    ∃ q : ℚ, x < (q : ℝ) ∧ (q : ℝ) < y :=
  exists_rat_btwn hxy

/-! ### 3. `abstract.group.def` -/

theorem group_identity_unique {G : Type*} [Group G] (e : G)
    (he : ∀ a : G, e * a = a) : e = 1 := by
  simpa using he 1

theorem group_inverse_unique {G : Type*} [Group G] (a b : G)
    (hb : a * b = 1) : b = a⁻¹ :=
  eq_inv_of_mul_eq_one_right hb

theorem group_left_cancel {G : Type*} [Group G] (a b c : G)
    (h : a * b = a * c) : b = c :=
  mul_left_cancel h

/-! ### 4. `abstract.rings.def` -/

theorem ring_zero_mul_and_neg_mul {R : Type*} [Ring R] (a b : R) :
    (0 : R) * a = 0 ∧ (-a) * (-b) = a * b :=
  ⟨zero_mul a, neg_mul_neg a b⟩

theorem ring_trivial_iff_one_eq_zero {R : Type*} [Ring R] :
    (1 : R) = 0 ↔ ∀ x : R, x = 0 := by
  constructor
  · intro h10 x
    calc x = 1 * x := (one_mul x).symm
      _ = 0 * x := by rw [h10]
      _ = 0 := zero_mul x
  · intro hAll
    exact hAll 1

/-! ### 5. `topo.compact` -/

theorem compact_continuous_image {X Y : Type*} [TopologicalSpace X] [TopologicalSpace Y]
    {K : Set X} (hK : IsCompact K) {f : X → Y} (hf : Continuous f) :
    IsCompact (f '' K) :=
  hK.image hf

theorem compact_closed_subset {X : Type*} [TopologicalSpace X] [CompactSpace X]
    {F : Set X} (hF : IsClosed F) :
    IsCompact F :=
  hF.isCompact

/-! ### 6. `topo.hausdorff` -/

theorem hausdorff_compact_is_closed {X : Type*} [TopologicalSpace X] [T2Space X]
    {K : Set X} (hK : IsCompact K) :
    IsClosed K :=
  hK.isClosed

theorem hausdorff_limit_unique {X : Type*} [TopologicalSpace X] [T2Space X]
    (a : ℕ → X) (x y : X)
    (hx : Tendsto a atTop (nhds x)) (hy : Tendsto a atTop (nhds y)) :
    x = y :=
  tendsto_nhds_unique hx hy

end MathuaFormal.Lessons.ProofBand
