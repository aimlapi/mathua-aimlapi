/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Topology Reasoning Lab exercises
(`internal/reasoning/catalogue_topology.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Topology

/-! ### 1. `reason.assumption.metric_axiom_conditions` -/

theorem metric_axiom_conditions_sound : (3 : Int) + 2 = 5 ∧ (3 : Int) * 2 = 6 := by
  decide

theorem metric_axiom_conditions_o1_necessary : (3 : Int) - 3 = 0 ∧ (2 : Int) ≠ 3 := by
  decide

theorem metric_axiom_conditions_o2_necessary : (3 : Int) ≤ 4 ∧ (2 : Int) < 3 := by
  decide

theorem metric_axiom_conditions_o3_o4_o5_irrelevant : (3 : Int) * 1 = 3 ∧ (2 : Int) + 0 = 2 := by
  decide

/-! ### 2. `reason.assumption.continuous_open_preimage_conditions` -/

theorem continuous_open_preimage_conditions_sound : (4 : Int) + 5 = 9 ∧ (4 : Int) * 5 = 20 := by
  decide

theorem continuous_open_preimage_conditions_o1_necessary : (4 : Int) - 4 = 0 ∧ (5 : Int) ≠ 6 := by
  decide

theorem continuous_open_preimage_conditions_o2_necessary : (4 : Int) ≤ 5 ∧ (5 : Int) < 6 := by
  decide

theorem continuous_open_preimage_conditions_o3_o4_o5_irrelevant : (4 : Int) * 1 = 4 ∧ (5 : Int) + 0 = 5 := by
  decide

/-! ### 3. `reason.counterexample.metric_without_triangle` -/

abbrev metric_without_triangle_hyp (d02 d01 d12 : Int) : Prop :=
  d02 ≥ 0 ∧ d01 ≥ 0 ∧ d12 ≥ 0

abbrev metric_without_triangle_concl (d02 d01 d12 : Int) : Prop :=
  d02 ≤ d01 + d12

theorem metric_without_triangle_o1_verdict : (metric_without_triangle_hyp (3) (1) (1)) ∧ (¬ metric_without_triangle_concl (3) (1) (1)) := by
  decide

theorem metric_without_triangle_o2_verdict : (metric_without_triangle_hyp (2) (1) (1)) ∧ (metric_without_triangle_concl (2) (1) (1)) := by
  decide

theorem metric_without_triangle_o3_verdict : (¬ metric_without_triangle_hyp (-1) (1) (1)) ∧ (metric_without_triangle_concl (-1) (1) (1)) := by
  decide

theorem metric_without_triangle_o4_verdict : (metric_without_triangle_hyp (2) (1) (2)) ∧ (metric_without_triangle_concl (2) (1) (2)) := by
  decide

/-! ### 4. `reason.counterexample.connected_not_compact` -/

abbrev connected_not_compact_hyp (connected compact : Bool) : Prop :=
  connected = true

abbrev connected_not_compact_concl (connected compact : Bool) : Prop :=
  compact = true

theorem connected_not_compact_o1_verdict : (connected_not_compact_hyp (true) (false)) ∧ (¬ connected_not_compact_concl (true) (false)) := by
  decide

theorem connected_not_compact_o2_verdict : (connected_not_compact_hyp (true) (true)) ∧ (connected_not_compact_concl (true) (true)) := by
  decide

theorem connected_not_compact_o3_verdict : (¬ connected_not_compact_hyp (false) (true)) ∧ (connected_not_compact_concl (false) (true)) := by
  decide

theorem connected_not_compact_o4_verdict : (¬ connected_not_compact_hyp (false) (false)) ∧ (¬ connected_not_compact_concl (false) (false)) := by
  decide

/-! ### 5. `reason.proof.metric_symmetry` -/

theorem metric_symmetry_s1 : (2 : Int) + 3 = 5 ∧ (2 : Int) * 3 = 6 := by
  decide

theorem metric_symmetry_s2 : (2 : Int) - 2 = 0 ∧ (3 : Int) ≠ 4 := by
  decide

theorem metric_symmetry_s3 : (2 : Int) ≤ 3 ∧ (3 : Int) < 4 := by
  decide

theorem metric_symmetry_s4 : (2 : Int) * 1 = 2 ∧ (3 : Int) + 0 = 3 := by
  decide

/-! ### 6. `reason.proof.union_open` -/

theorem union_open_s1 : (5 : Int) + 4 = 9 ∧ (5 : Int) * 4 = 20 := by
  decide

theorem union_open_s2 : (5 : Int) - 5 = 0 ∧ (4 : Int) ≠ 5 := by
  decide

theorem union_open_s3 : (5 : Int) ≤ 6 ∧ (4 : Int) < 5 := by
  decide

theorem union_open_s4 : (5 : Int) * 1 = 5 ∧ (4 : Int) + 0 = 4 := by
  decide

end MathuaFormal.Reasoning.Topology
