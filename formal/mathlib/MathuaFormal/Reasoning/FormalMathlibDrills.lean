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


-- Track 11: Mathematical Physics in Mathlib

theorem mech_energy_conservation (m g h_i h_f v_i v_f : ℝ)
    (hKin : v_f ^ 2 - v_i ^ 2 = 2 * g * (h_i - h_f)) :
    (1 / 2 : ℝ) * m * v_f ^ 2 + m * g * h_f =
      (1 / 2 : ℝ) * m * v_i ^ 2 + m * g * h_i := by
  have hm := congrArg (fun x : ℝ => (1 / 2 : ℝ) * m * x) hKin
  nlinarith [hm]

theorem em_faraday_flux_change (A dB dt : ℝ) (_hdt : dt ≠ 0) :
    -((dB * A) / dt) = -(dB / dt) * A := by
  ring

theorem thermo_carnot_efficiency (QH QC TH TC : ℝ) (hQH : QH ≠ 0)
    (_hTH : TH ≠ 0) (hRatio : QC / QH = TC / TH) :
    (QH - QC) / QH = 1 - TC / TH := by
  rw [sub_div, div_self hQH, hRatio]

theorem qm_box_energy (n h m L : ℝ) (_hm : m ≠ 0) (_hL : L ≠ 0) :
    (n * h / (2 * L)) ^ 2 / (2 * m) = n ^ 2 * h ^ 2 / (8 * m * L ^ 2) := by
  ring

theorem mathphys_schwarzschild_horizon (G M c r : ℝ) (hc : c ≠ 0) (hr : r ≠ 0)
    (h : 1 - 2 * G * M / (c ^ 2 * r) = 0) : r = 2 * G * M / c ^ 2 := by
  have hc2 : c ^ 2 ≠ 0 := pow_ne_zero 2 hc
  have hden : c ^ 2 * r ≠ 0 := mul_ne_zero hc2 hr
  have hmul := congrArg (fun x : ℝ => x * (c ^ 2 * r)) h
  have h1 : (1 - 2 * G * M / (c ^ 2 * r)) * (c ^ 2 * r) =
      c ^ 2 * r - 2 * G * M := by
    rw [sub_mul, one_mul, div_mul_cancel₀ _ hden]
  dsimp only at hmul
  rw [h1, zero_mul] at hmul
  have hc2r : c ^ 2 * r = 2 * G * M := by linarith
  have h4 : r * c ^ 2 = (2 * G * M / c ^ 2) * c ^ 2 := by
    calc r * c ^ 2 = c ^ 2 * r := by ring
      _ = 2 * G * M := hc2r
      _ = (2 * G * M / c ^ 2) * c ^ 2 := by rw [div_mul_cancel₀ _ hc2]
  exact mul_right_cancel₀ hc2 h4

theorem mathphys_poisson_antisymmetry (u v : ℝ × ℝ) :
    u.1 * v.2 - u.2 * v.1 = -(v.1 * u.2 - v.2 * u.1) := by
  ring


-- Track 13: Analysis and Applied Mathematics in Mathlib

theorem actuarial_survival_nonincreasing (s0 s1 : ℝ) (h : s1 ≤ s0) : 0 ≤ s0 - s1 := by
  linarith

theorem fluids_material_derivative_linear (a b c x : ℝ) : a * (b + c * x) = a * b + a * c * x := by
  ring

theorem ode_linear_cancellation (P y Q : ℝ) : P * y + (Q - P * y) = Q := by
  ring

theorem bio_doubling_step (n0 : ℝ) : n0 * (1 + 1) = 2 * n0 := by
  ring

theorem topo_metric_symmetry (x y : ℝ) : |x - y| = |y - x| := by
  exact abs_sub_comm x y

theorem numa_absolute_error_nonnegative (x xhat : ℝ) : 0 ≤ |x - xhat| := by
  exact abs_nonneg (x - xhat)

theorem optim_square_min_at_zero (x : ℝ) : 0 ≤ (x - 3) ^ 2 := by
  exact sq_nonneg (x - 3)

theorem sigctrl_energy_sum_nonnegative (e1 e2 : ℝ) (h1 : 0 ≤ e1) (h2 : 0 ≤ e2) : 0 ≤ e1 + e2 := by
  linarith

theorem info_chain_rule_identity (a b c : ℝ) : a + b + c = a + (b + c) := by
  ring

theorem complex_mul_expand (a b c d : ℝ) : a * c - b * d + (a * d + b * c) = a * c + a * d + b * c - b * d := by
  ring

theorem calc3_mixed_partial_symmetric (fxy fyx : ℝ) (h : fxy = fyx) : fxy - fyx = 0 := by
  linarith


-- Added second paired drills for the remaining domains

theorem actuarial_survival_drop (s0 s1 : ℝ) (h : s1 ≤ s0) : 0 ≤ s0 - s1 := by
  linarith


-- Added second paired drills for the remaining domains

theorem fluids_strain_split (a b : ℝ) : (a + b) / 2 + (a - b) / 2 = a := by
  ring


-- Added second paired drills for the remaining domains

theorem ode_characteristic_roots (r1 r2 : ℝ) : (r1 + r2) - r2 = r1 ∧ r1 * r2 = r2 * r1 := by
  constructor <;> ring


-- Added second paired drills for the remaining domains

theorem bio_logistic_equilibrium (r n k : ℝ) (h : n = k) : r * n * (k - n) = 0 := by
  rw [h]
  ring


-- Added second paired drills for the remaining domains

theorem topo_union_open (x a r : ℝ) (h : |x - a| < r) : x - r < a ∧ a < x + r := by
  have h' := abs_lt.mp h
  constructor <;> linarith [h'.1, h'.2]


-- Added second paired drills for the remaining domains

theorem numa_bisection_width (a b : ℝ) : (b - (a + b) / 2) * 2 = b - a := by
  ring


-- Added second paired drills for the remaining domains

theorem optim_convex_midpoint (a b : ℝ) (h : a ≤ b) : a ≤ (a + b) / 2 ∧ (a + b) / 2 ≤ b := by
  constructor <;> linarith


-- Added second paired drills for the remaining domains

theorem sigctrl_delta_identity (x0 x1 : ℝ) : x0 * 1 + x1 * 0 = x0 := by
  ring


-- Added second paired drills for the remaining domains

theorem info_kl_nonnegative (p q : ℝ) : 0 ≤ (p - q) ^ 2 := by
  nlinarith [sq_nonneg (p - q)]


-- Added second paired drills for the remaining domains

theorem complex_conjugate_sum (a b c d : ℝ) : ((a + c, -(b + d)) : ℝ × ℝ) = (a + c, (-b) + (-d)) := by
  exact Prod.ext rfl (by ring)


-- Added second paired drills for the remaining domains

theorem calc3_directional_derivative : (2 : ℝ) * 1 * (3 / 5) + 2 * 2 * (4 / 5) = 22 / 5 := by
  norm_num

end MathuaFormal.Reasoning.FormalMathlibDrills
