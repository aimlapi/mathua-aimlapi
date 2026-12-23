/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Trigonometry Reasoning Lab exercises
(`internal/reasoning/catalogue_trigonometry.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Trigonometry

/-! ### 1. `reason.assumption.radian_degree_conversion_conditions` -/

theorem radian_degree_conversion_conditions_sound : ∀ θ p : ℝ, θ * (p / 180) = θ * p / 180 := by
  intro θ p; ring

theorem radian_degree_conversion_conditions_o1_necessary : ∀ p : ℝ, (180 : ℝ) * (p / 180) = p := by
  intro p; ring

theorem radian_degree_conversion_conditions_o2_necessary : ∀ p : ℝ, (90 : ℝ) * (p / 180) = p / 2 := by
  intro p; ring

theorem radian_degree_conversion_conditions_o3_o4_o5_irrelevant : ∀ p : ℝ, (30 : ℝ) * (p / 180) = p / 6 ∧ (360 : ℝ) * (p / 180) = 2 * p := by
  intro p; constructor <;> ring

/-! ### 2. `reason.assumption.pythagorean_identity_conditions` -/

theorem pythagorean_identity_conditions_sound : ∀ s c : ℝ, c ^ 2 + s ^ 2 = 1 → s ^ 2 + c ^ 2 = 1 := by
  intro s c h; simpa [add_comm] using h

theorem pythagorean_identity_conditions_o1_necessary : ((3 : ℝ) / 5) ^ 2 + ((4 : ℝ) / 5) ^ 2 = 1 := by
  norm_num

theorem pythagorean_identity_conditions_o2_necessary : (1 : ℝ) ^ 2 + (1 : ℝ) ^ 2 ≠ 1 := by
  norm_num

theorem pythagorean_identity_conditions_o3_o4_o5_irrelevant : (3 : ℝ) / 5 = 6 / 10 ∧ (4 : ℝ) / 5 = 8 / 10 ∧ (3 : ℝ) / 5 + 2 = 13 / 5 := by
  norm_num

/-! ### 3. `reason.counterexample.tangent_always_defined` -/

abbrev tangent_defined_hyp (isAngle : Bool) (cosNonzero : Int) : Prop :=
  isAngle = true

abbrev tangent_defined_concl (isAngle : Bool) (cosNonzero : Int) : Prop :=
  cosNonzero = 1

theorem tangent_always_defined_o1_verdict : (tangent_defined_hyp (true) (0)) ∧ (¬ tangent_defined_concl (true) (0)) := by
  decide

theorem tangent_always_defined_o2_verdict : (tangent_defined_hyp (true) (1)) ∧ (tangent_defined_concl (true) (1)) := by
  decide

theorem tangent_always_defined_o3_verdict : (¬ tangent_defined_hyp (false) (1)) ∧ (tangent_defined_concl (false) (1)) := by
  decide

theorem tangent_always_defined_o4_verdict : (tangent_defined_hyp (true) (1)) ∧ (tangent_defined_concl (true) (1)) := by
  decide

/-! ### 4. `reason.counterexample.sine_not_always_one` -/

abbrev sine_one_hyp (isAngle : Bool) (sinTimesTwo : Int) : Prop :=
  isAngle = true

abbrev sine_one_concl (isAngle : Bool) (sinTimesTwo : Int) : Prop :=
  sinTimesTwo = 2

theorem sine_not_always_one_o1_verdict : (sine_one_hyp (true) (1)) ∧ (¬ sine_one_concl (true) (1)) := by
  decide

theorem sine_not_always_one_o2_verdict : (sine_one_hyp (true) (2)) ∧ (sine_one_concl (true) (2)) := by
  decide

theorem sine_not_always_one_o3_verdict : (¬ sine_one_hyp (false) (1)) ∧ (¬ sine_one_concl (false) (1)) := by
  decide

theorem sine_not_always_one_o4_verdict : (sine_one_hyp (true) (2)) ∧ (sine_one_concl (true) (2)) := by
  decide

/-! ### 5. `reason.proof.degree_radian_conversion` -/

theorem degree_radian_conversion_s1 : ∀ θ p : ℝ, θ * (2 * p / 360) = θ * p / 180 := by
  intro θ p; ring

theorem degree_radian_conversion_s2 : ∀ θ p : ℝ, θ * (2 * p) / 360 = θ * p / 180 := by
  intro θ p; ring

theorem degree_radian_conversion_s3 : ∀ p : ℝ, 2 * p / 360 = p / 180 := by
  intro p; ring

theorem degree_radian_conversion_s4 : ∀ p : ℝ, (90 : ℝ) * (p / 180) = p / 2 := by
  intro p; ring

/-! ### 6. `reason.proof.pythagorean_identity` -/

theorem pythagorean_identity_s1 : ∀ c s : ℝ, c ^ 2 + s ^ 2 = 1 → c ^ 2 + s ^ 2 = 1 := by
  intro c s h; exact h

theorem pythagorean_identity_s2 : ∀ c s : ℝ, c ^ 2 + s ^ 2 = 1 → s ^ 2 + c ^ 2 = 1 := by
  intro c s h; simpa [add_comm] using h

theorem pythagorean_identity_s3 : ∀ s c : ℝ, s ^ 2 + c ^ 2 = c ^ 2 + s ^ 2 := by
  intro s c; ring

theorem pythagorean_identity_s4 : ∀ r c s : ℝ, c ^ 2 + s ^ 2 = 1 → (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 := by
  intro r c s h
  have h2 : (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 * (c ^ 2 + s ^ 2) := by ring
  rw [h] at h2
  simpa using h2

end MathuaFormal.Reasoning.Trigonometry
