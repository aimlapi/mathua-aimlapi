/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Offline Lean 4 verification of all Track 5 interactive Mathlib formal-proof
drills from internal/reasoning/catalogue_formal_tracks.go. Every theorem uses
selective Mathlib imports and standard axioms only.
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.FormalMathlibDrills

theorem binomial_square_int (a b : Int) :
    (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2 := by
  ring

theorem diff_of_cubes (a b : Int) :
    a ^ 3 - b ^ 3 = (a - b) * (a ^ 2 + a * b + b ^ 2) := by
  ring

theorem real_midpoint_between (a b : ℝ) (h : a < b) :
    a < (a + b) / 2 ∧ (a + b) / 2 < b := by
  constructor
  · linarith
  · linarith

theorem two_mul_le_sq_add_sq (x y : ℝ) :
    2 * x * y ≤ x ^ 2 + y ^ 2 := by
  nlinarith [sq_nonneg (x - y)]

theorem cauchy_schwarz_2d (a b c d : ℝ) :
    (a * c + b * d) ^ 2 ≤ (a ^ 2 + b ^ 2) * (c ^ 2 + d ^ 2) := by
  nlinarith [sq_nonneg (a * d - b * c)]

theorem squeeze_eps_bound (a x b L ε : ℝ) (hax : a ≤ x) (hxb : x ≤ b)
    (ha : L - ε < a) (hb : b < L + ε) :
    L - ε < x ∧ x < L + ε := by
  constructor
  · linarith
  · linarith

end MathuaFormal.Reasoning.FormalMathlibDrills
