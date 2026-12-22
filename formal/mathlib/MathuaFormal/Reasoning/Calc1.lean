/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of all 18 Calculus I Reasoning Lab exercises
(`internal/reasoning/catalogue_calc1.go`).
-/
import Mathlib.Topology.Order.IntermediateValue
import Mathlib.Analysis.Calculus.MeanValue
import Mathlib.Analysis.Calculus.LocalExtr.Basic
import Mathlib.Analysis.Calculus.LHopital
import Mathlib.MeasureTheory.Integral.IntervalIntegral.FundThmCalculus
import Mathlib.Analysis.SpecialFunctions.Trigonometric.Deriv
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum

open Filter Set Topology

namespace MathuaFormal.Reasoning.Calc1

/-! ### 1. `reason.assumption.ivt_hypotheses` -/

theorem ivt_o1_sound (f : ℝ → ℝ) (a b y : ℝ) (hab : a ≤ b)
    (hCont : ContinuousOn f (Icc a b))
    (hy : y ∈ Icc (f a) (f b)) :
    ∃ c ∈ Icc a b, f c = y :=
  intermediate_value_Icc hab hCont hy

private noncomputable def stepAtHalf (x : ℝ) : ℝ :=
  if x < 1 / 2 then -1 else 1

theorem ivt_o1_necessary :
    stepAtHalf 0 < 0 ∧ 0 < stepAtHalf 1 ∧ ∀ x ∈ Icc (0 : ℝ) 1, stepAtHalf x ≠ 0 := by
  refine ⟨by simp [stepAtHalf], by simp [stepAtHalf]; norm_num, fun x _ => ?_⟩
  simp only [stepAtHalf]
  split_ifs <;> norm_num

theorem ivt_o2_sufficient (f : ℝ → ℝ) (a b y : ℝ) (hab : a ≤ b)
    (hDiff : DifferentiableOn ℝ f (Icc a b))
    (hy : y ∈ Icc (f a) (f b)) :
    ∃ c ∈ Icc a b, f c = y :=
  intermediate_value_Icc hab hDiff.continuousOn hy

theorem ivt_o2_o3_o4 :
    (ContinuousOn (fun x : ℝ => |x|) (Icc (-1 : ℝ) 1) ∧ ¬ DifferentiableAt ℝ (fun x : ℝ => |x|) 0) ∧
    (∀ y ∈ Icc (1 : ℝ) 2, ∃ c ∈ Icc (1 : ℝ) 2, c = y) := by
  refine ⟨⟨continuous_abs.continuousOn, ?_⟩, fun y hy => ⟨y, hy, rfl⟩⟩
  intro hDiff
  have h1 := hDiff.hasDerivAt
  have hR : HasDerivWithinAt (fun x : ℝ => |x|) 1 (Ici 0) 0 := by
    have hId : HasDerivWithinAt (fun x : ℝ => x) 1 (Ici 0) 0 := (hasDerivAt_id 0).hasDerivWithinAt
    refine hId.congr (fun x hx => abs_of_nonneg hx) (by simp)
  have hL : HasDerivWithinAt (fun x : ℝ => |x|) (-1) (Iic 0) 0 := by
    have hNeg : HasDerivWithinAt (fun x : ℝ => -x) (-1) (Iic 0) 0 := (hasDerivAt_neg 0).hasDerivWithinAt
    refine hNeg.congr (fun x hx => abs_of_nonpos hx) (by simp)
  have hEqR : deriv (fun x : ℝ => |x|) 0 = 1 := by
    have a := h1.hasDerivWithinAt.derivWithin (uniqueDiffWithinAt_Ici 0)
    have b := hR.derivWithin (uniqueDiffWithinAt_Ici 0)
    linarith
  have hEqL : deriv (fun x : ℝ => |x|) 0 = -1 := by
    have a := h1.hasDerivWithinAt.derivWithin (uniqueDiffWithinAt_Iic 0)
    have b := hL.derivWithin (uniqueDiffWithinAt_Iic 0)
    linarith
  linarith

/-! ### 2. `reason.counterexample.ivt_converse` -/

