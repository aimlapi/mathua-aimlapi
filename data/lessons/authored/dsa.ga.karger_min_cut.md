# Karger's randomized contraction for global min-cut

Repeatedly contracting uniformly random edges preserves a fixed minimum cut with probability at least 2/(n(n-1)), solved rapidly via Karger-Stein recursion. This lesson develops Karger's randomized contraction for global min-cut by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Karger's randomized contraction for global min-cut: definitions and notation

Repeatedly contracting uniformly random edges preserves a fixed minimum cut with probability at least 2/(n(n-1)), solved rapidly via Karger-Stein recursion. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Karger's randomized contraction for global min-cut: core result

The central claim for Karger's randomized contraction for global min-cut is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Repeatedly contracting uniformly random edges preserves a fixed minimum cut with probability at least 2/(n(n-1)), solved rapidly via Karger-Stein recursion. The derivation below records the structural reason this works.

## Karger's randomized contraction for global min-cut: worked patterns

Practice for Karger's randomized contraction for global min-cut varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Karger's randomized contraction for global min-cut: Repeatedly contracting uniformly random edges preserves a fixed minimum cut with probability at least 2/(n(n-1)), solved rapidly via Karger-Stein recursion.

## Theorem

Under the definitions of Karger's randomized contraction for global min-cut, every finite instance satisfies the characterization summarized here: Repeatedly contracting uniformly random edges preserves a fixed minimum cut with probability at least 2/(n(n-1)), solved rapidly via Karger-Stein recursion.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite choice model for Karger's randomized contraction for global min-cut selects an unordered pair from 14 labeled items. How many pairs are possible?

The answer is **91**. The number of unordered pairs from 14 items is 14 times 14 minus 1 divided by 2 = 91.

## Counterexample

A counterexample to an overbroad version of Karger's randomized contraction for global min-cut drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Karger's randomized contraction for global min-cut is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Las Vegas and Monte Carlo randomized algorithms and Union-find with ranking and path compression.
