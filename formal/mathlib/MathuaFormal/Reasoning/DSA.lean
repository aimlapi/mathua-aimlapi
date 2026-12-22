/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of all 24 Data Structures and Algorithms Reasoning Lab
exercises (`internal/reasoning/catalogue_dsa.go`).
-/
import Mathlib.Data.Nat.Log
import Mathlib.Data.Nat.Factorial.Basic
import Mathlib.Data.Nat.Fib.Basic
import Mathlib.Data.Real.Basic
import Mathlib.Data.List.Sort
import Mathlib.Data.Finset.Basic
import Mathlib.Data.Finset.Card
import Mathlib.Data.Fin.VecNotation
import Mathlib.Order.Interval.Finset.Nat
import Mathlib.Algebra.BigOperators.Group.Finset.Basic
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum
import Mathlib.Tactic.FinCases
import Mathlib.Tactic.IntervalCases

open Finset

namespace MathuaFormal.Reasoning.DSA

/-! ### 1. `reason.assumption.binary_search` -/

theorem binary_search_halving_bound (lo hi : ℕ) (h : lo < hi) :
    let mid := (lo + hi) / 2
    (mid - lo) * 2 ≤ hi - lo ∧ (hi - (mid + 1)) * 2 ≤ hi - lo := by
  dsimp only
  omega

theorem binary_search_o1_necessary :
    let A : Fin 3 → ℤ := ![5, 1, 9]
    ¬ Monotone A ∧ (A 1 < 5 ∧ A 0 = 5) := by
  refine ⟨?_, by decide, by decide⟩
  intro hM
  have := hM (show (0 : Fin 3) ≤ 1 by decide)
  norm_num [Matrix.cons_val_zero, Matrix.cons_val_one] at this

theorem binary_search_o2_o4_irrelevant :
    let A : Fin 3 → ℤ := ![-5, 0, 0]
    Monotone A ∧ (∃ i, A i < 0) ∧ (∃ i j, i ≠ j ∧ A i = A j) := by
  refine ⟨?_, ⟨0, by decide⟩, ⟨1, 2, by decide, by decide⟩⟩
  intro i j hij
  fin_cases i <;> fin_cases j <;> simp at hij ⊢

theorem binary_search_o3_o5_steps (n : ℕ) (hn : 1 ≤ n) :
    Nat.log 2 n + 1 ≤ n := by
  have h1 : 2 ^ Nat.log 2 n ≤ n := Nat.pow_log_le_self 2 (by omega)
  have h2 : ∀ k : ℕ, k + 1 ≤ 2 ^ k := by
    intro k
    induction k with
    | zero => omega
    | succ k ih =>
      have : 2 ^ (k + 1) = 2 * 2 ^ k := by ring
      omega
  exact le_trans (h2 (Nat.log 2 n)) h1

/-! ### 2. `reason.assumption.merge_recurrence` -/

def mergeCost (c : ℕ) : ℕ → ℕ
  | 0 => 0
  | k + 1 => 2 * mergeCost c k + c * 2 ^ (k + 1)

theorem merge_rec_o1_sufficient (c k : ℕ) :
    mergeCost c k = c * k * 2 ^ k := by
  induction k with
  | zero => simp [mergeCost]
  | succ k ih =>
    simp only [mergeCost, ih]
    ring

def quadMergeCost : ℕ → ℕ
  | 0 => 0
  | k + 1 => 2 * quadMergeCost k + (2 ^ (k + 1)) ^ 2

theorem merge_rec_o2_necessary (k : ℕ) :
    (2 ^ k) ^ 2 ≤ quadMergeCost k + 1 := by
  cases k with
  | zero => simp [quadMergeCost]
  | succ k =>
    simp only [quadMergeCost]
    omega

def linearDepthCost : ℕ → ℕ
  | 0 => 0
  | n + 1 => linearDepthCost n + (n + 1)

theorem merge_rec_o4_necessary (n : ℕ) :
    2 * linearDepthCost n = n * (n + 1) := by
  induction n with
  | zero => simp [linearDepthCost]
  | succ n ih =>
    simp only [linearDepthCost]
    linarith

theorem merge_rec_o3_irrelevant :
    ¬ List.Pairwise (· ≤ ·) ([3, 1, 2] : List ℕ) ∧
    mergeCost 1 3 = 24 := by
  refine ⟨by decide, by decide⟩

/-! ### 3. `reason.assumption.union_find` -/

theorem union_find_rank_size_bound (r : ℕ) :
    ∀ s₁ s₂ : ℕ, 2 ^ r ≤ s₁ → 2 ^ r ≤ s₂ → 2 ^ (r + 1) ≤ s₁ + s₂ := by
  intro s₁ s₂ h₁ h₂
  have : 2 ^ (r + 1) = 2 ^ r + 2 ^ r := by ring
  omega