def IVTConverseHyp (f : ℝ → ℝ) : Prop :=
  f 0 < 0 ∧ 0 < f 1 ∧ ∃ c ∈ Ioo (0 : ℝ) 1, f c = 0

private noncomputable def ivtJump (x : ℝ) : ℝ :=
  if x = 1 / 4 then 0 else x - 1 / 2

private noncomputable def ivtNoZero (x : ℝ) : ℝ :=
  if x = 1 / 2 then 3 else x - 1 / 2

theorem ivt_converse_o1_verdict :
    IVTConverseHyp (fun x => x - 1 / 2) ∧ ContinuousOn (fun x : ℝ => x - 1 / 2) (Icc 0 1) :=
  ⟨⟨by norm_num, by norm_num, 1 / 2, by constructor <;> norm_num, by norm_num⟩,
   (continuous_id.sub continuous_const).continuousOn⟩

theorem ivt_converse_o2_verdict :
    IVTConverseHyp ivtJump ∧ ¬ ContinuousOn ivtJump (Icc 0 1) := by
  refine ⟨⟨by simp [ivtJump], by simp [ivtJump]; norm_num,
    1 / 4, by constructor <;> norm_num, by simp [ivtJump]⟩, ?_⟩
  intro hCont
  have hMem : (1 / 4 : ℝ) ∈ Icc (0 : ℝ) 1 := by constructor <;> norm_num
  have hLim := (hCont (1 / 4) hMem).tendsto
  let seq : ℕ → ℝ := fun n => 1 / 4 + 1 / ((n : ℝ) + 10)
  have hSeqIn : ∀ n, seq n ∈ Icc (0 : ℝ) 1 := by
    intro n
    have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 10) := by positivity
    have hle : (1 : ℝ) / ((n : ℝ) + 10) ≤ 1 / 10 := by
      have : (10 : ℝ) ≤ (n : ℝ) + 10 := by linarith [Nat.cast_nonneg (α := ℝ) n]
      exact one_div_le_one_div_of_le (by norm_num) this
    constructor <;> dsimp [seq] <;> linarith
  have hSeqTend : Tendsto seq atTop (nhdsWithin (1 / 4) (Icc 0 1)) := by
    rw [tendsto_nhdsWithin_iff]
    refine ⟨?_, Eventually.of_forall hSeqIn⟩
    have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 10)) atTop (nhds 0) := by
      have hshift := (tendsto_one_div_add_atTop_nhds_zero_nat (𝕜 := ℝ)).comp (tendsto_add_atTop_nat 9)
      have hEq : (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 10)) =
          ((fun m : ℕ => (1 : ℝ) / ((m : ℝ) + 1)) ∘ fun n => n + 9) := by
        ext n; simp only [Function.comp_apply, Nat.cast_add]; ring_nf
      rw [hEq]; exact hshift
    simpa [seq] using (tendsto_const_nhds (x := (1 / 4 : ℝ))).add h0
  have hVal := hLim.comp hSeqTend
  have hEqFn : (ivtJump ∘ seq) = fun n => seq n - 1 / 2 := by
    ext n
    have hne : seq n ≠ 1 / 4 := by
      dsimp [seq]
      have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 10) := by positivity
      linarith
    simp only [Function.comp_apply, ivtJump, if_neg hne]
  rw [hEqFn] at hVal
  have hOther : Tendsto (fun n => seq n - 1 / 2) atTop (nhds (-1 / 4)) := by
    have h1 := (tendsto_nhdsWithin_iff.mp hSeqTend).1.sub (tendsto_const_nhds (x := (1 / 2 : ℝ)))
    convert h1 using 1; norm_num
  have hContra : ivtJump (1 / 4) = -1 / 4 := tendsto_nhds_unique hVal hOther
  simp only [ivtJump, ↓reduceIte] at hContra
  norm_num at hContra

theorem ivt_converse_o3_verdict :
    ¬ IVTConverseHyp (fun x => x ^ 2) ∧ ContinuousOn (fun x : ℝ => x ^ 2) (Icc 0 1) :=
  ⟨fun ⟨h0, _, _⟩ => by norm_num at h0, (continuous_pow 2).continuousOn⟩

