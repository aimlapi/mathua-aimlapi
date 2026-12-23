/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Arithmetic Reasoning Lab exercises
(`internal/reasoning/catalogue_arithmetic.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Arithmetic

/-! ### 1. `reason.assumption.addition_carry_conditions` -/

theorem addition_carry_conditions_sound : (27 : Nat) + 48 = 75 ∧ (7 + 8 : Nat) = 15 ∧ (2 + 4 + 1 : Nat) = 7 := by
  decide

theorem addition_carry_conditions_o1_necessary : (7 + 8 : Nat) / 10 = 1 ∧ (7 + 8 : Nat) % 10 = 5 := by
  decide

theorem addition_carry_conditions_o2_necessary : (2 + 4 + 1 : Nat) = 7 ∧ (2 * 10 + 4 * 10 + 7 + 8 : Nat) = 75 := by
  decide

theorem addition_carry_conditions_o3_o4_o5_irrelevant : (22 + 44 : Nat) = 66 ∧ (31 + 12 : Nat) = 43 ∧ (12 + 20 : Nat) = 32 := by
  decide

/-! ### 2. `reason.assumption.subtraction_borrow_conditions` -/

theorem subtraction_borrow_conditions_sound : (81 : Nat) - 52 = 29 ∧ (11 - 2 : Nat) = 9 ∧ (7 - 5 : Nat) = 2 := by
  decide

theorem subtraction_borrow_conditions_o1_necessary : (1 : Nat) < 2 ∧ (11 - 2 : Nat) = 9 := by
  decide

theorem subtraction_borrow_conditions_o2_necessary : (7 : Nat) = 8 - 1 ∧ (7 - 5 : Nat) = 2 := by
  decide

theorem subtraction_borrow_conditions_o3_o4_o5_irrelevant : (85 : Nat) - 32 = 53 ∧ (81 - 52 : Nat) = 29 := by
  decide

/-! ### 3. `reason.counterexample.addition_strictly_increases` -/

abbrev addition_strictly_increases_hyp (a b : Int) : Prop :=
  0 ≤ a ∧ 0 ≤ b

abbrev addition_strictly_increases_concl (a b : Int) : Prop :=
  a + b > a ∧ a + b > b

theorem addition_strictly_increases_o1_verdict : (addition_strictly_increases_hyp (4) (0)) ∧ (¬ addition_strictly_increases_concl (4) (0)) := by
  decide

theorem addition_strictly_increases_o2_verdict : (addition_strictly_increases_hyp (2) (3)) ∧ (addition_strictly_increases_concl (2) (3)) := by
  decide

theorem addition_strictly_increases_o3_verdict : (¬ addition_strictly_increases_hyp (-1) (5)) ∧ (¬ addition_strictly_increases_concl (-1) (5)) := by
  decide

theorem addition_strictly_increases_o4_verdict : (¬ addition_strictly_increases_hyp (10) (-2)) ∧ (¬ addition_strictly_increases_concl (10) (-2)) := by
  decide

/-! ### 4. `reason.counterexample.subtraction_not_larger_than_subtrahend` -/

abbrev subtraction_claim_hyp (a b : Int) : Prop :=
  0 ≤ a ∧ 0 ≤ b ∧ b < a

abbrev subtraction_claim_concl (a b : Int) : Prop :=
  a - b > b

theorem subtraction_not_larger_than_subtrahend_o1_verdict : (subtraction_claim_hyp (5) (3)) ∧ (¬ subtraction_claim_concl (5) (3)) := by
  decide

theorem subtraction_not_larger_than_subtrahend_o2_verdict : (subtraction_claim_hyp (9) (4)) ∧ (subtraction_claim_concl (9) (4)) := by
  decide

theorem subtraction_not_larger_than_subtrahend_o3_verdict : (¬ subtraction_claim_hyp (3) (5)) ∧ (¬ subtraction_claim_concl (3) (5)) := by
  decide

theorem subtraction_not_larger_than_subtrahend_o4_verdict : (¬ subtraction_claim_hyp (7) (7)) ∧ (¬ subtraction_claim_concl (7) (7)) := by
  decide

/-! ### 5. `reason.proof.column_addition` -/

theorem column_addition_s1 : (27 : Nat) = 2 * 10 + 7 ∧ (48 : Nat) = 4 * 10 + 8 := by
  decide

theorem column_addition_s2 : (7 : Nat) + 8 = 15 := by
  decide

theorem column_addition_s3 : (2 : Nat) + 4 + 1 = 7 := by
  decide

theorem column_addition_s4 : (27 : Nat) + 48 = 75 := by
  decide

/-! ### 6. `reason.proof.column_subtraction` -/

theorem column_subtraction_s1 : (81 : Nat) = 8 * 10 + 1 ∧ (52 : Nat) = 5 * 10 + 2 := by
  decide

theorem column_subtraction_s2 : (81 : Nat) = 7 * 10 + 11 := by
  decide

theorem column_subtraction_s3 : (11 : Nat) - 2 = 9 := by
  decide

theorem column_subtraction_s4 : (81 : Nat) - 52 = 29 := by
  decide

end MathuaFormal.Reasoning.Arithmetic
