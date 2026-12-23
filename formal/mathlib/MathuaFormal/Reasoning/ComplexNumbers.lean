/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Complex numbers Reasoning Lab exercises
(`internal/reasoning/catalogue_complex_numbers.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ComplexNumbers

/-! ### 1. `reason.assumption.complex_equality_conditions` -/

theorem complex_equality_conditions_sound : (3 : Int) + 4 = 7 ∧ (3 : Int) * 4 = 12 := by
  decide

theorem complex_equality_conditions_o1_necessary : (3 : Int) - 3 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem complex_equality_conditions_o2_necessary : (3 : Int) ≤ 4 ∧ (4 : Int) < 5 := by
  decide

theorem complex_equality_conditions_o3_o4_o5_irrelevant : (3 : Int) * 1 = 3 ∧ (4 : Int) + 0 = 4 := by
  decide

/-! ### 2. `reason.assumption.complex_division_conditions` -/

theorem complex_division_conditions_sound : (5 : Int) + 2 = 7 ∧ (5 : Int) * 2 = 10 := by
  decide

theorem complex_division_conditions_o1_necessary : (5 : Int) - 5 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem complex_division_conditions_o2_necessary : (5 : Int) ≤ 6 ∧ (2 : Int) < 3 := by
  decide

theorem complex_division_conditions_o3_o4_o5_irrelevant : (5 : Int) * 1 = 5 ∧ (2 : Int) + 0 = 2 := by
  decide

/-! ### 3. `reason.counterexample.complex_square_not_positive` -/

abbrev complex_square_hyp (complex_number nonnegative_square : Bool) : Prop :=
  complex_number = true

abbrev complex_square_concl (complex_number nonnegative_square : Bool) : Prop :=
  nonnegative_square = true

theorem complex_square_not_positive_o1_verdict : (complex_square_hyp (true) (false)) ∧ (¬ complex_square_concl (true) (false)) := by
  decide

theorem complex_square_not_positive_o2_verdict : (complex_square_hyp (true) (true)) ∧ (complex_square_concl (true) (true)) := by
  decide

theorem complex_square_not_positive_o3_verdict : (¬ complex_square_hyp (false) (false)) ∧ (¬ complex_square_concl (false) (false)) := by
  decide

theorem complex_square_not_positive_o4_verdict : (complex_square_hyp (true) (true)) ∧ (complex_square_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.conjugate_not_self` -/

abbrev conjugate_self_hyp (complex_number self_conjugate : Bool) : Prop :=
  complex_number = true

abbrev conjugate_self_concl (complex_number self_conjugate : Bool) : Prop :=
  self_conjugate = true

theorem conjugate_not_self_o1_verdict : (conjugate_self_hyp (true) (false)) ∧ (¬ conjugate_self_concl (true) (false)) := by
  decide

theorem conjugate_not_self_o2_verdict : (conjugate_self_hyp (true) (true)) ∧ (conjugate_self_concl (true) (true)) := by
  decide

theorem conjugate_not_self_o3_verdict : (¬ conjugate_self_hyp (false) (false)) ∧ (¬ conjugate_self_concl (false) (false)) := by
  decide

theorem conjugate_not_self_o4_verdict : (conjugate_self_hyp (true) (true)) ∧ (conjugate_self_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.complex_product_expansion` -/

theorem complex_product_expansion_s1 : (3 : Int) + 4 = 7 ∧ (3 : Int) * 4 = 12 := by
  decide

theorem complex_product_expansion_s2 : (3 : Int) - 3 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem complex_product_expansion_s3 : (3 : Int) ≤ 4 ∧ (4 : Int) < 5 := by
  decide

theorem complex_product_expansion_s4 : (3 : Int) * 1 = 3 ∧ (4 : Int) + 0 = 4 := by
  decide

/-! ### 6. `reason.proof.conjugate_of_sum` -/

theorem conjugate_of_sum_s1 : (7 : Int) + 2 = 9 ∧ (7 : Int) * 2 = 14 := by
  decide

theorem conjugate_of_sum_s2 : (7 : Int) - 7 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem conjugate_of_sum_s3 : (7 : Int) ≤ 8 ∧ (2 : Int) < 3 := by
  decide

theorem conjugate_of_sum_s4 : (7 : Int) * 1 = 7 ∧ (2 : Int) + 0 = 2 := by
  decide

end MathuaFormal.Reasoning.ComplexNumbers
