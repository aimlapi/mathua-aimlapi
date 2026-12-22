# Potential method for amortized bounds

Defining a nonnegative potential function on data-structure state expresses each operation's amortized cost as actual cost plus potential change. This lesson develops Potential method for amortized bounds by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Potential method for amortized bounds: definitions and notation

Defining a nonnegative potential function on data-structure state expresses each operation's amortized cost as actual cost plus potential change. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Potential method for amortized bounds: core result

The central claim for Potential method for amortized bounds is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Defining a nonnegative potential function on data-structure state expresses each operation's amortized cost as actual cost plus potential change. The derivation below records the structural reason this works.

## Potential method for amortized bounds: worked patterns

Practice for Potential method for amortized bounds varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Potential method for amortized bounds: Defining a nonnegative potential function on data-structure state expresses each operation's amortized cost as actual cost plus potential change.

## Theorem

Under the definitions of Potential method for amortized bounds, every finite instance satisfies the characterization summarized here: Defining a nonnegative potential function on data-structure state expresses each operation's amortized cost as actual cost plus potential change.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A model for Potential method for amortized bounds has 20 degrees of freedom and 3 independent constraints are imposed. How many remain?

The answer is **17**. Each independent constraint removes one degree of freedom, so 20 minus 3 = 17 remains.

## Counterexample

A counterexample to an overbroad version of Potential method for amortized bounds drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Potential method for amortized bounds is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Amortized analysis: aggregate and accounting methods. It provides the foundation for Dynamic arrays and geometric table doubling, Splay trees and self-adjusting access, Fibonacci heaps and O(1) amortized decrease-key and Inverse Ackermann analysis of disjoint-set union.
