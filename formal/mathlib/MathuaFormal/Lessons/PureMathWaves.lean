/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Phase 4+ Pure Mathematics lesson verification (`MathuaFormal.Lessons.PureMathWaves`).
Formalizes core theorem statements across all five Pure Mathematics expansion waves
(Waves 12-16): Mathematical Logic, Category Theory, Algebraic Geometry,
Functional Analysis and Differential Geometry.
-/
import Mathlib.ModelTheory.Satisfiability
import Mathlib.CategoryTheory.Iso
import Mathlib.Algebra.MvPolynomial.Basic
import Mathlib.RingTheory.Ideal.Operations
import Mathlib.Analysis.Seminorm
import Mathlib.Analysis.Normed.Algebra.Basic
import Mathlib.Geometry.Manifold.ContMDiff.Basic
import Mathlib.Geometry.Manifold.MFDeriv.Basic

namespace MathuaFormal.Lessons.PureMathWaves

/-! ### Wave 12: Mathematical Logic (`logic.first_order.consequence`, `logic.first_order.compactness`) -/

section Logic

open FirstOrder Language

theorem fo_satisfiable_mono {L : Language} {T₁ T₂ : L.Theory}
    (hsub : T₁ ⊆ T₂) (hsat : T₂.IsSatisfiable) : T₁.IsSatisfiable :=
  hsat.mono hsub

theorem fo_models_subset {L : Language} {M : Type*} [L.Structure M]
    {T₁ T₂ : L.Theory} (hsub : T₁ ⊆ T₂) (hM : M ⊨ T₂) : M ⊨ T₁ := by
  rw [Theory.model_iff] at hM ⊢
  intro φ hφ
  exact hM φ (hsub hφ)

theorem fo_compactness_iff {L : Language} (T : L.Theory) :
    T.IsSatisfiable ↔ T.IsFinitelySatisfiable :=
  Theory.isSatisfiable_iff_isFinitelySatisfiable

theorem fo_compactness_finite_subtheory {L : Language} {T : L.Theory}
    (hfin : ∀ T₀ : Finset L.Sentence, (T₀ : L.Theory) ⊆ T → Theory.IsSatisfiable (T₀ : L.Theory)) :
    T.IsSatisfiable :=
  Theory.isSatisfiable_iff_isFinitelySatisfiable.2 hfin

end Logic

/-! ### Wave 13: Category Theory (`cat.basics.isomorphisms`, `cat.functors.functor`) -/

section CategoryTheory

open CategoryTheory

theorem iso_inv_unique {C : Type*} [Category C] {X Y : C}
    (f : X ⟶ Y) (g₁ g₂ : Y ⟶ X)
    (h₁ : g₁ ≫ f = 𝟙 Y) (h₂ : f ≫ g₂ = 𝟙 X) : g₁ = g₂ := by
  calc g₁ = g₁ ≫ 𝟙 X := (Category.comp_id g₁).symm
    _ = g₁ ≫ (f ≫ g₂) := by rw [h₂]
    _ = (g₁ ≫ f) ≫ g₂ := (Category.assoc g₁ f g₂).symm
    _ = 𝟙 Y ≫ g₂ := by rw [h₁]
    _ = g₂ := Category.id_comp g₂

theorem iso_comp_closed {C : Type*} [Category C] {X Y Z : C}
    (f : X ⟶ Y) (g : Y ⟶ Z) [IsIso f] [IsIso g] : IsIso (f ≫ g) :=
  inferInstance

theorem functor_preserves_iso {C D : Type*} [Category C] [Category D]
    (F : C ⥤ D) {X Y : C} (f : X ⟶ Y) [IsIso f] : IsIso (F.map f) :=
  inferInstance

theorem functor_preserves_id_and_comp {C D : Type*} [Category C] [Category D]
    (F : C ⥤ D) {X Y Z : C} (f : X ⟶ Y) (g : Y ⟶ Z) :
    F.map (𝟙 X) = 𝟙 (F.obj X) ∧ F.map (f ≫ g) = F.map f ≫ F.map g :=
  ⟨F.map_id X, F.map_comp f g⟩

end CategoryTheory

/-! ### Wave 14: Algebraic Geometry (`ag.affine.vanishing_ideal`, `ag.affine.zariski`) -/

