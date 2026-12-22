/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 1 formal verification of all 18 Abstract Algebra Reasoning Lab exercises
(`internal/reasoning/catalogue_abstract_algebra.go`).
-/
import Mathlib.GroupTheory.Coset.Basic
import Mathlib.GroupTheory.Index
import Mathlib.GroupTheory.QuotientGroup.Basic
import Mathlib.GroupTheory.Perm.Cycle.Concrete
import Mathlib.GroupTheory.SpecificGroups.Alternating
import Mathlib.Data.ZMod.Basic
import Mathlib.Data.Real.Basic
import Mathlib.RingTheory.Int.Basic
import Mathlib.Algebra.Ring.Subring.Basic
import Mathlib.RingTheory.Ideal.Quotient.Operations
import Mathlib.RingTheory.Polynomial.Eisenstein.Basic
import Mathlib.Data.Matrix.Basic

open scoped Pointwise Matrix

namespace MathuaFormal.Reasoning.AbstractAlgebra

/-! ### 1. `reason.assumption.subgroup_test` -/

theorem subgroup_test_sound {G : Type*} [Group G] (H : Set G)
    (hMul : ∀ a ∈ H, ∀ b ∈ H, a * b ∈ H)
    (hInv : ∀ a ∈ H, a⁻¹ ∈ H)
    (hNonempty : H.Nonempty) :
    ∃ K : Subgroup G, (K : Set G) = H := by
  rcases hNonempty with ⟨a, ha⟩
  have hOne : (1 : G) ∈ H := by
    have := hMul a ha a⁻¹ (hInv a ha)
    simpa using this
  exact ⟨{ carrier := H, mul_mem' := fun ha' hb' => hMul _ ha' _ hb', one_mem' := hOne, inv_mem' := fun ha' => hInv _ ha' }, rfl⟩

theorem subgroup_test_o1_necessary :
    ∃ H : Set ℤ, H.Nonempty ∧ (∀ a ∈ H, -a ∈ H) ∧ ¬ ∃ K : AddSubgroup ℤ, (K : Set ℤ) = H := by
  refine ⟨{-1, 0, 1}, ⟨0, by simp⟩, ?_, ?_⟩
  · intro a ha
    rcases ha with rfl | rfl | rfl <;> simp
  · rintro ⟨K, hK⟩
    have h1 : (1 : ℤ) ∈ K := by rw [← SetLike.mem_coe, hK]; simp
    have h2 : (1 + 1 : ℤ) ∈ K := K.add_mem h1 h1
    rw [← SetLike.mem_coe, hK] at h2
    simp at h2

theorem subgroup_test_o2_necessary :
    ∃ H : Set ℤ, H.Nonempty ∧ (∀ a ∈ H, ∀ b ∈ H, a + b ∈ H) ∧
      ¬ ∃ K : AddSubgroup ℤ, (K : Set ℤ) = H := by
  refine ⟨{n : ℤ | 0 ≤ n}, ⟨0, Set.mem_setOf.mpr le_rfl⟩, fun _ ha _ hb => Set.mem_setOf.mpr (add_nonneg ha hb), ?_⟩
  rintro ⟨K, hK⟩
  have h1 : (1 : ℤ) ∈ K := by rw [← SetLike.mem_coe, hK]; norm_num
  have hm1 : (-1 : ℤ) ∈ K := K.neg_mem h1
  rw [← SetLike.mem_coe, hK] at hm1
  norm_num at hm1

theorem subgroup_test_o3_necessary :
    (∀ a ∈ (∅ : Set ℤ), ∀ b ∈ (∅ : Set ℤ), a + b ∈ (∅ : Set ℤ)) ∧
    (∀ a ∈ (∅ : Set ℤ), -a ∈ (∅ : Set ℤ)) ∧
    ¬ ∃ K : AddSubgroup ℤ, (K : Set ℤ) = ∅ := by
  refine ⟨fun _ h => h.elim, fun _ h => h.elim, ?_⟩
  rintro ⟨K, hK⟩
  have h0 : (0 : ℤ) ∈ (K : Set ℤ) := K.zero_mem
  rw [hK] at h0
  exact h0

private def swap01_3 : Equiv.Perm (Fin 3) := Equiv.swap 0 1
private def swap12_3 : Equiv.Perm (Fin 3) := Equiv.swap 1 2
private def cycle012_3 : Equiv.Perm (Fin 3) := swap01_3 * swap12_3

private theorem perm3_not_comm : swap01_3 * swap12_3 ≠ swap12_3 * swap01_3 := by
  intro h
  have h0 := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 0) h
  revert h0
  decide

theorem subgroup_test_o4_irrelevant :
    (∃ (G : Type) (_ : Group G), (∃ x y : G, x * y ≠ y * x) ∧ Nonempty (Subgroup G)) ∧
    (∃ H : Set ℤ, ¬ ∃ K : AddSubgroup ℤ, (K : Set ℤ) = H) := by
  refine ⟨⟨Equiv.Perm (Fin 3), inferInstance, ⟨swap01_3, swap12_3, perm3_not_comm⟩, ⟨⊥⟩⟩,
    ⟨{1}, ?_⟩⟩
  rintro ⟨K, hK⟩
  have h0 : (0 : ℤ) ∈ (K : Set ℤ) := K.zero_mem
  rw [hK] at h0
  simp at h0

theorem subgroup_test_o5_irrelevant :
    (∃ K : AddSubgroup ℤ, ¬ (K : Set ℤ).Finite) ∧
    (∃ H : Set ℤ, H.Finite ∧ ¬ ∃ K : AddSubgroup ℤ, (K : Set ℤ) = H) := by
  refine ⟨⟨⊤, ?_⟩, ⟨{1}, Set.finite_singleton 1, ?_⟩⟩
  · intro hFin
    exact Set.infinite_univ (by simpa using hFin)
  · rintro ⟨K, hK⟩
    have h0 : (0 : ℤ) ∈ (K : Set ℤ) := K.zero_mem
    rw [hK] at h0
    simp at h0

/-! ### 2. `reason.counterexample.subgroup_naturals` -/

def AddSubgroupHyp (H : Set ℤ) : Prop :=
  H.Nonempty ∧ ∀ a ∈ H, ∀ b ∈ H, a + b ∈ H

