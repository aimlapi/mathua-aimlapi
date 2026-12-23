/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Category Theory Reasoning Lab exercises
(`internal/reasoning/catalogue_category_theory.go`).
-/

namespace MathuaFormal.Reasoning.CategoryTheory

structure Cat where
  Obj : Type
  Hom : Obj → Obj → Type
  id : (X : Obj) → Hom X X
  comp : {X Y Z : Obj} → Hom X Y → Hom Y Z → Hom X Z
  id_comp : ∀ {X Y} (f : Hom X Y), comp (id X) f = f
  comp_id : ∀ {X Y} (f : Hom X Y), comp f (id Y) = f
  assoc : ∀ {W X Y Z} (f : Hom W X) (g : Hom X Y) (h : Hom Y Z),
    comp (comp f g) h = comp f (comp g h)

def Mono (C : Cat) {X Y : C.Obj} (f : C.Hom X Y) : Prop :=
  ∀ (Z : C.Obj) (a b : C.Hom Z X), C.comp a f = C.comp b f → a = b

def IsIso (C : Cat) {X Y : C.Obj} (f : C.Hom X Y) : Prop :=
  ∃ g : C.Hom Y X, C.comp f g = C.id X ∧ C.comp g f = C.id Y

def EndCat : Cat where
  Obj := Unit
  Hom := fun _ _ => Nat → Nat
  id := fun _ => fun n => n
  comp := fun f g => fun n => g (f n)
  id_comp := by
    intro X Y f
    funext n
    rfl
  comp_id := by
    intro X Y f
    funext n
    rfl
  assoc := by
    intro W X Y Z f g h
    funext n
    rfl

abbrev endComp (f g : Nat → Nat) : Nat → Nat := fun n => g (f n)
abbrev endMono (f : Nat → Nat) : Prop := Mono EndCat (X := ()) (Y := ()) f
abbrev endIso (f : Nat → Nat) : Prop := IsIso EndCat (X := ()) (Y := ()) f

def eId : Nat → Nat := fun n => n
def eSucc : Nat → Nat := fun n => n + 1
def ePred0 : Nat → Nat := fun n => if n = 0 then 0 else n - 1
def eConst0 : Nat → Nat := fun _ => 0
def eConst1 : Nat → Nat := fun _ => 1

private theorem end_id_comp (f : Nat → Nat) : endComp (EndCat.id ()) f = f := by
  funext n
  rfl

private theorem end_comp_id (f : Nat → Nat) : endComp f (EndCat.id ()) = f := by
  funext n
  rfl

private theorem eSucc_comp_ePred0 : endComp eSucc ePred0 = EndCat.id () := by
  funext n
  simp [EndCat, endComp, eSucc, ePred0]

private theorem ePred0_comp_eSucc_ne : endComp ePred0 eSucc ≠ EndCat.id () := by
  intro h
  have h0 := congrFun h 0
  simp [EndCat, endComp, ePred0, eSucc] at h0

private theorem eSucc_injective : Function.Injective eSucc := by
  intro a b h
  simp [eSucc] at h
  omega

private theorem mono_eSucc : endMono eSucc := by
  intro Z a b h
  have hnat : ∀ n, a n = b n := by
    intro n
    have hn := congrFun h n
    simp [EndCat, endComp, eSucc] at hn
    omega
  funext n
  exact hnat n

private theorem mono_eId : endMono eId := by
  intro Z a b h
  funext n
  have hn := congrFun h n
  simpa [EndCat, endComp, eId] using hn

private theorem not_mono_ePred0 : ¬ endMono ePred0 := by
  intro hm
  have h := hm () eConst0 eConst1 ?_
  · have h0 := congrFun h 0
    simp [eConst0, eConst1] at h0
  · funext n
    simp [EndCat, endComp, ePred0, eConst0, eConst1]

private theorem not_mono_eConst0 : ¬ endMono eConst0 := by
  intro hm
  have h := hm () eId eConst1 ?_
  · have h0 := congrFun h 0
    simp [eId, eConst1] at h0
  · funext n
    simp [EndCat, endComp, eConst0, eConst1]

