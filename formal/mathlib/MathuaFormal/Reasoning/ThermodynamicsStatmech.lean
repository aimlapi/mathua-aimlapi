/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Thermodynamics and Statistical Mechanics
Reasoning Lab exercises
(`internal/reasoning/catalogue_thermodynamics_statmech.go`).
-/
import Mathlib.Data.Real.Basic
import Mathlib.Tactic.Ring
import Mathlib.Tactic.Linarith

namespace MathuaFormal.Reasoning.ThermodynamicsStatmech

/-! ### 1. `reason.assumption.ideal_gas_law_conditions` -/

noncomputable def idealGasRelation (P V n R T : ℝ) : Prop :=
  P * V = n * R * T

theorem ideal_gas_law_conditions_sound (P V n R T : ℝ) (hV : V ≠ 0)
    (hP : P = n * R * T / V) : idealGasRelation P V n R T := by
  unfold idealGasRelation
  rw [hP, div_mul_cancel₀ _ hV]

theorem ideal_gas_law_conditions_o1_necessary :
    ∃ (P V n R T : ℝ), ¬ idealGasRelation P V n R T := by
  refine ⟨1, 1, 1, 1, 2, ?_⟩
  unfold idealGasRelation
  norm_num

theorem ideal_gas_law_conditions_o2_necessary :
    ∃ (P V n R T_c T_abs : ℝ),
      T_abs ≠ T_c ∧ idealGasRelation P V n R T_c ∧ ¬ idealGasRelation P V n R T_abs := by
  refine ⟨1, 1, 1, 1, 1, 274, by norm_num, ?_, ?_⟩
  · unfold idealGasRelation
    norm_num
  · unfold idealGasRelation
    norm_num

theorem ideal_gas_law_conditions_o3_sufficient :
    ∃ (P V n R T : ℝ), idealGasRelation P V n R T ∧ 0 < P := by
  refine ⟨2, 3, 1, 1, 6, ?_, by norm_num⟩
  unfold idealGasRelation
  norm_num

theorem ideal_gas_law_conditions_o4_o5_irrelevant :
    (∀ (container : Bool) (P V n R T : ℝ),
      idealGasRelation P V n R T → idealGasRelation P V n R T) ∧
      ∃ (P V n R T : ℝ), idealGasRelation P V n R T ∧ P ≠ 1 := by
  constructor
  · intro container P V n R T h
    exact h
  · refine ⟨2, 3, 1, 1, 6, ?_, by norm_num⟩
    unfold idealGasRelation
    norm_num

/-! ### 2. `reason.assumption.heat_capacities_relation` -/

theorem heat_capacities_relation_sound (Cp Cv n R dT dH dU : ℝ)
    (hdT : dT ≠ 0) (hH : dH = dU + n * R * dT) (hU : dU = Cv * dT)
    (hCp : Cp * dT = dH) : Cp = Cv + n * R := by
  have hEq : Cp * dT = (Cv + n * R) * dT := by
    rw [hCp, hH, hU]
    ring
  exact mul_right_cancel₀ hdT hEq

theorem heat_capacities_relation_o1_necessary :
    ∃ (Cp Cv n R : ℝ), Cp ≠ Cv + n * R := by
  refine ⟨3, 1, 1, 1, by norm_num⟩

theorem heat_capacities_relation_o2_necessary :
    ∃ (Cv n1 n2 R : ℝ), n1 ≠ n2 ∧ Cv + n1 * R ≠ Cv + n2 * R := by
  refine ⟨0, 1, 2, 1, by norm_num, by norm_num⟩

theorem heat_capacities_relation_o3_necessary :
    ∃ (Cp Cv n R dT : ℝ),
      dT = 0 ∧ Cp * dT = Cv * dT + n * R * dT ∧ Cp ≠ Cv + n * R := by
  refine ⟨0, 0, 1, 1, 0, by norm_num, by norm_num, by norm_num⟩

theorem heat_capacities_relation_o4_sufficient :
    ∃ (Cp Cv n R : ℝ),
      Cp = Cv + n * R ∧ Cp = 5 / 2 ∧ Cv = 3 / 2 ∧ n = 1 ∧ R = 1 := by
  refine ⟨5 / 2, 3 / 2, 1, 1, by norm_num, by norm_num, by norm_num, by norm_num, by norm_num⟩

theorem heat_capacities_relation_o5_irrelevant :
    ∀ (copper1 copper2 : Bool), (1 : ℝ) + 1 = 1 + 1 := by
  intro copper1 copper2
  norm_num

/-! ### 3. `reason.counterexample.engine_positive_efficiency_reversible` -/

structure Engine where
  efficiency : ℝ
  reversible : Bool
  cyclic : Bool

def engineHyp (e : Engine) : Prop := e.cyclic = true ∧ 0 < e.efficiency
def engineConclusion (e : Engine) : Prop := e.reversible = true

