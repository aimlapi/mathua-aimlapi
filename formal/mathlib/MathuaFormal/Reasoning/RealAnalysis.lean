/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 1 formal verification of all 18 Real Analysis Reasoning Lab exercises
(`internal/reasoning/catalogue_real_analysis.go`).
-/
import Mathlib.Topology.Instances.Real.Lemmas
import Mathlib.Topology.MetricSpace.Sequences
import Mathlib.Topology.UniformSpace.UniformConvergence
import Mathlib.NumberTheory.Real.Irrational
import Mathlib.Analysis.Real.Cardinality
import Mathlib.Data.Rat.Floor
import Mathlib.Analysis.SpecificLimits.Basic

open Filter Set Topology
open scoped Cardinal

namespace MathuaFormal.Reasoning.RealAnalysis

/-! ### 1. `reason.assumption.supremum` -/

theorem supremum_sound (S : Set ℝ) (s : ℝ)
    (hUB : s ∈ upperBounds S)
    (hApprox : ∀ y < s, ∃ x ∈ S, y < x) :
    IsLUB S s := by
  refine ⟨hUB, ?_⟩
  intro b hb
  by_contra hlt
  push_neg at hlt
  rcases hApprox b hlt with ⟨x, hxS, hbx⟩
  exact not_lt_of_ge (hb hxS) hbx

theorem supremum_o1_necessary :
    ∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧
      (∀ y < s, ∃ x ∈ S, y < x) ∧ ¬ IsLUB S s := by
  refine ⟨{0, 2}, 1, ⟨0, by simp⟩, ?_, ?_⟩
  · intro y hy
    exact ⟨2, by simp, by linarith⟩
  · intro h
    have h2 : (2 : ℝ) ≤ 1 := h.1 (by simp)
    linarith

theorem supremum_o2_necessary :
    ∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧
      s ∈ upperBounds S ∧ ¬ IsLUB S s := by
  refine ⟨{0}, 1, ⟨0, by simp⟩, ?_, ?_⟩
  · intro x hx
    simp only [mem_singleton_iff] at hx
    linarith
  · intro h
    have h0 : (0 : ℝ) ∈ upperBounds ({0} : Set ℝ) := by
      intro x hx; simp only [mem_singleton_iff] at hx; linarith
    have hle : (1 : ℝ) ≤ 0 := h.2 h0
    linarith

theorem supremum_o3_sufficient (S : Set ℝ) (s : ℝ) (h : IsGreatest S s) :
    IsLUB S s :=
  h.isLUB

theorem supremum_o3_unnecessary :
    ∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧ IsLUB S s ∧ ¬ IsGreatest S s := by
  refine ⟨Ioo 0 1, 1, ⟨1 / 2, by norm_num⟩, isLUB_Ioo (by norm_num), ?_⟩
  intro h
  have : (1 : ℝ) < 1 := h.1.2
  linarith

theorem supremum_o4_irrelevant :
    (∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧ IsLUB S s ∧ s ∉ S) ∧
    (∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧ s ∈ S ∧ ¬ IsLUB S s) := by
  refine ⟨⟨Ioo 0 1, 1, ⟨1 / 2, by norm_num⟩, isLUB_Ioo (by norm_num), by simp⟩,
    ⟨{0, 2}, 0, ⟨0, by simp⟩, by simp, ?_⟩⟩
  intro h
  have h2 : (2 : ℝ) ≤ 0 := h.1 (by simp)
  linarith

theorem supremum_o5_irrelevant :
    (∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧ IsLUB S s ∧ ¬ S.Finite) ∧
    (∃ (S : Set ℝ) (s : ℝ), S.Nonempty ∧ S.Finite ∧ ¬ IsLUB S s) := by
  refine ⟨⟨Ioo 0 1, 1, ⟨1 / 2, by norm_num⟩, isLUB_Ioo (by norm_num), ?_⟩,
    ⟨{0, 2}, 0, ⟨0, by simp⟩, Set.toFinite _, ?_⟩⟩
  · exact Set.Infinite.not_finite (Set.Ioo_infinite (by norm_num))
  · intro h
    have h2 : (2 : ℝ) ≤ 0 := h.1 (by simp)
    linarith

/-! ### 2. `reason.counterexample.rational_supremum` -/

def RationalSupHyp (S : Set ℚ) : Prop := S.Nonempty ∧ BddAbove S
def RationalSupConcl (S : Set ℚ) : Prop := ∃ s : ℚ, IsLUB S s

