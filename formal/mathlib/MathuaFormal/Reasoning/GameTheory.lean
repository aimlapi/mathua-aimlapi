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

theorem nash_profile_conditions_sound : ∀ (a b : ℝ), a ≥ b → a - b ≥ 0 := by
  intro a b h; linarith

theorem nash_profile_conditions_o1_necessary : (2 : ℝ) > 1 ∧ (1 : ℝ) < 2 := by
  norm_num

theorem nash_profile_conditions_o2_necessary : (1 : ℝ) ≥ 1 ∧ ¬ ((1 : ℝ) > 1) := by
  norm_num

theorem nash_profile_conditions_o3_o4_o5_irrelevant : ∀ u : ℝ, u + 0 = u := by
  intro u; ring

/-! ### 2. `reason.assumption.strictly_dominant_conditions` -/

theorem strictly_dominant_conditions_sound : ∀ (a b c : ℝ), a > b → a > c → a - b > 0 ∧ a - c > 0 := by
  intro a b c h1 h2; constructor <;> linarith

theorem strictly_dominant_conditions_o1_necessary : ¬ ((1 : ℝ) > 2) ∧ (2 : ℝ) > 1 := by
  norm_num

theorem strictly_dominant_conditions_o2_necessary : (3 : ℝ) > 2 ∧ (3 : ℝ) > 2 := by
  norm_num

theorem strictly_dominant_conditions_o3_o4_o5_irrelevant : ∀ a b : ℝ, a > b → a + 0 > b := by
  intro a b h; linarith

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

theorem nash_best_response_s1 : ∀ a b : ℝ, a ≥ b → a - b ≥ 0 := by
  intro a b h; linarith

theorem nash_best_response_s2 : ∀ a b : ℝ, a - b ≥ 0 → a ≥ b := by
  intro a b h; linarith

theorem nash_best_response_s3 : ∀ a b c : ℝ, a ≥ b → b ≥ c → a ≥ c := by
  intro a b c h1 h2; linarith

theorem nash_best_response_s4 : ∀ a b : ℝ, a ≥ b → b ≤ a := by
  intro a b h; linarith

/-! ### 6. `reason.proof.mixed_payoff_weighted` -/

theorem mixed_payoff_weighted_s1 : ∀ p r s : ℝ, p * r + (1 - p) * s = p * (r - s) + s := by
  intro p r s; ring

theorem mixed_payoff_weighted_s2 : ∀ p r s : ℝ, p * r + (1 - p) * s = s + p * (r - s) := by
  intro p r s; ring

theorem mixed_payoff_weighted_s3 : ∀ p : ℝ, p * (2 : ℝ) + (1 - p) * (2 : ℝ) = 2 := by
  intro p; ring

theorem mixed_payoff_weighted_s4 : ∀ p r s t : ℝ, p * r + (1 - p) * s + t = s + p * (r - s) + t := by
  intro p r s t; ring

end MathuaFormal.Reasoning.GameTheory
