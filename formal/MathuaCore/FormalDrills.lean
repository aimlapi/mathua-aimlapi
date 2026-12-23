/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Offline Lean 4 verification of all 12 Phase 4 interactive Init/Std formal-proof
drills from internal/reasoning/catalogue_formal.go. Every theorem compiles using
Init/Std only (zero Mathlib) and standard axioms only.
-/

namespace MathuaCore.FormalDrills

theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by
  exact hpq hp

theorem and_comm_prop (P Q : Prop) (h : P ∧ Q) : Q ∧ P := by
  exact ⟨h.2, h.1⟩

theorem or_comm_prop (P Q : Prop) (h : P ∨ Q) : Q ∨ P := by
  cases h with
  | inl hp => exact Or.inr hp
  | inr hq => exact Or.inl hq

theorem contrapositive_step (P Q : Prop) (h : P → Q) : ¬Q → ¬P := by
  intro hnq hp
  exact hnq (h hp)

theorem absurd_elim (P Q : Prop) (hp : P) (hnp : ¬P) : Q := by
  exact False.elim (hnp hp)

theorem even_sum (a b : Int) (ha : ∃ k : Int, a = 2 * k) (hb : ∃ m : Int, b = 2 * m) :
    ∃ n : Int, a + b = 2 * n := by
  rcases ha with ⟨k, rfl⟩
  rcases hb with ⟨m, rfl⟩
  exact ⟨k + m, by omega⟩

theorem divides_trans (a b c : Int) (hab : ∃ k : Int, b = a * k) (hbc : ∃ m : Int, c = b * m) :
    ∃ n : Int, c = a * n := by
  rcases hab with ⟨k, rfl⟩
  rcases hbc with ⟨m, rfl⟩
  exact ⟨k * m, by grind⟩

theorem mod_add_compat (m a b c d : Int) (h1 : a % m = b % m) (h2 : c % m = d % m) :
    (a + c) % m = (b + d) % m := by
  rw [Int.add_emod, h1, h2, ← Int.add_emod]

def triSum : Nat → Nat
  | 0 => 0
  | n + 1 => triSum n + (n + 1)

theorem twice_triSum (n : Nat) : 2 * triSum n = n * (n + 1) := by
  induction n with
  | zero => rfl
  | succ k ih =>
    simp only [triSum]
    grind

theorem invariant_step (s k : Nat) (h : 2 * s = k * (k + 1)) :
    2 * (s + (k + 1)) = (k + 1) * (k + 2) := by
  grind

theorem binsearch_mid_bounds (lo hi : Nat) (h : lo < hi) :
    lo ≤ lo + (hi - lo) / 2 ∧ lo + (hi - lo) / 2 < hi := by
  omega

theorem binsearch_strict_shrink (lo hi : Nat) (h : lo < hi) :
    hi - (lo + (hi - lo) / 2 + 1) < hi - lo ∧ (lo + (hi - lo) / 2) - lo < hi - lo := by
  omega

end MathuaCore.FormalDrills
