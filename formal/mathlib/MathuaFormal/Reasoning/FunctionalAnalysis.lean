/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Functional Analysis Reasoning Lab exercises
(`internal/reasoning/catalogue_functional_analysis.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.FunctionalAnalysis

/-! ### 1. `reason.assumption.seminorm_conditions` -/

theorem seminorm_conditions_sound (p : ℝ → ℝ)
    (hSub : ∀ x y, p (x + y) ≤ p x + p y)
    (hHom : ∀ c x, p (c * x) = |c| * p x) :
    (∀ x, 0 ≤ p x) ∧ p 0 = 0 := by
  have h0 : p 0 = 0 := by
    have h := hHom 0 0
    simpa using h
  constructor
  · intro x
    have hsum : p 0 ≤ p x + p (-x) := by
      have h := hSub x (-x)
      simpa using h
    have hneg : p (-x) = p x := by
      have h := hHom (-1) x
      simpa using h
    rw [h0, hneg] at hsum
    linarith
  · exact h0

theorem seminorm_conditions_o1_necessary :
    ∃ p : ℝ → ℝ,
      (∀ c x, p (c * x) = |c| * p x) ∧ ¬ ∀ x, 0 ≤ p x := by
  refine ⟨fun x => -|x|, ?_, ?_⟩
  · intro c x
    dsimp only
    rw [abs_mul]
    ring
  · intro h
    have h1 := h 1
    norm_num at h1

theorem seminorm_conditions_o2_necessary :
    ∃ p : ℝ → ℝ,
      (∀ x y, p (x + y) ≤ p x + p y) ∧ p 0 ≠ 0 := by
  refine ⟨fun _ => 1, ?_, ?_⟩
  · intro x y
    norm_num
  · norm_num

theorem seminorm_conditions_o3_sufficient_unnecessary :
    ((∀ x : ℝ, 0 ≤ |x|) ∧ (∀ x : ℝ, |x| = 0 → x = 0)) ∧
      ∃ p : ℝ → ℝ,
        (∀ x y, p (x + y) ≤ p x + p y) ∧
        (∀ c x, p (c * x) = |c| * p x) ∧
        ¬ (∀ x, p x = 0 → x = 0) := by
  constructor
  · constructor
    · intro x
      exact abs_nonneg x
    · intro x hx
      exact abs_eq_zero.mp hx
  · refine ⟨fun _ => 0, ?_, ?_, ?_⟩
    · intro x y
      norm_num
    · intro c x
      norm_num
    · intro h
      have h0 := h 1 rfl
      norm_num at h0

theorem seminorm_conditions_o4_o5_irrelevant :
    (∀ (x y : ℝ × ℝ),
        |((x + y).1)| ≤ |x.1| + |y.1| ∧
          (∀ c : ℝ, |(c • x).1| = |c| * |x.1|)) ∧
      ∃ p : ℝ → ℝ,
        (∀ x y, p (x + y) ≤ p x + p y) ∧
        (∀ c x, p (c * x) = |c| * p x) ∧
        ¬ Function.Surjective p := by
  constructor
  · intro x y
    constructor
    · simpa using abs_add_le x.1 y.1
    · intro c
      simp [abs_mul]
  · refine ⟨fun _ => 0, ?_, ?_, ?_⟩
    · intro x y
      norm_num
    · intro c x
      norm_num
    · intro hsurj
      rcases hsurj 1 with ⟨x, hx⟩
      norm_num at hx

/-! ### 2. `reason.counterexample.seminorm_not_norm` -/

def SeminormPairHyp (p : ℝ × ℝ → ℝ) : Prop :=
  (∀ x y : ℝ × ℝ, p (x + y) ≤ p x + p y) ∧
    (∀ (c : ℝ) (x : ℝ × ℝ), p (c • x) = |c| * p x)

def NormPairConcl (p : ℝ × ℝ → ℝ) : Prop :=
  SeminormPairHyp p ∧ ∀ z : ℝ × ℝ, p z = 0 → z = 0

theorem seminorm_not_norm_o1_verdict :
    SeminormPairHyp (fun z : ℝ × ℝ => |z.1|) ∧
      ¬ (∀ z : ℝ × ℝ, |z.1| = 0 → z = 0) := by
  constructor
  · constructor
    · intro x y
      simpa using abs_add_le x.1 y.1
    · intro c x
      simp [abs_mul]
  · intro h
    have hz := h (0, 1) (by simp)
    norm_num at hz

theorem seminorm_not_norm_o2_verdict :
    NormPairConcl (fun z : ℝ × ℝ => |z.1| + |z.2|) := by
  constructor
  · constructor
    · intro x y
      have h1 := abs_add_le x.1 y.1
      have h2 := abs_add_le x.2 y.2
      change |x.1 + y.1| + |x.2 + y.2| ≤
        |x.1| + |x.2| + (|y.1| + |y.2|)
      linarith [h1, h2]
    · intro c x
      change |c * x.1| + |c * x.2| = |c| * (|x.1| + |x.2|)
      rw [abs_mul, abs_mul]
      ring
  · intro z hz
    have h1 : |z.1| = 0 := by
      have hx := abs_nonneg z.1
      have hy := abs_nonneg z.2
      linarith
    have h2 : |z.2| = 0 := by
      have hx := abs_nonneg z.1
      have hy := abs_nonneg z.2
      linarith
    have hx : z.1 = 0 := abs_eq_zero.mp h1
    have hy : z.2 = 0 := abs_eq_zero.mp h2
    ext <;> assumption

theorem seminorm_not_norm_o3_verdict :
    ¬ SeminormPairHyp (fun z : ℝ × ℝ => z.1) ∧
      ¬ (∀ z : ℝ × ℝ, z.1 = 0 → z = 0) := by
  constructor
  · intro h
    have hh := h.2 (-1) (1, 0)
    norm_num at hh
  · intro h
    have hz := h (0, 1) (by simp)
    norm_num at hz

theorem seminorm_not_norm_o4_verdict :
    ¬ SeminormPairHyp (fun z : ℝ × ℝ => z.1 ^ 2 + z.2 ^ 2) ∧
      ¬ NormPairConcl (fun z : ℝ × ℝ => z.1 ^ 2 + z.2 ^ 2) := by
  constructor
  · intro h
    have hh := h.2 2 (1, 0)
    norm_num at hh
  · intro h
    exact (by
      have hh := h.1.2 2 (1, 0)
      norm_num at hh)

/-! ### 3. `reason.proof.seminorm_nonnegative` -/

theorem seminorm_nonnegative_s1 (p : ℝ → ℝ)
    (hHom : ∀ c x, p (c * x) = |c| * p x) : p 0 = 0 := by
  have h := hHom 0 0
  simpa using h

theorem seminorm_nonnegative_s2 (p : ℝ → ℝ) (x : ℝ)
    (hSub : ∀ x y, p (x + y) ≤ p x + p y) :
    p (x + -x) ≤ p x + p (-x) :=
  hSub x (-x)

theorem seminorm_nonnegative_s3 (p : ℝ → ℝ) (x : ℝ)
    (hHom : ∀ c x, p (c * x) = |c| * p x) : p (-x) = p x := by
  have h := hHom (-1) x
  simpa using h

theorem seminorm_nonnegative_s4 (p : ℝ → ℝ) (x : ℝ)
    (hSub : ∀ x y, p (x + y) ≤ p x + p y)
    (hHom : ∀ c x, p (c * x) = |c| * p x) : 0 ≤ p x := by
  have h0 := seminorm_nonnegative_s1 p hHom
  have hsum0 : p 0 ≤ p x + p (-x) := by
    have hs := seminorm_nonnegative_s2 p x hSub
    simpa using hs
  have hneg := seminorm_nonnegative_s3 p x hHom
  rw [h0, hneg] at hsum0
  linarith

/-! ### 4. `reason.assumption.inner_product_cauchy_schwarz` -/

def formEval (a b c d : ℝ) (x y : ℝ × ℝ) : ℝ :=
  a * x.1 * y.1 + b * x.1 * y.2 + c * x.2 * y.1 + d * x.2 * y.2

theorem inner_product_cauchy_schwarz_sound (a b c d : ℝ) :
    (a * c + b * d) ^ 2 ≤ (a ^ 2 + b ^ 2) * (c ^ 2 + d ^ 2) := by
  nlinarith [sq_nonneg (a * d - b * c)]

theorem inner_product_cauchy_schwarz_o1_necessary :
    ∃ a b c d : ℝ,
      b = c ∧
      ¬ (∀ x : ℝ × ℝ, x ≠ 0 → 0 < formEval a b c d x x) ∧
      ∃ x y : ℝ × ℝ,
        (formEval a b c d x y) ^ 2 >
          formEval a b c d x x * formEval a b c d y y := by
  refine ⟨1, 0, 0, -1, by norm_num, ?_, ⟨(1, 0), (0, 1), ?_⟩⟩
  · intro h
    have hz := h (0, 1) (by norm_num)
    norm_num [formEval] at hz
  · norm_num [formEval]

theorem inner_product_cauchy_schwarz_o2_necessary :
    ∃ a b c d : ℝ,
      b ≠ c ∧
      ∃ x y : ℝ × ℝ,
        (formEval a b c d x y) ^ 2 >
          formEval a b c d x x * formEval a b c d y y := by
  refine ⟨1, 2, 0, 1, by norm_num, ⟨(1, 0), (0, 1), ?_⟩⟩
  norm_num [formEval]

theorem inner_product_cauchy_schwarz_o3_o4_o5_irrelevant :
    (∀ a c : ℝ, (a * c) ^ 2 ≤ a ^ 2 * c ^ 2) ∧
      (∀ a b c d : ℝ,
        (a * c + b * d) ^ 2 ≤ (a ^ 2 + b ^ 2) * (c ^ 2 + d ^ 2)) := by
  constructor
  · intro a c
    have h : (a * c) ^ 2 = a ^ 2 * c ^ 2 := by ring
    rw [h]
  · intro a b c d
    nlinarith [sq_nonneg (a * d - b * c)]

/-! ### 5. `reason.counterexample.cauchy_schwarz_fails_degenerate` -/

def SymMatrixForm (a b c d : ℝ) : Prop := b = c
def PairFormCS (a b c d : ℝ) : Prop := b ^ 2 ≤ a * d

theorem cauchy_schwarz_fails_degenerate_o1_verdict :
    SymMatrixForm 1 0 0 1 ∧ PairFormCS 1 0 0 1 := by
  norm_num [SymMatrixForm, PairFormCS]

theorem cauchy_schwarz_fails_degenerate_o2_verdict :
    SymMatrixForm 1 0 0 (-1) ∧ ¬ PairFormCS 1 0 0 (-1) := by
  norm_num [SymMatrixForm, PairFormCS]

theorem cauchy_schwarz_fails_degenerate_o3_verdict :
    SymMatrixForm 0 0 0 0 ∧ PairFormCS 0 0 0 0 := by
  norm_num [SymMatrixForm, PairFormCS]

theorem cauchy_schwarz_fails_degenerate_o4_verdict :
    ¬ SymMatrixForm 1 1 0 0 ∧ ¬ PairFormCS 1 1 0 0 := by
  norm_num [SymMatrixForm, PairFormCS]

/-! ### 6. `reason.proof.parallelogram_law` -/

theorem parallelogram_law_s1 (a b c d : ℝ) :
    (a + c) ^ 2 + (b + d) ^ 2 =
      a ^ 2 + 2 * a * c + c ^ 2 + b ^ 2 + 2 * b * d + d ^ 2 := by
  ring

theorem parallelogram_law_s2 (a b c d : ℝ) :
    (a - c) ^ 2 + (b - d) ^ 2 =
      a ^ 2 - 2 * a * c + c ^ 2 + b ^ 2 - 2 * b * d + d ^ 2 := by
  ring

theorem parallelogram_law_s3 (a b c d : ℝ) :
    (a ^ 2 + 2 * a * c + c ^ 2 + b ^ 2 + 2 * b * d + d ^ 2) +
      (a ^ 2 - 2 * a * c + c ^ 2 + b ^ 2 - 2 * b * d + d ^ 2) =
      2 * (a ^ 2 + b ^ 2 + c ^ 2 + d ^ 2) := by
  ring

theorem parallelogram_law_s4 (a b c d : ℝ) :
    (a + c) ^ 2 + (b + d) ^ 2 + ((a - c) ^ 2 + (b - d) ^ 2) =
      2 * (a ^ 2 + b ^ 2 + c ^ 2 + d ^ 2) := by
  ring

end MathuaFormal.Reasoning.FunctionalAnalysis