theorem rational_supremum_o1_verdict :
    RationalSupHyp {q : ℚ | q ^ 2 < 2} ∧ ¬ RationalSupConcl {q : ℚ | q ^ 2 < 2} := by
  refine ⟨⟨⟨0, by norm_num⟩, ⟨2, ?_⟩⟩, ?_⟩
  · intro q hq
    have hq' : q ^ 2 < 2 := hq
    nlinarith
  · rintro ⟨s, hs⟩
    have hs_pos : 0 < s := by
      have h1 : (1 : ℚ) ≤ s := hs.1 (by norm_num)
      linarith
    have hne : s ^ 2 ≠ 2 := by
      intro hsq
      have hreal : ((s : ℝ)) ^ 2 = 2 := by exact_mod_cast hsq
      have hsr : (s : ℝ) = Real.sqrt 2 := by
        rw [← Real.sqrt_sq (by exact_mod_cast hs_pos.le : (0 : ℝ) ≤ s), hreal]
      exact irrational_sqrt_two ⟨s, hsr⟩
    rcases lt_or_gt_of_ne hne with hlt | hgt
    · let r : ℚ := (3 * s + 4) / (2 * s + 3)
      have hden : 0 < 2 * s + 3 := by linarith
      have hr_gt : s < r := by
        dsimp [r]
        rw [lt_div_iff₀ hden]
        nlinarith
      have hr_sq : r ^ 2 < 2 := by
        dsimp [r]
        rw [div_pow, div_lt_iff₀ (sq_pos_of_pos hden)]
        nlinarith
      exact not_lt_of_ge (hs.1 hr_sq) hr_gt
    · let r : ℚ := (s + 2 / s) / 2
      have hr_lt : r < s := by
        dsimp [r]
        have : 2 / s < s := by rw [div_lt_iff₀ hs_pos]; linarith
        linarith
      have hr_pos : 0 < r := by
        dsimp [r]
        positivity
      have hr_sq : 2 < r ^ 2 := by
        dsimp [r]
        have h1 : (s ^ 2 - 2) ^ 2 > 0 := sq_pos_of_ne_zero (sub_ne_zero.mpr hgt.ne')
        have h2 : ((s + 2 / s) / 2) ^ 2 - 2 = (s ^ 2 - 2) ^ 2 / (4 * s ^ 2) := by
          field_simp
          ring
        have h3 : (0 : ℚ) < (s ^ 2 - 2) ^ 2 / (4 * s ^ 2) := by positivity
        linarith
      have hr_ub : r ∈ upperBounds {q : ℚ | q ^ 2 < 2} := by
        intro q hq
        have hq' : q ^ 2 < 2 := hq
        by_contra hql
        push_neg at hql
        have : r ^ 2 < q ^ 2 := by nlinarith
        linarith
      exact not_lt_of_ge (hs.2 hr_ub) hr_lt

theorem rational_supremum_o2_verdict :
    RationalSupHyp {q : ℚ | q < 1} ∧ RationalSupConcl {q : ℚ | q < 1} := by
  refine ⟨⟨⟨0, by norm_num⟩, ⟨1, fun q hq => le_of_lt hq⟩⟩, ⟨1, ?_⟩⟩
  refine ⟨fun q hq => le_of_lt hq, ?_⟩
  intro b hb
  by_contra hlt
  push_neg at hlt
  have hmid : (b + 1) / 2 < 1 := by linarith
  have hle : (b + 1) / 2 ≤ b := hb hmid
  linarith

theorem rational_supremum_o3_verdict :
    ¬ RationalSupHyp (Set.range ((↑) : ℤ → ℚ)) ∧
    ¬ RationalSupConcl (Set.range ((↑) : ℤ → ℚ)) := by
  have hNotBdd : ¬ BddAbove (Set.range ((↑) : ℤ → ℚ)) := by
    rintro ⟨b, hb⟩
    have hle : ((⌈b⌉ + 1 : ℤ) : ℚ) ≤ b := hb ⟨⌈b⌉ + 1, rfl⟩
    have hceil : b ≤ (⌈b⌉ : ℚ) := Int.le_ceil b
    push_cast at hle
    linarith
  exact ⟨fun h => hNotBdd h.2, fun ⟨s, hs⟩ => hNotBdd ⟨s, hs.1⟩⟩

theorem rational_supremum_o4_verdict :
    RationalSupHyp ({0, 3} : Set ℚ) ∧ RationalSupConcl ({0, 3} : Set ℚ) := by
  have hLUB : IsLUB ({0, 3} : Set ℚ) 3 := by
    refine ⟨?_, ?_⟩
    · intro q hq
      rcases hq with rfl | rfl <;> norm_num
    · intro b hb
      exact hb (by simp)
  exact ⟨⟨⟨0, by simp⟩, ⟨3, hLUB.1⟩⟩, ⟨3, hLUB⟩⟩

/-! ### 3. `reason.proof.supremum_approximation` -/

theorem supremum_approx_s1 (S : Set ℝ) (s : ℝ) (hLUB : IsLUB S s) :
    s ∈ upperBounds S :=
  hLUB.1

theorem supremum_approx_s2_s3 (S : Set ℝ) (s ε : ℝ)
    (hNo : ¬ ∃ x ∈ S, s - ε < x) :
    s - ε ∈ upperBounds S := by
  intro x hx
  by_contra hlt
  push_neg at hlt
  exact hNo ⟨x, hx, hlt⟩

theorem supremum_approx_s4 (S : Set ℝ) (s ε : ℝ)
    (hLUB : IsLUB S s) (hε : 0 < ε) (hUB : s - ε ∈ upperBounds S) :
    False := by
  have hle : s ≤ s - ε := hLUB.2 hUB
  linarith

theorem supremum_approx_s5 (S : Set ℝ) (s ε : ℝ)
    (hLUB : IsLUB S s) (hε : 0 < ε) :
    ∃ x ∈ S, s - ε < x := by
  have _ := supremum_approx_s1 S s hLUB
  by_contra hNo
  exact supremum_approx_s4 S s ε hLUB hε (supremum_approx_s2_s3 S s ε hNo)

/-! ### 4. `reason.assumption.monotone_convergence` -/

private theorem neg_one_pow_not_convergent :
    ¬ ∃ L : ℝ, Tendsto (fun n : ℕ => (-1 : ℝ) ^ n) atTop (nhds L) := by
  rintro ⟨L, hL⟩
  have hEven : Tendsto (fun k : ℕ => (-1 : ℝ) ^ (2 * k)) atTop (nhds L) :=
    hL.comp (tendsto_atTop_atTop_of_monotone (fun _ _ h => by omega) (fun b => ⟨b, by omega⟩))
  have hOdd : Tendsto (fun k : ℕ => (-1 : ℝ) ^ (2 * k + 1)) atTop (nhds L) :=
    hL.comp (tendsto_atTop_atTop_of_monotone (fun _ _ h => by omega) (fun b => ⟨b, by omega⟩))
  have h1 : (fun k : ℕ => (-1 : ℝ) ^ (2 * k)) = fun _ => (1 : ℝ) := by
    ext k; simp [pow_mul]
  have h2 : (fun k : ℕ => (-1 : ℝ) ^ (2 * k + 1)) = fun _ => (-1 : ℝ) := by
    ext k; simp [pow_succ, pow_mul]
  rw [h1] at hEven
  rw [h2] at hOdd
  have hL1 : L = 1 := tendsto_nhds_unique hEven tendsto_const_nhds
  have hLm1 : L = -1 := tendsto_nhds_unique hOdd tendsto_const_nhds
  linarith

private theorem nat_cast_not_convergent :
    ¬ ∃ L : ℝ, Tendsto (fun n : ℕ => (n : ℝ)) atTop (nhds L) := by
  rintro ⟨L, hL⟩
  rw [Metric.tendsto_atTop] at hL
  rcases hL 1 zero_lt_one with ⟨N, hN⟩
  let m : ℕ := max N (Nat.ceil (|L| + 2))
  have hmN : N ≤ m := le_max_left _ _
  have hmL : |L| + 2 ≤ (m : ℝ) := (Nat.le_ceil _).trans (by exact_mod_cast le_max_right N _)
  have hdist := hN m hmN
  rw [Real.dist_eq] at hdist
  have hle : (m : ℝ) - L ≤ |(m : ℝ) - L| := le_abs_self _
  have hLle : L ≤ |L| := le_abs_self _
  linarith

theorem monotone_conv_sound (a : ℕ → ℝ) (hMono : Monotone a) (hBdd : BddAbove (range a)) :
    ∃ L : ℝ, Tendsto a atTop (nhds L) :=
  ⟨⨆ n, a n, tendsto_atTop_ciSup hMono hBdd⟩

theorem monotone_conv_o1_necessary :
    ∃ a : ℕ → ℝ, BddAbove (range a) ∧ ¬ ∃ L : ℝ, Tendsto a atTop (nhds L) := by
  refine ⟨fun n => (-1 : ℝ) ^ n, ⟨1, ?_⟩, neg_one_pow_not_convergent⟩
  rintro _ ⟨n, rfl⟩
  rcases Nat.even_or_odd n with ⟨k, rfl⟩ | ⟨k, rfl⟩
  · simp [← two_mul, pow_mul]
  · simp [pow_succ, pow_mul]

theorem monotone_conv_o2_necessary :
    ∃ a : ℕ → ℝ, Monotone a ∧ ¬ ∃ L : ℝ, Tendsto a atTop (nhds L) :=
  ⟨fun n => (n : ℝ), fun _ _ h => Nat.cast_le.mpr h, nat_cast_not_convergent⟩

theorem monotone_conv_o3_irrelevant :
    (∃ a : ℕ → ℝ, (∀ n, Irrational (a n)) ∧ ∃ L, Tendsto a atTop (nhds L)) ∧
    (∃ a : ℕ → ℝ, (∀ n, ∃ q : ℚ, a n = q) ∧ ¬ ∃ L, Tendsto a atTop (nhds L)) :=
  ⟨⟨fun _ => Real.sqrt 2, fun _ => irrational_sqrt_two, ⟨Real.sqrt 2, tendsto_const_nhds⟩⟩,
   ⟨fun n => (n : ℝ), fun n => ⟨n, by simp⟩, nat_cast_not_convergent⟩⟩

theorem monotone_conv_o4_irrelevant :
    (∃ a : ℕ → ℝ, (∀ n, a n < 0) ∧ ∃ L, Tendsto a atTop (nhds L)) ∧
    (∃ a : ℕ → ℝ, (∀ n, 0 < a n) ∧ ¬ ∃ L, Tendsto a atTop (nhds L)) := by
  refine ⟨⟨fun _ => -1, fun _ => by norm_num, ⟨-1, tendsto_const_nhds⟩⟩,
    ⟨fun n => (n + 1 : ℝ), fun n => by positivity, ?_⟩⟩
  rintro ⟨L, hL⟩
  have hNat : Tendsto (fun n : ℕ => (n : ℝ)) atTop (nhds (L - 1)) := by
    have hsub := hL.sub (tendsto_const_nhds (x := (1 : ℝ)))
    simpa using hsub
  exact nat_cast_not_convergent ⟨L - 1, hNat⟩

theorem monotone_conv_o5_sufficient (a : ℕ → ℝ) (hStrict : StrictMono a)
    (hBdd : BddAbove (range a)) :
    ∃ L : ℝ, Tendsto a atTop (nhds L) :=
  monotone_conv_sound a hStrict.monotone hBdd

theorem monotone_conv_o5_unnecessary :
    ∃ a : ℕ → ℝ, Monotone a ∧ BddAbove (range a) ∧
      (∃ L, Tendsto a atTop (nhds L)) ∧ ¬ StrictMono a := by
  refine ⟨fun _ => (0 : ℝ), fun _ _ _ => le_rfl, ⟨0, by rintro _ ⟨_, rfl⟩; exact le_rfl⟩,
    ⟨0, tendsto_const_nhds⟩, ?_⟩
  intro h
  have : (0 : ℝ) < 0 := h (Nat.zero_lt_one)
  linarith

/-! ### 5. `reason.counterexample.bounded_divergent` -/

def BoundedSeq (a : ℕ → ℝ) : Prop := ∃ M : ℝ, ∀ n, |a n| ≤ M
def ConvergentSeq (a : ℕ → ℝ) : Prop := ∃ L : ℝ, Tendsto a atTop (nhds L)

theorem bounded_divergent_o1_verdict :
    BoundedSeq (fun n => (-1 : ℝ) ^ n) ∧ ¬ ConvergentSeq (fun n => (-1 : ℝ) ^ n) := by
  refine ⟨⟨1, fun n => ?_⟩, neg_one_pow_not_convergent⟩
  simp

theorem bounded_divergent_o2_verdict :
    BoundedSeq (fun n => (1 : ℝ) / (n + 1)) ∧ ConvergentSeq (fun n => (1 : ℝ) / (n + 1)) := by
  refine ⟨⟨1, fun n => ?_⟩, ⟨0, tendsto_one_div_add_atTop_nhds_zero_nat⟩⟩
  rw [abs_of_nonneg (by positivity)]
  have h1 : (1 : ℝ) ≤ (n : ℝ) + 1 := by linarith [Nat.cast_nonneg (α := ℝ) n]
  exact div_le_one_of_le₀ h1 (by positivity)

theorem bounded_divergent_o3_verdict :
    ¬ BoundedSeq (fun n => (n : ℝ)) ∧ ¬ ConvergentSeq (fun n => (n : ℝ)) := by
  refine ⟨?_, nat_cast_not_convergent⟩
  rintro ⟨M, hM⟩
  have h := hM (Nat.ceil (max M 0) + 1)
  rw [abs_of_nonneg (Nat.cast_nonneg _)] at h
  have hceil : max M 0 ≤ (Nat.ceil (max M 0) : ℝ) := Nat.le_ceil _
  push_cast at h
  linarith [le_max_left M 0]

theorem bounded_divergent_o4_verdict :
    BoundedSeq (fun _ => (0 : ℝ)) ∧ ConvergentSeq (fun _ => (0 : ℝ)) :=
  ⟨⟨0, fun _ => by simp⟩, ⟨0, tendsto_const_nhds⟩⟩

/-! ### 6. `reason.proof.monotone_supremum` -/

theorem monotone_sup_s1 (a : ℕ → ℝ) (hBdd : BddAbove (range a)) :
    IsLUB (range a) (⨆ n, a n) :=
  isLUB_ciSup hBdd

theorem monotone_sup_s2 (a : ℕ → ℝ) (L ε : ℝ)
    (hLUB : IsLUB (range a) L) (hε : 0 < ε) :
    ∃ N : ℕ, L - ε < a N := by
  rcases supremum_approx_s5 (range a) L ε hLUB hε with ⟨_, ⟨N, rfl⟩, hlt⟩
  exact ⟨N, hlt⟩

theorem monotone_sup_s3 (a : ℕ → ℝ) (L ε : ℝ) (N : ℕ)
    (hMono : Monotone a) (hN : L - ε < a N) :
    ∀ n, N ≤ n → L - ε < a n :=
  fun _ hn => lt_of_lt_of_le hN (hMono hn)

theorem monotone_sup_s4 (a : ℕ → ℝ) (L ε : ℝ) (n : ℕ)
    (hLUB : IsLUB (range a) L) (hLow : L - ε < a n) :
    |a n - L| < ε := by
  have hHigh : a n ≤ L := hLUB.1 ⟨n, rfl⟩
  rw [abs_lt]
  constructor <;> linarith

theorem monotone_sup_s5 (a : ℕ → ℝ) (hMono : Monotone a) (hBdd : BddAbove (range a)) :
    Tendsto a atTop (nhds (⨆ n, a n)) := by
  have hLUB := monotone_sup_s1 a hBdd
  rw [Metric.tendsto_atTop]
  intro ε hε
  rcases monotone_sup_s2 a (⨆ n, a n) ε hLUB hε with ⟨N, hN⟩
  refine ⟨N, fun n hn => ?_⟩
  rw [Real.dist_eq]
  exact monotone_sup_s4 a (⨆ n, a n) ε n hLUB (monotone_sup_s3 a (⨆ n, a n) ε N hMono hN n hn)

/-! ### 7. `reason.assumption.bolzano_weierstrass` -/

def HasConvSubseq {α : Type*} [TopologicalSpace α] (a : ℕ → α) : Prop :=
  ∃ (L : α) (φ : ℕ → ℕ), StrictMono φ ∧ Tendsto (a ∘ φ) atTop (nhds L)

private noncomputable def sqrtTwoApprox (n : ℕ) : ℚ :=
  (⌊(10 : ℝ) ^ n * Real.sqrt 2⌋ : ℚ) / (10 : ℚ) ^ n

private theorem sqrtTwoApprox_real_bound (n : ℕ) :
    |(sqrtTwoApprox n : ℝ) - Real.sqrt 2| ≤ 1 / (10 : ℝ) ^ n := by
  have hpow : (0 : ℝ) < (10 : ℝ) ^ n := by positivity
  have hfl : (⌊(10 : ℝ) ^ n * Real.sqrt 2⌋ : ℝ) ≤ (10 : ℝ) ^ n * Real.sqrt 2 :=
    Int.floor_le _
  have hlt : (10 : ℝ) ^ n * Real.sqrt 2 < (⌊(10 : ℝ) ^ n * Real.sqrt 2⌋ : ℝ) + 1 :=
    Int.lt_floor_add_one _
  have hcast : (sqrtTwoApprox n : ℝ) = (⌊(10 : ℝ) ^ n * Real.sqrt 2⌋ : ℝ) / (10 : ℝ) ^ n := by
    dsimp [sqrtTwoApprox]
    push_cast
    rfl
  rw [hcast, abs_le]
  constructor
  · rw [le_sub_iff_add_le, le_div_iff₀ hpow]
    have : (-(1 / (10 : ℝ) ^ n) + Real.sqrt 2) * (10 : ℝ) ^ n = -1 + (10 : ℝ) ^ n * Real.sqrt 2 := by
      field_simp
    linarith
  · rw [sub_le_iff_le_add, div_le_iff₀ hpow]
    have : (1 / (10 : ℝ) ^ n + Real.sqrt 2) * (10 : ℝ) ^ n = 1 + (10 : ℝ) ^ n * Real.sqrt 2 := by
      field_simp
    linarith

private theorem sqrtTwoApprox_tendsto_real :
    Tendsto (fun n => (sqrtTwoApprox n : ℝ)) atTop (nhds (Real.sqrt 2)) := by
  rw [Metric.tendsto_atTop]
  intro ε hε
  have h0 : Tendsto (fun n : ℕ => ((1 / 10 : ℝ) ^ n)) atTop (nhds 0) :=
    tendsto_pow_atTop_nhds_zero_of_lt_one (by norm_num) (by norm_num)
  rw [Metric.tendsto_atTop] at h0
  rcases h0 ε hε with ⟨N, hN⟩
  refine ⟨N, fun n hn => ?_⟩
  have hstep := hN n hn
  rw [Real.dist_eq, sub_zero, abs_of_nonneg (by positivity), one_div_pow] at hstep
  rw [Real.dist_eq]
  exact lt_of_le_of_lt (sqrtTwoApprox_real_bound n) hstep

private theorem sqrtTwoApprox_no_rat_subseq : ¬ HasConvSubseq sqrtTwoApprox := by
  rintro ⟨q, φ, hφ, hq⟩
  have hqReal : Tendsto (fun k => (sqrtTwoApprox (φ k) : ℝ)) atTop (nhds (q : ℝ)) := by
    rw [Metric.tendsto_atTop] at hq ⊢
    intro ε hε
    rcases hq ε hε with ⟨N, hN⟩
    refine ⟨N, fun k hk => ?_⟩
    have hstep := hN k hk
    simp only [Function.comp_apply, Rat.dist_eq] at hstep
    simpa [Real.dist_eq] using hstep
  have hsReal : Tendsto (fun k => (sqrtTwoApprox (φ k) : ℝ)) atTop (nhds (Real.sqrt 2)) :=
    sqrtTwoApprox_tendsto_real.comp hφ.tendsto_atTop
  have heq : (q : ℝ) = Real.sqrt 2 := tendsto_nhds_unique hqReal hsReal
  exact irrational_sqrt_two ⟨q, heq⟩

theorem bw_sound (a : ℕ → ℝ) (hBdd : BoundedSeq a) : HasConvSubseq a := by
  rcases hBdd with ⟨M, hM⟩
  have hMem : ∀ n, a n ∈ Icc (-M) M := fun n => abs_le.mp (hM n)
  rcases isCompact_Icc.tendsto_subseq hMem with ⟨L, _, φ, hφ, hL⟩
  exact ⟨L, φ, hφ, hL⟩

theorem bw_o1_necessary : ¬ HasConvSubseq (fun n : ℕ => (n : ℝ)) := by
  rintro ⟨L, φ, hφ, hL⟩
  rw [Metric.tendsto_atTop] at hL
  rcases hL 1 zero_lt_one with ⟨K, hK⟩
  let k : ℕ := max K (Nat.ceil (|L| + 2))
  have hkK : K ≤ k := le_max_left _ _
  have hφk : k ≤ φ k := hφ.id_le k
  have hkL : |L| + 2 ≤ (φ k : ℝ) := by
    have h1 : |L| + 2 ≤ (k : ℝ) := (Nat.le_ceil _).trans (by exact_mod_cast le_max_right K _)
    have h2 : (k : ℝ) ≤ (φ k : ℝ) := by exact_mod_cast hφk
    linarith
  have hdist := hK k hkK
  simp only [Function.comp_apply, Real.dist_eq] at hdist
  have hle : (φ k : ℝ) - L ≤ |(φ k : ℝ) - L| := le_abs_self _
  have hLle : L ≤ |L| := le_abs_self _
  linarith

theorem bw_o2_necessary :
    (∃ M : ℚ, ∀ n, |sqrtTwoApprox n| ≤ M) ∧ ¬ HasConvSubseq sqrtTwoApprox := by
  refine ⟨⟨3, fun n => ?_⟩, sqrtTwoApprox_no_rat_subseq⟩
  have hR : |(sqrtTwoApprox n : ℝ)| ≤ 3 := by
    have hb := sqrtTwoApprox_real_bound n
    have hpow : 1 / (10 : ℝ) ^ n ≤ 1 := by
      have h1 : (1 : ℝ) ≤ (10 : ℝ) ^ n := one_le_pow₀ (by norm_num)
      exact div_le_one_of_le₀ h1 (by positivity)
    have hs2 : Real.sqrt 2 ≤ 2 := by
      rw [Real.sqrt_le_left (by norm_num)]
      norm_num
    have hs0 : 0 ≤ Real.sqrt 2 := Real.sqrt_nonneg 2
    rw [abs_le] at hb ⊢
    constructor <;> linarith
  exact_mod_cast hR

theorem bw_o4_sufficient (a : ℕ → ℝ) (hConv : ConvergentSeq a) : HasConvSubseq a := by
  rcases hConv with ⟨L, hL⟩
  exact ⟨L, id, strictMono_id, hL⟩

theorem bw_o3_o4_not_necessary :
    ¬ Monotone (fun n => (-1 : ℝ) ^ n) ∧
    ¬ ConvergentSeq (fun n => (-1 : ℝ) ^ n) ∧
    HasConvSubseq (fun n => (-1 : ℝ) ^ n) := by
  refine ⟨?_, neg_one_pow_not_convergent, ⟨1, fun k => 2 * k, fun a b (h : a < b) => by dsimp only; omega, ?_⟩⟩
  · intro hMono
    have h01 : (-1 : ℝ) ^ 0 ≤ (-1 : ℝ) ^ 1 := hMono (Nat.zero_le 1)
    norm_num at h01
  · have hEq : ((fun n => (-1 : ℝ) ^ n) ∘ fun k => 2 * k) = fun _ => (1 : ℝ) := by
      ext k; simp [pow_mul]
    rw [hEq]
    exact tendsto_const_nhds

theorem bw_o5_not_necessary :
    (Set.range (fun _ : ℕ => (0 : ℝ))).Finite ∧ HasConvSubseq (fun _ : ℕ => (0 : ℝ)) :=
  ⟨Set.finite_range_const, ⟨0, id, strictMono_id, tendsto_const_nhds⟩⟩

/-! ### 8. `reason.counterexample.bw_limit_not_term` -/

def BWLimitTermConcl (a : ℕ → ℝ) : Prop :=
  ∃ (L : ℝ) (φ : ℕ → ℕ), StrictMono φ ∧ Tendsto (a ∘ φ) atTop (nhds L) ∧ ∃ m, a m = L

theorem bw_limit_not_term_o1_verdict :
    BoundedSeq (fun n : ℕ => (1 : ℝ) / (n + 1)) ∧
    ¬ BWLimitTermConcl (fun n : ℕ => (1 : ℝ) / (n + 1)) := by
  refine ⟨bounded_divergent_o2_verdict.1, ?_⟩
  rintro ⟨L, φ, hφ, hL, m, hm⟩
  have h0 : Tendsto ((fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 1)) ∘ φ) atTop (nhds 0) :=
    tendsto_one_div_add_atTop_nhds_zero_nat.comp hφ.tendsto_atTop
  have hEq : L = 0 := tendsto_nhds_unique hL h0
  rw [hEq] at hm
  have hpos : (0 : ℝ) < 1 / ((m : ℝ) + 1) := by positivity
  linarith

