# Square-root decomposition and Mo's offline algorithm

Partitioning an array into blocks of size sqrt(n) balances updates and queries, and ordering offline queries by block index solves Mo's intervals in O((n+q)sqrt(n)). This lesson develops Square-root decomposition and Mo's offline algorithm by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Square-root decomposition and Mo's offline algorithm: definitions and notation

Partitioning an array into blocks of size sqrt(n) balances updates and queries, and ordering offline queries by block index solves Mo's intervals in O((n+q)sqrt(n)). The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Square-root decomposition and Mo's offline algorithm: core result

The central claim for Square-root decomposition and Mo's offline algorithm is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Partitioning an array into blocks of size sqrt(n) balances updates and queries, and ordering offline queries by block index solves Mo's intervals in O((n+q)sqrt(n)). The derivation below records the structural reason this works.

## Square-root decomposition and Mo's offline algorithm: worked patterns

Practice for Square-root decomposition and Mo's offline algorithm varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Square-root decomposition and Mo's offline algorithm: Partitioning an array into blocks of size sqrt(n) balances updates and queries, and ordering offline queries by block index solves Mo's intervals in O((n+q)sqrt(n)).

## Theorem

Under the definitions of Square-root decomposition and Mo's offline algorithm, every finite instance satisfies the characterization summarized here: Partitioning an array into blocks of size sqrt(n) balances updates and queries, and ordering offline queries by block index solves Mo's intervals in O((n+q)sqrt(n)).

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite array in a model for Square-root decomposition and Mo's offline algorithm has 8 rows and 8 columns. How many entries does it contain?

The answer is **64**. The array fills 8 rows of 8 entries, giving 8 times 8 = 64 entries.

## Counterexample

A counterexample to an overbroad version of Square-root decomposition and Mo's offline algorithm drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Square-root decomposition and Mo's offline algorithm is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on One- and two-dimensional prefix sums and difference arrays.
