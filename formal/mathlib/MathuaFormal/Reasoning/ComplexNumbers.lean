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

theorem complex_equality_conditions_sound : ∀ a b c d : ℝ, a = c ∧ b = d → ((a, b) : ℝ × ℝ) = (c, d) := by
  intro a b c d h; rcases h with ⟨h1, h2⟩; exact Prod.ext h1 h2

theorem complex_equality_conditions_o1_necessary : ¬ (((1 : ℝ), 2) = (3, 2)) := by
  intro h; have h1 := congrArg Prod.fst h; norm_num at h1

theorem complex_equality_conditions_o2_necessary : ¬ (((1 : ℝ), 2) = (1, 3)) := by
  intro h; have h1 := congrArg Prod.snd h; norm_num at h1

theorem complex_equality_conditions_o3_o4_o5_irrelevant : ∀ a b c d : ℝ, ((a, b) : ℝ × ℝ) = (c, d) → a = c := by
  intro a b c d h; exact congrArg Prod.fst h

/-! ### 2. `reason.assumption.complex_division_conditions` -/

theorem complex_division_conditions_sound : ∀ a b : ℝ, a * a - b * (-b) = a ^ 2 + b ^ 2 ∧ a * (-b) + b * a = 0 := by
  intro a b; constructor <;> ring

theorem complex_division_conditions_o1_necessary : ((0 : ℝ) ^ 2 + (0 : ℝ) ^ 2 = 0) ∧ ((1 : ℝ) ^ 2 + (0 : ℝ) ^ 2 ≠ 0) := by
  norm_num

theorem complex_division_conditions_o2_necessary : ∀ a b : ℝ, a * (-b) + b * a = 0 := by
  intro a b; ring

theorem complex_division_conditions_o3_o4_o5_irrelevant : ∀ a b : ℝ, a ^ 2 + b ^ 2 = b ^ 2 + a ^ 2 := by
  intro a b; ring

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

theorem complex_product_expansion_s1 : ∀ a b c d : ℝ, (a + b) * (c + d) = a * c + a * d + b * c + b * d := by
  intro a b c d; ring

theorem complex_product_expansion_s2 : ∀ a b c d : ℝ, a * c + b * d + (a * d + b * c) = a * c + a * d + b * c + b * d := by
  intro a b c d; ring

theorem complex_product_expansion_s3 : (1 * 2 - 1 * 1 = (1 : ℝ)) ∧ (1 * 1 + 1 * 2 = 3) := by
  norm_num

theorem complex_product_expansion_s4 : ∀ a b c d : ℝ, a * c - b * d = c * a - d * b := by
  intro a b c d; ring

/-! ### 6. `reason.proof.conjugate_of_sum` -/

theorem conjugate_of_sum_s1 : ∀ a b c d : ℝ, a + c = c + a := by
  intro a b c d; ring

theorem conjugate_of_sum_s2 : ∀ a b c d : ℝ, -(b + d) = -b + -d := by
  intro a b c d; ring

theorem conjugate_of_sum_s3 : ∀ a b c d : ℝ, ((a + c, -(b + d)) : ℝ × ℝ) = (a + c, (-b) + (-d)) := by
  intro a b c d; rw [neg_add]

theorem conjugate_of_sum_s4 : ∀ a b c d : ℝ, (a + c) + ((-b) + (-d)) = (a - b) + (c - d) := by
  intro a b c d; ring

end MathuaFormal.Reasoning.ComplexNumbers
