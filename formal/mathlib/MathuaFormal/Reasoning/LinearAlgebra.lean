/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of all 18 Linear Algebra Reasoning Lab exercises
(`internal/reasoning/catalogue_linear_algebra.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Data.Complex.Basic
import Mathlib.Data.Matrix.Basic
import Mathlib.LinearAlgebra.Matrix.Determinant.Basic
import Mathlib.LinearAlgebra.Matrix.NonsingularInverse
import Mathlib.LinearAlgebra.Matrix.ToLin
import Mathlib.LinearAlgebra.Dimension.RankNullity
import Mathlib.LinearAlgebra.Dimension.Finrank
import Mathlib.LinearAlgebra.Dimension.DivisionRing
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum

open Matrix Finset

namespace MathuaFormal.Reasoning.LinearAlgebra

/-! ### 1. `reason.assumption.basis_conditions` -/

theorem basis_o1_o2_o3_sound {n k : ℕ} (v : Fin k → (Fin n → ℝ))
    (hSpan : Submodule.span ℝ (Set.range v) = ⊤)
    (hIndep : LinearIndependent ℝ v) :
    Nonempty (Module.Basis (Fin k) ℝ (Fin n → ℝ)) ∧ k = n := by
  let b : Module.Basis (Fin k) ℝ (Fin n → ℝ) := Module.Basis.mk hIndep (by rw [hSpan])
  refine ⟨⟨b⟩, ?_⟩
  have h1 := Module.finrank_eq_card_basis b
  simp only [Module.finrank_pi, Fintype.card_fin] at h1
  exact h1.symm

theorem basis_o1_necessary :
    let v : Fin 1 → (Fin 2 → ℝ) := ![ ![1, 0] ]
    LinearIndependent ℝ v ∧ Submodule.span ℝ (Set.range v) ≠ ⊤ := by
  dsimp only
  refine ⟨?_, ?_⟩
  · rw [Fintype.linearIndependent_iff]
    intro g hg i
    fin_cases i
    have h0 := congrFun hg 0
    simp at h0
    exact h0
  · intro hTop
    have hMem : (![0, 1] : Fin 2 → ℝ) ∈ Submodule.span ℝ (Set.range (![ ![1, 0] ] : Fin 1 → (Fin 2 → ℝ))) := by
      rw [hTop]; trivial
    rw [Submodule.mem_span_range_iff_exists_fun] at hMem
    rcases hMem with ⟨c, hc⟩
    have h1 := congrFun hc 1
    simp at h1

theorem basis_o2_necessary :
    let v : Fin 3 → (Fin 2 → ℝ) := ![ ![1, 0], ![0, 1], ![0, 0] ]
    Submodule.span ℝ (Set.range v) = ⊤ ∧ ¬ LinearIndependent ℝ v := by
  dsimp only
  refine ⟨?_, ?_⟩
  · rw [eq_top_iff]
    intro x _
    rw [Submodule.mem_span_range_iff_exists_fun]
    refine ⟨![x 0, x 1, 0], ?_⟩
    ext i
    fin_cases i <;> simp [Fin.sum_univ_three]
  · intro hIndep
    rw [Fintype.linearIndependent_iff] at hIndep
    have h0 : (0 : ℝ) = 1 := by
      have := hIndep ![0, 0, 1] (by ext i; fin_cases i <;> simp [Fin.sum_univ_three]) 2
      simpa using this.symm
    norm_num at h0

theorem basis_o4_sufficient {n : ℕ} (v : Fin n → (Fin n → ℝ))
    (hNonzero : ∀ i, v i ≠ 0)
    (hOrth : ∀ i j, i ≠ j → dotProduct (v i) (v j) = 0) :
    LinearIndependent ℝ v := by
  rw [Fintype.linearIndependent_iff]
  intro c hc i
  have hDot : dotProduct (v i) (∑ j : Fin n, c j • v j) = 0 := by
    rw [hc, dotProduct_zero]
  rw [dotProduct_sum] at hDot
  have hSingle : ∑ j : Fin n, dotProduct (v i) (c j • v j) = c i * dotProduct (v i) (v i) := by
    rw [Finset.sum_eq_single i]
    · simp [dotProduct_smul, smul_eq_mul]
    · intro j _ hji
      simp [dotProduct_smul, hOrth i j hji.symm]
    · intro hi; exact (hi (Finset.mem_univ i)).elim
  rw [hSingle] at hDot
  have hSelfPos : dotProduct (v i) (v i) ≠ 0 := by
    intro hZero
    apply hNonzero i
    ext k
    have hSum : ∑ j : Fin n, v i j * v i j = 0 := hZero
    have hNonneg : ∀ j ∈ (Finset.univ : Finset (Fin n)), 0 ≤ v i j * v i j :=
      fun j _ => mul_self_nonneg (v i j)
    have hk := (Finset.sum_eq_zero_iff_of_nonneg hNonneg).mp hSum k (Finset.mem_univ k)
    exact mul_self_eq_zero.mp hk
  exact (mul_eq_zero.mp hDot).resolve_right hSelfPos

theorem basis_o4_o5_irrelevant_unnecessary :
    let v : Fin 2 → (Fin 2 → ℝ) := ![ ![1, 0], ![1, 1] ]
    LinearIndependent ℝ v ∧ dotProduct (v 0) (v 1) ≠ 0 ∧ v 0 1 = 0 := by
  dsimp only
  refine ⟨?_, ?_, by simp⟩
  · rw [Fintype.linearIndependent_iff]
    intro c hc i
    have h0 := congrFun hc 0
    have h1 := congrFun hc 1
    simp [Fin.sum_univ_two] at h0 h1
    fin_cases i
    · exact (show c 0 = 0 by linarith)
    · exact (show c 1 = 0 by linarith)
  · simp [dotProduct, Fin.sum_univ_two]

/-! ### 2. `reason.counterexample.dependent_span` -/

private def depSpanO1 : Fin 4 → (Fin 3 → ℝ) := ![ ![1, 0, 0], ![0, 1, 0], ![0, 0, 1], ![0, 0, 0] ]
private def depSpanO2 : Fin 4 → (Fin 3 → ℝ) := ![ ![1, 0, 0], ![0, 1, 0], ![1, 1, 0], ![1, -1, 0] ]
private def depSpanO3 : Fin 3 → (Fin 3 → ℝ) := ![ ![1, 0, 0], ![0, 1, 0], ![0, 0, 1] ]
private def depSpanO4 : Fin 3 → (Fin 3 → ℝ) := ![ ![1, 0, 0], ![0, 1, 0], ![1, 1, 0] ]

theorem dependent_span_o1_verdict :
    ¬ LinearIndependent ℝ depSpanO1 ∧ Submodule.span ℝ (Set.range depSpanO1) = ⊤ := by
  refine ⟨?_, ?_⟩
  · intro hIndep
    rw [Fintype.linearIndependent_iff] at hIndep
    have := hIndep ![0, 0, 0, 1] (by ext i; fin_cases i <;> simp [depSpanO1, Fin.sum_univ_four]) 3
    simp at this
  · rw [eq_top_iff]
    intro x _
    rw [Submodule.mem_span_range_iff_exists_fun]
    refine ⟨![x 0, x 1, x 2, 0], ?_⟩
    ext i; fin_cases i <;> simp [depSpanO1, Fin.sum_univ_four]

theorem dependent_span_o2_verdict :
    ¬ LinearIndependent ℝ depSpanO2 ∧ Submodule.span ℝ (Set.range depSpanO2) ≠ ⊤ := by
  refine ⟨?_, ?_⟩
  · intro hIndep
    rw [Fintype.linearIndependent_iff] at hIndep
    have := hIndep ![1, 1, -1, 0] (by ext i; fin_cases i <;> simp [depSpanO2, Fin.sum_univ_four]) 0
    simp at this
  · intro hTop
    have hMem : (![0, 0, 1] : Fin 3 → ℝ) ∈ Submodule.span ℝ (Set.range depSpanO2) := by
      rw [hTop]; trivial
    rw [Submodule.mem_span_range_iff_exists_fun] at hMem
    rcases hMem with ⟨c, hc⟩
    have h2 := congrFun hc 2
    simp [depSpanO2, Fin.sum_univ_four] at h2

theorem dependent_span_o3_verdict :
    LinearIndependent ℝ depSpanO3 ∧ Submodule.span ℝ (Set.range depSpanO3) = ⊤ := by
  refine ⟨?_, ?_⟩
  · rw [Fintype.linearIndependent_iff]
    intro c hc i
    have hi := congrFun hc i
    fin_cases i <;> simp [depSpanO3, Fin.sum_univ_three] at hi <;> exact hi
  · rw [eq_top_iff]
    intro x _
    rw [Submodule.mem_span_range_iff_exists_fun]
    refine ⟨![x 0, x 1, x 2], ?_⟩
    ext i; fin_cases i <;> simp [depSpanO3, Fin.sum_univ_three]

theorem dependent_span_o4_verdict :
    ¬ LinearIndependent ℝ depSpanO4 ∧ Submodule.span ℝ (Set.range depSpanO4) ≠ ⊤ := by
  refine ⟨?_, ?_⟩
  · intro hIndep
    rw [Fintype.linearIndependent_iff] at hIndep
    have := hIndep ![1, 1, -1] (by ext i; fin_cases i <;> simp [depSpanO4, Fin.sum_univ_three]) 0
    simp at this
  · intro hTop
    have hMem : (![0, 0, 1] : Fin 3 → ℝ) ∈ Submodule.span ℝ (Set.range depSpanO4) := by
      rw [hTop]; trivial
    rw [Submodule.mem_span_range_iff_exists_fun] at hMem
    rcases hMem with ⟨c, hc⟩
    have h2 := congrFun hc 2
    simp [depSpanO4, Fin.sum_univ_three] at h2

/-! ### 3. `reason.proof.rank_nullity` -/

theorem rank_nullity_s1_s2_s3_s4_s5 {m n : ℕ} (f : (Fin n → ℝ) →ₗ[ℝ] (Fin m → ℝ)) :
    Module.finrank ℝ (LinearMap.range f) + Module.finrank ℝ (LinearMap.ker f) = n := by
  have h1 : Module.finrank ℝ (LinearMap.range f) =
      Module.finrank ℝ ((Fin n → ℝ) ⧸ LinearMap.ker f) :=
    f.quotKerEquivRange.symm.finrank_eq
  rw [h1, Submodule.finrank_quotient_add_finrank]
  simp

/-! ### 4. `reason.assumption.invertible_conditions` -/

private def shear2 : Matrix (Fin 2) (Fin 2) ℝ := !![1, 1; 0, 1]
private def diag10 : Matrix (Fin 2) (Fin 2) ℝ := !![1, 0; 0, 0]
private def diag23 : Matrix (Fin 2) (Fin 2) ℝ := !![2, 0; 0, 3]

private theorem shear2_det : shear2.det = 1 := by
  simp [shear2, Matrix.det_fin_two]

private theorem diag10_det : diag10.det = 0 := by
  simp [diag10, Matrix.det_fin_two]

private theorem diag23_det : diag23.det = 6 := by
  simp [diag23, Matrix.det_fin_two]
  norm_num

theorem invertible_o1_equiv {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ) :
    IsUnit A ↔ A.det ≠ 0 := by
  rw [Matrix.isUnit_iff_isUnit_det, isUnit_iff_ne_zero]

theorem invertible_o2_equiv {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ) :
    IsUnit A ↔ LinearIndependent ℝ (fun j : Fin n => fun i : Fin n => A i j) := by
  rw [invertible_o1_equiv]
  constructor
  · intro hDet
    have hUnit : IsUnit A := (invertible_o1_equiv A).mpr hDet
    rw [Fintype.linearIndependent_iff]
    intro c hc
    have hMul : A *ᵥ c = 0 := by
      ext i
      have hi := congrFun hc i
      simpa [mulVec, dotProduct, mul_comm] using hi
    rcases hUnit with ⟨U, rfl⟩
    have hZero : c = 0 := by
      calc c = (↑U⁻¹ * ↑U) *ᵥ c := by simp
        _ = (↑U⁻¹ : Matrix (Fin n) (Fin n) ℝ) *ᵥ ((↑U : Matrix (Fin n) (Fin n) ℝ) *ᵥ c) := by
          rw [Matrix.mulVec_mulVec]
        _ = 0 := by rw [hMul, Matrix.mulVec_zero]
    intro j; rw [hZero]; rfl
  · intro hIndep
    have hInj : Function.Injective (Matrix.toLin' A) := by
      rw [← LinearMap.ker_eq_bot, Submodule.eq_bot_iff]
      intro c hc
      rw [LinearMap.mem_ker, Matrix.toLin'_apply] at hc
      rw [Fintype.linearIndependent_iff] at hIndep
      ext j
      apply hIndep c
      ext i
      have hi := congrFun hc i
      simpa [mulVec, dotProduct, mul_comm] using hi
    have hSurj : Function.Surjective (Matrix.toLin' A) :=
      LinearMap.injective_iff_surjective.mp hInj
    have hBij : Function.Bijective (Matrix.toLin' A) := ⟨hInj, hSurj⟩
    let e := LinearEquiv.ofBijective (Matrix.toLin' A) hBij
    let B : Matrix (Fin n) (Fin n) ℝ := LinearMap.toMatrix' e.symm.toLinearMap
    have hBA : B * A = 1 := by
      apply Matrix.toLin'.injective
      apply LinearMap.ext
      intro v
      have := e.symm_apply_apply v
      simpa [B, e, Matrix.toLin'_mul, Matrix.toLin'_one] using this
    intro hDet0
    have h1 := congrArg Matrix.det hBA
    rw [Matrix.det_mul, hDet0, mul_zero, Matrix.det_one] at h1
    norm_num at h1

theorem invertible_o3_sufficient {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (hOrth : A * Aᵀ = 1) : IsUnit A := by
  rw [invertible_o1_equiv]
  intro h0
  have h1 := congrArg Matrix.det hOrth
  rw [Matrix.det_mul, h0, zero_mul, Matrix.det_one] at h1
  norm_num at h1

theorem invertible_o3_o4_o5 :
    (IsUnit diag23 ∧ diag23 * diag23ᵀ ≠ 1) ∧
    (diag10ᵀ = diag10 ∧ ¬ IsUnit diag10) ∧
    (IsUnit shear2 ∧ shear2ᵀ ≠ shear2) := by
  refine ⟨⟨(invertible_o1_equiv _).mpr (by rw [diag23_det]; norm_num), ?_⟩,
    ⟨by ext i j; fin_cases i <;> fin_cases j <;> simp [diag10],
     fun h => by have := (invertible_o1_equiv _).mp h; rw [diag10_det] at this; exact this rfl⟩,
    ⟨(invertible_o1_equiv _).mpr (by rw [shear2_det]; norm_num), ?_⟩⟩
  · intro h
    have h00 := congrFun (congrFun h 0) 0
    simp [diag23, Matrix.mul_apply, Fin.sum_univ_two] at h00
    norm_num at h00
  · intro h
    have h10 := congrFun (congrFun h 1) 0
    simp [shear2] at h10

/-! ### 5. `reason.counterexample.diagonalizable_singular` -/

def IsDiag2 (A : Matrix (Fin 2) (Fin 2) ℝ) : Prop :=
  ∃ (P : Matrix (Fin 2) (Fin 2) ℝ) (d₀ d₁ : ℝ),
    IsUnit P ∧ A * P = P * !![d₀, 0; 0, d₁]

private theorem shear2_not_diag2 : ¬ IsDiag2 shear2 := by
  rintro ⟨P, d₀, d₁, hP, hEq⟩
  have h00 := congrFun (congrFun hEq 0) 0
  have h10 := congrFun (congrFun hEq 1) 0
  have h01 := congrFun (congrFun hEq 0) 1
  have h11 := congrFun (congrFun hEq 1) 1
  simp [shear2, Matrix.mul_apply, Fin.sum_univ_two] at h00 h10 h01 h11
  have hPdet : P 0 0 * P 1 1 - P 0 1 * P 1 0 ≠ 0 := by
    have h := (invertible_o1_equiv P).mp hP
    simpa [Matrix.det_fin_two] using h
  by_cases h10z : P 1 0 = 0
  · by_cases h11z : P 1 1 = 0
    · rw [h10z, h11z] at hPdet; simp at hPdet
    · have hd1 : d₁ = 1 := by
        have hmul : P 1 1 * (d₁ - 1) = 0 := by linarith
        exact sub_eq_zero.mp ((mul_eq_zero.mp hmul).resolve_left h11z)
      rw [hd1] at h01
      exact h11z (by linarith)
  · have hd0 : d₀ = 1 := by
      have hmul : P 1 0 * (d₀ - 1) = 0 := by linarith
      exact sub_eq_zero.mp ((mul_eq_zero.mp hmul).resolve_left h10z)
    rw [hd0] at h00
    exact h10z (by linarith)

theorem diag_singular_o1_verdict :
    IsDiag2 diag10 ∧ ¬ IsUnit diag10 :=
  ⟨⟨1, 1, 0, isUnit_one, by ext i j; fin_cases i <;> fin_cases j <;> simp [diag10]⟩,
   invertible_o3_o4_o5.2.1.2⟩

theorem diag_singular_o2_verdict :
    IsDiag2 diag23 ∧ IsUnit diag23 :=
  ⟨⟨1, 2, 3, isUnit_one, by ext i j; fin_cases i <;> fin_cases j <;> simp [diag23]⟩,
   invertible_o3_o4_o5.1.1⟩

theorem diag_singular_o3_verdict :
    ¬ IsDiag2 shear2 ∧ IsUnit shear2 :=
  ⟨shear2_not_diag2, invertible_o3_o4_o5.2.2.1⟩

theorem diag_singular_o4_verdict :
    IsDiag2 (1 : Matrix (Fin 2) (Fin 2) ℝ) ∧ IsUnit (1 : Matrix (Fin 2) (Fin 2) ℝ) :=
  ⟨⟨1, 1, 1, isUnit_one, by ext i j; fin_cases i <;> fin_cases j <;> simp⟩, isUnit_one⟩

/-! ### 6. `reason.proof.invertible_independence` -/

theorem inv_indep_s1_s2_s3 {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ) (hU : IsUnit A)
    (v : Fin n → ℝ) (hv : A *ᵥ v = 0) : v = 0 := by
  rcases hU with ⟨U, rfl⟩
  calc v = (↑U⁻¹ * ↑U) *ᵥ v := by simp
    _ = (↑U⁻¹ : Matrix (Fin n) (Fin n) ℝ) *ᵥ ((↑U : Matrix (Fin n) (Fin n) ℝ) *ᵥ v) := by
      rw [Matrix.mulVec_mulVec]
    _ = 0 := by rw [hv, Matrix.mulVec_zero]

theorem inv_indep_s4_s5 {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (hIndep : LinearIndependent ℝ (fun j : Fin n => fun i : Fin n => A i j)) :
    IsUnit A :=
  (invertible_o2_equiv A).mpr hIndep

/-! ### 7. `reason.assumption.diagonalizable_conditions` -/

private def rot90 : Matrix (Fin 2) (Fin 2) ℝ := !![0, -1; 1, 0]

private theorem rot90_no_real_eigenvector :
    ∀ (lam : ℝ) (v : Fin 2 → ℝ), rot90 *ᵥ v = lam • v → v = 0 := by
  intro lam v hv
  have h0 := congrFun hv 0
  have h1 := congrFun hv 1
  simp [rot90, mulVec, dotProduct, Fin.sum_univ_two] at h0 h1
  have hsq : (lam ^ 2 + 1) * v 0 = 0 := by
    calc (lam ^ 2 + 1) * v 0 = lam * (lam * v 0) + v 0 := by ring
      _ = lam * (-v 1) + lam * v 1 := by rw [← h0, ← h1]
      _ = 0 := by ring
  have hpos : lam ^ 2 + 1 ≠ 0 := by nlinarith
  have hv0 : v 0 = 0 := (mul_eq_zero.mp hsq).resolve_left hpos
  have hv1 : v 1 = 0 := by nlinarith
  ext i; fin_cases i <;> dsimp only <;> assumption

theorem diag_cond_o1_o2_necessary :
    ¬ IsDiag2 shear2 ∧ (∀ (lam : ℝ) (v : Fin 2 → ℝ), rot90 *ᵥ v = lam • v → v = 0) :=
  ⟨shear2_not_diag2, rot90_no_real_eigenvector⟩

theorem diag_cond_o3_o4_o5 :
    (IsDiag2 (1 : Matrix (Fin 2) (Fin 2) ℝ)) ∧
    (IsDiag2 (!![1, 1; 0, 2] : Matrix (Fin 2) (Fin 2) ℝ) ∧
      (!![1, 1; 0, 2] : Matrix (Fin 2) (Fin 2) ℝ)ᵀ ≠ !![1, 1; 0, 2]) := by
  refine ⟨diag_singular_o4_verdict.1, ⟨?_, ?_⟩⟩
  · refine ⟨!![1, 1; 0, 1], 1, 2, (invertible_o1_equiv _).mpr (by simp [Matrix.det_fin_two]), ?_⟩
    ext i j; fin_cases i <;> fin_cases j <;> (simp [Matrix.mul_apply, Fin.sum_univ_two]; try norm_num)
  · intro h
    have h10 := congrFun (congrFun h 1) 0
    simp at h10

/-! ### 8. `reason.counterexample.repeated_eigenvalue` -/

theorem rep_eig_o1_verdict :
    IsDiag2 (1 : Matrix (Fin 2) (Fin 2) ℝ) ∧
    (∀ lam : ℝ, (1 - lam) * (1 - lam) = 0 → lam = 1) :=
  ⟨diag_singular_o4_verdict.1, fun lam h => by nlinarith⟩

theorem rep_eig_o2_verdict :
    IsDiag2 (!![1, 0; 0, 2] : Matrix (Fin 2) (Fin 2) ℝ) ∧ (1 : ℝ) ≠ 2 :=
  ⟨⟨1, 1, 2, isUnit_one, by ext i j; fin_cases i <;> fin_cases j <;> simp⟩, by norm_num⟩

theorem rep_eig_o3_verdict :
    ¬ IsDiag2 shear2 ∧ (∀ lam : ℝ, (1 - lam) * (1 - lam) = 0 → lam = 1) :=
  ⟨shear2_not_diag2, fun lam h => by nlinarith⟩

theorem rep_eig_o4_verdict :
    (1 : ℝ) ≠ 2 ∧ (2 : ℝ) ≠ 3 ∧ (1 : ℝ) ≠ 3 := by
  norm_num

/-! ### 9. `reason.proof.distinct_eigenvectors` -/

theorem distinct_eig_s1_s2_s3_s4_s5 {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (v₁ v₂ : Fin n → ℝ) (lam₁ lam₂ : ℝ)
    (hv₁ : v₁ ≠ 0) (hv₂ : v₂ ≠ 0)
    (hE₁ : A *ᵥ v₁ = lam₁ • v₁) (hE₂ : A *ᵥ v₂ = lam₂ • v₂)
    (hNe : lam₁ ≠ lam₂) :
    ∀ c₁ c₂ : ℝ, c₁ • v₁ + c₂ • v₂ = 0 → c₁ = 0 ∧ c₂ = 0 := by
  intro c₁ c₂ hComb
  have hApply : A *ᵥ (c₁ • v₁ + c₂ • v₂) = 0 := by rw [hComb, Matrix.mulVec_zero]
  rw [Matrix.mulVec_add, Matrix.mulVec_smul, Matrix.mulVec_smul, hE₁, hE₂] at hApply
  have hSub : (c₁ * (lam₁ - lam₂)) • v₁ = 0 := by
    have h1 : A *ᵥ (c₁ • v₁ + c₂ • v₂) - lam₂ • (c₁ • v₁ + c₂ • v₂) = 0 := by
      rw [hComb, Matrix.mulVec_zero, smul_zero, sub_self]
    rw [Matrix.mulVec_add, Matrix.mulVec_smul, Matrix.mulVec_smul, hE₁, hE₂] at h1
    ext i
    have hi := congrFun h1 i
    simp only [Pi.sub_apply, Pi.add_apply, Pi.smul_apply, smul_eq_mul, Pi.zero_apply] at hi ⊢
    linarith
  have hc1mul : c₁ * (lam₁ - lam₂) = 0 := by
    by_contra hnz
    apply hv₁
    ext i
    have hi := congrFun hSub i
    simp only [Pi.smul_apply, smul_eq_mul, Pi.zero_apply] at hi
    exact (mul_eq_zero.mp hi).resolve_left hnz
  have hc1 : c₁ = 0 := (mul_eq_zero.mp hc1mul).resolve_right (sub_ne_zero.mpr hNe)
  rw [hc1, zero_smul, zero_add] at hComb
  have hc2 : c₂ = 0 := by
    by_contra hnz
    apply hv₂
    ext i
    have hi := congrFun hComb i
    simp only [Pi.smul_apply, smul_eq_mul, Pi.zero_apply] at hi
    exact (mul_eq_zero.mp hi).resolve_left hnz
  exact ⟨hc1, hc2⟩

/-! ### 10. `reason.assumption.gram_schmidt` & 11. `reason.counterexample.gram_schmidt_dependent` & 12. `reason.proof.gram_schmidt_steps` -/

theorem gs_residual_orth {n : ℕ} (q₁ v₂ : Fin n → ℝ)
    (hUnit : dotProduct q₁ q₁ = 1) :
    let u₂ := v₂ - (dotProduct v₂ q₁) • q₁
    dotProduct u₂ q₁ = 0 := by
  dsimp only
  rw [sub_dotProduct, smul_dotProduct, hUnit, smul_eq_mul, mul_one, sub_self]

theorem gs_residual_nonzero {n : ℕ} (v₁ v₂ : Fin n → ℝ)
    (hIndep : ∀ c₁ c₂ : ℝ, c₁ • v₁ + c₂ • v₂ = 0 → c₁ = 0 ∧ c₂ = 0)
    (c : ℝ) :
    v₂ - c • v₁ ≠ 0 := by
  intro hZero
  have hComb : (-c) • v₁ + (1 : ℝ) • v₂ = 0 := by
    ext i
    have hi := congrFun hZero i
    simp only [Pi.sub_apply, Pi.add_apply, Pi.smul_apply, smul_eq_mul, Pi.zero_apply] at hi ⊢
    linarith
  have h1 := (hIndep (-c) 1 hComb).2
  norm_num at h1

theorem gs_dependent_o1_verdict :
    let v₁ : Fin 2 → ℝ := ![1, 0]
    let v₂ : Fin 2 → ℝ := ![2, 0]
    (v₁ ≠ 0 ∧ v₂ ≠ 0) ∧ v₂ - (dotProduct v₂ v₁) • v₁ = 0 := by
  refine ⟨⟨?_, ?_⟩, ?_⟩
  · intro h; have := congrFun h 0; simp at this
  · intro h; have := congrFun h 0; simp at this
  · ext i; fin_cases i <;> simp [dotProduct, Fin.sum_univ_two]

theorem gs_dependent_o2_verdict :
    let v₁ : Fin 2 → ℝ := ![1, 1]
    let v₂ : Fin 2 → ℝ := ![1, -1]
    (v₁ ≠ 0 ∧ v₂ ≠ 0) ∧ dotProduct v₁ v₂ = 0 := by
  refine ⟨⟨?_, ?_⟩, by simp [dotProduct, Fin.sum_univ_two]⟩
  · intro h; have := congrFun h 0; simp at this
  · intro h; have := congrFun h 0; simp at this

theorem gs_dependent_o3_verdict :
    let v₁ : Fin 2 → ℝ := ![0, 0]
    v₁ = 0 := by
  ext i; fin_cases i <;> simp

theorem gs_dependent_o4_verdict :
    let v₁ : Fin 2 → ℝ := ![1, 0]
    let v₂ : Fin 2 → ℝ := ![0, 2]
    (v₁ ≠ 0 ∧ v₂ ≠ 0) ∧ dotProduct v₁ v₂ = 0 := by
  refine ⟨⟨?_, ?_⟩, by simp [dotProduct, Fin.sum_univ_two]⟩
  · intro h; have := congrFun h 0; simp at this
  · intro h; have := congrFun h 1; simp at this

/-! ### 13. `reason.assumption.spectral_hypotheses` & 14. `reason.counterexample.real_eigenvalues` & 15. `reason.proof.symmetric_real` -/

theorem spectral_o1_o3_o4_o5 :
    (¬ IsDiag2 shear2) ∧
    ((-1 : Matrix (Fin 2) (Fin 2) ℝ)ᵀ = -1 ∧ IsDiag2 (-1 : Matrix (Fin 2) (Fin 2) ℝ)) ∧
    (diag10ᵀ = diag10 ∧ ¬ IsUnit diag10) := by
  refine ⟨shear2_not_diag2,
    ⟨by ext i j; fin_cases i <;> fin_cases j <;> simp,
     ⟨1, -1, -1, isUnit_one, by ext i j; fin_cases i <;> fin_cases j <;> simp⟩⟩,
    invertible_o3_o4_o5.2.1⟩

theorem real_eig_o1_verdict :
    let A : Matrix (Fin 2) (Fin 2) ℝ := !![1, 1; 0, 2]
    (A *ᵥ ![1, 0] = (1 : ℝ) • ![1, 0] ∧ A *ᵥ ![1, 1] = (2 : ℝ) • ![1, 1]) ∧ Aᵀ ≠ A := by
  refine ⟨⟨?_, ?_⟩, diag_cond_o3_o4_o5.2.2⟩
  · ext i; fin_cases i <;> simp [mulVec, dotProduct, Fin.sum_univ_two]
  · ext i; fin_cases i <;> (simp [mulVec, dotProduct, Fin.sum_univ_two]; try norm_num)

theorem real_eig_o2_verdict :
    let A : Matrix (Fin 2) (Fin 2) ℝ := !![1, 0; 0, 2]
    Aᵀ = A ∧ A *ᵥ ![1, 0] = (1 : ℝ) • ![1, 0] ∧ A *ᵥ ![0, 1] = (2 : ℝ) • ![0, 1] := by
  refine ⟨by ext i j; fin_cases i <;> fin_cases j <;> simp, ?_, ?_⟩
  · ext i; fin_cases i <;> simp [mulVec, dotProduct, Fin.sum_univ_two]
  · ext i; fin_cases i <;> simp [mulVec, dotProduct, Fin.sum_univ_two]

theorem real_eig_o3_verdict :
    (∀ (lam : ℝ) (v : Fin 2 → ℝ), rot90 *ᵥ v = lam • v → v = 0) ∧ rot90ᵀ ≠ rot90 := by
  refine ⟨rot90_no_real_eigenvector, ?_⟩
  intro h
  have h10 := congrFun (congrFun h 1) 0
  simp [rot90] at h10
  norm_num at h10

theorem real_eig_o4_verdict :
    let A : Matrix (Fin 2) (Fin 2) ℝ := !![2, 1; 1, 2]
    Aᵀ = A ∧ A *ᵥ ![1, 1] = (3 : ℝ) • ![1, 1] ∧ A *ᵥ ![1, -1] = (1 : ℝ) • ![1, -1] := by
  refine ⟨by ext i j; fin_cases i <;> fin_cases j <;> simp, ?_, ?_⟩
  · ext i; fin_cases i <;> (simp [mulVec, dotProduct, Fin.sum_univ_two]; try norm_num)
  · ext i; fin_cases i <;> (simp [mulVec, dotProduct, Fin.sum_univ_two]; try norm_num)

theorem symm_real_s1_s2_s3_s4_s5 {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (hSymm : Aᵀ = A) (lam : ℂ) (v : Fin n → ℂ) (hv : v ≠ 0)
    (hEig : (A.map Complex.ofReal) *ᵥ v = lam • v) :
    lam.im = 0 := by
  let AC := A.map Complex.ofReal
  have hL : dotProduct (star v) (AC *ᵥ v) = lam * dotProduct (star v) v := by
    rw [hEig, dotProduct_smul, smul_eq_mul]
  have hR : dotProduct (star v) (AC *ᵥ v) = star lam * dotProduct (star v) v := by
    have h1 : dotProduct (star v) (AC *ᵥ v) = dotProduct (ACᵀ *ᵥ star v) v := by
      simp [dotProduct, mulVec, Finset.mul_sum, Finset.sum_mul]
      rw [Finset.sum_comm]
      congr 1; ext j; congr 1; ext i; ring
    have hSymmC : ACᵀ = AC := by
      ext i j
      have hij := congrFun (congrFun hSymm i) j
      simpa [AC] using congrArg Complex.ofReal hij
    have hStarEig : AC *ᵥ star v = star lam • star v := by
      ext i
      have hi := congrArg star (congrFun hEig i)
      simp only [mulVec, dotProduct, Pi.smul_apply, smul_eq_mul,
        Pi.star_apply, AC, Matrix.map_apply] at hi ⊢
      simpa [Complex.conj_ofReal] using hi
    rw [h1, hSymmC, hStarEig, smul_dotProduct, smul_eq_mul]
  have hNormPos : dotProduct (star v) v ≠ 0 := by
    intro h0
    apply hv
    ext k
    have hRe : (dotProduct (star v) v).re = 0 := by rw [h0]; rfl
    have hReSum : (dotProduct (star v) v).re = ∑ j : Fin n, (star (v j) * v j).re := by
      unfold dotProduct
      exact map_sum Complex.reAddGroupHom _ _
    rw [hReSum] at hRe
    have hTerm : ∀ j : Fin n, (star (v j) * v j).re = (v j).re ^ 2 + (v j).im ^ 2 := by
      intro j; simp [Complex.mul_re]; ring
    simp_rw [hTerm] at hRe
    have hNonneg : ∀ j ∈ (Finset.univ : Finset (Fin n)), 0 ≤ (v j).re ^ 2 + (v j).im ^ 2 :=
      fun j _ => by positivity
    have hk := (Finset.sum_eq_zero_iff_of_nonneg hNonneg).mp hRe k (Finset.mem_univ k)
    have hre : (v k).re = 0 := by nlinarith
    have him : (v k).im = 0 := by nlinarith
    exact Complex.ext hre him
  have hEq : (lam - star lam) * dotProduct (star v) v = 0 := by
    rw [sub_mul, ← hL, ← hR, sub_self]
  have hConj : lam = star lam := sub_eq_zero.mp ((mul_eq_zero.mp hEq).resolve_right hNormPos)
  have hIm := congrArg Complex.im hConj
  simp at hIm
  linarith

/-! ### 16. `reason.assumption.positive_definite` & 17. `reason.counterexample.invertible_not_positive` & 18. `reason.proof.positive_eigenvalues` -/

def IsPosDef {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ) : Prop :=
  ∀ v : Fin n → ℝ, v ≠ 0 → 0 < dotProduct v (A *ᵥ v)

theorem pos_def_o2_eig_pos {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (hPD : IsPosDef A) (lam : ℝ) (v : Fin n → ℝ) (hv : v ≠ 0)
    (hEig : A *ᵥ v = lam • v) :
    0 < lam := by
  have hPos := hPD v hv
  rw [hEig, dotProduct_smul, smul_eq_mul] at hPos
  have hNormPos : 0 < dotProduct v v := by
    have hNonneg : 0 ≤ dotProduct v v :=
      Finset.sum_nonneg fun i _ => mul_self_nonneg (v i)
    have hNe : dotProduct v v ≠ 0 := by
      intro h0
      apply hv; ext k
      have hk := (Finset.sum_eq_zero_iff_of_nonneg fun i _ => mul_self_nonneg (v i)).mp h0 k (Finset.mem_univ k)
      exact mul_self_eq_zero.mp hk
    exact lt_of_le_of_ne hNonneg hNe.symm
  nlinarith

theorem pos_def_o3_diag_pos {n : ℕ} (A : Matrix (Fin n) (Fin n) ℝ)
    (hPD : IsPosDef A) (i : Fin n) :
    0 < A i i := by
  let e : Fin n → ℝ := Pi.single i 1
  have he : e ≠ 0 := by
    intro h
    have hi := congrFun h i
    simp [e] at hi
  have hPos := hPD e he
  have hEval : dotProduct e (A *ᵥ e) = A i i := by
    simp [e, dotProduct, mulVec, Pi.single_apply]
  rwa [hEval] at hPos

theorem pos_def_o4_o5_irrelevant :
    IsPosDef (!![(2 : ℝ), 1; 1, 2]) ∧
    (!![(2 : ℝ), 1; 1, 2]) 0 1 ≠ 0 := by
  refine ⟨fun v hv => ?_, by norm_num⟩
  have hEval : dotProduct v ((!![(2 : ℝ), 1; 1, 2]) *ᵥ v) =
      (v 0 + v 1) ^ 2 + (v 0) ^ 2 + (v 1) ^ 2 := by
    simp [dotProduct, mulVec, Fin.sum_univ_two]; ring
  rw [hEval]
  by_contra hle
  push_neg at hle
  have hv0 : v 0 = 0 := by nlinarith
  have hv1 : v 1 = 0 := by nlinarith
  apply hv; ext i; fin_cases i
  · exact hv0
  · exact hv1

theorem inv_not_pos_o1_verdict :
    ((-1 : Matrix (Fin 2) (Fin 2) ℝ)ᵀ = -1 ∧ IsUnit (-1 : Matrix (Fin 2) (Fin 2) ℝ)) ∧
    ¬ IsPosDef (-1 : Matrix (Fin 2) (Fin 2) ℝ) := by
  refine ⟨⟨spectral_o1_o3_o4_o5.2.1.1, isUnit_one.neg⟩, fun hPD => ?_⟩
  have h := pos_def_o3_diag_pos (-1 : Matrix (Fin 2) (Fin 2) ℝ) hPD 0
  simp at h
  linarith

theorem inv_not_pos_o2_verdict :
    ((1 : Matrix (Fin 2) (Fin 2) ℝ)ᵀ = 1 ∧ IsUnit (1 : Matrix (Fin 2) (Fin 2) ℝ)) ∧
    IsPosDef (1 : Matrix (Fin 2) (Fin 2) ℝ) := by
  refine ⟨⟨by simp, isUnit_one⟩, fun v hv => ?_⟩
  have hEval : dotProduct v ((1 : Matrix (Fin 2) (Fin 2) ℝ) *ᵥ v) = (v 0) ^ 2 + (v 1) ^ 2 := by
    simp [dotProduct, mulVec, Fin.sum_univ_two]; ring
  rw [hEval]
  by_contra hle; push_neg at hle
  have hv0 : v 0 = 0 := by nlinarith
  have hv1 : v 1 = 0 := by nlinarith
  apply hv; ext i; fin_cases i
  · exact hv0
  · exact hv1

theorem inv_not_pos_o3_verdict :
    ¬ IsUnit (0 : Matrix (Fin 2) (Fin 2) ℝ) ∧ ¬ IsPosDef (0 : Matrix (Fin 2) (Fin 2) ℝ) := by
  refine ⟨fun h => (invertible_o1_equiv _).mp h (Matrix.det_zero ⟨0⟩), fun hPD => ?_⟩
  have h := pos_def_o3_diag_pos (0 : Matrix (Fin 2) (Fin 2) ℝ) hPD 0
  simp at h

theorem inv_not_pos_o4_verdict :
    let A : Matrix (Fin 2) (Fin 2) ℝ := !![1, 0; 0, 2]
    (Aᵀ = A ∧ IsUnit A) ∧ IsPosDef A := by
  refine ⟨⟨real_eig_o2_verdict.1, (invertible_o1_equiv _).mpr (by simp [Matrix.det_fin_two])⟩, fun v hv => ?_⟩
  have hEval : dotProduct v ((!![(1 : ℝ), 0; 0, 2]) *ᵥ v) = (v 0) ^ 2 + 2 * (v 1) ^ 2 := by
    simp [dotProduct, mulVec, Fin.sum_univ_two]; ring
  rw [hEval]
  by_contra hle; push_neg at hle
  have hv0 : v 0 = 0 := by nlinarith
  have hv1 : v 1 = 0 := by nlinarith
  apply hv; ext i; fin_cases i
  · exact hv0
  · exact hv1

theorem pos_eig_s4_s5 {n : ℕ} (lam c : Fin n → ℝ)
    (hLam : ∀ i, 0 < lam i) (hc : c ≠ 0) :
    0 < ∑ i : Fin n, lam i * (c i) ^ 2 := by
  have hExists : ∃ k : Fin n, c k ≠ 0 := by
    by_contra hAll; push_neg at hAll; exact hc (funext hAll)
  rcases hExists with ⟨k, hk⟩
  have hTermPos : 0 < lam k * (c k) ^ 2 := mul_pos (hLam k) (sq_pos_of_ne_zero hk)
  have hLe : lam k * (c k) ^ 2 ≤ ∑ i : Fin n, lam i * (c i) ^ 2 :=
    Finset.single_le_sum (fun i _ => mul_nonneg (hLam i).le (sq_nonneg (c i))) (Finset.mem_univ k)
  linarith

end MathuaFormal.Reasoning.LinearAlgebra
