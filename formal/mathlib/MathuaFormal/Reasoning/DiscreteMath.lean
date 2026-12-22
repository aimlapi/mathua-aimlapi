/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 2 formal verification of the 15 remaining Discrete Mathematics Reasoning Lab
exercises (`internal/reasoning/catalogue_discrete_math.go`; the 3 induction smoke
exercises are already verified in `MathuaCore.Smoke.Reasoning`).
-/
import Mathlib.Data.Nat.Prime.Basic
import Mathlib.Data.Fintype.Pigeonhole
import Mathlib.Data.Fintype.Card
import Mathlib.Data.Finset.Card
import Mathlib.Data.Real.Basic
import Mathlib.Combinatorics.SimpleGraph.Basic
import Mathlib.Combinatorics.SimpleGraph.Acyclic
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.Ring
import Mathlib.Tactic.NormNum

open Set Finset

namespace MathuaFormal.Reasoning.DiscreteMath

/-! ### 1. `reason.assumption.strong_induction` -/

theorem strong_induction_sound (n₀ : ℕ) (P : ℕ → Prop)
    (hBase : P n₀)
    (hStep : ∀ k ≥ n₀, (∀ m, n₀ ≤ m → m ≤ k → P m) → P (k + 1)) :
    ∀ n ≥ n₀, P n := by
  intro n
  refine Nat.strong_induction_on n ?_
  intro n ih hn
  by_cases hEq : n = n₀
  · subst hEq; exact hBase
  · have hgt : n₀ < n := lt_of_le_of_ne hn (Ne.symm hEq)
    obtain ⟨k, rfl⟩ : ∃ k, n = k + 1 := ⟨n - 1, by omega⟩
    have hk : n₀ ≤ k := by omega
    refine hStep k hk ?_
    intro m hmn hmk
    exact ih m (by omega) hmn

theorem strong_induction_o1_necessary :
    ∃ (n₀ : ℕ) (P : ℕ → Prop),
      (∀ k ≥ n₀, (∀ m, n₀ ≤ m → m ≤ k → P m) → P (k + 1)) ∧
      ¬ ∀ n ≥ n₀, P n := by
  refine ⟨1, fun _ => False, ?_, ?_⟩
  · intro k hk hAll
    exact hAll 1 le_rfl hk
  · intro hAll
    exact hAll 1 le_rfl

theorem strong_induction_o2_necessary :
    ∃ (P : ℕ → Prop), P 0 ∧ ¬ ∀ n, P n :=
  ⟨fun n => n = 0, rfl, fun h => by have := h 1; omega⟩

theorem strong_induction_o3_necessary :
    ∃ (P : ℤ → Prop), P 0 ∧
      (∀ k : ℤ, (∀ m : ℤ, m ≤ k → P m) → P (k + 1)) ∧
      ¬ ∀ z : ℤ, P z := by
  refine ⟨fun z => 0 ≤ z, le_rfl, ?_, ?_⟩
  · intro k hAll
    have hNeg : 0 ≤ min k (-1) := hAll (min k (-1)) (min_le_left _ _)
    have hLe : min k (-1) ≤ -1 := min_le_right _ _
    linarith
  · intro hAll
    have h := hAll (-1)
    linarith

theorem strong_induction_o4_o5_irrelevant :
    (∀ P : ℕ → Prop, P 0 → P 1 → (∀ k ≥ 1, (∀ m ≤ k, P m) → P (k + 1)) → ∀ n, P n) ∧
    (∃ f : ℕ → ℕ, (∀ n, f n = n % 2) ∧ ¬ Monotone f) := by
  refine ⟨?_, ⟨fun n => n % 2, fun _ => rfl, ?_⟩⟩
  · intro P h0 h1 hStep n
    refine Nat.strong_induction_on n ?_
    intro n ih
    match n with
    | 0 => exact h0
    | 1 => exact h1
    | k + 2 => exact hStep (k + 1) (by omega) (fun m hm => ih m (by omega))
  · intro hM
    have := hM (show 1 ≤ 2 by omega)
    dsimp only at this
    omega

/-! ### 2. `reason.counterexample.infinitely_often` -/

def InfOftenHyp (P : ℕ → Prop) : Prop := {n : ℕ | 0 < n ∧ P n}.Infinite
def InfOftenConcl (P : ℕ → Prop) : Prop := ∀ n : ℕ, 0 < n → P n