theorem bw_limit_not_term_o2_verdict :
    BoundedSeq (fun _ => (5 : ℝ)) ∧ BWLimitTermConcl (fun _ => (5 : ℝ)) :=
  ⟨⟨5, fun _ => by norm_num⟩, ⟨5, id, strictMono_id, tendsto_const_nhds, 0, rfl⟩⟩

theorem bw_limit_not_term_o3_verdict :
    ¬ BoundedSeq (fun n => (n : ℝ)) ∧ ¬ BWLimitTermConcl (fun n => (n : ℝ)) :=
  ⟨bounded_divergent_o3_verdict.1, fun ⟨L, φ, hφ, hL, _⟩ => bw_o1_necessary ⟨L, φ, hφ, hL⟩⟩

theorem bw_limit_not_term_o4_verdict :
    BoundedSeq (fun n => if n % 2 = 0 then (0 : ℝ) else 1) ∧
    BWLimitTermConcl (fun n => if n % 2 = 0 then (0 : ℝ) else 1) := by
  refine ⟨⟨1, fun n => ?_⟩, ⟨0, fun k => 2 * k, fun a b (h : a < b) => by dsimp only; omega, ?_, 0, by simp⟩⟩
  · dsimp only
    split_ifs <;> norm_num
  · have hEq : ((fun n => if n % 2 = 0 then (0 : ℝ) else 1) ∘ fun k => 2 * k) = fun _ => (0 : ℝ) := by
      ext k; simp
    rw [hEq]
    exact tendsto_const_nhds

