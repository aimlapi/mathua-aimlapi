/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Waves, Optics and Quantum Mechanics Reasoning
Lab exercises (`internal/reasoning/catalogue_quantum_mechanics.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.QuantumMechanics

/-! ### 1. `reason.assumption.photoelectric_conditions` -/

noncomputable def maxKinetic (h f phi : ℝ) : ℝ := h * f - phi
noncomputable def maxKineticIntensity (h f phi I : ℝ) : ℝ := h * f - phi

theorem photoelectric_conditions_sound (h f phi K : ℝ) (hBal : h * f = K + phi) :
    K = maxKinetic h f phi := by
  unfold maxKinetic
  linarith

theorem photoelectric_conditions_o1_necessary :
    ∃ (K h f phi : ℝ), K ≠ maxKinetic h f phi := by
  refine ⟨1, 1, 1, 5, ?_⟩
  unfold maxKinetic
  norm_num

theorem photoelectric_conditions_o2_necessary :
    ∃ (h f phi : ℝ), h * f ≤ phi ∧ maxKinetic h f phi < 0 := by
  refine ⟨1, 1, 2, by norm_num, ?_⟩
  unfold maxKinetic
  norm_num

theorem photoelectric_conditions_o3_necessary :
    ∃ (h f phi L K : ℝ), L > 0 ∧ K = h * f - phi - L ∧ K < maxKinetic h f phi := by
  refine ⟨1, 1, 0, 1, 0, by norm_num, by norm_num, ?_⟩
  unfold maxKinetic
  norm_num

theorem photoelectric_conditions_o4_irrelevant :
    ∀ (h f phi I1 I2 : ℝ),
      maxKineticIntensity h f phi I1 = maxKineticIntensity h f phi I2 := by
  intro h f phi I1 I2
  rfl

theorem photoelectric_conditions_o5_sufficient :
    ∃ (p m : ℝ), m ≠ 0 ∧ maxKinetic 1 1 0 = p ^ 2 / (2 * m) := by
  refine ⟨1, 1 / 2, by norm_num, ?_⟩
  unfold maxKinetic
  norm_num

/-! ### 2. `reason.assumption.box_boundary_conditions` -/

noncomputable def boxMomentum (n h L : ℝ) : ℝ := n * h / (2 * L)
noncomputable def boxEnergy (p m : ℝ) : ℝ := p ^ 2 / (2 * m)
noncomputable def boxEnergyFormula (n h m L : ℝ) : ℝ :=
  n ^ 2 * h ^ 2 / (8 * m * L ^ 2)
noncomputable def boxEnergyFormulaCharge (n h m L q : ℝ) : ℝ :=
  boxEnergyFormula n h m L

theorem box_boundary_conditions_sound (n h m L : ℝ) :
    boxEnergy (boxMomentum n h L) m = boxEnergyFormula n h m L := by
  unfold boxEnergy boxMomentum boxEnergyFormula
  ring

theorem box_boundary_conditions_o1_necessary :
    ∃ (n h m L p : ℝ),
      p ≠ boxMomentum n h L ∧ boxEnergy p m ≠ boxEnergyFormula n h m L := by
  refine ⟨1, 1, 1, 1, 1, by norm_num [boxMomentum], ?_⟩
  norm_num [boxEnergy, boxEnergyFormula]

theorem box_boundary_conditions_o2_necessary :
    ∃ (n h m L p : ℝ),
      p = h / L ∧ boxEnergy p m ≠ boxEnergyFormula n h m L := by
  refine ⟨1, 1, 1, 1, 1, by norm_num, ?_⟩
  norm_num [boxEnergy, boxEnergyFormula]

theorem box_boundary_conditions_o3_necessary :
    ∃ (p m E : ℝ), E = p ^ 2 / m ∧ E ≠ p ^ 2 / (2 * m) := by
  refine ⟨1, 1, 1, by norm_num, ?_⟩
  norm_num

theorem box_boundary_conditions_o4_irrelevant :
    ∀ (n h m L q1 q2 : ℝ),
      boxEnergyFormulaCharge n h m L q1 = boxEnergyFormulaCharge n h m L q2 := by
  intro n h m L q1 q2
  rfl

theorem box_boundary_conditions_o5_sufficient :
    ∃ (h m L : ℝ), m ≠ 0 ∧ L ≠ 0 ∧
      boxEnergy (boxMomentum 1 h L) m = boxEnergyFormula 1 h m L := by
  refine ⟨1, 1, 1, by norm_num, by norm_num, ?_⟩
  norm_num [boxEnergy, boxMomentum, boxEnergyFormula]

/-! ### 3. `reason.counterexample.double_slit_wavelength` -/

noncomputable def fringeSpacing (lam D d : ℝ) : ℝ := lam * D / d

structure SlitCase where
  lam1 : ℝ
  lam2 : ℝ
  D : ℝ
  d1 : ℝ
  d2 : ℝ
  coherent : Bool

def slitHyp (s : SlitCase) : Prop :=
  s.coherent = true ∧ s.d1 = s.d2 ∧ s.d1 > 0 ∧ s.D > 0 ∧ s.lam1 > 0 ∧ s.lam2 > 0

noncomputable def slitConclusion (s : SlitCase) : Prop :=
  fringeSpacing s.lam1 s.D s.d1 = fringeSpacing s.lam2 s.D s.d2

def slit1 : SlitCase := ⟨600, 400, 1, 1, 1, true⟩
def slit2 : SlitCase := ⟨500, 500, 1, 1, 1, true⟩
def slit3 : SlitCase := ⟨600, 400, 1, 1, 1, false⟩
noncomputable def slit4 : SlitCase := ⟨600, 400, 1, 1, 2 / 3, true⟩

theorem double_slit_wavelength_o1_verdict :
    slitHyp slit1 ∧ ¬ slitConclusion slit1 := by
  norm_num [slitHyp, slitConclusion, fringeSpacing, slit1]

theorem double_slit_wavelength_o2_verdict :
    slitHyp slit2 ∧ slitConclusion slit2 := by
  norm_num [slitHyp, slitConclusion, fringeSpacing, slit2]

theorem double_slit_wavelength_o3_verdict :
    ¬ slitHyp slit3 ∧ ¬ slitConclusion slit3 := by
  norm_num [slitHyp, slitConclusion, fringeSpacing, slit3]

theorem double_slit_wavelength_o4_verdict :
    ¬ slitHyp slit4 ∧ slitConclusion slit4 := by
  norm_num [slitHyp, slitConclusion, fringeSpacing, slit4]

/-! ### 4. `reason.counterexample.phase_group_velocity_dispersion` -/

structure WaveCandidate where
  omega : ℝ
  k : ℝ
  vg : ℝ
  vp : ℝ
  valid : Bool

def waveHyp (w : WaveCandidate) : Prop :=
  w.valid = true ∧ w.omega > 0 ∧ w.k ≠ 0

def waveConclusion (w : WaveCandidate) : Prop := w.vg = w.vp

def wave1 : WaveCandidate := ⟨4, 2, 4, 2, true⟩
def wave2 : WaveCandidate := ⟨6, 2, 3, 3, true⟩
def wave3 : WaveCandidate := ⟨0, 0, 0, 0, true⟩
def wave4 : WaveCandidate := ⟨4, 2, 1, 2, false⟩

theorem phase_group_velocity_dispersion_o1_verdict :
    waveHyp wave1 ∧ ¬ waveConclusion wave1 := by
  norm_num [waveHyp, waveConclusion, wave1]

theorem phase_group_velocity_dispersion_o2_verdict :
    waveHyp wave2 ∧ waveConclusion wave2 := by
  norm_num [waveHyp, waveConclusion, wave2]

theorem phase_group_velocity_dispersion_o3_verdict :
    ¬ waveHyp wave3 ∧ waveConclusion wave3 := by
  norm_num [waveHyp, waveConclusion, wave3]

theorem phase_group_velocity_dispersion_o4_verdict :
    ¬ waveHyp wave4 ∧ ¬ waveConclusion wave4 := by
  norm_num [waveHyp, waveConclusion, wave4]

/-! ### 5. `reason.proof.de_broglie_energy` -/

noncomputable def momentumOf (m v : ℝ) : ℝ := m * v
noncomputable def kineticFromMomentum (p m : ℝ) : ℝ := p ^ 2 / (2 * m)

theorem de_broglie_energy_s1 (m v : ℝ) : momentumOf m v = m * v := by
  rfl

theorem de_broglie_energy_s2 (lam p h : ℝ) (hLam : lam * p = h) :
    lam ^ 2 * p ^ 2 = h ^ 2 := by
  rw [← hLam]
  ring

theorem de_broglie_energy_s3 (p m : ℝ) (hm : m ≠ 0) :
    kineticFromMomentum p m * (2 * m) = p ^ 2 := by
  unfold kineticFromMomentum
  have h2m : (2 : ℝ) * m ≠ 0 := mul_ne_zero (by norm_num) hm
  exact div_mul_cancel₀ (p ^ 2) h2m

theorem de_broglie_energy_s4 (lam p h m K : ℝ)
    (hLam : lam * p = h) (hK : p ^ 2 = 2 * m * K) :
    lam ^ 2 * (2 * m * K) = h ^ 2 := by
  rw [← hK, ← hLam]
  ring

/-! ### 6. `reason.proof.box_energy_quantization` -/

noncomputable def boxWavelength (n L : ℝ) : ℝ := 2 * L / n
noncomputable def boxMomentumQ (n h L : ℝ) : ℝ := n * h / (2 * L)
noncomputable def boxEnergyQ (p m : ℝ) : ℝ := p ^ 2 / (2 * m)
noncomputable def boxFormulaQ (n h m L : ℝ) : ℝ :=
  n ^ 2 * h ^ 2 / (8 * m * L ^ 2)

theorem box_energy_quantization_s1 (n L : ℝ) :
    boxWavelength n L = 2 * L / n := by
  rfl

theorem box_energy_quantization_s2 (n h L : ℝ) :
    h / boxWavelength n L = boxMomentumQ n h L := by
  unfold boxWavelength boxMomentumQ
  rw [div_eq_mul_inv, div_eq_mul_inv]
  simp only [mul_inv_rev, inv_inv]
  ring

theorem box_energy_quantization_s3 (n h m L : ℝ) :
    boxEnergyQ (boxMomentumQ n h L) m =
      (boxMomentumQ n h L) ^ 2 / (2 * m) := by
  rfl

theorem box_energy_quantization_s4 (n h m L : ℝ) :
    boxEnergyQ (boxMomentumQ n h L) m = boxFormulaQ n h m L := by
  unfold boxEnergyQ boxMomentumQ boxFormulaQ
  ring

end MathuaFormal.Reasoning.QuantumMechanics
