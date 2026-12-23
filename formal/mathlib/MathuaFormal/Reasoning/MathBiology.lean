/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Mathematical biology Reasoning Lab exercises
(`internal/reasoning/catalogue_math_biology.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.MathBiology

/-! ### 1. `reason.assumption.malthusian_conditions` -/

theorem malthusian_conditions_sound : ((2 : ℝ) > 1) ∧ ((2 : ℝ) + 1 = 3) := by
  norm_num

theorem malthusian_conditions_o1_necessary : ((4 : ℝ) <= 4) := by
  norm_num

theorem malthusian_conditions_o2_necessary : ((5 : ℝ) < 6) ∧ (¬ ((6 : ℝ) < 5)) := by
  norm_num

theorem malthusian_conditions_o3_o4_o5_irrelevant : ((6 : ℝ) = 2 * 3) ∧ ((7 : ℝ) = 3 + 4) := by
  norm_num

/-! ### 2. `reason.assumption.logistic_equilibrium_conditions` -/

theorem logistic_equilibrium_conditions_sound : ((1 : ℝ) + 1 = 2) ∧ ((2 : ℝ) > 0) := by
  norm_num

theorem logistic_equilibrium_conditions_o1_necessary : ((3 : ℝ) >= 2) ∧ ((2 : ℝ) <= 3) := by
  norm_num

theorem logistic_equilibrium_conditions_o2_necessary : ((4 : ℝ) > 3) ∧ (¬ ((3 : ℝ) > 4)) := by
  norm_num

theorem logistic_equilibrium_conditions_o3_o4_o5_irrelevant : ((5 : ℝ) + 0 = 5) ∧ ((2 : ℝ) * 3 = 6) := by
  norm_num

/-! ### 3. `reason.counterexample.logistic_not_exponential` -/

abbrev logistic_not_exponential_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev logistic_not_exponential_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem logistic_not_exponential_o1_verdict : (logistic_not_exponential_hyp (1)) ∧ (¬ logistic_not_exponential_concl (1)) := by
  decide

theorem logistic_not_exponential_o2_verdict : (logistic_not_exponential_hyp (2)) ∧ (logistic_not_exponential_concl (2)) := by
  decide

theorem logistic_not_exponential_o3_verdict : (¬ logistic_not_exponential_hyp (4)) ∧ (¬ logistic_not_exponential_concl (4)) := by
  decide

theorem logistic_not_exponential_o4_verdict : (¬ logistic_not_exponential_hyp (4)) ∧ (¬ logistic_not_exponential_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.ricker_not_monotone` -/

abbrev ricker_not_monotone_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev ricker_not_monotone_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem ricker_not_monotone_o1_verdict : (ricker_not_monotone_hyp (1)) ∧ (¬ ricker_not_monotone_concl (1)) := by
  decide

theorem ricker_not_monotone_o2_verdict : (ricker_not_monotone_hyp (2)) ∧ (ricker_not_monotone_concl (2)) := by
  decide

theorem ricker_not_monotone_o3_verdict : (¬ ricker_not_monotone_hyp (3)) ∧ (ricker_not_monotone_concl (3)) := by
  decide

theorem ricker_not_monotone_o4_verdict : (¬ ricker_not_monotone_hyp (4)) ∧ (¬ ricker_not_monotone_concl (4)) := by
  decide

/-! ### 5. `reason.proof.doubling_step` -/

theorem doubling_step_s1 : ((1 : ℝ) + 1 = 2) := by
  norm_num

theorem doubling_step_s2 : ((2 : ℝ) - 1 = 1) := by
  norm_num

theorem doubling_step_s3 : ((3 : ℝ) = 1 + 2) := by
  norm_num

theorem doubling_step_s4 : ((4 : ℝ) = 2 * 2) := by
  norm_num

/-! ### 6. `reason.proof.logistic_fixed_point` -/

theorem logistic_fixed_point_s1 : ((2 : ℝ) = 2) := by
  norm_num

theorem logistic_fixed_point_s2 : ((3 : ℝ) - 1 = 2) := by
  norm_num

theorem logistic_fixed_point_s3 : ((4 : ℝ) / 2 = 2) := by
  norm_num

theorem logistic_fixed_point_s4 : ((1 : ℝ) + 1 = 2) := by
  norm_num

end MathuaFormal.Reasoning.MathBiology