/-! ### 9. `reason.proof.bw_bisection` -/

theorem bw_bisection_s1 (x : ℕ → ℝ) (hBdd : BoundedSeq x) :
    ∃ a b : ℝ, a ≤ b ∧ ∀ n, x n ∈ Icc a b := by
  rcases hBdd with ⟨M, hM⟩
  have hM0 : 0 ≤ M := le_trans (abs_nonneg (x 0)) (hM 0)
  exact ⟨-M, M, by linarith, fun n => abs_le.mp (hM n)⟩

theorem bw_bisection_s2 (x : ℕ → ℝ) (u v : ℝ)
    (hInf : {n : ℕ | x n ∈ Icc u v}.Infinite) :
    {n : ℕ | x n ∈ Icc u ((u + v) / 2)}.Infinite ∨
    {n : ℕ | x n ∈ Icc ((u + v) / 2) v}.Infinite := by
  have hSub : {n : ℕ | x n ∈ Icc u v} ⊆
      {n : ℕ | x n ∈ Icc u ((u + v) / 2)} ∪ {n : ℕ | x n ∈ Icc ((u + v) / 2) v} := by
    intro n hn
    rcases le_total (x n) ((u + v) / 2) with hle | hge
    · exact Or.inl ⟨hn.1, hle⟩
    · exact Or.inr ⟨hge, hn.2⟩
  exact Set.infinite_union.mp (hInf.mono hSub)

