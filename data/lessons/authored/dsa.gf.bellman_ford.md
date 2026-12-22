# Bellman-Ford and negative-cycle detection

Relaxing all edges V - 1 times computes single-source shortest paths with negative weights and detects reachable negative cycles on the V-th pass. This lesson develops Bellman-Ford and negative-cycle detection by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Bellman-Ford and negative-cycle detection: definitions and notation

Relaxing all edges V - 1 times computes single-source shortest paths with negative weights and detects reachable negative cycles on the V-th pass. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Bellman-Ford and negative-cycle detection: core result

The central claim for Bellman-Ford and negative-cycle detection is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Relaxing all edges V - 1 times computes single-source shortest paths with negative weights and detects reachable negative cycles on the V-th pass. The derivation below records the structural reason this works.

## Bellman-Ford and negative-cycle detection: worked patterns

Practice for Bellman-Ford and negative-cycle detection varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Bellman-Ford and negative-cycle detection: Relaxing all edges V - 1 times computes single-source shortest paths with negative weights and detects reachable negative cycles on the V-th pass.

## Theorem

Under the definitions of Bellman-Ford and negative-cycle detection, every finite instance satisfies the characterization summarized here: Relaxing all edges V - 1 times computes single-source shortest paths with negative weights and detects reachable negative cycles on the V-th pass.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A paired construction for Bellman-Ford and negative-cycle detection offers 9 choices in the first slot and 9 choices in the second. How many ordered pairs are possible?

The answer is **81**. Independent choices multiply, giving 9 times 9 = 81 ordered pairs.

## Counterexample

A counterexample to an overbroad version of Bellman-Ford and negative-cycle detection drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Bellman-Ford and negative-cycle detection is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Dijkstra's algorithm and shortest paths and Bellman-Ford shortest paths. It provides the foundation for Floyd-Warshall all-pairs shortest paths and Johnson's reweighting for sparse all-pairs shortest paths.
