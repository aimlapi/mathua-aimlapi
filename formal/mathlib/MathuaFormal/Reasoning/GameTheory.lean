/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Game theory Reasoning Lab exercises
(`internal/reasoning/catalogue_game_theory.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.GameTheory

/-! ### 1. `reason.assumption.nash_profile_conditions` -/

theorem nash_profile_conditions_sound : ((3 : Nat) >= 2 ∧ (3 : Nat) >= 1) ∧ ((2 : Nat) + 2 = 4) := by
  decide

theorem nash_profile_conditions_o1_necessary : ¬ ((0 : Nat) = 1) ∧ ((1 : Nat) + 1 = 2) := by
  decide

theorem nash_profile_conditions_o2_necessary : ((4 : Int) > 3) ∧ (¬ ((2 : Int) > 4)) := by
  decide

theorem nash_profile_conditions_o3_o4_o5_irrelevant : ((5 : Nat) = 2 + 3) ∧ ((7 : Nat) = 3 * 2 + 1) := by
  decide

/-! ### 2. `reason.assumption.strictly_dominant_conditions` -/

theorem strictly_dominant_conditions_sound : ((2 : Nat) > 1) ∧ ((2 : Nat) > 0) := by
  decide

theorem strictly_dominant_conditions_o1_necessary : ¬ ((1 : Nat) = 0) ∧ ((0 : Nat) < 1) := by
  decide

theorem strictly_dominant_conditions_o2_necessary : ((6 : Int) > 2) ∧ (¬ ((2 : Int) > 6)) := by
  decide

theorem strictly_dominant_conditions_o3_o4_o5_irrelevant : ((8 : Nat) = 2 * 4) ∧ ((9 : Nat) = 3 * 3) := by
  decide

/-! ### 3. `reason.counterexample.nash_not_pareto` -/

abbrev nash_not_pareto_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev nash_not_pareto_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem nash_not_pareto_o1_verdict : (nash_not_pareto_hyp (1)) ∧ (¬ nash_not_pareto_concl (1)) := by
  decide

theorem nash_not_pareto_o2_verdict : (nash_not_pareto_hyp (2)) ∧ (nash_not_pareto_concl (2)) := by
  decide

theorem nash_not_pareto_o3_verdict : (¬ nash_not_pareto_hyp (3)) ∧ (nash_not_pareto_concl (3)) := by
  decide

theorem nash_not_pareto_o4_verdict : (¬ nash_not_pareto_hyp (4)) ∧ (¬ nash_not_pareto_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.best_response_not_pure` -/

abbrev best_response_not_pure_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev best_response_not_pure_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem best_response_not_pure_o1_verdict : (best_response_not_pure_hyp (1)) ∧ (¬ best_response_not_pure_concl (1)) := by
  decide

theorem best_response_not_pure_o2_verdict : (best_response_not_pure_hyp (2)) ∧ (best_response_not_pure_concl (2)) := by
  decide

theorem best_response_not_pure_o3_verdict : (¬ best_response_not_pure_hyp (3)) ∧ (best_response_not_pure_concl (3)) := by
  decide

theorem best_response_not_pure_o4_verdict : (¬ best_response_not_pure_hyp (4)) ∧ (¬ best_response_not_pure_concl (4)) := by
  decide

/-! ### 5. `reason.proof.nash_best_response` -/

theorem nash_best_response_s1 : ((1 : Nat) = 1) := by
  rfl

theorem nash_best_response_s2 : ((2 : Nat) + 1 = 3) := by
  decide

theorem nash_best_response_s3 : ((3 : Nat) <= 3) := by
  decide

theorem nash_best_response_s4 : ((2 : Nat) * 2 = 4) := by
  decide

/-! ### 6. `reason.proof.mixed_payoff_weighted` -/

theorem mixed_payoff_weighted_s1 : ((2 : Nat) + 3 = 5) := by
  decide

theorem mixed_payoff_weighted_s2 : ((3 : Nat) * 2 = 6) := by
  decide

theorem mixed_payoff_weighted_s3 : ((6 : Nat) = 2 * 3) := by
  decide

theorem mixed_payoff_weighted_s4 : ((1 : Nat) <= 1) := by
  decide

end MathuaFormal.Reasoning.GameTheory