section AlgebraicGeometry

def affineZeroLocus {σ K : Type*} [CommRing K] (I : Ideal (MvPolynomial σ K)) :
    Set (σ → K) :=
  {x | ∀ f ∈ I, MvPolynomial.eval x f = 0}

def affineVanishingIdeal {σ K : Type*} [CommRing K] (S : Set (σ → K)) :
    Ideal (MvPolynomial σ K) where
  carrier := {f | ∀ x ∈ S, MvPolynomial.eval x f = 0}
  add_mem' {f g} hf hg x hx := by simp [hf x hx, hg x hx]
  zero_mem' x _ := by simp
  smul_mem' c {f} hf x hx := by simp [hf x hx]

theorem zeroLocus_antitone {σ K : Type*} [CommRing K]
    {I J : Ideal (MvPolynomial σ K)} (h : I ≤ J) :
    affineZeroLocus J ⊆ affineZeroLocus I := by
  intro x hx f hf
  exact hx f (h hf)

theorem vanishingIdeal_antitone {σ K : Type*} [CommRing K]
    {S T : Set (σ → K)} (h : S ⊆ T) :
    affineVanishingIdeal T ≤ affineVanishingIdeal S := by
  intro f hf x hx
  exact hf x (h hx)

theorem zariski_zero_and_top {σ K : Type*} [CommRing K] [Nontrivial K] :
    affineZeroLocus (⊥ : Ideal (MvPolynomial σ K)) = Set.univ ∧
    affineZeroLocus (⊤ : Ideal (MvPolynomial σ K)) = ∅ := by
  constructor
  · ext x
    simp [affineZeroLocus]
  · ext x
    simp only [affineZeroLocus, Set.mem_setOf_eq, Set.mem_empty_iff_false, iff_false, not_forall]
    refine ⟨1, Submodule.mem_top, ?_⟩
    simp

theorem zariski_mul_eq_union {σ K : Type*} [CommRing K] [IsDomain K]
    (I J : Ideal (MvPolynomial σ K)) :
    affineZeroLocus (I * J) = affineZeroLocus I ∪ affineZeroLocus J := by
  ext x
  constructor
  · intro hx
    by_contra hnot
    simp only [Set.mem_union, not_or] at hnot
    obtain ⟨hI, hJ⟩ := hnot
    simp only [affineZeroLocus, Set.mem_setOf_eq, not_forall] at hI hJ
    rcases hI with ⟨f, hfI, hfx⟩
    rcases hJ with ⟨g, hgJ, hgx⟩
    have hfg : MvPolynomial.eval x (f * g) = 0 := hx (f * g) (Ideal.mul_mem_mul hfI hgJ)
    rw [map_mul] at hfg
    exact mul_ne_zero hfx hgx hfg
  · rintro (hxI | hxJ)
    · intro h hh
      refine Submodule.mul_induction_on hh ?_ ?_
      · intro f hf g _
        rw [map_mul, hxI f hf, zero_mul]
      · intro a b ha hb
        rw [map_add, ha, hb, add_zero]
    · intro h hh
      refine Submodule.mul_induction_on hh ?_ ?_
      · intro f _ g hg
        rw [map_mul, hxJ g hg, mul_zero]
      · intro a b ha hb
        rw [map_add, ha, hb, add_zero]

end AlgebraicGeometry

/-! ### Wave 15: Functional Analysis (`fa.topological_vs.seminorms`, `fa.banach_algebras.units_group`) -/

section FunctionalAnalysis

theorem seminorm_nonneg_and_zero {𝕜 E : Type*} [SeminormedRing 𝕜] [AddCommGroup E] [Module 𝕜 E]
    (p : Seminorm 𝕜 E) (x : E) :
    0 ≤ p x ∧ p 0 = 0 :=
  ⟨apply_nonneg p x, map_zero p⟩

theorem seminorm_reverse_triangle {𝕜 E : Type*} [SeminormedRing 𝕜] [AddCommGroup E] [Module 𝕜 E]
    (p : Seminorm 𝕜 E) (x y : E) :
    |p x - p y| ≤ p (x - y) :=
  abs_sub_map_le_sub p x y

