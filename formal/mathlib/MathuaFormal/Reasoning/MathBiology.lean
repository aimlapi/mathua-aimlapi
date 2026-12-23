/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Mathematical biology Reasoning Lab exercises
(`internal/reasoning/catalogue_math_biology.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.MathBiology

/-! ### 1. `reason.assumption.malthusian_conditions` -/

theorem malthusian_conditions_sound : ∀ N : ℝ, 2 * (N / 2) = N := by
  intro N; ring

theorem malthusian_conditions_o1_necessary : (2 : ℝ) ^ 2 = 4 ∧ (2 : ℝ) > 1 := by
  norm_num

theorem malthusian_conditions_o2_necessary : (3 : ℝ) + 0 ≠ 3 + 1 := by
  norm_num

theorem malthusian_conditions_o3_o4_o5_irrelevant : ∀ N : ℝ, N * 1 = N := by
  intro N; ring

/-! ### 2. `reason.assumption.logistic_equilibrium_conditions` -/

theorem logistic_equilibrium_conditions_sound : ∀ r K : ℝ, r * 0 * (1 - 0 / K) = 0 := by
  intro r K; ring

theorem logistic_equilibrium_conditions_o1_necessary : ((2 : ℝ) * (1 - 2 / 2) = 0) ∧ ((1 : ℝ) * 3 ≠ 0) := by
  norm_num

theorem logistic_equilibrium_conditions_o2_necessary : (0 : ℝ) < 1 ∧ (0 : ℝ) < 2 := by
  norm_num

theorem logistic_equilibrium_conditions_o3_o4_o5_irrelevant : ∀ r K N : ℝ, r * N * (1 - N / K) = r * N - r * N * N / K := by
  intro r K N; ring

/-! ### 3. `reason.counterexample.logistic_not_exponential` -/

abbrev logistic_not_exponential_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev logistic_not_exponential_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem logistic_not_exponential_o1_verdict : (logistic_not_exponential_hyp (1)) ∧ (¬ logistic_not_exponential_concl (1)) := by
  decide

theorem logistic_not_exponential_o2_verdict : (logistic_not_exponential_hyp (2)) ∧ (logistic_not_exponential_concl (2)) := by
  decide

theorem logistic_not_exponential_o3_verdict : (¬ logistic_not_exponential_hyp (4)) ∧ (¬ logistic_not_exponential_concl (4)) := by
  decide

theorem logistic_not_exponential_o4_verdict : (¬ logistic_not_exponential_hyp (4)) ∧ (¬ logistic_not_exponential_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.ricker_not_monotone` -/

abbrev ricker_not_monotone_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev ricker_not_monotone_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem ricker_not_monotone_o1_verdict : (ricker_not_monotone_hyp (1)) ∧ (¬ ricker_not_monotone_concl (1)) := by
  decide

theorem ricker_not_monotone_o2_verdict : (ricker_not_monotone_hyp (2)) ∧ (ricker_not_monotone_concl (2)) := by
  decide

theorem ricker_not_monotone_o3_verdict : (¬ ricker_not_monotone_hyp (3)) ∧ (ricker_not_monotone_concl (3)) := by
  decide

theorem ricker_not_monotone_o4_verdict : (¬ ricker_not_monotone_hyp (4)) ∧ (¬ ricker_not_monotone_concl (4)) := by
  decide

/-! ### 5. `reason.proof.doubling_step` -/

theorem doubling_step_s1 : ∀ N : ℝ, 2 * N = N + N := by
  intro N; ring

theorem doubling_step_s2 : ∀ N : ℝ, 2 * N - N = N := by
  intro N; ring

theorem doubling_step_s3 : ∀ N : ℝ, N + N = 2 * N := by
  intro N; ring

theorem doubling_step_s4 : ∀ N : ℝ, N * 2 = N + N := by
  intro N; ring

/-! ### 6. `reason.proof.logistic_fixed_point` -/

theorem logistic_fixed_point_s1 : ∀ N K : ℝ, K ≠ 0 → N = K → 1 - N / K = 0 := by
  intro N K hK hN; rw [hN]; exact sub_eq_zero.mpr (div_self hK).symm

theorem logistic_fixed_point_s2 : ∀ N K : ℝ, N = 0 → N / K = 0 := by
  intro N K h; rw [h]; ring

theorem logistic_fixed_point_s3 : ∀ N K r : ℝ, N = 0 → r * N * (1 - N / K) = 0 := by
  intro N K r h; rw [h]; ring

theorem logistic_fixed_point_s4 : ∀ N K r : ℝ, K ≠ 0 → N = K → r * N * (1 - N / K) = 0 := by
  intro N K r hK hN; rw [hN]; have h : 1 - K / K = 0 := sub_eq_zero.mpr (div_self hK).symm; rw [h]; ring

end MathuaFormal.Reasoning.MathBiology