theorem ivt_converse_o4_verdict :
    ¬ IVTConverseHyp ivtNoZero ∧ ¬ ContinuousOn ivtNoZero (Icc 0 1) := by
  refine ⟨?_, ?_⟩
  · rintro ⟨_, _, c, _, hc⟩
    simp only [ivtNoZero] at hc
    split_ifs at hc with h
    · norm_num at hc
    · exact h (by linarith)
  · intro hCont
    have hMem : (1 / 2 : ℝ) ∈ Icc (0 : ℝ) 1 := by constructor <;> norm_num
    have hLim := (hCont (1 / 2) hMem).tendsto
    let seq : ℕ → ℝ := fun n => 1 / 2 + 1 / ((n : ℝ) + 10)
    have hSeqIn : ∀ n, seq n ∈ Icc (0 : ℝ) 1 := by
      intro n
      have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 10) := by positivity
      have hle : (1 : ℝ) / ((n : ℝ) + 10) ≤ 1 / 10 := by
        have : (10 : ℝ) ≤ (n : ℝ) + 10 := by linarith [Nat.cast_nonneg (α := ℝ) n]
        exact one_div_le_one_div_of_le (by norm_num) this
      constructor <;> dsimp [seq] <;> linarith
    have hSeqTend : Tendsto seq atTop (nhdsWithin (1 / 2) (Icc 0 1)) := by
      rw [tendsto_nhdsWithin_iff]
      refine ⟨?_, Eventually.of_forall hSeqIn⟩
      have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 10)) atTop (nhds 0) := by
        have hshift := (tendsto_one_div_add_atTop_nhds_zero_nat (𝕜 := ℝ)).comp (tendsto_add_atTop_nat 9)
        have hEq : (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 10)) =
            ((fun m : ℕ => (1 : ℝ) / ((m : ℝ) + 1)) ∘ fun n => n + 9) := by
          ext n; simp only [Function.comp_apply, Nat.cast_add]; ring_nf
        rw [hEq]; exact hshift
      simpa [seq] using (tendsto_const_nhds (x := (1 / 2 : ℝ))).add h0
    have hVal := hLim.comp hSeqTend
    have hEqFn : (ivtNoZero ∘ seq) = fun n => seq n - 1 / 2 := by
      ext n
      have hne : seq n ≠ 1 / 2 := by
        dsimp [seq]
        have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 10) := by positivity
        linarith
      simp only [Function.comp_apply, ivtNoZero, if_neg hne]
    rw [hEqFn] at hVal
    have hOther : Tendsto (fun n => seq n - 1 / 2) atTop (nhds 0) := by
      have h1 := (tendsto_nhdsWithin_iff.mp hSeqTend).1.sub (tendsto_const_nhds (x := (1 / 2 : ℝ)))
      convert h1 using 1; norm_num
    have hContra : ivtNoZero (1 / 2) = 0 := tendsto_nhds_unique hVal hOther
    simp [ivtNoZero] at hContra

/-! ### 3. `reason.proof.ivt_supremum` -/

theorem ivt_sup_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (a b : ℝ) (hab : a ≤ b)
    (hCont : ContinuousOn f (Icc a b)) (ha : f a < 0) (hb : 0 < f b) :
    ∃ c ∈ Icc a b, f c = 0 :=
  intermediate_value_Icc hab hCont ⟨ha.le, hb.le⟩

/-! ### 4. `reason.assumption.mvt_hypotheses` & 5. `reason.counterexample.fermat_converse` & 6. `reason.proof.rolle_from_evt` -/

theorem mvt_o1_o2_sound (f : ℝ → ℝ) (a b : ℝ) (hab : a < b)
    (hCont : ContinuousOn f (Icc a b)) (hDiff : DifferentiableOn ℝ f (Ioo a b)) :
    ∃ c ∈ Ioo a b, deriv f c = (f b - f a) / (b - a) :=
  exists_deriv_eq_slope f hab hCont hDiff

