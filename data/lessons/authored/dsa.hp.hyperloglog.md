# HyperLogLog stochastic averaging

Splitting a stream across m registers and taking the harmonic mean of leading-zero maxima estimates billions of distinct items in kilobytes. This lesson develops HyperLogLog stochastic averaging by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## HyperLogLog stochastic averaging: definitions and notation

Splitting a stream across m registers and taking the harmonic mean of leading-zero maxima estimates billions of distinct items in kilobytes. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## HyperLogLog stochastic averaging: core result

The central claim for HyperLogLog stochastic averaging is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Splitting a stream across m registers and taking the harmonic mean of leading-zero maxima estimates billions of distinct items in kilobytes. The derivation below records the structural reason this works.

## HyperLogLog stochastic averaging: worked patterns

Practice for HyperLogLog stochastic averaging varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

HyperLogLog stochastic averaging: Splitting a stream across m registers and taking the harmonic mean of leading-zero maxima estimates billions of distinct items in kilobytes.

## Theorem

Under the definitions of HyperLogLog stochastic averaging, every finite instance satisfies the characterization summarized here: Splitting a stream across m registers and taking the harmonic mean of leading-zero maxima estimates billions of distinct items in kilobytes.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite encoding for HyperLogLog stochastic averaging uses words of length 5 over an alphabet of 5 symbols. How many words are possible?

The answer is **3125**. Each of the 5 positions has 5 choices, giving 5 to the 5 = 3125 words.

## Counterexample

A counterexample to an overbroad version of HyperLogLog stochastic averaging drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in HyperLogLog stochastic averaging is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Distinct counting and trailing-zero estimators.
