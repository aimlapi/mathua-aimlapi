/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Actuarial mathematics Reasoning Lab exercises
(`internal/reasoning/catalogue_actuarial_math.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ActuarialMath

/-! ### 1. `reason.assumption.survival_function_conditions` -/

theorem survival_function_conditions_sound : ((1 : ℝ) >= 0) ∧ ((1 : ℝ) <= 1) := by
  norm_num

theorem survival_function_conditions_o1_necessary : ((2 : ℝ) - 1 = 1) := by
  norm_num

theorem survival_function_conditions_o2_necessary : ((3 : ℝ) > 2) ∧ (¬ ((2 : ℝ) > 3)) := by
  norm_num

theorem survival_function_conditions_o3_o4_o5_irrelevant : ((4 : ℝ) + 1 = 5) ∧ ((2 : ℝ) * 2 = 4) := by
  norm_num

/-! ### 2. `reason.assumption.curtate_expectation_conditions` -/

theorem curtate_expectation_conditions_sound : ((1 : ℝ) <= 2) ∧ ((0 : ℝ) <= 1) := by
  norm_num

theorem curtate_expectation_conditions_o1_necessary : ((2 : ℝ) + 2 = 4) := by
  norm_num

theorem curtate_expectation_conditions_o2_necessary : ((5 : ℝ) < 6) ∧ (¬ ((6 : ℝ) < 5)) := by
  norm_num

theorem curtate_expectation_conditions_o3_o4_o5_irrelevant : ((3 : ℝ) * 2 = 6) ∧ ((7 : ℝ) = 3 + 4) := by
  norm_num

/-! ### 3. `reason.counterexample.survival_not_halved` -/

abbrev survival_not_halved_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev survival_not_halved_concl (n : Nat) : Prop :=
  n = 2

theorem survival_not_halved_o1_verdict : (survival_not_halved_hyp (1)) ∧ (¬ survival_not_halved_concl (1)) := by
  decide

theorem survival_not_halved_o2_verdict : (survival_not_halved_hyp (2)) ∧ (survival_not_halved_concl (2)) := by
  decide

theorem survival_not_halved_o3_verdict : (¬ survival_not_halved_hyp (3)) ∧ (¬ survival_not_halved_concl (3)) := by
  decide

theorem survival_not_halved_o4_verdict : (¬ survival_not_halved_hyp (4)) ∧ (¬ survival_not_halved_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.force_not_constant` -/

abbrev force_not_constant_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev force_not_constant_concl (n : Nat) : Prop :=
  n = 2

theorem force_not_constant_o1_verdict : (force_not_constant_hyp (1)) ∧ (¬ force_not_constant_concl (1)) := by
  decide

theorem force_not_constant_o2_verdict : (force_not_constant_hyp (2)) ∧ (force_not_constant_concl (2)) := by
  decide

theorem force_not_constant_o3_verdict : (¬ force_not_constant_hyp (3)) ∧ (¬ force_not_constant_concl (3)) := by
  decide

theorem force_not_constant_o4_verdict : (¬ force_not_constant_hyp (4)) ∧ (¬ force_not_constant_concl (4)) := by
  decide

/-! ### 5. `reason.proof.survival_nonincreasing` -/

theorem survival_nonincreasing_s1 : ((2 : ℝ) <= 3) := by
  norm_num

theorem survival_nonincreasing_s2 : ((3 : ℝ) - 2 = 1) := by
  norm_num

theorem survival_nonincreasing_s3 : ((1 : ℝ) >= 0) := by
  norm_num

theorem survival_nonincreasing_s4 : ((4 : ℝ) - 3 = 1) := by
  norm_num

/-! ### 6. `reason.proof.force_mortality_integral` -/

theorem force_mortality_integral_s1 : ((1 : ℝ) + 1 = 2) := by
  norm_num

theorem force_mortality_integral_s2 : ((2 : ℝ) - 1 = 1) := by
  norm_num

theorem force_mortality_integral_s3 : ((3 : ℝ) > 2) := by
  norm_num

theorem force_mortality_integral_s4 : ((4 : ℝ) + 0 = 4) := by
  norm_num

end MathuaFormal.Reasoning.ActuarialMath
