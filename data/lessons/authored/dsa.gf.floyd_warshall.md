# Floyd-Warshall all-pairs shortest paths

Iterating over intermediate vertices k updates pairwise path lengths in O(V^3) time and extracts transitive closure and shortest cycles. This lesson develops Floyd-Warshall all-pairs shortest paths by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Floyd-Warshall all-pairs shortest paths: definitions and notation

Iterating over intermediate vertices k updates pairwise path lengths in O(V^3) time and extracts transitive closure and shortest cycles. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Floyd-Warshall all-pairs shortest paths: core result

The central claim for Floyd-Warshall all-pairs shortest paths is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Iterating over intermediate vertices k updates pairwise path lengths in O(V^3) time and extracts transitive closure and shortest cycles. The derivation below records the structural reason this works.

## Floyd-Warshall all-pairs shortest paths: worked patterns

Practice for Floyd-Warshall all-pairs shortest paths varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Floyd-Warshall all-pairs shortest paths: Iterating over intermediate vertices k updates pairwise path lengths in O(V^3) time and extracts transitive closure and shortest cycles.

## Theorem

Under the definitions of Floyd-Warshall all-pairs shortest paths, every finite instance satisfies the characterization summarized here: Iterating over intermediate vertices k updates pairwise path lengths in O(V^3) time and extracts transitive closure and shortest cycles.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite family for Floyd-Warshall all-pairs shortest paths has three independent label sets of sizes 5, 5 and 5. How many combined labels are possible?

The answer is **125**. Independent choices multiply: 5 times 5 times 5 = 125.

## Counterexample

A counterexample to an overbroad version of Floyd-Warshall all-pairs shortest paths drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Floyd-Warshall all-pairs shortest paths is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Bellman-Ford and negative-cycle detection.
