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


-- Track 8: Logic and Category Theory (Init/Std)

theorem hypothetical_syllogism (P Q R : Prop) (hpq : P → Q) (hqr : Q → R) : P → R := by
  intro hp
  exact hqr (hpq hp)

theorem contrapositive_equiv (P Q : Prop) : (P → Q) ↔ (¬Q → ¬P) := by
  constructor
  · intro h hq hp
    exact hq (h hp)
  · intro h hp
    exact Classical.byContradiction (fun hq => h hq hp)

theorem forall_and_distrib (α : Type) (P Q : α → Prop) :
    (∀ x, P x ∧ Q x) ↔ (∀ x, P x) ∧ (∀ x, Q x) := by
  constructor
  · intro h
    constructor
    · intro x
      exact (h x).1
    · intro x
      exact (h x).2
  · intro h x
    exact ⟨h.1 x, h.2 x⟩

structure PreCat where
  Obj : Type
  Hom : Obj → Obj → Type
  id : (X : Obj) → Hom X X
  comp : {X Y Z : Obj} → Hom X Y → Hom Y Z → Hom X Z
  id_comp : ∀ {X Y} (f : Hom X Y), comp (id X) f = f
  comp_id : ∀ {X Y} (f : Hom X Y), comp f (id Y) = f
  assoc : ∀ {W X Y Z} (f : Hom W X) (g : Hom X Y) (h : Hom Y Z),
    comp (comp f g) h = comp f (comp g h)

theorem cat_identity_unique (C : PreCat) {X : C.Obj} (e : C.Hom X X)
    (hL : ∀ (Y : C.Obj) (f : C.Hom X Y), C.comp e f = f) : e = C.id X := by
  have h := hL X (C.id X)
  exact (C.comp_id e).symm.trans h

theorem cat_inverse_unique (C : PreCat) {X Y : C.Obj} (f : C.Hom X Y)
    (g h : C.Hom Y X) (hfg : C.comp f g = C.id X) (hgf : C.comp g f = C.id Y)
    (hhf : C.comp h f = C.id Y) (hhg : C.comp f h = C.id X) : g = h := by
  calc g = C.comp (C.id Y) g := (C.id_comp g).symm
    _ = C.comp (C.comp h f) g := by rw [hhf]
    _ = C.comp h (C.comp f g) := C.assoc h f g
    _ = C.comp h (C.id X) := by rw [hfg]
    _ = h := C.comp_id h

theorem cat_mono_comp (C : PreCat) {W X Y : C.Obj} (f : C.Hom W X) (g : C.Hom X Y)
    (hf : ∀ (Z : C.Obj) (a b : C.Hom Z W), C.comp a f = C.comp b f → a = b)
    (hg : ∀ (Z : C.Obj) (a b : C.Hom Z X), C.comp a g = C.comp b g → a = b) :
    ∀ (Z : C.Obj) (a b : C.Hom Z W),
      C.comp a (C.comp f g) = C.comp b (C.comp f g) → a = b := by
  intro Z a b hab
  have hmid : C.comp a f = C.comp b f := by
    refine hg Z (C.comp a f) (C.comp b f) ?_
    rw [C.assoc a f g, C.assoc b f g]
    exact hab
  exact hf Z a b hmid

-- Track 10: Physics Foundations (Init/Std)

theorem mech_momentum_conservation (p1 p2 j1 j2 p1' p2' : Int)
    (h1 : p1' = p1 + j1) (h2 : p2' = p2 + j2) (hJ : j1 + j2 = 0) :
    p1' + p2' = p1 + p2 := by
  omega

theorem em_kirchhoff_junction (i1 i2 i3 i4 : Int) (h : i1 + i2 = i3 + i4) :
    i1 + i2 - i3 - i4 = 0 ∧ i4 = i1 + i2 - i3 := by
  constructor <;> omega

theorem thermo_cycle_first_law (dU Q W : Int) (hFirst : dU = Q - W) (hCycle : dU = 0) :
    Q = W := by
  omega

theorem mech_work_energy_identity (m a F d vf vi : Int)
    (hF : F = m * a) (hKin : vf ^ 2 - vi ^ 2 = 2 * a * d) :
    m * (vf ^ 2 - vi ^ 2) = 2 * F * d := by
  rw [hKin, hF]
  grind

