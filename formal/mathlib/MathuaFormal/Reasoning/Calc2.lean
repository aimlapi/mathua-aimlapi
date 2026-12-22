/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of all 18 Calculus II Reasoning Lab exercises
(`internal/reasoning/catalogue_calc2.go`).
-/
import Mathlib.Topology.Algebra.InfiniteSum.Real
import Mathlib.Analysis.SpecificLimits.Basic
import Mathlib.Analysis.SpecificLimits.Normed
import Mathlib.Analysis.PSeries
import Mathlib.Analysis.Calculus.Taylor
import Mathlib.Analysis.SpecialFunctions.ExpDeriv
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum

open Filter Set Topology Finset

namespace MathuaFormal.Reasoning.Calc2

/-! ### 1. `reason.assumption.nth_term_test` & 2. `reason.counterexample.terms_to_zero` & 3. `reason.proof.nth_term_test` -/

theorem nth_term_s1_s2_s3_s4 (a : ℕ → ℝ) (S : ℝ)
    (hConv : Tendsto (fun n => ∑ k ∈ Finset.range n, a k) atTop (nhds S)) :
    Tendsto a atTop (nhds 0) := by
  have hShift : Tendsto (fun n => ∑ k ∈ Finset.range (n + 1), a k) atTop (nhds S) :=
    hConv.comp (tendsto_add_atTop_nat 1)
  have hSub := hShift.sub hConv
  have hEq : (fun n => (∑ k ∈ Finset.range (n + 1), a k) - (∑ k ∈ Finset.range n, a k)) = a := by
    ext n
    rw [Finset.sum_range_succ, add_sub_cancel_left]
  rw [hEq, sub_self] at hSub
  exact hSub

theorem nth_term_test_sound (a : ℕ → ℝ) (hNotZero : ¬ Tendsto a atTop (nhds 0)) :
    ¬ ∃ S : ℝ, Tendsto (fun n => ∑ k ∈ Finset.range n, a k) atTop (nhds S) := by
  rintro ⟨S, hS⟩
  exact hNotZero (nth_term_s1_s2_s3_s4 a S hS)

theorem terms_to_zero_o1_verdict :
    Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) atTop (nhds 0) ∧
    ¬ Summable (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) := by
  refine ⟨tendsto_one_div_add_atTop_nhds_zero_nat, ?_⟩
  intro hSum
  have hHarm : Summable (fun n : ℕ => (1 : ℝ) / (n : ℝ)) := by
    rw [← summable_nat_add_iff 1]
    simpa [Nat.cast_add, Nat.cast_one] using hSum
  exact Real.not_summable_one_div_natCast hHarm

theorem terms_to_zero_o2_verdict :
    Tendsto (fun n : ℕ => ((1 / 2 : ℝ) ^ n)) atTop (nhds 0) ∧
    Summable (fun n : ℕ => ((1 / 2 : ℝ) ^ n)) :=
  ⟨tendsto_pow_atTop_nhds_zero_of_lt_one (by norm_num) (by norm_num),
   summable_geometric_of_lt_one (by norm_num) (by norm_num)⟩

theorem terms_to_zero_o3_verdict :
    ¬ Tendsto (fun _ : ℕ => (1 : ℝ)) atTop (nhds 0) ∧
    ¬ Summable (fun _ : ℕ => (1 : ℝ)) := by
  have h0 : ¬ Tendsto (fun _ : ℕ => (1 : ℝ)) atTop (nhds 0) := by
    intro h
    have hEq : (1 : ℝ) = 0 := tendsto_nhds_unique tendsto_const_nhds h
    norm_num at hEq
  exact ⟨h0, fun hSum => h0 hSum.tendsto_atTop_zero⟩

