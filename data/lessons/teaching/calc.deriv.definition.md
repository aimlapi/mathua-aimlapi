# The derivative as a limit

An average rate of change describes what happens over a nonzero interval. To measure change at a single instant, shrink that interval around a fixed starting point and look for a limiting slope. The derivative captures that slope when the limit exists.

## The limit of a difference quotient

Let \(f:D\to\mathbb{R}\) be a real-valued function, where \(D\subseteq\mathbb{R}\) contains an open interval around the point \(a\). For a real step \(h\neq0\) with \(a+h\in D\), the difference quotient
\[
\frac{f(a+h)-f(a)}{h}
\]
is the slope of the secant line through \((a,f(a))\) and \((a+h,f(a+h))\).

**Definition.** The derivative of \(f\) at \(a\) is
\[
f'(a)=\lim_{h\to0}\frac{f(a+h)-f(a)}{h}
\]
if this two-sided limit exists as a finite real number. In that case \(f\) is differentiable at \(a\). Keep \(a\) fixed as \(h\) approaches zero from either side. At a domain endpoint with an interval of domain points on one side, a one-sided derivative exists if the limit using steps from that side is finite.

### Worked example

Use the limit definition to find the derivative of \(f(x)=x^2\) at \(x=3\), where the input \(x\) ranges over all real numbers.

For \(h\neq0\), expand and factor the numerator:
\[
\frac{(3+h)^2-3^2}{h}=\frac{6h+h^2}{h}=6+h.
\]
As \(h\to0\) from either side, \(6+h\to6\).

**Answer.** \(f'(3)=6\).

**Common mistake.** Substituting \(h=0\) into the original quotient gives the undefined expression \(0/0\). Substituting \(h=0.01\) gives the secant slope \(6.01\), which is only an approximation to the derivative. Compute the limit of the simplified quotient instead.

### Counterexample

For \(f(x)=|x|\) on \(\mathbb{R}\) at \(a=0\), the quotient is \(|h|/h\). It equals \(1\) for \(h>0\) and \(-1\) for \(h<0\). The two limits disagree, so \(f'(0)\) does not exist even though \(f(0)=0\) and the two sides of the graph meet at that point.

## Evaluating the limit algebraically

For a polynomial, expand \(f(a+h)\), subtract \(f(a)\) and factor out \(h\). Cancel only for \(h\neq0\). This preserves the quotient at every nonzero step near zero, so it preserves its limit. Once the expression is a polynomial in \(h\), evaluate the limit by substituting zero in that expression.

### Worked example: derivation for a cubic

Use the limit definition for \(f(x)=x^3\) on \(\mathbb{R}\) at \(x=2\).

For \(h\neq0\),
\[
\begin{aligned}
\frac{(2+h)^3-8}{h}
&=\frac{8+12h+6h^2+h^3-8}{h}\\
&=\frac{h(12+6h+h^2)}{h}\\
&=12+6h+h^2.
\end{aligned}
\]
The last expression tends to \(12\) as \(h\to0\).

**Answer.** \(f'(2)=12\).

For any real point \(a\), the same cancellation gives
\[
\frac{(a+h)^3-a^3}{h}=3a^2+3ah+h^2\quad(h\neq0).
\]
Its limit is \(3a^2\), so the method works at zero and negative points as well.

## Interpreting the derivative

When \(f\) is differentiable at \(a\) under the conditions above, \(f'(a)\) measures the instantaneous rate of change of the output with respect to the input. Its units are output units per input unit.

**Tangent line.** The line through \((a,f(a))\) whose slope is the limit of the secant slopes is
\[
y=f(a)+f'(a)(x-a),
\]
where \(x\) and \(y\) are the horizontal and vertical coordinates. This line approximates the graph near \(a\): for nonzero \(h\), the difference between the actual output at \(a+h\) and the line's output, divided by \(h\), is
\[
\frac{f(a+h)-[f(a)+f'(a)h]}{h}
=\frac{f(a+h)-f(a)}{h}-f'(a)\to0.
\]
This follows directly from the derivative definition.

### Worked example

Use the limit definition to find the derivative of \(f(x)=3x^2\) on \(\mathbb{R}\) at \(x=2\).

For \(h\neq0\),
\[
\frac{3(2+h)^2-12}{h}=\frac{12h+3h^2}{h}=12+3h.
\]
Taking the limit gives \(f'(2)=12\).

**Answer.** 12. The tangent line through \((2,12)\) is \(y=12+12(x-2)\). If \(x\) is measured in seconds and \(f(x)\) in metres, the instantaneous rate at that point is 12 metres per second.

More generally, for real \(k\) and \(a\), the quotient for \(f(x)=kx^2\) at \(a\) is
\[
\frac{k(a+h)^2-ka^2}{h}=\frac{2kah+kh^2}{h}=2ka+kh\quad(h\neq0).
\]
Its limit gives \(f'(a)=2ka\).

**Common mistake.** A positive derivative at one point means that nearby outputs immediately to its right are higher than the output at the point and those immediately to its left are lower. This follows because the difference quotient is positive for sufficiently small nonzero \(h\). To conclude that a function is increasing throughout an interval requires information beyond the derivative at a single point. A negative derivative gives the opposite local comparison. A zero derivative gives a horizontal tangent but need not give a local maximum or minimum: the cubic example's formula gives \(f'(0)=0\), yet \(x^3\) takes negative values to the left of zero and positive values to its right.

## Related concepts

This lesson builds on Difference quotient and Concept of a limit and provides the foundation for Derivatives of absolute value functions.
