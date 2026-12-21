# The quotient rule

The quotient rule differentiates a quotient of two differentiable functions wherever the denominator is nonzero. The numerator subtracts the cross term \(f(x)g'(x)\) from \(f'(x)g(x)\), the order matters and the result is divided by the square of the denominator.

## 3.3 Differentiation Rules

A quotient \(f/g\) can be viewed as a product \(f\cdot g^{-1}\). The quotient rule packages the product rule and the reciprocal rule into one formula for functions whose denominator never vanishes.

### The Basic Rules

If \(c\) is a constant and \(f\) and \(g\) are differentiable, then
\[
(cf)' = c f', \qquad (f+g)' = f' + g', \qquad (f-g)' = f' - g'.
\]
These rules simplify the numerator before or after applying the quotient rule.

### The Constant Rule

For a constant \(c\),
\[
\frac{d}{dx}(c) = 0.
\]
For example, \(c'=0\) for every constant \(c\), so constants differentiate to zero.

## Theorem (Quotient rule)

Let \(f\) and \(g\) be differentiable at \(x\) and suppose \(g(x)\neq 0\). Then \(f/g\) is differentiable at \(x\), and
\[
\left(\frac{f}{g}\right)'(x)
= \frac{f'(x)g(x)-f(x)g'(x)}{g(x)^2}.
\]

## Proof

Write \(f/g=f\cdot g^{-1}\). Since \(g(x)\neq 0\), the reciprocal rule gives \((g^{-1})'(x)=-g'(x)/g(x)^2\). Applying the product rule to \(f\cdot g^{-1}\),
\[
\left(\frac{f}{g}\right)'(x)
= f'(x)\frac{1}{g(x)}+f(x)\left(-\frac{g'(x)}{g(x)^2}\right)
= \frac{f'(x)g(x)-f(x)g'(x)}{g(x)^2}.
\]
The hypothesis \(g(x)\neq 0\) keeps every denominator nonzero near \(x\).

## Worked example

Differentiate \(Q(x)=\dfrac{x^2+1}{x-1}\) for \(x\neq 1\). With \(f(x)=x^2+1\) and \(g(x)=x-1\), we have \(f'(x)=2x\) and \(g'(x)=1\). Hence
\[
Q'(x)=\frac{2x(x-1)-1\cdot(x^2+1)}{(x-1)^2}
=\frac{2x^2-2x-x^2-1}{(x-1)^2}
=\frac{x^2-2x-1}{(x-1)^2}.
\]
At \(x=2\), this gives \(Q'(2)=(4-4-1)/1=-1\). A direct check with \(Q(2)=5\) and \(Q(2.01)\approx 4.99005\) gives a difference quotient near \(-1\), consistent with the formula.

### Common mistake

A common mistake is to reverse the numerator and write \((f'g+fg')/g^2\), which is the product-rule pattern instead of the subtraction required by the quotient rule. Another common error is to omit the square on the denominator, writing \(g(x)\) instead of \(g(x)^2\). Both errors break the dimensional check for simple examples such as \(1/x\), whose derivative must be \(-1/x^2\).

## Definition

The quotient rule differentiates a quotient of two differentiable functions wherever the denominator is nonzero.

## Related concepts

This lesson builds on Product rule and provides the foundation for The reciprocal rule.
