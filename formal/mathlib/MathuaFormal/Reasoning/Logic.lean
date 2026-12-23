/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Formal verification of all six Logic Reasoning Lab exercises
(`internal/reasoning/catalogue_logic.go`).
-/

namespace MathuaFormal.Reasoning.Logic

/-! ### 1. `reason.assumption.soundness_conditions` -/

inductive Deriv {Formula : Type} (Axiom : Formula → Prop)
    (Rule : Formula → Formula → Prop) : Formula → Prop
  | ax {f} : Axiom f → Deriv Axiom Rule f
  | rule {f g} : Rule f g → Deriv Axiom Rule f → Deriv Axiom Rule g

def Sound {Formula : Type} (Axiom : Formula → Prop)
    (Rule : Formula → Formula → Prop) (Sem : Formula → Prop) : Prop :=
  (∀ f, Axiom f → Sem f) ∧ (∀ f g, Rule f g → Sem f → Sem g)

def Complete {Formula : Type} (Axiom : Formula → Prop)
    (Rule : Formula → Formula → Prop) (Sem : Formula → Prop) : Prop :=
  ∀ f, Sem f → Deriv Axiom Rule f

theorem soundness_conditions_sound {Formula : Type} (Axiom : Formula → Prop)
    (Rule : Formula → Formula → Prop) (Sem : Formula → Prop)
    (hAx : ∀ f, Axiom f → Sem f)
    (hRule : ∀ f g, Rule f g → Sem f → Sem g) :
    ∀ f, Deriv Axiom Rule f → Sem f := by
  intro f h
  induction h with
  | ax hf => exact hAx _ hf
  | rule hfg _ ih => exact hRule _ _ hfg ih

theorem soundness_conditions_o1_necessary :
    ∃ (Formula : Type) (Axiom : Formula → Prop)
      (Rule : Formula → Formula → Prop) (Sem : Formula → Prop),
      (∀ f g, Rule f g → Sem f → Sem g) ∧
      (∃ f, Deriv Axiom Rule f ∧ ¬ Sem f) := by
  refine ⟨Unit, fun _ => True, fun _ _ => False, fun _ => False, ?_, ?_⟩
  · intro _ _ h
    exact h.elim
  · exact ⟨(), Deriv.ax trivial, id⟩

theorem soundness_conditions_o2_necessary :
    ∃ (Formula : Type) (Axiom : Formula → Prop)
      (Rule : Formula → Formula → Prop) (Sem : Formula → Prop),
      (∀ f, Axiom f → Sem f) ∧
      (∃ f, Deriv Axiom Rule f ∧ ¬ Sem f) := by
  refine ⟨Bool, fun b => b = true,
    fun f g => f = true ∧ g = false, fun b => b = true, ?_, ?_⟩
  · intro b hb
    exact hb
  · refine ⟨false, Deriv.rule ⟨rfl, rfl⟩ (Deriv.ax rfl), ?_⟩
    decide

theorem soundness_conditions_o3_o4_o5_irrelevant :
    ∃ (Formula : Type) (Axiom : Formula → Prop)
      (Rule : Formula → Formula → Prop) (Sem : Formula → Prop),
      Sound Axiom Rule Sem ∧
      (∀ f, Deriv Axiom Rule f → Sem f) ∧
      ¬ Complete Axiom Rule Sem := by
  refine ⟨Bool, fun _ => False, fun _ _ => False, fun _ => True, ?_, ?_, ?_⟩
  · constructor
    · intro _ h
      exact h.elim
    · intro _ _ h
      exact h.elim
  · intro f h
    induction h with
    | ax hf => exact hf.elim
    | rule hfg _ _ => exact hfg.elim
  · intro hcomp
    have hd : Deriv (fun _ : Bool => False) (fun _ _ : Bool => False) true :=
      hcomp true trivial
    cases hd with
    | ax hf => exact hf
    | rule hfg _ => exact hfg

/-! ### 2. `reason.counterexample.soundness_not_complete` -/

theorem soundness_not_complete_o1_verdict :
    Sound (Formula := Bool) (fun _ => False) (fun _ _ => False)
        (fun b => b = true) ∧
      ¬ Complete (Formula := Bool) (fun _ => False) (fun _ _ => False)
        (fun b => b = true) := by
  constructor
  · constructor
    · intro _ h
      exact h.elim
    · intro _ _ h
      exact h.elim
  · intro hcomp
    have hd : Deriv (fun _ : Bool => False) (fun _ _ : Bool => False) true :=
      hcomp true rfl
    cases hd with
    | ax hf => exact hf
    | rule hfg _ => exact hfg

theorem soundness_not_complete_o2_verdict :
    Sound (Formula := Bool) (fun b => b = true) (fun _ _ => False)
        (fun b => b = true) ∧
      Complete (Formula := Bool) (fun b => b = true) (fun _ _ => False)
        (fun b => b = true) := by
  constructor
  · constructor
    · intro _ h
      exact h
    · intro _ _ h
      exact h.elim
  · intro _ h
    exact Deriv.ax h

theorem soundness_not_complete_o3_verdict :
    ¬ Sound (Formula := Bool) (fun _ => True) (fun _ _ => False)
        (fun b => b = true) ∧
      Complete (Formula := Bool) (fun _ => True) (fun _ _ => False)
        (fun b => b = true) := by
  constructor
  · intro h
    have hf : false = true := h.1 false trivial
    exact Bool.noConfusion hf
  · intro _ _
    exact Deriv.ax trivial

