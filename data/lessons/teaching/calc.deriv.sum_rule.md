# The sum and difference rules

The sum and difference rules differentiate a sum or difference of differentiable functions term by term. Constant multiples factor out, so a polynomial or a finite sum of rules can be differentiated one term at a time.

## 3.3 Differentiation Rules

Differentiation is linear: it preserves addition and subtraction and commutes with multiplication by a constant. Together with the power rule, this linearity makes derivatives of polynomials and many combinations of functions straightforward.

### The Basic Rules

If \(c\) is a constant and \(f\) and \(g\) are differentiable, then
\[
(cf)' = c f', \qquad (f+g)' = f' + g', \qquad (f-g)' = f' - g'.
\]
For example, \((4x^3)'=4\cdot 3x^2=12x^2\), and \((x^2+x)'=2x+1\).

### The Constant Rule

For a constant \(c\),
\[
\frac{d}{dx}(c) = 0.
\]
The derivative of a constant function is zero because its graph is horizontal and its rate of change is zero everywhere.

## Theorem (Sum, difference and constant multiple rules)

Let \(f\) and \(g\) be differentiable at \(x\) and let \(c\) be a constant. Then
\[
(f+g)'(x)=f'(x)+g'(x), \qquad (f-g)'(x)=f'(x)-g'(x), \qquad (cf)'(x)=c f'(x).
\]

## Proof

For the sum rule, write the difference quotient as
\[
\frac{(f+g)(x+h)-(f+g)(x)}{h}
=\frac{f(x+h)-f(x)}{h}+\frac{g(x+h)-g(x)}{h}.
\]
Taking \(h\to 0\) and using the limit laws gives \(f'(x)+g'(x)\). The difference rule is identical with a minus sign. For the constant multiple rule,
\[
\frac{cf(x+h)-cf(x)}{h}=c\cdot\frac{f(x+h)-f(x)}{h}\to c f'(x).
\]

## Worked example

Differentiate \(S(x)=4x^3+2x^2-x\) term by term. The power rule gives \((x^3)'=3x^2\), \((x^2)'=2x\) and \(x'=1\). Therefore
\[
S'(x)=4\cdot 3x^2+2\cdot 2x-1=12x^2+4x-1.
\]
At \(x=1\), this gives \(S'(1)=12+4-1=15\). The constant multiple rule keeps the coefficients attached to their terms, and the difference rule keeps the minus sign on the final term.

### Common mistake

A common mistake is to apply the power to a sum term by term when differentiating, writing \((f+g)^2=f'^2+g'^2\) or moving an exponent across addition. For example, \((x^2+x)^2\) is not \(4x^2+2x\); it must first be expanded or differentiated with the chain rule. Another mistake is to drop the minus sign when differentiating a subtracted term. Write every term with its sign before applying the rule.

## Definition

Differentiation is linear: it preserves addition and subtraction and commutes with multiplication by a constant.

## Related concepts

This lesson builds on Power rule for differentiation and provides the foundation for Product rule.
