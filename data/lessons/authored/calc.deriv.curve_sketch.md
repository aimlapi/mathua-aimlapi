# Curve sketching with derivatives and asymptotes

A curve sketch combines the domain, intercepts, limiting behavior, monotonicity and concavity of a real-valued function \(f:D\to\mathbb{R}\), where \(D\subseteq\mathbb{R}\). The graph consists of the points \((x,f(x))\) for \(x\in D\). Each derivative test applies on intervals of the domain where its hypotheses hold.

## Sketching strategy

1. Find the domain and intercepts. Solve \(f(x)=0\) for the horizontal-axis intercepts and evaluate \(f(0)\) for the vertical-axis intercept if \(0\in D\).
2. Check one-sided limits at domain boundaries and limits at infinity. A line \(x=c\) is a vertical asymptote if at least one one-sided limit of \(f(x)\) at \(c\) is infinite. A line \(y=L\) is a horizontal asymptote if \(f(x)\to L\) as \(x\to+\infty\) or \(x\to-\infty\), along a domain extending in that direction.
3. Use the first derivative to classify critical points and the second derivative to locate changes in concavity. Combine this information to draw the branches of the graph.

### Worked example

Sketch \(f(x)=x^3-3x\).

The domain is \(\mathbb{R}\). Factoring gives \(f(x)=x(x^2-3)\), so the intercepts occur at \(x=-\sqrt{3},0,\sqrt{3}\). The cubic term dominates at both ends: \(f(x)\to-\infty\) as \(x\to-\infty\) and \(f(x)\to+\infty\) as \(x\to+\infty\). The polynomial is continuous everywhere and has no vertical or horizontal asymptotes.

\[
f'(x)=3(x-1)(x+1),\qquad f''(x)=6x.
\]

The first derivative is positive on \((-\infty,-1)\) and \((1,\infty)\) and negative on \((-1,1)\). Thus the graph climbs to the local maximum \((-1,2)\), falls to the local minimum \((1,-2)\) and then climbs again. The second derivative is negative to the left of zero and positive to its right. The inflection point is \((0,0)\). When a practice question asks where the inflection occurs, its horizontal coordinate is \(x=0\).

For comparison, the reciprocal function \(f(x)=1/x\) has domain \(\mathbb{R}\setminus\{0\}\). It has no intercepts. As \(x\to0^+\), its values tend to \(+\infty\), so \(x=0\) is a vertical asymptote. As \(x\to\pm\infty\), its values tend to zero, giving horizontal asymptote \(y=0\). The two branches are analyzed in the inflection section below.

## How to calculate the points of local maximum and minimum

### Definitions

An interior point \(c\in D\) is a critical point if \(f'(c)=0\) or the derivative does not exist there. A local maximum at \(c\) means \(f(c)\ge f(x)\) for all domain points sufficiently close to \(c\). For a local minimum the inequality is reversed. Include any endpoints belonging to the domain when looking for extrema.

### Theorem (first derivative test)

Suppose \(f\) is continuous at an interior point \(c\) and differentiable on both sides in an open interval around \(c\). If \(f'\) is positive to the left of \(c\) and negative to the right, \(c\) is a strict local maximum. The reverse sign pattern gives a strict local minimum.

**Proof.** For \(x<c\) sufficiently close to \(c\), the mean value theorem gives \(f(c)-f(x)=f'(t)(c-x)\) for some \(t\in(x,c)\). Both factors are positive in the maximum case. For \(x>c\), the difference \(f(x)-f(c)=f'(t)(x-c)\) is negative for some \(t\in(c,x)\). Thus both sides lie below \(f(c)\). Reversing the signs proves the minimum case.

By Fermat's theorem, a differentiable function at an interior extremum has zero derivative. The converse fails. For example, \(f(x)=x^3\) has \(f'(0)=0\), but its values are negative to the left of zero and positive to the right. Since \(f''(x)=6x\) changes sign at zero, the origin is an inflection point.

### Worked example

For \(f(x)=x^2\) on \(\mathbb{R}\), we have \(f'(x)=2x\). The derivative is negative for \(x<0\), vanishes at zero and is positive for \(x>0\). Hence the graph decreases on \((-\infty,0)\), has a local minimum at \((0,0)\) and increases on \((0,\infty)\).

The same increasing-interval argument works for \(f(x)=x^n\) with integer \(n\ge 2\): since \(f'(x)=nx^{n-1}>0\) for \(x>0\), each such power increases on \((0,\infty)\).

## Identifying inflection points

On an open interval where \(f\) is differentiable, it is concave upward when its derivative is nondecreasing and concave downward when its derivative is nonincreasing. If \(f\) is twice differentiable there, \(f''>0\) implies strictly increasing slopes and \(f''<0\) implies strictly decreasing slopes by the mean value theorem.

An inflection point is a graph point \((c,f(c))\) where \(c\) is interior to \(D\), \(f\) is continuous at \(c\) and the concavity changes between strictly upward and strictly downward on adjacent intervals to the two sides. A sign change of \(f''\) across such a point is sufficient when the function is twice differentiable on the adjacent intervals.

### Worked example

For a positive constant \(a\), let \(f(x)=x^3+3ax^2\) on \(\mathbb{R}\). Then

\[
f'(x)=3x^2+6ax,\qquad f''(x)=6(x+a).
\]

The second derivative vanishes at \(x=-a\). It is negative for \(x<-a\) and positive for \(x>-a\), so the graph changes from downward to upward concavity at \((-a,2a^3)\). For \(a=2\), the inflection point is \((-2,16)\).

### Common mistake

A zero second derivative alone does not establish an inflection point. As a counterexample, for \(f(x)=x^4\), \(f''(x)=12x^2\) is positive on both sides of zero, so the graph remains concave upward.

A change in the sign of the second derivative across a gap in the domain is also insufficient. Consider \(f(x)=1/(x-b)\) for a real constant \(b\) and domain \(\mathbb{R}\setminus\{b\}\). Then
\[
f'(x)=-\frac{1}{(x-b)^2},\qquad f''(x)=\frac{2}{(x-b)^3}.
\]
The graph decreases on both domain intervals. Its left branch is concave downward and its right branch is concave upward. The limits are
\[
\lim_{x\to b^-}f(x)=-\infty,\qquad
\lim_{x\to b^+}f(x)=+\infty,\qquad
\lim_{x\to\pm\infty}f(x)=0.
\]
Thus \(x=b\) is a vertical asymptote and \(y=0\) is a horizontal asymptote. There is no inflection point at \(b\), since the function has no graph point there. Setting \(b=0\) gives the familiar reciprocal graph.

## Related concepts

This lesson builds on Second derivative test for local extrema and Asymptotes of functions.

Adapted from Antonio Lupetti, [Maximum, minimum and inflection points](https://algebrica.org/maximum-minimum-and-inflection-points/), sections on calculating local extrema and identifying inflection points, [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/). The explanations and examples have been revised for Mathua.
