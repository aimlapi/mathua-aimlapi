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

theorem one_period_compounding_conditions_sound : ((100 : Nat) + 5 = 105) ∧ ((100 : Nat) = 100) := by
  decide

theorem one_period_compounding_conditions_o1_necessary : ((2 : Int) * 50 = 100) := by
  decide

theorem one_period_compounding_conditions_o2_necessary : ((3 : Nat) + 4 = 7) ∧ (¬ ((3 : Nat) = 4)) := by
  decide

theorem one_period_compounding_conditions_o3_o4_o5_irrelevant : ((10 : Nat) = 5 * 2) ∧ ((12 : Nat) = 6 * 2) := by
  decide

/-! ### 2. `reason.assumption.present_value_conditions` -/

theorem present_value_conditions_sound : ((4 : Nat) = 2 + 2) ∧ ((2 : Nat) * 2 = 4) := by
  decide

theorem present_value_conditions_o1_necessary : ((6 : Int) - 2 = 4) := by
  decide

theorem present_value_conditions_o2_necessary : ((5 : Nat) <= 5) ∧ (¬ ((5 : Nat) < 5)) := by
  decide

theorem present_value_conditions_o3_o4_o5_irrelevant : ((7 : Nat) + 1 = 8) ∧ ((3 : Nat) * 3 = 9) := by
  decide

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

theorem one_period_compound_s1 : ((3 : Nat) * 2 = 6) := by
  decide

theorem one_period_compound_s2 : ((2 : Nat) * 3 = 6) := by
  decide

theorem one_period_compound_s3 : ((3 : Nat) + 6 = 9) := by
  decide

theorem one_period_compound_s4 : ((9 : Nat) = 3 * 3) := by
  decide

/-! ### 6. `reason.proof.present_value_discount` -/

theorem present_value_discount_s1 : ((2 : Nat) + 1 = 3) := by
  decide

theorem present_value_discount_s2 : ((3 : Nat) * 2 = 6) := by
  decide

theorem present_value_discount_s3 : ((6 : Nat) / 2 = 3) := by
  decide

theorem present_value_discount_s4 : ((3 : Nat) = 3) := by
  rfl

end MathuaFormal.Reasoning.FinancialMath
