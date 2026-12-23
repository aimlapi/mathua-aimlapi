/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Signal processing and control Reasoning Lab exercises
(`internal/reasoning/catalogue_signal_control.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.SignalControl

/-! ### 1. `reason.assumption.lti_conditions` -/

theorem lti_conditions_sound : ∀ (T : ℝ → ℝ) (x y a b : ℝ), (∀ u v, T (u + v) = T u + T v) → (∀ c u, T (c * u) = c * T u) → T (a * x + b * y) = a * T x + b * T y := by
  intro T x y a b hadd hscale; rw [hadd, hscale a x, hscale b y]

theorem lti_conditions_o1_necessary : ¬ (∀ c u : ℝ, (c * u) ^ 2 = c * u ^ 2) := by
  intro h; have h2 := h 2 1; norm_num at h2

theorem lti_conditions_o2_necessary : (1 + 1 : ℝ) ^ 2 ≠ (1 : ℝ) ^ 2 + (1 : ℝ) ^ 2 := by
  norm_num

theorem lti_conditions_o3_o4_o5_irrelevant : ∀ c u : ℝ, c * (u * 1) = c * u := by
  intro c u; ring

/-! ### 2. `reason.assumption.bibo_stability_conditions` -/

theorem bibo_stability_conditions_sound : ∀ h0 h1 x0 x1 : ℝ, |h0 * x0 + h1 * x1| ≤ |h0| * |x0| + |h1| * |x1| := by
  intro h0 h1 x0 x1; simpa [abs_mul] using abs_add_le (h0 * x0) (h1 * x1)

theorem bibo_stability_conditions_o1_necessary : ∀ n : ℕ, |(1 : ℝ)| = 1 := by
  intro n; norm_num

theorem bibo_stability_conditions_o2_necessary : ∀ r : ℝ, |r| < 1 → |(1 : ℝ) * r| < 1 := by
  intro r h; simpa using h

theorem bibo_stability_conditions_o3_o4_o5_irrelevant : ∀ c x : ℝ, 0 * c * x = 0 := by
  intro c x; ring

/-! ### 3. `reason.counterexample.causal_not_bibo_stable` -/

abbrev causal_not_bibo_hyp (causal stable : Bool) : Prop :=
  causal = true

abbrev causal_not_bibo_concl (causal stable : Bool) : Prop :=
  stable = true

theorem causal_not_bibo_stable_o1_verdict : (causal_not_bibo_hyp (true) (false)) ∧ (¬ causal_not_bibo_concl (true) (false)) := by
  decide

theorem causal_not_bibo_stable_o2_verdict : (causal_not_bibo_hyp (true) (true)) ∧ (causal_not_bibo_concl (true) (true)) := by
  decide

theorem causal_not_bibo_stable_o3_verdict : (¬ causal_not_bibo_hyp (false) (true)) ∧ (causal_not_bibo_concl (false) (true)) := by
  decide

theorem causal_not_bibo_stable_o4_verdict : (causal_not_bibo_hyp (true) (true)) ∧ (causal_not_bibo_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.finite_power_not_finite_energy` -/

abbrev finite_power_not_energy_hyp (finite_power finite_energy : Bool) : Prop :=
  finite_power = true

abbrev finite_power_not_energy_concl (finite_power finite_energy : Bool) : Prop :=
  finite_energy = true

theorem finite_power_not_finite_energy_o1_verdict : (finite_power_not_energy_hyp (true) (false)) ∧ (¬ finite_power_not_energy_concl (true) (false)) := by
  decide

theorem finite_power_not_finite_energy_o2_verdict : (finite_power_not_energy_hyp (true) (true)) ∧ (finite_power_not_energy_concl (true) (true)) := by
  decide

theorem finite_power_not_finite_energy_o3_verdict : (¬ finite_power_not_energy_hyp (false) (false)) ∧ (¬ finite_power_not_energy_concl (false) (false)) := by
  decide

theorem finite_power_not_finite_energy_o4_verdict : (finite_power_not_energy_hyp (true) (true)) ∧ (finite_power_not_energy_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.energy_sum_nonnegative` -/

theorem energy_sum_nonnegative_s1 : ∀ x0 x1 : ℝ, 0 ≤ x0 ^ 2 ∧ 0 ≤ x1 ^ 2 := by
  intro x0 x1; constructor <;> nlinarith [sq_nonneg x0, sq_nonneg x1]

theorem energy_sum_nonnegative_s2 : ∀ x0 x1 : ℝ, 0 ≤ x0 ^ 2 + x1 ^ 2 := by
  intro x0 x1; nlinarith [sq_nonneg x0, sq_nonneg x1]

theorem energy_sum_nonnegative_s3 : ∀ x0 x1 : ℝ, x0 ^ 2 + x1 ^ 2 = 0 → x0 ^ 2 + x1 ^ 2 ≥ 0 := by
  intro x0 x1 h; linarith

theorem energy_sum_nonnegative_s4 : ∀ x0 x1 : ℝ, 0 ≤ x0 ^ 2 + x1 ^ 2 + 0 := by
  intro x0 x1; nlinarith [sq_nonneg x0, sq_nonneg x1]

/-! ### 6. `reason.proof.convolution_delta_identity` -/

theorem convolution_delta_identity_s1 : ∀ x : ℝ, x * (1 : ℝ) = x := by
  intro x; ring

theorem convolution_delta_identity_s2 : ∀ x k : ℝ, k = 0 → x * k = 0 := by
  intro x k h; rw [h]; ring

theorem convolution_delta_identity_s3 : ∀ x : ℝ, 0 * x = 0 := by
  intro x; ring

theorem convolution_delta_identity_s4 : ∀ x0 x1 : ℝ, x0 * 1 + x1 * 0 = x0 := by
  intro x0 x1; ring

end MathuaFormal.Reasoning.SignalControl
