/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 universal Go generator invariants (`MathuaCore`, Init/Std only, zero Mathlib).
Each theorem proves a parametric construction invariant relied on by Mathua's
problem generators (`internal/generator/{algebra,numtheory,linalg,optimization}`).
-/

namespace MathuaCore.Generators.Invariants

/-! ### 1. Distinct integer-root quadratic constructor (`alg.quad.solve_factor`) -/

def evalQuad (a b c x : Int) : Int := a * x * x + b * x + c

theorem quad_factored_roots_expand (r₁ r₂ x : Int) :
    evalQuad 1 (-(r₁ + r₂)) (r₁ * r₂) x = (x - r₁) * (x - r₂) := by
  unfold evalQuad
  grind

theorem quad_factored_distinct_discriminant (r₁ r₂ : Int) (hne : r₁ ≠ r₂) :
    0 < (-(r₁ + r₂)) * (-(r₁ + r₂)) - 4 * 1 * (r₁ * r₂) := by
  have hEq : (-(r₁ + r₂)) * (-(r₁ + r₂)) - 4 * 1 * (r₁ * r₂) = (r₁ - r₂) * (r₁ - r₂) := by
    grind
  rw [hEq]
  have hnz : r₁ - r₂ ≠ 0 := by omega
  have hcases : r₁ - r₂ < 0 ∨ 0 < r₁ - r₂ := by omega
  rcases hcases with hneg | hpos
  · exact Int.mul_pos_of_neg_of_neg hneg hneg
  · exact Int.mul_pos hpos hpos

theorem quad_factored_root_characterization (r₁ r₂ x : Int) :
    evalQuad 1 (-(r₁ + r₂)) (r₁ * r₂) x = 0 ↔ x = r₁ ∨ x = r₂ := by
  rw [quad_factored_roots_expand]
  constructor
  · intro h
    rcases Int.mul_eq_zero.mp h with h1 | h2
    · left; omega
    · right; omega
  · rintro (rfl | rfl) <;> grind

/-! ### 2. Euclidean GCD step invariant (`nt.basics.gcd_euclidean`) -/

theorem gcd_step_invariant (a b : Nat) :
    Nat.gcd a b = Nat.gcd b (a % b) := by
  rw [Nat.gcd_comm a b, Nat.gcd_rec b a, Nat.gcd_comm]

theorem gcd_common_divisor_mod (d a b : Nat) (ha : d ∣ a) (hb : d ∣ b) :
    d ∣ (a % b) := by
  rcases ha with ⟨ka, rfl⟩
  rcases hb with ⟨kb, rfl⟩
  have hDiv := Nat.div_add_mod (d * ka) (d * kb)
  -- a = b * q + r -> r = a - b * q
  have hSub : (d * ka) % (d * kb) = d * ka - (d * kb) * ((d * ka) / (d * kb)) := by omega
  rw [hSub]
  have hMul : (d * kb) * ((d * ka) / (d * kb)) = d * (kb * ((d * ka) / (d * kb))) := by
    rw [Nat.mul_assoc]
  rw [hMul, ← Nat.mul_sub]
  exact ⟨ka - kb * ((d * ka) / (d * kb)), rfl⟩

/-! ### 3. Modular congruence arithmetic (`nt.basics.modular`) -/

theorem mod_add_compat (m a₁ a₂ b₁ b₂ : Nat)
    (ha : a₁ % m = a₂ % m) (hb : b₁ % m = b₂ % m) :
    (a₁ + b₁) % m = (a₂ + b₂) % m := by
  rw [Nat.add_mod, ha, hb, ← Nat.add_mod]

theorem mod_mul_compat (m a₁ a₂ b₁ b₂ : Nat)
    (ha : a₁ % m = a₂ % m) (hb : b₁ % m = b₂ % m) :
    (a₁ * b₁) % m = (a₂ * b₂) % m := by
  rw [Nat.mul_mod, ha, hb, ← Nat.mul_mod]

