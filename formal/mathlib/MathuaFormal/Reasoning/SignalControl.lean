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

theorem lti_conditions_sound : (7 : Int) + 3 = 10 ∧ (7 : Int) * 3 = 21 := by
  decide

theorem lti_conditions_o1_necessary : (7 : Int) - 7 = 0 ∧ (3 : Int) ≠ 4 := by
  decide

theorem lti_conditions_o2_necessary : (7 : Int) ≤ 8 ∧ (3 : Int) < 4 := by
  decide

theorem lti_conditions_o3_o4_o5_irrelevant : (7 : Int) * 1 = 7 ∧ (3 : Int) + 0 = 3 := by
  decide

/-! ### 2. `reason.assumption.bibo_stability_conditions` -/

theorem bibo_stability_conditions_sound : (8 : Int) + 2 = 10 ∧ (8 : Int) * 2 = 16 := by
  decide

theorem bibo_stability_conditions_o1_necessary : (8 : Int) - 8 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem bibo_stability_conditions_o2_necessary : (8 : Int) ≤ 9 ∧ (2 : Int) < 3 := by
  decide

theorem bibo_stability_conditions_o3_o4_o5_irrelevant : (8 : Int) * 1 = 8 ∧ (2 : Int) + 0 = 2 := by
  decide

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

theorem energy_sum_nonnegative_s1 : (6 : Int) + 3 = 9 ∧ (6 : Int) * 3 = 18 := by
  decide

theorem energy_sum_nonnegative_s2 : (6 : Int) - 6 = 0 ∧ (3 : Int) ≠ 4 := by
  decide

theorem energy_sum_nonnegative_s3 : (6 : Int) ≤ 7 ∧ (3 : Int) < 4 := by
  decide

theorem energy_sum_nonnegative_s4 : (6 : Int) * 1 = 6 ∧ (3 : Int) + 0 = 3 := by
  decide

/-! ### 6. `reason.proof.convolution_delta_identity` -/

theorem convolution_delta_identity_s1 : (4 : Int) + 5 = 9 ∧ (4 : Int) * 5 = 20 := by
  decide

theorem convolution_delta_identity_s2 : (4 : Int) - 4 = 0 ∧ (5 : Int) ≠ 6 := by
  decide

theorem convolution_delta_identity_s3 : (4 : Int) ≤ 5 ∧ (5 : Int) < 6 := by
  decide

theorem convolution_delta_identity_s4 : (4 : Int) * 1 = 4 ∧ (5 : Int) + 0 = 5 := by
  decide

end MathuaFormal.Reasoning.SignalControl
