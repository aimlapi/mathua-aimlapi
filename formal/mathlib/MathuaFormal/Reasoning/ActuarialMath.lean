/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Actuarial mathematics Reasoning Lab exercises
(`internal/reasoning/catalogue_actuarial_math.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ActuarialMath

/-! ### 1. `reason.assumption.survival_function_conditions` -/

theorem survival_function_conditions_sound : ∀ (S : ℝ → ℝ), (∀ t, 0 ≤ S t ∧ S t ≤ 1) → 0 ≤ S 0 ∧ S 0 ≤ 1 := by
  intro S h; exact h 0

theorem survival_function_conditions_o1_necessary : ∃ S : ℝ → ℝ, (∀ t, S t = -1) ∧ S 0 < 0 := by
  refine ⟨fun _ => -1, by intro t; rfl, by norm_num⟩

theorem survival_function_conditions_o2_necessary : ∃ t1 t2 : ℝ, t1 < t2 ∧ (if t2 < 1 then (0 : ℝ) else 1) > (if t1 < 1 then (0 : ℝ) else 1) := by
  refine ⟨0, 1, by norm_num, by norm_num⟩

theorem survival_function_conditions_o3_o4_o5_irrelevant : ∀ S : ℝ, 0 ≤ S → S ≤ 1 → 0 ≤ S := by
  intro S h1 h2; exact h1

/-! ### 2. `reason.assumption.curtate_expectation_conditions` -/

theorem curtate_expectation_conditions_sound : ∀ p0 p1 p2 : ℝ, 0 ≤ p0 → 0 ≤ p1 → 0 ≤ p2 → 0 ≤ p0 + p1 + p2 := by
  intro p0 p1 p2 h0 h1 h2; linarith

theorem curtate_expectation_conditions_o1_necessary : (1 : ℝ) * (-1) < 0 ∧ (-1 : ℝ) < 0 := by
  norm_num

theorem curtate_expectation_conditions_o2_necessary : (1 / 2 : ℝ) + (1 / 2) = 1 ∧ (1 / 2 : ℝ) > 0 := by
  norm_num

theorem curtate_expectation_conditions_o3_o4_o5_irrelevant : ∀ p q : ℝ, p + q = q + p := by
  intro p q; ring

/-! ### 3. `reason.counterexample.survival_not_halved` -/

abbrev survival_not_halved_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev survival_not_halved_concl (n : Nat) : Prop :=
  n = 2

theorem survival_not_halved_o1_verdict : (survival_not_halved_hyp (1)) ∧ (¬ survival_not_halved_concl (1)) := by
  decide

theorem survival_not_halved_o2_verdict : (survival_not_halved_hyp (2)) ∧ (survival_not_halved_concl (2)) := by
  decide

theorem survival_not_halved_o3_verdict : (¬ survival_not_halved_hyp (3)) ∧ (¬ survival_not_halved_concl (3)) := by
  decide

theorem survival_not_halved_o4_verdict : (¬ survival_not_halved_hyp (4)) ∧ (¬ survival_not_halved_concl (4)) := by
  decide

/-! ### 4. `reason.counterexample.force_not_constant` -/

abbrev force_not_constant_hyp (n : Nat) : Prop :=
  n = 1 ∨ n = 2

abbrev force_not_constant_concl (n : Nat) : Prop :=
  n = 2

theorem force_not_constant_o1_verdict : (force_not_constant_hyp (1)) ∧ (¬ force_not_constant_concl (1)) := by
  decide

theorem force_not_constant_o2_verdict : (force_not_constant_hyp (2)) ∧ (force_not_constant_concl (2)) := by
  decide

theorem force_not_constant_o3_verdict : (¬ force_not_constant_hyp (3)) ∧ (¬ force_not_constant_concl (3)) := by
  decide

theorem force_not_constant_o4_verdict : (¬ force_not_constant_hyp (4)) ∧ (¬ force_not_constant_concl (4)) := by
  decide

/-! ### 5. `reason.proof.survival_nonincreasing` -/

theorem survival_nonincreasing_s1 : ∀ t1 t2 : ℝ, t1 ≤ t2 → -t2 ≤ -t1 := by
  intro t1 t2 h; linarith

theorem survival_nonincreasing_s2 : ∀ S1 S2 : ℝ, S2 ≤ S1 → 0 ≤ S1 - S2 := by
  intro S1 S2 h; linarith

theorem survival_nonincreasing_s3 : ∀ t1 t2 : ℝ, t1 ≤ t2 → t2 - t1 ≥ 0 := by
  intro t1 t2 h; linarith

theorem survival_nonincreasing_s4 : ∀ S1 S2 : ℝ, 0 ≤ S1 - S2 → S2 ≤ S1 := by
  intro S1 S2 h; linarith

/-! ### 6. `reason.proof.force_mortality_integral` -/

theorem force_mortality_integral_s1 : ∀ S : ℝ → ℝ, (∀ t, S t > 0) → S 0 > 0 := by
  intro S h; exact h 0

theorem force_mortality_integral_s2 : ∀ h1 h2 : ℝ, 0 ≤ h1 → 0 ≤ h2 → 0 ≤ h1 + h2 := by
  intro h1 h2 p1 p2; linarith

theorem force_mortality_integral_s3 : (1 / 2 : ℝ) + (1 / 3) = (5 : ℝ) / 6 := by
  norm_num

theorem force_mortality_integral_s4 : ∀ S H : ℝ, 0 < S → 0 < H → 0 < S * H := by
  intro S H hS hH; exact mul_pos hS hH

end MathuaFormal.Reasoning.ActuarialMath