theorem mvt_o1_o2_necessary :
    (∀ c ∈ Ioo (-1 : ℝ) 1, c ≠ 0 → deriv (fun x : ℝ => |x|) c ≠ 0) ∧
    (¬ DifferentiableAt ℝ (fun x : ℝ => |x|) 0) := by
  refine ⟨fun c _ hc h0 => ?_, ivt_o2_o3_o4.1.2⟩
  rcases lt_or_gt_of_ne hc with hlt | hgt
  · have hd : HasDerivAt (fun x : ℝ => |x|) (-1) c := by
      refine (hasDerivAt_neg c).congr_of_eventuallyEq ?_
      filter_upwards [gt_mem_nhds hlt] with x hx
      exact abs_of_neg hx
    have := hd.deriv
    linarith
  · have hd : HasDerivAt (fun x : ℝ => |x|) 1 c := by
      refine (hasDerivAt_id c).congr_of_eventuallyEq ?_
      filter_upwards [lt_mem_nhds hgt] with x hx
      exact abs_of_pos hx
    have := hd.deriv
    linarith

theorem fermat_converse_o1_verdict :
    deriv (fun x : ℝ => x ^ 3) 0 = 0 ∧ ¬ IsLocalExtr (fun x : ℝ => x ^ 3) 0 := by
  refine ⟨by simp, ?_⟩
  rintro (hMin | hMax)
  · rcases (Metric.eventually_nhds_iff.mp hMin) with ⟨ε, hε, hle⟩
    have hNeg : (-(ε / 2)) ^ 3 < (0 : ℝ) ^ 3 := by
      have hpos : 0 < (ε / 2) ^ 3 := by positivity
      have hEq : (-(ε / 2)) ^ 3 = -((ε / 2) ^ 3) := by ring
      rw [hEq]; norm_num; linarith
    have hMem : dist (-(ε / 2)) 0 < ε := by
      rw [Real.dist_eq, sub_zero, abs_neg, abs_of_pos (by linarith)]; linarith
    have := hle hMem
    linarith
  · rcases (Metric.eventually_nhds_iff.mp hMax) with ⟨ε, hε, hle⟩
    have hPos : (0 : ℝ) ^ 3 < (ε / 2) ^ 3 := by
      have hpos : 0 < (ε / 2) ^ 3 := by positivity
      norm_num; linarith
    have hMem : dist (ε / 2) 0 < ε := by
      rw [Real.dist_eq, sub_zero, abs_of_pos (by linarith)]; linarith
    have := hle hMem
    linarith

theorem fermat_converse_o2_verdict :
    deriv (fun x : ℝ => x ^ 2) 0 = 0 ∧ IsLocalExtr (fun x : ℝ => x ^ 2) 0 := by
  refine ⟨by simp, Or.inl ?_⟩
  exact Eventually.of_forall fun x => by dsimp only; nlinarith

theorem fermat_converse_o3_verdict :
    ¬ DifferentiableAt ℝ (fun x : ℝ => |x|) 0 ∧ IsLocalExtr (fun x : ℝ => |x|) 0 := by
  refine ⟨ivt_o2_o3_o4.1.2, Or.inl ?_⟩
  exact Eventually.of_forall fun x => by simp [abs_nonneg]

theorem fermat_converse_o4_verdict :
    deriv (fun _ : ℝ => (5 : ℝ)) 0 = 0 ∧ IsLocalExtr (fun _ : ℝ => (5 : ℝ)) 0 := by
  refine ⟨by simp, Or.inl ?_⟩
  exact Eventually.of_forall fun _ => le_rfl

theorem rolle_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (a b : ℝ) (hab : a < b)
    (hCont : ContinuousOn f (Icc a b)) (_hDiff : DifferentiableOn ℝ f (Ioo a b))
    (hEq : f a = f b) :
    ∃ c ∈ Ioo a b, deriv f c = 0 :=
  exists_deriv_eq_zero hab hCont hEq

/-! ### 7. `reason.assumption.rolle_hypotheses` & 8. `reason.counterexample.rolle_without_continuity` & 9. `reason.proof.mvt_from_rolle` -/

theorem rolle_o1_o2_o3_o4_o5 :
    (∀ c ∈ Ioo (0 : ℝ) 1, deriv (fun _ : ℝ => (5 : ℝ)) c = 0) :=
  fun _ _ => by simp