theorem infinitely_often_o1_verdict :
    InfOftenHyp Even ∧ ¬ InfOftenConcl Even := by
  refine ⟨?_, ?_⟩
  · refine Set.infinite_of_injective_forall_mem (f := fun k : ℕ => 2 * (k + 1)) ?_ ?_
    · intro a b h; dsimp only at h; omega
    · intro k; exact ⟨by dsimp only; omega, ⟨k + 1, by dsimp only; ring⟩⟩
  · intro hAll
    rcases hAll 1 (by omega) with ⟨k, hk⟩
    omega

theorem infinitely_often_o2_verdict :
    InfOftenHyp (fun _ => True) ∧ InfOftenConcl (fun _ => True) := by
  refine ⟨?_, fun _ _ => trivial⟩
  refine Set.infinite_of_injective_forall_mem (f := fun k : ℕ => k + 1) ?_ ?_
  · intro a b h; dsimp only at h; omega
  · intro k; exact ⟨by dsimp only; omega, trivial⟩

theorem infinitely_often_o3_verdict :
    ¬ InfOftenHyp (fun _ => False) ∧ ¬ InfOftenConcl (fun _ => False) := by
  refine ⟨?_, fun h => h 1 (by omega)⟩
  have hEmpty : {n : ℕ | 0 < n ∧ False} = ∅ := by ext n; simp
  rw [InfOftenHyp, hEmpty]
  exact Set.finite_empty.not_infinite

theorem infinitely_often_o4_verdict :
    ¬ InfOftenHyp (fun n => n = 1 ∨ n = 2 ∨ n = 3) ∧
    ¬ InfOftenConcl (fun n => n = 1 ∨ n = 2 ∨ n = 3) := by
  refine ⟨?_, ?_⟩
  · intro hInf
    have hSub : {n : ℕ | 0 < n ∧ (n = 1 ∨ n = 2 ∨ n = 3)} ⊆ ({1, 2, 3} : Set ℕ) := by
      intro n hn
      rcases hn.2 with rfl | rfl | rfl <;> simp
    exact hInf ((Set.toFinite ({1, 2, 3} : Set ℕ)).subset hSub)
  · intro hAll
    have h4 := hAll 4 (by omega)
    omega

/-! ### 3. `reason.proof.prime_factorization` -/

def HasPrimeFactorization (n : ℕ) : Prop :=
  ∃ L : List ℕ, (∀ p ∈ L, Nat.Prime p) ∧ L.prod = n

theorem prime_fact_s1 : HasPrimeFactorization 2 :=
  ⟨[2], by simp [Nat.prime_two], by simp⟩

theorem prime_fact_s2_s3 (k : ℕ) (hp : Nat.Prime (k + 1)) :
    HasPrimeFactorization (k + 1) :=
  ⟨[k + 1], by simp [hp], by simp⟩

theorem prime_fact_s4 (k : ℕ) (hk : 1 ≤ k) (hNotPrime : ¬ Nat.Prime (k + 1)) :
    ∃ a b : ℕ, 2 ≤ a ∧ a ≤ k ∧ 2 ≤ b ∧ b ≤ k ∧ a * b = k + 1 := by
  have hne1 : k + 1 ≠ 1 := by omega
  have hge2 : 2 ≤ k + 1 := by omega
  have hp := Nat.minFac_prime hne1
  let a := (k + 1).minFac
  have ha_ge : 2 ≤ a := hp.two_le
  have hdvd : a ∣ k + 1 := Nat.minFac_dvd (k + 1)
  rcases hdvd with ⟨b, hb⟩
  have ha_ne : a ≠ k + 1 := by
    intro hEq
    rw [← hEq] at hNotPrime
    exact hNotPrime hp
  have ha_le : a ≤ k := by
    have hle := Nat.minFac_le (by omega : 0 < k + 1)
    omega
  have hb_ge : 2 ≤ b := by
    by_contra hlt
    have hb01 : b = 0 ∨ b = 1 := by omega
    rcases hb01 with rfl | rfl
    · simp at hb
    · simp at hb; omega
  have hb_le : b ≤ k := by nlinarith
  exact ⟨a, b, ha_ge, ha_le, hb_ge, hb_le, hb.symm⟩

theorem prime_fact_s5 (a b : ℕ)
    (ha : HasPrimeFactorization a) (hb : HasPrimeFactorization b) :
    HasPrimeFactorization (a * b) := by
  rcases ha with ⟨La, hLa, rfl⟩
  rcases hb with ⟨Lb, hLb, rfl⟩
  refine ⟨La ++ Lb, ?_, List.prod_append⟩
  intro p hp
  rcases List.mem_append.mp hp with h | h
  · exact hLa p h
  · exact hLb p h