theorem terms_to_zero_o4_verdict :
    ¬ Tendsto (fun n : ℕ => (-1 : ℝ) ^ n) atTop (nhds 0) ∧
    ¬ Summable (fun n : ℕ => (-1 : ℝ) ^ n) := by
  have h0 : ¬ Tendsto (fun n : ℕ => (-1 : ℝ) ^ n) atTop (nhds 0) := by
    intro h
    have hEven := h.comp (show Tendsto (fun k => 2 * k) atTop atTop from
      (strictMono_mul_left_of_pos (by omega : 0 < 2)).tendsto_atTop)
    have hEqFn : ((fun n : ℕ => (-1 : ℝ) ^ n) ∘ fun k => 2 * k) = fun _ => (1 : ℝ) := by
      ext k; simp [pow_mul]
    rw [hEqFn] at hEven
    have hEq : (1 : ℝ) = 0 := tendsto_nhds_unique tendsto_const_nhds hEven
    norm_num at hEq
  exact ⟨h0, fun hSum => h0 hSum.tendsto_atTop_zero⟩

/-! ### 4. `reason.assumption.leibniz_hypotheses` & 5. `reason.counterexample.alternating_without_monotone` & 6. `reason.proof.leibniz_pairs` -/

theorem leibniz_s1_s2_s3_s4_s5 (b : ℕ → ℝ)
    (hAntitone : Antitone b) (hZero : Tendsto b atTop (nhds 0)) :
    ∃ L : ℝ, Tendsto (fun n => ∑ k ∈ Finset.range n, (-1 : ℝ) ^ k * b k) atTop (nhds L) :=
  hAntitone.tendsto_alternating_series_of_tendsto_zero hZero

theorem leibniz_o4_sufficient (b : ℕ → ℝ) (hSum : Summable b) (hNonneg : ∀ n, 0 ≤ b n) :
    Summable (fun n => (-1 : ℝ) ^ n * b n) := by
  apply Summable.of_norm
  have hNorm : (fun n => ‖(-1 : ℝ) ^ n * b n‖) = b := by
    ext n
    rw [norm_mul, norm_pow, Real.norm_eq_abs, abs_neg, abs_one, one_pow, one_mul,
      Real.norm_eq_abs, abs_of_nonneg (hNonneg n)]
  rwa [hNorm]

private theorem summable_one_div_succ_sq :
    Summable (fun k : ℕ => (1 : ℝ) / ((k : ℝ) + 1) ^ 2) := by
  have hSq : Summable (fun m : ℕ => (1 : ℝ) / ((m : ℝ) ^ (2 : ℕ))) :=
    Real.summable_one_div_nat_pow.mpr (by omega)
  have hShift : Summable (fun k : ℕ => (1 : ℝ) / (((k + 1 : ℕ) : ℝ) ^ (2 : ℕ))) :=
    (summable_nat_add_iff 1).mpr hSq
  exact hShift.congr fun k => by push_cast; rfl