private theorem not_iso_eSucc : ¬ endIso eSucc := by
  rintro ⟨g, _hfg, hgf⟩
  have h0 := congrFun hgf 0
  simp [EndCat, endComp, eSucc] at h0

private theorem not_iso_ePred0 : ¬ endIso ePred0 := by
  rintro ⟨g, hfg, _hgf⟩
  have h0 := congrFun hfg 0
  have h1 := congrFun hfg 1
  simp [EndCat, endComp, ePred0] at h0 h1
  rw [h0] at h1
  exact Nat.zero_ne_one h1

private theorem not_iso_eConst0 : ¬ endIso eConst0 := by
  rintro ⟨g, _hfg, hgf⟩
  have h1 := congrFun hgf 1
  simp [EndCat, endComp, eConst0] at h1

def eCyc : Nat → Nat := fun n =>
  if n = 0 then 1 else if n = 1 then 2 else if n = 2 then 0 else n

def eCycInv : Nat → Nat := fun n =>
  if n = 0 then 2 else if n = 1 then 0 else if n = 2 then 1 else n

private theorem eCyc_comp_eCycInv : endComp eCyc eCycInv = EndCat.id () := by
  funext n
  by_cases h0 : n = 0
  · subst h0; rfl
  · by_cases h1 : n = 1
    · subst h1; rfl
    · by_cases h2 : n = 2
      · subst h2; rfl
      · simp [EndCat, endComp, eCyc, eCycInv, h0, h1, h2]

private theorem eCycInv_comp_eCyc : endComp eCycInv eCyc = EndCat.id () := by
  funext n
  by_cases h0 : n = 0
  · subst h0; rfl
  · by_cases h1 : n = 1
    · subst h1; rfl
    · by_cases h2 : n = 2
      · subst h2; rfl
      · simp [EndCat, endComp, eCyc, eCycInv, h0, h1, h2]

private theorem eCyc_ne_eCycInv : eCyc ≠ eCycInv := by
  intro h
  have h0 := congrFun h 0
  simp [eCyc, eCycInv] at h0

/-! ### 1. `reason.assumption.isomorphism_witness` -/

theorem isomorphism_witness_sound (C : Cat) {X Y : C.Obj} (f : C.Hom X Y)
    (g : C.Hom Y X) (hfg : C.comp f g = C.id X)
    (hgf : C.comp g f = C.id Y) : IsIso C f :=
  ⟨g, hfg, hgf⟩

theorem isomorphism_witness_o1_necessary :
    ∃ (C : Cat) (X Y : C.Obj) (f : C.Hom X Y) (g : C.Hom Y X),
      C.comp g f = C.id Y ∧ ¬ IsIso C f := by
  refine ⟨EndCat, (), (), ePred0, eSucc, ?_, ?_⟩
  · exact eSucc_comp_ePred0
  · exact not_iso_ePred0

theorem isomorphism_witness_o2_necessary :
    ∃ (C : Cat) (X Y : C.Obj) (f : C.Hom X Y) (g : C.Hom Y X),
      C.comp f g = C.id X ∧ ¬ IsIso C f := by
  refine ⟨EndCat, (), (), eSucc, ePred0, ?_, ?_⟩
  · exact eSucc_comp_ePred0
  · exact not_iso_eSucc

theorem isomorphism_witness_o3_o4_irrelevant :
    endIso eCyc ∧ eCyc ≠ eCycInv ∧
      (∃ h k : EndCat.Hom () (), h ≠ k) := by
  refine ⟨⟨eCycInv, eCyc_comp_eCycInv, eCycInv_comp_eCyc⟩, eCyc_ne_eCycInv, ?_⟩
  refine ⟨EndCat.id (), eSucc, ?_⟩
  intro h
  have h0 := congrFun h 0
  simp [EndCat, endComp, eSucc] at h0

/-! ### 2. `reason.counterexample.mono_not_iso` -/

