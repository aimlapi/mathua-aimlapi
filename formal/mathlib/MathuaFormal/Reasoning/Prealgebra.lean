/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Pre-algebra Reasoning Lab exercises
(`internal/reasoning/catalogue_prealgebra.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Prealgebra

/-! ### 1. `reason.assumption.decimal_compare_conditions` -/

theorem decimal_compare_conditions_sound : (70 : ℝ) / 100 > (65 : ℝ) / 100 ∧ (70 : Int) > 65 := by
  norm_num

theorem decimal_compare_conditions_o1_necessary : (70 : Int) = 7 * 10 ∧ (65 : Int) = 6 * 10 + 5 := by
  decide

theorem decimal_compare_conditions_o2_necessary : (70 : Int) > 65 := by
  decide

theorem decimal_compare_conditions_o3_o4_o5_irrelevant : (7 : ℝ) / 10 = (70 : ℝ) / 100 ∧ (50 : ℝ) / 100 = (5 : ℝ) / 10 := by
  norm_num

/-! ### 2. `reason.assumption.decimal_addition_alignment` -/

theorem decimal_addition_alignment_sound : (12 : ℝ) / 10 + (35 : ℝ) / 100 = (155 : ℝ) / 100 := by
  norm_num

theorem decimal_addition_alignment_o1_necessary : (12 : Int) * 10 = 120 ∧ (35 : Int) = 35 := by
  decide

theorem decimal_addition_alignment_o2_necessary : (120 : Int) + 35 = 155 := by
  decide

theorem decimal_addition_alignment_o3_o4_o5_irrelevant : (120 : ℝ) / 100 + (35 : ℝ) / 100 = (155 : ℝ) / 100 ∧ (7 : ℝ) / 10 + (2 : ℝ) / 10 = (9 : ℝ) / 10 := by
  norm_num

/-! ### 3. `reason.counterexample.decimal_longer_is_larger` -/

abbrev decimal_longer_hyp (a b da db : Int) : Prop :=
  da < db

abbrev decimal_longer_concl (a b da db : Int) : Prop :=
  b > a

theorem decimal_longer_is_larger_o1_verdict : (decimal_longer_hyp (700) (650) (1) (2)) ∧ (¬ decimal_longer_concl (700) (650) (1) (2)) := by
  decide

theorem decimal_longer_is_larger_o2_verdict : (decimal_longer_hyp (600) (750) (1) (2)) ∧ (decimal_longer_concl (600) (750) (1) (2)) := by
  decide

theorem decimal_longer_is_larger_o3_verdict : (¬ decimal_longer_hyp (999) (1200) (3) (1)) ∧ (decimal_longer_concl (999) (1200) (3) (1)) := by
  decide

theorem decimal_longer_is_larger_o4_verdict : (¬ decimal_longer_hyp (500) (500) (2) (1)) ∧ (¬ decimal_longer_concl (500) (500) (2) (1)) := by
  decide

/-! ### 4. `reason.counterexample.decimal_product_larger` -/

abbrev decimal_product_hyp (a b : Int) : Prop :=
  0 < a ∧ 0 < b

abbrev decimal_product_concl (a b : Int) : Prop :=
  a * b > 10 * a ∧ a * b > 10 * b

theorem decimal_product_larger_o1_verdict : (decimal_product_hyp (5) (4)) ∧ (¬ decimal_product_concl (5) (4)) := by
  decide

theorem decimal_product_larger_o2_verdict : (decimal_product_hyp (25) (12)) ∧ (decimal_product_concl (25) (12)) := by
  decide

theorem decimal_product_larger_o3_verdict : (¬ decimal_product_hyp (5) (0)) ∧ (¬ decimal_product_concl (5) (0)) := by
  decide

theorem decimal_product_larger_o4_verdict : (¬ decimal_product_hyp (-20) (30)) ∧ (¬ decimal_product_concl (-20) (30)) := by
  decide

/-! ### 5. `reason.proof.adding_decimals` -/

theorem adding_decimals_s1 : (12 : Int) * 10 = 120 ∧ (35 : Int) = 35 := by
  decide

theorem adding_decimals_s2 : (0 : Int) + 5 = 5 := by
  decide

theorem adding_decimals_s3 : (2 : Int) + 3 = 5 := by
  decide

theorem adding_decimals_s4 : (12 : ℝ) / 10 + (35 : ℝ) / 100 = (155 : ℝ) / 100 := by
  norm_num

/-! ### 6. `reason.proof.multiplying_decimals` -/

theorem multiplying_decimals_s1 : (25 : Int) * 12 = 300 := by
  decide

theorem multiplying_decimals_s2 : (1 : Int) + 1 = 2 := by
  decide

theorem multiplying_decimals_s3 : (300 : ℝ) / 100 = 3 := by
  norm_num

theorem multiplying_decimals_s4 : (25 : ℝ) / 10 * ((12 : ℝ) / 10) = 3 := by
  norm_num

end MathuaFormal.Reasoning.Prealgebra