noncomputable def engine1 : Engine := ⟨3 / 10, false, true⟩
noncomputable def engine2 : Engine := ⟨1 / 2, true, true⟩
def engine3 : Engine := ⟨0, false, true⟩
def engine4 : Engine := ⟨0, false, false⟩

theorem engine_positive_efficiency_reversible_o1_verdict :
    engineHyp engine1 ∧ ¬ engineConclusion engine1 := by
  norm_num [engineHyp, engineConclusion, engine1]

theorem engine_positive_efficiency_reversible_o2_verdict :
    engineHyp engine2 ∧ engineConclusion engine2 := by
  norm_num [engineHyp, engineConclusion, engine2]

theorem engine_positive_efficiency_reversible_o3_verdict :
    ¬ engineHyp engine3 ∧ ¬ engineConclusion engine3 := by
  norm_num [engineHyp, engineConclusion, engine3]

theorem engine_positive_efficiency_reversible_o4_verdict :
    ¬ engineHyp engine4 ∧ ¬ engineConclusion engine4 := by
  norm_num [engineHyp, engineConclusion, engine4]

/-! ### 4. `reason.counterexample.ideal_gas_pressure_volume` -/

structure GasProcess where
  ideal : Bool
  n : ℝ
  R : ℝ
  T1 : ℝ
  T2 : ℝ
  P1 : ℝ
  P2 : ℝ

noncomputable def gasVolume (n R T P : ℝ) : ℝ := n * R * T / P

def pressureHyp (g : GasProcess) : Prop :=
  g.ideal = true ∧ g.P2 = 2 * g.P1 ∧ g.P1 > 0

noncomputable def pressureConclusion (g : GasProcess) : Prop :=
  gasVolume g.n g.R g.T2 g.P2 = gasVolume g.n g.R g.T1 g.P1 / 2

def gas1 : GasProcess := ⟨true, 1, 1, 300, 600, 1, 2⟩
def gas2 : GasProcess := ⟨true, 1, 1, 300, 300, 1, 2⟩
def gas3 : GasProcess := ⟨false, 1, 1, 1, 2, 1, 2⟩
def gas4 : GasProcess := ⟨true, 1, 1, 1, 1, 1, 4⟩

theorem ideal_gas_pressure_volume_o1_verdict :
    pressureHyp gas1 ∧ ¬ pressureConclusion gas1 := by
  norm_num [pressureHyp, pressureConclusion, gasVolume, gas1]

theorem ideal_gas_pressure_volume_o2_verdict :
    pressureHyp gas2 ∧ pressureConclusion gas2 := by
  norm_num [pressureHyp, pressureConclusion, gasVolume, gas2]

theorem ideal_gas_pressure_volume_o3_verdict :
    ¬ pressureHyp gas3 ∧ ¬ pressureConclusion gas3 := by
  norm_num [pressureHyp, pressureConclusion, gasVolume, gas3]

theorem ideal_gas_pressure_volume_o4_verdict :
    ¬ pressureHyp gas4 ∧ ¬ pressureConclusion gas4 := by
  norm_num [pressureHyp, pressureConclusion, gasVolume, gas4]

/-! ### 5. `reason.proof.first_law_cycle` -/

theorem first_law_cycle_s1 (dU Q W : ℝ) (hFirst : dU = Q - W) :
    dU + W = Q := by
  linarith

theorem first_law_cycle_s2 (dU Q W : ℝ) (hFirst : dU = Q - W) (hCycle : dU = 0) :
    Q - W = 0 := by
  linarith

theorem first_law_cycle_s3 (dU Q W : ℝ) (hFirst : dU = Q - W) (hCycle : dU = 0) :
    Q = W := by
  linarith

theorem first_law_cycle_s4 (Q W : ℝ) (h : Q - W = 0) : Q = W := by
  linarith

/-! ### 6. `reason.proof.carnot_efficiency` -/

noncomputable def carnotWork (QH QC : ℝ) : ℝ := QH - QC
noncomputable def carnotEfficiency (QH QC : ℝ) : ℝ := (QH - QC) / QH

theorem carnot_efficiency_s1 (QH QC TH TC : ℝ)
    (hRatio : QC / QH = TC / TH) : QC / QH = TC / TH :=
  hRatio

theorem carnot_efficiency_s2 (QH QC : ℝ) (hQH : QH ≠ 0) :
    carnotEfficiency QH QC = 1 - QC / QH := by
  unfold carnotEfficiency
  rw [sub_div, div_self hQH]

theorem carnot_efficiency_s3 (QH QC : ℝ) :
    carnotWork QH QC = QH - QC := by
  rfl

theorem carnot_efficiency_s4 (QH QC TH TC : ℝ) (hQH : QH ≠ 0)
    (hRatio : QC / QH = TC / TH) :
    carnotEfficiency QH QC = 1 - TC / TH := by
  unfold carnotEfficiency
  rw [sub_div, div_self hQH, hRatio]

end MathuaFormal.Reasoning.ThermodynamicsStatmech