def IsAddSubgroupSet (H : Set ℤ) : Prop :=
  ∃ K : AddSubgroup ℤ, (K : Set ℤ) = H

theorem subgroup_naturals_o1_verdict :
    AddSubgroupHyp {n : ℤ | 0 ≤ n} ∧ ¬ IsAddSubgroupSet {n : ℤ | 0 ≤ n} := by
  refine ⟨⟨⟨0, Set.mem_setOf.mpr le_rfl⟩, fun _ ha _ hb => Set.mem_setOf.mpr (add_nonneg ha hb)⟩, ?_⟩
  rintro ⟨K, hK⟩
  have h1 : (1 : ℤ) ∈ K := by rw [← SetLike.mem_coe, hK]; norm_num
  have hm1 : (-1 : ℤ) ∈ K := K.neg_mem h1
  rw [← SetLike.mem_coe, hK] at hm1
  norm_num at hm1

theorem subgroup_naturals_o2_verdict :
    AddSubgroupHyp {n : ℤ | ∃ k, n = 2 * k} ∧ IsAddSubgroupSet {n : ℤ | ∃ k, n = 2 * k} := by
  refine ⟨⟨⟨0, ⟨0, rfl⟩⟩, ?_⟩, ?_⟩
  · rintro _ ⟨k₁, rfl⟩ _ ⟨k₂, rfl⟩
    exact ⟨k₁ + k₂, by ring⟩
  · refine ⟨{
      carrier := {n : ℤ | ∃ k, n = 2 * k}
      add_mem' := by rintro _ _ ⟨k₁, rfl⟩ ⟨k₂, rfl⟩; exact ⟨k₁ + k₂, by ring⟩
      zero_mem' := ⟨0, rfl⟩
      neg_mem' := by rintro _ ⟨k, rfl⟩; exact ⟨-k, by ring⟩
    }, rfl⟩

theorem subgroup_naturals_o3_verdict :
    ¬ AddSubgroupHyp (∅ : Set ℤ) ∧ ¬ IsAddSubgroupSet (∅ : Set ℤ) :=
  ⟨fun h => Set.not_nonempty_empty h.1, subgroup_test_o3_necessary.2.2⟩

theorem subgroup_naturals_o4_verdict :
    AddSubgroupHyp ({0} : Set ℤ) ∧ IsAddSubgroupSet ({0} : Set ℤ) := by
  refine ⟨⟨⟨0, rfl⟩, ?_⟩, ⟨⊥, by ext x; simp⟩⟩
  rintro _ rfl _ rfl
  simp

/-! ### 3. `reason.proof.subgroup_identity` -/

theorem subgroup_id_s1 {G : Type*} (H : Set G) (hNonempty : H.Nonempty) :
    ∃ a : G, a ∈ H :=
  hNonempty

theorem subgroup_id_s2 {G : Type*} [Group G] (H : Set G) (a : G)
    (hInv : ∀ x ∈ H, x⁻¹ ∈ H) (ha : a ∈ H) :
    a⁻¹ ∈ H :=
  hInv a ha

theorem subgroup_id_s3 {G : Type*} [Group G] (H : Set G) (a : G)
    (hMul : ∀ x ∈ H, ∀ y ∈ H, x * y ∈ H) (ha : a ∈ H) (hainv : a⁻¹ ∈ H) :
    a * a⁻¹ ∈ H :=
  hMul a ha a⁻¹ hainv

theorem subgroup_id_s4 {G : Type*} [Group G] (a : G) :
    a * a⁻¹ = 1 :=
  mul_inv_cancel a

theorem subgroup_id_s5 {G : Type*} [Group G] (H : Set G)
    (hNonempty : H.Nonempty)
    (hMul : ∀ x ∈ H, ∀ y ∈ H, x * y ∈ H)
    (hInv : ∀ x ∈ H, x⁻¹ ∈ H) :
    (1 : G) ∈ H := by
  rcases subgroup_id_s1 H hNonempty with ⟨a, ha⟩
  have hProd := subgroup_id_s3 H a hMul ha (subgroup_id_s2 H a hInv ha)
  rwa [subgroup_id_s4 a] at hProd

/-! ### 4. `reason.assumption.lagrange` -/

private def Hswap3 : Subgroup (Equiv.Perm (Fin 3)) := Subgroup.zpowers swap01_3

private theorem swap01_3_zpow_cases (k : ℤ) :
    swap01_3 ^ k = 1 ∨ swap01_3 ^ k = swap01_3 := by
  have hord : swap01_3 ^ 2 = 1 := by ext i; fin_cases i <;> decide
  have hmod : swap01_3 ^ k = swap01_3 ^ (k % 2) := by
    conv_lhs => rw [← Int.mul_ediv_add_emod k 2]
    rw [zpow_add, zpow_mul, show swap01_3 ^ (2 : ℤ) = 1 by exact_mod_cast hord, one_zpow, one_mul]
  rw [hmod]
  have h0 : 0 ≤ k % 2 := Int.emod_nonneg k (by norm_num)
  have h2 : k % 2 < 2 := Int.emod_lt_of_pos k (by norm_num)
  interval_cases (k % 2)
  · exact Or.inl (by simp)
  · exact Or.inr (by simp)

private theorem Hswap3_not_normal : ¬ Hswap3.Normal := by
  intro hN
  have hmem : swap01_3 ∈ Hswap3 := Subgroup.mem_zpowers swap01_3
  have hconj : cycle012_3 * swap01_3 * cycle012_3⁻¹ ∈ Hswap3 := hN.conj_mem _ hmem cycle012_3
  rw [Hswap3, Subgroup.mem_zpowers_iff] at hconj
  rcases hconj with ⟨k, hk⟩
  rcases swap01_3_zpow_cases k with h1 | h2
  · rw [h1] at hk
    have h1' := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 1) hk
    revert h1'; decide
  · rw [h2] at hk
    have h0' := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 0) hk
    revert h0'; decide

theorem lagrange_sound {G : Type*} [Group G] (H : Subgroup G) :
    Nat.card H ∣ Nat.card G :=
  Subgroup.card_subgroup_dvd_card H

