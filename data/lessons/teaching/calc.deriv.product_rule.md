# The product rule

The product rule differentiates a product of two differentiable functions. It keeps both terms of the expansion: one term differentiates the first factor while holding the second fixed, and the other differentiates the second factor while holding the first fixed.

## 3.3 Differentiation Rules

Differentiation is linear, and the product rule extends that linearity to products. For differentiable functions \(f\) and \(g\), the derivative of \(fg\) is a sum of two terms rather than the product of the individual derivatives.

### The Basic Rules

If \(c\) is a constant and \(f\) and \(g\) are differentiable, then
\[
(cf)' = c f', \qquad (f+g)' = f' + g', \qquad (f-g)' = f' - g'.
\]
These rules let a derivative be taken term by term once each term is in a form the product rule can handle.

### The Constant Rule

For a constant \(c\),
\[
\frac{d}{dx}(c) = 0.
\]
For example, differentiating 5 gives 0, and differentiating \(3x^2+2x\) gives \(6x+2\).

## Theorem (Product rule)

Let \(f\) and \(g\) be differentiable at \(x\). Then \(fg\) is differentiable at \(x\), and
\[
(fg)'(x) = f'(x)g(x) + f(x)g'(x).
\]

## Proof

Start from the limit definition and add and subtract \(f(x+h)g(x)\) in the numerator:
\[
\begin{aligned}
(fg)'(x)
&= \lim_{h\to 0}\frac{f(x+h)g(x+h)-f(x)g(x)}{h} \\
&= \lim_{h\to 0}\left(
\frac{f(x+h)-f(x)}{h}g(x+h)
+ f(x)\frac{g(x+h)-g(x)}{h}
\right).
\end{aligned}
\]
The difference quotients tend to \(f'(x)\) and \(g'(x)\), while \(g(x+h)\to g(x)\) because differentiability implies continuity. The limit laws then give \(f'(x)g(x)+f(x)g'(x)\).

## Worked example

Differentiate \(P(x)=(x^2+1)(3x-2)\) and evaluate \(P'(1)\). Take \(f(x)=x^2+1\) and \(g(x)=3x-2\), so \(f'(x)=2x\) and \(g'(x)=3\). The product rule gives
\[
P'(x)=2x(3x-2)+3(x^2+1)=9x^2-4x+3.
\]
At \(x=1\), \(P'(1)=9-4+3=8\). Expanding first gives \(P(x)=3x^3-2x^2+3x-2\), whose derivative is \(9x^2-4x+3\), which confirms the answer.

### Common mistake

A common mistake is to differentiate each factor separately and multiply the results, writing \((fg)'=f'g'\). For example, this error would turn the derivative of \(x\cdot x=x^2\) into \(1\cdot1=1\) instead of the correct \(2x\). The product rule adds two terms because changing both factors contributes separately to the change in the product.

## Definition

Differentiation is linear, and the product rule extends that linearity to products.

## Related concepts

This lesson builds on Sum and difference rules and provides the foundation for Quotient rule, Chain rule, Elasticity of demand and Integration by parts.
