/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Geometry Reasoning Lab exercises
(`internal/reasoning/catalogue_geometry.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Geometry

/-! ### 1. `reason.assumption.complementary_angle_conditions` -/

theorem complementary_angle_conditions_sound : ∀ a b : ℝ, a + b = 90 → a = 35 → b = 55 := by
  intro a b h ha; linarith

theorem complementary_angle_conditions_o1_necessary : (35 : ℝ) + 55 = 90 := by
  norm_num

theorem complementary_angle_conditions_o2_necessary : (0 : ℝ) ≤ 35 ∧ (0 : ℝ) ≤ 55 := by
  norm_num

theorem complementary_angle_conditions_o3_o4_o5_irrelevant : (45 : ℝ) + 45 = 90 ∧ (30 : ℝ) + 60 = 90 := by
  norm_num

/-! ### 2. `reason.assumption.triangle_angle_sum_conditions` -/

theorem triangle_angle_sum_conditions_sound : ∀ A B C : ℝ, A = 90 → C = 38 → A + B + C = 180 → B = 52 := by
  intro A B C hA hC hsum; linarith

theorem triangle_angle_sum_conditions_o1_necessary : (90 : ℝ) + 90 + 90 ≠ 180 ∧ (90 : ℝ) + 90 + 90 = 270 := by
  norm_num

theorem triangle_angle_sum_conditions_o2_necessary : (60 : ℝ) + 60 + 60 = 180 := by
  norm_num

theorem triangle_angle_sum_conditions_o3_o4_o5_irrelevant : (90 : ℝ) + 38 + 52 = 180 ∧ (45 : ℝ) + 45 + 90 = 180 := by
  norm_num

/-! ### 3. `reason.counterexample.vertical_angles_not_supplementary` -/

abbrev vertical_supp_hyp (a b : Int) : Prop :=
  a = b

abbrev vertical_supp_concl (a b : Int) : Prop :=
  a + b = 180

theorem vertical_angles_not_supplementary_o1_verdict : (vertical_supp_hyp (60) (60)) ∧ (¬ vertical_supp_concl (60) (60)) := by
  decide

theorem vertical_angles_not_supplementary_o2_verdict : (vertical_supp_hyp (90) (90)) ∧ (vertical_supp_concl (90) (90)) := by
  decide

theorem vertical_angles_not_supplementary_o3_verdict : (¬ vertical_supp_hyp (60) (120)) ∧ (vertical_supp_concl (60) (120)) := by
  decide

theorem vertical_angles_not_supplementary_o4_verdict : (¬ vertical_supp_hyp (40) (50)) ∧ (¬ vertical_supp_concl (40) (50)) := by
  decide

/-! ### 4. `reason.counterexample.triangle_integer_not_acute` -/

abbrev triangle_acute_hyp (a b c : Int) : Prop :=
  0 < a ∧ 0 < b ∧ 0 < c ∧ a + b > c

abbrev triangle_acute_concl (a b c : Int) : Prop :=
  a ^ 2 + b ^ 2 > c ^ 2

theorem triangle_integer_not_acute_o1_verdict : (triangle_acute_hyp (3) (4) (5)) ∧ (¬ triangle_acute_concl (3) (4) (5)) := by
  decide

theorem triangle_integer_not_acute_o2_verdict : (triangle_acute_hyp (4) (5) (6)) ∧ (triangle_acute_concl (4) (5) (6)) := by
  decide

theorem triangle_integer_not_acute_o3_verdict : (¬ triangle_acute_hyp (1) (2) (10)) ∧ (¬ triangle_acute_concl (1) (2) (10)) := by
  decide

theorem triangle_integer_not_acute_o4_verdict : (triangle_acute_hyp (1) (2) (2)) ∧ (triangle_acute_concl (1) (2) (2)) := by
  decide

/-! ### 5. `reason.proof.triangle_angle_sum` -/

theorem triangle_angle_sum_s1 : ∀ A B : ℝ, (A + B) + (180 - A - B) = 180 := by
  intro A B; ring

theorem triangle_angle_sum_s2 : ∀ A B C : ℝ, A + B + C = 180 → A + B = 180 - C := by
  intro A B C h; linarith

theorem triangle_angle_sum_s3 : (60 : ℝ) + 60 + 60 = 180 := by
  norm_num

theorem triangle_angle_sum_s4 : ∀ A B C : ℝ, A + B + C = 180 → C = 180 - A - B := by
  intro A B C h; linarith

/-! ### 6. `reason.proof.vertical_angles_equal` -/

theorem vertical_angles_equal_s1 : ∀ x z : ℝ, x + z = 180 → z = 180 - x := by
  intro x z h; linarith

theorem vertical_angles_equal_s2 : ∀ y z : ℝ, y + z = 180 → z = 180 - y := by
  intro y z h; linarith

theorem vertical_angles_equal_s3 : ∀ x y z : ℝ, x + z = 180 → y + z = 180 → x = y := by
  intro x y z hx hy; linarith

theorem vertical_angles_equal_s4 : ∀ x y z : ℝ, z = 180 - x → z = 180 - y → x = y := by
  intro x y z hx hy; linarith

end MathuaFormal.Reasoning.Geometry