theorem mono_not_iso_o1_verdict :
    endMono eSucc ∧ ¬ endIso eSucc :=
  ⟨mono_eSucc, not_iso_eSucc⟩

theorem mono_not_iso_o2_verdict :
    endMono eId ∧ endIso eId := by
  refine ⟨mono_eId, ?_⟩
  exact ⟨eId, end_comp_id eId, end_id_comp eId⟩

theorem mono_not_iso_o3_verdict :
    ¬ endMono eConst0 ∧ ¬ endIso eConst0 :=
  ⟨not_mono_eConst0, not_iso_eConst0⟩

theorem mono_not_iso_o4_verdict :
    ¬ endMono ePred0 ∧ ¬ endIso ePred0 :=
  ⟨not_mono_ePred0, not_iso_ePred0⟩

/-! ### 3. `reason.proof.identity_uniqueness` -/

theorem identity_uniqueness_s1 (C : Cat) {X : C.Obj} (e : C.Hom X X)
    (hL : ∀ (Y : C.Obj) (f : C.Hom X Y), C.comp e f = f)
    (_hR : ∀ (Y : C.Obj) (f : C.Hom Y X), C.comp f e = f) :
    C.comp e (C.id X) = C.id X :=
  hL X (C.id X)

theorem identity_uniqueness_s2 (C : Cat) {X : C.Obj} (e : C.Hom X X) :
    C.comp e (C.id X) = e :=
  C.comp_id e

theorem identity_uniqueness_s3 (C : Cat) {X : C.Obj} (e : C.Hom X X)
    (hL : ∀ (Y : C.Obj) (f : C.Hom X Y), C.comp e f = f)
    (hR : ∀ (Y : C.Obj) (f : C.Hom Y X), C.comp f e = f) :
    C.comp e (C.id X) = C.id X ∧ C.comp e (C.id X) = e :=
  ⟨identity_uniqueness_s1 C e hL hR, identity_uniqueness_s2 C e⟩

theorem identity_uniqueness_s4 (C : Cat) {X : C.Obj} (e : C.Hom X X)
    (hL : ∀ (Y : C.Obj) (f : C.Hom X Y), C.comp e f = f)
    (hR : ∀ (Y : C.Obj) (f : C.Hom Y X), C.comp f e = f) :
    e = C.id X := by
  have h := identity_uniqueness_s3 C e hL hR
  exact h.2.symm.trans h.1

/-! ### 4. `reason.proof.inverse_uniqueness` -/

theorem inverse_uniqueness_s1 (C : Cat) {X Y : C.Obj} (g : C.Hom Y X) :
    g = C.comp (C.id Y) g :=
  (C.id_comp g).symm

theorem inverse_uniqueness_s2 (C : Cat) {X Y : C.Obj} (f : C.Hom X Y)
    (g h : C.Hom Y X) (hhf : C.comp h f = C.id Y) :
    C.comp (C.comp h f) g = C.comp (C.id Y) g := by
  rw [hhf]

theorem inverse_uniqueness_s3 (C : Cat) {X Y : C.Obj} (f : C.Hom X Y)
    (g h : C.Hom Y X) :
    C.comp (C.comp h f) g = C.comp h (C.comp f g) :=
  C.assoc h f g

theorem inverse_uniqueness_s4 (C : Cat) {X Y : C.Obj} (f : C.Hom X Y)
    (g h : C.Hom Y X) (hfg : C.comp f g = C.id X) :
    C.comp h (C.comp f g) = h := by
  rw [hfg, C.comp_id h]

theorem inverse_uniqueness_s5 (C : Cat) {X Y : C.Obj} (f : C.Hom X Y)
    (g h : C.Hom Y X) (hfg : C.comp f g = C.id X)
    (hgf : C.comp g f = C.id Y) (hhf : C.comp h f = C.id Y) :
    g = h := by
  calc g = C.comp (C.id Y) g := inverse_uniqueness_s1 C g
    _ = C.comp (C.comp h f) g := (inverse_uniqueness_s2 C f g h hhf).symm
    _ = C.comp h (C.comp f g) := inverse_uniqueness_s3 C f g h
    _ = h := inverse_uniqueness_s4 C f g h hfg