theorem soundness_not_complete_o4_verdict :
    ¬ Sound (Formula := Bool) (fun b => b = false) (fun _ _ => False)
        (fun b => b = true) ∧
      ¬ Complete (Formula := Bool) (fun b => b = false) (fun _ _ => False)
        (fun b => b = true) := by
  constructor
  · intro h
    have hf : false = true := h.1 false rfl
    exact Bool.noConfusion hf
  · intro hcomp
    have hd : Deriv (fun b : Bool => b = false) (fun _ _ : Bool => False) true :=
      hcomp true rfl
    cases hd with
    | ax hf => exact Bool.noConfusion hf
    | rule hfg _ => exact hfg

/-! ### 3. `reason.proof.hypothetical_syllogism` -/

theorem hypothetical_syllogism_s1 (P Q R : Prop) (_hpq : P → Q)
    (_hqr : Q → R) (hp : P) : P := hp

theorem hypothetical_syllogism_s2 (P Q R : Prop) (hpq : P → Q)
    (_hqr : Q → R) (hp : P) : Q :=
  hpq hp

theorem hypothetical_syllogism_s3 (P Q R : Prop) (hpq : P → Q)
    (hqr : Q → R) (hp : P) : R :=
  hqr (hypothetical_syllogism_s2 P Q R hpq hqr hp)

theorem hypothetical_syllogism_s4 (P Q R : Prop) (hpq : P → Q)
    (hqr : Q → R) : P → R :=
  fun hp => hypothetical_syllogism_s3 P Q R hpq hqr hp

/-! ### 4. `reason.assumption.quantifier_instantiation` -/

theorem quantifier_instantiation_sound {D : Type} (P : D → Prop) (t : D)
    (hAll : ∀ x, P x) : P t :=
  hAll t

theorem quantifier_instantiation_o1_necessary :
    ∃ (D : Type) (P : D → Prop), (∀ x, P x) ∧ ¬ ∃ t : D, P t := by
  refine ⟨Empty, fun _ => False, ?_, ?_⟩
  · intro x
    exact x.elim
  · rintro ⟨t, _⟩
    exact t.elim

theorem quantifier_instantiation_o2_necessary :
    ∃ (D : Type) (P : D → Prop) (t : D), ¬ (∀ x, P x) ∧ ¬ P t := by
  refine ⟨Unit, fun _ => False, (), ?_, ?_⟩
  · intro h
    exact h () 
  · intro h
    exact h

theorem quantifier_instantiation_o3_o4_o5_irrelevant :
    (∀ (P : Unit → Prop), (∀ x, P x) → P ()) ∧
      (∀ (P : Unit → Prop) (t : Unit), P t ↔ P ()) := by
  constructor
  · intro P h
    exact h ()
  · intro P t
    constructor <;> intro h
    · simpa using h
    · simpa using h

/-! ### 5. `reason.counterexample.pairwise_not_joint` -/

inductive Fml
  | p
  | q
  | imp : Fml → Fml → Fml
  | neg : Fml → Fml
  deriving DecidableEq

def evalFml : Bool → Bool → Fml → Bool
  | v, _, .p => v
  | _, w, .q => w
  | v, w, .imp a b => !(evalFml v w a) || evalFml v w b
  | v, w, .neg a => !(evalFml v w a)

def allTrue (v w : Bool) (S : List Fml) : Bool :=
  S.all (fun f => evalFml v w f)

def jointSat (S : List Fml) : Bool :=
  allTrue false false S || allTrue false true S ||
    allTrue true false S || allTrue true true S

def pairSat (S : List Fml) : Bool :=
  S.all (fun f => S.all (fun g => decide (f = g) || jointSat [f, g]))

theorem pairwise_not_joint_o1_verdict :
    pairSat [Fml.p, Fml.imp Fml.p Fml.q, Fml.neg Fml.q] = true ∧
      jointSat [Fml.p, Fml.imp Fml.p Fml.q, Fml.neg Fml.q] = false := by
  decide

theorem pairwise_not_joint_o2_verdict :
    pairSat [Fml.p, Fml.neg Fml.p] = false ∧
      jointSat [Fml.p, Fml.neg Fml.p] = false := by
  decide

theorem pairwise_not_joint_o3_verdict :
    pairSat [Fml.p, Fml.q] = true ∧ jointSat [Fml.p, Fml.q] = true := by
  decide

theorem pairwise_not_joint_o4_verdict :
    pairSat [Fml.p, Fml.imp Fml.p Fml.q] = true ∧
      jointSat [Fml.p, Fml.imp Fml.p Fml.q] = true := by
  decide

/-! ### 6. `reason.proof.contrapositive_equivalence` -/

theorem contrapositive_equivalence_s1 (P Q : Prop) (h : P → Q) : ¬Q → ¬P :=
  fun hq hp => hq (h hp)

theorem contrapositive_equivalence_s2 (P Q : Prop) (h : P → Q) :
    (Q → False) → (P → False) :=
  fun hq hp => hq (h hp)

theorem contrapositive_equivalence_s3 (P Q : Prop) (h : ¬Q → ¬P) : P → Q := by
  intro hp
  exact Classical.byContradiction (fun hq => h hq hp)

theorem contrapositive_equivalence_s4 (P Q : Prop) : (P → Q) ↔ (¬Q → ¬P) := by
  constructor
  · exact contrapositive_equivalence_s1 P Q
  · exact contrapositive_equivalence_s3 P Q

end MathuaFormal.Reasoning.Logic
