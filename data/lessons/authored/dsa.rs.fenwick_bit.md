# Fenwick trees (binary indexed trees)

Indexing partial sums by lowest set bits supports point updates and prefix-sum queries in O(log n) time and exactly n words of memory. This lesson develops Fenwick trees (binary indexed trees) by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Fenwick trees (binary indexed trees): definitions and notation

Indexing partial sums by lowest set bits supports point updates and prefix-sum queries in O(log n) time and exactly n words of memory. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Fenwick trees (binary indexed trees): core result

The central claim for Fenwick trees (binary indexed trees) is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Indexing partial sums by lowest set bits supports point updates and prefix-sum queries in O(log n) time and exactly n words of memory. The derivation below records the structural reason this works.

## Fenwick trees (binary indexed trees): worked patterns

Practice for Fenwick trees (binary indexed trees) varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Fenwick trees (binary indexed trees): Indexing partial sums by lowest set bits supports point updates and prefix-sum queries in O(log n) time and exactly n words of memory.

## Theorem

Under the definitions of Fenwick trees (binary indexed trees), every finite instance satisfies the characterization summarized here: Indexing partial sums by lowest set bits supports point updates and prefix-sum queries in O(log n) time and exactly n words of memory.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite encoding for Fenwick trees (binary indexed trees) uses words of length 5 over an alphabet of 5 symbols. How many words are possible?

The answer is **3125**. Each of the 5 positions has 5 choices, giving 5 to the 5 = 3125 words.

## Counterexample

A counterexample to an overbroad version of Fenwick trees (binary indexed trees) drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Fenwick trees (binary indexed trees) is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on One- and two-dimensional prefix sums and difference arrays. It provides the foundation for Range-update Fenwick trees and 2D BITs and Euler tour flattening and subtree range queries.