theorem prime_fact_s6 : ∀ n ≥ 2, HasPrimeFactorization n := by
  intro n
  refine Nat.strong_induction_on n ?_
  intro n ih hn
  by_cases h2 : n = 2
  · subst h2; exact prime_fact_s1
  · obtain ⟨k, rfl⟩ : ∃ k, n = k + 1 := ⟨n - 1, by omega⟩
    by_cases hp : Nat.Prime (k + 1)
    · exact prime_fact_s2_s3 k hp
    · rcases prime_fact_s4 k (by omega) hp with ⟨a, b, ha2, hak, hb2, hbk, hab⟩
      rw [← hab]
      exact prime_fact_s5 a b (ih a (by omega) ha2) (ih b (by omega) hb2)

/-! ### 4. `reason.assumption.pigeonhole` -/

theorem pigeonhole_sound {α β : Type*} [Fintype α] [Fintype β]
    (f : α → β) (hgt : Fintype.card β < Fintype.card α) :
    ∃ x y : α, x ≠ y ∧ f x = f y :=
  Fintype.exists_ne_map_eq_of_card_lt f hgt

theorem pigeonhole_o1_necessary :
    Fintype.card (Fin 3) = Fintype.card (Fin 3) ∧
    ¬ ∃ x y : Fin 3, x ≠ y ∧ id x = id y :=
  ⟨rfl, by rintro ⟨x, y, hne, heq⟩; exact hne heq⟩

theorem pigeonhole_o2_necessary :
    ∃ (R : Fin 3 → Fin 2 → Prop),
      (∀ i j b, R i b → R j b → i = j) ∧
      (∃ i, ∀ b, ¬ R i b) := by
  refine ⟨fun i b => i.val = b.val, ?_, ⟨2, fun b h => by omega⟩⟩
  intro i j b hi hj
  exact Fin.ext (hi.trans hj.symm)

theorem pigeonhole_o3_o4_o5_irrelevant :
    let f : Fin 3 → Fin 2 := fun _ => 0
    (∃ x y : Fin 3, x ≠ y ∧ f x = f y) ∧ (∃ b : Fin 2, ∀ x, f x ≠ b) :=
  ⟨⟨0, 1, by decide, rfl⟩, ⟨1, fun _ h => by simp at h⟩⟩

/-! ### 5. `reason.counterexample.pigeonhole_twelve` -/

def PigeonTwelveHyp (n : ℕ) : Prop := n = 12
def PigeonTwelveConcl {n : ℕ} (f : Fin n → Fin 12) : Prop :=
  ∃ i j : Fin n, i ≠ j ∧ f i = f j

theorem pigeonhole_twelve_o1_verdict :
    PigeonTwelveHyp 12 ∧ ¬ PigeonTwelveConcl (id : Fin 12 → Fin 12) :=
  ⟨rfl, by rintro ⟨i, j, hne, heq⟩; exact hne heq⟩

theorem pigeonhole_twelve_o2_verdict :
    ¬ PigeonTwelveHyp 13 ∧ ∀ f : Fin 13 → Fin 12, PigeonTwelveConcl f :=
  ⟨by simp [PigeonTwelveHyp], fun f => Fintype.exists_ne_map_eq_of_card_lt f (by simp)⟩

theorem pigeonhole_twelve_o3_verdict :
    ¬ PigeonTwelveHyp 5 ∧ PigeonTwelveConcl (fun _ : Fin 5 => (0 : Fin 12)) :=
  ⟨by simp [PigeonTwelveHyp], ⟨0, 1, by decide, rfl⟩⟩

theorem pigeonhole_twelve_o4_verdict :
    PigeonTwelveHyp 12 ∧ PigeonTwelveConcl (fun _ : Fin 12 => (0 : Fin 12)) :=
  ⟨rfl, ⟨0, 1, by decide, rfl⟩⟩

/-! ### 6. `reason.proof.pigeonhole_count` -/

theorem pigeonhole_count_s1_s2_s3 (n : ℕ) (f : Fin (n + 1) → Fin n)
    (hInj : Function.Injective f) :
    (Finset.univ.image f).card = n + 1 ∧ (Finset.univ.image f).card ≤ n := by
  refine ⟨?_, ?_⟩
  · rw [Finset.card_image_of_injective _ hInj, Finset.card_univ, Fintype.card_fin]
  · calc (Finset.univ.image f).card
        ≤ (Finset.univ : Finset (Fin n)).card := Finset.card_le_card (Finset.subset_univ _)
      _ = n := by simp

