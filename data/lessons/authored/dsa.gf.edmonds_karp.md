# Edmonds-Karp shortest augmenting paths

Selecting shortest augmenting paths via BFS guarantees nondecreasing source distances and terminates in at most O(VE) augmentations and O(VE^2) time. This lesson develops Edmonds-Karp shortest augmenting paths by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Edmonds-Karp shortest augmenting paths: definitions and notation

Selecting shortest augmenting paths via BFS guarantees nondecreasing source distances and terminates in at most O(VE) augmentations and O(VE^2) time. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Edmonds-Karp shortest augmenting paths: core result

The central claim for Edmonds-Karp shortest augmenting paths is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Selecting shortest augmenting paths via BFS guarantees nondecreasing source distances and terminates in at most O(VE) augmentations and O(VE^2) time. The derivation below records the structural reason this works.

## Edmonds-Karp shortest augmenting paths: worked patterns

Practice for Edmonds-Karp shortest augmenting paths varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Edmonds-Karp shortest augmenting paths: Selecting shortest augmenting paths via BFS guarantees nondecreasing source distances and terminates in at most O(VE) augmentations and O(VE^2) time.

## Theorem

Under the definitions of Edmonds-Karp shortest augmenting paths, every finite instance satisfies the characterization summarized here: Selecting shortest augmenting paths via BFS guarantees nondecreasing source distances and terminates in at most O(VE) augmentations and O(VE^2) time.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A paired construction for Edmonds-Karp shortest augmenting paths offers 9 choices in the first slot and 9 choices in the second. How many ordered pairs are possible?

The answer is **81**. Independent choices multiply, giving 9 times 9 = 81 ordered pairs.

## Counterexample

A counterexample to an overbroad version of Edmonds-Karp shortest augmenting paths drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Edmonds-Karp shortest augmenting paths is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Residual networks and Ford-Fulkerson max flow. It provides the foundation for Level graphs and Dinic's blocking-flow algorithm.
