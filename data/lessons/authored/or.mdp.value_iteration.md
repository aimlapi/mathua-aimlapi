# Value iteration and contraction error bounds

Repeatedly applying the Bellman optimality backup converges geometrically at rate gamma, yielding computable stopping bounds on suboptimality. This lesson develops Value iteration and contraction error bounds by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Value iteration and contraction error bounds: definitions and notation

Repeatedly applying the Bellman optimality backup converges geometrically at rate gamma, yielding computable stopping bounds on suboptimality. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Value iteration and contraction error bounds: core result

The central claim for Value iteration and contraction error bounds is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Repeatedly applying the Bellman optimality backup converges geometrically at rate gamma, yielding computable stopping bounds on suboptimality. The derivation below records the structural reason this works.

## Value iteration and contraction error bounds: worked patterns

Practice for Value iteration and contraction error bounds varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Value iteration and contraction error bounds: Repeatedly applying the Bellman optimality backup converges geometrically at rate gamma, yielding computable stopping bounds on suboptimality.

## Theorem

Under the definitions of Value iteration and contraction error bounds, every finite instance satisfies the characterization summarized here: Repeatedly applying the Bellman optimality backup converges geometrically at rate gamma, yielding computable stopping bounds on suboptimality.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

An iterated construction for Value iteration and contraction error bounds branches into 4 branches for 5 stages. How many leaves are produced?

The answer is **1024**. Each of the 5 stages multiplies the count by 4, giving 4 to the 5 = 1024 leaves.

## Counterexample

A counterexample to an overbroad version of Value iteration and contraction error bounds drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Value iteration and contraction error bounds is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Infinite-horizon discounted Markov decision processes. It provides the foundation for Approximate dynamic programming and curse of dimensionality.
