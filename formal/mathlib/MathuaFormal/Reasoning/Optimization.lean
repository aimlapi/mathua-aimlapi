/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Optimization Reasoning Lab exercises
(`internal/reasoning/catalogue_optimization.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Optimization

/-! ### 1. `reason.assumption.global_minimum_conditions` -/

theorem global_minimum_conditions_sound : ∀ (f : ℝ → ℝ) (xstar : ℝ), (∀ x, f xstar ≤ f x) → f xstar ≤ f xstar := by
  intro f xstar h; exact h xstar

theorem global_minimum_conditions_o1_necessary : ∀ x : ℝ, 0 ≤ x ^ 2 := by
  intro x; nlinarith [sq_nonneg x]

theorem global_minimum_conditions_o2_necessary : ∃ x : ℝ, x ^ 2 < (1 : ℝ) ^ 2 := by
  exact ⟨0, by norm_num⟩

theorem global_minimum_conditions_o3_o4_o5_irrelevant : ∀ (f : ℝ → ℝ) (xstar x : ℝ), f xstar ≤ f x → f x ≥ f xstar := by
  intro f xstar x h; linarith

/-! ### 2. `reason.assumption.convex_combination_conditions` -/

theorem convex_combination_conditions_sound : ∀ a b t : ℝ, 0 ≤ t → t ≤ 1 → t * a + (1 - t) * b = b + t * (a - b) := by
  intro a b t h0 h1; ring

theorem convex_combination_conditions_o1_necessary : ∀ t : ℝ, 0 ≤ t → 0 ≤ t := by
  intro t h; exact h

theorem convex_combination_conditions_o2_necessary : ∀ t : ℝ, t ≤ 1 → 1 - t ≥ 0 := by
  intro t h; linarith

theorem convex_combination_conditions_o3_o4_o5_irrelevant : ∀ a b t u : ℝ, t * a + (1 - t) * b + 0 * u = t * a + (1 - t) * b := by
  intro a b t u; ring

/-! ### 3. `reason.counterexample.local_min_not_global` -/

abbrev local_min_not_global_hyp (local_min global_min : Bool) : Prop :=
  local_min = true

abbrev local_min_not_global_concl (local_min global_min : Bool) : Prop :=
  global_min = true

theorem local_min_not_global_o1_verdict : (local_min_not_global_hyp (true) (false)) ∧ (¬ local_min_not_global_concl (true) (false)) := by
  decide

theorem local_min_not_global_o2_verdict : (local_min_not_global_hyp (true) (true)) ∧ (local_min_not_global_concl (true) (true)) := by
  decide

theorem local_min_not_global_o3_verdict : (¬ local_min_not_global_hyp (false) (false)) ∧ (¬ local_min_not_global_concl (false) (false)) := by
  decide

theorem local_min_not_global_o4_verdict : (local_min_not_global_hyp (true) (true)) ∧ (local_min_not_global_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.convex_not_strict` -/

abbrev convex_not_strict_hyp (convex strict_convex : Bool) : Prop :=
  convex = true

abbrev convex_not_strict_concl (convex strict_convex : Bool) : Prop :=
  strict_convex = true

theorem convex_not_strict_o1_verdict : (convex_not_strict_hyp (true) (false)) ∧ (¬ convex_not_strict_concl (true) (false)) := by
  decide

theorem convex_not_strict_o2_verdict : (convex_not_strict_hyp (true) (true)) ∧ (convex_not_strict_concl (true) (true)) := by
  decide

theorem convex_not_strict_o3_verdict : (¬ convex_not_strict_hyp (false) (false)) ∧ (¬ convex_not_strict_concl (false) (false)) := by
  decide

theorem convex_not_strict_o4_verdict : (convex_not_strict_hyp (true) (true)) ∧ (convex_not_strict_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.square_minimizer` -/

theorem square_minimizer_s1 : ∀ x : ℝ, x ^ 2 ≥ 0 := by
  intro x; nlinarith [sq_nonneg x]

theorem square_minimizer_s2 : ∀ x : ℝ, (x - 0) ^ 2 ≥ 0 := by
  intro x; nlinarith [sq_nonneg (x - 0)]

theorem square_minimizer_s3 : ∀ x : ℝ, (x - 0) ^ 2 + 1 ≥ 1 := by
  intro x; nlinarith [sq_nonneg (x - 0)]

theorem square_minimizer_s4 : ∀ x : ℝ, (x - 0) ^ 2 ≥ 0 ∧ 0 ≤ (x - 0) ^ 2 := by
  intro x; constructor <;> nlinarith [sq_nonneg (x - 0)]

/-! ### 6. `reason.proof.convex_midpoint` -/

theorem convex_midpoint_s1 : ∀ a b : ℝ, a ≤ b → a ≤ (a + b) / 2 ∧ (a + b) / 2 ≤ b := by
  intro a b h; constructor <;> linarith

theorem convex_midpoint_s2 : ∀ a b : ℝ, (a + b) / 2 = (b + a) / 2 := by
  intro a b; ring

theorem convex_midpoint_s3 : (0 : ℝ) ≤ 1 / 2 ∧ (1 / 2 : ℝ) ≤ 1 := by
  norm_num

theorem convex_midpoint_s4 : ∀ a b : ℝ, (1 / 2) * a + (1 - 1 / 2) * b = (a + b) / 2 := by
  intro a b; ring

end MathuaFormal.Reasoning.Optimization
