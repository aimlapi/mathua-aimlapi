/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Classical Mechanics Reasoning Lab exercises
(`internal/reasoning/catalogue_classical_mechanics.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ClassicalMechanics

/-! ### 1. `reason.assumption.constant_accel_formula` -/

noncomputable def constAccelPos (s0 v0 a t : ℝ) : ℝ := s0 + v0 * t + a * t ^ 2 / 2

theorem constant_accel_formula_sound (s0 v0 a t : ℝ) :
    constAccelPos s0 v0 a t = s0 + v0 * t + (1 / 2 : ℝ) * a * t ^ 2 := by
  unfold constAccelPos
  ring

theorem constant_accel_formula_o1_necessary :
    ∃ (s0 v0 a t : ℝ), a ≠ 0 ∧ t ≠ 0 ∧
      s0 + v0 * t + a * t ^ 2 ≠ constAccelPos s0 v0 a t := by
  refine ⟨0, 0, 1, 1, by norm_num, by norm_num, ?_⟩
  unfold constAccelPos
  norm_num

theorem constant_accel_formula_o2_necessary :
    ∃ (s0 v0 a s_init : ℝ), s_init ≠ s0 ∧ constAccelPos s0 v0 a 0 ≠ s_init := by
  refine ⟨0, 0, 0, 1, by norm_num, ?_⟩
  unfold constAccelPos
  norm_num

theorem constant_accel_formula_o3_sufficient :
    (∀ s0 v0 t : ℝ, constAccelPos s0 v0 0 t = s0 + v0 * t) ∧
      ∃ a : ℝ, a ≠ 0 := by
  constructor
  · intro s0 v0 t
    unfold constAccelPos
    ring
  · exact ⟨1, by norm_num⟩

theorem constant_accel_formula_o4_o5_irrelevant :
    (∀ (m : ℝ) (s0 v0 a t : ℝ),
      m * 0 + constAccelPos s0 v0 a t = constAccelPos s0 v0 a t) ∧
      ∃ s0 : ℝ, s0 ≠ 0 ∧ constAccelPos s0 0 0 0 = s0 := by
  constructor
  · intro m s0 v0 a t
    ring
  · refine ⟨3, by norm_num, ?_⟩
    unfold constAccelPos
    norm_num

/-! ### 2. `reason.assumption.fixed_axis_angular_momentum` -/

noncomputable def momentOfInertia (m1 m2 r1 r2 : ℝ) : ℝ := m1 * r1 ^ 2 + m2 * r2 ^ 2

theorem fixed_axis_angular_momentum_sound (m1 m2 r1 r2 ω : ℝ) :
    m1 * r1 ^ 2 * ω + m2 * r2 ^ 2 * ω =
      momentOfInertia m1 m2 r1 r2 * ω := by
  unfold momentOfInertia
  ring

theorem fixed_axis_angular_momentum_o1_necessary :
    ∃ (m1 m2 r1 r2 : ℝ) (ω1 ω2 : ℝ),
      ω1 ≠ ω2 ∧
        m1 * r1 ^ 2 * ω1 + m2 * r2 ^ 2 * ω2 ≠
          momentOfInertia m1 m2 r1 r2 * ω1 := by
  refine ⟨1, 1, 1, 1, 1, 2, by norm_num, ?_⟩
  unfold momentOfInertia
  norm_num

theorem fixed_axis_angular_momentum_o2_necessary :
    ∃ (m1 m2 r1 r2 : ℝ) (ω1 ω2 : ℝ),
      ω1 ≠ ω2 ∧
        m1 * r1 ^ 2 * ω1 + m2 * r2 ^ 2 * ω2 ≠
          momentOfInertia m1 m2 r1 r2 * ω2 := by
  refine ⟨1, 1, 2, 1, 1, 2, by norm_num, ?_⟩
  unfold momentOfInertia
  norm_num

theorem fixed_axis_angular_momentum_o3_necessary :
    ∃ (I I_true ω : ℝ), I ≠ I_true ∧ I * ω ≠ I_true * ω := by
  refine ⟨1, 2, 1, by norm_num, by norm_num⟩

theorem fixed_axis_angular_momentum_o4_irrelevant :
    (∀ (m1 m2 r1 r2 ω : ℝ),
      m1 * r1 ^ 2 * ω + m2 * r2 ^ 2 * ω =
        momentOfInertia m1 m2 r1 r2 * ω) ∧
      ∃ ω1 ω2 : ℝ, ω1 ≠ ω2 := by
  constructor
  · intro m1 m2 r1 r2 ω
    exact fixed_axis_angular_momentum_sound m1 m2 r1 r2 ω
  · exact ⟨1, 2, by norm_num⟩

theorem fixed_axis_angular_momentum_o5_sufficient :
    ∃ (m1 m2 r1 r2 ω : ℝ),
      m1 = m2 ∧ r1 = r2 ∧
        m1 * r1 ^ 2 * ω + m2 * r2 ^ 2 * ω =
          momentOfInertia m1 m2 r1 r2 * ω := by
  refine ⟨1, 1, 2, 2, 3, by norm_num, by norm_num, ?_⟩
  exact fixed_axis_angular_momentum_sound 1 1 2 2 3

/-! ### 3. `reason.counterexample.constant_force_work_sign` -/

structure WorkCase where
  F : ℝ
  d : ℝ
  isConstant : Bool

noncomputable def workHyp (w : WorkCase) : Prop := w.isConstant = true
noncomputable def workPositive (w : WorkCase) : Prop := w.F * w.d > 0

noncomputable def workCase1 : WorkCase := ⟨1, -2, true⟩
noncomputable def workCase2 : WorkCase := ⟨1, 2, true⟩
noncomputable def workCase3 : WorkCase := ⟨1, 2, false⟩
noncomputable def workCase4 : WorkCase := ⟨2, 1, true⟩

theorem constant_force_work_sign_o1_verdict :
    workHyp workCase1 ∧ ¬ workPositive workCase1 := by
  norm_num [workHyp, workPositive, workCase1]

theorem constant_force_work_sign_o2_verdict :
    workHyp workCase2 ∧ workPositive workCase2 := by
  norm_num [workHyp, workPositive, workCase2]

theorem constant_force_work_sign_o3_verdict :
    ¬ workHyp workCase3 ∧ workPositive workCase3 := by
  norm_num [workHyp, workPositive, workCase3]

theorem constant_force_work_sign_o4_verdict :
    workHyp workCase4 ∧ workPositive workCase4 := by
  norm_num [workHyp, workPositive, workCase4]

/-! ### 4. `reason.counterexample.sho_energy_not_linear` -/

noncomputable def shoEnergy (k A : ℝ) : ℝ := (1 / 2 : ℝ) * k * A ^ 2
noncomputable def shoEnergyLinear (k A : ℝ) : ℝ := k * A / 2
noncomputable def shoHyp (k A : ℝ) : Prop := k > 0 ∧ A > 0
noncomputable def shoLinearClaim (k A : ℝ) : Prop := shoEnergy k A = shoEnergyLinear k A

theorem sho_energy_not_linear_o1_verdict :
    shoHyp 1 2 ∧ ¬ shoLinearClaim 1 2 := by
  norm_num [shoHyp, shoLinearClaim, shoEnergy, shoEnergyLinear]

theorem sho_energy_not_linear_o2_verdict :
    shoHyp 1 1 ∧ shoLinearClaim 1 1 := by
  norm_num [shoHyp, shoLinearClaim, shoEnergy, shoEnergyLinear]

theorem sho_energy_not_linear_o3_verdict :
    ¬ shoHyp 0 1 ∧ shoLinearClaim 0 1 := by
  norm_num [shoHyp, shoLinearClaim, shoEnergy, shoEnergyLinear]

theorem sho_energy_not_linear_o4_verdict :
    shoHyp 2 1 ∧ shoLinearClaim 2 1 := by
  norm_num [shoHyp, shoLinearClaim, shoEnergy, shoEnergyLinear]

/-! ### 5. `reason.proof.energy_conservation_gravity` -/

noncomputable def kineticEnergy (m v : ℝ) : ℝ := (1 / 2 : ℝ) * m * v ^ 2
noncomputable def potentialEnergy (m g h : ℝ) : ℝ := m * g * h
noncomputable def mechEnergy (m g h v : ℝ) : ℝ := kineticEnergy m v + potentialEnergy m g h

theorem energy_conservation_gravity_s1 (m g h_i h_f v_i v_f : ℝ) :
    mechEnergy m g h_i v_i = kineticEnergy m v_i + potentialEnergy m g h_i ∧
      mechEnergy m g h_f v_f = kineticEnergy m v_f + potentialEnergy m g h_f := by
  simp [mechEnergy]

theorem energy_conservation_gravity_s2 (m g h_i h_f v_i v_f : ℝ)
    (hKin : v_f ^ 2 - v_i ^ 2 = 2 * g * (h_i - h_f)) :
    kineticEnergy m v_f - kineticEnergy m v_i =
      potentialEnergy m g h_i - potentialEnergy m g h_f := by
  have hm := congrArg (fun x : ℝ => (1 / 2 : ℝ) * m * x) hKin
  unfold kineticEnergy potentialEnergy
  nlinarith [hm]

theorem energy_conservation_gravity_s3 (m g h_i h_f v_i v_f : ℝ)
    (hKin : v_f ^ 2 - v_i ^ 2 = 2 * g * (h_i - h_f)) :
    kineticEnergy m v_f + potentialEnergy m g h_f =
      kineticEnergy m v_i + potentialEnergy m g h_i := by
  have hs2 := energy_conservation_gravity_s2 m g h_i h_f v_i v_f hKin
  linarith

theorem energy_conservation_gravity_s4 (m g h_i h_f v_i v_f : ℝ)
    (hKin : v_f ^ 2 - v_i ^ 2 = 2 * g * (h_i - h_f)) :
    mechEnergy m g h_f v_f = mechEnergy m g h_i v_i := by
  have hs3 := energy_conservation_gravity_s3 m g h_i h_f v_i v_f hKin
  simpa [mechEnergy] using hs3

/-! ### 6. `reason.proof.momentum_conservation_pair` -/

noncomputable def momentum (m v : ℝ) : ℝ := m * v
noncomputable def totalMomentum (p1 p2 : ℝ) : ℝ := p1 + p2

theorem momentum_conservation_pair_s1 (m1 m2 v1 v2 : ℝ) :
    totalMomentum (momentum m1 v1) (momentum m2 v2) = m1 * v1 + m2 * v2 := by
  rfl

theorem momentum_conservation_pair_s2 (j1 j2 : ℝ) (hJ : j1 + j2 = 0) :
    j1 = -j2 := by
  linarith

theorem momentum_conservation_pair_s3 (p1 p2 j1 j2 p1' p2' : ℝ)
    (h1 : p1' = p1 + j1) (h2 : p2' = p2 + j2) (hJ : j1 + j2 = 0) :
    p1' + p2' = p1 + p2 := by
  linarith

theorem momentum_conservation_pair_s4 (p1 p2 j1 j2 p1' p2' : ℝ)
    (h1 : p1' = p1 + j1) (h2 : p2' = p2 + j2) (hJ : j1 + j2 = 0) :
    totalMomentum p1' p2' = totalMomentum p1 p2 := by
  unfold totalMomentum
  linarith

end MathuaFormal.Reasoning.ClassicalMechanics
