# Pareto dominance

Pareto dominance compares two feasible points without choosing a trade-off. It is the partial order that multiobjective optimisation works with.

This lesson develops Pareto dominance in optimization. It brings together The definition, Weak dominance and A test on two points and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## The definition

One point dominates another when no objective is worse and at least one objective is strictly better. A dominated point can be discarded without any preference between objectives.

## Weak dominance

Weak dominance allows every objective to be equal. Strict dominance requires an improvement somewhere, which is the form used to define a front.

## A test on two points

Compare the vectors coordinatewise and count the wins and losses. A loss anywhere rules out dominance, and a tie everywhere rules out strict dominance.

To check your understanding, compare two objective vectors, distinguish weak from strict and count winning coordinates.

Dominance is the only comparison that needs no weights and no units.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare three designs by (cost, risk).

**Step 1. Write the vectors.** \(A=(3,5)\), \(B=(4,6)\), \(C=(2,6)\).

**Step 2. Apply the definition.** \(A\) dominates \(B\) because \(3\le4\) and \(5\le6\) with at least one strict. \(C\) dominates \(B\) too. \(A\) and \(C\) do not dominate each other.

**Answer.** \(B\) is dominated and can be discarded; \(A\) and \(C\) both remain.

**Check.** Dominance needs no preference information, which is why it is safe to remove a dominated point before any weights are chosen.

## Theorem

Dominance is a partial order: it is transitive and antisymmetric, and it is not total, so some pairs are incomparable. Every finite set therefore has at least one maximal element, and those maximal elements form the Pareto front.

### Common mistake

Treating an incomparable pair as a tie. Two designs that trade off are not equal, and any final choice between them embeds a preference that dominance cannot supply.

## Related concepts

This lesson builds on Anatomy of an optimization problem and provides the foundation for The Pareto front, Multiobjective KKT conditions and Non-dominated sorting.