theorem lagrange_o1_necessary : Infinite ℤ :=
  inferInstance

theorem lagrange_o2_necessary :
    ∃ S : Finset (ZMod 6), ¬ S.card ∣ Fintype.card (ZMod 6) := by
  refine ⟨{0, 1, 2, 3}, ?_⟩
  decide

theorem lagrange_o3_o4_o5_irrelevant :
    ¬ Hswap3.Normal ∧ (∃ x y : Equiv.Perm (Fin 3), x * y ≠ y * x) ∧
    (Nat.card Hswap3 ∣ Nat.card (Equiv.Perm (Fin 3))) :=
  ⟨Hswap3_not_normal, ⟨swap01_3, swap12_3, perm3_not_comm⟩, Subgroup.card_subgroup_dvd_card Hswap3⟩

/-! ### 5. `reason.counterexample.lagrange_converse` -/

theorem lagrange_converse_o1_verdict : ¬ Hswap3.Normal :=
  Hswap3_not_normal

theorem lagrange_converse_o2_verdict : (alternatingGroup (Fin 3)).Normal :=
  inferInstance

theorem lagrange_converse_o3_verdict :
    ¬ ∃ K : Subgroup (Equiv.Perm (Fin 3)), (K : Set (Equiv.Perm (Fin 3))) = {1, swap01_3, swap12_3} := by
  rintro ⟨K, hK⟩
  have ha : swap01_3 ∈ K := by rw [← SetLike.mem_coe, hK]; simp
  have hb : swap12_3 ∈ K := by rw [← SetLike.mem_coe, hK]; simp
  have hab : swap01_3 * swap12_3 ∈ K := K.mul_mem ha hb
  rw [← SetLike.mem_coe, hK] at hab
  rcases hab with h | h | h
  · have h0 := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 0) h; revert h0; decide
  · have h0 := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 1) h; revert h0; decide
  · have h0 := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 0) h; revert h0; decide

theorem lagrange_converse_o4_verdict {G : Type*} [CommGroup G] (H : Subgroup G) :
    H.Normal :=
  inferInstance

/-! ### 6. `reason.proof.index_two_normal` -/

theorem index_two_s1 {G : Type*} [Group G] (H : Subgroup G) (hIdx : H.index = 2) :
    Nat.card (G ⧸ H) = 2 :=
  hIdx

theorem index_two_s2_s3 {G : Type*} [Group G] (H : Subgroup G) (hIdx : H.index = 2)
    {g : G} (hg : g ∉ H) :
    (g • (H : Set G) = (H : Set G)ᶜ) ∧ ((fun x => x * g) '' (H : Set G) = (H : Set G)ᶜ) := by
  classical
  haveI : H.Normal := Subgroup.normal_of_index_eq_two hIdx
  have hLeft : g • (H : Set G) = (H : Set G)ᶜ := by
    ext x
    constructor
    · rintro ⟨h, hh, rfl⟩ hxH
      exact hg (by simpa [smul_eq_mul] using H.mul_mem hxH (H.inv_mem hh))
    · intro hxNot
      have hTwo : Nat.card (G ⧸ H) = 2 := hIdx
      have hqNe : (g : G ⧸ H) ≠ (1 : G ⧸ H) := by
        intro hEq
        exact hg ((QuotientGroup.eq_one_iff g).mp hEq)
      have hxNe : (x : G ⧸ H) ≠ (1 : G ⧸ H) := by
        intro hEq
        exact hxNot ((QuotientGroup.eq_one_iff x).mp hEq)
      have hFin : Finite (G ⧸ H) := Nat.finite_of_card_ne_zero (by omega)
      haveI := Fintype.ofFinite (G ⧸ H)
      have hCard : Fintype.card (G ⧸ H) = 2 := by rw [← Nat.card_eq_fintype_card]; exact hTwo
      have hEqQ : (x : G ⧸ H) = (g : G ⧸ H) := by
        by_contra hne
        have h3 : ({(1 : G ⧸ H), (g : G ⧸ H), (x : G ⧸ H)} : Finset (G ⧸ H)).card = 3 := by
          rw [Finset.card_insert_of_notMem, Finset.card_insert_of_notMem, Finset.card_singleton]
          · simp [Ne.symm hne]
          · simp [hqNe.symm, hxNe.symm]
        have hle := Finset.card_le_univ ({(1 : G ⧸ H), (g : G ⧸ H), (x : G ⧸ H)} : Finset (G ⧸ H))
        omega
      have hMem : g⁻¹ * x ∈ H := (QuotientGroup.eq).mp hEqQ.symm
      exact ⟨g⁻¹ * x, hMem, by simp [smul_eq_mul]⟩
  have hRight : (fun x => x * g) '' (H : Set G) = (H : Set G)ᶜ := by
    rw [← hLeft]
    ext x
    constructor
    · rintro ⟨h, hh, rfl⟩
      refine ⟨g⁻¹ * h * g, ?_, by simp only [smul_eq_mul]; group⟩
      have := ‹H.Normal›.conj_mem h hh g⁻¹
      simpa using this
    · rintro ⟨h, hh, rfl⟩
      refine ⟨g * h * g⁻¹, ‹H.Normal›.conj_mem h hh g, by simp [smul_eq_mul]⟩
  exact ⟨hLeft, hRight⟩

theorem index_two_s4 {G : Type*} [Group G] (H : Subgroup G) (hIdx : H.index = 2)
    {g : G} (hg : g ∉ H) :
    g • (H : Set G) = (fun x => x * g) '' (H : Set G) := by
  rcases index_two_s2_s3 H hIdx hg with ⟨hL, hR⟩
  exact hL.trans hR.symm

