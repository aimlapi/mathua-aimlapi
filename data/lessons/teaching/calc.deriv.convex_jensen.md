# Convexity and Jensen's Inequality

Imagine two inputs with the same average as a single constant input. If the cost of each input grows convexly, varying the inputs can raise the average cost. Jensen's inequality makes that comparison precise and convexity also helps identify global minima.

## Two faces of convexity

**Convex function:** let \(I\subseteq\mathbb{R}\) be a nonempty interval. A real-valued function \(f:I\to\mathbb{R}\) is convex on \(I\) if, for all \(x,y\in I\) and \(0\le t\le1\),
\[
f((1-t)x+ty)\le(1-t)f(x)+tf(y).
\]
The interval contains the weighted input \((1-t)x+ty\). Geometrically, the graph lies at or below each chord. Equality is allowed, including when \(x=y\) or \(t=0,1\). Concavity reverses the inequality.

For a twice-differentiable function on an open interval, convexity is equivalent to \(f''\ge0\) throughout the interval. On a closed interval, the same test applies in its interior if the function is also continuous at the endpoints. The derivative of a differentiable convex function is nondecreasing. Convexity is preserved by addition of convex functions on the same interval and by multiplication by a nonnegative constant: add or scale the defining inequalities to see this. An affine function \(f(x)=ax+b\), with real constants \(a,b\), is both convex and concave because its chord inequality is an equality.

**Worked example.** Decide whether \(f(x)=x^3\) is convex on \(\mathbb{R}\). The first derivative is \(3x^2\) and the second is \(6x\). The second derivative is negative for \(x<0\), so the function fails the convexity test on the whole real line. It is convex on \([0,\infty)\), since it is continuous at zero and \(6x\ge0\) for positive \(x\).

**Common mistake.** An increasing function need not be convex, as \(x^3\) shows. Conversely, \(f(x)=x^2\) is convex on \(\mathbb{R}\) but decreasing for negative \(x\). Convexity concerns how the slopes change.

## Jensen's inequality

### Theorem

Let \(f:I\to\mathbb{R}\) be convex on a nonempty real interval \(I\), let \(n\ge1\) be an integer and let \(x_1,\dots,x_n\in I\). For weights \(\lambda_1,\dots,\lambda_n\ge0\) with \(\sum_{i=1}^n\lambda_i=1\), Jensen's inequality states
\[
f\left(\sum_{i=1}^{n}\lambda_{i}x_{i}\right)
\le\sum_{i=1}^{n}\lambda_{i}f(x_{i}).
\]
For concave functions the inequality reverses (apply Jensen to \(-f\)). Equality holds when \(f\) is affine on the interval between the smallest and largest inputs with positive weight, since substituting \(f(x)=ax+b\) makes both sides equal. In particular, all equal inputs give equality for any convex function. Zero-weight inputs have no effect. If the chord inequality is strict for distinct points and interior weights (strict convexity), then equality requires that all positive-weight inputs coincide. Indeed, any two distinct positive-weight inputs can first be combined using the strict chord inequality and then Jensen can be applied to the reduced list.

### Proof

For one point the weight is 1 and both sides coincide. For two points the claim is the definition of convexity. For \(n\ge 3\), suppose the inequality holds for \(n-1\) weights. Write \(\mu=\sum_{i=1}^{n-1}\lambda_i\). If \(\mu=0\), then \(\lambda_n=1\) and both sides equal \(f(x_n)\). Otherwise define \(\lambda_i'=\lambda_i/\mu\) for \(i<n\). These weights are nonnegative and sum to 1, so \(z=\sum_{i<n}\lambda_i'x_i\) lies in \(I\).

Since \(\mu+\lambda_n=1\), convexity and the induction hypothesis give
\[
\begin{aligned}
f(\mu z+\lambda_n x_n)&\le \mu f(z)+\lambda_n f(x_n)\\
&\le \mu\sum_{i<n}\lambda_i'f(x_i)+\lambda_n f(x_n)\\
&=\sum_{i=1}^n\lambda_i f(x_i).
\end{aligned}
\]
The input on the left is \(\sum_{i=1}^n\lambda_i x_i\), which proves the claim.

