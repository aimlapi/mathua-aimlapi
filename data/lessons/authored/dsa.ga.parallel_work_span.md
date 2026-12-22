# Parallel work-span model and Brent's theorem

Total work W and critical-path span D bound parallel execution time on P processors by max(W/P, D) <= T_P <= W/P + D, exposing algorithmic parallelism. This lesson develops Parallel work-span model and Brent's theorem by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Parallel work-span model and Brent's theorem: definitions and notation

Total work W and critical-path span D bound parallel execution time on P processors by max(W/P, D) <= T_P <= W/P + D, exposing algorithmic parallelism. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Parallel work-span model and Brent's theorem: core result

The central claim for Parallel work-span model and Brent's theorem is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Total work W and critical-path span D bound parallel execution time on P processors by max(W/P, D) <= T_P <= W/P + D, exposing algorithmic parallelism. The derivation below records the structural reason this works.

## Parallel work-span model and Brent's theorem: worked patterns

Practice for Parallel work-span model and Brent's theorem varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Parallel work-span model and Brent's theorem: Total work W and critical-path span D bound parallel execution time on P processors by max(W/P, D) <= T_P <= W/P + D, exposing algorithmic parallelism.

## Theorem

Under the definitions of Parallel work-span model and Brent's theorem, every finite instance satisfies the characterization summarized here: Total work W and critical-path span D bound parallel execution time on P processors by max(W/P, D) <= T_P <= W/P + D, exposing algorithmic parallelism.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A two-variable contribution to Parallel work-span model and Brent's theorem equals 6 times first count plus 6 times second count. What is the total when the counts are 11 and 8?

The answer is **114**. Substitute the counts: 6 times 11 plus 6 times 8 = 114.

## Counterexample

A counterexample to an overbroad version of Parallel work-span model and Brent's theorem drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Parallel work-span model and Brent's theorem is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Recurrences and divide-and-conquer analysis.
