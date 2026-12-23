/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Offline Lean 4 verification of all interactive Init/Std formal-proof drills
from internal/reasoning/catalogue_formal*.go. Every theorem compiles using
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

theorem de_morgan_or (P Q : Prop) (h : ¬(P ∨ Q)) : ¬P ∧ ¬Q := by
  constructor
  · intro hp
    exact h (Or.inl hp)
  · intro hq
    exact h (Or.inr hq)

theorem exists_forall_to_forall_exists (α β : Type) (R : α → β → Prop)
    (h : ∃ x : α, ∀ y : β, R x y) : ∀ y : β, ∃ x : α, R x y := by
  intro y
  rcases h with ⟨x, hx⟩
  exact ⟨x, hx y⟩

theorem list_append_len (α : Type) (xs ys : List α) :
    (xs ++ ys).length = xs.length + ys.length := by
  induction xs with
  | nil => simp
  | cons x rest ih =>
    simp [ih]
    omega

theorem pow_two_gt_n (n : Nat) : n < 2 ^ n := by
  induction n with
  | zero => omega
  | succ k ih =>
    rw [Nat.pow_succ]
    omega

def choose : Nat → Nat → Nat
  | _, 0 => 1
  | 0, _ + 1 => 0
  | n + 1, k + 1 => choose n k + choose n (k + 1)

theorem choose_one (n : Nat) : choose n 1 = n := by
  induction n with
  | zero => rfl
  | succ k ih =>
    simp [choose, ih]
    omega

theorem heap_parent_strictly_smaller (i : Nat) (h : 0 < i) : (i - 1) / 2 < i := by
  omega

theorem heap_children_invert_parent (i : Nat) :
    ((2 * i + 1) - 1) / 2 = i ∧ ((2 * i + 2) - 1) / 2 = i := by
  omega

theorem split_sizes_sum (n : Nat) : n / 2 + (n - n / 2) = n ∧ n / 2 ≤ n := by
  omega

theorem dot2_comm (x₁ x₂ y₁ y₂ : Int) :
    x₁ * y₁ + x₂ * y₂ = y₁ * x₁ + y₂ * x₂ := by
  rw [Int.mul_comm x₁ y₁, Int.mul_comm x₂ y₂]

theorem det2_multiplicative (a b c d e f g h : Int) :
    (a * e + b * g) * (c * f + d * h) - (a * f + b * h) * (c * e + d * g) =
      (a * d - b * c) * (e * h - f * g) := by
  grind

theorem group_left_cancel (G : Type) (mul : G → G → G) (e : G) (inv : G → G)
    (assoc : ∀ x y z, mul (mul x y) z = mul x (mul y z))
    (one_mul : ∀ x, mul e x = x) (inv_mul : ∀ x, mul (inv x) x = e)
    (a b c : G) (h : mul a b = mul a c) : b = c := by
  calc b = mul e b := (one_mul b).symm
    _ = mul (mul (inv a) a) b := by rw [inv_mul]
    _ = mul (inv a) (mul a b) := assoc (inv a) a b
    _ = mul (inv a) (mul a c) := by rw [h]
    _ = mul (mul (inv a) a) c := (assoc (inv a) a c).symm
    _ = mul e c := by rw [inv_mul]
    _ = c := one_mul c

theorem group_identity_unique (G : Type) (mul : G → G → G) (e e' : G)
    (he : ∀ x, mul e x = x) (he' : ∀ x, mul x e' = x) : e = e' := by
  calc e = mul e e' := (he' e).symm
    _ = e' := he e'

-- Track 0: Lean 4 Foundations (Init/Std)

theorem add_zero_rfl (n : Nat) : n + 0 = n := by
  rfl

theorem hypothesis_exact (P : Prop) (hp : P) : P := by
  exact hp

theorem implication_self (P : Prop) : P → P := by
  intro hp
  exact hp

theorem chain_implications (P Q R : Prop) (hp : P) (hpq : P → Q) (hqr : Q → R) : R := by
  apply hqr
  apply hpq
  exact hp

theorem rewrite_add_eq (a b c : Nat) (h : a = b) : a + c = b + c := by
  rw [h]

theorem witness_from_eq (a : Int) (h : a = 3) : ∃ k : Int, a = k := by
  exact ⟨3, h⟩

end MathuaCore.FormalDrills