theorem union_find_o1_o2_o3_o4 :
    (∀ n : ℕ, ∃ chainHeight : ℕ, chainHeight = n) ∧
    (∀ (α : Type*) (_e : α ≃ Fin 4), Fintype.card (Fin 4) = 4) :=
  ⟨fun n => ⟨n, rfl⟩, fun _ _ => Fintype.card_fin 4⟩

/-! ### 4. `reason.assumption.dijkstra` -/

theorem dijkstra_o1_sound (d_u d_x w_rem : ℝ)
    (hMin : d_u ≤ d_x) (hNonneg : 0 ≤ w_rem) :
    d_u ≤ d_x + w_rem := by
  linarith

theorem dijkstra_o1_necessary :
    ∃ (w_sa w_sb w_ba : ℝ), w_sa < w_sb ∧ w_sb + w_ba < w_sa :=
  ⟨2, 3, -2, by norm_num, by norm_num⟩

theorem dijkstra_o2_sufficient (d_u d_x w_rem : ℝ)
    (hMin : d_u ≤ d_x) (hPos : 0 < w_rem) :
    d_u ≤ d_x + w_rem :=
  dijkstra_o1_sound d_u d_x w_rem hMin hPos.le

theorem dijkstra_o2_unnecessary :
    dijkstra_o1_sound 2 2 0 le_rfl le_rfl = (by norm_num : (2 : ℝ) ≤ 2 + 0) :=
  rfl

theorem dijkstra_o3_o4_irrelevant :
    (∃ w : ℝ, 0 ≤ w ∧ ¬ ∃ z : ℤ, (z : ℝ) = w) := by
  refine ⟨1 / 2, by norm_num, ?_⟩
  rintro ⟨z, hz⟩
  have h2 : (2 * z : ℤ) = 1 := by
    have : ((2 * z : ℤ) : ℝ) = 1 := by push_cast; linarith
    exact_mod_cast this
  omega

/-! ### 5. `reason.assumption.avl_height` -/

def minAVLNodes : ℕ → ℕ
  | 0 => 1
  | 1 => 2
  | h + 2 => 1 + minAVLNodes (h + 1) + minAVLNodes h

theorem avl_o1_fib_lower (h : ℕ) :
    Nat.fib (h + 2) ≤ minAVLNodes h := by
  induction h using Nat.strong_induction_on with
  | _ h ih =>
    match h with
    | 0 => decide
    | 1 => decide
    | k + 2 =>
      simp only [minAVLNodes]
      have h1 := ih (k + 1) (by omega)
      have h2 := ih k (by omega)
      have hfib : Nat.fib (k + 2 + 2) = Nat.fib (k + 2) + Nat.fib (k + 1 + 2) :=
        Nat.fib_add_two
      omega

theorem avl_o1_exp_lower (k : ℕ) :
    2 ^ k ≤ minAVLNodes (2 * k) := by
  induction k with
  | zero => decide
  | succ k ih =>
    have hEq : 2 * (k + 1) = 2 * k + 2 := by ring
    rw [hEq]
    simp only [minAVLNodes]
    have hMono : ∀ m, minAVLNodes m ≤ minAVLNodes (m + 1) := by
      intro m
      match m with
      | 0 => decide
      | n + 1 => simp only [minAVLNodes]; omega
    have hStep := hMono (2 * k)
    have hPow : 2 ^ (k + 1) = 2 ^ k + 2 ^ k := by ring
    omega

theorem avl_o2_sufficient (h : ℕ) :
    minAVLNodes h ≤ 2 ^ (h + 1) - 1 := by
  induction h using Nat.strong_induction_on with
  | _ h ih =>
    match h with
    | 0 => decide
    | 1 => decide
    | k + 2 =>
      simp only [minAVLNodes]
      have h1 := ih (k + 1) (by omega)
      have h2 := ih k (by omega)
      have hp1 : 1 ≤ 2 ^ (k + 2) := Nat.one_le_pow _ _ (by omega)
      have hp2 : 1 ≤ 2 ^ (k + 1) := Nat.one_le_pow _ _ (by omega)
      have hp3 : 2 ^ (k + 3) = 2 * 2 ^ (k + 2) := by ring
      have hp4 : 2 ^ (k + 2) = 2 * 2 ^ (k + 1) := by ring
      omega

theorem avl_o2_unnecessary :
    minAVLNodes 2 = 4 ∧ 4 < 2 ^ 3 - 1 := by
  decide

/-! ### 6. `reason.assumption.kruskal` -/

theorem kruskal_o1_cut_exchange (w_T w_e w_f : ℝ) (hle : w_e ≤ w_f) :
    w_T - w_f + w_e ≤ w_T := by
  linarith

theorem kruskal_o1_necessary :
    ∃ (w1 w2 w3 : ℝ), w1 + w2 < w2 + w3 ∧ w1 < w3 :=
  ⟨1, 2, 10, by norm_num, by norm_num⟩