theorem qm_debroglie_relation (lam p h m K : Int)
    (hLam : lam * p = h) (hK : p * p = 2 * m * K) :
    lam * lam * (2 * m * K) = h * h := by
  rw [← hK, ← hLam]
  grind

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

theorem mathphys_pauli_clifford :
    Mat2.add (Mat2.mul pauliX pauliY) (Mat2.mul pauliY pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliX pauliZ) (Mat2.mul pauliZ pauliX) = Mat2.zero ∧
      Mat2.add (Mat2.mul pauliY pauliZ) (Mat2.mul pauliZ pauliY) = Mat2.zero ∧
      Mat2.mul pauliX pauliX = Mat2.one ∧
      Mat2.mul pauliY pauliY = Mat2.one ∧
      Mat2.mul pauliZ pauliZ = Mat2.one := by
  decide


-- Track 12: Foundations and Applied Domains (Init/Std)

theorem arith_column_addition : (27 : Nat) + 48 = 75 := by
  decide

theorem frac_equivalent_scaling : (2 : Nat) * 12 = 8 * 3 := by
  decide

theorem prealgebra_decimal_addition : (120 : Int) + 35 = 155 := by
  decide

theorem geometry_triangle_angle_sum (A B : Int) : A + B + (180 - A - B) = 180 := by
  omega

theorem trig_degree_conversion : (90 : Int) * 2 = 180 := by
  decide

theorem precalc_shift_identity (x h k : Int) : x + h - h + k = x + k := by
  omega

theorem statistics_mean_identity : (2 : Int) + 4 + 6 = 12 ∧ 12 = 3 * 4 := by
  decide

theorem graph_tree_edge_count (n : Int) (hn : 1 ≤ n) : (n - 1) + 1 = n := by
  omega

theorem game_best_response_fixed_point (a b : Int) (ha : a = 3) (hb : b = 2) : a ≥ b := by
  omega

theorem or_network_flow_conservation (fin fout supply : Int) (h : fin + supply = fout) : fin - fout = -supply := by
  omega

theorem ml_perceptron_update (w x eta delta : Int) (h : delta = eta * x) : w + delta = w + eta * x := by
  rw [h]

theorem finmath_compound_identity (P r : Int) : P + P * r = P * (1 + r) := by
  grind


-- Added second paired drills for the remaining domains

theorem arith_subtraction_borrow : (81 : Nat) - 52 = 29 := by
  decide


-- Added second paired drills for the remaining domains

theorem frac_cross_multiply_compare : (3 : Int) * 3 < 2 * 5 := by
  decide


-- Added second paired drills for the remaining domains

theorem prealgebra_decimal_product : (25 : Int) * 12 = 300 := by
  decide


-- Added second paired drills for the remaining domains

theorem geometry_vertical_angles (x y z : Int) (hx : x + z = 180) (hy : y + z = 180) : x = y := by
  omega


-- Added second paired drills for the remaining domains

theorem trig_pythagorean_scaled : (3 : Int) ^ 2 + (4 : Int) ^ 2 = (5 : Int) ^ 2 := by
  decide


-- Added second paired drills for the remaining domains

theorem precalc_polar_radius (r c s : Int) (h : c ^ 2 + s ^ 2 = 1) : (r * c) ^ 2 + (r * s) ^ 2 = r ^ 2 := by
  grind


-- Added second paired drills for the remaining domains

theorem statistics_median_five : (2 + 4 + 5 + 7 + 9 : Nat) / 5 = 5 ∧ (4 : Nat) ≤ 5 ∧ 5 ≤ 7 := by
  decide


-- Added second paired drills for the remaining domains

theorem graph_degree_preserved (a b c : Nat) : a + b + c = c + b + a := by
  omega


-- Added second paired drills for the remaining domains

theorem game_weighted_payoff (p r s : Int) : p * r + (100 - p) * s = 100 * s + p * (r - s) := by
  grind


-- Added second paired drills for the remaining domains

theorem or_tree_edge_count (n : Nat) (hn : 1 ≤ n) : (n - 1) + 1 = n := by
  omega


-- Added second paired drills for the remaining domains

theorem ml_linear_composition (w1 w2 x b1 b2 : Int) : w2 * (w1 * x + b1) + b2 = (w2 * w1) * x + (w2 * b1 + b2) := by
  grind


-- Added second paired drills for the remaining domains

theorem finmath_present_value : (100 * 11) / 10 = 110 := by
  decide

end MathuaCore.FormalDrills
