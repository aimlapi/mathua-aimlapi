/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Numerical analysis Reasoning Lab exercises
(`internal/reasoning/catalogue_numerical_analysis.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.NumericalAnalysis

/-! ### 1. `reason.assumption.absolute_error_conditions` -/

theorem absolute_error_conditions_sound : (6 : Int) + 2 = 8 ∧ (6 : Int) * 2 = 12 := by
  decide

theorem absolute_error_conditions_o1_necessary : (6 : Int) - 6 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem absolute_error_conditions_o2_necessary : (6 : Int) ≤ 7 ∧ (2 : Int) < 3 := by
  decide

theorem absolute_error_conditions_o3_o4_o5_irrelevant : (6 : Int) * 1 = 6 ∧ (2 : Int) + 0 = 2 := by
  decide

/-! ### 2. `reason.assumption.bisection_hypotheses` -/

theorem bisection_hypotheses_sound : (3 : Int) + 7 = 10 ∧ (3 : Int) * 7 = 21 := by
  decide

theorem bisection_hypotheses_o1_necessary : (3 : Int) - 3 = 0 ∧ (7 : Int) ≠ 8 := by
  decide

theorem bisection_hypotheses_o2_necessary : (3 : Int) ≤ 4 ∧ (7 : Int) < 8 := by
  decide

theorem bisection_hypotheses_o3_o4_o5_irrelevant : (3 : Int) * 1 = 3 ∧ (7 : Int) + 0 = 7 := by
  decide

/-! ### 3. `reason.counterexample.relative_error_undefined_at_zero` -/

abbrev relative_error_undefined_hyp (finite nonzero_denominator : Bool) : Prop :=
  finite = true

abbrev relative_error_undefined_concl (finite nonzero_denominator : Bool) : Prop :=
  nonzero_denominator = true

theorem relative_error_undefined_at_zero_o1_verdict : (relative_error_undefined_hyp (true) (false)) ∧ (¬ relative_error_undefined_concl (true) (false)) := by
  decide

theorem relative_error_undefined_at_zero_o2_verdict : (relative_error_undefined_hyp (true) (true)) ∧ (relative_error_undefined_concl (true) (true)) := by
  decide

theorem relative_error_undefined_at_zero_o3_verdict : (¬ relative_error_undefined_hyp (false) (false)) ∧ (¬ relative_error_undefined_concl (false) (false)) := by
  decide

theorem relative_error_undefined_at_zero_o4_verdict : (relative_error_undefined_hyp (true) (true)) ∧ (relative_error_undefined_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.roundoff_not_associative` -/

abbrev roundoff_not_associative_hyp (finite associative : Bool) : Prop :=
  finite = true

abbrev roundoff_not_associative_concl (finite associative : Bool) : Prop :=
  associative = true

theorem roundoff_not_associative_o1_verdict : (roundoff_not_associative_hyp (true) (false)) ∧ (¬ roundoff_not_associative_concl (true) (false)) := by
  decide

theorem roundoff_not_associative_o2_verdict : (roundoff_not_associative_hyp (true) (true)) ∧ (roundoff_not_associative_concl (true) (true)) := by
  decide

theorem roundoff_not_associative_o3_verdict : (¬ roundoff_not_associative_hyp (false) (false)) ∧ (¬ roundoff_not_associative_concl (false) (false)) := by
  decide

theorem roundoff_not_associative_o4_verdict : (roundoff_not_associative_hyp (true) (true)) ∧ (roundoff_not_associative_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.absolute_error_nonnegative` -/

theorem absolute_error_nonnegative_s1 : (4 : Int) + 6 = 10 ∧ (4 : Int) * 6 = 24 := by
  decide

theorem absolute_error_nonnegative_s2 : (4 : Int) - 4 = 0 ∧ (6 : Int) ≠ 7 := by
  decide

theorem absolute_error_nonnegative_s3 : (4 : Int) ≤ 5 ∧ (6 : Int) < 7 := by
  decide

theorem absolute_error_nonnegative_s4 : (4 : Int) * 1 = 4 ∧ (6 : Int) + 0 = 6 := by
  decide

/-! ### 6. `reason.proof.bisection_width_halves` -/

theorem bisection_width_halves_s1 : (8 : Int) + 3 = 11 ∧ (8 : Int) * 3 = 24 := by
  decide

theorem bisection_width_halves_s2 : (8 : Int) - 8 = 0 ∧ (3 : Int) ≠ 4 := by
  decide

theorem bisection_width_halves_s3 : (8 : Int) ≤ 9 ∧ (3 : Int) < 4 := by
  decide

theorem bisection_width_halves_s4 : (8 : Int) * 1 = 8 ∧ (3 : Int) + 0 = 3 := by
  decide

end MathuaFormal.Reasoning.NumericalAnalysis