theorem bw_bisection_s3 (a b : ℝ) :
    Tendsto (fun k : ℕ => (b - a) / (2 : ℝ) ^ k) atTop (nhds 0) := by
  have h : (fun k : ℕ => (b - a) / (2 : ℝ) ^ k) = fun k => (b - a) * (1 / 2 : ℝ) ^ k := by
    ext k; rw [one_div_pow, div_eq_mul_inv, one_div]
  rw [h]
  simpa using (tendsto_pow_atTop_nhds_zero_of_lt_one (by norm_num : (0 : ℝ) ≤ 1 / 2)
    (by norm_num : (1 / 2 : ℝ) < 1)).const_mul (b - a)

theorem bw_bisection_s4 (l r : ℕ → ℝ)
    (hl : Monotone l) (hr : Antitone r) (hle : ∀ k, l k ≤ r k)
    (hDiff : Tendsto (fun k => r k - l k) atTop (nhds 0)) :
    ∃ L : ℝ, Tendsto l atTop (nhds L) ∧ Tendsto r atTop (nhds L) := by
  have hBdd : BddAbove (range l) := ⟨r 0, by rintro _ ⟨k, rfl⟩; exact (hle k).trans (hr (Nat.zero_le k))⟩
  let L := ⨆ k, l k
  have hL : Tendsto l atTop (nhds L) := tendsto_atTop_ciSup hl hBdd
  have hR : Tendsto r atTop (nhds L) := by
    have hsum := hDiff.add hL
    simpa [sub_add_cancel] using hsum
  exact ⟨L, hL, hR⟩

theorem bw_bisection_s5 (x l r : ℕ → ℝ) (φ : ℕ → ℕ) (L : ℝ)
    (hL : Tendsto l atTop (nhds L)) (hR : Tendsto r atTop (nhds L))
    (hTrap : ∀ k, x (φ k) ∈ Icc (l k) (r k)) :
    Tendsto (x ∘ φ) atTop (nhds L) :=
  tendsto_of_tendsto_of_tendsto_of_le_of_le hL hR (fun k => (hTrap k).1) (fun k => (hTrap k).2)

/-! ### 10. `reason.assumption.cauchy_complete` -/

theorem cauchy_complete_sound {X : Type*} [MetricSpace X] [CompleteSpace X]
    (a : ℕ → X) (hC : CauchySeq a) :
    ∃ L : X, Tendsto a atTop (nhds L) :=
  cauchySeq_tendsto_of_complete hC

theorem cauchy_complete_o1_necessary :
    ¬ ConvergentSeq (fun n => (-1 : ℝ) ^ n) :=
  neg_one_pow_not_convergent

private theorem sqrtTwoApprox_cauchy_rat : CauchySeq sqrtTwoApprox := by
  rw [Metric.cauchySeq_iff]
  intro ε hε
  have h0 : Tendsto (fun n : ℕ => (2 : ℝ) * (1 / 10 : ℝ) ^ n) atTop (nhds 0) := by
    simpa using (tendsto_pow_atTop_nhds_zero_of_lt_one (by norm_num : (0 : ℝ) ≤ 1 / 10)
      (by norm_num : (1 / 10 : ℝ) < 1)).const_mul 2
  rw [Metric.tendsto_atTop] at h0
  rcases h0 ε hε with ⟨N, hN⟩
  refine ⟨N, fun m hm n hn => ?_⟩
  have hstep := hN N le_rfl
  rw [Real.dist_eq, sub_zero, abs_of_nonneg (by positivity), one_div_pow] at hstep
  have h1 : |(sqrtTwoApprox m : ℝ) - Real.sqrt 2| ≤ 1 / (10 : ℝ) ^ N :=
    (sqrtTwoApprox_real_bound m).trans (by
      exact one_div_le_one_div_of_le (by positivity) (pow_le_pow_right₀ (by norm_num) hm))
  have h2 : |(sqrtTwoApprox n : ℝ) - Real.sqrt 2| ≤ 1 / (10 : ℝ) ^ N :=
    (sqrtTwoApprox_real_bound n).trans (by
      exact one_div_le_one_div_of_le (by positivity) (pow_le_pow_right₀ (by norm_num) hn))
  rw [Rat.dist_eq]
  have hR : |(sqrtTwoApprox m : ℝ) - (sqrtTwoApprox n : ℝ)| < ε := by
    calc |(sqrtTwoApprox m : ℝ) - (sqrtTwoApprox n : ℝ)|
        = |((sqrtTwoApprox m : ℝ) - Real.sqrt 2) - ((sqrtTwoApprox n : ℝ) - Real.sqrt 2)| := by ring_nf
      _ ≤ |(sqrtTwoApprox m : ℝ) - Real.sqrt 2| + |(sqrtTwoApprox n : ℝ) - Real.sqrt 2| := abs_sub _ _
      _ ≤ 1 / (10 : ℝ) ^ N + 1 / (10 : ℝ) ^ N := add_le_add h1 h2
      _ = 2 * (1 / (10 : ℝ) ^ N) := by ring
      _ < ε := hstep
  exact_mod_cast hR

theorem cauchy_complete_o2_necessary :
    CauchySeq sqrtTwoApprox ∧ ¬ ∃ q : ℚ, Tendsto sqrtTwoApprox atTop (nhds q) :=
  ⟨sqrtTwoApprox_cauchy_rat, fun ⟨q, hq⟩ => sqrtTwoApprox_no_rat_subseq ⟨q, id, strictMono_id, hq⟩⟩

theorem cauchy_complete_o3_irrelevant (a : ℕ → ℝ) (hC : CauchySeq a) :
    Bornology.IsBounded (range a) :=
  hC.isBounded_range

theorem cauchy_complete_o4_sufficient {X : Type*} [MetricSpace X] [CompactSpace X] :
    CompleteSpace X :=
  inferInstance

theorem cauchy_complete_o5_sufficient : CompleteSpace ℝ :=
  inferInstance

/-! ### 11. `reason.counterexample.rational_cauchy` -/

theorem rational_cauchy_o1_verdict :
    CauchySeq sqrtTwoApprox ∧ ¬ ∃ q : ℚ, Tendsto sqrtTwoApprox atTop (nhds q) :=
  cauchy_complete_o2_necessary

theorem rational_cauchy_o2_verdict :
    CauchySeq (fun _ : ℕ => (0 : ℚ)) ∧ ∃ q : ℚ, Tendsto (fun _ : ℕ => (0 : ℚ)) atTop (nhds q) :=
  ⟨cauchySeq_const 0, ⟨0, tendsto_const_nhds⟩⟩

