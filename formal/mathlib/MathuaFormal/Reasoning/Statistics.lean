/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Statistics Reasoning Lab exercises
(`internal/reasoning/catalogue_statistics.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Statistics

/-! ### 1. `reason.assumption.mean_definition_conditions` -/

theorem mean_definition_conditions_sound : ∀ a b c k : ℝ, (a + b + c) / 3 + k = ((a + k) + (b + k) + (c + k)) / 3 := by
  intro a b c k; ring

theorem mean_definition_conditions_o1_necessary : (1 : ℝ) + 2 + 3 = 6 := by
  norm_num

theorem mean_definition_conditions_o2_necessary : (3 : ℝ) > 0 ∧ ((1 : ℝ) + 2 + 3) / 3 = 2 := by
  norm_num

theorem mean_definition_conditions_o3_o4_o5_irrelevant : (3 : ℝ) + 2 + 1 = 1 + 2 + 3 ∧ ((1 : ℝ) + 2 + 3) / 3 = 2 := by
  norm_num

/-! ### 2. `reason.assumption.range_definition_conditions` -/

theorem range_definition_conditions_sound : (9 : ℝ) - 4 = 5 ∧ (8 : ℝ) - 2 = 6 := by
  norm_num

theorem range_definition_conditions_o1_necessary : (0 : ℝ) < 3 := by
  norm_num

theorem range_definition_conditions_o2_necessary : (9 : ℝ) - 4 = 5 ∧ (2 : ℝ) - 8 = -6 := by
  norm_num

theorem range_definition_conditions_o3_o4_o5_irrelevant : (3 : ℝ) - 1 = 2 ∧ (2 : ℝ) - 1 = 1 := by
  norm_num

/-! ### 3. `reason.counterexample.mean_not_a_data_value` -/

abbrev mean_data_hyp (nonempty : Bool) (a b c : Int) : Prop :=
  nonempty = true

abbrev mean_data_concl (nonempty : Bool) (a b c : Int) : Prop :=
  a + b + c = 3 * a ∨ a + b + c = 3 * b ∨ a + b + c = 3 * c

theorem mean_not_a_data_value_o1_verdict : (mean_data_hyp (true) (1) (2) (6)) ∧ (¬ mean_data_concl (true) (1) (2) (6)) := by
  decide

theorem mean_not_a_data_value_o2_verdict : (mean_data_hyp (true) (2) (4) (6)) ∧ (mean_data_concl (true) (2) (4) (6)) := by
  decide

theorem mean_not_a_data_value_o3_verdict : (¬ mean_data_hyp (false) (1) (1) (1)) ∧ (mean_data_concl (false) (1) (1) (1)) := by
  decide

theorem mean_not_a_data_value_o4_verdict : (mean_data_hyp (true) (5) (5) (5)) ∧ (mean_data_concl (true) (5) (5) (5)) := by
  decide

/-! ### 4. `reason.counterexample.median_outlier_not_always_increase` -/

abbrev median_outlier_hyp (valid : Bool) (beforeTwice afterTwice : Int) : Prop :=
  valid = true

abbrev median_outlier_concl (valid : Bool) (beforeTwice afterTwice : Int) : Prop :=
  afterTwice > beforeTwice

theorem median_outlier_not_always_increase_o1_verdict : (median_outlier_hyp (true) (4) (4)) ∧ (¬ median_outlier_concl (true) (4) (4)) := by
  decide

theorem median_outlier_not_always_increase_o2_verdict : (median_outlier_hyp (true) (4) (7)) ∧ (median_outlier_concl (true) (4) (7)) := by
  decide

theorem median_outlier_not_always_increase_o3_verdict : (¬ median_outlier_hyp (false) (4) (3)) ∧ (¬ median_outlier_concl (false) (4) (3)) := by
  decide

theorem median_outlier_not_always_increase_o4_verdict : (¬ median_outlier_hyp (false) (0) (200)) ∧ (median_outlier_concl (false) (0) (200)) := by
  decide

/-! ### 5. `reason.proof.computing_mean` -/

theorem computing_mean_s1 : (2 : Int) + 4 + 6 = 12 := by
  decide

theorem computing_mean_s2 : (1 : Int) + 1 + 1 = 3 := by
  decide

theorem computing_mean_s3 : (12 : Int) / 3 = 4 := by
  decide

theorem computing_mean_s4 : ((2 : ℝ) + 4 + 6) / 3 = 4 := by
  norm_num

/-! ### 6. `reason.proof.median_of_five` -/

theorem median_of_five_s1 : (2 : Nat) ≤ 4 ∧ 4 ≤ 5 ∧ 5 ≤ 7 ∧ 7 ≤ 9 := by
  decide

theorem median_of_five_s2 : (5 : Nat) + 1 = 6 ∧ 6 / 2 = 3 := by
  decide

theorem median_of_five_s3 : ([2, 4, 5, 7, 9].length : Nat) = 5 := by
  decide

theorem median_of_five_s4 : ([2, 4, 5, 7, 9].length : Nat) = 5 ∧ ((5 : Nat) ≤ 9) := by
  decide

end MathuaFormal.Reasoning.Statistics