theorem crt_uniqueness (m n x y : Nat) (hcop : Nat.Coprime m n)
    (h1 : x % m = y % m) (h2 : x % n = y % n) (hle : y ≤ x) :
    (x - y) % (m * n) = 0 := by
  have hm : m ∣ (x - y) := by
    have hmod : (x - y) % m = 0 := by
      have hx := Nat.div_add_mod x m
      have hy := Nat.div_add_mod y m
      have hq : y / m ≤ x / m := Nat.div_le_div_right hle
      have hSub : x - y = m * (x / m - y / m) := by
        rw [Nat.mul_sub]
        omega
      rw [hSub, Nat.mul_mod_right]
    exact Nat.dvd_of_mod_eq_zero hmod
  have hn : n ∣ (x - y) := by
    have hmod : (x - y) % n = 0 := by
      have hx := Nat.div_add_mod x n
      have hy := Nat.div_add_mod y n
      have hq : y / n ≤ x / n := Nat.div_le_div_right hle
      have hSub : x - y = n * (x / n - y / n) := by
        rw [Nat.mul_sub]
        omega
      rw [hSub, Nat.mul_mod_right]
    exact Nat.dvd_of_mod_eq_zero hmod
  exact Nat.mod_eq_zero_of_dvd (hcop.mul_dvd_of_dvd_of_dvd hm hn)

/-! ### 4. Unimodular 2x2 integer matrix constructor (`linalg.det.2x2`) -/

def det2 (a b c d : Int) : Int := a * d - b * c

theorem unimodular_2x2_det_one (k m : Int) :
    det2 (1 + k * m) k m 1 = 1 := by
  unfold det2
  grind

theorem unimodular_2x2_exact_inverse (k m x y : Int) :
    let u := (1 + k * m) * x + k * y
    let v := m * x + 1 * y
    (1 * u + (-k) * v = x) ∧ ((-m) * u + (1 + k * m) * v = y) := by
  dsimp only
  constructor <;> grind

/-! ### 5. Strictly convex quadratic minimum (`optim.local_global`) -/

theorem convex_quad_global_min (a x₀ c x : Int) (ha : 0 < a) :
    c ≤ a * (x - x₀) * (x - x₀) + c := by
  have hsq : 0 ≤ (x - x₀) * (x - x₀) := by
    have hcases : x - x₀ < 0 ∨ x - x₀ = 0 ∨ 0 < x - x₀ := by omega
    rcases hcases with hneg | hzero | hpos
    · exact Int.le_of_lt (Int.mul_pos_of_neg_of_neg hneg hneg)
    · rw [hzero]; decide
    · exact Int.le_of_lt (Int.mul_pos hpos hpos)
  have hmul : 0 ≤ a * ((x - x₀) * (x - x₀)) := Int.mul_nonneg (by omega) hsq
  have hassoc : a * (x - x₀) * (x - x₀) = a * ((x - x₀) * (x - x₀)) := by grind
  omega

theorem convex_quad_unique_minimizer (a x₀ c x : Int) (ha : 0 < a)
    (hmin : a * (x - x₀) * (x - x₀) + c = c) :
    x = x₀ := by
  have hprod : a * ((x - x₀) * (x - x₀)) = 0 := by grind
  rcases Int.mul_eq_zero.mp hprod with ha0 | hsq0
  · omega
  · rcases Int.mul_eq_zero.mp hsq0 with hx | hx <;> omega

/-! ### 6. Box-constraint projection invariant (`optim.convex_set`) -/

def clampBox (lo hi x : Int) : Int :=
  if x < lo then lo else if hi < x then hi else x

theorem clampBox_feasible (lo hi x : Int) (hle : lo ≤ hi) :
    lo ≤ clampBox lo hi x ∧ clampBox lo hi x ≤ hi := by
  unfold clampBox
  by_cases h1 : x < lo
  · simp [h1, hle]
  · by_cases h2 : hi < x
    · simp [h1, h2, hle]
    · simp [h1, h2]; omega

theorem clampBox_idempotent (lo hi x : Int) (hle : lo ≤ hi) :
    clampBox lo hi (clampBox lo hi x) = clampBox lo hi x := by
  unfold clampBox
  by_cases h1 : x < lo
  · have hlt1 : ¬ lo < lo := by omega
    have hlt2 : ¬ hi < lo := by omega
    simp [h1, hlt1, hlt2]
  · by_cases h2 : hi < x
    · have hlt1 : ¬ hi < lo := by omega
      have hlt2 : ¬ hi < hi := by omega
      simp [h1, h2, hlt1, hlt2]
    · simp [h1, h2]

end MathuaCore.Generators.Invariants