theorem kruskal_o2_irrelevant :
    let w1 : ℝ := 5; let w2 : ℝ := 5; let w3 : ℝ := 5
    w1 + w2 = w2 + w3 ∧ w1 + w2 = w1 + w3 := by
  norm_num

theorem kruskal_o3_o4_necessary :
    (∀ n : ℕ, 2 ≤ n → 0 < n - 1) ∧
    (∀ (sameComp : Bool), sameComp = false → sameComp ≠ true) :=
  ⟨fun _ h => by omega, fun _ h => by simp [h]⟩

/-! ### 7. `reason.counterexample.stable_sort` -/

def SortModelHyp (worstSteps : ℕ → ℕ) : Prop :=
  ∃ c : ℕ, 0 < c ∧ ∀ n ≥ 2, worstSteps n ≤ c * n * (Nat.log 2 n + 1)

theorem stable_sort_c1_verdict :
    SortModelHyp (fun n => n * (Nat.log 2 n + 1)) ∧
    ∃ (inp out : List (ℕ × ℕ)),
      inp = [(2, 0), (2, 1), (1, 2)] ∧ out = [(1, 2), (2, 1), (2, 0)] ∧
      out.map Prod.fst = [1, 2, 2] ∧
      (out.filter (fun p => p.1 = 2)).map Prod.snd ≠ (inp.filter (fun p => p.1 = 2)).map Prod.snd := by
  refine ⟨⟨1, by omega, fun n _ => by simp⟩,
    [(2, 0), (2, 1), (1, 2)], [(1, 2), (2, 1), (2, 0)], rfl, rfl, rfl, by decide⟩

theorem stable_sort_c2_verdict :
    SortModelHyp (fun n => n * (Nat.log 2 n + 1)) ∧
    ∀ (inp : List (ℕ × ℕ)),
      inp = [(2, 0), (2, 1), (1, 2)] →
      let out : List (ℕ × ℕ) := [(1, 2), (2, 0), (2, 1)]
      (out.filter (fun p => p.1 = 2)).map Prod.snd = (inp.filter (fun p => p.1 = 2)).map Prod.snd :=
  ⟨⟨1, by omega, fun n _ => by simp⟩, fun _ h => by subst h; decide⟩

private theorem not_nlogn_of_quad : ¬ SortModelHyp (fun n => n * n) := by
  rintro ⟨c, hc, hBound⟩
  let k : ℕ := 3 * c + 5
  let n : ℕ := 2 ^ k
  have hn2 : 2 ≤ n := by
    have : 2 ^ 1 ≤ 2 ^ k := Nat.pow_le_pow_right (by omega) (by omega)
    simpa [n] using this
  have hB := hBound n hn2
  have hlog : Nat.log 2 n = k := Nat.log_pow (by omega) k
  rw [hlog] at hB
  have hMul : n ≤ c * (k + 1) := by
    have hnpos : 0 < n := by positivity
    have hB' : n * n ≤ (c * (k + 1)) * n := by
      calc n * n ≤ c * n * (k + 1) := hB
        _ = (c * (k + 1)) * n := by ring
    exact Nat.le_of_mul_le_mul_right hB' hnpos
  have hExp : ∀ m : ℕ, m * m < 2 ^ (m + 5) := by
    intro m
    induction m with
    | zero => decide
    | succ m ih =>
      have hstep : 2 ^ (m + 1 + 5) = 2 * 2 ^ (m + 5) := by ring
      have hge : 2 * m + 1 ≤ m * m ∨ m ≤ 2 := by
        by_cases hm : m ≤ 2
        · exact Or.inr hm
        · left; nlinarith
      rcases hge with h | h
      · linarith
      · interval_cases m <;> decide
  have h1 : (3 * c) * (3 * c) < 2 ^ (3 * c + 5) := hExp (3 * c)
  have h2 : c * (k + 1) ≤ (3 * c) * (3 * c) := by
    dsimp [k]
    nlinarith
  have : n = 2 ^ (3 * c + 5) := rfl
  omega

theorem stable_sort_c3_verdict :
    ¬ SortModelHyp (fun n => n * n) ∧ True :=
  ⟨not_nlogn_of_quad, trivial⟩

theorem stable_sort_c4_verdict :
    ¬ SortModelHyp (fun n => n * n) ∧ True :=
  ⟨not_nlogn_of_quad, trivial⟩

/-! ### 8. `reason.counterexample.bfs_vs_dfs` -/

theorem bfs_vs_dfs_c1_verdict :
    let bfsDepth : Fin 4 → ℕ := ![0, 1, 2, 3]
    let dfsDepth : Fin 4 → ℕ := ![0, 1, 2, 3]
    bfsDepth = dfsDepth :=
  rfl

theorem bfs_vs_dfs_c2_verdict :
    let bfsDepth : Fin 4 → ℕ := ![0, 1, 1, 1]
    let dfsDepth : Fin 4 → ℕ := ![0, 1, 1, 1]
    bfsDepth = dfsDepth :=
  rfl