private noncomputable def rolleBreak (x : ℝ) : ℝ :=
  if x < 1 then x else 0

theorem rolle_without_cont_o1_verdict :
    rolleBreak 0 = rolleBreak 1 ∧
    ∀ c ∈ Ioo (0 : ℝ) 1, HasDerivAt rolleBreak 1 c ∧ (1 : ℝ) ≠ 0 := by
  refine ⟨by simp [rolleBreak], fun c hc => ⟨?_, by norm_num⟩⟩
  have hId := hasDerivAt_id c
  refine hId.congr_of_eventuallyEq ?_
  filter_upwards [gt_mem_nhds hc.2] with x hx
  simp [rolleBreak, hx]

theorem rolle_without_cont_o2_verdict :
    ((-1 : ℝ) ^ 2 = (1 : ℝ) ^ 2) ∧ ∃ c ∈ Ioo (-1 : ℝ) 1, deriv (fun x : ℝ => x ^ 2) c = 0 :=
  ⟨by norm_num, 0, by constructor <;> norm_num, by simp⟩

theorem rolle_without_cont_o3_verdict :
    ((0 : ℝ) ^ 2 ≠ (1 : ℝ) ^ 2) ∧ ∀ c ∈ Ioo (0 : ℝ) 1, deriv (fun x : ℝ => x ^ 2) c ≠ 0 := by
  refine ⟨by norm_num, fun c hc => ?_⟩
  have hd : HasDerivAt (fun x : ℝ => x ^ 2) (2 * c) c := by
    simpa using hasDerivAt_pow 2 c
  rw [hd.deriv]
  linarith [hc.1]

theorem rolle_without_cont_o4_verdict :
    ((-1 : ℝ) ^ 3 ≠ (1 : ℝ) ^ 3) ∧ ∃ c ∈ Ioo (-1 : ℝ) 1, deriv (fun x : ℝ => x ^ 3) c = 0 :=
  ⟨by norm_num, 0, by constructor <;> norm_num, by simp⟩

theorem mvt_from_rolle_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (a b : ℝ) (hab : a < b)
    (hCont : ContinuousOn f (Icc a b)) (hDiff : DifferentiableOn ℝ f (Ioo a b)) :
    let m := (f b - f a) / (b - a)
    let g : ℝ → ℝ := fun x => f x - f a - m * (x - a)
    g a = 0 ∧ g b = 0 ∧ ∃ c ∈ Ioo a b, deriv f c = m := by
  dsimp only
  have hne : b - a ≠ 0 := sub_ne_zero.mpr hab.ne'
  refine ⟨by ring, ?_, exists_deriv_eq_slope f hab hCont hDiff⟩
  field_simp
  ring

/-! ### 10. `reason.assumption.diff_implies_cont` & 11. `reason.proof.diff_implies_cont` & 12. `reason.counterexample.cont_not_diff` -/

theorem diff_implies_cont_sound (f : ℝ → ℝ) (x₀ : ℝ) (hDiff : DifferentiableAt ℝ f x₀) :
    ContinuousAt f x₀ :=
  hDiff.continuousAt

theorem diff_implies_cont_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (x₀ L : ℝ)
    (hDeriv : HasDerivAt f L x₀) :
    ContinuousAt f x₀ :=
  hDeriv.continuousAt

private noncomputable def jumpAtZero (x : ℝ) : ℝ :=
  if x < 0 then x else 1

theorem cont_not_diff_o1_verdict :
    ContinuousAt (fun x : ℝ => |x|) 0 ∧ ¬ DifferentiableAt ℝ (fun x : ℝ => |x|) 0 :=
  ⟨continuous_abs.continuousAt, ivt_o2_o3_o4.1.2⟩

theorem cont_not_diff_o2_verdict :
    ContinuousAt (fun x : ℝ => x ^ 2) 0 ∧ DifferentiableAt ℝ (fun x : ℝ => x ^ 2) 0 :=
  ⟨(continuous_pow 2).continuousAt, (hasDerivAt_pow 2 0).differentiableAt⟩

