/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Algebraic Geometry Reasoning Lab exercises
(`internal/reasoning/catalogue_algebraic_geometry.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Data.ZMod.Basic
import Mathlib.Data.Set.Finite.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.AlgebraicGeometry

def VanishingIdeal {X : Type} (V : Set X) : Set (X → ℝ) :=
  {f | ∀ x ∈ V, f x = 0}

/-! ### 1. `reason.assumption.vanishing_ideal_closure` -/

theorem vanishing_ideal_closure_sound {X : Type} (V : Set X) :
    (fun _ : X => (0 : ℝ)) ∈ VanishingIdeal V ∧
      (∀ f g : X → ℝ, f ∈ VanishingIdeal V → g ∈ VanishingIdeal V →
        (fun x => f x + g x) ∈ VanishingIdeal V) ∧
      (∀ h f : X → ℝ, f ∈ VanishingIdeal V →
        (fun x => h x * f x) ∈ VanishingIdeal V) := by
  constructor
  · intro x _hx
    rfl
  constructor
  · intro f g hf hg x hx
    simp [hf x hx, hg x hx]
  · intro h f hf x hx
    simp [hf x hx]

theorem vanishing_ideal_closure_o1_necessary :
    ∃ (X : Type) (I : Set (X → ℝ)),
      (∀ f g : X → ℝ, f ∈ I → g ∈ I → (fun x => f x + g x) ∈ I) ∧
      (∀ h f : X → ℝ, f ∈ I → (fun x => h x * f x) ∈ I) ∧
      (fun _ : X => (0 : ℝ)) ∉ I := by
  refine ⟨Unit, ∅, ?_, ?_, ?_⟩
  · intro f g hf
    exact hf.elim
  · intro h f hf
    exact hf.elim
  · simp

theorem vanishing_ideal_closure_o2_necessary :
    ∃ (X : Type) (I : Set (X → ℝ)),
      (fun _ : X => (0 : ℝ)) ∈ I ∧
      (∀ h f : X → ℝ, f ∈ I → (fun x => h x * f x) ∈ I) ∧
      ¬ (∀ f g : X → ℝ, f ∈ I → g ∈ I → (fun x => f x + g x) ∈ I) := by
  let I : Set (Bool → ℝ) := {f | f true = 0 ∨ f false = 0}
  refine ⟨Bool, I, ?_, ?_, ?_⟩
  · simp [I]
  · intro h f hf
    rcases hf with hf | hf
    · left; simp [hf]
    · right; simp [hf]
  · intro hadd
    let f : Bool → ℝ := fun b => if b then 0 else 1
    let g : Bool → ℝ := fun b => if b then 1 else 0
    have hf : f ∈ I := by left; simp [f]
    have hg : g ∈ I := by right; simp [g]
    have hsum := hadd f g hf hg
    rcases hsum with h | h
    · norm_num [f, g] at h
    · norm_num [f, g] at h

theorem vanishing_ideal_closure_o3_necessary :
    ∃ (X : Type) (I : Set (X → ℝ)),
      (fun _ : X => (0 : ℝ)) ∈ I ∧
      (∀ f g : X → ℝ, f ∈ I → g ∈ I → (fun x => f x + g x) ∈ I) ∧
      ¬ (∀ h f : X → ℝ, f ∈ I → (fun x => h x * f x) ∈ I) := by
  let I : Set (Unit → ℝ) := {f | 0 ≤ f ()}
  refine ⟨Unit, I, ?_, ?_, ?_⟩
  · simp [I]
  · intro f g hf hg
    simp only [I, Set.mem_setOf_eq] at hf hg ⊢
    linarith
  · intro hmul
    let h : Unit → ℝ := fun _ => -1
    let f : Unit → ℝ := fun _ => 1
    have hf : f ∈ I := by simp [I, f]
    have hprod := hmul h f hf
    simp only [I, Set.mem_setOf_eq] at hprod
    norm_num [h, f] at hprod

theorem vanishing_ideal_closure_o4_o5_irrelevant :
    let I := VanishingIdeal ({0, 1} : Set ℝ)
    (fun x : ℝ => x * (x - 1)) ∈ I ∧
      (fun x : ℝ => x) ∉ I ∧
      (fun x : ℝ => x - 1) ∉ I ∧
      (fun _ : ℝ => (1 : ℝ)) ∉ I := by
  dsimp only [VanishingIdeal, Set.mem_setOf_eq]
  constructor
  · intro x hx
    simp only [Set.mem_insert_iff, Set.mem_singleton_iff] at hx
    rcases hx with rfl | rfl <;> norm_num
  constructor
  · intro h
    have h1 := h 1 (by simp)
    norm_num at h1
  constructor
  · intro h
    have h0 := h 0 (by simp)
    norm_num at h0
  · intro h
    have h0 := h 0 (by simp)
    norm_num at h0

/-! ### 2. `reason.assumption.vanishing_ideal_radical` -/

theorem vanishing_ideal_radical_sound {X : Type} (V : Set X) (f : X → ℝ) (n : ℕ)
    (h : ∀ x ∈ V, (f x) ^ n = 0) : ∀ x ∈ V, f x = 0 := by
  intro x hx
  have hx0 := h x hx
  by_contra hfx
  exact (pow_ne_zero n hfx) hx0

theorem vanishing_ideal_radical_o1_necessary :
    ((2 : ZMod 4) ^ 2 = 0) ∧ (2 : ZMod 4) ≠ 0 := by
  decide

theorem vanishing_ideal_radical_o2_o3_o4_o5_irrelevant :
    (∀ (f : ℝ → ℝ), (∀ x ∈ (∅ : Set ℝ), f x ^ 0 = 0) →
        ∀ x ∈ (∅ : Set ℝ), f x = 0) ∧
      (∀ (f : ℝ → ℝ) (n : ℕ),
        (∀ x ∈ ({0, 1} : Set ℝ), f x ^ n = 0) →
        ∀ x ∈ ({0, 1} : Set ℝ), f x = 0) := by
  constructor
  · intro _f _h x hx
    exact hx.elim
  · intro f n h x hx
    have hx0 := h x hx
    by_contra hfx
    exact (pow_ne_zero n hfx) hx0

/-! ### 3. `reason.counterexample.real_quadric_empty` -/

def QuadHyp (a b c d e : ℝ) : Prop :=
  a ≠ 0 ∨ b ≠ 0 ∨ c ≠ 0 ∨ d ≠ 0

def QuadZeroNonempty (a b c d e : ℝ) : Prop :=
  ∃ z : ℝ × ℝ, a * z.1 ^ 2 + b * z.2 ^ 2 + c * z.1 + d * z.2 + e = 0

theorem real_quadric_empty_o1_verdict :
    QuadHyp 1 1 0 0 1 ∧ ¬ QuadZeroNonempty 1 1 0 0 1 := by
  constructor
  · norm_num [QuadHyp]
  · intro h
    rcases h with ⟨z, hz⟩
    have hx := sq_nonneg z.1
    have hy := sq_nonneg z.2
    norm_num at hz
    nlinarith

theorem real_quadric_empty_o2_verdict :
    QuadHyp 1 1 0 0 0 ∧ QuadZeroNonempty 1 1 0 0 0 := by
  constructor
  · norm_num [QuadHyp]
  · exact ⟨(0, 0), by norm_num⟩

theorem real_quadric_empty_o3_verdict :
    QuadHyp 1 0 0 (-1) 0 ∧ QuadZeroNonempty 1 0 0 (-1) 0 := by
  constructor
  · norm_num [QuadHyp]
  · exact ⟨(0, 0), by norm_num⟩

theorem real_quadric_empty_o4_verdict :
    ¬ QuadHyp 0 0 0 0 1 ∧ ¬ QuadZeroNonempty 0 0 0 0 1 := by
  constructor
  · norm_num [QuadHyp]
  · intro h
    rcases h with ⟨z, hz⟩
    have hz' : (1 : ℝ) = 0 := by simpa using hz
    exact one_ne_zero hz'

/-! ### 4. `reason.counterexample.quadratic_not_finite` -/

def QuadZeroFinite (a b c d e : ℝ) : Prop :=
  {z : ℝ × ℝ | a * z.1 ^ 2 + b * z.2 ^ 2 + c * z.1 + d * z.2 + e = 0}.Finite

theorem quadratic_not_finite_o1_verdict :
    QuadHyp 0 0 1 0 0 ∧ ¬ QuadZeroFinite 0 0 1 0 0 := by
  constructor
  · norm_num [QuadHyp]
  · intro hfin
    let f : ℝ → ℝ × ℝ := fun t => ((0 : ℝ), t)
    have hinj : Function.Injective f := by
      intro a b hab
      exact congrArg Prod.snd hab
    have hmem : ∀ t : ℝ, f t ∈
        {z : ℝ × ℝ | 0 * z.1 ^ 2 + 0 * z.2 ^ 2 + 1 * z.1 + 0 * z.2 + 0 = 0} := by
      intro t
      simp [f]
    have hInf : ({z : ℝ × ℝ |
        0 * z.1 ^ 2 + 0 * z.2 ^ 2 + 1 * z.1 + 0 * z.2 + 0 = 0} : Set (ℝ × ℝ)).Infinite :=
      Set.infinite_of_injective_forall_mem (f := f) hinj hmem
    exact hInf hfin

theorem quadratic_not_finite_o2_verdict :
    QuadHyp 1 1 0 0 0 ∧ QuadZeroFinite 1 1 0 0 0 := by
  constructor
  · norm_num [QuadHyp]
  · have hsub : {z : ℝ × ℝ | 1 * z.1 ^ 2 + 1 * z.2 ^ 2 + 0 * z.1 + 0 * z.2 + 0 = 0} ⊆
        {(0, 0)} := by
      intro z hz
      simp only [Set.mem_setOf_eq, Set.mem_singleton_iff] at hz ⊢
      have hx := sq_nonneg z.1
      have hy := sq_nonneg z.2
      have hz1 : z.1 = 0 := by nlinarith
      have hz2 : z.2 = 0 := by nlinarith
      exact Prod.ext hz1 hz2
    exact (Set.finite_singleton ((0 : ℝ), (0 : ℝ))).subset hsub

theorem quadratic_not_finite_o3_verdict :
    ¬ QuadHyp 0 0 0 0 0 ∧ ¬ QuadZeroFinite 0 0 0 0 0 := by
  constructor
  · norm_num [QuadHyp]
  · intro hfin
    let f : ℝ → ℝ × ℝ := fun t => (t, (0 : ℝ))
    have hinj : Function.Injective f := by
      intro a b hab
      exact congrArg Prod.fst hab
    have hmem : ∀ t : ℝ, f t ∈
        {z : ℝ × ℝ | 0 * z.1 ^ 2 + 0 * z.2 ^ 2 + 0 * z.1 + 0 * z.2 + 0 = 0} := by
      intro t
      simp [f]
    have hInf : ({z : ℝ × ℝ |
        0 * z.1 ^ 2 + 0 * z.2 ^ 2 + 0 * z.1 + 0 * z.2 + 0 = 0} : Set (ℝ × ℝ)).Infinite :=
      Set.infinite_of_injective_forall_mem (f := f) hinj hmem
    exact hInf hfin

theorem quadratic_not_finite_o4_verdict :
    QuadHyp 1 1 0 0 1 ∧ QuadZeroFinite 1 1 0 0 1 := by
  constructor
  · norm_num [QuadHyp]
  · have hsub : {z : ℝ × ℝ | 1 * z.1 ^ 2 + 1 * z.2 ^ 2 + 0 * z.1 + 0 * z.2 + 1 = 0} ⊆
        (∅ : Set (ℝ × ℝ)) := by
      intro z hz
      simp only [Set.mem_setOf_eq] at hz
      have hzsimple : z.1 ^ 2 + z.2 ^ 2 + 1 = 0 := by simpa using hz
      have hx := sq_nonneg z.1
      have hy := sq_nonneg z.2
      nlinarith
    exact (Set.finite_empty).subset hsub

/-! ### 5. `reason.proof.vanishing_ideal_addition` -/

theorem vanishing_ideal_addition_s1 {X : Type} (V : Set X) (f g : X → ℝ)
    (hf : f ∈ VanishingIdeal V) (hg : g ∈ VanishingIdeal V) :
    f ∈ VanishingIdeal V ∧ g ∈ VanishingIdeal V :=
  ⟨hf, hg⟩

theorem vanishing_ideal_addition_s2 {X : Type} (V : Set X) (f : X → ℝ)
    (hf : f ∈ VanishingIdeal V) (x : X) (hx : x ∈ V) : f x = 0 :=
  hf x hx

theorem vanishing_ideal_addition_s3 {X : Type} (V : Set X) (g : X → ℝ)
    (hg : g ∈ VanishingIdeal V) (x : X) (hx : x ∈ V) : g x = 0 :=
  hg x hx

theorem vanishing_ideal_addition_s4 {X : Type} (V : Set X) (f g : X → ℝ)
    (hf : f ∈ VanishingIdeal V) (hg : g ∈ VanishingIdeal V)
    (x : X) (hx : x ∈ V) : f x + g x = 0 := by
  have hf0 := vanishing_ideal_addition_s2 V f hf x hx
  have hg0 := vanishing_ideal_addition_s3 V g hg x hx
  linarith

theorem vanishing_ideal_addition_s5 {X : Type} (V : Set X) (f g : X → ℝ)
    (hf : f ∈ VanishingIdeal V) (hg : g ∈ VanishingIdeal V) :
    (fun x => f x + g x) ∈ VanishingIdeal V := by
  intro x hx
  exact vanishing_ideal_addition_s4 V f g hf hg x hx

/-! ### 6. `reason.proof.conic_factorization` -/

theorem conic_factorization_s1 (x y : ℝ) :
    (x - y) * (x + y) = x ^ 2 - y ^ 2 := by
  ring

theorem conic_factorization_s2 (x y : ℝ) (h : x ^ 2 - y ^ 2 = 0) :
    (x - y) * (x + y) = 0 := by
  rw [conic_factorization_s1 x y]
  exact h

theorem conic_factorization_s3 (x y : ℝ) (h : (x - y) * (x + y) = 0) :
    x - y = 0 ∨ x + y = 0 :=
  mul_eq_zero.mp h

theorem conic_factorization_s4 (x y : ℝ) (h : x - y = 0) : x = y := by
  linarith

theorem conic_factorization_s5 (x y : ℝ) (h : x ^ 2 - y ^ 2 = 0) :
    x = y ∨ x = -y := by
  have hprod := conic_factorization_s2 x y h
  rcases conic_factorization_s3 x y hprod with h1 | h2
  · left
    exact conic_factorization_s4 x y h1
  · right
    linarith

end MathuaFormal.Reasoning.AlgebraicGeometry
