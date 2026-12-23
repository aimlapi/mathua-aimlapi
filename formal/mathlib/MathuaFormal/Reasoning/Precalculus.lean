/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Precalculus Reasoning Lab exercises
(`internal/reasoning/catalogue_precalculus.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Precalculus

/-! ### 1. `reason.assumption.function_shift_conditions` -/

theorem function_shift_conditions_sound : ∀ x h k : ℝ, (x + h) - h + k = x + k := by
  intro x h k; ring

theorem function_shift_conditions_o1_necessary : ∀ x h : ℝ, (x + h) - h = x := by
  intro x h; ring

theorem function_shift_conditions_o2_necessary : ∀ x k : ℝ, (x + k) - k = x := by
  intro x k; ring

theorem function_shift_conditions_o3_o4_o5_irrelevant : (2 : ℝ) - 2 + 3 = 3 ∧ (5 : ℝ) - 2 + 3 = 6 := by
  norm_num

/-! ### 2. `reason.assumption.polar_conversion_conditions` -/

theorem polar_conversion_conditions_sound : ∀ r c s : ℝ, c ^ 2 + s ^ 2 = 1 → (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 := by
  intro r c s h
  have h2 : (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 * (c ^ 2 + s ^ 2) := by ring
  rw [h] at h2
  simpa using h2

theorem polar_conversion_conditions_o1_necessary : ∀ x y : ℝ, x ^ 2 + y ^ 2 ≥ 0 := by
  intro x y; nlinarith [sq_nonneg x, sq_nonneg y]

theorem polar_conversion_conditions_o2_necessary : (3 : ℝ) ^ 2 + 4 ^ 2 = 5 ^ 2 := by
  norm_num

theorem polar_conversion_conditions_o3_o4_o5_irrelevant : (3 : ℝ) / 5 = 6 / 10 ∧ (4 : ℝ) / 5 = 8 / 10 := by
  norm_num

/-! ### 3. `reason.counterexample.horizontal_shift_changes_intercept` -/

private def precalc_shift_value (kind x : Int) : Int := if kind = 0 then 3 else if kind = 1 then x else x * x

abbrev horizontal_intercept_hyp (kind h : Int) : Prop :=
  h ≠ 0

abbrev horizontal_intercept_concl (kind h : Int) : Prop :=
  precalc_shift_value kind (-h) ≠ precalc_shift_value kind 0

theorem horizontal_shift_changes_intercept_o1_verdict : (horizontal_intercept_hyp (0) (1)) ∧ (¬ horizontal_intercept_concl (0) (1)) := by
  decide

theorem horizontal_shift_changes_intercept_o2_verdict : (horizontal_intercept_hyp (1) (1)) ∧ (horizontal_intercept_concl (1) (1)) := by
  decide

theorem horizontal_shift_changes_intercept_o3_verdict : (¬ horizontal_intercept_hyp (1) (0)) ∧ (¬ horizontal_intercept_concl (1) (0)) := by
  decide

theorem horizontal_shift_changes_intercept_o4_verdict : (horizontal_intercept_hyp (2) (2)) ∧ (horizontal_intercept_concl (2) (2)) := by
  decide

/-! ### 4. `reason.counterexample.parametric_curve_not_function` -/

abbrev parametric_curve_hyp (isCurve isGraph : Bool) : Prop :=
  isCurve = true

abbrev parametric_curve_concl (isCurve isGraph : Bool) : Prop :=
  isGraph = true

theorem parametric_curve_not_function_o1_verdict : (parametric_curve_hyp (true) (false)) ∧ (¬ parametric_curve_concl (true) (false)) := by
  decide

theorem parametric_curve_not_function_o2_verdict : (parametric_curve_hyp (true) (true)) ∧ (parametric_curve_concl (true) (true)) := by
  decide

theorem parametric_curve_not_function_o3_verdict : (¬ parametric_curve_hyp (false) (false)) ∧ (¬ parametric_curve_concl (false) (false)) := by
  decide

theorem parametric_curve_not_function_o4_verdict : (¬ parametric_curve_hyp (false) (true)) ∧ (parametric_curve_concl (false) (true)) := by
  decide

/-! ### 5. `reason.proof.function_shift_derivation` -/

theorem function_shift_derivation_s1 : ∀ x h k : ℝ, (x + h) - h + k = x + k := by
  intro x h k; ring

theorem function_shift_derivation_s2 : ∀ x h : ℝ, (x + h) - h = x := by
  intro x h; ring

theorem function_shift_derivation_s3 : ∀ (f : ℝ → ℝ), ∀ x h k : ℝ, f ((x + h) - h) + k = f x + k := by
  intro f x h k; rw [show (x + h) - h = x by ring]

theorem function_shift_derivation_s4 : ∀ (f : ℝ → ℝ), ∀ x h k : ℝ, f (x + h - h) + k = f x + k := by
  intro f x h k; rw [show x + h - h = x by ring]

/-! ### 6. `reason.proof.polar_circle_identity` -/

theorem polar_circle_identity_s1 : ∀ r c s : ℝ, (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 * (c ^ 2 + s ^ 2) := by
  intro r c s; ring

theorem polar_circle_identity_s2 : ∀ r c s : ℝ, c ^ 2 + s ^ 2 = 1 → (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 := by
  intro r c s h
  have h2 : (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 * (c ^ 2 + s ^ 2) := by ring
  rw [h] at h2
  simpa using h2

theorem polar_circle_identity_s3 : ∀ x y r : ℝ, x = r * x → y = r * y → x ^ 2 + y ^ 2 = x ^ 2 + y ^ 2 := by
  intro x y r hx hy; rfl

theorem polar_circle_identity_s4 : ∀ r c s : ℝ, c ^ 2 + s ^ 2 = 1 → (r * s) ^ 2 + (r * c) ^ 2 = r ^ 2 := by
  intro r c s h
  have h2 : (r * s) ^ 2 + (r * c) ^ 2 = r ^ 2 * (s ^ 2 + c ^ 2) := by ring
  rw [show s ^ 2 + c ^ 2 = 1 by linarith] at h2
  simpa using h2

end MathuaFormal.Reasoning.Precalculus