theorem alt_no_mono_o1_verdict :
    let b : ℕ → ℝ := fun n => if n % 2 = 0 then 1 / ((n : ℝ) + 1) else 1 / ((n : ℝ) + 1) ^ 2
    Tendsto b atTop (nhds 0) ∧
    ¬ ∃ L : ℝ, Tendsto (fun N => ∑ n ∈ Finset.range N, (-1 : ℝ) ^ n * b n) atTop (nhds L) := by
  dsimp only
  refine ⟨?_, ?_⟩
  · rw [Metric.tendsto_atTop]
    intro ε hε
    have h0 := Metric.tendsto_atTop.mp (tendsto_one_div_add_atTop_nhds_zero_nat (𝕜 := ℝ)) ε hε
    rcases h0 with ⟨N, hN⟩
    refine ⟨N, fun n hn => ?_⟩
    have h1 := hN n hn
    rw [Real.dist_eq, sub_zero, abs_of_nonneg (by positivity)] at h1
    rw [Real.dist_eq, sub_zero]
    split_ifs
    · rwa [abs_of_nonneg (by positivity)]
    · rw [abs_of_nonneg (by positivity)]
      have hsq : (1 : ℝ) / ((n : ℝ) + 1) ^ 2 ≤ 1 / ((n : ℝ) + 1) := by
        have hge : (1 : ℝ) ≤ (n : ℝ) + 1 := by linarith [Nat.cast_nonneg (α := ℝ) n]
        have hsq' : (n : ℝ) + 1 ≤ ((n : ℝ) + 1) ^ 2 := by nlinarith
        exact one_div_le_one_div_of_le (by positivity) hsq'
      exact lt_of_le_of_lt hsq h1
  · rintro ⟨L, hL⟩
    have hOddSummable : Summable (fun k : ℕ => (1 : ℝ) / (2 * (k : ℝ) + 2) ^ 2) := by
      refine Summable.of_nonneg_of_le (fun _ => by positivity) (fun k => ?_) summable_one_div_succ_sq
      have h1 : ((k : ℝ) + 1) ^ 2 ≤ (2 * (k : ℝ) + 2) ^ 2 := by
        have hk : 0 ≤ (k : ℝ) := Nat.cast_nonneg k
        nlinarith
      exact one_div_le_one_div_of_le (by positivity) h1
    have hEvenPart : Tendsto (fun m => ∑ n ∈ Finset.range (2 * m),
        (-1 : ℝ) ^ n * (if n % 2 = 0 then 1 / ((n : ℝ) + 1) else 1 / ((n : ℝ) + 1) ^ 2))
        atTop (nhds L) :=
      hL.comp ((strictMono_mul_left_of_pos (by omega : 0 < 2)).tendsto_atTop)
    have hSplit : ∀ m : ℕ,
        ∑ n ∈ Finset.range (2 * m),
          (-1 : ℝ) ^ n * (if n % 2 = 0 then 1 / ((n : ℝ) + 1) else 1 / ((n : ℝ) + 1) ^ 2) =
        (∑ k ∈ Finset.range m, (1 : ℝ) / (2 * (k : ℝ) + 1)) -
        (∑ k ∈ Finset.range m, (1 : ℝ) / (2 * (k : ℝ) + 2) ^ 2) := by
      intro m
      induction m with
      | zero => simp
      | succ m ih =>
        have hEq : 2 * (m + 1) = 2 * m + 1 + 1 := by omega
        rw [hEq, Finset.sum_range_succ, Finset.sum_range_succ, ih,
          Finset.sum_range_succ, Finset.sum_range_succ]
        have hEv : (2 * m) % 2 = 0 := by omega
        have hOd : (2 * m + 1) % 2 ≠ 0 := by omega
        have hPow1 : (-1 : ℝ) ^ (2 * m) = 1 := by rw [pow_mul]; norm_num
        have hPow2 : (-1 : ℝ) ^ (2 * m + 1) = -1 := by rw [pow_succ, hPow1]; norm_num
        simp only [hEv, hOd, ↓reduceIte, hPow1, hPow2, Nat.cast_add, Nat.cast_mul, Nat.cast_ofNat, Nat.cast_one]
        ring
    simp_rw [hSplit] at hEvenPart
    have hOddConv := hOddSummable.hasSum.tendsto_sum_nat
    have hEvenConv := hEvenPart.add hOddConv
    simp only [sub_add_cancel] at hEvenConv
    have hEvenSummable : Summable (fun k : ℕ => (1 : ℝ) / (2 * (k : ℝ) + 1)) := by
      refine summable_of_sum_range_le (c := L + ∑' k : ℕ, (1 : ℝ) / (2 * (k : ℝ) + 2) ^ 2)
        (fun _ => by positivity) (fun m => ?_)
      exact ge_of_tendsto hEvenConv (eventually_atTop.mpr ⟨m, fun k hk =>
        Finset.sum_le_sum_of_subset_of_nonneg (Finset.range_mono hk) (fun _ _ _ => by positivity)⟩)
    have hHarm : Summable (fun k : ℕ => (1 : ℝ) / ((k : ℝ) + 1)) := by
      refine Summable.of_nonneg_of_le (fun k => by positivity) (fun k => ?_) (hEvenSummable.mul_left 2)
      have h1 : (2 : ℝ) * (1 / (2 * (k : ℝ) + 1)) = 2 / (2 * (k : ℝ) + 1) := by ring
      rw [h1, div_le_div_iff₀ (by positivity) (by positivity)]
      linarith [Nat.cast_nonneg (α := ℝ) k]
    exact terms_to_zero_o1_verdict.2 hHarm

theorem alt_no_mono_o2_o4_verdicts :
    (∃ L : ℝ, Tendsto (fun n => ∑ k ∈ Finset.range n, (-1 : ℝ) ^ k * (1 / ((k : ℝ) + 1))) atTop (nhds L)) ∧
    Summable (fun k : ℕ => (-1 : ℝ) ^ k * (1 / ((k : ℝ) + 1) ^ 2)) := by
  refine ⟨leibniz_s1_s2_s3_s4_s5 (fun k => 1 / ((k : ℝ) + 1)) ?_ tendsto_one_div_add_atTop_nhds_zero_nat, ?_⟩
  · intro a b hab
    exact one_div_le_one_div_of_le (by positivity) (by exact_mod_cast Nat.add_le_add_right hab 1)
  · exact leibniz_o4_sufficient (fun k => 1 / ((k : ℝ) + 1) ^ 2) summable_one_div_succ_sq (fun _ => by positivity)

/-! ### 7. `reason.assumption.ratio_test_hypotheses` & 8. `reason.counterexample.ratio_one` & 9. `reason.proof.ratio_geometric_bound` -/

theorem ratio_o4_o5_irrelevant :
    Summable (fun n : ℕ => (-1 / 2 : ℝ) ^ n) :=
  Summable.of_norm (by
    have hEq : (fun n : ℕ => ‖(-1 / 2 : ℝ) ^ n‖) = fun n : ℕ => (1 / 2 : ℝ) ^ n := by
      ext n; rw [norm_pow, Real.norm_eq_abs, abs_div, abs_neg, abs_one, abs_of_pos (by norm_num : (0 : ℝ) < 2)]
    rw [hEq]
    exact terms_to_zero_o2_verdict.2)

theorem ratio_geom_s1_s2_s3_s4_s5 (a : ℕ → ℝ) (q : ℝ) (N : ℕ)
    (hq0 : 0 ≤ q) (hq1 : q < 1)
    (hRatio : ∀ n ≥ N, |a (n + 1)| ≤ q * |a n|) :
    Summable a := by
  have hBound : ∀ k : ℕ, |a (N + k)| ≤ |a N| * q ^ k := by
    intro k
    induction k with
    | zero => simp
    | succ k ih =>
      have hEq : N + (k + 1) = (N + k) + 1 := by omega
      rw [hEq, pow_succ]
      calc |a ((N + k) + 1)| ≤ q * |a (N + k)| := hRatio (N + k) (by omega)
        _ ≤ q * (|a N| * q ^ k) := mul_le_mul_of_nonneg_left ih hq0
        _ = |a N| * (q ^ k * q) := by ring
  have hShift : Summable (fun k => a (N + k)) := by
    apply Summable.of_norm
    refine Summable.of_nonneg_of_le (fun _ => norm_nonneg _) (fun k => ?_)
      ((summable_geometric_of_lt_one hq0 hq1).mul_left |a N|)
    simpa [Real.norm_eq_abs] using hBound k
  exact (summable_nat_add_iff N).mp (by simpa [Nat.add_comm] using hShift)

theorem ratio_one_o1_verdict :
    Tendsto (fun n : ℕ => ((1 : ℝ) / ((n : ℝ) + 2)) / ((1 : ℝ) / ((n : ℝ) + 1))) atTop (nhds 1) ∧
    ¬ Summable (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) := by
  refine ⟨?_, terms_to_zero_o1_verdict.2⟩
  have hEq : (fun n : ℕ => ((1 : ℝ) / ((n : ℝ) + 2)) / ((1 : ℝ) / ((n : ℝ) + 1))) =
      fun n : ℕ => 1 - 1 / ((n : ℝ) + 2) := by
    ext n
    have h1 : (n : ℝ) + 1 ≠ 0 := by positivity
    have h2 : (n : ℝ) + 2 ≠ 0 := by positivity
    field_simp; ring
  rw [hEq]
  have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 2)) atTop (nhds 0) := by
    have hshift := (tendsto_one_div_add_atTop_nhds_zero_nat (𝕜 := ℝ)).comp (tendsto_add_atTop_nat 1)
    have hEq' : (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 2)) =
        ((fun m : ℕ => (1 : ℝ) / ((m : ℝ) + 1)) ∘ fun n => n + 1) := by
      ext n; simp only [Function.comp_apply, Nat.cast_add, Nat.cast_one]; ring_nf
    rw [hEq']; exact hshift
  simpa using (tendsto_const_nhds (x := (1 : ℝ))).sub h0

theorem ratio_one_o2_verdict :
    Tendsto (fun n : ℕ => ((1 : ℝ) / ((n : ℝ) + 2) ^ 2) / ((1 : ℝ) / ((n : ℝ) + 1) ^ 2)) atTop (nhds 1) ∧
    Summable (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1) ^ 2) := by
  refine ⟨?_, ?_⟩
  · have hEq : (fun n : ℕ => ((1 : ℝ) / ((n : ℝ) + 2) ^ 2) / ((1 : ℝ) / ((n : ℝ) + 1) ^ 2)) =
        fun n : ℕ => (((1 : ℝ) / ((n : ℝ) + 2)) / ((1 : ℝ) / ((n : ℝ) + 1))) ^ 2 := by
      ext n; field_simp
    rw [hEq]
    simpa using ratio_one_o1_verdict.1.pow 2
  · exact summable_one_div_succ_sq

