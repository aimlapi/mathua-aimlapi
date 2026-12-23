/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Differential Geometry Reasoning Lab exercises
(`internal/reasoning/catalogue_differential_geometry.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.DifferentialGeometry

def HasLinearApprox (f : ℝ → ℝ) (x m : ℝ) : Prop :=
  ∀ ε > 0, ∃ δ > 0, ∀ h : ℝ, |h| < δ → |f (x + h) - f x - m * h| ≤ ε * |h|

/-! ### 1. `reason.assumption.linear_approx_continuity` -/

theorem linear_approx_continuity_sound (f : ℝ → ℝ) (x m : ℝ)
    (h : HasLinearApprox f x m) :
    ∀ ε > 0, ∃ δ > 0, ∀ h : ℝ, |h| < δ → |f (x + h) - f x| < ε := by
  intro ε hε
  rcases h 1 (by norm_num) with ⟨δ1, hδ1pos, hδ1⟩
  have hden : 0 < |m| + 1 := by linarith [abs_nonneg m]
  have hεden : 0 < ε / (|m| + 1) := div_pos hε hden
  let δ := min δ1 (ε / (|m| + 1))
  have hδpos : 0 < δ := lt_min hδ1pos hεden
  refine ⟨δ, hδpos, ?_⟩
  intro h hh
  have hh1 : |h| < δ1 := lt_of_lt_of_le hh (min_le_left _ _)
  have hh2 : |h| < ε / (|m| + 1) := lt_of_lt_of_le hh (min_le_right _ _)
  have happrox := hδ1 h hh1
  have hmul : (|m| + 1) * |h| < ε := by
    calc (|m| + 1) * |h| < (|m| + 1) * (ε / (|m| + 1)) :=
          mul_lt_mul_of_pos_left hh2 hden
      _ = ε := by rw [mul_comm, div_mul_cancel₀ _ (ne_of_gt hden)]
  have hbound : |f (x + h) - f x| ≤ (|m| + 1) * |h| := by
    calc |f (x + h) - f x| = |(f (x + h) - f x - m * h) + m * h| := by ring_nf
      _ ≤ |f (x + h) - f x - m * h| + |m * h| := abs_add_le _ _
      _ ≤ |h| + |m| * |h| := by
          have hmabs : |m * h| = |m| * |h| := abs_mul m h
          linarith
      _ = (|m| + 1) * |h| := by ring
  linarith

theorem linear_approx_continuity_o1_necessary :
    ∃ (f : ℝ → ℝ) (x : ℝ),
      ¬ (∀ ε > 0, ∃ δ > 0, ∀ h : ℝ, |h| < δ → |f (x + h) - f x| < ε) := by
  let f : ℝ → ℝ := fun t => if t = 0 then 1 else 0
  refine ⟨f, 0, ?_⟩
  intro hcont
  rcases hcont (1 / 2) (by norm_num) with ⟨δ, hδpos, hδ⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have hval : f (0 + h) - f 0 = -1 := by
    have hhne : h ≠ 0 := by dsimp [h]; linarith
    simp [f, hhne]
  have hclose := hδ h hh_abs
  rw [hval] at hclose
  norm_num at hclose

private theorem sq_has_linear_approx_zero :
    HasLinearApprox (fun x : ℝ => x ^ 2) 0 0 := by
  intro ε hε
  refine ⟨ε, hε, ?_⟩
  intro h hh
  have harg : (0 + h) ^ 2 - (0 : ℝ) ^ 2 - 0 * h = h ^ 2 := by ring
  rw [harg]
  have habs : |h ^ 2| = |h| ^ 2 := by rw [abs_pow]
  rw [habs]
  have hnonneg : 0 ≤ |h| := abs_nonneg h
  have hle : |h| * |h| ≤ ε * |h| := mul_le_mul_of_nonneg_right (le_of_lt hh) hnonneg
  rw [sq]
  exact hle

theorem linear_approx_continuity_o2_o3_o4_irrelevant :
    HasLinearApprox (fun x : ℝ => x ^ 2) 0 0 ∧
      ¬ Monotone (fun x : ℝ => x ^ 2) ∧
      ¬ (∃ a b : ℝ, ∀ x : ℝ, x ^ 2 = a * x + b) ∧
      ¬ (∀ x : ℝ, (-x) ^ 2 = - (x ^ 2)) := by
  constructor
  · exact sq_has_linear_approx_zero
  constructor
  · intro hmono
    have h := hmono (show (-1 : ℝ) ≤ 0 by norm_num)
    norm_num at h
  constructor
  · rintro ⟨a, b, hlin⟩
    have h0 := hlin 0
    have h1 := hlin 1
    have hm1 := hlin (-1)
    norm_num at h0 h1 hm1
    linarith
  · intro hodd
    have h := hodd 1
    norm_num at h

/-! ### 2. `reason.assumption.riemannian_metric_conditions` -/

theorem riemannian_metric_conditions_sound (a b c d : ℝ)
    (hsym : b = c) (ha : 0 < a) (hdet : 0 < a * d - b * c) :
    ∀ x y : ℝ, x ≠ 0 ∨ y ≠ 0 →
      0 < a * x ^ 2 + (b + c) * x * y + d * y ^ 2 := by
  subst c
  have h2 : b + b = 2 * b := by ring
  rw [h2]
  have hdet' : 0 < a * d - b ^ 2 := by simpa [pow_two] using hdet
  intro x y hne
  have hid : a * (a * x ^ 2 + 2 * b * x * y + d * y ^ 2) =
      (a * x + b * y) ^ 2 + (a * d - b ^ 2) * y ^ 2 := by ring
  have hpos : 0 < a * x ^ 2 + 2 * b * x * y + d * y ^ 2 := by
    by_cases hy : y = 0
    · have hx : x ≠ 0 := by
        rcases hne with hx | hy'
        · exact hx
        · exact absurd hy hy'
      subst hy
      have hx2 : 0 < x ^ 2 := sq_pos_of_ne_zero hx
      have hprod : 0 < a * x ^ 2 := mul_pos ha hx2
      nlinarith
    · have hy2 : 0 < y ^ 2 := sq_pos_of_ne_zero hy
      have hterm : 0 < (a * d - b ^ 2) * y ^ 2 := mul_pos hdet' hy2
      have hsq : 0 ≤ (a * x + b * y) ^ 2 := sq_nonneg _
      have hR : 0 < (a * x + b * y) ^ 2 + (a * d - b ^ 2) * y ^ 2 := by linarith
      have hmul : 0 < a * (a * x ^ 2 + 2 * b * x * y + d * y ^ 2) := by
        rw [hid]
        exact hR
      by_contra hcon
      push_neg at hcon
      have : a * (a * x ^ 2 + 2 * b * x * y + d * y ^ 2) ≤ 0 :=
        mul_nonpos_of_nonneg_of_nonpos (le_of_lt ha) hcon
      linarith
  exact hpos

theorem riemannian_metric_conditions_o1_necessary :
    ∃ a b c d : ℝ,
      0 < a ∧ 0 < a * d - b * c ∧ b ≠ c ∧
      ∃ x y : ℝ, (x ≠ 0 ∨ y ≠ 0) ∧
        ¬ 0 < a * x ^ 2 + (b + c) * x * y + d * y ^ 2 := by
  refine ⟨1, 0, 2, 1, by norm_num, by norm_num, by norm_num, 1, -1, by norm_num, ?_⟩
  norm_num

theorem riemannian_metric_conditions_o2_necessary :
    ∃ a b c d : ℝ,
      b = c ∧ 0 < a ∧
      ∃ x y : ℝ, (x ≠ 0 ∨ y ≠ 0) ∧
        ¬ 0 < a * x ^ 2 + (b + c) * x * y + d * y ^ 2 := by
  refine ⟨1, 0, 0, -1, by norm_num, by norm_num, 0, 1, by norm_num, ?_⟩
  norm_num

theorem riemannian_metric_conditions_o3_o4_o5_irrelevant :
    ∀ x y : ℝ, x ≠ 0 ∨ y ≠ 0 →
      0 < (1 : ℝ) * x ^ 2 + (0 + 0) * x * y + 1 * y ^ 2 := by
  intro x y hne
  have hQ : (1 : ℝ) * x ^ 2 + (0 + 0) * x * y + 1 * y ^ 2 = x ^ 2 + y ^ 2 := by ring
  rw [hQ]
  rcases hne with hx | hy
  · have hx2 : 0 < x ^ 2 := sq_pos_of_ne_zero hx
    have hy2 : 0 ≤ y ^ 2 := sq_nonneg y
    linarith
  · have hy2 : 0 < y ^ 2 := sq_pos_of_ne_zero hy
    have hx2 : 0 ≤ x ^ 2 := sq_nonneg x
    linarith

/-! ### 3. `reason.counterexample.derivative_zero_not_constant` -/

def ConstantNearZero (f : ℝ → ℝ) : Prop :=
  ∃ δ > 0, ∀ h : ℝ, |h| < δ → f h = f 0

private theorem not_constant_near_zero_sq : ¬ ConstantNearZero (fun x : ℝ => x ^ 2) := by
  rintro ⟨δ, hδ, hconst⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have heq := hconst h hh_abs
  have hpow : h ^ 2 = 0 := by simpa using heq
  have hpos : 0 < h ^ 2 := sq_pos_of_pos (by dsimp [h]; linarith)
  linarith

private theorem not_slope_zero_id : ¬ HasLinearApprox (fun x : ℝ => x) 0 0 := by
  intro happ
  rcases happ (1 / 2) (by norm_num) with ⟨δ, hδ, hbound⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have hpos : 0 < |h| := abs_pos.mpr (by dsimp [h]; linarith)
  have hb := hbound h hh_abs
  have hval : |(0 + h) - (0 : ℝ) - 0 * h| = |h| := by ring_nf
  rw [hval] at hb
  linarith

private theorem not_slope_zero_add_one :
    ¬ HasLinearApprox (fun x : ℝ => x + 1) 0 0 := by
  intro happ
  rcases happ (1 / 2) (by norm_num) with ⟨δ, hδ, hbound⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have hpos : 0 < |h| := abs_pos.mpr (by dsimp [h]; linarith)
  have hb := hbound h hh_abs
  have hval : |(0 + h + 1) - ((0 : ℝ) + 1) - 0 * h| = |h| := by ring_nf
  rw [hval] at hb
  linarith

private theorem const_has_linear_approx (c : ℝ) :
    HasLinearApprox (fun _ : ℝ => c) 0 0 := by
  intro ε hε
  refine ⟨1, by norm_num, ?_⟩
  intro h _hh
  have hval : c - c - 0 * h = 0 := by ring
  rw [hval, abs_zero]
  have hnonneg : 0 ≤ ε * |h| := mul_nonneg (le_of_lt hε) (abs_nonneg h)
  exact hnonneg

private theorem not_constant_near_zero_id : ¬ ConstantNearZero (fun x : ℝ => x) := by
  rintro ⟨δ, hδ, hconst⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have heq := hconst h hh_abs
  have hne : h ≠ 0 := by dsimp [h]; linarith
  exact hne heq

private theorem not_constant_near_zero_add_one :
    ¬ ConstantNearZero (fun x : ℝ => x + 1) := by
  rintro ⟨δ, hδ, hconst⟩
  let h : ℝ := δ / 2
  have hh_abs : |h| < δ := by
    have hhpos : 0 < h := by dsimp [h]; linarith
    rw [abs_of_pos hhpos]
    dsimp [h]
    linarith
  have heq := hconst h hh_abs
  have heq' : h + 1 = 1 := by simpa using heq
  have hne : h ≠ 0 := by dsimp [h]; linarith
  exact hne (by linarith)

private theorem constant_near_zero_const (c : ℝ) : ConstantNearZero (fun _ : ℝ => c) := by
  refine ⟨1, by norm_num, ?_⟩
  intro h _hh
  rfl

theorem derivative_zero_not_constant_o1_verdict :
    HasLinearApprox (fun x : ℝ => x ^ 2) 0 0 ∧
      ¬ ConstantNearZero (fun x : ℝ => x ^ 2) :=
  ⟨sq_has_linear_approx_zero, not_constant_near_zero_sq⟩

theorem derivative_zero_not_constant_o2_verdict :
    ¬ HasLinearApprox (fun x : ℝ => x) 0 0 ∧
      ¬ ConstantNearZero (fun x : ℝ => x) :=
  ⟨not_slope_zero_id, not_constant_near_zero_id⟩

theorem derivative_zero_not_constant_o3_verdict :
    HasLinearApprox (fun _ : ℝ => (3 : ℝ)) 0 0 ∧
      ConstantNearZero (fun _ : ℝ => (3 : ℝ)) :=
  ⟨const_has_linear_approx 3, constant_near_zero_const 3⟩

theorem derivative_zero_not_constant_o4_verdict :
    ¬ HasLinearApprox (fun x : ℝ => x + 1) 0 0 ∧
      ¬ ConstantNearZero (fun x : ℝ => x + 1) :=
  ⟨not_slope_zero_add_one, not_constant_near_zero_add_one⟩

/-! ### 4. `reason.counterexample.symmetric_not_positive_definite` -/

def SymForm (a b c d : ℝ) : Prop := b = c
def PosDefForm (a b c d : ℝ) : Prop :=
  ∀ x y : ℝ, x ≠ 0 ∨ y ≠ 0 →
    0 < a * x ^ 2 + (b + c) * x * y + d * y ^ 2

private theorem pos_def_scalar (k : ℝ) (hk : 0 < k) :
    PosDefForm k 0 0 k := by
  intro x y hne
  have hQ : k * x ^ 2 + (0 + 0) * x * y + k * y ^ 2 = k * x ^ 2 + k * y ^ 2 := by ring
  rw [hQ]
  rcases hne with hx | hy
  · have hx2 : 0 < x ^ 2 := sq_pos_of_ne_zero hx
    have hy2 : 0 ≤ y ^ 2 := sq_nonneg y
    have hkx : 0 < k * x ^ 2 := mul_pos hk hx2
    nlinarith
  · have hy2 : 0 < y ^ 2 := sq_pos_of_ne_zero hy
    have hx2 : 0 ≤ x ^ 2 := sq_nonneg x
    have hky : 0 < k * y ^ 2 := mul_pos hk hy2
    nlinarith

theorem symmetric_not_positive_definite_o1_verdict :
    SymForm 1 0 0 1 ∧ PosDefForm 1 0 0 1 := by
  constructor
  · norm_num [SymForm]
  · simpa using pos_def_scalar 1 (by norm_num)

theorem symmetric_not_positive_definite_o2_verdict :
    SymForm 1 0 0 (-1) ∧ ¬ PosDefForm 1 0 0 (-1) := by
  constructor
  · norm_num [SymForm]
  · intro h
    have hneg := h 0 1 (by norm_num)
    norm_num at hneg

theorem symmetric_not_positive_definite_o3_verdict :
    ¬ SymForm 1 0 1 0 ∧ ¬ PosDefForm 1 0 1 0 := by
  constructor
  · norm_num [SymForm]
  · intro h
    have hneg := h 0 1 (by norm_num)
    norm_num at hneg

theorem symmetric_not_positive_definite_o4_verdict :
    SymForm 2 0 0 2 ∧ PosDefForm 2 0 0 2 := by
  constructor
  · norm_num [SymForm]
  · simpa using pos_def_scalar 2 (by norm_num)

/-! ### 5. `reason.proof.derivation_constant_rule` -/

theorem derivation_constant_rule_s1 (D : (ℝ → ℝ) → ℝ) (p : ℝ)
    (hLeib : ∀ f g : ℝ → ℝ, D (fun x => f x * g x) = f p * D g + g p * D f) :
    D (fun x => (1 : ℝ) * (1 : ℝ)) =
      (1 : ℝ) * D (fun _ : ℝ => (1 : ℝ)) + (1 : ℝ) * D (fun _ : ℝ => (1 : ℝ)) := by
  exact hLeib (fun _ : ℝ => (1 : ℝ)) (fun _ : ℝ => (1 : ℝ))

theorem derivation_constant_rule_s2 (D : (ℝ → ℝ) → ℝ) (p : ℝ)
    (hLeib : ∀ f g : ℝ → ℝ, D (fun x => f x * g x) = f p * D g + g p * D f) :
    D (fun _ : ℝ => (1 : ℝ)) =
      D (fun _ : ℝ => (1 : ℝ)) + D (fun _ : ℝ => (1 : ℝ)) := by
  have h := hLeib (fun _ : ℝ => (1 : ℝ)) (fun _ : ℝ => (1 : ℝ))
  simpa using h

theorem derivation_constant_rule_s3 (D : (ℝ → ℝ) → ℝ) (p : ℝ)
    (hLeib : ∀ f g : ℝ → ℝ, D (fun x => f x * g x) = f p * D g + g p * D f) :
    D (fun _ : ℝ => (1 : ℝ)) = 2 * D (fun _ : ℝ => (1 : ℝ)) := by
  have h := derivation_constant_rule_s2 D p hLeib
  linarith

theorem derivation_constant_rule_s4 (D : (ℝ → ℝ) → ℝ) (p : ℝ)
    (hLeib : ∀ f g : ℝ → ℝ, D (fun x => f x * g x) = f p * D g + g p * D f) :
    D (fun _ : ℝ => (1 : ℝ)) = 0 := by
  have h := derivation_constant_rule_s3 D p hLeib
  linarith

/-! ### 6. `reason.proof.affine_chart_composition` -/

theorem affine_chart_composition_s1 (a b c d x : ℝ) :
    a * (b * x + c) + d = a * (b * x) + a * c + d := by ring

theorem affine_chart_composition_s2 (a b c d x : ℝ) :
    a * (b * x) + a * c + d = (a * b) * x + a * c + d := by ring

theorem affine_chart_composition_s3 (a b c d x : ℝ) :
    (a * b) * x + a * c + d = (a * b) * x + (a * c + d) := by ring

theorem affine_chart_composition_s4 (a b c d x : ℝ) :
    a * (b * x + c) + d = (a * b) * x + (a * c + d) := by ring

end MathuaFormal.Reasoning.DifferentialGeometry