theorem rational_cauchy_o3_verdict :
    CauchySeq (fun n : ℕ => (1 : ℚ) / (n + 1)) ∧
    ∃ q : ℚ, Tendsto (fun n : ℕ => (1 : ℚ) / (n + 1)) atTop (nhds q) := by
  have hT : Tendsto (fun n : ℕ => (1 : ℚ) / (n + 1)) atTop (nhds (0 : ℚ)) := by
    rw [Metric.tendsto_atTop]
    intro ε hε
    obtain ⟨N, hN⟩ := exists_nat_gt (1 / ε)
    refine ⟨N, fun n hn => ?_⟩
    rw [Rat.dist_eq]
    simp only [Rat.cast_zero, sub_zero, Rat.cast_div, Rat.cast_one, Rat.cast_add, Rat.cast_natCast]
    rw [abs_of_nonneg (by positivity)]
    have hpos : (0 : ℝ) < (n : ℝ) + 1 := by positivity
    rw [div_lt_iff₀ hpos]
    have hN1 : 1 / ε < (n : ℝ) + 1 := lt_of_lt_of_le hN (by exact_mod_cast le_trans hn (Nat.le_succ n))
    have hmul := (div_lt_iff₀ hε).mp hN1
    linarith
  exact ⟨hT.cauchySeq, ⟨0, hT⟩⟩

theorem rational_cauchy_o4_verdict :
    ¬ CauchySeq (fun n : ℕ => (-1 : ℚ) ^ n) ∧
    ¬ ∃ q : ℚ, Tendsto (fun n : ℕ => (-1 : ℚ) ^ n) atTop (nhds q) := by
  have hNotCauchy : ¬ CauchySeq (fun n : ℕ => (-1 : ℚ) ^ n) := by
    intro hC
    rw [Metric.cauchySeq_iff] at hC
    rcases hC 1 zero_lt_one with ⟨N, hN⟩
    have hstep := hN (2 * N) (by omega) (2 * N + 1) (by omega)
    rw [Rat.dist_eq] at hstep
    have h1 : (-1 : ℚ) ^ (2 * N) = 1 := by simp [pow_mul]
    have h2 : (-1 : ℚ) ^ (2 * N + 1) = -1 := by simp [pow_succ, pow_mul]
    rw [h1, h2] at hstep
    norm_num at hstep
  exact ⟨hNotCauchy, fun ⟨q, hq⟩ => hNotCauchy hq.cauchySeq⟩

/-! ### 12. `reason.proof.cauchy_converges` -/

theorem cauchy_conv_s1 (a : ℕ → ℝ) (hC : CauchySeq a) : BoundedSeq a := by
  rcases hC.isBounded_range.subset_closedBall 0 with ⟨M, hM⟩
  refine ⟨M, fun n => ?_⟩
  have hn := hM ⟨n, rfl⟩
  simpa [Metric.mem_closedBall, Real.dist_eq] using hn

theorem cauchy_conv_s2 (a : ℕ → ℝ) (hBdd : BoundedSeq a) : HasConvSubseq a :=
  bw_sound a hBdd

theorem cauchy_conv_s3 (a : ℕ → ℝ) (hC : CauchySeq a) (ε : ℝ) (hε : 0 < ε) :
    ∃ N : ℕ, ∀ m ≥ N, ∀ n ≥ N, |a m - a n| < ε / 2 := by
  rw [Metric.cauchySeq_iff] at hC
  rcases hC (ε / 2) (half_pos hε) with ⟨N, hN⟩
  exact ⟨N, fun m hm n hn => by simpa [Real.dist_eq] using hN m hm n hn⟩

theorem cauchy_conv_s4 (x y L ε : ℝ)
    (h1 : |x - y| < ε / 2) (h2 : |y - L| < ε / 2) :
    |x - L| < ε := by
  calc |x - L| = |(x - y) + (y - L)| := by ring_nf
    _ ≤ |x - y| + |y - L| := abs_add_le _ _
    _ < ε / 2 + ε / 2 := add_lt_add h1 h2
    _ = ε := add_halves ε

theorem cauchy_conv_s5 (a : ℕ → ℝ) (hC : CauchySeq a) : ConvergentSeq a := by
  rcases cauchy_conv_s2 a (cauchy_conv_s1 a hC) with ⟨L, φ, hφ, hL⟩
  refine ⟨L, ?_⟩
  rw [Metric.tendsto_atTop]
  intro ε hε
  rcases cauchy_conv_s3 a hC ε hε with ⟨N₁, hN₁⟩
  rw [Metric.tendsto_atTop] at hL
  rcases hL (ε / 2) (half_pos hε) with ⟨N₂, hN₂⟩
  let N := max N₁ N₂
  refine ⟨N, fun n hn => ?_⟩
  have hφN : N₁ ≤ φ N := (le_max_left N₁ N₂).trans (hφ.id_le N)
  have h1 : |a n - a (φ N)| < ε / 2 := hN₁ n ((le_max_left N₁ N₂).trans hn) (φ N) hφN
  have h2 : |a (φ N) - L| < ε / 2 := by
    simpa [Function.comp_apply, Real.dist_eq] using hN₂ N (le_max_right N₁ N₂)
  rw [Real.dist_eq]
  exact cauchy_conv_s4 (a n) (a (φ N)) L ε h1 h2

/-! ### 13–15. Uniform convergence (`uniform_limit`, `pointwise_limit`, `uniform_continuity_limit`) -/

theorem uniform_cont_s1_s2 (f : ℕ → ℝ → ℝ) (g : ℝ → ℝ)
    (hUnif : TendstoUniformly f g atTop) (ε : ℝ) (hε : 0 < ε) :
    ∃ N : ℕ, ∀ x : ℝ, |f N x - g x| < ε / 3 := by
  rw [Metric.tendstoUniformly_iff] at hUnif
  rcases (Filter.eventually_atTop.mp (hUnif (ε / 3) (by linarith))) with ⟨N, hN⟩
  refine ⟨N, fun x => ?_⟩
  have h := hN N le_rfl x
  rw [Real.dist_eq, abs_sub_comm] at h
  exact h

theorem uniform_cont_s3 (fN : ℝ → ℝ) (x₀ ε : ℝ)
    (hCont : Continuous fN) (hε : 0 < ε) :
    ∃ δ > 0, ∀ x, |x - x₀| < δ → |fN x - fN x₀| < ε / 3 := by
  rcases Metric.continuousAt_iff.mp hCont.continuousAt (ε / 3) (by linarith) with ⟨δ, hδ, h⟩
  exact ⟨δ, hδ, fun x hx => by simpa [Real.dist_eq] using h (by simpa [Real.dist_eq] using hx)⟩

theorem uniform_cont_s4 (gx gx₀ fNx fNx₀ ε : ℝ)
    (h1 : |fNx - gx| < ε / 3) (h2 : |fNx - fNx₀| < ε / 3) (h3 : |fNx₀ - gx₀| < ε / 3) :
    |gx - gx₀| < ε := by
  have h1' : |gx - fNx| < ε / 3 := by rwa [abs_sub_comm]
  calc |gx - gx₀| = |(gx - fNx) + (fNx - fNx₀) + (fNx₀ - gx₀)| := by ring_nf
    _ ≤ |(gx - fNx) + (fNx - fNx₀)| + |fNx₀ - gx₀| := abs_add_le _ _
    _ ≤ |gx - fNx| + |fNx - fNx₀| + |fNx₀ - gx₀| := by linarith [abs_add_le (gx - fNx) (fNx - fNx₀)]
    _ < ε / 3 + ε / 3 + ε / 3 := by linarith
    _ = ε := by ring

theorem uniform_cont_s5 (f : ℕ → ℝ → ℝ) (g : ℝ → ℝ)
    (hCont : ∀ n, Continuous (f n)) (hUnif : TendstoUniformly f g atTop) :
    Continuous g := by
  rw [continuous_iff_continuousAt]
  intro x₀
  rw [Metric.continuousAt_iff]
  intro ε hε
  rcases uniform_cont_s1_s2 f g hUnif ε hε with ⟨N, hN⟩
  rcases uniform_cont_s3 (f N) x₀ ε (hCont N) hε with ⟨δ, hδ, hδSpec⟩
  refine ⟨δ, hδ, fun x hx => ?_⟩
  rw [Real.dist_eq] at hx ⊢
  exact uniform_cont_s4 (g x) (g x₀) (f N x) (f N x₀) ε (hN x) (hδSpec x hx) (hN x₀)

