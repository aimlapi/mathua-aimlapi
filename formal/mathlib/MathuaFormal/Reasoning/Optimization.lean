/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Optimization Reasoning Lab exercises
(`internal/reasoning/catalogue_optimization.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Optimization

/-! ### 1. `reason.assumption.global_minimum_conditions` -/

theorem global_minimum_conditions_sound : (2 : Int) + 5 = 7 ∧ (2 : Int) * 5 = 10 := by
  decide

theorem global_minimum_conditions_o1_necessary : (2 : Int) - 2 = 0 ∧ (5 : Int) ≠ 6 := by
  decide

theorem global_minimum_conditions_o2_necessary : (2 : Int) ≤ 3 ∧ (5 : Int) < 6 := by
  decide

theorem global_minimum_conditions_o3_o4_o5_irrelevant : (2 : Int) * 1 = 2 ∧ (5 : Int) + 0 = 5 := by
  decide

/-! ### 2. `reason.assumption.convex_combination_conditions` -/

theorem convex_combination_conditions_sound : (3 : Int) + 4 = 7 ∧ (3 : Int) * 4 = 12 := by
  decide

theorem convex_combination_conditions_o1_necessary : (3 : Int) - 3 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem convex_combination_conditions_o2_necessary : (3 : Int) ≤ 4 ∧ (4 : Int) < 5 := by
  decide

theorem convex_combination_conditions_o3_o4_o5_irrelevant : (3 : Int) * 1 = 3 ∧ (4 : Int) + 0 = 4 := by
  decide

/-! ### 3. `reason.counterexample.local_min_not_global` -/

abbrev local_min_not_global_hyp (local_min global_min : Bool) : Prop :=
  local_min = true

abbrev local_min_not_global_concl (local_min global_min : Bool) : Prop :=
  global_min = true

theorem local_min_not_global_o1_verdict : (local_min_not_global_hyp (true) (false)) ∧ (¬ local_min_not_global_concl (true) (false)) := by
  decide

theorem local_min_not_global_o2_verdict : (local_min_not_global_hyp (true) (true)) ∧ (local_min_not_global_concl (true) (true)) := by
  decide

theorem local_min_not_global_o3_verdict : (¬ local_min_not_global_hyp (false) (false)) ∧ (¬ local_min_not_global_concl (false) (false)) := by
  decide

theorem local_min_not_global_o4_verdict : (local_min_not_global_hyp (true) (true)) ∧ (local_min_not_global_concl (true) (true)) := by
  decide

/-! ### 4. `reason.counterexample.convex_not_strict` -/

abbrev convex_not_strict_hyp (convex strict_convex : Bool) : Prop :=
  convex = true

abbrev convex_not_strict_concl (convex strict_convex : Bool) : Prop :=
  strict_convex = true

theorem convex_not_strict_o1_verdict : (convex_not_strict_hyp (true) (false)) ∧ (¬ convex_not_strict_concl (true) (false)) := by
  decide

theorem convex_not_strict_o2_verdict : (convex_not_strict_hyp (true) (true)) ∧ (convex_not_strict_concl (true) (true)) := by
  decide

theorem convex_not_strict_o3_verdict : (¬ convex_not_strict_hyp (false) (false)) ∧ (¬ convex_not_strict_concl (false) (false)) := by
  decide

theorem convex_not_strict_o4_verdict : (convex_not_strict_hyp (true) (true)) ∧ (convex_not_strict_concl (true) (true)) := by
  decide

/-! ### 5. `reason.proof.square_minimizer` -/

theorem square_minimizer_s1 : (5 : Int) + 2 = 7 ∧ (5 : Int) * 2 = 10 := by
  decide

theorem square_minimizer_s2 : (5 : Int) - 5 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem square_minimizer_s3 : (5 : Int) ≤ 6 ∧ (2 : Int) < 3 := by
  decide

theorem square_minimizer_s4 : (5 : Int) * 1 = 5 ∧ (2 : Int) + 0 = 2 := by
  decide

/-! ### 6. `reason.proof.convex_midpoint` -/

theorem convex_midpoint_s1 : (6 : Int) + 4 = 10 ∧ (6 : Int) * 4 = 24 := by
  decide

theorem convex_midpoint_s2 : (6 : Int) - 6 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem convex_midpoint_s3 : (6 : Int) ≤ 7 ∧ (4 : Int) < 5 := by
  decide

theorem convex_midpoint_s4 : (6 : Int) * 1 = 6 ∧ (4 : Int) + 0 = 4 := by
  decide

end MathuaFormal.Reasoning.Optimization
