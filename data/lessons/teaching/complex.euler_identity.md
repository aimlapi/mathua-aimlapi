# Euler's Identity

**Euler's identity:** The special case of Euler's formula $e^{i\theta}=\cos\theta+i\sin\theta$ at $\theta=\pi$ is $e^{i\pi}+1=0$, linking 0, 1, $i$, $\pi$, and $e$ in one equation.

This lesson develops Euler's identity in complex numbers. It brings together Worked: e to the i pi is negative one, Worked: e to the i pi over two is i and Worked: e to the two i pi is one and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Worked: e to the i pi is negative one

Evaluate $e^{i\pi}$ from the formula:
1. Split into parts: $e^{i\pi}=\cos\pi+i\sin\pi$.
2. Read the trig values: $\cos\pi=-1$ and $\sin\pi=0$.
3. Recombine: $e^{i\pi}=-1+0i=-1$, so $e^{i\pi}+1=0$.

So rotating by a half turn lands exactly on $-1$: the identity is the half-turn case of Euler's formula.

## Worked: e to the i pi over two is i

Evaluate $e^{i\pi/2}$ the same way:
1. Split: $e^{i\pi/2}=\cos(\pi/2)+i\sin(\pi/2)$.
2. Read the values: $\cos(\pi/2)=0$ and $\sin(\pi/2)=1$.
3. Recombine: $e^{i\pi/2}=0+1i=i$.

So a quarter turn lands on $i$: each special angle puts $e^{i\theta}$ at the matching point of the unit circle.

## Worked: e to the two i pi is one

Evaluate $e^{2i\pi}$:
1. Split: $e^{2i\pi}=\cos(2\pi)+i\sin(2\pi)$.
2. Read the values: $\cos(2\pi)=1$ and $\sin(2\pi)=0$.
3. Recombine: $e^{2i\pi}=1+0i=1$.

So a full turn returns to 1: $e^{i\theta}$ is $2\pi$-periodic, parametrizing the unit circle exactly once per period.

## Theorem (Euler's formula)

For every real $\theta$,
$$ e^{i\theta}=\cos\theta+i\sin\theta. $$

## Proof

Define $E(\theta)=e^{i\theta}$ as the sum of the absolutely convergent series $\sum_{n\ge0}(i\theta)^n/n!$. Separate even and odd terms: $i^{2k}=(-1)^k$ and $i^{2k+1}=(-1)^k i$, so
$$ E(\theta)=\sum_{k\ge0}\frac{(-1)^k\theta^{2k}}{(2k)!}+i\sum_{k\ge0}\frac{(-1)^k\theta^{2k+1}}{(2k+1)!}=\cos\theta+i\sin\theta, $$
using the Taylor series of cosine and sine, which converge for all real $\theta$.

## Worked example

Evaluate $e^{i\pi}$.

**Step 1.** $\cos\pi=-1$ and $\sin\pi=0$.

**Step 2.** Euler's formula gives $e^{i\pi}=-1+0i$.

**Step 3.** Rearranged, $e^{i\pi}+1=0$, linking $e$, $i$, $\pi$, 1 and 0.

**Answer.** $e^{i\pi}=-1$.

**Check.** Take modulus: $|e^{i\pi}|=\sqrt{\cos^2\pi+\sin^2\pi}=1$, matching $|e^{i\theta}|=1$ for real $\theta$. Take the argument: $\arg e^{i\pi}=\pi$, which is the point $-1$ on the unit circle.

### Common mistake

Euler's formula is about a real exponent multiplied by $i$; writing $e^{i\theta}=\cos\theta+i\sin\theta$ with $\theta$ complex is a different statement and needs the complex definitions of sine and cosine. A frequent error is to treat $e^{i\theta}$ as a real number: it is a point on the unit circle, so $e^{i\pi/2}=i$ has no real value at all.

## Related concepts

This lesson builds on Exponential form of complex numbers (Euler's formula) and provides the foundation for The fast Fourier transform.