theorem index_two_s5 {G : Type*} [Group G] (H : Subgroup G) (hIdx : H.index = 2) :
    H.Normal := by
  constructor
  intro h hh g
  by_cases hg : g ∈ H
  · exact H.mul_mem (H.mul_mem hg hh) (H.inv_mem hg)
  · have hEq := index_two_s4 H hIdx hg
    have hMem : g * h ∈ g • (H : Set G) := ⟨h, hh, rfl⟩
    rw [hEq] at hMem
    rcases hMem with ⟨h', hh', h'eq⟩
    have : g * h * g⁻¹ = h' := by
      rw [← h'eq]
      group
    rw [this]
    exact hh'

/-! ### 7. `reason.assumption.quotient_group` -/

def CosetMulWellDefined {G : Type*} [Group G] (H : Subgroup G) : Prop :=
  ∀ a₁ a₂ b₁ b₂ : G, a₁⁻¹ * a₂ ∈ H → b₁⁻¹ * b₂ ∈ H → (a₁ * b₁)⁻¹ * (a₂ * b₂) ∈ H

theorem quotient_group_sound {G : Type*} [Group G] (H : Subgroup G) [H.Normal] :
    CosetMulWellDefined H := by
  intro a₁ a₂ b₁ b₂ ha hb
  have h1 : b₁⁻¹ * (a₁⁻¹ * a₂) * b₁ ∈ H := by
    have := ‹H.Normal›.conj_mem (a₁⁻¹ * a₂) ha b₁⁻¹
    simpa using this
  have h2 : (b₁⁻¹ * (a₁⁻¹ * a₂) * b₁) * (b₁⁻¹ * b₂) ∈ H := H.mul_mem h1 hb
  have hEq : (a₁ * b₁)⁻¹ * (a₂ * b₂) = (b₁⁻¹ * (a₁⁻¹ * a₂) * b₁) * (b₁⁻¹ * b₂) := by group
  rw [hEq]
  exact h2

theorem quotient_group_o1_necessary :
    ¬ ∃ K : Subgroup (Equiv.Perm (Fin 3)), (K : Set (Equiv.Perm (Fin 3))) = {1, swap01_3, swap12_3} :=
  lagrange_converse_o3_verdict

theorem quotient_group_o2_necessary : ¬ CosetMulWellDefined Hswap3 := by
  intro hWD
  have h1 : (1 : Equiv.Perm (Fin 3))⁻¹ * swap01_3 ∈ Hswap3 := by
    rw [inv_one, one_mul]
    exact Subgroup.mem_zpowers swap01_3
  have h2 : cycle012_3⁻¹ * cycle012_3 ∈ Hswap3 := by
    simp
  have hBad := hWD 1 swap01_3 cycle012_3 cycle012_3 h1 h2
  have hNorm : cycle012_3⁻¹ * swap01_3 * cycle012_3 ∈ Hswap3 := by
    have hEq : (1 * cycle012_3)⁻¹ * (swap01_3 * cycle012_3) = cycle012_3⁻¹ * swap01_3 * cycle012_3 := by group
    rwa [← hEq]
  rw [Hswap3, Subgroup.mem_zpowers_iff] at hNorm
  rcases hNorm with ⟨k, hk⟩
  rcases swap01_3_zpow_cases k with h1' | h2'
  · rw [h1'] at hk; have h0 := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 0) hk; revert h0; decide
  · rw [h2'] at hk; have h1'' := congrArg (fun σ : Equiv.Perm (Fin 3) => σ 1) hk; revert h1''; decide

theorem quotient_group_o3_o4_o5_irrelevant :
    (Infinite ℤ ∧ Nonempty (Group (Equiv.Perm (Fin 3) ⧸ alternatingGroup (Fin 3))) ∧
      CosetMulWellDefined (⊥ : Subgroup (Equiv.Perm (Fin 3)))) :=
  ⟨inferInstance, ⟨inferInstance⟩, quotient_group_sound ⊥⟩

/-! ### 8. `reason.counterexample.nonnormal_quotient` -/

theorem nonnormal_quotient_o1_verdict : ¬ CosetMulWellDefined Hswap3 :=
  quotient_group_o2_necessary

theorem nonnormal_quotient_o2_verdict : CosetMulWellDefined (alternatingGroup (Fin 3)) :=
  quotient_group_sound (alternatingGroup (Fin 3))

theorem nonnormal_quotient_o3_verdict :
    ¬ ∃ K : Subgroup (Equiv.Perm (Fin 3)), (K : Set (Equiv.Perm (Fin 3))) = {1, swap01_3, swap12_3} :=
  lagrange_converse_o3_verdict

theorem nonnormal_quotient_o4_verdict {G : Type*} [CommGroup G] :
    CosetMulWellDefined (⊥ : Subgroup G) :=
  quotient_group_sound ⊥

/-! ### 9. `reason.proof.first_isomorphism` -/

theorem first_iso_s1_s2 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') :
    φ.ker.Normal :=
  inferInstance

theorem first_iso_s3 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') (g : G) :
    (QuotientGroup.kerLift φ) (g : G ⧸ φ.ker) = φ g :=
  rfl

theorem first_iso_s4 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') :
    Function.Injective (QuotientGroup.kerLift φ) ∧
    (∀ y : φ.range, ∃ q : G ⧸ φ.ker, QuotientGroup.kerLift φ q = y.1) := by
  refine ⟨QuotientGroup.kerLift_injective φ, ?_⟩
  rintro ⟨y, g, rfl⟩
  exact ⟨g, rfl⟩

theorem first_iso_s5 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') :
    Nonempty ((G ⧸ φ.ker) ≃* φ.range) :=
  ⟨QuotientGroup.quotientKerEquivRange φ⟩

/-! ### 10. `reason.assumption.integral_domain` -/

theorem integral_domain_sound {R : Type*} [CommRing R] [Nontrivial R] [NoZeroDivisors R] :
    IsDomain R :=
  NoZeroDivisors.to_isDomain R

theorem integral_domain_o1_necessary : ¬ NoZeroDivisors (ZMod 6) := by
  intro h
  have hmul : (2 : ZMod 6) * 3 = 0 := by decide
  rcases h.eq_zero_or_eq_zero_of_mul_eq_zero hmul with h2 | h3
  · exact absurd h2 (by decide)
  · exact absurd h3 (by decide)

theorem integral_domain_o2_necessary : ¬ Nontrivial PUnit :=
  not_nontrivial PUnit

theorem integral_domain_o3_necessary :
    ∃ A B : Matrix (Fin 2) (Fin 2) ℤ, A * B ≠ B * A := by
  refine ⟨Matrix.of ![![0, 1], ![0, 0]], Matrix.of ![![0, 0], ![1, 0]], ?_⟩
  intro h
  have h00 := congrArg (fun M : Matrix (Fin 2) (Fin 2) ℤ => M 0 0) h
  revert h00
  decide

theorem integral_domain_o4_sufficient {K : Type*} [Field K] : IsDomain K :=
  inferInstance

theorem integral_domain_o4_unnecessary : IsDomain ℤ ∧ ¬ IsField ℤ := by
  refine ⟨inferInstance, ?_⟩
  intro hF
  rcases hF.mul_inv_cancel (by norm_num : (2 : ℤ) ≠ 0) with ⟨b, hb⟩
  omega

theorem integral_domain_o5_irrelevant :
    (Infinite ℤ ∧ IsDomain ℤ) ∧ (Finite (ZMod 6) ∧ ¬ NoZeroDivisors (ZMod 6)) :=
  ⟨⟨inferInstance, inferInstance⟩, ⟨inferInstance, integral_domain_o1_necessary⟩⟩

/-! ### 11. `reason.counterexample.integral_not_field` -/

theorem integral_not_field_o1_verdict : IsDomain ℤ ∧ ¬ IsField ℤ :=
  integral_domain_o4_unnecessary

theorem integral_not_field_o2_verdict : IsDomain ℚ ∧ IsField ℚ :=
  ⟨inferInstance, Field.toIsField ℚ⟩

theorem integral_not_field_o3_verdict : ¬ NoZeroDivisors (ZMod 6) ∧ ¬ IsField (ZMod 6) := by
  refine ⟨integral_domain_o1_necessary, ?_⟩
  intro hF
  rcases hF.mul_inv_cancel (by decide : (2 : ZMod 6) ≠ 0) with ⟨b, hb⟩
  have h3 : (3 : ZMod 6) = 0 := by
    calc (3 : ZMod 6) = 3 * 1 := by ring
      _ = 3 * (2 * b) := by rw [hb]
      _ = (3 * 2) * b := by ring
      _ = 0 * b := by rw [show (3 : ZMod 6) * 2 = 0 by decide]
      _ = 0 := zero_mul b
  exact absurd h3 (by decide)

theorem integral_not_field_o4_verdict : IsDomain ℝ ∧ IsField ℝ :=
  ⟨inferInstance, Field.toIsField ℝ⟩

/-! ### 12. `reason.proof.finite_domain_field` -/

theorem finite_domain_s1_s2_s3 {D : Type*} [CommRing D] [IsDomain D] {a : D} (ha : a ≠ 0) :
    Function.Injective (fun x : D => a * x) := by
  intro x y hxy
  dsimp only at hxy
  have hsub : a * (x - y) = 0 := by rw [mul_sub, hxy, sub_self]
  rcases mul_eq_zero.mp hsub with h0 | hdiff
  · exact absurd h0 ha
  · exact sub_eq_zero.mp hdiff

theorem finite_domain_s4 {D : Type*} [CommRing D] [IsDomain D] [Finite D] {a : D} (ha : a ≠ 0) :
    Function.Surjective (fun x : D => a * x) :=
  Finite.injective_iff_surjective.mp (finite_domain_s1_s2_s3 ha)

theorem finite_domain_s5 {D : Type*} [CommRing D] [IsDomain D] [Finite D] :
    IsField D := by
  refine {
    exists_pair_ne := exists_pair_ne D
    mul_comm := mul_comm
    mul_inv_cancel := fun {a} ha => ?_
  }
  exact finite_domain_s4 ha 1

/-! ### 13. `reason.assumption.prime_ideal` -/

theorem prime_ideal_sound {R : Type*} [CommRing R] (P : Ideal R)
    (hNe : P ≠ ⊤) (hMul : ∀ a b : R, a * b ∈ P → a ∈ P ∨ b ∈ P) :
    P.IsPrime :=
  ⟨hNe, fun {a b} h => hMul a b h⟩

theorem prime_ideal_o1_necessary : ¬ (⊤ : Ideal ℤ).IsPrime :=
  fun h => h.ne_top rfl

theorem prime_ideal_o2_necessary :
    (Ideal.span {(6 : ℤ)} ≠ ⊤) ∧ ¬ (Ideal.span {(6 : ℤ)}).IsPrime := by
  refine ⟨?_, ?_⟩
  · intro hTop
    have h1 : (1 : ℤ) ∈ Ideal.span {(6 : ℤ)} := by rw [hTop]; trivial
    rw [Ideal.mem_span_singleton] at h1
    rcases h1 with ⟨k, hk⟩
    omega
  · intro hP
    have h6 : (2 : ℤ) * 3 ∈ Ideal.span {(6 : ℤ)} := by
      rw [Ideal.mem_span_singleton]; exact ⟨1, by norm_num⟩
    rcases hP.mem_or_mem h6 with h2 | h3
    · rw [Ideal.mem_span_singleton] at h2; rcases h2 with ⟨k, hk⟩; omega
    · rw [Ideal.mem_span_singleton] at h3; rcases h3 with ⟨k, hk⟩; omega

theorem prime_ideal_o3_irrelevant :
    ((⊥ : Ideal ℤ).IsPrime ∧ (⊥ : Ideal ℤ) = ⊥) ∧
    (Ideal.span {(6 : ℤ)} ≠ ⊥ ∧ ¬ (Ideal.span {(6 : ℤ)}).IsPrime) := by
  refine ⟨⟨Ideal.isPrime_bot, rfl⟩, ⟨?_, prime_ideal_o2_necessary.2⟩⟩
  intro hBot
  have h6 : (6 : ℤ) ∈ Ideal.span {(6 : ℤ)} := Ideal.subset_span (Set.mem_singleton 6)
  rw [hBot, Ideal.mem_bot] at h6
  norm_num at h6

theorem prime_ideal_o4_sufficient {R : Type*} [CommRing R] (P : Ideal R)
    (hField : IsField (R ⧸ P)) : P.IsPrime :=
  (Ideal.Quotient.maximal_ideal_iff_isField_quotient P).mpr hField |>.isPrime

private def idealX : Ideal (Polynomial ℤ) := Ideal.span {Polynomial.X}
private def ideal2X : Ideal (Polynomial ℤ) := Ideal.span {(2 : Polynomial ℤ), Polynomial.X}

private theorem eval0_ker_eq_idealX :
    RingHom.ker (Polynomial.evalRingHom (0 : ℤ)) = idealX := by
  ext p
  simp only [RingHom.mem_ker, Polynomial.coe_evalRingHom, idealX, Ideal.mem_span_singleton]
  constructor
  · intro h0
    rw [Polynomial.X_dvd_iff]
    rw [Polynomial.coeff_zero_eq_eval_zero]
    exact h0
  · rintro ⟨q, rfl⟩
    simp

private theorem idealX_isPrime : idealX.IsPrime := by
  rw [← eval0_ker_eq_idealX]
  exact RingHom.ker_isPrime (Polynomial.evalRingHom (0 : ℤ))

private def eval0Mod2 : Polynomial ℤ →+* ZMod 2 :=
  (Int.castRingHom (ZMod 2)).comp (Polynomial.evalRingHom (0 : ℤ))

private theorem eval0Mod2_ker_eq_ideal2X : RingHom.ker eval0Mod2 = ideal2X := by
  ext p
  simp only [RingHom.mem_ker, eval0Mod2, RingHom.comp_apply, Polynomial.coe_evalRingHom,
    Int.coe_castRingHom, ZMod.intCast_zmod_eq_zero_iff_dvd, ideal2X]
  constructor
  · rintro ⟨k, hk⟩
    have hcoeff : p.coeff 0 = 2 * k := by
      rw [Polynomial.coeff_zero_eq_eval_zero]
      exact_mod_cast hk
    have hX : Polynomial.X ∣ (p - Polynomial.C (p.coeff 0)) := by
      rw [Polynomial.X_dvd_iff]
      simp
    rcases hX with ⟨q, hq⟩
    have h1 : p = Polynomial.C (p.coeff 0) + Polynomial.X * q := by
      rw [← hq]; ring
    have hp : p = 2 * Polynomial.C k + Polynomial.X * q := by
      rw [h1, hcoeff, map_mul, map_ofNat]
    rw [hp]
    refine Ideal.add_mem _ ?_ ?_
    · exact Ideal.mul_mem_right _ _ (Ideal.subset_span (by simp))
    · exact Ideal.mul_mem_right _ _ (Ideal.subset_span (by simp))
  · intro hp
    have hdvd : (2 : ℤ) ∣ p.eval 0 := by
      refine Submodule.span_induction (p := fun q _ => (2 : ℤ) ∣ q.eval 0) ?_ ?_ ?_ ?_ hp
      · intro x hx
        rcases hx with rfl | rfl
        · simp
        · simp
      · simp
      · intro x y _ _ hx hy
        simpa using dvd_add hx hy
      · intro a x _ hx
        simpa using dvd_mul_of_dvd_right hx (a.eval 0)
    exact_mod_cast hdvd

private theorem ideal2X_isMaximal : ideal2X.IsMaximal := by
  rw [Ideal.isMaximal_iff]
  refine ⟨?_, ?_⟩
  · intro h1
    rw [← eval0Mod2_ker_eq_ideal2X, RingHom.mem_ker] at h1
    simp [eval0Mod2] at h1
  · intro J p hle hpNot hpJ
    have hodd : eval0Mod2 p = 1 := by
      have hne : eval0Mod2 p ≠ 0 := by
        intro h0
        exact hpNot (by rw [← eval0Mod2_ker_eq_ideal2X, RingHom.mem_ker]; exact h0)
      rcases (show eval0Mod2 p = 0 ∨ eval0Mod2 p = 1 by
        have hv := (eval0Mod2 p).val_lt
        have : (eval0Mod2 p).val = 0 ∨ (eval0Mod2 p).val = 1 := by omega
        rcases this with h0 | h1
        · exact Or.inl (by apply Fin.ext; exact h0)
        · exact Or.inr (by apply Fin.ext; exact h1)) with h0 | h1
      · exact absurd h0 hne
      · exact h1
    have hpSub : p - 1 ∈ ideal2X := by
      rw [← eval0Mod2_ker_eq_ideal2X, RingHom.mem_ker, map_sub, hodd, map_one, sub_self]
    have h1 : (1 : Polynomial ℤ) = p - (p - 1) := by ring
    rw [h1]
    exact J.sub_mem hpJ (hle hpSub)

theorem prime_ideal_o5_irrelevant :
    ideal2X.IsPrime ∧ ¬ ideal2X.IsPrincipal := by
  refine ⟨ideal2X_isMaximal.isPrime, ?_⟩
  rintro ⟨g, hg⟩
  have h2mem : (2 : Polynomial ℤ) ∈ ideal2X := Ideal.subset_span (by simp)
  have hXmem : Polynomial.X ∈ ideal2X := Ideal.subset_span (by simp)
  have hgEq : ideal2X = Ideal.span {g} := hg
  rw [hgEq, Ideal.mem_span_singleton] at h2mem hXmem
  rcases h2mem with ⟨a, ha⟩
  rcases hXmem with ⟨b, hb⟩
  have hgne : g ≠ 0 := by
    intro h0; rw [h0, zero_mul] at ha; exact absurd ha (by norm_num)
  have ha0 : a ≠ 0 := by
    intro h0; rw [h0, mul_zero] at ha; exact absurd ha (by norm_num)
  have hdeg2 : (g * a).natDegree = 0 := by rw [← ha]; simp
  rw [Polynomial.natDegree_mul hgne ha0] at hdeg2
  have hgdeg : g.natDegree = 0 := by omega
  have hgC : g = Polynomial.C (g.coeff 0) := Polynomial.eq_C_of_natDegree_eq_zero hgdeg
  have hcoeffX : g.coeff 0 * b.coeff 1 = 1 := by
    have := congrArg (fun p : Polynomial ℤ => p.coeff 1) hb
    rw [hgC] at this
    simpa [Polynomial.coeff_C_mul] using this.symm
  have hunit : g.coeff 0 = 1 ∨ g.coeff 0 = -1 := by
    have hdvd : g.coeff 0 ∣ 1 := ⟨b.coeff 1, hcoeffX.symm⟩
    exact Int.isUnit_iff.mp (isUnit_of_dvd_one hdvd)
  have h1mem : (1 : Polynomial ℤ) ∈ ideal2X := by
    rw [hgEq, Ideal.mem_span_singleton]
    rcases hunit with h1 | hm1
    · exact ⟨1, by rw [hgC, h1]; simp⟩
    · exact ⟨-1, by rw [hgC, hm1]; simp⟩
  have hTop : ideal2X = ⊤ := Ideal.eq_top_of_isUnit_mem _ h1mem isUnit_one
  exact ideal2X_isMaximal.ne_top hTop

/-! ### 14. `reason.counterexample.prime_not_maximal` -/

theorem prime_not_maximal_o1_verdict :
    idealX.IsPrime ∧ ¬ idealX.IsMaximal := by
  refine ⟨idealX_isPrime, ?_⟩
  intro hMax
  have hle : idealX ≤ ideal2X := by
    rw [idealX, Ideal.span_le]
    intro p hp
    simp only [Set.mem_singleton_iff] at hp
    rw [hp]
    exact Ideal.subset_span (by simp)
  have hne : idealX ≠ ideal2X := by
    intro hEq
    have h2 : (2 : Polynomial ℤ) ∈ idealX := by rw [hEq]; exact Ideal.subset_span (by simp)
    rw [← eval0_ker_eq_idealX, RingHom.mem_ker] at h2
    simp at h2
  have hTop := hMax.eq_of_le ideal2X_isMaximal.ne_top hle
  exact hne hTop

theorem prime_not_maximal_o2_verdict :
    (Ideal.span {(2 : ℤ)}).IsPrime ∧ (Ideal.span {(2 : ℤ)}).IsMaximal := by
  have hPrime : Prime (2 : ℤ) := Int.prime_iff_natAbs_prime.mpr Nat.prime_two
  have hMax : (Ideal.span {(2 : ℤ)}).IsMaximal := PrincipalIdealRing.isMaximal_of_irreducible hPrime.irreducible
  exact ⟨hMax.isPrime, hMax⟩

theorem prime_not_maximal_o3_verdict :
    ¬ (Ideal.span {(6 : ℤ)}).IsPrime ∧ ¬ (Ideal.span {(6 : ℤ)}).IsMaximal :=
  ⟨prime_ideal_o2_necessary.2, fun hM => prime_ideal_o2_necessary.2 hM.isPrime⟩

theorem prime_not_maximal_o4_verdict :
    ideal2X.IsPrime ∧ ideal2X.IsMaximal :=
  ⟨ideal2X_isMaximal.isPrime, ideal2X_isMaximal⟩

/-! ### 15. `reason.proof.eisenstein` -/

theorem eisenstein_s1_s2_s3 (f : Polynomial ℤ) (p : ℕ) [Fact (Nat.Prime p)]
    (hLower : ∀ k < f.natDegree, (p : ℤ) ∣ f.coeff k) :
    f.map (Int.castRingHom (ZMod p)) =
      Polynomial.C (f.leadingCoeff : ZMod p) * Polynomial.X ^ f.natDegree := by
  ext k
  rw [Polynomial.coeff_map, Polynomial.coeff_C_mul_X_pow]
  by_cases hk : k = f.natDegree
  · subst hk
    simp only [↓reduceIte, Polynomial.leadingCoeff, Int.coe_castRingHom]
  · simp only [hk, ↓reduceIte]
    rcases lt_or_gt_of_ne hk with hlt | hgt
    · rw [Int.coe_castRingHom, ZMod.intCast_zmod_eq_zero_iff_dvd]
      exact hLower k hlt
    · rw [Polynomial.coeff_eq_zero_of_natDegree_lt hgt]
      simp

theorem eisenstein_s4_s5_const_div (p : ℤ) (g h : Polynomial ℤ)
    (hg : p ∣ g.coeff 0) (hh : p ∣ h.coeff 0) :
    p ^ 2 ∣ (g * h).coeff 0 := by
  rw [Polynomial.mul_coeff_zero, sq]
  exact mul_dvd_mul hg hh

theorem eisenstein_s5_irreducible (f : Polynomial ℤ) (p : ℕ) (hp : Nat.Prime p)
    (hMonic : f.Monic) (hDeg : 0 < f.natDegree)
    (hLower : ∀ k < f.natDegree, (p : ℤ) ∣ f.coeff k)
    (hConst : ¬ ((p : ℤ) ^ 2 ∣ f.coeff 0)) :
    Irreducible f := by
  have hP : (Ideal.span {(p : ℤ)}).IsPrime := by
    have hPrimeZ : Prime (p : ℤ) := Int.prime_iff_natAbs_prime.mpr hp
    exact (PrincipalIdealRing.isMaximal_of_irreducible hPrimeZ.irreducible).isPrime
  refine Polynomial.irreducible_of_eisenstein_criterion (P := Ideal.span {(p : ℤ)}) hP ?_ ?_ ?_ ?_ ?_
  · rw [Polynomial.leadingCoeff, hMonic.coeff_natDegree, Ideal.mem_span_singleton]
    rintro ⟨k, hk⟩
    have h1 : (p : ℤ) ∣ 1 := ⟨k, hk⟩
    have hle : p ≤ 1 := Nat.le_of_dvd Nat.one_pos (Int.natCast_dvd_natCast.mp h1)
    exact absurd hle (not_le_of_gt hp.one_lt)
  · intro k hk
    rw [Ideal.mem_span_singleton]
    exact hLower k (by simpa [Polynomial.degree_eq_natDegree hMonic.ne_zero] using hk)
  · rw [Polynomial.degree_eq_natDegree hMonic.ne_zero]
    exact_mod_cast hDeg
  · rw [pow_two, Ideal.span_singleton_mul_span_singleton, Ideal.mem_span_singleton]
    simpa [sq] using hConst
  · exact hMonic.isPrimitive

/-! ### 16. `reason.assumption.normal_conditions` -/

theorem normal_o1_equiv {G : Type*} [Group G] (H : Subgroup G) :
    H.Normal ↔ ∀ g : G, ∀ h ∈ H, g * h * g⁻¹ ∈ H :=
  ⟨fun hN g h hh => hN.conj_mem h hh g, fun h => ⟨fun n hn g => h g n hn⟩⟩

theorem normal_o2_equiv {G : Type*} [Group G] (H : Subgroup G) :
    H.Normal ↔ ∀ g : G, g • (H : Set G) = (fun x => x * g) '' (H : Set G) := by
  constructor
  · intro hN g
    ext x
    constructor
    · rintro ⟨h, hh, rfl⟩
      exact ⟨g * h * g⁻¹, hN.conj_mem h hh g, by simp [smul_eq_mul]⟩
    · rintro ⟨h, hh, rfl⟩
      refine ⟨g⁻¹ * h * g, ?_, by simp only [smul_eq_mul]; group⟩
      simpa using hN.conj_mem h hh g⁻¹
  · intro hCoset
    constructor
    intro h hh g
    have hMem : g * h ∈ g • (H : Set G) := ⟨h, hh, rfl⟩
    rw [hCoset g] at hMem
    rcases hMem with ⟨h', hh', hEq⟩
    have : g * h * g⁻¹ = h' := by rw [← hEq]; group
    rw [this]
    exact hh'

theorem normal_o3_equiv {G : Type u} [Group G] (H : Subgroup G) :
    H.Normal ↔ ∃ (K : Type u) (_ : Group K) (φ : G →* K), φ.ker = H := by
  constructor
  · intro hN
    exact ⟨G ⧸ H, inferInstance, QuotientGroup.mk' H, QuotientGroup.ker_mk' H⟩
  · rintro ⟨_, _, φ, rfl⟩
    exact inferInstance

private def cycle012_4 : alternatingGroup (Fin 4) :=
  ⟨Equiv.swap 0 1 * Equiv.swap 1 2, Equiv.Perm.mem_alternatingGroup.mpr (by decide)⟩

private def cycle013_4 : alternatingGroup (Fin 4) :=
  ⟨Equiv.swap 0 1 * Equiv.swap 1 3, Equiv.Perm.mem_alternatingGroup.mpr (by decide)⟩

private theorem alt4_not_comm : cycle012_4 * cycle013_4 ≠ cycle013_4 * cycle012_4 := by
  intro h
  have hval := congrArg (fun σ : alternatingGroup (Fin 4) => (σ : Equiv.Perm (Fin 4)) 0) h
  revert hval
  decide

theorem normal_o4_irrelevant :
    ((alternatingGroup (Fin 4)).Normal ∧ ∃ x y : alternatingGroup (Fin 4), x * y ≠ y * x) ∧
    (¬ Hswap3.Normal ∧ ∀ x y : Hswap3, x * y = y * x) := by
  refine ⟨⟨inferInstance, ⟨cycle012_4, cycle013_4, alt4_not_comm⟩⟩, ⟨Hswap3_not_normal, ?_⟩⟩
  rintro ⟨x, hx⟩ ⟨y, hy⟩
  apply Subtype.ext
  rw [Hswap3, Subgroup.mem_zpowers_iff] at hx hy
  rcases hx with ⟨a, rfl⟩
  rcases hy with ⟨b, rfl⟩
  simp only [Subgroup.coe_mul, ← zpow_add, add_comm]

theorem normal_o5_sufficient {G : Type*} [Group G] (H : Subgroup G) (hIdx : H.index = 2) :
    H.Normal :=
  Subgroup.normal_of_index_eq_two hIdx

theorem normal_o5_unnecessary :
    (⊥ : Subgroup (Multiplicative (ZMod 3))).Normal ∧
    (⊥ : Subgroup (Multiplicative (ZMod 3))).index ≠ 2 := by
  refine ⟨inferInstance, ?_⟩
  rw [Subgroup.index_bot, Nat.card_eq_fintype_card, Fintype.card_multiplicative, ZMod.card]
  norm_num

/-! ### 17. `reason.counterexample.normal_not_abelian` -/

theorem normal_not_abelian_o1_verdict :
    (alternatingGroup (Fin 4)).Normal ∧ ∃ x y : alternatingGroup (Fin 4), x * y ≠ y * x :=
  normal_o4_irrelevant.1

theorem normal_not_abelian_o2_verdict :
    (alternatingGroup (Fin 3)).Normal ∧ ∀ x y : alternatingGroup (Fin 3), x * y = y * x := by
  refine ⟨inferInstance, ?_⟩
  decide

theorem normal_not_abelian_o3_verdict :
    ¬ Hswap3.Normal ∧ ∀ x y : Hswap3, x * y = y * x :=
  normal_o4_irrelevant.2

theorem normal_not_abelian_o4_verdict {G : Type*} [Group G] :
    (Subgroup.center G).Normal ∧ ∀ x y : Subgroup.center G, x * y = y * x := by
  refine ⟨inferInstance, ?_⟩
  rintro ⟨x, hx⟩ ⟨y, hy⟩
  apply Subtype.ext
  exact (Subgroup.mem_center_iff.mp hx y).symm

/-! ### 18. `reason.proof.kernel_normal` -/

theorem kernel_normal_s1 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') (k : G) :
    k ∈ φ.ker ↔ φ k = 1 :=
  MonoidHom.mem_ker

theorem kernel_normal_s2 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') (g k : G) :
    φ (g * k * g⁻¹) = φ g * φ k * (φ g)⁻¹ := by
  simp

theorem kernel_normal_s3 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') (g k : G)
    (hk : φ k = 1) :
    φ g * φ k * (φ g)⁻¹ = 1 := by
  rw [hk, mul_one, mul_inv_cancel]

theorem kernel_normal_s4 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') (g k : G)
    (hk : k ∈ φ.ker) :
    g * k * g⁻¹ ∈ φ.ker := by
  rw [kernel_normal_s1, kernel_normal_s2]
  exact kernel_normal_s3 φ g k ((kernel_normal_s1 φ k).mp hk)

theorem kernel_normal_s5 {G G' : Type*} [Group G] [Group G'] (φ : G →* G') :
    φ.ker.Normal :=
  ⟨fun k hk g => kernel_normal_s4 φ g k hk⟩

end MathuaFormal.Reasoning.AbstractAlgebra
