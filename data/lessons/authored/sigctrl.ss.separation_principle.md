# Output feedback and the separation principle

Connecting state feedback to a Luenberger estimate yields closed-loop eigenvalues equal to the disjoint union of controller and observer eigenvalues. This lesson develops Output feedback and the separation principle by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Output feedback and the separation principle: definitions and notation

Connecting state feedback to a Luenberger estimate yields closed-loop eigenvalues equal to the disjoint union of controller and observer eigenvalues. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Output feedback and the separation principle: core result

The central claim for Output feedback and the separation principle is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Connecting state feedback to a Luenberger estimate yields closed-loop eigenvalues equal to the disjoint union of controller and observer eigenvalues. The derivation below records the structural reason this works.

## Output feedback and the separation principle: worked patterns

Practice for Output feedback and the separation principle varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Output feedback and the separation principle: Connecting state feedback to a Luenberger estimate yields closed-loop eigenvalues equal to the disjoint union of controller and observer eigenvalues.

## Theorem

Under the definitions of Output feedback and the separation principle, every finite instance satisfies the characterization summarized here: Connecting state feedback to a Luenberger estimate yields closed-loop eigenvalues equal to the disjoint union of controller and observer eigenvalues.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

Two disjoint parts of a model for Output feedback and the separation principle have sizes 13 and 13. What is the size of their union?

The answer is **26**. Disjointness makes the union size 13 plus 13 = 26.

## Counterexample

A counterexample to an overbroad version of Output feedback and the separation principle drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Output feedback and the separation principle is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on State feedback and Ackermann pole placement and Luenberger state observers and estimation error. It provides the foundation for Kalman-Bucy filtering, LQG and H-infinity robustness.