theorem cont_not_diff_o3_verdict :
    ¬ ContinuousAt jumpAtZero 0 ∧ ¬ DifferentiableAt ℝ jumpAtZero 0 := by
  have hNotCont : ¬ ContinuousAt jumpAtZero 0 := by
    intro hC
    let seq : ℕ → ℝ := fun n => -(1 / ((n : ℝ) + 1))
    have hSeq : Tendsto seq atTop (nhds 0) := by
      have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) atTop (nhds 0) :=
        tendsto_one_div_add_atTop_nhds_zero_nat
      simpa [seq] using h0.neg
    have hVal := hC.tendsto.comp hSeq
    have hEq : (jumpAtZero ∘ seq) = seq := by
      ext n
      have hneg : seq n < 0 := by
        have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 1) := by positivity
        dsimp only [seq]; linarith
      simp [jumpAtZero, hneg]
    rw [hEq] at hVal
    have hContra : jumpAtZero 0 = 0 := tendsto_nhds_unique hVal hSeq
    simp [jumpAtZero] at hContra
  exact ⟨hNotCont, fun hD => hNotCont hD.continuousAt⟩

theorem cont_not_diff_o4_verdict :
    ContinuousAt (fun _ : ℝ => (3 : ℝ)) 0 ∧ DifferentiableAt ℝ (fun _ : ℝ => (3 : ℝ)) 0 :=
  ⟨continuousAt_const, differentiableAt_const 3⟩

/-! ### 13. `reason.assumption.lhopital_hypotheses` & 14. `reason.counterexample.lhopital_failure` & 15. `reason.proof.lhopital_cauchy` -/

theorem lhopital_o1_o2_o3_necessary :
    Tendsto (fun x : ℝ => (x + 1) / (x + 1)) (nhdsWithin 0 (Ioi 0)) (nhds 1) ∧
    (0 + 1 : ℝ) ≠ 0 := by
  refine ⟨?_, by norm_num⟩
  have hEq : ∀ᶠ x in nhdsWithin (0 : ℝ) (Ioi 0), (x + 1) / (x + 1) = (1 : ℝ) := by
    filter_upwards [self_mem_nhdsWithin] with x hx
    have hpos : (0 : ℝ) < x + 1 := by linarith [show (0 : ℝ) < x from hx]
    exact div_self hpos.ne'
  exact tendsto_const_nhds.congr' (hEq.mono fun _ h => h.symm)

theorem lhopital_s1_s2_s3_s4_s5 (f g : ℝ → ℝ) (a b L : ℝ) (hab : a < b)
    (hdf : ∀ x ∈ Ioo a b, DifferentiableAt ℝ f x)
    (hdg : ∀ x ∈ Ioo a b, deriv g x ≠ 0)
    (hfa : Tendsto f (nhdsWithin a (Ioi a)) (nhds 0))
    (hga : Tendsto g (nhdsWithin a (Ioi a)) (nhds 0))
    (hLim : Tendsto (fun x => deriv f x / deriv g x) (nhdsWithin a (Ioi a)) (nhds L)) :
    Tendsto (fun x => f x / g x) (nhdsWithin a (Ioi a)) (nhds L) := by
  have hDiffF : DifferentiableOn ℝ f (Ioo a b) := fun x hx => (hdf x hx).differentiableWithinAt
  exact deriv.lhopital_zero_right_on_Ioo hab hDiffF hdg hfa hga hLim

theorem lhopital_o2_o3_verdicts :
    (Tendsto (fun x : ℝ => x ^ 2 / x) (nhdsWithin 0 (Ioi 0)) (nhds 0)) ∧
    (Tendsto (fun x : ℝ => Real.sin x / x) (nhdsWithin 0 (Ioi 0)) (nhds 1)) := by
  refine ⟨?_, ?_⟩
  · have hEq : ∀ᶠ x in nhdsWithin (0 : ℝ) (Ioi 0), x ^ 2 / x = x := by
      filter_upwards [self_mem_nhdsWithin] with x hx
      have hne : x ≠ 0 := ne_of_gt hx
      field_simp
    exact (tendsto_nhdsWithin_of_tendsto_nhds (continuous_id.tendsto 0)).congr' (hEq.mono fun _ h => h.symm)
  · have hSin := Real.hasDerivAt_sin 0
    rw [hasDerivAt_iff_tendsto_slope_zero] at hSin
    have h1 := hSin.mono_left (nhdsWithin_mono 0 (fun x (hx : x ∈ Ioi (0 : ℝ)) => ne_of_gt hx))
    simpa [Real.sin_zero, Real.cos_zero, smul_eq_mul, div_eq_inv_mul] using h1