theorem banach_algebra_norm_mul_le {𝕜 A : Type*} [NontriviallyNormedField 𝕜]
    [NormedRing A] [NormedAlgebra 𝕜 A] (a b : A) :
    ‖a * b‖ ≤ ‖a‖ * ‖b‖ :=
  norm_mul_le a b

theorem banach_algebra_unit_inv_unique {A : Type*} [NormedRing A]
    (u : Aˣ) (v : A) (h : (u : A) * v = 1) : v = (↑u⁻¹ : A) := by
  calc v = 1 * v := (one_mul v).symm
    _ = ((↑u⁻¹ : A) * (u : A)) * v := by rw [u.inv_mul]
    _ = (↑u⁻¹ : A) * ((u : A) * v) := mul_assoc _ _ _
    _ = (↑u⁻¹ : A) * 1 := by rw [h]
    _ = (↑u⁻¹ : A) := mul_one _

end FunctionalAnalysis

/-! ### Wave 16: Differential Geometry (`diffgeo.manifolds.smooth_maps`, `diffgeo.manifolds.tangent_map`) -/

section DifferentialGeometry

open Manifold

theorem manifold_id_smooth {𝕜 : Type*} [NontriviallyNormedField 𝕜]
    {E : Type*} [NormedAddCommGroup E] [NormedSpace 𝕜 E]
    {H : Type*} [TopologicalSpace H] (I : ModelWithCorners 𝕜 E H)
    {M : Type*} [TopologicalSpace M] [ChartedSpace H M]
    (n : WithTop ℕ∞) :
    ContMDiff I I n (id : M → M) :=
  contMDiff_id

theorem manifold_comp_smooth {𝕜 : Type*} [NontriviallyNormedField 𝕜]
    {E : Type*} [NormedAddCommGroup E] [NormedSpace 𝕜 E]
    {H : Type*} [TopologicalSpace H] {I : ModelWithCorners 𝕜 E H}
    {M : Type*} [TopologicalSpace M] [ChartedSpace H M]
    {E' : Type*} [NormedAddCommGroup E'] [NormedSpace 𝕜 E']
    {H' : Type*} [TopologicalSpace H'] {I' : ModelWithCorners 𝕜 E' H'}
    {M' : Type*} [TopologicalSpace M'] [ChartedSpace H' M']
    {E'' : Type*} [NormedAddCommGroup E''] [NormedSpace 𝕜 E'']
    {H'' : Type*} [TopologicalSpace H''] {I'' : ModelWithCorners 𝕜 E'' H''}
    {M'' : Type*} [TopologicalSpace M''] [ChartedSpace H'' M'']
    {n : WithTop ℕ∞} {f : M → M'} {g : M' → M''}
    (hg : ContMDiff I' I'' n g) (hf : ContMDiff I I' n f) :
    ContMDiff I I'' n (g ∘ f) :=
  hg.comp hf

theorem manifold_tangent_chain_rule {𝕜 : Type*} [NontriviallyNormedField 𝕜]
    {E : Type*} [NormedAddCommGroup E] [NormedSpace 𝕜 E]
    {H : Type*} [TopologicalSpace H] {I : ModelWithCorners 𝕜 E H}
    {M : Type*} [TopologicalSpace M] [ChartedSpace H M]
    {E' : Type*} [NormedAddCommGroup E'] [NormedSpace 𝕜 E']
    {H' : Type*} [TopologicalSpace H'] {I' : ModelWithCorners 𝕜 E' H'}
    {M' : Type*} [TopologicalSpace M'] [ChartedSpace H' M']
    {E'' : Type*} [NormedAddCommGroup E''] [NormedSpace 𝕜 E'']
    {H'' : Type*} [TopologicalSpace H''] {I'' : ModelWithCorners 𝕜 E'' H''}
    {M'' : Type*} [TopologicalSpace M''] [ChartedSpace H'' M'']
    {f : M → M'} {g : M' → M''} {x : M}
    (hg : MDifferentiableAt I' I'' g (f x)) (hf : MDifferentiableAt I I' f x) :
    mfderiv I I'' (g ∘ f) x = (mfderiv I' I'' g (f x)).comp (mfderiv I I' f x) :=
  mfderiv_comp x hg hf

end DifferentialGeometry

end MathuaFormal.Lessons.PureMathWaves
