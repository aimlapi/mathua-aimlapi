# Multi-armed bandits and regret lower bounds

Bandit learners trade exploration against exploitation, facing a Lai-Robbins logarithmic regret lower bound governed by KL divergence between arm rewards. This lesson develops Multi-armed bandits and regret lower bounds by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Multi-armed bandits and regret lower bounds: definitions and notation

Bandit learners trade exploration against exploitation, facing a Lai-Robbins logarithmic regret lower bound governed by KL divergence between arm rewards. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Multi-armed bandits and regret lower bounds: core result

The central claim for Multi-armed bandits and regret lower bounds is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Bandit learners trade exploration against exploitation, facing a Lai-Robbins logarithmic regret lower bound governed by KL divergence between arm rewards. The derivation below records the structural reason this works.

## Multi-armed bandits and regret lower bounds: worked patterns

Practice for Multi-armed bandits and regret lower bounds varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Multi-armed bandits and regret lower bounds: Bandit learners trade exploration against exploitation, facing a Lai-Robbins logarithmic regret lower bound governed by KL divergence between arm rewards.

## Theorem

Under the definitions of Multi-armed bandits and regret lower bounds, every finite instance satisfies the characterization summarized here: Bandit learners trade exploration against exploitation, facing a Lai-Robbins logarithmic regret lower bound governed by KL divergence between arm rewards.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A two-variable contribution to Multi-armed bandits and regret lower bounds equals 6 times first count plus 6 times second count. What is the total when the counts are 11 and 8?

The answer is **114**. Substitute the counts: 6 times 11 plus 6 times 8 = 114.

## Counterexample

A counterexample to an overbroad version of Multi-armed bandits and regret lower bounds drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Multi-armed bandits and regret lower bounds is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Infinite-horizon discounted Markov decision processes and Kullback-Leibler divergence and Gibbs' inequality. It provides the foundation for Gittins index and upper confidence bound algorithms.
