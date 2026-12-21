# The magnitude of a vector

This lesson develops Magnitude of a vector in trigonometry. It brings together An arrow with components, The hypotenuse of the components and Why the signs drop out and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## A vector as an arrow

A vector such as \(\langle 6, 8 \rangle\) is a displacement: 6 along one axis and 8 along the other,
with the order fixed. Written that way it has no single number attached, but it does have a length,
which is what the magnitude reports.

The magnitude is the distance from the tail to the tip, and it is a number rather than a pair.

## The length from the components

The two components are the legs of a right triangle whose hypotenuse runs from the tail to the tip,
so the magnitude is the Pythagorean hypotenuse: \(|\langle x, y \rangle| = \sqrt{x^{2} + y^{2}}\).
For \(\langle 6, 8 \rangle\) that is \(\sqrt{36 + 64} = \sqrt{100} = 10\).

The formula is the distance formula with one endpoint at the origin, for the same reason: a
displacement and a distance are both differences of coordinates.

## Signed components do not change it

Squaring before adding is what makes the signs irrelevant. \(\langle -6, 8 \rangle\) and
\(\langle 6, 8 \rangle\) point into different quadrants and have the same magnitude, and
\(\langle 3, 4 \rangle\) and \(\langle -3, -4 \rangle\) point in exactly opposite directions at the
same length.

That is also why a vector whose components come from a right triangle has a magnitude that is exact:
the hypotenuse of a triple is a whole number, so 10 is an answer and not an approximation.

## Theorem (Magnitude and unit vectors)

For $\mathbf{v} = (x,y)$, the magnitude is $\|\mathbf{v}\| = \sqrt{x^2+y^2}$, and $\mathbf{v}/\|\mathbf{v}\|$ is the unit vector in the same direction. The magnitude is multiplicative under scalar multiplication and satisfies the triangle inequality.

## Proof

The magnitude is the distance from the origin by the distance formula. Dividing by a positive scalar leaves the direction unchanged and scales the length to 1. Multiplicativity follows from $\|c\mathbf{v}\| = |c|\|\mathbf{v}\|$, and the triangle inequality is the statement that a straight path is shortest, proved by squaring and applying Cauchy–Schwarz.

## Worked example

Find the unit vector in the direction of $(3, -4)$.

**Step 1.** The magnitude is $\sqrt{9+16} = 5$.

**Step 2.** The unit vector is $(3/5, -4/5)$.

**Step 3.** Its magnitude is $\sqrt{9/25 + 16/25} = 1$.

**Answer.** The unit vector is $(0.6, -0.8)$.

**Check.** The direction angle is $\arctan(-4/3) \approx -53.13^\circ$, unchanged by scaling, and the components match $\cos$ and $\sin$ of that angle.

### Counterexample

The magnitude is not additive, and summing magnitudes overestimates any resultant. Two unit vectors at right angles have a resultant of length $\sqrt2$, not 2; treating magnitudes as additive would double the answer. The triangle inequality is the correct statement, and it is strict except when the vectors are parallel.

## Definition

A vector such as \(\langle 6, 8 \rangle\) is a displacement: 6 along one axis and 8 along the other, with the order fixed.

### Common mistake

A common mistake when working with Magnitude of a vector is to skip the step "Read the components as displacements along two axes" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on Right triangle trigonometry and provides the foundation for Dot product and Scalar projection of a vector.
