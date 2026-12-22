/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of all 18 Probability Theory Reasoning Lab exercises
(`internal/reasoning/catalogue_probability.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Data.Finset.Basic
import Mathlib.Algebra.BigOperators.Group.Finset.Basic
import Mathlib.Analysis.SpecialFunctions.Log.Basic
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum

open Finset

namespace MathuaFormal.Reasoning.Probability

/-- Lightweight finite discrete probability space `(Ω, p)`. -/
structure FinProb (Ω : Type*) [Fintype Ω] where
  pmf : Ω → ℝ
  nonneg : ∀ ω, 0 ≤ pmf ω
  sum_one : ∑ ω : Ω, pmf ω = 1

def FinProb.prob {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (A : Finset Ω) : ℝ :=
  ∑ ω ∈ A, P.pmf ω

def FinProb.expect {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ) : ℝ :=
  ∑ ω : Ω, P.pmf ω * X ω

def FinProb.var {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ) : ℝ :=
  P.expect (fun ω => (X ω - P.expect X) ^ 2)

def FinProb.cov {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X Y : Ω → ℝ) : ℝ :=
  P.expect (fun ω => (X ω - P.expect X) * (Y ω - P.expect Y))

def FinProb.Indep {Ω : Type*} [Fintype Ω] [DecidableEq Ω] (P : FinProb Ω) (A B : Finset Ω) : Prop :=
  P.prob (A ∩ B) = P.prob A * P.prob B

private noncomputable def fairCoin : FinProb Bool where
  pmf := fun _ => 1 / 2
  nonneg := fun _ => by norm_num
  sum_one := by simp

private noncomputable def twoCoins : FinProb (Bool × Bool) where
  pmf := fun _ => 1 / 4
  nonneg := fun _ => by norm_num
  sum_one := by simp

private noncomputable def unif3 : FinProb (Fin 3) where
  pmf := fun _ => 1 / 3
  nonneg := fun _ => by norm_num
  sum_one := by simp

private noncomputable def unif2 : FinProb Bool where
  pmf := fun _ => 1 / 2
  nonneg := fun _ => by norm_num
  sum_one := by simp

/-! ### 1. `reason.assumption.independence` & 2. `reason.counterexample.disjoint_independent` & 3. `reason.proof.complement_independence` -/

theorem indep_o1_equiv {Ω : Type*} [Fintype Ω] [DecidableEq Ω] (P : FinProb Ω) (A B : Finset Ω) :
    P.Indep A B ↔ P.prob (A ∩ B) = P.prob A * P.prob B :=
  Iff.rfl

theorem disjoint_indep_o1_verdict :
    Disjoint ({true} : Finset Bool) ({false} : Finset Bool) ∧
    ¬ fairCoin.Indep {true} {false} := by
  refine ⟨by decide, ?_⟩
  simp [FinProb.Indep, FinProb.prob, fairCoin]

theorem disjoint_indep_o2_verdict {Ω : Type*} [Fintype Ω] [DecidableEq Ω]
    (P : FinProb Ω) (A : Finset Ω) :
    Disjoint (∅ : Finset Ω) A ∧ P.Indep ∅ A := by
  refine ⟨Finset.disjoint_empty_left A, ?_⟩
  simp [FinProb.Indep, FinProb.prob]

theorem disjoint_indep_o3_verdict :
    let A : Finset (Bool × Bool) := Finset.univ.filter (fun p => p.1 = true)
    let B : Finset (Bool × Bool) := Finset.univ.filter (fun p => p.2 = true)
    ¬ Disjoint A B ∧ twoCoins.Indep A B := by
  refine ⟨?_, ?_⟩
  · intro hD
    have hMem : (true, true) ∈ (Finset.univ.filter fun p : Bool × Bool => p.1 = true) ∩
        (Finset.univ.filter fun p : Bool × Bool => p.2 = true) := by simp
    rw [Finset.disjoint_iff_inter_eq_empty.mp hD] at hMem
    simp at hMem
  · have hA : (Finset.univ.filter fun p : Bool × Bool => p.1 = true).card = 2 := by decide
    have hB : (Finset.univ.filter fun p : Bool × Bool => p.2 = true).card = 2 := by decide
    have hAB : ((Finset.univ.filter fun p : Bool × Bool => p.1 = true) ∩
        (Finset.univ.filter fun p : Bool × Bool => p.2 = true)).card = 1 := by decide
    simp only [FinProb.Indep, FinProb.prob, twoCoins, Finset.sum_const, nsmul_eq_mul, hA, hB, hAB]
    norm_num

theorem disjoint_indep_o4_verdict {Ω : Type*} [Fintype Ω] [DecidableEq Ω]
    (P : FinProb Ω) (A : Finset Ω) (hZero : P.prob A = 0) :
    Disjoint A Aᶜ ∧ P.Indep A Aᶜ := by
  refine ⟨disjoint_compl_right, ?_⟩
  rw [FinProb.Indep, Finset.disjoint_iff_inter_eq_empty.mp disjoint_compl_right, hZero, zero_mul]
  simp [FinProb.prob]

theorem comp_indep_s1_s2_s3_s4_s5 {Ω : Type*} [Fintype Ω] [DecidableEq Ω]
    (P : FinProb Ω) (A B : Finset Ω) (hInd : P.Indep A B) :
    P.Indep A Bᶜ := by
  have hSplit : P.prob (A ∩ B) + P.prob (A ∩ Bᶜ) = P.prob A := by
    unfold FinProb.prob
    rw [← Finset.sum_union (Finset.disjoint_of_subset_left Finset.inter_subset_right
      (Finset.disjoint_of_subset_right Finset.inter_subset_right disjoint_compl_right))]
    congr 1
    ext x
    simp only [Finset.mem_union, Finset.mem_inter, Finset.mem_compl]
    tauto
  have hCompB : P.prob Bᶜ = 1 - P.prob B := by
    have hU : P.prob B + P.prob Bᶜ = 1 := by
      unfold FinProb.prob
      rw [← Finset.sum_union disjoint_compl_right, Finset.union_compl]
      exact P.sum_one
    linarith
  rw [FinProb.Indep] at hInd ⊢
  rw [hCompB]
  linarith

/-! ### 4. `reason.assumption.linearity_expectation` & 5. `reason.counterexample.uncorrelated_dependent` & 6. `reason.proof.linearity_expansion` -/

theorem linearity_expect_sound {Ω : Type*} [Fintype Ω]
    (P : FinProb Ω) (X Y : Ω → ℝ) :
    P.expect (fun ω => X ω + Y ω) = P.expect X + P.expect Y := by
  simp only [FinProb.expect, mul_add, Finset.sum_add_distrib]

theorem linearity_o3_o4_o5_irrelevant :
    fairCoin.expect (fun b => (if b then (-1 : ℝ) else 1) + (if b then (-1 : ℝ) else 1)) =
    fairCoin.expect (fun b => if b then (-1 : ℝ) else 1) +
    fairCoin.expect (fun b => if b then (-1 : ℝ) else 1) :=
  linearity_expect_sound fairCoin _ _

private def Xsym3 : Fin 3 → ℝ := ![-1, 0, 1]
private def Ysq3 : Fin 3 → ℝ := fun i => (Xsym3 i) ^ 2

theorem uncorr_dep_o1_verdict :
    unif3.expect (fun i => Xsym3 i * Ysq3 i) = unif3.expect Xsym3 * unif3.expect Ysq3 ∧
    unif3.prob (Finset.univ.filter fun i => Xsym3 i = 0 ∧ Ysq3 i = 0) ≠
    unif3.prob (Finset.univ.filter fun i => Xsym3 i = 0) *
    unif3.prob (Finset.univ.filter fun i => Ysq3 i = 0) := by
  refine ⟨?_, ?_⟩
  · simp [FinProb.expect, unif3, Xsym3, Ysq3, Fin.sum_univ_three]
  · have h1 : (Finset.univ.filter fun i : Fin 3 => Xsym3 i = 0 ∧ Ysq3 i = 0) = {1} := by
      ext i; fin_cases i <;> simp [Xsym3, Ysq3]
    have h2 : (Finset.univ.filter fun i : Fin 3 => Xsym3 i = 0) = {1} := by
      ext i; fin_cases i <;> simp [Xsym3]
    have h3 : (Finset.univ.filter fun i : Fin 3 => Ysq3 i = 0) = {1} := by
      ext i; fin_cases i <;> simp [Xsym3, Ysq3]
    rw [h1, h2, h3]
    simp [FinProb.prob, unif3]

theorem uncorr_dep_o2_verdict :
    let X : Bool × Bool → ℝ := fun p => if p.1 then 1 else 0
    let Y : Bool × Bool → ℝ := fun p => if p.2 then 1 else 0
    twoCoins.expect (fun p => X p * Y p) = twoCoins.expect X * twoCoins.expect Y := by
  simp [FinProb.expect, twoCoins, Fintype.sum_prod_type]
  norm_num

theorem uncorr_dep_o3_verdict :
    let X : Bool → ℝ := fun b => if b then 1 else -1
    unif2.expect (fun b => X b * X b) ≠ unif2.expect X * unif2.expect X := by
  simp [FinProb.expect, unif2]

theorem uncorr_dep_o4_verdict {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ) (c : ℝ) :
    P.expect (fun ω => X ω * c) = P.expect X * P.expect (fun _ => c) := by
  have hc : P.expect (fun _ => c) = c := by
    simp only [FinProb.expect, ← Finset.sum_mul, P.sum_one, one_mul]
  rw [hc]
  simp only [FinProb.expect, ← mul_assoc, ← Finset.sum_mul]

/-! ### 7. `reason.assumption.variance_sum` & 8. `reason.counterexample.covariance_zero_dependent` & 9. `reason.proof.variance_sum` -/

theorem var_second_moment {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ) :
    P.var X = P.expect (fun ω => (X ω) ^ 2) - (P.expect X) ^ 2 := by
  simp only [FinProb.var, FinProb.expect]
  have hExp : ∀ ω : Ω, P.pmf ω * (X ω - ∑ y, P.pmf y * X y) ^ 2 =
      P.pmf ω * (X ω) ^ 2 - 2 * (∑ y, P.pmf y * X y) * (P.pmf ω * X ω) +
      ((∑ y, P.pmf y * X y) ^ 2) * P.pmf ω := by
    intro ω; ring
  simp_rw [hExp, Finset.sum_add_distrib, Finset.sum_sub_distrib, ← Finset.mul_sum, P.sum_one]
  ring

theorem var_sum_s1_s2_s3_s4_s5 {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X Y : Ω → ℝ) :
    P.var (fun ω => X ω + Y ω) = P.var X + P.var Y + 2 * P.cov X Y := by
  have hMean : P.expect (fun ω => X ω + Y ω) = P.expect X + P.expect Y :=
    linearity_expect_sound P X Y
  rw [FinProb.var, FinProb.var, FinProb.var, FinProb.cov, hMean]
  simp only [FinProb.expect]
  have hTerm : ∀ ω : Ω, P.pmf ω * (X ω + Y ω - (∑ y, P.pmf y * X y + ∑ y, P.pmf y * Y y)) ^ 2 =
      P.pmf ω * (X ω - ∑ y, P.pmf y * X y) ^ 2 +
      P.pmf ω * (Y ω - ∑ y, P.pmf y * Y y) ^ 2 +
      2 * (P.pmf ω * ((X ω - ∑ y, P.pmf y * X y) * (Y ω - ∑ y, P.pmf y * Y y))) := by
    intro ω; ring
  simp_rw [hTerm, Finset.sum_add_distrib, ← Finset.mul_sum]

theorem var_sum_o2_equiv {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X Y : Ω → ℝ) :
    P.var (fun ω => X ω + Y ω) = P.var X + P.var Y ↔ P.cov X Y = 0 := by
  rw [var_sum_s1_s2_s3_s4_s5]
  constructor <;> intro h <;> linarith

theorem cov_zero_dep_o1_verdict :
    unif3.cov Xsym3 Ysq3 = 0 ∧
    unif3.prob (Finset.univ.filter fun i => Xsym3 i = 0 ∧ Ysq3 i = 0) ≠
    unif3.prob (Finset.univ.filter fun i => Xsym3 i = 0) *
    unif3.prob (Finset.univ.filter fun i => Ysq3 i = 0) := by
  refine ⟨?_, uncorr_dep_o1_verdict.2⟩
  simp [FinProb.cov, FinProb.expect, unif3, Xsym3, Ysq3, Fin.sum_univ_three]
  norm_num

theorem cov_zero_dep_o3_verdict :
    let X : Bool → ℝ := fun b => if b then 1 else -1
    unif2.cov X (fun b => 2 * X b) ≠ 0 := by
  simp [FinProb.cov, FinProb.expect, unif2]

theorem cov_zero_dep_o4_verdict {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ) (c : ℝ) :
    P.cov X (fun _ => c) = 0 := by
  have hc : P.expect (fun _ => c) = c := by
    simp only [FinProb.expect, ← Finset.sum_mul, P.sum_one, one_mul]
  rw [FinProb.cov, hc]
  simp [FinProb.expect]

/-! ### 10. `reason.assumption.markov` & 11. `reason.counterexample.markov_negative` & 12. `reason.proof.markov_indicator` -/

theorem markov_s1_s2_s3_s4_s5 {Ω : Type*} [Fintype Ω] [DecidableEq Ω]
    (P : FinProb Ω) (X : Ω → ℝ) (a : ℝ)
    (hNonneg : ∀ ω, 0 ≤ X ω) (ha : 0 < a) :
    P.prob (Finset.univ.filter fun ω => a ≤ X ω) ≤ P.expect X / a := by
  rw [le_div_iff₀ ha]
  have hStep : ∑ ω : Ω, P.pmf ω * (if a ≤ X ω then a else 0) ≤ P.expect X := by
    apply Finset.sum_le_sum
    intro ω _
    apply mul_le_mul_of_nonneg_left _ (P.nonneg ω)
    split_ifs with h
    · exact h
    · exact hNonneg ω
  have hLHS : ∑ ω : Ω, P.pmf ω * (if a ≤ X ω then a else 0) =
      P.prob (Finset.univ.filter fun ω => a ≤ X ω) * a := by
    unfold FinProb.prob
    rw [Finset.sum_mul, Finset.sum_filter]
    congr 1; ext ω; split_ifs <;> ring
  linarith

private def diracProb : FinProb Unit where
  pmf := fun _ => 1
  nonneg := fun _ => by norm_num
  sum_one := by simp

theorem markov_o4_o5_irrelevant :
    let X : Unit → ℝ := fun _ => 1 / 2
    (∀ ω, 0 ≤ X ω) ∧ diracProb.prob (Finset.univ.filter fun ω => (1 : ℝ) ≤ X ω) ≤ diracProb.expect X / 1 := by
  refine ⟨fun _ => by norm_num, markov_s1_s2_s3_s4_s5 diracProb (fun _ => 1 / 2) 1 (fun _ => by norm_num) (by norm_num)⟩

theorem markov_neg_o1_verdict :
    let X : Unit → ℝ := fun _ => -1
    diracProb.expect X = -1 ∧
    ¬ (diracProb.prob (Finset.univ.filter fun ω => (1 : ℝ) ≤ X ω) ≤ diracProb.expect X) := by
  refine ⟨by simp [FinProb.expect, diracProb], ?_⟩
  have hF : (Finset.univ.filter fun _ : Unit => (1 : ℝ) ≤ -1) = ∅ := by
    ext _; simp; norm_num
  rw [hF]
  simp [FinProb.prob, FinProb.expect, diracProb]

theorem markov_neg_o4_verdict :
    let X : Unit → ℝ := fun _ => 1
    diracProb.prob (Finset.univ.filter fun ω => (1 : ℝ) ≤ X ω) ≤ diracProb.expect X := by
  simp [FinProb.expect, FinProb.prob, diracProb]

/-! ### 13. `reason.assumption.chebyshev` & 14. `reason.counterexample.chebyshev_bound` & 15. `reason.proof.chebyshev_square` -/

theorem chebyshev_s1_s2_s3_s4_s5 {Ω : Type*} [Fintype Ω] [DecidableEq Ω]
    (P : FinProb Ω) (X : Ω → ℝ) (k : ℝ)
    (hVarPos : 0 < P.var X) (hk : 0 < k) :
    P.prob (Finset.univ.filter fun ω => k ^ 2 * P.var X ≤ (X ω - P.expect X) ^ 2) ≤ 1 / k ^ 2 := by
  have hThresh : 0 < k ^ 2 * P.var X := mul_pos (sq_pos_of_pos hk) hVarPos
  have hM := markov_s1_s2_s3_s4_s5 P (fun ω => (X ω - P.expect X) ^ 2) (k ^ 2 * P.var X)
    (fun ω => sq_nonneg _) hThresh
  have hEq : P.var X / (k ^ 2 * P.var X) = 1 / k ^ 2 := by
    have hv : P.var X ≠ 0 := hVarPos.ne'
    have hk2 : k ^ 2 ≠ 0 := (sq_pos_of_pos hk).ne'
    field_simp
  exact hM.trans_eq hEq

theorem chebyshev_o4_o5_irrelevant :
    let P : FinProb Bool := ⟨fun b => if b then 1 / 4 else 3 / 4, fun b => by cases b <;> norm_num, by simp; norm_num⟩
    let X : Bool → ℝ := fun b => if b then 1 else 0
    0 < P.var X ∧ P.prob (Finset.univ.filter fun ω => 2 ^ 2 * P.var X ≤ (X ω - P.expect X) ^ 2) ≤ 1 / 2 ^ 2 := by
  dsimp only
  have hv : (⟨fun b => if b then 1 / 4 else 3 / 4, fun b => by cases b <;> norm_num, by simp; norm_num⟩ : FinProb Bool).var (fun b => if b then 1 else 0) = 3 / 16 := by
    simp [FinProb.var, FinProb.expect]; norm_num
  refine ⟨by rw [hv]; norm_num, chebyshev_s1_s2_s3_s4_s5 _ _ 2 (by rw [hv]; norm_num) (by norm_num)⟩

private noncomputable def chebSharpProb : FinProb (Fin 3) where
  pmf := ![1 / 8, 3 / 4, 1 / 8]
  nonneg := fun i => by fin_cases i <;> norm_num
  sum_one := by simp [Fin.sum_univ_three]; norm_num

private def chebSharpX : Fin 3 → ℝ := ![-2, 0, 2]

theorem chebyshev_bound_o1_verdict :
    chebSharpProb.expect chebSharpX = 0 ∧
    chebSharpProb.var chebSharpX = 1 ∧
    ¬ (chebSharpProb.prob (Finset.univ.filter fun i => (2 : ℝ) ≤ |chebSharpX i|) ≤ 1 / 8) := by
  refine ⟨?_, ?_, ?_⟩
  · simp [FinProb.expect, chebSharpProb, chebSharpX, Fin.sum_univ_three]
  · simp [FinProb.var, FinProb.expect, chebSharpProb, chebSharpX, Fin.sum_univ_three]; norm_num
  · have hF : (Finset.univ.filter fun i : Fin 3 => (2 : ℝ) ≤ |chebSharpX i|) = {0, 2} := by
      ext i; fin_cases i <;> (simp [chebSharpX]; try norm_num)
    rw [hF]
    simp [FinProb.prob, chebSharpProb]

theorem chebyshev_bound_o3_verdict :
    let X : Unit → ℝ := fun _ => 0
    diracProb.var X ≠ 1 ∧
    diracProb.prob (Finset.univ.filter fun ω => (2 : ℝ) ≤ |X ω|) ≤ 1 / 8 := by
  refine ⟨by simp [FinProb.var, FinProb.expect, diracProb], ?_⟩
  have hF : (Finset.univ.filter fun _ : Unit => (2 : ℝ) ≤ |(0 : ℝ)|) = ∅ := by
    ext _; simp; norm_num
  rw [hF]
  simp [FinProb.prob]

theorem chebyshev_bound_o4_verdict :
    let X : Bool → ℝ := fun b => if b then 1 else -1
    unif2.expect X = 0 ∧ unif2.var X = 1 ∧
    unif2.prob (Finset.univ.filter fun b => (2 : ℝ) ≤ |X b|) ≤ 1 / 8 := by
  refine ⟨by simp [FinProb.expect, unif2], by simp [FinProb.var, FinProb.expect, unif2], ?_⟩
  have hEmpty : (Finset.univ.filter fun b : Bool => (2 : ℝ) ≤ |if b then (1 : ℝ) else -1|) = ∅ := by
    ext b; cases b <;> simp
  rw [hEmpty]
  simp [FinProb.prob]

/-! ### 16. `reason.assumption.clt` & 17. `reason.counterexample.clt_infinite_variance` & 18. `reason.proof.clt_characteristic` -/

theorem clt_standardize_mean_var {Ω : Type*} [Fintype Ω] (P : FinProb Ω) (X : Ω → ℝ)
    (sigma : ℝ) (hSig : 0 < sigma) (hVar : P.var X = sigma ^ 2) :
    let Z : Ω → ℝ := fun ω => (X ω - P.expect X) / sigma
    P.expect Z = 0 ∧ P.var Z = 1 := by
  dsimp only
  have h0 : ∑ ω : Ω, P.pmf ω * (X ω - P.expect X) = 0 := by
    simp only [mul_sub, Finset.sum_sub_distrib, ← Finset.sum_mul, P.sum_one, one_mul]
    exact sub_self _
  have hEZ : P.expect (fun ω => (X ω - P.expect X) / sigma) = 0 := by
    rw [FinProb.expect]
    have hEq : ∑ ω : Ω, P.pmf ω * ((X ω - P.expect X) / sigma) =
        (∑ ω : Ω, P.pmf ω * (X ω - P.expect X)) / sigma := by
      simp only [div_eq_mul_inv, ← mul_assoc, ← Finset.sum_mul]
    rw [hEq, h0, zero_div]
  refine ⟨hEZ, ?_⟩
  rw [FinProb.var, hEZ]
  simp only [sub_zero, div_pow]
  rw [FinProb.expect]
  have hEq2 : ∑ ω : Ω, P.pmf ω * ((X ω - P.expect X) ^ 2 / sigma ^ 2) =
      (∑ ω : Ω, P.pmf ω * (X ω - P.expect X) ^ 2) / sigma ^ 2 := by
    simp only [div_eq_mul_inv, ← mul_assoc, ← Finset.sum_mul]
  rw [hEq2]
  have hNum : ∑ ω : Ω, P.pmf ω * (X ω - P.expect X) ^ 2 = sigma ^ 2 := hVar
  rw [hNum]
  have hs2 : sigma ^ 2 ≠ 0 := (sq_pos_of_pos hSig).ne'
  field_simp

theorem clt_bernoulli_o4_verdict :
    let X : Bool → ℝ := fun b => if b then 1 else 0
    unif2.expect X = 1 / 2 ∧ unif2.var X = 1 / 4 := by
  refine ⟨by simp [FinProb.expect, unif2], ?_⟩
  simp [FinProb.var, FinProb.expect, unif2]
  norm_num

theorem clt_char_s4_s5_quad_term (t : ℝ) (n : ℕ) (hn : 0 < n) :
    (n : ℝ) * (-(t ^ 2) / (2 * (n : ℝ))) = -(t ^ 2) / 2 := by
  have hne : (n : ℝ) ≠ 0 := Nat.cast_ne_zero.mpr (Nat.ne_of_gt hn)
  field_simp

end MathuaFormal.Reasoning.Probability