theorem pigeonhole_count_s4 (n : ℕ) : ¬ (n + 1 ≤ n) := by omega

theorem pigeonhole_count_s5 (n : ℕ) (f : Fin (n + 1) → Fin n) :
    ∃ i j : Fin (n + 1), i ≠ j ∧ f i = f j := by
  by_contra hNo
  push_neg at hNo
  have hInj : Function.Injective f := fun i j hEq => by
    by_contra hne
    exact hNo i j hne hEq
  rcases pigeonhole_count_s1_s2_s3 n f hInj with ⟨hEq, hLe⟩
  exact pigeonhole_count_s4 n (hEq ▸ hLe)

/-! ### 7. `reason.assumption.equivalence_relation` -/

theorem equiv_rel_sound {α : Type*} (R : α → α → Prop)
    (hRefl : Reflexive R) (hSymm : Symmetric R) (hTrans : Transitive R) :
    Equivalence R :=
  ⟨hRefl, @hSymm, @hTrans⟩

theorem equiv_rel_o1_necessary :
    Symmetric (fun _ _ : Bool => False) ∧
    Transitive (fun _ _ : Bool => False) ∧
    ¬ Equivalence (fun _ _ : Bool => False) :=
  ⟨fun _ _ h => h, fun _ _ _ h _ => h.elim, fun h => h.refl true⟩

theorem equiv_rel_o2_necessary :
    Reflexive (fun a b : ℕ => a ≤ b) ∧
    Transitive (fun a b : ℕ => a ≤ b) ∧
    ¬ Equivalence (fun a b : ℕ => a ≤ b) :=
  ⟨fun _ => le_rfl, fun _ _ _ => le_trans,
   fun h => by have := h.symm (show 0 ≤ 1 by omega); omega⟩

private def nearRel (x y : Fin 3) : Prop :=
  x = y ∨ (x = 0 ∧ y = 1) ∨ (x = 1 ∧ y = 0) ∨ (x = 1 ∧ y = 2) ∨ (x = 2 ∧ y = 1)

theorem equiv_rel_o3_necessary :
    Reflexive nearRel ∧ Symmetric nearRel ∧ ¬ Equivalence nearRel := by
  refine ⟨fun x => Or.inl rfl, ?_, ?_⟩
  · intro x y h
    rcases h with rfl | ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩ <;> simp [nearRel]
  · intro hEq
    have h02 : nearRel 0 2 := hEq.trans (Or.inr (Or.inl ⟨rfl, rfl⟩)) (Or.inr (Or.inr (Or.inr (Or.inl ⟨rfl, rfl⟩))))
    rcases h02 with h | ⟨_, h⟩ | ⟨h, _⟩ | ⟨h, _⟩ | ⟨h, _⟩ <;> simp at h

theorem equiv_rel_o4_irrelevant :
    (Equivalence (fun _ _ : Bool => True) ∧ ¬ Std.Antisymm (fun _ _ : Bool => True)) ∧
    (Std.Antisymm (fun a b : ℕ => a ≤ b) ∧ ¬ Equivalence (fun a b : ℕ => a ≤ b)) := by
  refine ⟨⟨⟨fun _ => trivial, fun _ => trivial, fun _ _ => trivial⟩, ?_⟩,
    ⟨⟨fun _ _ => le_antisymm⟩, equiv_rel_o2_necessary.2.2⟩⟩
  intro hAnti
  have : true = false := hAnti.antisymm true false trivial trivial
  simp at this

theorem equiv_rel_o5_sufficient :
    (∀ (α : Type*), Equivalence (fun _ _ : α => True)) ∧
    (Equivalence (Eq : Bool → Bool → Prop) ∧ ¬ ∀ x y : Bool, x = y) :=
  ⟨fun _ => ⟨fun _ => trivial, fun _ => trivial, fun _ _ => trivial⟩,
   ⟨eq_equivalence, fun h => by have := h true false; simp at this⟩⟩

/-! ### 8. `reason.counterexample.symmetric_transitive` -/

def SymmTransHyp {α : Type*} (R : α → α → Prop) : Prop := Symmetric R ∧ Transitive R

theorem symm_trans_o1_verdict :
    SymmTransHyp (fun _ _ : Bool => False) ∧ ¬ Reflexive (fun _ _ : Bool => False) :=
  ⟨⟨fun _ _ h => h, fun _ _ _ h _ => h.elim⟩, fun h => h true⟩

