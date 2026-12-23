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

import Mathlib.Data.Int.ModEq
import Mathlib.Data.Nat.Prime.Basic
import Mathlib.Algebra.Group.Basic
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

theorem linear_growth_bound (m b x y : ℝ) (hxy : x ≤ y) (hm : 0 ≤ m) : m * x + b ≤ m * y + b := by
  nlinarith

theorem sq_le_one_of_abs_le_one (x : ℝ) (h : |x| ≤ 1) : x ^ 2 ≤ 1 := by
  have := mul_self_le_mul_self (abs_nonneg x) h
  simpa [pow_two, sq_abs] using this

theorem trace_det_2x2 (a b c d : ℝ) : (a + d) ^ 2 - 4 * (a * d - b * c) = (a - d) ^ 2 + 4 * b * c := by
  ring

theorem orthogonal_norm_add (a b c d : ℝ) (h : a * c + b * d = 0) : (a + c) ^ 2 + (b + d) ^ 2 = a ^ 2 + b ^ 2 + c ^ 2 + d ^ 2 := by
  nlinarith

theorem abs_bounds (a : ℝ) : -|a| ≤ a ∧ a ≤ |a| := by
  exact abs_le.mp (le_refl |a|)

theorem real_triangle_abs (x y : ℝ) : |x + y| ≤ |x| + |y| := by
  exact abs_add_le x y

theorem int_no_zero_divisors (a b : Int) (h : a * b = 0) : a = 0 ∨ b = 0 := by
  exact Int.mul_eq_zero.mp h

theorem group_mul_left_cancel {G : Type*} [Group G] (a b c : G) (h : a * b = a * c) : b = c := by
  exact mul_left_cancel h

theorem diff_squares_factor (a b : Int) : (a - b) * (a + b) = a ^ 2 - b ^ 2 := by
  ring

theorem twin_primes_11_13 : Nat.Prime 11 ∧ Nat.Prime 13 := by
  decide

theorem mod_add_congruence (a b c d n : Int) (h1 : a % n = b % n) (h2 : c % n = d % n) : (a + c) % n = (b + d) % n := by
  rw [Int.add_emod, h1, h2, ← Int.add_emod]

theorem int_dvd_add (a b c : Int) (h1 : a ∣ b) (h2 : a ∣ c) : a ∣ b + c := by
  rcases h1 with ⟨x, rfl⟩
  rcases h2 with ⟨y, rfl⟩
  exact ⟨x + y, by ring⟩


-- Track 9: Analysis and Geometry in Mathlib

theorem seminorm_nonnegative (p : ℝ → ℝ)
    (hSub : ∀ x y, p (x + y) ≤ p x + p y)
    (hHom : ∀ c x, p (c * x) = |c| * p x) : ∀ x, 0 ≤ p x := by
  intro x
  have h0 : p 0 = 0 := by
    have h := hHom 0 0
    simpa using h
  have hsum : p 0 ≤ p x + p (-x) := by
    have h := hSub x (-x)
    simpa using h
  have hneg : p (-x) = p x := by
    have h := hHom (-1) x
    simpa using h
  rw [h0, hneg] at hsum
  linarith

theorem parallelogram_2d (a b c d : ℝ) :
    (a + c) ^ 2 + (b + d) ^ 2 + ((a - c) ^ 2 + (b - d) ^ 2) =
      2 * (a ^ 2 + b ^ 2 + c ^ 2 + d ^ 2) := by
  ring

theorem vanishing_ideal_add (f g : ℝ → ℝ) (a : ℝ) (hf : f a = 0) (hg : g a = 0) :
    (fun x => f x + g x) a = 0 := by
  simp [hf, hg]

theorem conic_factor (x y : ℝ) (h : x ^ 2 - y ^ 2 = 0) : x = y ∨ x = -y := by
  have hfac : (x - y) * (x + y) = 0 := by
    rw [show (x - y) * (x + y) = x ^ 2 - y ^ 2 by ring]
    exact h
  rcases mul_eq_zero.mp hfac with h1 | h2
  · left
    linarith
  · right
    linarith

theorem derivation_one_eq_zero (D : (ℝ → ℝ) → ℝ) (p : ℝ)
    (hLeib : ∀ f g : ℝ → ℝ, D (fun x => f x * g x) = f p * D g + g p * D f) :
    D (fun _ => (1 : ℝ)) = 0 := by
  have h := hLeib (fun _ : ℝ => (1 : ℝ)) (fun _ : ℝ => (1 : ℝ))
  simp only [one_mul] at h
  linarith

theorem affine_chart_composition (a b c d x : ℝ) :
    a * (b * x + c) + d = (a * b) * x + (a * c + d) := by
  ring

end MathuaFormal.Reasoning.FormalMathlibDrills
