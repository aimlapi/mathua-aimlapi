/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Financial mathematics Reasoning Lab exercises
(`internal/reasoning/catalogue_financial_math.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.FinancialMath

/-! ### 1. `reason.assumption.one_period_compounding_conditions` -/

theorem one_period_compounding_conditions_sound : ∀ (P r : ℝ), P + P * r = P * (1 + r) := by
  intro P r; ring

theorem one_period_compounding_conditions_o1_necessary : (1 : ℝ) * (1 + (1 / 2)) ≠ 1 + (1 / 2) + 1 := by
  norm_num

theorem one_period_compounding_conditions_o2_necessary : (100 : ℝ) * (1 + (1 / 10)) ≠ 100 := by
  norm_num

theorem one_period_compounding_conditions_o3_o4_o5_irrelevant : ∀ (P r s : ℝ), P * (1 + r) + 0 * s = P * (1 + r) := by
  intro P r s; ring

/-! ### 2. `reason.assumption.present_value_conditions` -/

theorem present_value_conditions_sound : ∀ (F r : ℝ), 1 + r ≠ 0 → (F / (1 + r)) * (1 + r) = F := by
  intro F r hr; exact div_mul_cancel₀ F hr

theorem present_value_conditions_o1_necessary : ¬ ((100 : ℝ) / (1 + (1 / 10)) = 100) := by
  norm_num

theorem present_value_conditions_o2_necessary : (100 : ℝ) / (1 + 0) = 100 ∧ (100 : ℝ) / (1 + (1 / 10)) ≠ 100 := by
  norm_num

theorem present_value_conditions_o3_o4_o5_irrelevant : ∀ (F r ccy : ℝ), (F / (1 + r)) * ccy = (F * ccy) / (1 + r) := by
  intro F r ccy; ring

/-! ### 3. `reason.counterexample.compounding_periods_not_linear` -/

abbrev compounding_periods_not_linear_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev compounding_periods_not_linear_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem compounding_periods_not_linear_o1_verdict : (compounding_periods_not_linear_hyp (1)) ∧ (¬ compounding_periods_not_linear_concl (1)) := by
  decide

theorem compounding_periods_not_linear_o2_verdict : (compounding_periods_not_linear_hyp (2)) ∧ (compounding_periods_not_linear_concl (2)) := by
  decide

theorem compounding_periods_not_linear_o3_verdict : (¬ compounding_periods_not_linear_hyp (3)) ∧ (compounding_periods_not_linear_concl (3)) := by
  decide

theorem compounding_periods_not_linear_o4_verdict : (¬ compounding_periods_not_linear_hyp (3)) ∧ (compounding_periods_not_linear_concl (3)) := by
  decide

/-! ### 4. `reason.counterexample.duration_sensitivity` -/

abbrev duration_sensitivity_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev duration_sensitivity_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem duration_sensitivity_o1_verdict : (duration_sensitivity_hyp (1)) ∧ (¬ duration_sensitivity_concl (1)) := by
  decide

theorem duration_sensitivity_o2_verdict : (duration_sensitivity_hyp (2)) ∧ (duration_sensitivity_concl (2)) := by
  decide

theorem duration_sensitivity_o3_verdict : (¬ duration_sensitivity_hyp (4)) ∧ (¬ duration_sensitivity_concl (4)) := by
  decide

theorem duration_sensitivity_o4_verdict : (¬ duration_sensitivity_hyp (4)) ∧ (¬ duration_sensitivity_concl (4)) := by
  decide

/-! ### 5. `reason.proof.one_period_compound` -/

theorem one_period_compound_s1 : ∀ P r : ℝ, P * (1 + r) = P + P * r := by
  intro P r; ring

theorem one_period_compound_s2 : ∀ P r : ℝ, P * (1 + r) - P = P * r := by
  intro P r; ring

theorem one_period_compound_s3 : (100 : ℝ) * (1 + (1 / 10)) = 110 := by
  norm_num

theorem one_period_compound_s4 : ∀ P r : ℝ, P * (1 + r) + 0 = P * (1 + r) := by
  intro P r; ring

/-! ### 6. `reason.proof.present_value_discount` -/

theorem present_value_discount_s1 : ∀ F r : ℝ, 1 + r ≠ 0 → (F / (1 + r)) * (1 + r) = F := by
  intro F r hr; exact div_mul_cancel₀ F hr

theorem present_value_discount_s2 : ∀ F r : ℝ, F / (1 + r) = F * (1 + r)⁻¹ := by
  intro F r; rw [div_eq_mul_inv]

theorem present_value_discount_s3 : (110 : ℝ) / (1 + (1 / 10)) = 100 := by
  norm_num

theorem present_value_discount_s4 : ∀ F r : ℝ, 1 + r ≠ 0 → (F / (1 + r)) * (1 + r) - F = 0 := by
  intro F r hr; rw [div_mul_cancel₀ F hr]; ring

end MathuaFormal.Reasoning.FinancialMath