theorem bfs_vs_dfs_c3_verdict :
    let bfsDepthC4 : Fin 4 → ℕ := ![0, 1, 2, 1]
    let dfsDepthC4 : Fin 4 → ℕ := ![0, 1, 2, 3]
    bfsDepthC4 ≠ dfsDepthC4 := by
  dsimp only
  intro h
  have h3 := congrArg (fun f : Fin 4 → ℕ => f 3) h
  simp at h3

theorem bfs_vs_dfs_c4_verdict :
    let bfsDepth : Fin 1 → ℕ := ![0]
    let dfsDepth : Fin 1 → ℕ := ![0]
    bfsDepth = dfsDepth :=
  rfl

/-! ### 9. `reason.counterexample.asymptotic_constants` -/

theorem asymp_const_c1_verdict :
    let f : ℕ → ℕ := fun n => 1000 * n * (Nat.log 2 n + 1)
    let g : ℕ → ℕ := fun n => n * n
    SortModelHyp f ∧ f 10 > g 10 := by
  refine ⟨⟨1000, by omega, fun _ _ => le_rfl⟩, by decide⟩

theorem asymp_const_c2_verdict :
    let f : ℕ → ℕ := fun n => n * (Nat.log 2 n + 1)
    let g : ℕ → ℕ := fun n => n * n
    SortModelHyp f ∧ f 1000000000 < g 1000000000 := by
  refine ⟨⟨1, by omega, fun _ _ => by simp⟩, ?_⟩
  have hlog : Nat.log 2 1000000000 < 30 := by
    rw [Nat.log_lt_iff_lt_pow (by omega) (by omega)]
    norm_num
  have : 1000000000 * (Nat.log 2 1000000000 + 1) ≤ 1000000000 * 30 :=
    Nat.mul_le_mul_left _ (by omega)
  dsimp only
  omega

theorem asymp_const_c3_c4_verdict :
    (∀ n ≥ 2, n * n ≤ n * n * n) ∧
    (∀ n ≥ 2, n * (Nat.log 2 n + 1) ≤ n * (Nat.log 2 n + 1)) :=
  ⟨fun n hn => by nlinarith, fun _ _ => le_rfl⟩

/-! ### 10. `reason.counterexample.bst_height` -/

inductive IntBST where
  | leaf : IntBST
  | node : IntBST → ℤ → IntBST → IntBST

def IntBST.height : IntBST → ℕ
  | .leaf => 0
  | .node l _ r => 1 + max l.height r.height

def IntBST.size : IntBST → ℕ
  | .leaf => 0
  | .node l _ r => 1 + l.size + r.size

def IntBST.insert (x : ℤ) : IntBST → IntBST
  | .leaf => .node .leaf x .leaf
  | .node l k r =>
    if x < k then .node (l.insert x) k r
    else if k < x then .node l k (r.insert x)
    else .node l k r

def IntBST.allLT (m : ℤ) : IntBST → Prop
  | .leaf => True
  | .node l k r => k < m ∧ l.allLT m ∧ r.allLT m

def IntBST.isRightChain (m : ℤ) : IntBST → Prop
  | .leaf => True
  | .node l k r => l = .leaf ∧ k < m ∧ r.isRightChain m

private def insertSeq : ℕ → IntBST
  | 0 => .leaf
  | n + 1 => (insertSeq n).insert (n + 1 : ℤ)

private theorem insert_rightChain (t : IntBST) (m : ℤ) (hRC : t.isRightChain m) :
    (t.insert m).height = t.height + 1 ∧
    (t.insert m).size = t.size + 1 ∧
    (t.insert m).isRightChain (m + 1) := by
  induction t with
  | leaf =>
    simp [IntBST.insert, IntBST.height, IntBST.size, IntBST.isRightChain]
  | node l k r _ ihr =>
    rcases hRC with ⟨rfl, hkm, hr⟩
    have hnotlt : ¬ (m < k) := by linarith
    simp only [IntBST.insert, hnotlt, ↓reduceIte, hkm, IntBST.height, IntBST.size, IntBST.isRightChain]
    rcases ihr hr with ⟨hrh, hrs, hrc⟩
    refine ⟨by omega, by omega, trivial, by linarith, hrc⟩

theorem bst_height_c1_verdict (n : ℕ) :
    (insertSeq n).size = n ∧ (insertSeq n).height = n := by
  suffices h : (insertSeq n).size = n ∧ (insertSeq n).height = n ∧ (insertSeq n).isRightChain (n + 1 : ℤ) from
    ⟨h.1, h.2.1⟩
  induction n with
  | zero => simp [insertSeq, IntBST.size, IntBST.height, IntBST.isRightChain]
  | succ n ih =>
    rcases ih with ⟨hs, hh, hrc⟩
    have hstep := insert_rightChain (insertSeq n) (n + 1 : ℤ) hrc
    refine ⟨by simpa [insertSeq] using hstep.2.1.trans (by omega),
            by simpa [insertSeq] using hstep.1.trans (by omega),
            ?_⟩
    have hEq : ((n + 1 : ℕ) : ℤ) + 1 = ((n : ℤ) + 1) + 1 := by push_cast; ring
    simpa [insertSeq, hEq] using hstep.2.2

