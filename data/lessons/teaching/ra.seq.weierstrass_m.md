# The Weierstrass M-test

This lesson develops The Weierstrass M-test in real analysis. It brings together Majorants for function series, The M-test and Uniform convergence consequences and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Majorants for function series

A series of functions converges uniformly when its partial sums converge uniformly. The M-test replaces the functions by nonnegative numbers that bound them: if the absolute value of the n-th function is at most M_n everywhere, and the numerical series with terms M_n converges, then the function series converges uniformly and absolutely.

The bound must be uniform in the variable. A pointwise bound that changes with x is not enough. The test is a comparison test transplanted to function space, and the convergence of the numerical majorant is what makes the comparison useful.

## The M-test

Apply the Cauchy criterion to the tail of the series. The tail is bounded by the tail of the numerical series, and the numerical tail can be made small independently of the variable. That independence is exactly uniform convergence. No continuity of the individual terms is required for the convergence conclusion.

If the terms are continuous and the series converges uniformly, the sum is continuous. Integrating a uniformly convergent series term by term is also valid on a bounded interval. Differentiating term by term needs a stronger hypothesis, usually uniform convergence of the differentiated series, so the M-test alone does not justify differentiation.

## Uniform convergence consequences

Uniform convergence lets limits pass through integrals and through continuous functions. It does not generally let limits pass through derivatives. A standard counterexample is a sequence of smooth functions converging uniformly to a function with a corner, which shows that the derivative of the limit need not be the limit of the derivatives.

The M-test is often used to build continuous functions with unusual properties. A series of sawtooth or trigonometric terms with rapidly decreasing amplitudes converges uniformly, and the resulting function can be continuous while failing to be differentiable anywhere. Such constructions rely on the uniformity that the M-test supplies.

## Theorem (Weierstrass M-test)

Let $f_n : X \to \mathbb{R}$ satisfy $|f_n(x)| \le M_n$ for all $x \in X$, with $\sum M_n < \infty$. Then $\sum f_n$ converges uniformly on $X$.

## Proof

For $x \in X$ and $n > m$, $\left|\sum_{k=m+1}^{n} f_k(x)\right| \le \sum_{k=m+1}^{n} M_k$, which is independent of $x$ and tends to 0 as $m \to \infty$ because $\sum M_k$ converges. So the partial sums are uniformly Cauchy, and a uniformly Cauchy sequence of real-valued functions has a uniform limit: at each $x$ it converges, and the same bound makes the convergence uniform.

## Worked example

Show $\sum_{n=1}^{\infty} \frac{\sin(nx)}{n^2}$ converges uniformly on $\mathbb{R}$.

**Step 1.** For every $x$, $|\sin(nx)| \le 1$, so $\left|\frac{\sin(nx)}{n^2}\right| \le \frac{1}{n^2}$.

**Step 2.** $\sum 1/n^2 = \pi^2/6 < \infty$.

**Step 3.** The M-test gives uniform convergence, with tail bound $\sum_{k>N} 1/k^2 \le 1/N$.

**Answer.** The series converges uniformly, and its sum is continuous.

**Check.** The tail after $N = 100$ is at most 0.01 at every $x$, whereas pointwise convergence alone would only promise a bound depending on $x$.

### Counterexample

Pointwise convergence does not give uniform convergence, and the M-test detects the difference. Take $f_n(x) = x^n$ on $[0,1)$. For fixed $x$ the series $\sum x^n$ converges to $x/(1-x)$, but the tail $\sum_{n>N} x^n = x^{N+1}/(1-x)$ is unbounded over the interval: at $x = 1 - 1/(N+1)$ it is about $e^{-1}(N+1)$. No summable $M_n$ dominates, and the convergence is not uniform.

## Definition

The M-test replaces the functions by nonnegative numbers that bound them: if the absolute value of the n-th function is at most M_n everywhere, and the numerical series with terms M_n converges, then the function series converges uniformly and absolutely.

### Common mistake

A common mistake when working with The Weierstrass M-test is to skip the step "Explain the main idea of majorants for function series" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on The Bolzano-Weierstrass theorem and Uniform convergence and applies them to The Weierstrass M-test.
