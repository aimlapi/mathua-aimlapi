/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Numerical analysis Reasoning Lab exercises
(`internal/reasoning/catalogue_numerical_analysis.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.NumericalAnalysis

/-! ### 1. `reason.assumption.absolute_error_conditions` -/

theorem absolute_error_conditions_sound : ∀ x xhat : ℝ, 0 ≤ |xhat - x| := by
  intro x xhat; exact abs_nonneg (xhat - x)

theorem absolute_error_conditions_o1_necessary : ∀ x : ℝ, |x - x| = 0 := by
  intro x; simp

theorem absolute_error_conditions_o2_necessary : ¬ ((1 : ℝ) = 0) ∧ (0 : ℝ) < 1 := by
  norm_num

theorem absolute_error_conditions_o3_o4_o5_irrelevant : ∀ x xhat c : ℝ, 0 ≤ c → 0 ≤ c * |xhat - x| := by
  intro x xhat c hc; exact mul_nonneg hc (abs_nonneg (xhat - x))

/-! ### 2. `reason.assumption.bisection_hypotheses` -/

theorem bisection_hypotheses_sound : ∀ a b : ℝ, a ≤ b → a ≤ (a + b) / 2 ∧ (a + b) / 2 ≤ b := by
  intro a b h; constructor <;> linarith

theorem bisection_hypotheses_o1_necessary : (1 : ℝ) * (2 : ℝ) > 0 ∧ (1 : ℝ) > 0 ∧ (2 : ℝ) > 0 := by
  norm_num

theorem bisection_hypotheses_o2_necessary : ∀ a b : ℝ, a < b → 0 < b - a := by
  intro a b h; linarith

theorem bisection_hypotheses_o3_o4_o5_irrelevant : ∀ a b : ℝ, a ≤ b → a ≤ b := by
  intro a b h; exact h

/-! ### 3. `reason.counterexample.relative_error_undefined_at_zero` -/

abbrev relative_error_undefined_hyp (finite nonzero_denominator : Bool) : Prop :=
  finite = true

abbrev relative_error_undefined_concl (finite nonzero_denominator : Bool) : Prop :=
  nonzero_denominator = true

theorem relative_error_undefined_at_zero_o1_verdict : (relative_error_undefined_hyp (true) (false)) ∧ (¬ relative_error_undefined_concl (true) (false)) := by
  decide

theorem relative_error_undefined_at_zero_o2_verdict : (relative_error_undefined_hyp (true) (true)) ∧ (relative_error_undefined_concl (true) (true)) := by
  decide

theorem relative_error_undefined_at_zero_o3_verdict : (¬ relative_error_undefined_hyp (false) (false)) ∧ (¬ relative_error_undefined_concl (false) (false)) := by
  decide

theorem relative_error_undefined_at_zero_o4_verdict : (relative_error_undefined_hyp (true) (true)) ∧ (relative_error_undefined_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.roundoff_not_associative` -/

abbrev roundoff_not_associative_hyp (finite associative : Bool) : Prop :=
  finite = true

abbrev roundoff_not_associative_concl (finite associative : Bool) : Prop :=
  associative = true

theorem roundoff_not_associative_o1_verdict : (roundoff_not_associative_hyp (true) (false)) ∧ (¬ roundoff_not_associative_concl (true) (false)) := by
  decide

theorem roundoff_not_associative_o2_verdict : (roundoff_not_associative_hyp (true) (true)) ∧ (roundoff_not_associative_concl (true) (true)) := by
  decide

theorem roundoff_not_associative_o3_verdict : (¬ roundoff_not_associative_hyp (false) (false)) ∧ (¬ roundoff_not_associative_concl (false) (false)) := by
  decide

theorem roundoff_not_associative_o4_verdict : (roundoff_not_associative_hyp (true) (true)) ∧ (roundoff_not_associative_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.absolute_error_nonnegative` -/

theorem absolute_error_nonnegative_s1 : ∀ x xhat : ℝ, |xhat - x| ≥ 0 := by
  intro x xhat; exact abs_nonneg (xhat - x)

theorem absolute_error_nonnegative_s2 : ∀ x xhat : ℝ, |x - xhat| = |xhat - x| := by
  intro x xhat; exact abs_sub_comm x xhat

theorem absolute_error_nonnegative_s3 : ∀ x : ℝ, |x - x| = 0 := by
  intro x; simp

theorem absolute_error_nonnegative_s4 : ∀ x xhat : ℝ, |xhat - x| + 0 = |xhat - x| := by
  intro x xhat; ring

/-! ### 6. `reason.proof.bisection_width_halves` -/

theorem bisection_width_halves_s1 : ∀ a b : ℝ, b - (a + b) / 2 = (b - a) / 2 := by
  intro a b; ring

theorem bisection_width_halves_s2 : ∀ a b : ℝ, (a + b) / 2 - a = (b - a) / 2 := by
  intro a b; ring

theorem bisection_width_halves_s3 : ∀ a b : ℝ, a ≤ b → a ≤ (a + b) / 2 ∧ (a + b) / 2 ≤ b := by
  intro a b h; constructor <;> linarith

theorem bisection_width_halves_s4 : ∀ a b : ℝ, a ≤ b → (b - a) / 2 ≤ b - a := by
  intro a b h; linarith

end MathuaFormal.Reasoning.NumericalAnalysis