theorem ratio_one_o3_verdict :
    (∀ n : ℕ, ((2 : ℝ) ^ (n + 1)) / ((2 : ℝ) ^ n) = 2) ∧ ¬ Summable (fun n : ℕ => (2 : ℝ) ^ n) := by
  refine ⟨fun n => by rw [pow_succ]; field_simp, fun hSum => ?_⟩
  have h0 := hSum.tendsto_atTop_zero
  have hge : ∀ n : ℕ, (1 : ℝ) ≤ (2 : ℝ) ^ n := fun n => one_le_pow₀ (by norm_num)
  have h1 : (1 : ℝ) ≤ 0 := ge_of_tendsto' h0 hge
  linarith

theorem ratio_one_o4_verdict :
    (∀ n : ℕ, ((1 / 2 : ℝ) ^ (n + 1)) / ((1 / 2 : ℝ) ^ n) = 1 / 2) ∧
    Summable (fun n : ℕ => (1 / 2 : ℝ) ^ n) :=
  ⟨fun n => by rw [pow_succ]; field_simp, terms_to_zero_o2_verdict.2⟩

/-! ### 10. `reason.assumption.absolute_convergence` & 11. `reason.counterexample.riemann_rearrangement` & 12. `reason.proof.absolute_cauchy` -/

