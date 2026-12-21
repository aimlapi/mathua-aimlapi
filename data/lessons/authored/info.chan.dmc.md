# Discrete memoryless channels and transition matrices

A discrete memoryless channel maps each input symbol independently to an output distribution specified by a row-stochastic transition matrix. This lesson develops Discrete memoryless channels and transition matrices by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Discrete memoryless channels and transition matrices: definitions and notation

A discrete memoryless channel maps each input symbol independently to an output distribution specified by a row-stochastic transition matrix. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Discrete memoryless channels and transition matrices: core result

The central claim for Discrete memoryless channels and transition matrices is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. A discrete memoryless channel maps each input symbol independently to an output distribution specified by a row-stochastic transition matrix. The derivation below records the structural reason this works.

## Discrete memoryless channels and transition matrices: worked patterns

Practice for Discrete memoryless channels and transition matrices varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Discrete memoryless channels and transition matrices: A discrete memoryless channel maps each input symbol independently to an output distribution specified by a row-stochastic transition matrix.

## Theorem

Under the definitions of Discrete memoryless channels and transition matrices, every finite instance satisfies the characterization summarized here: A discrete memoryless channel maps each input symbol independently to an output distribution specified by a row-stochastic transition matrix.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite array in a model for Discrete memoryless channels and transition matrices has 8 rows and 8 columns. How many entries does it contain?

The answer is **64**. The array fills 8 rows of 8 entries, giving 8 times 8 = 64 entries.

## Counterexample

A counterexample to an overbroad version of Discrete memoryless channels and transition matrices drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Discrete memoryless channels and transition matrices is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Mutual information and symmetry and Transition matrices. It provides the foundation for Binary symmetric and binary erasure channels and Jointly typical sequences and packing lemma.