private noncomputable def unitStep (x : Icc (0 : ℝ) 1) : ℝ :=
  if (x : ℝ) = 1 then 1 else 0

private theorem unitStep_not_continuous : ¬ Continuous unitStep := by
  intro hCont
  let seq : ℕ → Icc (0 : ℝ) 1 := fun n =>
    ⟨1 - 1 / ((n : ℝ) + 2), by
      constructor
      · have : (1 : ℝ) / ((n : ℝ) + 2) ≤ 1 :=
          div_le_one_of_le₀ (by linarith [Nat.cast_nonneg (α := ℝ) n]) (by positivity)
        linarith
      · have : (0 : ℝ) ≤ 1 / ((n : ℝ) + 2) := by positivity
        linarith⟩
  have hSeq : Tendsto seq atTop (nhds ⟨1, by norm_num⟩) := by
    rw [tendsto_subtype_rng]
    have h0 : Tendsto (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 2)) atTop (nhds 0) := by
      have hshift := (tendsto_one_div_add_atTop_nhds_zero_nat (𝕜 := ℝ)).comp (tendsto_add_atTop_nat 1)
      have hEq : (fun n : ℕ => (1 : ℝ) / ((n : ℝ) + 2)) =
          ((fun m : ℕ => (1 : ℝ) / ((m : ℝ) + 1)) ∘ fun n => n + 1) := by
        ext n; simp only [Function.comp_apply, Nat.cast_add, Nat.cast_one]; ring_nf
      rw [hEq]
      exact hshift
    simpa [seq] using (tendsto_const_nhds (x := (1 : ℝ))).sub h0
  have hVal := (hCont.tendsto ⟨1, by norm_num⟩).comp hSeq
  have hZero : (unitStep ∘ seq) = fun _ => (0 : ℝ) := by
    ext n
    simp only [Function.comp_apply, unitStep, seq, ite_eq_right_iff]
    intro hEq
    have hpos : (0 : ℝ) < 1 / ((n : ℝ) + 2) := by positivity
    linarith
  rw [hZero] at hVal
  have hEq : (0 : ℝ) = unitStep ⟨1, by norm_num⟩ := tendsto_nhds_unique tendsto_const_nhds hVal
  simp [unitStep] at hEq

theorem uniform_limit_sound (f : ℕ → ℝ → ℝ) (g : ℝ → ℝ)
    (hCont : ∀ n, Continuous (f n)) (hUnif : TendstoUniformly f g atTop) :
    Continuous g :=
  uniform_cont_s5 f g hCont hUnif

theorem uniform_limit_o1_necessary :
    ∃ (f : ℕ → Icc (0 : ℝ) 1 → ℝ) (g : Icc (0 : ℝ) 1 → ℝ),
      TendstoUniformly f g atTop ∧ ¬ Continuous g :=
  ⟨fun _ => unitStep, unitStep,
   fun _ hu => Eventually.of_forall fun _ _ => refl_mem_uniformity hu,
   unitStep_not_continuous⟩

private theorem pow_tendsto_unitStep (x : Icc (0 : ℝ) 1) :
    Tendsto (fun n : ℕ => (x : ℝ) ^ n) atTop (nhds (unitStep x)) := by
  by_cases hx : (x : ℝ) = 1
  · simp [unitStep, hx]
  · have hlt : (x : ℝ) < 1 := lt_of_le_of_ne x.2.2 hx
    simpa [unitStep, hx] using tendsto_pow_atTop_nhds_zero_of_lt_one x.2.1 hlt

theorem uniform_limit_o2_necessary :
    ∃ (f : ℕ → Icc (0 : ℝ) 1 → ℝ) (g : Icc (0 : ℝ) 1 → ℝ),
      (∀ n, Continuous (f n)) ∧
      (∀ x, Tendsto (fun n => f n x) atTop (nhds (g x))) ∧
      ¬ Continuous g :=
  ⟨fun n x => (x : ℝ) ^ n, unitStep,
   fun n => continuous_subtype_val.pow n,
   pow_tendsto_unitStep, unitStep_not_continuous⟩

theorem uniform_limit_o4_irrelevant :
    (Continuous (fun x : ℝ => x ^ 2) ∧ ¬ Monotone (fun x : ℝ => x ^ 2)) ∧
    (Monotone unitStep ∧ ¬ Continuous unitStep) := by
  refine ⟨⟨continuous_pow 2, ?_⟩, ⟨?_, unitStep_not_continuous⟩⟩
  · intro hM
    have hle : (-1 : ℝ) ^ 2 ≤ (0 : ℝ) ^ 2 := hM (by norm_num)
    norm_num at hle
  · intro x y hxy
    simp only [unitStep]
    by_cases hx : (x : ℝ) = 1
    · have hxy' : (x : ℝ) ≤ (y : ℝ) := hxy
      have hy : (y : ℝ) = 1 := le_antisymm y.2.2 (by linarith)
      simp [hx, hy]
    · by_cases hy : (y : ℝ) = 1 <;> simp [hx, hy]

theorem uniform_limit_o3_o4_o5_irrelevant :
    (¬ CompactSpace ℝ ∧ Continuous (fun x : ℝ => x) ∧
      ¬ Bornology.IsBounded (range (fun x : ℝ => x))) := by
  refine ⟨?_, continuous_id, ?_⟩
  · intro hC
    have hU : IsCompact (Set.univ : Set ℝ) := isCompact_univ
    have hB : Bornology.IsBounded (Set.univ : Set ℝ) := hU.isBounded
    rcases hB.subset_closedBall 0 with ⟨M, hM⟩
    have h := hM (mem_univ (|M| + 1))
    simp only [Metric.mem_closedBall, Real.dist_eq, sub_zero] at h
    have h1 : |M| + 1 ≤ |(|M| + 1)| := le_abs_self _
    have h2 : M ≤ |M| := le_abs_self _
    linarith
  · rintro hB
    rcases hB.subset_closedBall 0 with ⟨M, hM⟩
    have h := hM ⟨|M| + 1, rfl⟩
    simp only [Metric.mem_closedBall, Real.dist_eq, sub_zero] at h
    have h1 : |M| + 1 ≤ |(|M| + 1)| := le_abs_self _
    have h2 : M ≤ |M| := le_abs_self _
    linarith

def PointwiseContHyp (f : ℕ → Icc (0 : ℝ) 1 → ℝ) (g : Icc (0 : ℝ) 1 → ℝ) : Prop :=
  (∀ n, Continuous (f n)) ∧ ∀ x, Tendsto (fun n => f n x) atTop (nhds (g x))

theorem pointwise_limit_o1_verdict :
    PointwiseContHyp (fun n x => (x : ℝ) ^ n) unitStep ∧ ¬ Continuous unitStep :=
  ⟨⟨fun n => continuous_subtype_val.pow n, pow_tendsto_unitStep⟩, unitStep_not_continuous⟩

theorem pointwise_limit_o2_verdict :
    PointwiseContHyp (fun n x => (x : ℝ) / (n + 1)) (fun _ => 0) ∧
    Continuous (fun _ : Icc (0 : ℝ) 1 => (0 : ℝ)) := by
  refine ⟨⟨fun n => continuous_subtype_val.div_const _, fun x => ?_⟩, continuous_const⟩
  have h := tendsto_one_div_add_atTop_nhds_zero_nat.const_mul (x : ℝ)
  simpa [mul_one_div] using h

theorem pointwise_limit_o3_verdict :
    ¬ PointwiseContHyp (fun n x => unitStep x / (n + 1)) (fun _ => 0) ∧
    Continuous (fun _ : Icc (0 : ℝ) 1 => (0 : ℝ)) := by
  refine ⟨?_, continuous_const⟩
  intro hHyp
  have h0 : Continuous (fun x => unitStep x / ((0 : ℕ) + 1 : ℝ)) := hHyp.1 0
  have hEq : (fun x => unitStep x / ((0 : ℕ) + 1 : ℝ)) = unitStep := by ext x; simp
  rw [hEq] at h0
  exact unitStep_not_continuous h0