theorem abs_conv_rearrange_sound (a : ℕ → ℝ) (e : ℕ ≃ ℕ)
    (hAbs : Summable (fun n => |a n|)) :
    ∑' n, a (e n) = ∑' n, a n := by
  have hSum : Summable a := Summable.of_norm (by simpa [Real.norm_eq_abs] using hAbs)
  exact e.tsum_eq a

theorem abs_cauchy_s1_s2_s3_s4_s5 (a : ℕ → ℝ)
    (hAbs : Summable (fun n => |a n|)) :
    Summable a :=
  Summable.of_norm (by simpa [Real.norm_eq_abs] using hAbs)

theorem riemann_rearr_o2_o4_verdicts (e : ℕ ≃ ℕ) :
    (∑' n : ℕ, (1 / 2 : ℝ) ^ (e n) = ∑' n : ℕ, (1 / 2 : ℝ) ^ n) ∧
    (∑' n : ℕ, (1 : ℝ) / ((e n : ℝ) + 1) ^ 2 = ∑' n : ℕ, (1 : ℝ) / ((n : ℝ) + 1) ^ 2) :=
  ⟨e.tsum_eq (fun n : ℕ => (1 / 2 : ℝ) ^ n),
   e.tsum_eq (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1) ^ 2)⟩

/-! ### 13. `reason.assumption.integral_test_hypotheses` & 14. `reason.counterexample.integral_without_monotone` & 15. `reason.proof.integral_squeeze` -/

theorem integral_o5_irrelevant :
    Continuous (fun x : ℝ => |x - 2| + 1) ∧ ∀ x : ℝ, 0 < |x - 2| + 1 :=
  ⟨(continuous_abs.comp (continuous_id.sub continuous_const)).add continuous_const,
   fun x => by linarith [abs_nonneg (x - 2)]⟩

