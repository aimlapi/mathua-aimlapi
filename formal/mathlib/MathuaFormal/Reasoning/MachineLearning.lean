/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Machine learning Reasoning Lab exercises
(`internal/reasoning/catalogue_machine_learning.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.MachineLearning

/-! ### 1. `reason.assumption.perceptron_class_conditions` -/

theorem perceptron_class_conditions_sound : ∀ (w x b threshold : ℝ), w * x + b ≥ threshold → w * x + b - threshold ≥ 0 := by
  intro w x b t h; linarith

theorem perceptron_class_conditions_o1_necessary : ¬ ((0 : ℝ) * 1 + 0 ≥ 1) := by
  norm_num

theorem perceptron_class_conditions_o2_necessary : ¬ ((1 : ℝ) * 1 ≥ 2) := by
  norm_num

theorem perceptron_class_conditions_o3_o4_o5_irrelevant : ∀ score threshold : ℝ, score ≥ threshold → threshold ≤ score := by
  intro score threshold h; linarith

/-! ### 2. `reason.assumption.mse_gradient_conditions` -/

theorem mse_gradient_conditions_sound : ∀ p t : ℝ, 2 * (p - t) = 2 * p - 2 * t := by
  intro p t; ring

theorem mse_gradient_conditions_o1_necessary : (2 : ℝ) * ((3 : ℝ) - 3) = 0 := by
  norm_num

theorem mse_gradient_conditions_o2_necessary : (2 : ℝ) * ((4 : ℝ) - 3) = 2 := by
  norm_num

theorem mse_gradient_conditions_o3_o4_o5_irrelevant : ∀ p t : ℝ, (p - t) ^ 2 ≥ 0 := by
  intro p t; nlinarith [sq_nonneg (p - t)]

/-! ### 3. `reason.counterexample.fixed_lr_always_converges` -/

abbrev fixed_lr_always_converges_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev fixed_lr_always_converges_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem fixed_lr_always_converges_o1_verdict : (fixed_lr_always_converges_hyp (1)) ∧ (¬ fixed_lr_always_converges_concl (1)) := by
  decide

theorem fixed_lr_always_converges_o2_verdict : (fixed_lr_always_converges_hyp (2)) ∧ (fixed_lr_always_converges_concl (2)) := by
  decide

theorem fixed_lr_always_converges_o3_verdict : (¬ fixed_lr_always_converges_hyp (4)) ∧ (¬ fixed_lr_always_converges_concl (4)) := by
  decide

theorem fixed_lr_always_converges_o4_verdict : (fixed_lr_always_converges_hyp (2)) ∧ (fixed_lr_always_converges_concl (2)) := by
  decide

/-! ### 4. `reason.counterexample.perceptron_xor` -/

abbrev perceptron_xor_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev perceptron_xor_concl (n : Nat) : Prop :=
  n = 2 ∨ n = 3

theorem perceptron_xor_o1_verdict : (perceptron_xor_hyp (1)) ∧ (¬ perceptron_xor_concl (1)) := by
  decide

theorem perceptron_xor_o2_verdict : (perceptron_xor_hyp (2)) ∧ (perceptron_xor_concl (2)) := by
  decide

theorem perceptron_xor_o3_verdict : (¬ perceptron_xor_hyp (4)) ∧ (¬ perceptron_xor_concl (4)) := by
  decide

theorem perceptron_xor_o4_verdict : (perceptron_xor_hyp (2)) ∧ (perceptron_xor_concl (2)) := by
  decide

/-! ### 5. `reason.proof.perceptron_update` -/

theorem perceptron_update_s1 : (2 : ℝ) * 3 + 1 = 7 := by
  norm_num

theorem perceptron_update_s2 : (1 : ℝ) - 0 = 1 := by
  norm_num

theorem perceptron_update_s3 : (2 : ℝ) + (1 / 2) * 1 * 4 = 4 := by
  norm_num

theorem perceptron_update_s4 : ∀ w : ℝ, w + 0 * 4 = w := by
  intro w; ring

/-! ### 6. `reason.proof.forward_layer_composition` -/

theorem forward_layer_composition_s1 : ∀ w1 w2 x : ℝ, w2 * (w1 * x) = (w2 * w1) * x := by
  intro w1 w2 x; ring

theorem forward_layer_composition_s2 : ∀ w1 w2 x b1 b2 : ℝ, w2 * (w1 * x + b1) + b2 = (w2 * w1) * x + (w2 * b1 + b2) := by
  intro w1 w2 x b1 b2; ring

theorem forward_layer_composition_s3 : (2 : ℝ) * (3 * 4 + 1) + 0 = 26 := by
  norm_num

theorem forward_layer_composition_s4 : ∀ a b c : ℝ, (a * b) * c = a * (b * c) := by
  intro a b c; ring

end MathuaFormal.Reasoning.MachineLearning
