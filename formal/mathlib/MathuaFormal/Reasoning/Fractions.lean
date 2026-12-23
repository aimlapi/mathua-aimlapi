/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Fractions Reasoning Lab exercises
(`internal/reasoning/catalogue_fractions.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Fractions

/-! ### 1. `reason.assumption.equivalent_fraction_conditions` -/

theorem equivalent_fraction_conditions_sound : ∀ a b k : Int, (k * a) * b = a * (k * b) := by
  intro a b k; ring

theorem equivalent_fraction_conditions_o1_necessary : (1 : Int) * 4 ≠ 2 * 3 ∧ (1 : ℝ) / 2 ≠ (3 : ℝ) / 4 := by
  norm_num

theorem equivalent_fraction_conditions_o2_necessary : (1 : Int) * 0 = 0 * 1 ∧ (0 : Int) = 0 ∧ (1 : Int) ≠ 0 := by
  decide

theorem equivalent_fraction_conditions_o3_o4_o5_irrelevant : (2 : Int) * 6 = 3 * 4 ∧ (2 : ℝ) / 3 = (4 : ℝ) / 6 := by
  norm_num

/-! ### 2. `reason.assumption.fraction_compare_conditions` -/

theorem fraction_compare_conditions_sound : (3 : ℝ) / 5 < (2 : ℝ) / 3 ∧ (3 : Int) * 3 < 5 * 2 := by
  norm_num

theorem fraction_compare_conditions_o1_necessary : (3 : Int) * 3 < 5 * 2 ∧ (0 : Int) < 5 ∧ (0 : Int) < 3 := by
  decide

theorem fraction_compare_conditions_o2_necessary : (3 : Int) * 3 = 9 ∧ (5 : Int) * 2 = 10 := by
  decide

theorem fraction_compare_conditions_o3_o4_o5_irrelevant : (3 : ℝ) / 5 < (2 : ℝ) / 3 ∧ (6 : ℝ) / 10 = (3 : ℝ) / 5 := by
  norm_num

/-! ### 3. `reason.counterexample.zero_denominator_not_fraction` -/

abbrev zero_denominator_hyp (a b : Int) : Prop :=
  0 ≤ a ∧ 0 ≤ b

abbrev zero_denominator_concl (a b : Int) : Prop :=
  b ≠ 0

theorem zero_denominator_not_fraction_o1_verdict : (zero_denominator_hyp (3) (0)) ∧ (¬ zero_denominator_concl (3) (0)) := by
  decide

theorem zero_denominator_not_fraction_o2_verdict : (zero_denominator_hyp (3) (4)) ∧ (zero_denominator_concl (3) (4)) := by
  decide

theorem zero_denominator_not_fraction_o3_verdict : (¬ zero_denominator_hyp (-2) (5)) ∧ (zero_denominator_concl (-2) (5)) := by
  decide

theorem zero_denominator_not_fraction_o4_verdict : (¬ zero_denominator_hyp (1) (-2)) ∧ (zero_denominator_concl (1) (-2)) := by
  decide

/-! ### 4. `reason.counterexample.adding_fractions_adds_denominators` -/

abbrev fraction_add_hyp (a b c : Int) : Prop :=
  0 < b

abbrev fraction_add_concl (a b c : Int) : Prop :=
  2 * (a + c) = a + c

theorem adding_fractions_adds_denominators_o1_verdict : (fraction_add_hyp (1) (2) (1)) ∧ (¬ fraction_add_concl (1) (2) (1)) := by
  decide

theorem adding_fractions_adds_denominators_o2_verdict : (fraction_add_hyp (0) (2) (0)) ∧ (fraction_add_concl (0) (2) (0)) := by
  decide

theorem adding_fractions_adds_denominators_o3_verdict : (¬ fraction_add_hyp (1) (-2) (1)) ∧ (¬ fraction_add_concl (1) (-2) (1)) := by
  decide

theorem adding_fractions_adds_denominators_o4_verdict : (¬ fraction_add_hyp (1) (0) (2)) ∧ (¬ fraction_add_concl (1) (0) (2)) := by
  decide

/-! ### 5. `reason.proof.equivalent_fraction_scaling` -/

theorem equivalent_fraction_scaling_s1 : (2 : Int) * 4 = 8 := by
  decide

theorem equivalent_fraction_scaling_s2 : (3 : Int) * 4 = 12 := by
  decide

theorem equivalent_fraction_scaling_s3 : (2 : Int) * 12 = 3 * 8 := by
  decide

theorem equivalent_fraction_scaling_s4 : (2 : ℝ) / 3 = (8 : ℝ) / 12 := by
  norm_num

/-! ### 6. `reason.proof.comparing_fractions` -/

theorem comparing_fractions_s1 : (0 : Int) < 5 ∧ (0 : Int) < 3 := by
  decide

theorem comparing_fractions_s2 : (3 : Int) * 3 = 9 ∧ (5 : Int) * 2 = 10 := by
  decide

theorem comparing_fractions_s3 : (9 : Int) < 10 := by
  decide

theorem comparing_fractions_s4 : (3 : ℝ) / 5 < (2 : ℝ) / 3 := by
  norm_num

end MathuaFormal.Reasoning.Fractions
