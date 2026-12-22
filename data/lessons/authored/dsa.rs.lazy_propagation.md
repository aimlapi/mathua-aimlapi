# Segment trees with lazy range propagation

Deferring range-update tags at internal nodes until children are visited keeps range-assign and range-add updates O(log n) worst case. This lesson develops Segment trees with lazy range propagation by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Segment trees with lazy range propagation: definitions and notation

Deferring range-update tags at internal nodes until children are visited keeps range-assign and range-add updates O(log n) worst case. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Segment trees with lazy range propagation: core result

The central claim for Segment trees with lazy range propagation is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Deferring range-update tags at internal nodes until children are visited keeps range-assign and range-add updates O(log n) worst case. The derivation below records the structural reason this works.

## Segment trees with lazy range propagation: worked patterns

Practice for Segment trees with lazy range propagation varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Segment trees with lazy range propagation: Deferring range-update tags at internal nodes until children are visited keeps range-assign and range-add updates O(log n) worst case.

## Theorem

Under the definitions of Segment trees with lazy range propagation, every finite instance satisfies the characterization summarized here: Deferring range-update tags at internal nodes until children are visited keeps range-assign and range-add updates O(log n) worst case.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A two-variable contribution to Segment trees with lazy range propagation equals 6 times first count plus 6 times second count. What is the total when the counts are 11 and 8?

The answer is **114**. Substitute the counts: 6 times 11 plus 6 times 8 = 114.

## Counterexample

A counterexample to an overbroad version of Segment trees with lazy range propagation drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Segment trees with lazy range propagation is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Segment trees for associative range queries. It provides the foundation for Dynamic and implicit sparse segment trees.