theorem symm_trans_o2_verdict :
    SymmTransHyp (Eq : Bool → Bool → Prop) ∧ Reflexive (Eq : Bool → Bool → Prop) :=
  ⟨⟨fun _ _ h => h.symm, fun _ _ _ => Eq.trans⟩, fun _ => rfl⟩

theorem symm_trans_o3_verdict :
    ¬ SymmTransHyp (fun a b : ℝ => a ≤ b) ∧ Reflexive (fun a b : ℝ => a ≤ b) :=
  ⟨fun h => by have := h.1 (show (0 : ℝ) ≤ 1 by norm_num); linarith, fun _ => le_rfl⟩

theorem symm_trans_o4_verdict :
    SymmTransHyp (fun _ _ : Bool => True) ∧ Reflexive (fun _ _ : Bool => True) :=
  ⟨⟨fun _ _ _ => trivial, fun _ _ _ _ _ => trivial⟩, fun _ => trivial⟩

/-! ### 9. `reason.proof.classes_partition` -/

def eqClass {α : Type*} (R : α → α → Prop) (x : α) : Set α := {y | R x y}

theorem classes_part_s1 {α : Type*} (R : α → α → Prop) (hR : Reflexive R) (x : α) :
    x ∈ eqClass R x :=
  hR x

theorem classes_part_s2 {α : Type*} (R : α → α → Prop) (hS : Symmetric R) (x y : α) :
    y ∈ eqClass R x ↔ x ∈ eqClass R y :=
  ⟨fun h => hS h, fun h => hS h⟩

theorem classes_part_s3 {α : Type*} (R : α → α → Prop) (hE : Equivalence R) (x y z : α)
    (hzx : z ∈ eqClass R x) (hzy : z ∈ eqClass R y) :
    eqClass R x = eqClass R y := by
  ext w
  constructor
  · intro hwx
    exact hE.trans hzy (hE.trans (hE.symm hzx) hwx)
  · intro hwy
    exact hE.trans hzx (hE.trans (hE.symm hzy) hwy)

theorem classes_part_s4_s5 {α : Type*} (R : α → α → Prop) (hE : Equivalence R) :
    (∀ x, x ∈ eqClass R x) ∧
    (∀ x y, eqClass R x = eqClass R y ∨ Disjoint (eqClass R x) (eqClass R y)) := by
  refine ⟨fun x => classes_part_s1 R hE.refl x, ?_⟩
  intro x y
  by_cases hInter : ∃ z, z ∈ eqClass R x ∧ z ∈ eqClass R y
  · rcases hInter with ⟨z, hzx, hzy⟩
    exact Or.inl (classes_part_s3 R hE x y z hzx hzy)
  · refine Or.inr (Set.disjoint_left.mpr fun z hzx hzy => hInter ⟨z, hzx, hzy⟩)

/-! ### 10. `reason.assumption.bijection` -/

theorem bijection_sound {α β : Type*} (f : α → β)
    (hInj : Function.Injective f) (hSurj : Function.Surjective f) :
    Function.Bijective f :=
  ⟨hInj, hSurj⟩

theorem bijection_o1_necessary :
    Function.Surjective (fun n : ℕ => n / 2) ∧ ¬ Function.Bijective (fun n : ℕ => n / 2) := by
  refine ⟨fun k => ⟨2 * k, by dsimp only; omega⟩, fun hB => ?_⟩
  have hEq : (0 : ℕ) = 1 := hB.1 (show 0 / 2 = 1 / 2 by omega)
  omega

theorem bijection_o2_necessary :
    Function.Injective (fun n : ℕ => n + 1) ∧ ¬ Function.Bijective (fun n : ℕ => n + 1) := by
  refine ⟨fun _ _ h => by dsimp only at h; omega, fun hB => ?_⟩
  rcases hB.2 0 with ⟨k, hk⟩
  dsimp only at hk
  omega

theorem bijection_o3_necessary :
    ∃ R : Bool → Bool → Prop, ¬ ∀ a, ∃! b, R a b :=
  ⟨fun _ _ => True, fun h => by
    rcases h true with ⟨b, _, huniq⟩
    have ht : true = b := huniq true trivial
    have hf : false = b := huniq false trivial
    have : true = false := ht.trans hf.symm
    simp at this⟩

