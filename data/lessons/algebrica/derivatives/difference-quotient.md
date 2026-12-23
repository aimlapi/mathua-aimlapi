A difference quotient measures the average rate of change of a function between two distinct inputs. Imagine recording the distance traveled at two different times. Dividing the change in distance by the elapsed time gives the average speed when the distance is total distance traveled.

## What is the difference quotient

Let \(I\) be a real interval and \(f:I\to\mathbb R\). Choose a base point \(c\in I\) and a real increment \(h\neq 0\) such that \(c+h\in I\).

The horizontal change is \(\Delta x=h\) and the vertical change is \(\Delta y=f(c+h)-f(c)\). The **difference quotient** is

\[\frac{\Delta y}{\Delta x}=\frac{f(c+h)-f(c)}{h}.\]

It is the slope of the secant through the points \((c,f(c))\) and \((c+h,f(c+h))\). The increment can be positive or negative.

![A secant through two points on the function graph](/diagrams/algebrica/difference-quotient-2.png)

### Worked example: quadratic

For \(f(x)=2x^2+3x\) on \(\mathbb R\), compute the quotient at \(c=2\) with \(h=3\).

1. Find the second input: \(c+h=5\).
2. Evaluate both outputs: \(f(5)=65\) and \(f(2)=14\).
3. Subtract and divide: \((65-14)/3=17\).

### Worked example: linear

For \(f(x)=4x+1\) on \(\mathbb R\), with any admissible \(c\) and \(h\),

\[\frac{4(c+h)+1-(4c+1)}{h}=\frac{4h}{h}=4.\]

For instance, \(c=3\) and \(h=2\) give \((21-13)/2=4\). Every secant of this line has the same slope.

## Alternative forms

If the two inputs are \(x_0,x_1\in I\) with \(x_1\neq x_0\), the same quotient is

\[\frac{f(x_1)-f(x_0)}{x_1-x_0}.\]

Set \(x_0=c\) and \(x_1=c+h\) to recover the increment form. Swapping the two inputs reverses the signs of both differences and leaves the quotient unchanged.

### Worked example: cubic

For \(f(x)=x^3\) on \(\mathbb R\), take \(x_0=2\) and \(x_1=5\). The increment is \(h=3\).

\[\frac{5^3-2^3}{5-2}=\frac{125-8}{3}=39.\]

The increment form gives the same result.

### Derivation for a cubic

Expanding the cube for general \(c\) and nonzero \(h\) gives

\[\frac{(c+h)^3-c^3}{h}=\frac{3c^2h+3ch^2+h^3}{h}=3c^2+3ch+h^2.\]

At \(c=2\) and \(h=3\), this equals \(12+18+9=39\).

### Worked example: base point zero

For \(f(x)=3x^2+2x\) on \(\mathbb R\), use inputs zero and four:

\[\frac{f(4)-f(0)}{4-0}=\frac{56-0}{4}=14.\]

### Domain restriction

For \(f(x)=\sqrt{x}\) on \([0,\infty)\), take \(c=4\). The allowed increments satisfy \(h\geq -4\) and \(h\neq 0\). Rationalizing gives

\[\frac{\sqrt{4+h}-2}{h}
=\frac{(4+h)-4}{h(\sqrt{4+h}+2)}
=\frac{1}{\sqrt{4+h}+2}.\]

The conjugate is positive on the allowed domain. At \(h=-4\), both forms give \(1/2\). At \(h=-5\), neither form is real.

## From secant slope to a limit

Suppose \(c\) is an interior point of \(I\). If the following two-sided limit exists as a finite real number, it defines the derivative at \(c\):

\[f'(c)=\lim_{h\to 0}\frac{f(c+h)-f(c)}{h}.\]

For \(f(x)=3x^2\) on \(\mathbb R\) and \(c=2\),

\[\frac{3(2+h)^2-12}{h}=\frac{12h+3h^2}{h}=12+3h\quad(h\neq 0).\]

The limit is \(12\). For comparison, the finite quotient with \(h=1\) is \(15\).

**Common mistake:** substituting zero for the increment in the original quotient gives \(0/0\), which is undefined. Simplification is valid only for nonzero increments. The limit of the simplified expression can exist even when the original quotient is undefined at zero.

### Counterexample: a corner

A finite difference quotient also does not guarantee a derivative. For \(f(x)=|x|\) on \(\mathbb R\) at \(c=0\), the quotient is \(|h|/h\). It equals \(1\) for positive \(h\) and \(-1\) for negative \(h\). The two one-sided limits differ, so the derivative does not exist at zero.

## Related concepts

The concept of a limit explains how a quotient can approach a value without being defined at the limiting input. The derivative as a limit builds on this idea.

## Selected references

Adapted from Antonio Lupetti, [Difference quotient](https://algebrica.org/difference-quotient/), sections "What is the difference quotient" and "Alternative forms", under [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/). The exposition and worked practice have been revised for Mathua.
