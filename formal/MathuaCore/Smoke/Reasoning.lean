/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 0 smoke proofs for the three Reasoning Lab exercise kinds:
  1. Assumption identification (`reason.assumption.induction_parts`)
  2. Counterexample selection (`reason.counterexample.induction_gap`)
  3. Proof order (`reason.proof.sum_formula`)

Uses Lean 4 core (`Init`/`Std`) only so Phase 0 compiles without downloading Mathlib.
-/

namespace MathuaCore.Smoke.Reasoning

/-! ### 1. Assumption identification: `reason.assumption.induction_parts` -/

/-- Ordinary mathematical induction starting at `n0` (`o1` + `o2` imply the conclusion). -/
theorem induction_parts_sound (P : Nat → Prop) (n0 : Nat)
    (hBase : P n0)
    (hStep : ∀ k, n0 ≤ k → P k → P (k + 1)) :
    ∀ n, n0 ≤ n → P n := by
  intro n
  induction n with
  | zero =>
    intro hn
    have h0 : n0 = 0 := by omega
    rw [← h0]
    exact hBase
  | succ k ih =>
    intro hn
    match Decidable.em (n0 = k + 1) with
    | Or.inl h =>
      rw [← h]
      exact hBase
    | Or.inr h =>
      have hle : n0 ≤ k := by omega
      exact hStep k hle (ih hle)

/-- `o1` (base case) is necessary: dropping it admits the always-false predicate. -/
theorem induction_parts_o1_necessary (n0 : Nat) :
    ∃ P : Nat → Prop,
      (∀ k, n0 ≤ k → P k → P (k + 1)) ∧ ¬ (∀ n, n0 ≤ n → P n) := by
  refine ⟨fun _ => False, ?_, ?_⟩
  · intro _ _ hFalse
    exact hFalse
  · intro hAll
    exact hAll n0 (Nat.le_refl n0)

/-- `o2` (inductive step) is necessary: dropping it admits `P n := (n = n0)`. -/
theorem induction_parts_o2_necessary (n0 : Nat) :
    ∃ P : Nat → Prop,
      P n0 ∧ ¬ (∀ n, n0 ≤ n → P n) := by
  refine ⟨fun n => n = n0, rfl, ?_⟩
  intro hAll
  have hNext : n0 + 1 = n0 := hAll (n0 + 1) (by omega)
  omega

/-- `o3` (true for infinitely many values) does not establish truth for every `n ≥ n0`. -/
theorem induction_parts_o3_irrelevant :
    ∃ P : Nat → Prop,
      (∀ m, ∃ n, m ≤ n ∧ P n) ∧ ¬ (∀ n, 0 ≤ n → P n) := by
  refine ⟨fun n => n % 2 = 0, ?_, ?_⟩
  · intro m
    refine ⟨2 * m, by omega, by omega⟩
  · intro hAll
    have hOne : 1 % 2 = 0 := hAll 1 (by omega)
    omega

/-- `o4` (strong induction hypothesis) is sufficient together with the base case. -/
theorem induction_parts_o4_sufficient (P : Nat → Prop) (n0 : Nat)
    (hBase : P n0)
    (hStrong : ∀ k, n0 ≤ k → (∀ m, n0 ≤ m → m ≤ k → P m) → P (k + 1)) :
    ∀ n, n0 ≤ n → P n := by
  have hPrefix : ∀ N, ∀ m, n0 ≤ m → m ≤ N → P m := by
    intro N
    induction N with
    | zero =>
      intro m hlo hhi
      have hm : m = n0 := by omega
      rw [hm]
      exact hBase
    | succ k ih =>
      intro m hlo hhi
      match Decidable.em (m = k + 1) with
      | Or.inl hEq =>
        rw [hEq]
        match Decidable.em (n0 = k + 1) with
        | Or.inl hStart =>
          rw [← hStart]
          exact hBase
        | Or.inr hNe =>
          have hle : n0 ≤ k := by omega
          exact hStrong k hle (ih)
      | Or.inr hNe =>
        exact ih m hlo (by omega)
  intro n hn
  exact hPrefix n n hn (Nat.le_refl n)

/-- `o5` (positive starting value) is irrelevant: ordinary induction works at `n0 = 0`. -/
theorem induction_parts_o5_irrelevant (P : Nat → Prop)
    (hBase : P 0)
    (hStep : ∀ k, 0 ≤ k → P k → P (k + 1)) :
    ∀ n, 0 ≤ n → P n :=
  induction_parts_sound P 0 hBase hStep

/-! ### 2. Counterexample selection: `reason.counterexample.induction_gap` -/

/-- Hypotheses of the flawed claim in `reason.counterexample.induction_gap`. -/
def InductionGapHyp (P : Nat → Prop) : Prop :=
  P 1 ∧ ∀ k, 2 ≤ k → P k → P (k + 1)