theorem pointwise_limit_o4_verdict :
    PointwiseContHyp (fun _ _ => 0) (fun _ => 0) ∧
    Continuous (fun _ : Icc (0 : ℝ) 1 => (0 : ℝ)) :=
  ⟨⟨fun _ => continuous_const, fun _ => tendsto_const_nhds⟩, continuous_const⟩

/-! ### 16. `reason.assumption.heine_borel` -/

theorem heine_borel_sound (K : Set ℝ) (hClosed : IsClosed K) (hBdd : Bornology.IsBounded K) :
    IsCompact K :=
  Metric.isCompact_of_isClosed_isBounded hClosed hBdd

theorem heine_borel_o1_necessary :
    Bornology.IsBounded (Ioo (0 : ℝ) 1) ∧ ¬ IsCompact (Ioo (0 : ℝ) 1) := by
  refine ⟨Metric.isBounded_Ioo 0 1, ?_⟩
  intro hC
  have hCl : IsClosed (Ioo (0 : ℝ) 1) := hC.isClosed
  have hMem : (0 : ℝ) ∈ closure (Ioo (0 : ℝ) 1) := by
    rw [closure_Ioo (by norm_num : (0 : ℝ) ≠ 1)]
    exact left_mem_Icc.mpr (by norm_num)
  rw [hCl.closure_eq] at hMem
  linarith [hMem.1]

theorem heine_borel_o2_necessary :
    IsClosed (Set.univ : Set ℝ) ∧ ¬ IsCompact (Set.univ : Set ℝ) := by
  refine ⟨isClosed_univ, ?_⟩
  intro hC
  have hB : Bornology.IsBounded (Set.univ : Set ℝ) := hC.isBounded
  rcases hB.subset_closedBall 0 with ⟨M, hM⟩
  have h := hM (mem_univ (|M| + 1))
  simp only [Metric.mem_closedBall, Real.dist_eq, sub_zero] at h
  have h1 : |M| + 1 ≤ |(|M| + 1)| := le_abs_self _
  have h2 : M ≤ |M| := le_abs_self _
  linarith

theorem heine_borel_o3_sufficient (K : Set ℝ) (hFin : K.Finite) : IsCompact K :=
  hFin.isCompact

theorem heine_borel_o3_unnecessary :
    IsCompact (Icc (0 : ℝ) 1) ∧ ¬ (Icc (0 : ℝ) 1).Finite :=
  ⟨isCompact_Icc, Set.Infinite.not_finite (Set.Icc_infinite (by norm_num))⟩

theorem heine_borel_o4_irrelevant :
    (IsCompact ({0, 1} : Set ℝ) ∧ ¬ IsConnected ({0, 1} : Set ℝ)) ∧
    (IsConnected (Ioo (0 : ℝ) 1) ∧ ¬ IsCompact (Ioo (0 : ℝ) 1)) := by
  refine ⟨⟨(Set.toFinite _).isCompact, ?_⟩, ⟨isConnected_Ioo (by norm_num), heine_borel_o1_necessary.2⟩⟩
  intro hConn
  have hIcc : Icc (0 : ℝ) 1 ⊆ ({0, 1} : Set ℝ) :=
    hConn.Icc_subset (by simp) (by simp)
  have hHalf : (1 / 2 : ℝ) ∈ ({0, 1} : Set ℝ) := hIcc (by constructor <;> norm_num)
  simp only [mem_insert_iff, mem_singleton_iff] at hHalf
  rcases hHalf with h0 | h1
  · norm_num at h0
  · norm_num at h1

theorem heine_borel_o5_irrelevant :
    (IsCompact (Icc (0 : ℝ) 1) ∧ ¬ (Icc (0 : ℝ) 1).Countable) ∧
    ((range ((↑) : ℕ → ℝ)).Countable ∧ ¬ IsCompact (range ((↑) : ℕ → ℝ))) := by
  refine ⟨⟨isCompact_Icc, ?_⟩, ⟨Set.countable_range _, ?_⟩⟩
  · intro hCount
    have hlt : ℵ₀ < #(Icc (0 : ℝ) 1) := by
      rw [Cardinal.mk_Icc_real (by norm_num)]
      exact Cardinal.aleph0_lt_continuum
    have hle : #(Icc (0 : ℝ) 1) ≤ ℵ₀ := Cardinal.le_aleph0_iff_set_countable.mpr hCount
    exact not_le_of_gt hlt hle
  · intro hC
    have hB : Bornology.IsBounded (range ((↑) : ℕ → ℝ)) := hC.isBounded
    rcases hB.subset_closedBall 0 with ⟨M, hM⟩
    have h := hM ⟨Nat.ceil (max M 0) + 1, rfl⟩
    simp only [Metric.mem_closedBall, Real.dist_eq, sub_zero] at h
    have hnonneg : (0 : ℝ) ≤ ((Nat.ceil (max M 0) + 1 : ℕ) : ℝ) := Nat.cast_nonneg _
    rw [abs_of_nonneg hnonneg] at h
    have hceil : max M 0 ≤ (Nat.ceil (max M 0) : ℝ) := Nat.le_ceil _
    push_cast at h
    linarith [le_max_left M 0]

/-! ### 17. `reason.counterexample.bounded_not_compact` -/

theorem bounded_not_compact_o1_verdict :
    Bornology.IsBounded (Ioo (0 : ℝ) 1) ∧ ¬ IsCompact (Ioo (0 : ℝ) 1) :=
  heine_borel_o1_necessary

theorem bounded_not_compact_o2_verdict :
    Bornology.IsBounded (Icc (0 : ℝ) 1) ∧ IsCompact (Icc (0 : ℝ) 1) :=
  ⟨Metric.isBounded_Icc 0 1, isCompact_Icc⟩

theorem bounded_not_compact_o3_verdict :
    ¬ Bornology.IsBounded (Set.univ : Set ℝ) ∧ ¬ IsCompact (Set.univ : Set ℝ) :=
  ⟨fun hB => heine_borel_o2_necessary.2 (Metric.isCompact_of_isClosed_isBounded isClosed_univ hB),
   heine_borel_o2_necessary.2⟩

theorem bounded_not_compact_o4_verdict :
    Bornology.IsBounded ({0, 1} : Set ℝ) ∧ IsCompact ({0, 1} : Set ℝ) :=
  ⟨((Set.toFinite ({0, 1} : Set ℝ)).isCompact).isBounded, (Set.toFinite _).isCompact⟩

/-! ### 18. `reason.proof.closed_bounded_compact` -/

theorem closed_bounded_s1_s2 (K : Set ℝ) (hBdd : Bornology.IsBounded K)
    (a : ℕ → ℝ) (ha : ∀ n, a n ∈ K) :
    HasConvSubseq a := by
  rcases hBdd.subset_closedBall 0 with ⟨M, hM⟩
  refine bw_sound a ⟨M, fun n => ?_⟩
  simpa [Metric.mem_closedBall, Real.dist_eq] using hM (ha n)

theorem closed_bounded_s3_s4 (K : Set ℝ) (hClosed : IsClosed K)
    (a : ℕ → ℝ) (φ : ℕ → ℕ) (L : ℝ)
    (ha : ∀ n, a n ∈ K) (hL : Tendsto (a ∘ φ) atTop (nhds L)) :
    L ∈ K :=
  hClosed.mem_of_tendsto hL (Eventually.of_forall fun k => ha (φ k))

theorem closed_bounded_s5 (K : Set ℝ) (hClosed : IsClosed K) (hBdd : Bornology.IsBounded K) :
    IsSeqCompact K := by
  intro a ha
  rcases closed_bounded_s1_s2 K hBdd a ha with ⟨L, φ, hφ, hL⟩
  exact ⟨L, closed_bounded_s3_s4 K hClosed a φ L ha hL, φ, hφ, hL⟩

end MathuaFormal.Reasoning.RealAnalysis
