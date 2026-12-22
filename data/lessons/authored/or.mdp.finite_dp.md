# Finite-horizon dynamic programming and Bellman recursion

Backward Bellman recursion computes optimal stage-dependent policies by decomposing sequential reward plus expected continuation value. This lesson develops Finite-horizon dynamic programming and Bellman recursion by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Finite-horizon dynamic programming and Bellman recursion: definitions and notation

Backward Bellman recursion computes optimal stage-dependent policies by decomposing sequential reward plus expected continuation value. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Finite-horizon dynamic programming and Bellman recursion: core result

The central claim for Finite-horizon dynamic programming and Bellman recursion is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Backward Bellman recursion computes optimal stage-dependent policies by decomposing sequential reward plus expected continuation value. The derivation below records the structural reason this works.

## Finite-horizon dynamic programming and Bellman recursion: worked patterns

Practice for Finite-horizon dynamic programming and Bellman recursion varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Finite-horizon dynamic programming and Bellman recursion: Backward Bellman recursion computes optimal stage-dependent policies by decomposing sequential reward plus expected continuation value.

## Theorem

Under the definitions of Finite-horizon dynamic programming and Bellman recursion, every finite instance satisfies the characterization summarized here: Backward Bellman recursion computes optimal stage-dependent policies by decomposing sequential reward plus expected continuation value.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite array in a model for Finite-horizon dynamic programming and Bellman recursion has 8 rows and 8 columns. How many entries does it contain?

The answer is **64**. The array fills 8 rows of 8 entries, giving 8 times 8 = 64 entries.

## Counterexample

A counterexample to an overbroad version of Finite-horizon dynamic programming and Bellman recursion drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Finite-horizon dynamic programming and Bellman recursion is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Dynamic programming and Markov chains. It provides the foundation for Infinite-horizon discounted Markov decision processes and Optimal stopping and the secretary problem.