/-- Conclusion of the flawed claim in `reason.counterexample.induction_gap`. -/
def InductionGapConcl (P : Nat → Prop) : Prop :=
  ∀ n, 1 ≤ n → P n

/-- `o1`: `P n := (n = 1)` satisfies the hypotheses and falsifies the conclusion. -/
theorem induction_gap_o1_verdict :
    InductionGapHyp (fun n => n = 1) ∧ ¬ InductionGapConcl (fun n => n = 1) := by
  refine ⟨⟨rfl, ?_⟩, ?_⟩
  · intro k hk hEq
    omega
  · intro hAll
    have hTwo : (2 : Nat) = 1 := hAll 2 (by omega)
    omega

/-- `o2`: `P n := True` satisfies both the hypotheses and the conclusion. -/
theorem induction_gap_o2_verdict :
    InductionGapHyp (fun _ => True) ∧ InductionGapConcl (fun _ => True) := by
  refine ⟨⟨trivial, ?_⟩, ?_⟩
  · intro _ _ _
    trivial
  · intro _ _
    trivial

/-- `o3`: `P n := (2 ≤ n)` fails the hypotheses and fails the conclusion. -/
theorem induction_gap_o3_verdict :
    ¬ InductionGapHyp (fun n => 2 ≤ n) ∧ ¬ InductionGapConcl (fun n => 2 ≤ n) := by
  refine ⟨?_, ?_⟩
  · intro hHyp
    have hOne : (2 : Nat) ≤ 1 := hHyp.1
    omega
  · intro hAll
    have hOne : (2 : Nat) ≤ 1 := hAll 1 (by omega)
    omega

/-- `o4`: `P n := (2 ≤ n ∧ n % 2 = 0)` fails the hypotheses and fails the conclusion. -/
theorem induction_gap_o4_verdict :
    ¬ InductionGapHyp (fun n => 2 ≤ n ∧ n % 2 = 0) ∧
    ¬ InductionGapConcl (fun n => 2 ≤ n ∧ n % 2 = 0) := by
  refine ⟨?_, ?_⟩
  · intro hHyp
    have hOne : (2 : Nat) ≤ 1 := hHyp.1.1
    omega
  · intro hAll
    have hOne : (2 : Nat) ≤ 1 := (hAll 1 (by omega)).1
    omega

/-! ### 3. Proof order: `reason.proof.sum_formula` -/

/-- Sum of the first `n` positive integers (`sumTo 0 = 0`, `sumTo (n + 1) = sumTo n + (n + 1)`). -/
def sumTo : Nat → Nat
  | 0 => 0
  | n + 1 => sumTo n + (n + 1)

private theorem succ_mul_succ_add (k : Nat) :
    (k + 1) * (k + 2) = k * (k + 1) + 2 * (k + 1) := by
  rw [Nat.succ_mul, Nat.mul_succ]
  omega

/-- Step `s1`: at `n = 1` both sides equal `1`. -/
theorem sum_formula_step_s1 :
    sumTo 1 = 1 ∧ 1 * (1 + 1) / 2 = 1 := by
  exact ⟨rfl, rfl⟩

/-- Step `s2` support: `k * (k + 1)` is always even so integer division by 2 is exact. -/
theorem sum_formula_step_s2 (k : Nat) :
    (k * (k + 1)) % 2 = 0 := by
  induction k with
  | zero => rfl
  | succ m ih =>
    rw [succ_mul_succ_add m]
    omega

/-- Step `s3`: assuming the formula at `k`, adding `k + 1` gives `sumTo (k + 1)`. -/
theorem sum_formula_step_s3 (k : Nat)
    (hIH : sumTo k = k * (k + 1) / 2) :
    sumTo (k + 1) = k * (k + 1) / 2 + (k + 1) := by
  change sumTo k + (k + 1) = k * (k + 1) / 2 + (k + 1)
  rw [hIH]

/-- Step `s4`: simplifying `k(k + 1)/2 + (k + 1)` yields `(k + 1)(k + 2)/2`. -/
theorem sum_formula_step_s4 (k : Nat) :
    k * (k + 1) / 2 + (k + 1) = (k + 1) * (k + 2) / 2 := by
  have hEven : (k * (k + 1)) % 2 = 0 := sum_formula_step_s2 k
  rw [succ_mul_succ_add k]
  omega

/-- Step `s5`: combining `s1`, `s3` and `s4` by induction proves the formula for every `n ≥ 1`. -/
theorem sum_formula_step_s5 :
    ∀ n, 1 ≤ n → sumTo n = n * (n + 1) / 2 := by
  apply induction_parts_sound (fun n => sumTo n = n * (n + 1) / 2) 1
  · have h1 := sum_formula_step_s1
    rw [h1.1, h1.2]
  · intro k _ hIH
    rw [sum_formula_step_s3 k hIH]
    exact sum_formula_step_s4 k

end MathuaCore.Smoke.Reasoning