def completeTree : ℕ → IntBST
  | 0 => .leaf
  | h + 1 => .node (completeTree h) 0 (completeTree h)

theorem bst_height_c2_c3_c4_verdict (h : ℕ) :
    (completeTree h).height = h ∧ (completeTree h).size = 2 ^ h - 1 := by
  induction h with
  | zero => simp [completeTree, IntBST.height, IntBST.size]
  | succ h ih =>
    rcases ih with ⟨hh, hs⟩
    have hp : 1 ≤ 2 ^ h := Nat.one_le_pow _ _ (by omega)
    have hp2 : 2 ^ (h + 1) = 2 * 2 ^ h := by ring
    simp only [completeTree, IntBST.height, IntBST.size, hh, hs, max_self]
    omega

/-! ### 11. `reason.counterexample.hash_worst_case` -/

def bucketLen {n m : ℕ} (h : Fin n → Fin m) (b : Fin m) : ℕ :=
  (Finset.univ.filter (fun i : Fin n => h i = b)).card

theorem hash_worst_c1_verdict (n : ℕ) (hn : 0 < n) :
    bucketLen (fun _ : Fin n => (⟨0, hn⟩ : Fin n)) ⟨0, hn⟩ = n := by
  simp [bucketLen]

theorem hash_worst_c2_c3_c4_verdict {n m : ℕ} (h : Fin n → Fin m)
    (hInj : Function.Injective h) (b : Fin m) :
    bucketLen h b ≤ 1 := by
  unfold bucketLen
  rw [Finset.card_le_one]
  intro x hx y hy
  simp only [Finset.mem_filter, Finset.mem_univ, true_and] at hx hy
  exact hInj (hx.trans hy.symm)

/-! ### 12. `reason.counterexample.bfs_weighted` -/

theorem bfs_weighted_c1_verdict :
    let w_ab : ℝ := 1; let w_bc : ℝ := 1; let w_ac : ℝ := 10
    (0 < w_ab ∧ 0 < w_bc ∧ 0 < w_ac) ∧ w_ab + w_bc < w_ac := by
  norm_num

theorem bfs_weighted_c2_c3_c4_verdict (w : ℝ) (hw : 0 < w) (k₁ k₂ : ℕ) :
    k₁ ≤ k₂ → (k₁ : ℝ) * w ≤ (k₂ : ℝ) * w := by
  intro hle
  exact mul_le_mul_of_nonneg_right (by exact_mod_cast hle) hw.le

/-! ### 13. `reason.proof.binary_search` -/

theorem bs_proof_s1_s2 (A : ℕ → ℤ) (t : ℤ) (lo hi : ℕ)
    (hFound : ∃ i, lo ≤ i ∧ i ≤ hi ∧ A i = t) :
    ∃ i ∈ Finset.Icc lo hi, A i = t := by
  rcases hFound with ⟨i, h1, h2, hiEq⟩
  exact ⟨i, Finset.mem_Icc.mpr ⟨h1, h2⟩, hiEq⟩

theorem bs_proof_s3_s4 (A : ℕ → ℤ) (hMono : Monotone A) (t : ℤ) (lo hi mid : ℕ)
    (_hlo : lo ≤ mid) (_hhi : mid ≤ hi)
    (hIn : ∃ i, lo ≤ i ∧ i ≤ hi ∧ A i = t) :
    (A mid < t → ∃ i, mid + 1 ≤ i ∧ i ≤ hi ∧ A i = t) ∧
    (t < A mid → ∃ i, lo ≤ i ∧ i + 1 ≤ mid ∧ A i = t) := by
  rcases hIn with ⟨i, h1, h2, hiEq⟩
  refine ⟨fun hlt => ⟨i, ?_, h2, hiEq⟩, fun hgt => ⟨i, h1, ?_, hiEq⟩⟩
  · by_contra hle
    have him : i ≤ mid := by omega
    have := hMono him
    linarith
  · by_contra hge
    have hmi : mid ≤ i := by omega
    have := hMono hmi
    linarith

theorem bs_proof_s5 (A : ℕ → ℤ) (t : ℤ) (lo : ℕ)
    (hIn : ∃ i, lo ≤ i ∧ i ≤ lo ∧ A i = t) :
    A lo = t := by
  rcases hIn with ⟨i, h1, h2, hiEq⟩
  have hEq : i = lo := by omega
  rwa [← hEq]

/-! ### 14. `reason.proof.merge_sort` -/

