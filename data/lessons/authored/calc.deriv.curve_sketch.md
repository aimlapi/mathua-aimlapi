# Curve sketching with derivatives and asymptotes

This lesson focuses on Curve sketching with derivatives and asymptotes in the calc1 domain. It develops Sketching strategy; Critical points in sketches; Inflection in sketches and connects the key ideas through worked steps and checks. By the end you should be able to Combine intercepts and asymptotes; Mark critical points first confidently.

## How to calculate the points of local maximum and minimum

Given a continuous function, to find the local maximum and minimum points, we analyze the sign of the first derivative. The procedure involves the following steps:

  * Compute the derivative \( f'(x) \) and determine its domain to identify points where the function is not differentiable (e.g., cusps, corners).

  * Study the sign of the derivative by analyzing where \( f'(x) \) is positive, negative, or zero.

  * Identify local maxima and minima: a point \( x_0 \) is a local maximum if \( f'(x) \) changes from positive to negative around \( x_0 \). A point \( x_0 \) is a local minimum if \( f'(x) \) changes from negative to positive around \( x_0 \).

## Example 1

Let us calculate the local maximum and minimum points of the following function:

\[y = f(x) = x^3 - \frac{1}{2}x^2 \]


Being a [polynomial function](<../polynomial-function/>), it is continuous and differentiable for all \( x \in \mathbb{R} \). Therefore, it does not have any points of discontinuity within its domain. Let us now calculate the first derivative of the function. We obtain:

\[f'(x) = 3x^2 - x\]


Now, we study the sign of the derivative by imposing: \[3x^2 - x > 0 \]

Passing to the associated equation, we obtain:

\[3x^2 - x = 0 \implies x(3x -1) = 0\]

The equation is satisfied for \( x = 0 \) and \( x = \dfrac{1}{3} \).


Returning to the inequality, we obtain that \( f'(x) > 0 \) for \( x < 0 \) and \( x > \dfrac{1}{3} \).


Let us now represent the sign chart and observe that the function is increasing for \( x < 0 \), decreasing for \( 0 < x < \dfrac{1}{3} \), and increasing again for \( x > \dfrac{1}{3} \).

| | \[0 \]| \[+\dfrac{1}{3} \]
---|---|---|---
\( f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)
\( f(x) \)| \( \boldsymbol{\nearrow} \)| \( \boldsymbol{\searrow} \)| \( \boldsymbol{\nearrow} \)


For ( x = 0 ) the function takes the value \( f(0) = 0^3 - \dfrac{1}{2}0^2 = 0 \). The point \( (0,0) \) is therefore a local maximum.


For \( x = \dfrac{1}{3} \), the function takes the value: \[\begin{align} f\left( \dfrac{1}{3} \right) &= \left( \dfrac{1}{3} \right)^3 - \dfrac{1}{2} \left( \dfrac{1}{3} \right)^2 \\\\[0.5em] &= \dfrac{1}{27} - \dfrac{1}{2} \times \dfrac{1}{9} \\\\[0.5em] &= -\dfrac{1}{54}\\\ \end{align} \]

The point \( \left( \dfrac{1}{3}, -\dfrac{1}{54} \right) \) is therefore a local minimum. In this way, we have found the local maximum and minimum points of the function \(f(x)\).

## Example 2

Let us consider the function from Example 1 and determine its [convexity and concavity](<../convexity-and-concavity-of-functions/>):

\[y = f(x) = x^3 - \frac{1}{2}x^2 \]


The second derivative of the function is:

\[f''(x) = 6x - 1 \]

Let us now study the sign by imposing:

\[6x - 1 > 0 \implies x > \frac{1}{6} \]


Let’s represent the sign chart, obtaining the intervals in which the function is concave upward or concave downward.

| | \[\dfrac{1}{6} \]
---|---|---
\( f''(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)
\( f(x) \)| \( \boldsymbol{\bigcup} \)| \( \boldsymbol{\bigcap} \)
Concavity| Upward| Downward

In this way, we have obtained the intervals of concavity of the function.

## Identifying inflection points

An inflection point occurs when the concavity of a function changes sign. This change indicates a transition from a concave upward shape to a concave downward shape, or vice versa. To determine if a point is truly an inflection point, we need to verify if the second derivative \(f{\prime}{\prime}(x)\) changes sign as we pass through that point.

  * A point \( x_0 \) is a horizontal inflection point if: \[f'(x_0) = 0, \quad f''(x_0) = 0 \] but the concavity changes sign in the neighborhood of \( x_0 \). In this case, the tangent line at \( x_0 \) is horizontal.

  * A point \( x_0 \) is a vertical inflection point if the function is not differentiable at \( x_0 \) and the concavity changes sign around \( x_0 \). This type of inflection point often occurs at points with sharp corners or cusps where the function is continuous but not smooth.

  * A point \( x_0 \) is an oblique inflection point if: \[f'(x_0) \neq 0, \quad f''(x_0) = 0 \] and the concavity changes sign around \( x_0 \). In this case, the tangent line is neither horizontal nor vertical but has a non-zero slope.

## Exercises to find maxima, minima, and inflection points of functions

  * \[\text{1. } \quad f(x) = x^3 - 6x^2 + 9x \] [solution](<#>)

  * \[\text{2. } \quad f(x) = \dfrac{x^2}{x^2 + 1} \] [solution](<#>)

  * \[\text{3. } \quad f(x) = \ln(x^2 + 1) \] [solution](<#>)

  * \[\text{4. } \quad f(x) = x e^{-x} \] [solution](<#>)

  * \[\text{5. } \quad f(x) = \sin(x) + \cos(x) \] [solution](<#>)

  * \[\text{5. } \quad f(x) = x^2 \ln(x) \] [solution](<#>)


##### The proposed functions are carefully designed to help you consolidate your understanding of local maxima, minima, and inflection points. Each function requires you to compute the first and second derivatives, identify critical points, and analyze concavity changes. Some are more direct, while others involve algebraic manipulation or mixed expressions ([polynomial](<../polynomials>), [exponential](<../exponential-function/>), [logarithmic](<../logarithms/>), or [trigonometric](<../unit-circle/>)). Try to determine and classify all relevant points independently before checking the solutions.

## Theorem (Fermat's rule and the second derivative test)

Let \(f\) be differentiable on an open interval containing \(c\).

1. If \(f\) has a local maximum or local minimum at \(c\), then \(f'(c)=0\).
2. If \(f'(c)=0\) and \(f''(c)>0\), then \(f\) has a local minimum at \(c\). If
   \(f'(c)=0\) and \(f''(c)<0\), then \(f\) has a local maximum at \(c\).

## Proof

For (1), suppose \(c\) is a local maximum. For small positive \(h\),
\(f(c+h)\le f(c)\), so the right difference quotient is at most 0 and its
limit \(f'(c)\) is at most 0. For small negative \(h\), the numerator is at
most 0 and the denominator is negative, so the quotient is at least 0
and \(f'(c)\) is at least 0. Hence \(f'(c)=0\). The minimum case is the
same with the inequalities reversed.

For (2), Taylor's formula with Peano remainder at \(c\), using \(f'(c)=0\),
gives
\[
f(c+h)=f(c)+\tfrac12 f''(c)h^{2}+o(h^{2})
=f(c)+h^{2}\left(\tfrac12 f''(c)+o(1)\right).
\]
If \(f''(c)>0\), the bracket is positive for all sufficiently small nonzero
\(h\), so \(f(c+h)>f(c)\) and \(c\) is a local minimum. If \(f''(c)<0\), the
bracket is negative and \(c\) is a local maximum.

### Common mistake

A zero derivative is necessary, not sufficient. The function \(f(x)=x^{3}\)
has \(f'(0)=0\) and no extremum at 0. The second derivative does not repair
this: \(f''(0)=0\) leaves the test silent, and both \(x^{4}\) (a minimum) and
\(x^{3}\) (no extremum) satisfy it. Check a sign change of \(f'\), or inspect
higher derivatives, before naming an extremum.

## Definition

Being a [polynomial function](<../polynomial-function/>), it is continuous and differentiable for all \( x \in \mathbb{R} \).

## Related concepts

This lesson builds on Second derivative test for local extrema and Asymptotes of functions and applies them to Curve sketching with derivatives and asymptotes.
