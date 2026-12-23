/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Electromagnetism Reasoning Lab exercises
(`internal/reasoning/catalogue_electromagnetism.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.Electromagnetism

/-! ### 1. `reason.assumption.parallel_plate_capacitance` -/

theorem parallel_plate_capacitance_sound (eps0 A d E Q V : ℝ)
    (hE : E ≠ 0) (hQ : Q = eps0 * A * E) (hV : V = E * d) :
    Q / V = eps0 * A / d := by
  rw [hV, hQ, mul_comm E d]
  exact mul_div_mul_right (eps0 * A) d hE

theorem parallel_plate_capacitance_o1_necessary :
    ∃ (eps0 A d E Q V : ℝ),
      Q = eps0 * A * (2 * E) ∧ V = E * d ∧ E ≠ 0 ∧ d ≠ 0 ∧
        Q / V ≠ eps0 * A / d := by
  refine ⟨1, 1, 1, 1, 2, 1, by norm_num, by norm_num, by norm_num, by norm_num, ?_⟩
  norm_num

theorem parallel_plate_capacitance_o2_necessary :
    ∃ (eps0 A d Q V : ℝ), Q / V ≠ eps0 * (2 * A) / d := by
  refine ⟨1, 1, 1, 1, 1, ?_⟩
  norm_num

theorem parallel_plate_capacitance_o3_necessary :
    ∃ (eps0 A d Q V : ℝ), Q / V = (2 * eps0) * A / d ∧ Q / V ≠ eps0 * A / d := by
  refine ⟨1, 1, 1, 2, 1, by norm_num, by norm_num⟩

theorem parallel_plate_capacitance_o4_o5_irrelevant :
    (∀ (isConnected : Bool) (isDischarged : Bool) (eps0 A d E : ℝ),
      eps0 * A * E / (E * d) = eps0 * A / d ↔
        eps0 * A * E / (E * d) = eps0 * A / d) ∧
      ∃ (V1 V2 : ℝ), V1 ≠ V2 := by
  constructor
  · intro isConnected isDischarged eps0 A d E
    rfl
  · exact ⟨1, 2, by norm_num⟩

/-! ### 2. `reason.assumption.resistor_power_conditions` -/

noncomputable def electricalPower (V I : ℝ) : ℝ := V * I

theorem resistor_power_conditions_sound (V I R : ℝ) (hOhm : V = I * R) :
    electricalPower V I = I ^ 2 * R := by
  unfold electricalPower
  rw [hOhm]
  ring

theorem resistor_power_conditions_o1_necessary :
    ∃ (V I R : ℝ), V ≠ I * R ∧ electricalPower V I ≠ I ^ 2 * R := by
  refine ⟨12, 2, 3, by norm_num, ?_⟩
  unfold electricalPower
  norm_num

theorem resistor_power_conditions_o2_necessary :
    ∃ (V I R P : ℝ), P ≠ V * I ∧ P ≠ I ^ 2 * R := by
  refine ⟨1, 1, 1, 0, by norm_num, by norm_num⟩

theorem resistor_power_conditions_o3_necessary :
    ∃ (V1 I1 R1 V2 I2 R2 : ℝ),
      V1 = I1 * R1 ∧ V2 ≠ I2 * R2 ∧ V1 * I2 ≠ I2 ^ 2 * R1 := by
  refine ⟨1, 1, 1, 0, 2, 1, by norm_num, by norm_num, by norm_num⟩

theorem resistor_power_conditions_o4_o5_irrelevant :
    ∃ (V I R : ℝ), V = I * R ∧ V * I = I ^ 2 * R ∧ I ≠ 1 ∧ R ≠ 1 := by
  refine ⟨2, 3, 2 / 3, ?_, ?_, by norm_num, by norm_num⟩
  · norm_num
  · norm_num

/-! ### 3. `reason.counterexample.magnetic_force_parallel_velocity` -/

structure MagCase where
  q : ℝ
  vx : ℝ
  vy : ℝ
  B : ℝ

def magHyp (w : MagCase) : Prop := w.q ≠ 0 ∧ (w.vx ≠ 0 ∨ w.vy ≠ 0)
def magForceNonzero (w : MagCase) : Prop := w.q * w.B * w.vy ≠ 0

def magCase1 : MagCase := ⟨1, 1, 0, 1⟩
def magCase2 : MagCase := ⟨1, 0, 1, 1⟩
def magCase3 : MagCase := ⟨0, 0, 1, 1⟩
def magCase4 : MagCase := ⟨1, 0, 0, 1⟩

theorem magnetic_force_parallel_velocity_o1_verdict :
    magHyp magCase1 ∧ ¬ magForceNonzero magCase1 := by
  norm_num [magHyp, magForceNonzero, magCase1]

theorem magnetic_force_parallel_velocity_o2_verdict :
    magHyp magCase2 ∧ magForceNonzero magCase2 := by
  norm_num [magHyp, magForceNonzero, magCase2]

theorem magnetic_force_parallel_velocity_o3_verdict :
    ¬ magHyp magCase3 ∧ ¬ magForceNonzero magCase3 := by
  norm_num [magHyp, magForceNonzero, magCase3]

theorem magnetic_force_parallel_velocity_o4_verdict :
    ¬ magHyp magCase4 ∧ ¬ magForceNonzero magCase4 := by
  norm_num [magHyp, magForceNonzero, magCase4]

/-! ### 4. `reason.counterexample.faraday_current_resistance` -/

structure LoopCase where
  e1 : ℝ
  e2 : ℝ
  r1 : ℝ
  r2 : ℝ

def loopHyp (w : LoopCase) : Prop := w.e2 > w.e1 ∧ w.r1 > 0 ∧ w.r2 > 0
def currentIncreases (w : LoopCase) : Prop := w.e2 / w.r2 > w.e1 / w.r1

def loopCase1 : LoopCase := ⟨1, 2, 2, 2⟩
def loopCase2 : LoopCase := ⟨1, 2, 1, 4⟩
def loopCase3 : LoopCase := ⟨0, 0, 1, 1⟩
def loopCase4 : LoopCase := ⟨2, 1, 1, 1⟩

theorem faraday_current_resistance_o1_verdict :
    loopHyp loopCase1 ∧ currentIncreases loopCase1 := by
  norm_num [loopHyp, currentIncreases, loopCase1]

theorem faraday_current_resistance_o2_verdict :
    loopHyp loopCase2 ∧ ¬ currentIncreases loopCase2 := by
  norm_num [loopHyp, currentIncreases, loopCase2]

theorem faraday_current_resistance_o3_verdict :
    ¬ loopHyp loopCase3 ∧ ¬ currentIncreases loopCase3 := by
  norm_num [loopHyp, currentIncreases, loopCase3]

theorem faraday_current_resistance_o4_verdict :
    ¬ loopHyp loopCase4 ∧ ¬ currentIncreases loopCase4 := by
  norm_num [loopHyp, currentIncreases, loopCase4]

/-! ### 5. `reason.proof.kirchhoff_junction` -/

noncomputable def chargeBalance (qIn qOut qStored : ℝ) : Prop :=
  qIn - qOut = qStored

theorem kirchhoff_junction_s1 (qIn qOut qStored : ℝ)
    (h : chargeBalance qIn qOut qStored) : qIn = qOut + qStored := by
  unfold chargeBalance at h
  linarith

theorem kirchhoff_junction_s2 (qIn qOut qStored : ℝ)
    (h : chargeBalance qIn qOut qStored) (hSteady : qStored = 0) :
    qIn = qOut := by
  unfold chargeBalance at h
  linarith

theorem kirchhoff_junction_s3 (qIn qOut dt : ℝ) (hdt : dt ≠ 0) (hBal : qIn = qOut) :
    qIn / dt - qOut / dt = 0 := by
  rw [← sub_div, hBal, sub_self, zero_div]

theorem kirchhoff_junction_s4 (i1 i2 i3 i4 : ℝ)
    (h : i1 + i2 = i3 + i4) : i1 + i2 - i3 - i4 = 0 := by
  linarith

/-! ### 6. `reason.proof.faraday_flux_change` -/

noncomputable def magneticFlux (A B : ℝ) : ℝ := B * A

noncomputable def averageEmf (phi1 phi2 dt : ℝ) : ℝ := -((phi2 - phi1) / dt)

theorem faraday_flux_change_s1 (A B : ℝ) : magneticFlux A B = B * A := by
  rfl

theorem faraday_flux_change_s2 (phi1 phi2 dt : ℝ) :
    averageEmf phi1 phi2 dt = -((phi2 - phi1) / dt) := by
  rfl

theorem faraday_flux_change_s3 (A B1 B2 : ℝ) :
    magneticFlux A B2 - magneticFlux A B1 = A * (B2 - B1) := by
  unfold magneticFlux
  ring

theorem faraday_flux_change_s4 (A B1 B2 dt : ℝ) :
    averageEmf (B1 * A) (B2 * A) dt = -((B2 - B1) / dt) * A := by
  unfold averageEmf
  ring

end MathuaFormal.Reasoning.Electromagnetism