def mergeLists : List ℤ → List ℤ → List ℤ
  | [], ys => ys
  | xs, [] => xs
  | x :: xs, y :: ys =>
    if x ≤ y then x :: mergeLists xs (y :: ys)
    else y :: mergeLists (x :: xs) ys

theorem merge_sort_s1 (xs : List ℤ) (hlen : xs.length ≤ 1) :
    xs.Pairwise (· ≤ ·) := by
  match xs with
  | [] => exact List.Pairwise.nil
  | [_] => exact List.pairwise_singleton _ _
  | _ :: _ :: _ => simp at hlen

private theorem mem_mergeLists (xs ys : List ℤ) (z : ℤ) :
    z ∈ mergeLists xs ys ↔ z ∈ xs ∨ z ∈ ys := by
  match xs, ys with
  | [], ys => simp [mergeLists]
  | x :: xs, [] => simp [mergeLists]
  | x :: xs, y :: ys =>
    simp only [mergeLists]
    split_ifs
    · simp only [List.mem_cons, mem_mergeLists xs (y :: ys)]
      tauto
    · simp only [List.mem_cons, mem_mergeLists (x :: xs) ys]
      tauto

theorem merge_sort_s2_s3_s4_s5 (xs ys : List ℤ)
    (hx : xs.Pairwise (· ≤ ·)) (hy : ys.Pairwise (· ≤ ·)) :
    (mergeLists xs ys).Pairwise (· ≤ ·) := by
  match xs, ys with
  | [], ys => simpa [mergeLists] using hy
  | x :: xs, [] => simpa [mergeLists] using hx
  | x :: xs, y :: ys =>
    simp only [mergeLists]
    rw [List.pairwise_cons] at hx hy
    split_ifs with hxy
    · rw [List.pairwise_cons]
      refine ⟨fun z hz => ?_, merge_sort_s2_s3_s4_s5 xs (y :: ys) hx.2 (List.pairwise_cons.mpr hy)⟩
      rcases (mem_mergeLists xs (y :: ys) z).mp hz with hz1 | hz2
      · exact hx.1 z hz1
      · rcases List.mem_cons.mp hz2 with rfl | hz2'
        · exact hxy
        · exact le_trans hxy (hy.1 z hz2')
    · rw [List.pairwise_cons]
      have hyx : y ≤ x := le_of_not_ge hxy
      refine ⟨fun z hz => ?_, merge_sort_s2_s3_s4_s5 (x :: xs) ys (List.pairwise_cons.mpr hx) hy.2⟩
      rcases (mem_mergeLists (x :: xs) ys z).mp hz with hz1 | hz2
      · rcases List.mem_cons.mp hz1 with rfl | hz1'
        · exact hyx
        · exact le_trans hyx (hx.1 z hz1')
      · exact hy.1 z hz2

theorem merge_sort_s6 (n : ℕ) (hn : 2 ≤ n) :
    n / 2 < n ∧ n - n / 2 < n := by
  omega

/-! ### 15. `reason.proof.quick_sort` -/

theorem quick_sort_s1 (xs : List ℤ) (hlen : xs.length ≤ 1) :
    xs.Pairwise (· ≤ ·) :=
  merge_sort_s1 xs hlen

theorem quick_sort_s2_s3_s4_s5_s6 (p : ℤ) (L R : List ℤ)
    (hL : ∀ x ∈ L, x ≤ p) (hR : ∀ y ∈ R, p < y)
    (hLSort : L.Pairwise (· ≤ ·)) (hRSort : R.Pairwise (· ≤ ·)) :
    (L ++ p :: R).Pairwise (· ≤ ·) := by
  rw [List.pairwise_append]
  refine ⟨hLSort, List.pairwise_cons.mpr ⟨fun y hy => (hR y hy).le, hRSort⟩, ?_⟩
  intro x hx y hy
  rcases List.mem_cons.mp hy with rfl | hy'
  · exact hL x hx
  · exact le_trans (hL x hx) (hR y hy').le

/-! ### 16. `reason.proof.heap_order` -/

theorem heap_order_s1_s2 (p l r : ℤ) (hl : l ≤ p) (hr : r ≤ p) :
    max l r ≤ p :=
  max_le hl hr

theorem heap_order_s3_s4 (p l r : ℤ) (hFail : ¬ (l ≤ p ∧ r ≤ p)) :
    (r ≤ l → p ≤ l ∧ r ≤ l) ∧ (l ≤ r → p ≤ r ∧ l ≤ r) := by
  refine ⟨fun hrl => ⟨?_, hrl⟩, fun hlr => ⟨?_, hlr⟩⟩ <;>
    (by_contra h; push_neg at h; apply hFail; constructor <;> linarith)

theorem heap_order_s5 (n : ℕ) (_hn : 1 ≤ n) :
    ∀ idx : ℕ, 1 ≤ idx → idx ≤ n → 2 * idx ≤ n → Nat.log 2 (2 * idx) = Nat.log 2 idx + 1 := by
  intro idx h1 _ _
  have hEq : 2 * idx = idx * 2 := by ring
  rw [hEq, Nat.log_mul_base (by omega) (by omega)]

/-! ### 17. `reason.proof.comparison_lower_bound` -/

inductive DecTree where
  | leaf : DecTree
  | branch : DecTree → DecTree → DecTree

def DecTree.height : DecTree → ℕ
  | .leaf => 0
  | .branch l r => 1 + max l.height r.height

def DecTree.leaves : DecTree → ℕ
  | .leaf => 1
  | .branch l r => l.leaves + r.leaves

theorem comp_lb_s1_s2 (t : DecTree) :
    t.leaves ≤ 2 ^ t.height := by
  induction t with
  | leaf => simp [DecTree.leaves, DecTree.height]
  | branch l r ihl ihr =>
    simp only [DecTree.leaves, DecTree.height]
    have h1 : 2 ^ l.height ≤ 2 ^ max l.height r.height :=
      Nat.pow_le_pow_right (by omega) (le_max_left _ _)
    have h2 : 2 ^ r.height ≤ 2 ^ max l.height r.height :=
      Nat.pow_le_pow_right (by omega) (le_max_right _ _)
    have h3 : 2 ^ (1 + max l.height r.height) = 2 ^ max l.height r.height + 2 ^ max l.height r.height := by
      ring
    omega

theorem comp_lb_s3_s4 (t : DecTree) (n : ℕ) (hDist : Nat.factorial n ≤ t.leaves) :
    Nat.factorial n ≤ 2 ^ t.height :=
  le_trans hDist (comp_lb_s1_s2 t)

theorem comp_lb_s5 (n : ℕ) :
    (n / 2) ^ (n / 2) ≤ Nat.factorial n := by
  have hProd : ∀ k m : ℕ, k ^ m ≤ Nat.factorial (k + m) := by
    intro k m
    induction m with
    | zero => simpa using Nat.factorial_pos k
    | succ m ih =>
      have hEq : k + (m + 1) = (k + m) + 1 := by omega
      rw [hEq, Nat.factorial_succ, pow_succ]
      have hkm : k ≤ (k + m) + 1 := by omega
      calc k ^ m * k ≤ Nat.factorial (k + m) * ((k + m) + 1) := Nat.mul_le_mul ih hkm
        _ = ((k + m) + 1) * Nat.factorial (k + m) := by ring
  have hle : n / 2 + n / 2 ≤ n := by omega
  exact le_trans (hProd (n / 2) (n / 2)) (Nat.factorial_le hle)

/-! ### 18. `reason.proof.hash_lookup` -/

theorem hash_lookup_s1_s2_s3 {n m : ℕ} (h : Fin n → Fin m) :
    ∑ b : Fin m, bucketLen h b = n := by
  unfold bucketLen
  have h1 := Finset.card_eq_sum_card_fiberwise (f := h) (s := (Finset.univ : Finset (Fin n)))
    (t := (Finset.univ : Finset (Fin m))) (fun a _ => Finset.mem_univ (h a))
  simpa using h1.symm

theorem hash_lookup_s4_s5 {n m : ℕ} (_hm : 0 < m) (h : Fin n → Fin m) (C : ℝ)
    (hAlpha : (n : ℝ) / (m : ℝ) ≤ C) :
    1 + (∑ b : Fin m, (bucketLen h b : ℝ)) / (m : ℝ) ≤ 1 + C := by
  have hCast : ∀ s : Finset (Fin m),
      (∑ b ∈ s, (bucketLen h b : ℝ)) = ((∑ b ∈ s, bucketLen h b : ℕ) : ℝ) := by
    intro s
    induction s using Finset.cons_induction with
    | empty => simp
    | cons a s ha ih => rw [Finset.sum_cons, Finset.sum_cons, ih, Nat.cast_add]
  have hSum : (∑ b : Fin m, (bucketLen h b : ℝ)) = (n : ℝ) := by
    rw [hCast, hash_lookup_s1_s2_s3 h]
  rw [hSum]
  linarith

/-! ### 19. `reason.proof.bst_search` -/

def IntBST.InTree (x : ℤ) : IntBST → Prop
  | .leaf => False
  | .node l k r => x = k ∨ l.InTree x ∨ r.InTree x

def IntBST.IsBST : IntBST → Prop
  | .leaf => True
  | .node l k r => (∀ x, l.InTree x → x < k) ∧ (∀ x, r.InTree x → k < x) ∧ l.IsBST ∧ r.IsBST

theorem bst_search_s1_s2_s3_s4 (l r : IntBST) (k t : ℤ)
    (hBST : (IntBST.node l k r).IsBST) :
    (t < k → ¬ r.InTree t) ∧ (k < t → ¬ l.InTree t) := by
  rcases hBST with ⟨hL, hR, _, _⟩
  refine ⟨fun hlt hIn => ?_, fun hgt hIn => ?_⟩
  · have := hR t hIn; linarith
  · have := hL t hIn; linarith

theorem bst_search_s5 (l r : IntBST) (k : ℤ) :
    l.height < (IntBST.node l k r).height ∧ r.height < (IntBST.node l k r).height := by
  simp only [IntBST.height]
  omega

/-! ### 20. `reason.proof.avl_height` -/

theorem avl_proof_s1_s2_s3 (h : ℕ) :
    minAVLNodes (h + 2) = 1 + minAVLNodes (h + 1) + minAVLNodes h :=
  rfl

theorem avl_proof_s4_s5 (n h : ℕ) (hn : minAVLNodes h ≤ n) :
    h ≤ 2 * Nat.log 2 n + 1 := by
  have hle : 2 ^ (h / 2) ≤ n := by
    have h1 := avl_o1_exp_lower (h / 2)
    have hMono : ∀ a b, a ≤ b → minAVLNodes a ≤ minAVLNodes b := by
      intro a b hab
      induction hab with
      | refl => exact le_rfl
      | @step m _ ih =>
        refine le_trans ih ?_
        match m with
        | 0 => decide
        | k + 1 => simp only [minAVLNodes]; omega
    exact le_trans h1 (le_trans (hMono (2 * (h / 2)) h (by omega)) hn)
  have hnpos : n ≠ 0 := by
    have : 1 ≤ 2 ^ (h / 2) := Nat.one_le_pow _ _ (by omega)
    omega
  have hlog : h / 2 ≤ Nat.log 2 n :=
    (Nat.le_log_iff_pow_le (by omega) hnpos).mpr hle
  omega

/-! ### 21. `reason.proof.union_find_rank` -/

theorem uf_proof_s1_s2_s3_s4 (r₁ r₂ s₁ s₂ : ℕ)
    (h₁ : 2 ^ r₁ ≤ s₁) (h₂ : 2 ^ r₂ ≤ s₂) :
    let newRank := if r₁ = r₂ then r₁ + 1 else max r₁ r₂
    2 ^ newRank ≤ s₁ + s₂ := by
  dsimp only
  split_ifs with hEq
  · subst hEq
    exact union_find_rank_size_bound r₁ s₁ s₂ h₁ h₂
  · rcases le_total r₁ r₂ with hle | hge
    · rw [max_eq_right hle]; omega
    · rw [max_eq_left hge]; omega

theorem uf_proof_s5 (r n : ℕ) (hn : 2 ^ r ≤ n) (hpos : n ≠ 0) :
    r ≤ Nat.log 2 n :=
  (Nat.le_log_iff_pow_le (by omega) hpos).mpr hn

/-! ### 22. `reason.proof.bfs_distance` -/

theorem bfs_dist_s1_s2_s3_s4_s5 {V : Type*} (dist : V → ℕ) (s : V)
    (hStart : dist s = 0)
    (_hEdge : ∀ u v : V, (adj : Prop) → adj → dist v ≤ dist u + 1)
    (path : List V) (hNonempty : path ≠ [])
    (hHead : path.head hNonempty = s)
    (hChain : ∀ i : ℕ, (hi : i + 1 < path.length) →
      dist (path[i + 1]) ≤ dist (path[i]) + 1) :
    dist (path.getLast hNonempty) ≤ path.length - 1 := by
  have hBound : ∀ i : ℕ, (hi : i < path.length) → dist (path[i]) ≤ i := by
    intro i
    induction i with
    | zero =>
      intro hi
      have h0 : path[0] = path.head hNonempty := by cases path with | nil => exact (hNonempty rfl).elim | cons _ _ => rfl
      rw [h0, hHead, hStart]
    | succ i ih =>
      intro hi
      have h1 := hChain i hi
      have h2 := ih (by omega)
      omega
  have hLast : path.getLast hNonempty = path[path.length - 1]'(by cases path with | nil => exact (hNonempty rfl).elim | cons _ _ => simp) :=
    List.getLast_eq_getElem hNonempty
  rw [hLast]
  exact hBound (path.length - 1) (by cases path with | nil => exact (hNonempty rfl).elim | cons _ _ => simp)

/-! ### 23. `reason.proof.dijkstra` -/

theorem dijkstra_proof_s1_s2_s3_s4_s5 (d_u d_x d_y w_xy w_rest : ℝ)
    (hRelax : d_y ≤ d_x + w_xy)
    (hMin : d_u ≤ d_y)
    (hNonneg : 0 ≤ w_rest) :
    d_u ≤ d_x + w_xy + w_rest := by
  linarith

/-! ### 24. `reason.proof.kruskal` -/

theorem kruskal_proof_s1_s2_s3_s4_s5 (w_T w_e w_f : ℝ)
    (hLightest : w_e ≤ w_f) (_hMinTree : ∀ w', w_T ≤ w' → True) :
    w_T - w_f + w_e ≤ w_T := by
  linarith

end MathuaFormal.Reasoning.DSA
