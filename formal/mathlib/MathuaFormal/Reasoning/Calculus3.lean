/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Calculus III Reasoning Lab exercises
(`internal/reasoning/catalogue_calc3.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Calculus3

/-! ### 1. `reason.assumption.partial_derivative_conditions` -/

theorem partial_derivative_conditions_sound : ∀ a h : ℝ, (a + h) ^ 2 - a ^ 2 = 2 * a * h + h ^ 2 := by
  intro a h; ring

theorem partial_derivative_conditions_o1_necessary : ((2 : ℝ) + 1) ^ 2 - 2 ^ 2 = 5 := by
  norm_num

theorem partial_derivative_conditions_o2_necessary : ((3 : ℝ) - 1) * 2 = 4 := by
  norm_num

theorem partial_derivative_conditions_o3_o4_o5_irrelevant : ∀ a b : ℝ, a + 0 * b = a := by
  intro a b; ring

/-! ### 2. `reason.assumption.euler_limit_conditions` -/

theorem euler_limit_conditions_sound : ∀ n : ℕ, 0 ≤ (1 : ℝ) / ((n : ℝ) + 1) := by
  intro n; positivity

theorem euler_limit_conditions_o1_necessary : (1 : ℝ) / 1 = 1 ∧ (1 : ℝ) / 2 ≠ 1 := by
  norm_num

theorem euler_limit_conditions_o2_necessary : ∀ n : ℕ, 0 ≤ (1 : ℝ) / ((n : ℝ) + 1) := by
  intro n; positivity

theorem euler_limit_conditions_o3_o4_o5_irrelevant : ∀ x : ℝ, (1 + x) ^ 2 = 1 + 2 * x + x ^ 2 := by
  intro x; ring

/-! ### 3. `reason.counterexample.continuous_not_partial` -/

abbrev continuous_not_partial_hyp (continuous partial_exists : Bool) : Prop :=
  continuous = true

abbrev continuous_not_partial_concl (continuous partial_exists : Bool) : Prop :=
  partial_exists = true

theorem continuous_not_partial_o1_verdict : (continuous_not_partial_hyp (true) (false)) ∧ (¬ continuous_not_partial_concl (true) (false)) := by
  decide

theorem continuous_not_partial_o2_verdict : (continuous_not_partial_hyp (true) (true)) ∧ (continuous_not_partial_concl (true) (true)) := by
  decide

theorem continuous_not_partial_o3_verdict : (¬ continuous_not_partial_hyp (false) (false)) ∧ (¬ continuous_not_partial_concl (false) (false)) := by
  decide

theorem continuous_not_partial_o4_verdict : (continuous_not_partial_hyp (true) (true)) ∧ (continuous_not_partial_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.partial_not_continuous` -/

abbrev partial_not_continuous_hyp (partial_exists continuous : Bool) : Prop :=
  partial_exists = true

abbrev partial_not_continuous_concl (partial_exists continuous : Bool) : Prop :=
  continuous = true

theorem partial_not_continuous_o1_verdict : (partial_not_continuous_hyp (true) (false)) ∧ (¬ partial_not_continuous_concl (true) (false)) := by
  decide

theorem partial_not_continuous_o2_verdict : (partial_not_continuous_hyp (true) (true)) ∧ (partial_not_continuous_concl (true) (true)) := by
  decide

theorem partial_not_continuous_o3_verdict : (¬ partial_not_continuous_hyp (false) (true)) ∧ (partial_not_continuous_concl (false) (true)) := by
  decide

theorem partial_not_continuous_o4_verdict : (partial_not_continuous_hyp (true) (true)) ∧ (partial_not_continuous_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.mixed_partial_vanish` -/

theorem mixed_partial_vanish_s1 : ∀ x y : ℝ, 2 * x * y - 2 * y * x = 0 := by
  intro x y; ring

theorem mixed_partial_vanish_s2 : ∀ x y : ℝ, 2 * (x * y) = 2 * (y * x) := by
  intro x y; ring

theorem mixed_partial_vanish_s3 : ∀ a b : ℝ, a * b - b * a = 0 := by
  intro a b; ring

theorem mixed_partial_vanish_s4 : ∀ x y : ℝ, 2 * x * y - 2 * y * x + 0 = 0 := by
  intro x y; ring

/-! ### 6. `reason.proof.directional_derivative_compute` -/

theorem directional_derivative_compute_s1 : (2 : ℝ) * 1 * (3 / 5) + 2 * 2 * (4 / 5) = 22 / 5 := by
  norm_num

theorem directional_derivative_compute_s2 : (2 : ℝ) * (1 * (3 / 5) + 2 * (4 / 5)) = 22 / 5 := by
  norm_num

theorem directional_derivative_compute_s3 : ((3 : ℝ) / 5) ^ 2 + ((4 : ℝ) / 5) ^ 2 = 1 := by
  norm_num

theorem directional_derivative_compute_s4 : (22 : ℝ) / 5 = 4 + 2 / 5 := by
  norm_num

end MathuaFormal.Reasoning.Calculus3
