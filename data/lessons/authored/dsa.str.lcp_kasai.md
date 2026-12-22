# LCP arrays and Kasai's linear-time algorithm

Kasai's algorithm exploits the fact that LCP decreases by at most one per suffix step to build the adjacent longest-common-prefix array in O(n). This lesson develops LCP arrays and Kasai's linear-time algorithm by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## LCP arrays and Kasai's linear-time algorithm: definitions and notation

Kasai's algorithm exploits the fact that LCP decreases by at most one per suffix step to build the adjacent longest-common-prefix array in O(n). The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## LCP arrays and Kasai's linear-time algorithm: core result

The central claim for LCP arrays and Kasai's linear-time algorithm is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Kasai's algorithm exploits the fact that LCP decreases by at most one per suffix step to build the adjacent longest-common-prefix array in O(n). The derivation below records the structural reason this works.

## LCP arrays and Kasai's linear-time algorithm: worked patterns

Practice for LCP arrays and Kasai's linear-time algorithm varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

LCP arrays and Kasai's linear-time algorithm: Kasai's algorithm exploits the fact that LCP decreases by at most one per suffix step to build the adjacent longest-common-prefix array in O(n).

## Theorem

Under the definitions of LCP arrays and Kasai's linear-time algorithm, every finite instance satisfies the characterization summarized here: Kasai's algorithm exploits the fact that LCP decreases by at most one per suffix step to build the adjacent longest-common-prefix array in O(n).

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A model for LCP arrays and Kasai's linear-time algorithm has 20 degrees of freedom and 3 independent constraints are imposed. How many remain?

The answer is **17**. Each independent constraint removes one degree of freedom, so 20 minus 3 = 17 remains.

## Counterexample

A counterexample to an overbroad version of LCP arrays and Kasai's linear-time algorithm drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in LCP arrays and Kasai's linear-time algorithm is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Suffix arrays and prefix-doubling construction. It provides the foundation for Suffix trees and Ukkonen's online construction.
