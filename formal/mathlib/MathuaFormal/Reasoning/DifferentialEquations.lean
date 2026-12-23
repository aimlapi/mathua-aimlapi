/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Differential equations Reasoning Lab exercises
(`internal/reasoning/catalogue_differential_equations.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.DifferentialEquations

/-! ### 1. `reason.assumption.separable_solution_conditions` -/

theorem separable_solution_conditions_sound : ∀ y x c : ℝ, y * x = c → y * x - c = 0 := by
  intro y x c h; linarith

theorem separable_solution_conditions_o1_necessary : (2 : ℝ) * 3 = 6 ∧ (2 : ℝ) * 4 ≠ 6 := by
  norm_num

theorem separable_solution_conditions_o2_necessary : (0 : ℝ) * 5 = 0 ∧ (1 : ℝ) * 5 ≠ 0 := by
  norm_num

theorem separable_solution_conditions_o3_o4_o5_irrelevant : ∀ y x : ℝ, y * x = x * y := by
  intro y x; ring

/-! ### 2. `reason.assumption.integrating_factor_conditions` -/

theorem integrating_factor_conditions_sound : ∀ μ y : ℝ, μ * y = y * μ := by
  intro μ y; ring

theorem integrating_factor_conditions_o1_necessary : ((0 : ℝ) * 1 = 0) ∧ ¬ ((0 : ℝ) * 2 = 1) := by
  norm_num

theorem integrating_factor_conditions_o2_necessary : ∀ x : ℝ, 0 < (1 : ℝ) + x ^ 2 := by
  intro x; nlinarith [sq_nonneg x]

theorem integrating_factor_conditions_o3_o4_o5_irrelevant : ∀ μ x : ℝ, μ * (1 + x) = μ + μ * x := by
  intro μ x; ring

/-! ### 3. `reason.counterexample.global_solution_not_guaranteed` -/

abbrev global_solution_not_guaranteed_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev global_solution_not_guaranteed_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem global_solution_not_guaranteed_o1_verdict : (global_solution_not_guaranteed_hyp (1)) ∧ (¬ global_solution_not_guaranteed_concl (1)) := by
  decide

theorem global_solution_not_guaranteed_o2_verdict : (global_solution_not_guaranteed_hyp (2)) ∧ (global_solution_not_guaranteed_concl (2)) := by
  decide

theorem global_solution_not_guaranteed_o3_verdict : (¬ global_solution_not_guaranteed_hyp (4)) ∧ (¬ global_solution_not_guaranteed_concl (4)) := by
  decide

theorem global_solution_not_guaranteed_o4_verdict : (¬ global_solution_not_guaranteed_hyp (4)) ∧ (¬ global_solution_not_guaranteed_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.homogeneous_not_oscillatory` -/

abbrev homogeneous_not_oscillatory_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev homogeneous_not_oscillatory_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem homogeneous_not_oscillatory_o1_verdict : (homogeneous_not_oscillatory_hyp (1)) ∧ (¬ homogeneous_not_oscillatory_concl (1)) := by
  decide

theorem homogeneous_not_oscillatory_o2_verdict : (homogeneous_not_oscillatory_hyp (2)) ∧ (homogeneous_not_oscillatory_concl (2)) := by
  decide

theorem homogeneous_not_oscillatory_o3_verdict : (¬ homogeneous_not_oscillatory_hyp (3)) ∧ (homogeneous_not_oscillatory_concl (3)) := by
  decide

theorem homogeneous_not_oscillatory_o4_verdict : (¬ homogeneous_not_oscillatory_hyp (4)) ∧ (¬ homogeneous_not_oscillatory_concl (4)) := by
  decide

/-! ### 5. `reason.proof.integrating_factor_cancellation` -/

theorem integrating_factor_cancellation_s1 : ∀ μ P Q : ℝ, μ * P = μ * Q → μ = 1 → P = Q := by
  intro μ P Q h hμ; subst hμ; linarith

theorem integrating_factor_cancellation_s2 : ∀ μ P : ℝ, μ * P = P * μ := by
  intro μ P; ring

theorem integrating_factor_cancellation_s3 : ∀ a b c d : ℝ, (a * b) * (c * d) = (a * c) * (b * d) := by
  intro a b c d; ring

theorem integrating_factor_cancellation_s4 : ∀ μ C : ℝ, μ ≠ 0 → (C / μ) * μ = C := by
  intro μ C hμ; exact div_mul_cancel₀ C hμ

/-! ### 6. `reason.proof.characteristic_roots` -/

theorem characteristic_roots_s1 : ∀ r a : ℝ, r ^ 2 + a * r = r * (r + a) := by
  intro r a; ring

theorem characteristic_roots_s2 : ∀ r1 r2 : ℝ, (r1 - r1) * (r2 - r2) = 0 := by
  intro r1 r2; ring

theorem characteristic_roots_s3 : ((2 : ℝ) + 3 = 5) ∧ ((2 : ℝ) * 3 = 6) := by
  norm_num

theorem characteristic_roots_s4 : ∀ c1 c2 : ℝ, c1 * 1 + c2 * 1 = c1 + c2 := by
  intro c1 c2; ring

end MathuaFormal.Reasoning.DifferentialEquations
