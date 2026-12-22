# Las Vegas and Monte Carlo randomized algorithms

Las Vegas algorithms always return exact answers with fast expected time while Monte Carlo algorithms run in fixed time with exponentially amplifiable error bounds. This lesson develops Las Vegas and Monte Carlo randomized algorithms by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Las Vegas and Monte Carlo randomized algorithms: definitions and notation

Las Vegas algorithms always return exact answers with fast expected time while Monte Carlo algorithms run in fixed time with exponentially amplifiable error bounds. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Las Vegas and Monte Carlo randomized algorithms: core result

The central claim for Las Vegas and Monte Carlo randomized algorithms is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Las Vegas algorithms always return exact answers with fast expected time while Monte Carlo algorithms run in fixed time with exponentially amplifiable error bounds. The derivation below records the structural reason this works.

## Las Vegas and Monte Carlo randomized algorithms: worked patterns

Practice for Las Vegas and Monte Carlo randomized algorithms varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Las Vegas and Monte Carlo randomized algorithms: Las Vegas algorithms always return exact answers with fast expected time while Monte Carlo algorithms run in fixed time with exponentially amplifiable error bounds.

## Theorem

Under the definitions of Las Vegas and Monte Carlo randomized algorithms, every finite instance satisfies the characterization summarized here: Las Vegas algorithms always return exact answers with fast expected time while Monte Carlo algorithms run in fixed time with exponentially amplifiable error bounds.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite encoding for Las Vegas and Monte Carlo randomized algorithms uses words of length 5 over an alphabet of 5 symbols. How many words are possible?

The answer is **3125**. Each of the 5 positions has 5 choices, giving 5 to the 5 = 3125 words.

## Counterexample

A counterexample to an overbroad version of Las Vegas and Monte Carlo randomized algorithms drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Las Vegas and Monte Carlo randomized algorithms is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Quicksort: partitioning and expected time and The law of total expectation. It provides the foundation for Karger's randomized contraction for global min-cut.
