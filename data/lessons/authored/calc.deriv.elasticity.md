# Elasticity of demand

Price elasticity measures the relative response of quantity demanded to a relative change in price. Because it is dimensionless, changing the currency or the unit of quantity does not change it.

## The elasticity formula

### Definition

Let \(I\) be an open interval of positive real prices and let \(q:I\to(0,\infty)\) be a differentiable demand function with \(q'(p)\le 0\) for every \(p\in I\). Here \(p\) is price and \(q(p)\) is quantity demanded.

The price elasticity of demand is
\[
\varepsilon(p)=-\frac{p}{q(p)}q'(p).
\]
The minus sign makes elasticity nonnegative for this demand model. The formula requires positive price and quantity, so zero price and zero demand are excluded.

### Derivation of the percentage interpretation

For a nonzero price change \(h\) small enough that \(p+h\in I\), the ratio of relative changes is
\[
\frac{(q(p+h)-q(p))/q(p)}{h/p}
=\frac{p}{q(p)}\frac{q(p+h)-q(p)}{h}.
\]
As \(h\to 0\), the difference quotient tends to \(q'(p)\), so the ratio tends to \(-\varepsilon(p)\). Thus a one-percent increase in price, treated as a small change, lowers quantity by approximately \(\varepsilon(p)\) percent.

### Worked example

For power demand \(q(p)=Ap^{-k}\), where \(A>0\), \(k\ge 0\) and \(p>0\), the power rule gives
\[
q'(p)=-kAp^{-k-1},\qquad
\varepsilon(p)=-\frac{p}{Ap^{-k}}(-kAp^{-k-1})=k.
\]
For \(q(p)=6p^{-3}\), enter 3 as the elasticity, regardless of price.

## Elastic, inelastic and unit

Under the same demand hypotheses, classify demand at a price by its elasticity:

- Elastic: \(\varepsilon(p)>1\).
- Inelastic: \(0\le\varepsilon(p)<1\).
- Unit elastic: \(\varepsilon(p)=1\).

### Worked example

For \(q(p)=6p^{-1}\), elasticity is 1, so demand is unit elastic. For \(q(p)=6p^{-3}\), elasticity is 3, so demand is elastic. For \(q(p)=6p^{-1/2}\), elasticity is \(1/2\), so demand is inelastic. When practice asks for a classification code, enter 1 for elastic, 2 for inelastic or 3 for unit elastic.

### Common mistake

A constant slope does not imply constant elasticity. For \(q(p)=100-2p\) on \(0<p<50\), the slope is always \(-2\), but
\[
\varepsilon(20)=\frac{40}{60}=\frac23,
\qquad
\varepsilon(40)=\frac{80}{20}=4.
\]
The same demand function is inelastic at price 20 and elastic at price 40. At price 50 the quantity is zero and elasticity is undefined.

## Elasticity and revenue

Revenue is \(R(p)=pq(p)\). Under the demand hypotheses above, the product rule gives
\[
R'(p)=q(p)+pq'(p)=q(p)(1-\varepsilon(p)).
\]
Since \(q(p)>0\), marginal revenue with respect to price is positive for inelastic demand, negative for elastic demand and zero at unit elasticity. Unit elasticity at one price gives a stationary point of revenue. A maximum requires additional information, such as a change from positive to negative derivative.

### Worked example

For \(q(p)=6p^{-3}\), revenue is \(R(p)=6p^{-2}\) and \(R'(p)=-12p^{-3}<0\) for all positive prices. Revenue decreases as price increases. Enter -1.

For \(q(p)=6p^{-1}\), revenue is constantly 6, so enter 0. For \(q(p)=6p^{-1/2}\), revenue is \(6p^{1/2}\) with derivative \(3p^{-1/2}>0\), so enter 1.

More generally, power demand gives \(R(p)=Ap^{1-k}\) and \(R'(p)=A(1-k)p^{-k}\). The sign is the sign of \(1-k\) throughout the positive price interval, so the derivative determines the direction of revenue change on that interval.

## Related concepts

This lesson uses the power rule, the product rule and marginal analysis.