### Worked example

Take \(f(x)=x^2\), inputs 1 and 3 and weights \(1/2\) and \(1/2\). The weighted input is 2, so its function value is \(f(2)=4\). The weighted output is \((1+9)/2=5\). Jensen predicts \(4\le5\), with a gap of 1.

With weights \(1/4\) and \(3/4\), the weighted input is \(5/2\). The value there is \(25/4\) and the weighted output is \(7\), giving \(25/4\le7\). If the weights are 0 and 1 instead, both sides are 9.

**Common mistake.** The direction depends on convexity. For the concave function \(f(x)=\sqrt{x}\) on \([0,4]\), equal weights on 0 and 4 give \(f(2)=\sqrt{2}>1=(f(0)+f(4))/2\). Thus the convex version of Jensen would be false here. Nonnegative weights matter too: for the square function with inputs 1 and 3, weights \(-1/2\) and \(3/2\) sum to 1 but give a squared weighted input of 16 and a weighted output of 13. These weights violate the hypothesis.

## Subgradients and uses

A finite real-valued convex function is continuous at every interior point of its interval, but endpoint continuity is not guaranteed. For example, on \([0,1]\) the function equal to 1 at zero and 0 elsewhere is convex: any interior weighted input has value 0 and the weighted output is nonnegative. A weighted input of zero forces every positively weighted input to be zero, giving equality. The function is discontinuous at zero. It can have corners, such as \(f(x)=|x|\) at zero. A subgradient of a convex function \(f:I\to\mathbb{R}\) at \(a\in I\) is a real slope \(s\) satisfying
\[
f(x)\ge f(a)+s(x-a)\qquad\text{for every }x\in I.
\]
The line through \((a,f(a))\) with slope \(s\) supports the graph from below. At a differentiable interior point of a convex function, \(f'(a)\) is a subgradient. To see this, apply convexity to \(a\) and \(x\) with weight \(0<t\le1\), divide by \(t\) and let \(t\) tend to zero from above. The resulting inequality is \(f'(a)(x-a)\le f(x)-f(a)\).

If zero is a subgradient at \(a\), its defining inequality reads \(f(x)\ge f(a)\) for every \(x\in I\). Thus a stationary interior point of a differentiable convex function is a global minimum. Jensen also gives a lower bound on a weighted average of convex costs by evaluating the cost at the weighted average of the inputs.

**Worked example.** Find the subgradients of \(f(x)=|x|\) on \(\mathbb{R}\) at zero. The inequality becomes \(|x|\ge sx\). For positive \(x\), dividing by \(x\) gives \(s\le1\). For negative \(x\), dividing by \(x\) reverses the inequality and gives \(s\ge-1\). At zero both sides vanish. Hence the subgradients are exactly \([-1,1]\). This includes zero, so the global minimum is attained at zero with value 0, despite the corner.

### Worked practice count

How many of these statements are true?

- \(e^x\) is convex on \(\mathbb{R}\).
- \(\log x\) (the natural logarithm) is concave on \((0,\infty)\).
- \(x^3\) is convex on \(\mathbb{R}\).
- \(|x|\) is convex on \(\mathbb{R}\).
- Every convex function is bounded.
- Convexity requires a strictly positive second derivative everywhere.
- Affine functions are both convex and concave.
- Jensen reverses for convex functions.

**Solution.** The first two statements are true because the second derivatives are \(e^x>0\) and \(-1/x^2<0\), respectively. The third is false by the sign of \(6x\). The fourth is true by the triangle inequality: \(|(1-t)x+ty|\le(1-t)|x|+t|y|\) for \(0\le t\le1\). The fifth is false because \(x^2\) is convex and unbounded on \(\mathbb{R}\). The sixth is false because affine functions are convex with second derivative zero and \(|x|\) has a corner. The seventh is true by the chord equality. The eighth is false by the quadratic Jensen example.

**Answer.** 4.

## Related concepts

This lesson builds on convexity and concavity of functions, the second derivative test and weighted averages.