/-! ### 5. `reason.assumption.mono_composition_conditions` -/

theorem mono_composition_conditions_sound (C : Cat) {W X Y : C.Obj}
    (f : C.Hom W X) (g : C.Hom X Y)
    (hf : Mono C f) (hg : Mono C g) : Mono C (C.comp f g) := by
  intro Z a b hab
  have hmid : C.comp a f = C.comp b f := by
    refine hg Z (C.comp a f) (C.comp b f) ?_
    rw [C.assoc a f g, C.assoc b f g]
    exact hab
  exact hf Z a b hmid

theorem mono_composition_conditions_o1_necessary :
    ∃ (f g : EndCat.Hom () ()), endMono g ∧ ¬ endMono (endComp f g) := by
  refine ⟨eConst0, eId, mono_eId, ?_⟩
  intro hm
  have h := hm () eId eConst1 ?_
  · have h0 := congrFun h 0
    simp [eId, eConst1] at h0
  · funext n
    simp [EndCat, endComp, eConst0, eConst1]

theorem mono_composition_conditions_o2_necessary :
    ∃ (f g : EndCat.Hom () ()), endMono f ∧ ¬ endMono (endComp f g) := by
  refine ⟨eId, eConst0, mono_eId, ?_⟩
  intro hm
  have h := hm () eId eConst1 ?_
  · have h0 := congrFun h 0
    simp [eId, eConst1] at h0
  · funext n
    simp [EndCat, endComp, eId, eConst0, eConst1]

theorem mono_composition_conditions_o3_o4_irrelevant :
    endMono eSucc ∧ endMono (endComp eSucc (EndCat.id ())) ∧
      ¬ endIso (endComp eSucc (EndCat.id ())) ∧
      (∃ h k : EndCat.Hom () (), h ≠ k) := by
  have hcomp : endComp eSucc (EndCat.id ()) = eSucc := end_comp_id eSucc
  refine ⟨mono_eSucc, by simpa [hcomp] using mono_eSucc, by simpa [hcomp] using not_iso_eSucc, ?_⟩
  refine ⟨EndCat.id (), eSucc, ?_⟩
  intro h
  have h0 := congrFun h 0
  simp [EndCat, endComp, eSucc] at h0

/-! ### 6. `reason.counterexample.mono_comp_converse` -/

theorem mono_comp_converse_o1_verdict :
    endMono (endComp eSucc ePred0) ∧ ¬ endMono ePred0 := by
  have hcomp : endComp eSucc ePred0 = eId := by
    funext n
    simp [EndCat, eSucc, ePred0, eId]
  rw [hcomp]
  exact ⟨mono_eId, not_mono_ePred0⟩

theorem mono_comp_converse_o2_verdict :
    endMono (endComp eId eId) ∧ endMono eId := by
  have hcomp : endComp eId eId = eId := by
    funext n
    rfl
  rw [hcomp]
  exact ⟨mono_eId, mono_eId⟩

theorem mono_comp_converse_o3_verdict :
    ¬ endMono (endComp ePred0 eSucc) ∧ endMono eSucc := by
  refine ⟨?_, mono_eSucc⟩
  intro hm
  have h := hm () eConst0 eConst1 ?_
  · have h0 := congrFun h 0
    simp [eConst0, eConst1] at h0
  · funext n
    simp [EndCat, ePred0, eSucc, eConst0, eConst1]

theorem mono_comp_converse_o4_verdict :
    ¬ endMono (endComp eConst0 eConst0) ∧ ¬ endMono eConst0 := by
  have hcomp : endComp eConst0 eConst0 = eConst0 := by
    funext n
    simp [EndCat, eConst0]
  rw [hcomp]
  exact ⟨not_mono_eConst0, not_mono_eConst0⟩

end MathuaFormal.Reasoning.CategoryTheory
