Critical points identify candidates for peaks and valleys of a real-valued function. The first derivative test tells us how to classify these candidates by looking at the slope on each side. We will find critical points of polynomials and of functions with corners, then distinguish extrema from points where the graph continues in the same direction.

## Local maximum and minimum points

### Definitions

Let \(f:D\to\mathbb{R}\), where \(D\subseteq\mathbb{R}\) is a nonempty subset of the real numbers. A point \(c\in D\) is a **local maximum** if there is some \(\delta>0\) such that

\[f(x)\le f(c)\quad\text{for all }x\in D\text{ with }|x-c|<\delta.\]

For a **local minimum**, reverse the inequality to \(f(x)\ge f(c)\). Equality is allowed, so every point of a constant function is both a local maximum and a local minimum. The extrema are strict if the inequality is strict whenever \(x\ne c\). A global extremum satisfies the corresponding inequality throughout \(D\).

![A graph with a local peak compared to nearby points.](/diagrams/algebrica/max-min-3-1.png)

In this lesson a **critical point** is a point \(c\) in the interior of \(D\) (some open interval around \(c\) lies in \(D\)) where \(f'(c)=0\) or the derivative \(f'(c)\) does not exist as a finite real number. A critical point with \(f'(c)=0\) is called a **stationary point**. We use the input \(c\) as the critical point and \((c,f(c))\) when we need the corresponding point on the graph. Included boundary points, such as the endpoints of a closed interval, can be local extrema under our definition. Check them separately from interior critical points.

By Fermat's theorem, an interior local extremum where \(f\) is differentiable must satisfy \(f'(c)=0\). At a local maximum, the difference quotient \((f(c+h)-f(c))/h\) is nonpositive for sufficiently small \(h>0\) and nonnegative for sufficiently small \(h<0\). If the derivative exists, the two limits agree and must equal zero. For a local minimum the inequalities reverse. Thus every interior local extremum is a critical point, including those where the derivative fails to exist.

### Worked example: a corner

For \(f(x)=|x|\) on \(\mathbb{R}\), the derivative is \(-1\) for \(x<0\) and \(1\) for \(x>0\). At zero the left and right derivatives differ, so \(f'(0)\) does not exist. The point \(c=0\) is critical and \(f(0)=0\) is a strict global minimum because \(|x|>0\) for every \(x\ne0\).

## How to calculate the points of local maximum and minimum

1. Determine the domain of \(f\) and compute \(f'\) where it exists.
2. Find the interior points where \(f'(x)=0\) or \(f'(x)\) does not exist. Include only inputs where \(f\) is defined.
3. Inspect the sign of \(f'\) on either side of each candidate. Check included boundary points separately.

### Theorem: first derivative test

Suppose \(c\) is an interior point and \(f\) is continuous on \((c-\delta,c+\delta)\) for some \(\delta>0\) with this interval contained in its domain. Suppose \(f\) is differentiable on \((c-\delta,c)\) and \((c,c+\delta)\).

| Sign of \(f'\) to the left of \(c\) | Sign of \(f'\) to the right of \(c\) | Classification |
| --- | --- | --- |
| Positive | Negative | Strict local maximum |
| Negative | Positive | Strict local minimum |
| Positive | Positive | Neither |
| Negative | Negative | Neither |

Each sign must hold throughout its side of the neighborhood. If the signs do not fit these cases, use the definition of a local extremum to investigate further.

### Proof

We use the mean value theorem: if a function is continuous on \([u,v]\) and differentiable on \((u,v)\), with \(u<v\), its average slope \((f(v)-f(u))/(v-u)\) equals its derivative at some interior point.

For \(c-\delta<x<c\), apply the theorem on \([x,c]\). There exists \(t\in(x,c)\) such that

\[f(c)-f(x)=f'(t)(c-x).\]

Since \(c-x>0\), the sign of this difference is the sign of the derivative on the left. For \(c<x<c+\delta\), applying the theorem on \([c,x]\) gives some \(s\in(c,x)\) with

\[f(x)-f(c)=f'(s)(x-c).\]

Again \(x-c>0\), so the difference has the sign of the derivative on the right. A positive left sign and negative right sign give \(f(c)>f(x)\) on both sides. The reverse signs give \(f(c)<f(x)\) on both sides. Equal strict signs give values both above and below \(f(c)\), ruling out either extremum. The argument never uses \(f'(c)\), so it also applies to the corner in the first example.

### Worked example: find a critical point

Find the critical point of \(f(x)=x^2-6x+5\), with domain \(\mathbb{R}\). Its derivative \(f'(x)=2x-6\) exists everywhere. Solve

\[2x-6=0\implies x=3.\]

The only critical point is \(x=3\), in the same answer form used in practice. For \(x<3\), the derivative is negative and for \(x>3\) it is positive. Therefore the critical point is a strict local minimum. The graph point is \((3,-4)\), since \(f(3)=9-18+5=-4\).

## Example 1

Find and classify all critical points of \(f(x)=x^3-\frac12 x^2\) on \(\mathbb{R}\).

The function is a polynomial, so it is continuous and differentiable everywhere. Differentiate and factor:

\[f'(x)=3x^2-x=x(3x-1).\]

A product is zero when at least one factor is zero. Hence \(x=0\) or \(x=\frac13\). These are all the critical points because the derivative exists everywhere.

The factors have fixed signs between their zeros:

| Interval | \(x\) | \(3x-1\) | \(f'(x)\) |
| --- | --- | --- | --- |
| \(x<0\) | Negative | Negative | Positive |
| \(0<x<\frac13\) | Positive | Negative | Negative |
| \(x>\frac13\) | Positive | Positive | Positive |

At \(x=0\) the derivative changes from positive to negative, giving a strict local maximum at \((0,0)\). At \(x=\frac13\) the derivative changes from negative to positive, giving a strict local minimum. Its value is

\[f\left(\frac13\right)=\frac1{27}-\frac1{18}=-\frac1{54}.\]

The local minimum graph point is \(\left(\frac13,-\frac1{54}\right)\).

### Common mistakes and counterexamples

- A stationary point need not be an extremum. For \(f(x)=x^3\), the derivative \(3x^2\) vanishes at zero but is positive on both sides. The point \(x=0\) is critical and neither a maximum nor a minimum.
- An undefined derivative alone does not identify a critical point. For \(f(x)=1/x\), zero is outside the domain and cannot be a critical point. Its derivative \(-1/x^2\) is negative wherever it exists.
- Fermat's theorem requires an interior point. On \([0,1]\), the function \(f(x)=x\) has a minimum at zero and a maximum at one, although its slope in the interior is always one.

## Related concepts

The first derivative test builds on Fermat's theorem on stationary points. It prepares you for the second derivative test, inflection points and finding global extrema on closed intervals.

Adapted from Antonio Lupetti, Algebrica, [Maximum, minimum and inflection points](https://algebrica.org/maximum-minimum-and-inflection-points/), sections "Local maximum and minimum points", "How to calculate the points of local maximum and minimum" and "Example 1". Licensed under [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/). The definitions, proof, examples and explanations have been revised for Mathua.
