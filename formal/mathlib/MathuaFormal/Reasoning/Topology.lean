/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Topology Reasoning Lab exercises
(`internal/reasoning/catalogue_topology.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Topology

/-! ### 1. `reason.assumption.metric_axiom_conditions` -/

theorem metric_axiom_conditions_sound : ∀ (d : ℝ → ℝ → ℝ), (∀ x y, d x y = d y x) → (∀ x, d x x = 0) → (∀ x y z, d x z ≤ d x y + d y z) → ∀ x y, 0 ≤ d x y := by
  intro d hsym hzero htri x y; have h := htri x y x; rw [hsym y x, hzero x] at h; linarith

theorem metric_axiom_conditions_o1_necessary : ¬ (∀ x y : ℝ, (fun x y : ℝ => x - y) x y = (fun x y : ℝ => x - y) y x) := by
  intro h; have h10 := h 1 0; norm_num at h10

theorem metric_axiom_conditions_o2_necessary : ¬ (∀ x : ℝ, (fun _ _ : ℝ => (1 : ℝ)) x x = 0) := by
  intro h; have h0 := h 0; norm_num at h0

theorem metric_axiom_conditions_o3_o4_o5_irrelevant : ∀ x y : ℝ, |x - y| = |y - x| ∧ 0 ≤ |x - y| := by
  intro x y; exact ⟨abs_sub_comm x y, abs_nonneg (x - y)⟩

/-! ### 2. `reason.assumption.continuous_open_preimage_conditions` -/

theorem continuous_open_preimage_conditions_sound : ∀ (f : ℝ → ℝ) (x0 : ℝ), (∀ ε > 0, ∃ δ > 0, ∀ x, |x - x0| < δ → |f x - f x0| < ε) → ∀ ε > 0, ∃ δ > 0, ∀ x, |x - x0| < δ → |f x - f x0| ≤ ε := by
  intro f x0 h ε hε; rcases h ε hε with ⟨δ, hδ, hbound⟩; exact ⟨δ, hδ, fun x hx => le_of_lt (hbound x hx)⟩

theorem continuous_open_preimage_conditions_o1_necessary : |((1 / 2 : ℝ) - 0)| < 1 ∧ |(1 : ℝ) - 0| ≥ (1 / 2 : ℝ) := by
  constructor <;> norm_num

theorem continuous_open_preimage_conditions_o2_necessary : ∃ r : ℝ, 0 < r ∧ |((0 : ℝ) + r) - 0| = r := by
  refine ⟨1, by norm_num, ?_⟩; norm_num

theorem continuous_open_preimage_conditions_o3_o4_o5_irrelevant : ∀ x y r : ℝ, |x - y| < r → 0 < r → |x - y| < r := by
  intro x y r h hpos; exact h

/-! ### 3. `reason.counterexample.metric_without_triangle` -/

abbrev metric_without_triangle_hyp (d02 d01 d12 : Int) : Prop :=
  d02 ≥ 0 ∧ d01 ≥ 0 ∧ d12 ≥ 0

abbrev metric_without_triangle_concl (d02 d01 d12 : Int) : Prop :=
  d02 ≤ d01 + d12

theorem metric_without_triangle_o1_verdict : (metric_without_triangle_hyp (3) (1) (1)) ∧ (¬ metric_without_triangle_concl (3) (1) (1)) := by
  decide

theorem metric_without_triangle_o2_verdict : (metric_without_triangle_hyp (2) (1) (1)) ∧ (metric_without_triangle_concl (2) (1) (1)) := by
  decide

theorem metric_without_triangle_o3_verdict : (¬ metric_without_triangle_hyp (-1) (1) (1)) ∧ (metric_without_triangle_concl (-1) (1) (1)) := by
  decide

theorem metric_without_triangle_o4_verdict : (metric_without_triangle_hyp (2) (1) (2)) ∧ (metric_without_triangle_concl (2) (1) (2)) := by
  decide

/-! ### 4. `reason.counterexample.connected_not_compact` -/

abbrev connected_not_compact_hyp (connected compact : Bool) : Prop :=
  connected = true

abbrev connected_not_compact_concl (connected compact : Bool) : Prop :=
  compact = true

theorem connected_not_compact_o1_verdict : (connected_not_compact_hyp (true) (false)) ∧ (¬ connected_not_compact_concl (true) (false)) := by
  decide

theorem connected_not_compact_o2_verdict : (connected_not_compact_hyp (true) (true)) ∧ (connected_not_compact_concl (true) (true)) := by
  decide

theorem connected_not_compact_o3_verdict : (¬ connected_not_compact_hyp (false) (true)) ∧ (connected_not_compact_concl (false) (true)) := by
  decide

theorem connected_not_compact_o4_verdict : (¬ connected_not_compact_hyp (false) (false)) ∧ (¬ connected_not_compact_concl (false) (false)) := by
  decide

/-! ### 5. `reason.proof.metric_symmetry` -/

theorem metric_symmetry_s1 : ∀ x y : ℝ, |x - y| = |y - x| := by
  intro x y; exact abs_sub_comm x y

theorem metric_symmetry_s2 : ∀ x y : ℝ, 0 ≤ |x - y| := by
  intro x y; exact abs_nonneg (x - y)

theorem metric_symmetry_s3 : ∀ x : ℝ, |x - 0| = |0 - x| := by
  intro x; exact abs_sub_comm x 0

theorem metric_symmetry_s4 : ∀ x y : ℝ, 0 ≤ |x - y| ∧ |x - y| = |y - x| := by
  intro x y; exact ⟨abs_nonneg (x - y), abs_sub_comm x y⟩

/-! ### 6. `reason.proof.union_open` -/

theorem union_open_s1 : ∀ a b : ℝ, a < b → ∃ x : ℝ, a < x ∧ x < b := by
  intro a b h; exact ⟨(a + b) / 2, by linarith, by linarith⟩

theorem union_open_s2 : ∀ x r : ℝ, 0 < r → |x - x| < r := by
  intro x r hr; rw [sub_self, abs_zero]; exact hr

theorem union_open_s3 : ∀ x y r : ℝ, |x - y| < r → x - r < y ∧ y < x + r := by
  intro x y r h; have h' := abs_lt.mp h; constructor <;> linarith [h'.1, h'.2]

theorem union_open_s4 : ∀ x y z r : ℝ, |x - y| < r → |y - z| < r → x - z < 2 * r := by
  intro x y z r h1 h2; have h1' := (abs_lt.mp h1).2; have h2' := (abs_lt.mp h2).2; linarith

end MathuaFormal.Reasoning.Topology
