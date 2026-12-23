/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Mathematical Physics Reasoning Lab exercises
(`internal/reasoning/catalogue_mathematical_physics.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.MathematicalPhysics

/-! ### 1. `reason.assumption.symplectic_form_conditions` -/

abbrev Vec2 := ℝ × ℝ

noncomputable def stdOmega (u v : Vec2) : ℝ := u.1 * v.2 - u.2 * v.1
noncomputable def dot2 (u v : Vec2) : ℝ := u.1 * v.1 + u.2 * v.2

theorem symplectic_form_conditions_sound :
    (∀ v : Vec2, stdOmega v v = 0) ∧
      (∀ v : Vec2, (∀ w : Vec2, stdOmega v w = 0) → v = (0, 0)) ∧
      stdOmega (1, 0) (0, 1) = 1 ∧ stdOmega (0, 1) (1, 0) = -1 := by
  refine ⟨?_, ?_, ?_, ?_⟩
  · intro v
    unfold stdOmega
    ring
  · intro v hv
    have h1 : v.1 = 0 := by
      have := hv (0, 1)
      simpa [stdOmega] using this
    have h2 : v.2 = 0 := by
      have := hv (1, 0)
      have hneg : -v.2 = 0 := by simpa [stdOmega] using this
      linarith
    exact Prod.ext h1 h2
  · norm_num [stdOmega]
  · norm_num [stdOmega]

theorem symplectic_form_conditions_o1_necessary :
    (∀ v : Vec2, (∀ w : Vec2, dot2 v w = 0) → v = (0, 0)) ∧
      ¬ (∀ v : Vec2, dot2 v v = 0) := by
  constructor
  · intro v hv
    have h1 : v.1 = 0 := by
      have := hv (1, 0)
      simpa [dot2] using this
    have h2 : v.2 = 0 := by
      have := hv (0, 1)
      simpa [dot2] using this
    exact Prod.ext h1 h2
  · intro h
    have h10 := h (1, 0)
    norm_num [dot2] at h10

theorem symplectic_form_conditions_o2_necessary :
    (∀ v : Vec2, (fun _ _ : Vec2 => (0 : ℝ)) v v = 0) ∧
      ¬ (∀ v : Vec2, (∀ w : Vec2, (fun _ _ : Vec2 => (0 : ℝ)) v w = 0) →
        v = (0, 0)) := by
  constructor
  · intro v
    rfl
  · intro h
    have hv := h (1, 0) (by intro w; rfl)
    have hfst := congrArg Prod.fst hv
    norm_num at hfst

theorem symplectic_form_conditions_o3_necessary :
    (∀ x : ℝ, (fun _ _ : ℝ => (0 : ℝ)) x x = 0) ∧
      ¬ (∀ x : ℝ, (∀ y : ℝ, (fun _ _ : ℝ => (0 : ℝ)) x y = 0) → x = 0) := by
  constructor
  · intro x
    rfl
  · intro h
    have hv := h (1 : ℝ) (by intro y; rfl)
    norm_num at hv

theorem symplectic_form_conditions_o4_o5_irrelevant :
    ¬ (∀ v : Vec2, stdOmega v v > 0) ∧
      (∀ v : Vec2, (fun u w : Vec2 => (2 : ℝ) * stdOmega u w) v v = 0) := by
  constructor
  · intro h
    have h10 := h (1, 0)
    norm_num [stdOmega] at h10
  · intro v
    unfold stdOmega
    ring

/-! ### 2. `reason.assumption.lorentzian_metric_conditions` -/

structure Vec4 where
  t : ℝ
  x : ℝ
  y : ℝ
  z : ℝ

noncomputable def mink (u v : Vec4) : ℝ :=
  -u.t * v.t + u.x * v.x + u.y * v.y + u.z * v.z

noncomputable def eT : Vec4 := ⟨1, 0, 0, 0⟩
noncomputable def eX : Vec4 := ⟨0, 1, 0, 0⟩
noncomputable def eY : Vec4 := ⟨0, 0, 1, 0⟩
noncomputable def eZ : Vec4 := ⟨0, 0, 0, 1⟩

theorem lorentzian_metric_conditions_sound :
    (∀ u v : Vec4, mink u v = mink v u) ∧
      (∀ u : Vec4, (∀ v : Vec4, mink u v = 0) → u = ⟨0, 0, 0, 0⟩) ∧
      mink eT eT = -1 ∧ mink eX eX = 1 ∧ mink eY eY = 1 ∧ mink eZ eZ = 1 := by
  refine ⟨?_, ?_, ?_, ?_, ?_, ?_⟩
  · intro u v
    unfold mink
    ring
  · intro u hu
    have ht : u.t = 0 := by
      have h : -u.t = 0 := by simpa [mink, eT] using hu eT
      linarith
    have hx : u.x = 0 := by
      have h : u.x = 0 := by simpa [mink, eX] using hu eX
      exact h
    have hy : u.y = 0 := by
      have h : u.y = 0 := by simpa [mink, eY] using hu eY
      exact h
    have hz : u.z = 0 := by
      have h : u.z = 0 := by simpa [mink, eZ] using hu eZ
      exact h
    rcases u with ⟨ut, ux, uy, uz⟩
    simp_all
  · norm_num [mink, eT]
  · norm_num [mink, eX]
  · norm_num [mink, eY]
  · norm_num [mink, eZ]

noncomputable def nonsymForm (u v : Vec4) : ℝ :=
  u.t * v.t + u.x * v.x + u.y * v.y + u.z * v.z + u.t * v.x

theorem lorentzian_metric_conditions_o1_necessary :
    ∃ u v : Vec4, nonsymForm u v ≠ nonsymForm v u := by
  refine ⟨eT, eX, ?_⟩
  norm_num [nonsymForm, eT, eX]

theorem lorentzian_metric_conditions_o2_necessary :
    (∀ u v : Vec4,
      (fun _ _ : Vec4 => (0 : ℝ)) u v = (fun _ _ : Vec4 => (0 : ℝ)) v u) ∧
      ¬ (∀ u : Vec4, (∀ v : Vec4, (fun _ _ : Vec4 => (0 : ℝ)) u v = 0) →
        u = ⟨0, 0, 0, 0⟩) := by
  constructor
  · intro u v
    rfl
  · intro h
    have hv := h eT (by intro v; rfl)
    have ht := congrArg Vec4.t hv
    norm_num [eT] at ht

noncomputable def eucForm (u v : Vec4) : ℝ :=
  u.t * v.t + u.x * v.x + u.y * v.y + u.z * v.z

theorem lorentzian_metric_conditions_o3_necessary :
    (∀ u v : Vec4, eucForm u v = eucForm v u) ∧
      eucForm eT eT = 1 ∧ eucForm eT eT ≠ -1 := by
  refine ⟨?_, ?_, ?_⟩
  · intro u v
    unfold eucForm
    ring
  · norm_num [eucForm, eT]
  · norm_num [eucForm, eT]

theorem lorentzian_metric_conditions_o4_o5_irrelevant :
    ¬ (∀ v : Vec4, v ≠ ⟨0, 0, 0, 0⟩ → mink v v > 0) ∧
      mink eX eX = 1 ∧ mink eZ eZ = 1 := by
  constructor
  · intro h
    have hne : eT ≠ ⟨0, 0, 0, 0⟩ := by
      intro he
      have ht := congrArg Vec4.t he
      norm_num [eT] at ht
    have hpos := h eT hne
    norm_num [mink, eT] at hpos
  · constructor <;> norm_num [mink, eX, eZ]

/-! ### 3. `reason.counterexample.degenerate_skew_not_symplectic` -/

noncomputable def areaForm (b : ℝ) (u v : Vec2) : ℝ :=
  b * (u.1 * v.2 - u.2 * v.1)

def skewSym2 (f : Vec2 → Vec2 → ℝ) : Prop :=
  ∀ u v, f u v = - f v u

def nondeg2 (f : Vec2 → Vec2 → ℝ) : Prop :=
  ∀ u, (∀ v, f u v = 0) → u = (0, 0)

theorem degenerate_skew_not_symplectic_o1_verdict :
    skewSym2 (areaForm 0) ∧ ¬ nondeg2 (areaForm 0) := by
  constructor
  · intro u v
    unfold areaForm
    ring
  · intro h
    have h10 := h (1, 0) (by intro v; unfold areaForm; ring)
    have hfst := congrArg Prod.fst h10
    norm_num at hfst

theorem degenerate_skew_not_symplectic_o2_verdict :
    skewSym2 (areaForm 1) ∧ nondeg2 (areaForm 1) := by
  constructor
  · intro u v
    unfold areaForm
    ring
  · intro u hu
    have h1 : u.1 = 0 := by
      have := hu (0, 1)
      simpa [areaForm] using this
    have h2 : u.2 = 0 := by
      have := hu (1, 0)
      have hneg : -u.2 = 0 := by simpa [areaForm] using this
      linarith
    exact Prod.ext h1 h2

theorem degenerate_skew_not_symplectic_o3_verdict :
    ¬ skewSym2 dot2 ∧ ¬ (skewSym2 dot2 ∧ nondeg2 dot2) := by
  have hnot : ¬ skewSym2 dot2 := by
    intro h
    have h11 := h (1, 0) (1, 0)
    norm_num [dot2] at h11
  exact ⟨hnot, fun hs => hnot hs.1⟩

theorem degenerate_skew_not_symplectic_o4_verdict :
    skewSym2 (areaForm 2) ∧ nondeg2 (areaForm 2) := by
  constructor
  · intro u v
    unfold areaForm
    ring
  · intro u hu
    have h1 : u.1 = 0 := by
      have := hu (0, 1)
      norm_num [areaForm] at this
      exact this
    have h2 : u.2 = 0 := by
      have := hu (1, 0)
      norm_num [areaForm] at this
      linarith
    exact Prod.ext h1 h2

/-! ### 4. `reason.counterexample.antisymmetric_without_jacobi` -/

abbrev Vec3 := ℝ × ℝ × ℝ

noncomputable def bracket1 (u v : Vec3) : Vec3 :=
  (u.1 * v.2.1 - u.2.1 * v.1, u.1 * v.2.2 - u.2.2 * v.1, 0)

noncomputable def crossProduct (u v : Vec3) : Vec3 :=
  (u.2.1 * v.2.2 - u.2.2 * v.2.1,
    u.2.2 * v.1 - u.1 * v.2.2,
    u.1 * v.2.1 - u.2.1 * v.1)

noncomputable def bracketProd (u v : Vec3) : Vec3 :=
  (u.1 * v.1, u.2.1 * v.2.1, u.2.2 * v.2.2)

noncomputable def bracketZero (_u _v : Vec3) : Vec3 := (0, 0, 0)

def basis1 : Vec3 := (1, 0, 0)
def basis2 : Vec3 := (0, 1, 0)
def basis3 : Vec3 := (0, 0, 1)

def antisym3 (B : Vec3 → Vec3 → Vec3) : Prop :=
  ∀ u v, B u v = - B v u

def jacobi3 (B : Vec3 → Vec3 → Vec3) : Prop :=
  ∀ u v w, B u (B v w) + B v (B w u) + B w (B u v) = (0, 0, 0)

theorem antisymmetric_without_jacobi_o1_verdict :
    antisym3 bracket1 ∧ ¬ jacobi3 bracket1 := by
  constructor
  · intro u v
    rcases u with ⟨ux, uy, uz⟩
    rcases v with ⟨vx, vy, vz⟩
    apply Prod.ext
    · simp [bracket1]
      ring
    · apply Prod.ext
      · simp [bracket1]
        ring
      · simp [bracket1]
  · intro h
    have h0 := h basis1 basis2 basis3
    norm_num [bracket1, basis1, basis2, basis3] at h0

theorem antisymmetric_without_jacobi_o2_verdict :
    antisym3 crossProduct ∧ jacobi3 crossProduct := by
  constructor
  · intro u v
    rcases u with ⟨ux, uy, uz⟩
    rcases v with ⟨vx, vy, vz⟩
    apply Prod.ext
    · simp [crossProduct]
      ring
    · apply Prod.ext
      · simp [crossProduct]
        ring
      · simp [crossProduct]
        ring
  · intro u v w
    rcases u with ⟨ux, uy, uz⟩
    rcases v with ⟨vx, vy, vz⟩
    rcases w with ⟨wx, wy, wz⟩
    apply Prod.ext
    · simp [crossProduct]
      ring
    · apply Prod.ext
      · simp [crossProduct]
        ring
      · simp [crossProduct]
        ring

theorem antisymmetric_without_jacobi_o3_verdict :
    ¬ antisym3 bracketProd ∧ ¬ jacobi3 bracketProd := by
  constructor
  · intro h
    have h0 := h basis1 basis1
    norm_num [bracketProd, basis1] at h0
  · intro h
    have h0 := h basis1 basis1 basis1
    norm_num [bracketProd, basis1] at h0

theorem antisymmetric_without_jacobi_o4_verdict :
    antisym3 bracketZero ∧ jacobi3 bracketZero := by
  constructor
  · intro u v
    simp [bracketZero]
  · intro u v w
    simp [bracketZero]

/-! ### 5. `reason.proof.pauli_anticommutation` -/

structure GInt where
  re : Int
  im : Int
  deriving DecidableEq

def gadd (a b : GInt) : GInt := ⟨a.re + b.re, a.im + b.im⟩
def gmul (a b : GInt) : GInt :=
  ⟨a.re * b.re - a.im * b.im, a.re * b.im + a.im * b.re⟩
def gzero : GInt := ⟨0, 0⟩
def gone : GInt := ⟨1, 0⟩

structure Mat2 where
  a00 : GInt
  a01 : GInt
  a10 : GInt
  a11 : GInt
  deriving DecidableEq

def Mat2.mul (A B : Mat2) : Mat2 :=
  { a00 := gadd (gmul A.a00 B.a00) (gmul A.a01 B.a10)
    a01 := gadd (gmul A.a00 B.a01) (gmul A.a01 B.a11)
    a10 := gadd (gmul A.a10 B.a00) (gmul A.a11 B.a10)
    a11 := gadd (gmul A.a10 B.a01) (gmul A.a11 B.a11) }

def Mat2.add (A B : Mat2) : Mat2 :=
  { a00 := gadd A.a00 B.a00
    a01 := gadd A.a01 B.a01
    a10 := gadd A.a10 B.a10
    a11 := gadd A.a11 B.a11 }

def Mat2.zero : Mat2 :=
  { a00 := gzero, a01 := gzero, a10 := gzero, a11 := gzero }

def Mat2.one : Mat2 :=
  { a00 := gone, a01 := gzero, a10 := gzero, a11 := gone }

def pauliX : Mat2 :=
  { a00 := gzero, a01 := gone, a10 := gone, a11 := gzero }

def pauliY : Mat2 :=
  { a00 := gzero, a01 := ⟨0, -1⟩, a10 := ⟨0, 1⟩, a11 := gzero }

def pauliZ : Mat2 :=
  { a00 := gone, a01 := gzero, a10 := gzero, a11 := ⟨-1, 0⟩ }

theorem pauli_anticommutation_s1 :
    pauliX.a01 = ⟨1, 0⟩ ∧ pauliY.a01 = ⟨0, -1⟩ ∧ pauliZ.a00 = ⟨1, 0⟩ := by
  decide

theorem pauli_anticommutation_s2 :
    Mat2.add (Mat2.mul pauliX pauliY) (Mat2.mul pauliY pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliX pauliZ) (Mat2.mul pauliZ pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliY pauliZ) (Mat2.mul pauliZ pauliY) = Mat2.zero := by
  decide

theorem pauli_anticommutation_s3 :
    Mat2.mul pauliX pauliX = Mat2.one ∧
      Mat2.mul pauliY pauliY = Mat2.one ∧
      Mat2.mul pauliZ pauliZ = Mat2.one := by
  decide

theorem pauli_anticommutation_s4 :
    Mat2.add (Mat2.mul pauliX pauliY) (Mat2.mul pauliY pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliX pauliZ) (Mat2.mul pauliZ pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliY pauliZ) (Mat2.mul pauliZ pauliY) = Mat2.zero ∧
      Mat2.mul pauliX pauliX = Mat2.one ∧
      Mat2.mul pauliY pauliY = Mat2.one ∧
      Mat2.mul pauliZ pauliZ = Mat2.one := by
  decide

/-! ### 6. `reason.proof.schwarzschild_horizon` -/

noncomputable def radialCoeff (G M c r : ℝ) : ℝ :=
  1 - 2 * G * M / (c ^ 2 * r)

theorem schwarzschild_horizon_s1 (G M c r : ℝ) :
    radialCoeff G M c r = 1 - 2 * G * M / (c ^ 2 * r) := by
  rfl

theorem schwarzschild_horizon_s2 (G M c r : ℝ)
    (h : radialCoeff G M c r = 0) : 1 - 2 * G * M / (c ^ 2 * r) = 0 := by
  unfold radialCoeff at h
  exact h

theorem schwarzschild_horizon_s3 (G M c r : ℝ) (hc : c ≠ 0) (hr : r ≠ 0)
    (h : radialCoeff G M c r = 0) : c ^ 2 * r = 2 * G * M := by
  have hc2 : c ^ 2 ≠ 0 := pow_ne_zero 2 hc
  have hden : c ^ 2 * r ≠ 0 := mul_ne_zero hc2 hr
  have h1 : (1 - 2 * G * M / (c ^ 2 * r)) * (c ^ 2 * r) =
      c ^ 2 * r - 2 * G * M := by
    rw [sub_mul, one_mul, div_mul_cancel₀ _ hden]
  have hm := congrArg (fun x : ℝ => x * (c ^ 2 * r)) h
  unfold radialCoeff at hm
  dsimp only at hm
  rw [h1, zero_mul] at hm
  linarith

theorem schwarzschild_horizon_s4 (G M c r : ℝ) (hc : c ≠ 0) (hr : r ≠ 0)
    (h : radialCoeff G M c r = 0) : r = 2 * G * M / c ^ 2 := by
  have hc2 : c ^ 2 ≠ 0 := pow_ne_zero 2 hc
  have hden : c ^ 2 * r ≠ 0 := mul_ne_zero hc2 hr
  have h1 : (1 - 2 * G * M / (c ^ 2 * r)) * (c ^ 2 * r) =
      c ^ 2 * r - 2 * G * M := by
    rw [sub_mul, one_mul, div_mul_cancel₀ _ hden]
  have hm := congrArg (fun x : ℝ => x * (c ^ 2 * r)) h
  unfold radialCoeff at hm
  dsimp only at hm
  rw [h1, zero_mul] at hm
  have hc2r : c ^ 2 * r = 2 * G * M := by linarith
  have h4 : r * c ^ 2 = (2 * G * M / c ^ 2) * c ^ 2 := by
    calc r * c ^ 2 = c ^ 2 * r := by ring
      _ = 2 * G * M := hc2r
      _ = (2 * G * M / c ^ 2) * c ^ 2 := by rw [div_mul_cancel₀ _ hc2]
  exact mul_right_cancel₀ hc2 h4

end MathuaFormal.Reasoning.MathematicalPhysics