theorem bijection_o4_sufficient {α β : Type*} [Fintype α] [Fintype β]
    (f : α → β) (hCard : Fintype.card α = Fintype.card β) (hInj : Function.Injective f) :
    Function.Bijective f :=
  (Fintype.bijective_iff_injective_and_card f).mpr ⟨hInj, hCard⟩

theorem bijection_o4_unnecessary :
    Function.Bijective (id : ℕ → ℕ) ∧ Infinite ℕ :=
  ⟨Function.bijective_id, inferInstance⟩

theorem bijection_o5_irrelevant :
    (Function.Bijective (fun b : Bool => if b then (1 : Fin 2) else 0)) ∧
    (¬ Function.Bijective (fun _ : Bool => true)) := by
  refine ⟨⟨?_, ?_⟩, ?_⟩
  · intro a b h; cases a <;> cases b <;> simp at h ⊢
  · intro y; fin_cases y
    · exact ⟨false, rfl⟩
    · exact ⟨true, rfl⟩
  · intro hB
    have : true = false := hB.1 rfl
    simp at this

/-! ### 11. `reason.counterexample.injective_not_surjective` -/

private def posShift (n : {k : ℕ // 0 < k}) : {k : ℕ // 0 < k} := ⟨n.1 + 1, by omega⟩
private def posConstOne (_ : {k : ℕ // 0 < k}) : {k : ℕ // 0 < k} := ⟨1, by omega⟩
private def posPred (n : {k : ℕ // 0 < k}) : {k : ℕ // 0 < k} :=
  if h : 2 ≤ n.1 then ⟨n.1 - 1, by omega⟩ else ⟨1, by omega⟩

theorem inj_not_surj_o1_verdict :
    Function.Injective posShift ∧ ¬ Function.Surjective posShift := by
  refine ⟨fun a b h => Subtype.ext (by have := congrArg Subtype.val h; dsimp [posShift] at this; omega), ?_⟩
  intro hSurj
  rcases hSurj ⟨1, by omega⟩ with ⟨a, ha⟩
  have := congrArg Subtype.val ha
  dsimp [posShift] at this
  omega

theorem inj_not_surj_o2_verdict :
    Function.Injective (id : {k : ℕ // 0 < k} → {k : ℕ // 0 < k}) ∧
    Function.Surjective (id : {k : ℕ // 0 < k} → {k : ℕ // 0 < k}) :=
  ⟨Function.injective_id, Function.surjective_id⟩

theorem inj_not_surj_o3_verdict :
    ¬ Function.Injective posConstOne ∧ ¬ Function.Surjective posConstOne := by
  refine ⟨fun hInj => ?_, fun hSurj => ?_⟩
  · have h := congrArg Subtype.val (hInj (a₁ := ⟨1, by omega⟩) (a₂ := ⟨2, by omega⟩) rfl)
    dsimp only at h
    omega
  · rcases hSurj ⟨2, by omega⟩ with ⟨_, ha⟩
    have := congrArg Subtype.val ha
    simp [posConstOne] at this

theorem inj_not_surj_o4_verdict :
    ¬ Function.Injective posPred ∧ Function.Surjective posPred := by
  refine ⟨fun hInj => ?_, fun y => ?_⟩
  · have hEq : posPred ⟨1, by omega⟩ = posPred ⟨2, by omega⟩ := by
      apply Subtype.ext; simp [posPred]
    have h := congrArg Subtype.val (hInj hEq)
    dsimp only at h
    omega
  · refine ⟨⟨y.1 + 1, by omega⟩, ?_⟩
    apply Subtype.ext
    have hy : 2 ≤ y.1 + 1 := by omega
    simp [posPred, hy]

/-! ### 12. `reason.proof.finite_injective` -/

theorem finite_inj_s1_s2 {α β : Type*} [Fintype α] [Fintype β] [DecidableEq β]
    (f : α → β) (hInj : Function.Injective f) :
    (Finset.univ.image f).card = Fintype.card α := by
  rw [Finset.card_image_of_injective _ hInj, Finset.card_univ]

theorem finite_inj_s3_s4 {α β : Type*} [Fintype α] [Fintype β] [DecidableEq β]
    (f : α → β) (hCard : Fintype.card α = Fintype.card β) (hInj : Function.Injective f) :
    Finset.univ.image f = Finset.univ := by
  apply Finset.eq_univ_of_card
  rw [finite_inj_s1_s2 f hInj, hCard]

theorem finite_inj_s5 {α β : Type*} [Fintype α] [Fintype β] [DecidableEq β]
    (f : α → β) (hCard : Fintype.card α = Fintype.card β) (hInj : Function.Injective f) :
    Function.Surjective f := by
  intro b
  have hMem : b ∈ Finset.univ.image f := by
    rw [finite_inj_s3_s4 f hCard hInj]
    exact Finset.mem_univ b
  rcases Finset.mem_image.mp hMem with ⟨a, _, hab⟩
  exact ⟨a, hab⟩

/-! ### 13. `reason.assumption.tree_conditions` -/

private def path4 : SimpleGraph (Fin 4) := SimpleGraph.fromRel (fun a b : Fin 4 => a.val + 1 = b.val)
private def cycle4 : SimpleGraph (Fin 4) :=
  SimpleGraph.fromRel (fun a b : Fin 4 => (a.val + 1) % 4 = b.val)
private def triPlusIso : SimpleGraph (Fin 4) :=
  SimpleGraph.fromRel (fun a b : Fin 4 => a.val < 3 ∧ b.val < 3 ∧ a ≠ b)
private def star4 : SimpleGraph (Fin 4) :=
  SimpleGraph.fromRel (fun a b : Fin 4 => a = 0 ∧ b ≠ 0)

private instance : DecidableRel path4.Adj := by unfold path4; infer_instance
private instance : DecidableRel cycle4.Adj := by unfold cycle4; infer_instance
private instance : DecidableRel triPlusIso.Adj := by unfold triPlusIso; infer_instance
private instance : DecidableRel star4.Adj := by unfold star4; infer_instance

private theorem path4_connected : path4.Connected := by
  refine ⟨fun u v => ?_⟩
  have h0 : ∀ x : Fin 4, path4.Reachable 0 x := by
    intro x
    fin_cases x
    · exact SimpleGraph.Reachable.refl 0
    · exact SimpleGraph.Adj.reachable (by decide : path4.Adj 0 1)
    · exact (SimpleGraph.Adj.reachable (by decide : path4.Adj 0 1)).trans
        (SimpleGraph.Adj.reachable (by decide : path4.Adj 1 2))
    · exact ((SimpleGraph.Adj.reachable (by decide : path4.Adj 0 1)).trans
        (SimpleGraph.Adj.reachable (by decide : path4.Adj 1 2))).trans
        (SimpleGraph.Adj.reachable (by decide : path4.Adj 2 3))
  exact (h0 u).symm.trans (h0 v)

private theorem star4_connected : star4.Connected := by
  refine ⟨fun u v => ?_⟩
  have h0 : ∀ x : Fin 4, star4.Reachable 0 x := by
    intro x
    fin_cases x
    · exact SimpleGraph.Reachable.refl 0
    · exact SimpleGraph.Adj.reachable (by decide : star4.Adj 0 1)
    · exact SimpleGraph.Adj.reachable (by decide : star4.Adj 0 2)
    · exact SimpleGraph.Adj.reachable (by decide : star4.Adj 0 3)
  exact (h0 u).symm.trans (h0 v)

private theorem path4_edge_card : path4.edgeFinset.card = 3 := by decide
private theorem star4_edge_card : star4.edgeFinset.card = 3 := by decide
private theorem cycle4_edge_card : cycle4.edgeFinset.card = 4 := by decide
private theorem triPlusIso_edge_card : triPlusIso.edgeFinset.card = 3 := by decide

private theorem path4_isTree : path4.IsTree := by
  rw [SimpleGraph.isTree_iff_connected_and_card]
  refine ⟨path4_connected, ?_⟩
  have h1 : Nat.card path4.edgeSet = path4.edgeFinset.card := by
    rw [← SimpleGraph.coe_edgeFinset, Nat.card_coe_set_eq, Set.ncard_coe_finset]
  rw [h1, path4_edge_card, Nat.card_eq_fintype_card, Fintype.card_fin]

private theorem star4_isTree : star4.IsTree := by
  rw [SimpleGraph.isTree_iff_connected_and_card]
  refine ⟨star4_connected, ?_⟩
  have h1 : Nat.card star4.edgeSet = star4.edgeFinset.card := by
    rw [← SimpleGraph.coe_edgeFinset, Nat.card_coe_set_eq, Set.ncard_coe_finset]
  rw [h1, star4_edge_card, Nat.card_eq_fintype_card, Fintype.card_fin]

theorem tree_cond_o1_equiv {V : Type*} [Fintype V] (G : SimpleGraph V) (hConn : G.Connected) :
    G.IsTree ↔ Nat.card G.edgeSet + 1 = Nat.card V := by
  rw [SimpleGraph.isTree_iff_connected_and_card]
  exact ⟨fun h => h.2, fun h => ⟨hConn, h⟩⟩

theorem tree_cond_o2_equiv {V : Type*} (G : SimpleGraph V) (hConn : G.Connected) :
    G.IsTree ↔ G.IsAcyclic :=
  ⟨fun h => h.IsAcyclic, fun h => ⟨hConn, h⟩⟩

theorem tree_cond_o3_equiv {V : Type*} (G : SimpleGraph V) :
    G.IsTree ↔ Nonempty V ∧ ∀ u v : V, ∃! p : G.Walk u v, p.IsPath :=
  SimpleGraph.isTree_iff_existsUnique_path

theorem tree_cond_o4_irrelevant :
    path4.IsTree ∧ path4.degree 0 = 1 :=
  ⟨path4_isTree, by decide⟩

theorem tree_cond_o5_irrelevant :
    ¬ cycle4.IsTree ∧
    (∃ col : Fin 4 → Bool, ∀ u v, cycle4.Adj u v → col u ≠ col v) := by
  refine ⟨?_, ⟨fun i => decide (i.val % 2 = 0), by decide⟩⟩
  intro hTree
  have hCard := (SimpleGraph.isTree_iff_connected_and_card.mp hTree).2
  have h1 : Nat.card cycle4.edgeSet = cycle4.edgeFinset.card := by
    rw [← SimpleGraph.coe_edgeFinset, Nat.card_coe_set_eq, Set.ncard_coe_finset]
  rw [h1, cycle4_edge_card, Nat.card_eq_fintype_card, Fintype.card_fin] at hCard
  omega

/-! ### 14. `reason.counterexample.n_minus_one_edges` -/

theorem n_minus_one_o1_verdict :
    triPlusIso.edgeFinset.card + 1 = Fintype.card (Fin 4) ∧ ¬ triPlusIso.IsTree := by
  refine ⟨by rw [triPlusIso_edge_card, Fintype.card_fin], ?_⟩
  intro hTree
  have hReach : triPlusIso.Reachable 0 3 := hTree.isConnected.preconnected 0 3
  rcases hReach with ⟨w⟩
  have hNoAdj : ∀ u : Fin 4, ¬ triPlusIso.Adj u 3 := by decide
  have hReach' : ∀ u v : Fin 4, triPlusIso.Walk u v → u ≠ 3 → v ≠ 3 := by
    intro u v p
    induction p with
    | nil => intro hu; exact hu
    | @cons a b c hab _ ih =>
      intro ha hc
      subst hc
      by_cases hb : b = 3
      · subst hb; exact hNoAdj a hab
      · exact ih hb rfl
  exact hReach' 0 3 w (by decide) rfl

theorem n_minus_one_o2_verdict :
    path4.edgeFinset.card + 1 = Fintype.card (Fin 4) ∧ path4.IsTree :=
  ⟨by rw [path4_edge_card, Fintype.card_fin], path4_isTree⟩

theorem n_minus_one_o3_verdict :
    cycle4.edgeFinset.card + 1 ≠ Fintype.card (Fin 4) ∧ ¬ cycle4.IsTree :=
  ⟨by rw [cycle4_edge_card, Fintype.card_fin]; omega, tree_cond_o5_irrelevant.1⟩

theorem n_minus_one_o4_verdict :
    star4.edgeFinset.card + 1 = Fintype.card (Fin 4) ∧ star4.IsTree :=
  ⟨by rw [star4_edge_card, Fintype.card_fin], star4_isTree⟩

/-! ### 15. `reason.proof.tree_edges` -/

theorem tree_edges_s1 (G : SimpleGraph (Fin 1)) :
    Nat.card G.edgeSet = 0 := by
  have hEmpty : G.edgeSet = ∅ := by
    ext e
    simp only [Set.mem_empty_iff_false, iff_false]
    induction e using Sym2.ind with
    | _ u v =>
      intro h
      have hEq : u = v := Subsingleton.elim u v
      subst hEq
      exact G.loopless.irrefl u h
  rw [hEmpty]
  simp

theorem tree_edges_s2_s3_s4_s5 {V : Type*} [Fintype V] (G : SimpleGraph V) (hTree : G.IsTree) :
    Nat.card G.edgeSet + 1 = Nat.card V :=
  (SimpleGraph.isTree_iff_connected_and_card.mp hTree).2

end MathuaFormal.Reasoning.DiscreteMath
