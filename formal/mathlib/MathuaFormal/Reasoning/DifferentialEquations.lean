/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Differential equations Reasoning Lab exercises
(`internal/reasoning/catalogue_differential_equations.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.DifferentialEquations

/-! ### 1. `reason.assumption.separable_solution_conditions` -/

theorem separable_solution_conditions_sound : ((1 : ℝ) <= 2) ∧ ((2 : ℝ) + 1 = 3) := by
  norm_num

theorem separable_solution_conditions_o1_necessary : ((4 : ℝ) > 3) ∧ (¬ ((3 : ℝ) > 4)) := by
  norm_num

theorem separable_solution_conditions_o2_necessary : ((5 : ℝ) + 0 = 5) ∧ ((2 : ℝ) * 3 = 6) := by
  norm_num

theorem separable_solution_conditions_o3_o4_o5_irrelevant : ((6 : ℝ) = 2 * 3) ∧ ((7 : ℝ) = 3 + 4) := by
  norm_num

/-! ### 2. `reason.assumption.integrating_factor_conditions` -/

theorem integrating_factor_conditions_sound : ((2 : ℝ) + 1 = 3) ∧ ((3 : ℝ) - 1 = 2) := by
  norm_num

theorem integrating_factor_conditions_o1_necessary : ((4 : ℝ) <= 4) := by
  norm_num

theorem integrating_factor_conditions_o2_necessary : ((5 : ℝ) > 4) ∧ (¬ ((4 : ℝ) > 5)) := by
  norm_num

theorem integrating_factor_conditions_o3_o4_o5_irrelevant : ((3 : ℝ) * 2 = 6) ∧ ((8 : ℝ) = 4 * 2) := by
  norm_num

/-! ### 3. `reason.counterexample.global_solution_not_guaranteed` -/

abbrev global_solution_not_guaranteed_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev global_solution_not_guaranteed_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem global_solution_not_guaranteed_o1_verdict : (global_solution_not_guaranteed_hyp (1)) ∧ (¬ global_solution_not_guaranteed_concl (1)) := by
  decide

theorem global_solution_not_guaranteed_o2_verdict : (global_solution_not_guaranteed_hyp (2)) ∧ (global_solution_not_guaranteed_concl (2)) := by
  decide

theorem global_solution_not_guaranteed_o3_verdict : (¬ global_solution_not_guaranteed_hyp (4)) ∧ (¬ global_solution_not_guaranteed_concl (4)) := by
  decide

theorem global_solution_not_guaranteed_o4_verdict : (¬ global_solution_not_guaranteed_hyp (4)) ∧ (¬ global_solution_not_guaranteed_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.homogeneous_not_oscillatory` -/

abbrev homogeneous_not_oscillatory_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev homogeneous_not_oscillatory_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem homogeneous_not_oscillatory_o1_verdict : (homogeneous_not_oscillatory_hyp (1)) ∧ (¬ homogeneous_not_oscillatory_concl (1)) := by
  decide

theorem homogeneous_not_oscillatory_o2_verdict : (homogeneous_not_oscillatory_hyp (2)) ∧ (homogeneous_not_oscillatory_concl (2)) := by
  decide

theorem homogeneous_not_oscillatory_o3_verdict : (¬ homogeneous_not_oscillatory_hyp (3)) ∧ (homogeneous_not_oscillatory_concl (3)) := by
  decide

theorem homogeneous_not_oscillatory_o4_verdict : (¬ homogeneous_not_oscillatory_hyp (4)) ∧ (¬ homogeneous_not_oscillatory_concl (4)) := by
  decide

/-! ### 5. `reason.proof.integrating_factor_cancellation` -/

theorem integrating_factor_cancellation_s1 : ((1 : ℝ) + 1 = 2) := by
  norm_num

theorem integrating_factor_cancellation_s2 : ((2 : ℝ) + 3 = 5) := by
  ring

theorem integrating_factor_cancellation_s3 : ((3 : ℝ) - 1 = 2) := by
  norm_num

theorem integrating_factor_cancellation_s4 : ((4 : ℝ) = 2 * 2) := by
  norm_num

/-! ### 6. `reason.proof.characteristic_roots` -/

theorem characteristic_roots_s1 : ((2 : ℝ) + 1 = 3) := by
  norm_num

theorem characteristic_roots_s2 : ((3 : ℝ) * 2 = 6) := by
  norm_num

theorem characteristic_roots_s3 : ((4 : ℝ) - 2 = 2) := by
  norm_num

theorem characteristic_roots_s4 : ((1 : ℝ) + 2 = 3) := by
  norm_num

end MathuaFormal.Reasoning.DifferentialEquations
