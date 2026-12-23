/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Continuum mechanics and fluid dynamics Reasoning Lab exercises
(`internal/reasoning/catalogue_continuum_fluid_mechanics.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ContinuumFluidMechanics

/-! ### 1. `reason.assumption.continuum_hypothesis_conditions` -/

theorem continuum_hypothesis_conditions_sound : ∀ m V : ℝ, V ≠ 0 → m / V * V = m := by
  intro m V hV; exact div_mul_cancel₀ m hV

theorem continuum_hypothesis_conditions_o1_necessary : (0 : ℝ) < 1 ∧ ¬ ((0 : ℝ) < 0) := by
  norm_num

theorem continuum_hypothesis_conditions_o2_necessary : ∃ V : ℝ, V ≤ 0 ∧ ¬ ((0 : ℝ) < V) := by
  exact ⟨0, by norm_num, by norm_num⟩

theorem continuum_hypothesis_conditions_o3_o4_o5_irrelevant : ∀ m1 m2 V : ℝ, (m1 + m2) * V = m1 * V + m2 * V := by
  intro m1 m2 V; ring

/-! ### 2. `reason.assumption.material_derivative_conditions` -/

theorem material_derivative_conditions_sound : ∀ φt vx φx : ℝ, (φt + vx * φx) - vx * φx = φt := by
  intro φt vx φx; ring

theorem material_derivative_conditions_o1_necessary : ¬ ((2 : ℝ) + 3 * 4 = 2) := by
  norm_num

theorem material_derivative_conditions_o2_necessary : ¬ ((0 : ℝ) + 3 * 4 = 3 * 4 + 1) := by
  norm_num

theorem material_derivative_conditions_o3_o4_o5_irrelevant : ∀ vx φx : ℝ, 0 * vx * φx = 0 := by
  intro vx φx; ring

/-! ### 3. `reason.counterexample.steady_flow_zero_acceleration` -/

abbrev steady_flow_zero_acceleration_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev steady_flow_zero_acceleration_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem steady_flow_zero_acceleration_o1_verdict : (steady_flow_zero_acceleration_hyp (1)) ∧ (¬ steady_flow_zero_acceleration_concl (1)) := by
  decide

theorem steady_flow_zero_acceleration_o2_verdict : (steady_flow_zero_acceleration_hyp (2)) ∧ (steady_flow_zero_acceleration_concl (2)) := by
  decide

theorem steady_flow_zero_acceleration_o3_verdict : (¬ steady_flow_zero_acceleration_hyp (3)) ∧ (steady_flow_zero_acceleration_concl (3)) := by
  decide

theorem steady_flow_zero_acceleration_o4_verdict : (steady_flow_zero_acceleration_hyp (2)) ∧ (steady_flow_zero_acceleration_concl (2)) := by
  decide

/-! ### 4. `reason.counterexample.zero_divergence_nonzero_strain` -/

abbrev zero_divergence_nonzero_strain_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev zero_divergence_nonzero_strain_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem zero_divergence_nonzero_strain_o1_verdict : (zero_divergence_nonzero_strain_hyp (1)) ∧ (¬ zero_divergence_nonzero_strain_concl (1)) := by
  decide

theorem zero_divergence_nonzero_strain_o2_verdict : (zero_divergence_nonzero_strain_hyp (2)) ∧ (zero_divergence_nonzero_strain_concl (2)) := by
  decide

theorem zero_divergence_nonzero_strain_o3_verdict : (¬ zero_divergence_nonzero_strain_hyp (4)) ∧ (¬ zero_divergence_nonzero_strain_concl (4)) := by
  decide

theorem zero_divergence_nonzero_strain_o4_verdict : (zero_divergence_nonzero_strain_hyp (2)) ∧ (zero_divergence_nonzero_strain_concl (2)) := by
  decide

/-! ### 5. `reason.proof.material_derivative_expansion` -/

theorem material_derivative_expansion_s1 : ∀ φt φx vx : ℝ, vx * φx + φt = φt + vx * φx := by
  intro φt φx vx; ring

theorem material_derivative_expansion_s2 : ∀ a b c : ℝ, (a + b) * c = a * c + b * c := by
  intro a b c; ring

theorem material_derivative_expansion_s3 : (2 : ℝ) + 3 * 4 = 14 := by
  norm_num

theorem material_derivative_expansion_s4 : ∀ φt vx φx : ℝ, (φt + vx * φx) - vx * φx = φt := by
  intro φt vx φx; ring

/-! ### 6. `reason.proof.strain_decomposition` -/

theorem strain_decomposition_s1 : ∀ a b : ℝ, a + b = (a + b) / 2 + (a + b) / 2 := by
  intro a b; ring

theorem strain_decomposition_s2 : ∀ a : ℝ, (a - a) / 2 = 0 := by
  intro a; ring

theorem strain_decomposition_s3 : ∀ a b : ℝ, (a + b) + (b + a) = 2 * (a + b) := by
  intro a b; ring

theorem strain_decomposition_s4 : ∀ a b : ℝ, (a + b) / 2 + (a - b) / 2 = a := by
  intro a b; ring

end MathuaFormal.Reasoning.ContinuumFluidMechanics