theorem integral_squeeze_s1_s2_s3_s4_s5 (f : ℕ → ℝ) (I : ℕ → ℝ)
    (hSqueeze : ∀ k : ℕ, f (k + 1) ≤ I k ∧ I k ≤ f k) (m : ℕ) :
    (∑ k ∈ Finset.range m, f (k + 1)) ≤ (∑ k ∈ Finset.range m, I k) ∧
    (∑ k ∈ Finset.range m, I k) ≤ (∑ k ∈ Finset.range m, f k) :=
  ⟨Finset.sum_le_sum fun k _ => (hSqueeze k).1,
   Finset.sum_le_sum fun k _ => (hSqueeze k).2⟩

theorem integral_no_mono_o1_model :
    Summable (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1) ^ 2) ∧
    ¬ Summable (fun _ : ℕ => (1 : ℝ)) :=
  ⟨ratio_one_o2_verdict.2, terms_to_zero_o3_verdict.2⟩

/-! ### 16. `reason.assumption.taylor_remainder_hypotheses` & 17. `reason.counterexample.flat_function` & 18. `reason.proof.lagrange_remainder` -/

theorem taylor_o3_o4_suff_irrel :
    ContDiffOn ℝ 2 (fun x : ℝ => x ^ 3) (Icc (0 : ℝ) 1) :=
  (contDiff_id.pow 3).contDiffOn

theorem taylor_lagrange_s1_s2_s3_s4_s5 (f : ℝ → ℝ) (a x : ℝ) (n : ℕ)
    (hax : a < x)
    (hf : ContDiffOn ℝ n f (Icc a x))
    (hf' : DifferentiableOn ℝ (iteratedDerivWithin n f (Icc a x)) (Ioo a x)) :
    ∃ c ∈ Ioo a x, f x - taylorWithinEval f n (Icc a x) a x =
      iteratedDerivWithin (n + 1) f (Icc a x) c * (x - a) ^ (n + 1) / (n + 1).factorial :=
  taylor_mean_remainder_lagrange hax hf hf'

theorem flat_func_o3_o4_verdicts :
    (¬ ContinuousAt (fun x : ℝ => (1 : ℝ) / (1 - x)) 1) ∧
    (∀ x : ℝ, Real.exp x = ∑' n : ℕ, x ^ n / (n.factorial : ℝ)) := by
  refine ⟨?_, fun x => by rw [Real.exp_eq_exp_ℝ, NormedSpace.exp_eq_tsum_div]⟩
  intro hC
  let seq : ℕ → ℝ := fun n => 1 - 1 / ((n : ℝ) + 1)
  have hSeq : Tendsto seq atTop (nhds 1) := by
    have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) atTop (nhds 0) :=
      tendsto_one_div_add_atTop_nhds_zero_nat
    simpa [seq] using (tendsto_const_nhds (x := (1 : ℝ))).sub h0
  have hVal := hC.tendsto.comp hSeq
  have hEq : ((fun x : ℝ => (1 : ℝ) / (1 - x)) ∘ seq) = fun n : ℕ => (n : ℝ) + 1 := by
    ext n
    dsimp [seq]
    have hpos : (0 : ℝ) < (n : ℝ) + 1 := by positivity
    field_simp
    ring
  rw [hEq] at hVal
  have hBdd := Metric.tendsto_atTop.mp hVal 1 zero_lt_one
  rcases hBdd with ⟨N, hN⟩
  let k : ℕ := max N (Nat.ceil (|((1 : ℝ) / (1 - 1))| + 2))
  have hk := hN k (le_max_left _ _)
  rw [Real.dist_eq] at hk
  have hle : ((k : ℝ) + 1) - (1 : ℝ) / (1 - 1) ≤ |((k : ℝ) + 1) - (1 : ℝ) / (1 - 1)| := le_abs_self _
  have hceil : |((1 : ℝ) / (1 - 1))| + 2 ≤ (k : ℝ) :=
    (Nat.le_ceil _).trans (Nat.cast_le.mpr (le_max_right N _))
  have hLle : (1 : ℝ) / (1 - 1) ≤ |((1 : ℝ) / (1 - 1))| := le_abs_self _
  linarith

end MathuaFormal.Reasoning.Calc2
