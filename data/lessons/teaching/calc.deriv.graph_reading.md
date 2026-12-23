# Reading derivatives from a graph

A function graph shows the value of a function at each input. Its derivative graph shows the slope of the tangent to the function graph at that input. Comparing the two graphs reveals where a function rises, falls and turns.

## Slope and sign from a graph

### Definition

Let \(f:I\to\mathbb R\) be a real-valued function on an interval \(I\subseteq\mathbb R\) with nonempty interior. At an interior point \(a\), the derivative \(f'(a)\) is the finite limit
\[
f'(a)=\lim_{h\to 0}\frac{f(a+h)-f(a)}{h},\qquad h\ne 0,
\]
when it exists. It is the slope of the tangent line to the graph of \(f\) at \((a,f(a))\).

To estimate this slope on a grid, choose two distinct points \((x_1,y_1)\) and \((x_2,y_2)\) on the tangent line with \(x_1\ne x_2\). Compute \((y_2-y_1)/(x_2-x_1)\) using the axis scales. An upward tangent has positive slope, a downward tangent has negative slope and a horizontal tangent has slope zero. At a corner with unequal one-sided slopes or at a vertical tangent, the finite derivative does not exist. At a domain endpoint only a one-sided slope can be read from within the interval.

### Worked example

The graph of \(f(x)=x^2-3x+2\) has a tangent at \(x=0\). Find its slope.

For \(h\ne 0\), the difference quotient at zero is
\[
\frac{f(h)-f(0)}{h}=\frac{h^2-3h}{h}=h-3.
\]
The limit is \(-3\), so the tangent slopes downward. Its line is \(y=2-3x\), which passes through \((0,2)\) and \((1,-1)\). The rise over run is \((-1-2)/(1-0)=-3\).

## Turning points and extrema

An interior point \(a\) is a local maximum of \(f\) if \(f(x)\le f(a)\) for all \(x\) in some neighborhood of \(a\) within \(I\). For a local minimum the inequality is \(f(x)\ge f(a)\). On an interval, strict increase means \(f(x)<f(y)\) for every pair \(x<y\) in that interval. Strict decrease means \(f(x)>f(y)\). In this lesson a turning point is an interior point where the function switches from strictly increasing on one side to strictly decreasing on the other side or vice versa.

### Theorem (Reading monotonicity from the derivative graph)

Let \(f\) be continuous on \(I\) and differentiable on its interior. If \(f'(x)>0\) at every interior point, then \(f\) is strictly increasing on \(I\). If \(f'(x)<0\) at every interior point, then \(f\) is strictly decreasing on \(I\).

For the first derivative test, let \(a\) be interior to \(I\). Suppose \(f\) is continuous at \(a\) and differentiable on a small open interval on each side of \(a\). If \(f'\) is strictly positive throughout the left interval and strictly negative throughout the right interval, \(f\) has a strict local maximum at \(a\). Reversing the signs gives a strict local minimum. The test also works when \(f'(a)\) is undefined.

### Proof

The mean value theorem states that a function continuous on a closed interval \([x,y]\) and differentiable on \((x,y)\), with \(x<y\), has a point \(c\in(x,y)\) such that
\[
f(y)-f(x)=f'(c)(y-x).
\]
Apply this to any two points \(x<y\) in \(I\). Since \(y-x>0\), the difference has the sign of \(f'(c)\). This proves both monotonicity claims. For the first derivative test, apply the same argument on \([x,a]\) with \(x<a\) and \([a,y]\) with \(a<y\) in the neighborhood. With signs positive then negative, \(f(a)>f(x)\) and \(f(y)<f(a)\). Thus \(f(a)\) exceeds every nearby value on either side. With signs negative then positive both inequalities reverse.

### Worked example

Suppose the graph of \(f'\) on the real line is the parabola \(f'(x)=(x-1)(x-3)\). How many turning points does \(f\) have?

- For \(x<1\), both factors are negative, so \(f'>0\).
- For \(1<x<3\), the first factor is positive and the second negative, so \(f'<0\).
- For \(x>3\), both factors are positive, so \(f'>0\).

The signs change from positive to negative at \(x=1\) and from negative to positive at \(x=3\). There is one local maximum and one local minimum. The answer is 2 turning points. In a differentiable function with isolated derivative zeros and a strict sign on each intervening interval, counting these sign changes counts exactly the interior turning points.

### Common mistake

A common mistake is to treat every zero of \(f'\) as a turning point. For \(f(x)=x^3\), expanding the difference quotient gives \(3x^2+3xh+h^2\), which tends to \(f'(x)=3x^2\). The derivative is zero at the origin and positive on both sides. The function continues to increase through its horizontal tangent. A derivative graph touching the axis without changing sign gives no turning point there.

An interior local extremum has derivative zero if the function is differentiable there (Fermat's theorem). For example, \(f(x)=|x|\) has a strict local minimum at zero with slopes \(-1\) and \(1\) on its two sides. Its derivative at zero is undefined. Endpoints require a separate comparison with nearby domain values. Flat intervals also require attention because every interior point of a constant interval is both a local maximum and a local minimum under the non-strict definitions above.

## Relating the graphs of f and f prime

At each interior input where the derivative exists, the height of the graph of \(f'\) is the slope of the graph of \(f\) at that same input. Large absolute values of \(f'\) indicate steep slopes on axes with fixed scales. A height of zero indicates a horizontal tangent of \(f\). To compare the graphs, align their horizontal axes.

### Worked example

Suppose a differentiable function has five consecutive intervals covering its domain except for four interior boundary points. The signs of \(f'\) in these intervals, from left to right, are
\[
(+,-,-,+,-).
\]
How many interior local maxima does \(f\) have?

The first boundary switches from positive to negative, so it is a local maximum. The next boundary has two negative signs and gives no turn. The third switches from negative to positive, so it is a local minimum. The fourth switches from positive to negative, so it is another local maximum. The answer is 2 local maxima. Count only the positive-to-negative transitions for this question.

A positive height on the derivative graph means a positive slope on the original graph. The original function can still have negative values. For example, \(f(x)=x-5\) has derivative \(1\) everywhere but \(f(0)=-5\). A vertical shift of the original graph preserves all its tangent slopes.

## Related concepts

This lesson builds on Derivative as slope of tangent line and Critical points and the first derivative test.
