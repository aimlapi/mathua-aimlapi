# Area under a parametric curve

This lesson develops Area under a parametric curve in calc2. It brings together The area integral, The substitution and A worked area and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## The area integral

The area integral is \(\int y\,dx\), written in the parameter as \(\int y(t)x'(t)\,dt\). With \(x = t\) and \(y = t^2\) on the interval from 0 to 2 the integral is \(\int_0^2 t^2 dt = 8/3\), the area under \(y = x^2\).

## The substitution

The substitution requires \(x(t)\) to be monotone on the interval, so each \(x\) is visited once. The half circle \(x = \cos t\) and \(y = \sin t\) on the interval from 0 to \(\pi\) gives \(\int -\sin^2 t\,dt = -\pi/2\). The sign follows the direction of travel and the magnitude \(\pi/2\) is the area.

## A worked area

A worked area: \(x = t^2\) and \(y = t\) on the interval from 0 to 2 give \(\int_0^2 t \cdot 2t\,dt = 16/3 \approx 5.333\). The curve is \(y = \sqrt{x}\) for \(x\) from 0 to 4. The integral \(\int_0^4 x^{1/2} dx = 16/3\) confirms it.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Derivation

For a curve given by $x=x(t)$, $y=y(t)$ with $t$ running from $t_0$ to $t_1$, the area under the curve is the limit of strips $y\,dx$. Substituting $dx=x'(t)\,dt$ gives

$$A=\int_{t_0}^{t_1}y(t)x'(t)\,dt,$$

with the sign determined by the direction of travel. For a closed curve traversed counterclockwise, this signed area is positive; traversing clockwise gives its negative. The symmetric form

$$A=\frac12\oint\big(x\,dy-y\,dx\big)=\frac12\int_{t_0}^{t_1}\big(xy'-yx'\big)\,dt$$

follows by integrating the derivative of $xy$ around the closed curve, whose total change is zero. The symmetric form is often more convenient because it treats the two coordinates alike and is invariant under translation. For a region bounded by a parametric curve and a straight segment, apply the formula to each piece and add the signed contributions, or split the region into strips as usual.

## Definition

The area integral is \(\int y\,dx\), written in the parameter as \(\int y(t)x'(t)\,dt\).

### Common mistake

A common mistake when working with Area under a parametric curve is to skip the step "Write the area as an integral of y with respect to x" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on Area between two curves and Arc length of a curve and applies them to Area under a parametric curve.