theorem lhopital_o4_verdict :
    ((1 : ℝ) ≠ 0) ∧ (deriv (fun _ : ℝ => (1 : ℝ)) 0 = 0) :=
  ⟨by norm_num, by simp⟩

/-! ### 16. `reason.assumption.ftc_hypotheses` & 17. `reason.counterexample.ftc_without_continuity` & 18. `reason.proof.ftc_average` -/

theorem ftc_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (a _b : ℝ) (hCont : Continuous f) (x : ℝ) :
    HasDerivAt (fun u => ∫ t in a..u, f t) (f x) x :=
  intervalIntegral.integral_hasDerivAt_right (hCont.intervalIntegrable a x)
    (hCont.stronglyMeasurableAtFilter _ _) hCont.continuousAt

theorem ftc_o3_o4_o5_irrelevant_suff (x : ℝ) :
    HasDerivAt (fun u => ∫ t in (2 : ℝ)..u, -|t|) (-|x|) x :=
  ftc_s1_s2_s3_s4_s5 (fun t => -|t|) 2 0 continuous_abs.neg x

theorem ftc_o2_o4_verdicts :
    (∀ x : ℝ, HasDerivAt (fun u => ∫ t in (0 : ℝ)..u, t ^ 2) (x ^ 2) x) ∧
    (∀ x : ℝ, HasDerivAt (fun u => ∫ t in (0 : ℝ)..u, |t|) |x| x) :=
  ⟨fun x => ftc_s1_s2_s3_s4_s5 (fun t => t ^ 2) 0 2 (continuous_pow 2) x,
   fun x => ftc_s1_s2_s3_s4_s5 (fun t => |t|) 0 2 continuous_abs x⟩

theorem ftc_o1_step_kink :
    let F : ℝ → ℝ := fun x => if x < 1 then 0 else x - 1
    ¬ DifferentiableAt ℝ F 1 := by
  dsimp only
  intro hDiff
  have h1 := hDiff.hasDerivAt
  have hL : HasDerivWithinAt (fun x : ℝ => if x < 1 then (0 : ℝ) else x - 1) 0 (Iic 1) 1 := by
    refine (hasDerivAt_const (1 : ℝ) (0 : ℝ)).hasDerivWithinAt.congr (fun x hx => ?_) (by simp)
    rcases lt_or_eq_of_le (show x ≤ 1 from hx) with hlt | rfl
    · simp [hlt]
    · simp
  have hR : HasDerivWithinAt (fun x : ℝ => if x < 1 then (0 : ℝ) else x - 1) 1 (Ici 1) 1 := by
    have hd : HasDerivAt (fun x : ℝ => x - 1) 1 1 := by simpa using (hasDerivAt_id (1 : ℝ)).sub_const 1
    refine hd.hasDerivWithinAt.congr (fun x hx => ?_) (by simp)
    have hnotlt : ¬ (x < 1) := not_lt_of_ge hx
    simp [hnotlt]
  have hEqL : deriv (fun x : ℝ => if x < 1 then (0 : ℝ) else x - 1) 1 = 0 := by
    have a := h1.hasDerivWithinAt.derivWithin (uniqueDiffWithinAt_Iic 1)
    have b := hL.derivWithin (uniqueDiffWithinAt_Iic 1)
    linarith
  have hEqR : deriv (fun x : ℝ => if x < 1 then (0 : ℝ) else x - 1) 1 = 1 := by
    have a := h1.hasDerivWithinAt.derivWithin (uniqueDiffWithinAt_Ici 1)
    have b := hR.derivWithin (uniqueDiffWithinAt_Ici 1)
    linarith
  linarith

end MathuaFormal.Reasoning.Calc1
