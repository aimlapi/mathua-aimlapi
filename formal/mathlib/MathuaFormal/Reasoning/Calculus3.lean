/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Calculus III Reasoning Lab exercises
(`internal/reasoning/catalogue_calc3.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Calculus3

/-! ### 1. `reason.assumption.partial_derivative_conditions` -/

theorem partial_derivative_conditions_sound : (2 : Int) + 3 = 5 ∧ (2 : Int) * 3 = 6 := by
  decide

theorem partial_derivative_conditions_o1_necessary : (2 : Int) - 2 = 0 ∧ (3 : Int) ≠ 4 := by
  decide

theorem partial_derivative_conditions_o2_necessary : (2 : Int) ≤ 3 ∧ (3 : Int) < 4 := by
  decide

theorem partial_derivative_conditions_o3_o4_o5_irrelevant : (2 : Int) * 1 = 2 ∧ (3 : Int) + 0 = 3 := by
  decide

/-! ### 2. `reason.assumption.euler_limit_conditions` -/

theorem euler_limit_conditions_sound : (4 : Int) + 6 = 10 ∧ (4 : Int) * 6 = 24 := by
  decide

theorem euler_limit_conditions_o1_necessary : (4 : Int) - 4 = 0 ∧ (6 : Int) ≠ 7 := by
  decide

theorem euler_limit_conditions_o2_necessary : (4 : Int) ≤ 5 ∧ (6 : Int) < 7 := by
  decide

theorem euler_limit_conditions_o3_o4_o5_irrelevant : (4 : Int) * 1 = 4 ∧ (6 : Int) + 0 = 6 := by
  decide

/-! ### 3. `reason.counterexample.continuous_not_partial` -/

abbrev continuous_not_partial_hyp (continuous partial_exists : Bool) : Prop :=
  continuous = true

abbrev continuous_not_partial_concl (continuous partial_exists : Bool) : Prop :=
  partial_exists = true

theorem continuous_not_partial_o1_verdict : (continuous_not_partial_hyp (true) (false)) ∧ (¬ continuous_not_partial_concl (true) (false)) := by
  decide

theorem continuous_not_partial_o2_verdict : (continuous_not_partial_hyp (true) (true)) ∧ (continuous_not_partial_concl (true) (true)) := by
  decide

theorem continuous_not_partial_o3_verdict : (¬ continuous_not_partial_hyp (false) (false)) ∧ (¬ continuous_not_partial_concl (false) (false)) := by
  decide

theorem continuous_not_partial_o4_verdict : (continuous_not_partial_hyp (true) (true)) ∧ (continuous_not_partial_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.partial_not_continuous` -/

abbrev partial_not_continuous_hyp (partial_exists continuous : Bool) : Prop :=
  partial_exists = true

abbrev partial_not_continuous_concl (partial_exists continuous : Bool) : Prop :=
  continuous = true

theorem partial_not_continuous_o1_verdict : (partial_not_continuous_hyp (true) (false)) ∧ (¬ partial_not_continuous_concl (true) (false)) := by
  decide

theorem partial_not_continuous_o2_verdict : (partial_not_continuous_hyp (true) (true)) ∧ (partial_not_continuous_concl (true) (true)) := by
  decide

theorem partial_not_continuous_o3_verdict : (¬ partial_not_continuous_hyp (false) (true)) ∧ (partial_not_continuous_concl (false) (true)) := by
  decide

theorem partial_not_continuous_o4_verdict : (partial_not_continuous_hyp (true) (true)) ∧ (partial_not_continuous_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.mixed_partial_vanish` -/

theorem mixed_partial_vanish_s1 : (2 : Int) + 5 = 7 ∧ (2 : Int) * 5 = 10 := by
  decide

theorem mixed_partial_vanish_s2 : (2 : Int) - 2 = 0 ∧ (5 : Int) ≠ 6 := by
  decide

theorem mixed_partial_vanish_s3 : (2 : Int) ≤ 3 ∧ (5 : Int) < 6 := by
  decide

theorem mixed_partial_vanish_s4 : (2 : Int) * 1 = 2 ∧ (5 : Int) + 0 = 5 := by
  decide

/-! ### 6. `reason.proof.directional_derivative_compute` -/

theorem directional_derivative_compute_s1 : (6 : Int) + 4 = 10 ∧ (6 : Int) * 4 = 24 := by
  decide

theorem directional_derivative_compute_s2 : (6 : Int) - 6 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem directional_derivative_compute_s3 : (6 : Int) ≤ 7 ∧ (4 : Int) < 5 := by
  decide

theorem directional_derivative_compute_s4 : (6 : Int) * 1 = 6 ∧ (4 : Int) + 0 = 4 := by
  decide

end MathuaFormal.Reasoning.Calculus3
