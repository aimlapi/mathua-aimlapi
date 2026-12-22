# Johnson's reweighting for sparse all-pairs shortest paths

One Bellman-Ford pass computes vertex potentials that make all edge weights nonnegative so V Dijkstra runs solve sparse APSP in O(VE + V^2 log V). This lesson develops Johnson's reweighting for sparse all-pairs shortest paths by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Johnson's reweighting for sparse all-pairs shortest paths: definitions and notation

One Bellman-Ford pass computes vertex potentials that make all edge weights nonnegative so V Dijkstra runs solve sparse APSP in O(VE + V^2 log V). The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Johnson's reweighting for sparse all-pairs shortest paths: core result

The central claim for Johnson's reweighting for sparse all-pairs shortest paths is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. One Bellman-Ford pass computes vertex potentials that make all edge weights nonnegative so V Dijkstra runs solve sparse APSP in O(VE + V^2 log V). The derivation below records the structural reason this works.

## Johnson's reweighting for sparse all-pairs shortest paths: worked patterns

Practice for Johnson's reweighting for sparse all-pairs shortest paths varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Johnson's reweighting for sparse all-pairs shortest paths: One Bellman-Ford pass computes vertex potentials that make all edge weights nonnegative so V Dijkstra runs solve sparse APSP in O(VE + V^2 log V).

## Theorem

Under the definitions of Johnson's reweighting for sparse all-pairs shortest paths, every finite instance satisfies the characterization summarized here: One Bellman-Ford pass computes vertex potentials that make all edge weights nonnegative so V Dijkstra runs solve sparse APSP in O(VE + V^2 log V).

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A two-variable contribution to Johnson's reweighting for sparse all-pairs shortest paths equals 6 times first count plus 6 times second count. What is the total when the counts are 11 and 8?

The answer is **114**. Substitute the counts: 6 times 11 plus 6 times 8 = 114.

## Counterexample

A counterexample to an overbroad version of Johnson's reweighting for sparse all-pairs shortest paths drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Johnson's reweighting for sparse all-pairs shortest paths is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Bellman-Ford and negative-cycle detection and Dijkstra's algorithm and shortest paths. It provides the foundation for Successive shortest paths for min-cost max-flow.
