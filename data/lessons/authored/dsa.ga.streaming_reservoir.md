# Streaming algorithms: reservoir and Misra-Gries

Reservoir sampling draws a uniform k-item sample in one pass with O(k) memory, and Misra-Gries tracks deterministic heavy hitters in O(1/epsilon) counters. This lesson develops Streaming algorithms: reservoir and Misra-Gries by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Streaming algorithms: reservoir and Misra-Gries: definitions and notation

Reservoir sampling draws a uniform k-item sample in one pass with O(k) memory, and Misra-Gries tracks deterministic heavy hitters in O(1/epsilon) counters. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Streaming algorithms: reservoir and Misra-Gries: core result

The central claim for Streaming algorithms: reservoir and Misra-Gries is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Reservoir sampling draws a uniform k-item sample in one pass with O(k) memory, and Misra-Gries tracks deterministic heavy hitters in O(1/epsilon) counters. The derivation below records the structural reason this works.

## Streaming algorithms: reservoir and Misra-Gries: worked patterns

Practice for Streaming algorithms: reservoir and Misra-Gries varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Streaming algorithms: reservoir and Misra-Gries: Reservoir sampling draws a uniform k-item sample in one pass with O(k) memory, and Misra-Gries tracks deterministic heavy hitters in O(1/epsilon) counters.

## Theorem

Under the definitions of Streaming algorithms: reservoir and Misra-Gries, every finite instance satisfies the characterization summarized here: Reservoir sampling draws a uniform k-item sample in one pass with O(k) memory, and Misra-Gries tracks deterministic heavy hitters in O(1/epsilon) counters.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite set in Streaming algorithms: reservoir and Misra-Gries has 14 labeled elements. How many subsets of size 3 does it contain?

The answer is **364**. Choosing 3 elements from 14 gives the binomial coefficient 14 choose 3, which is 364.

## Counterexample

A counterexample to an overbroad version of Streaming algorithms: reservoir and Misra-Gries drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Streaming algorithms: reservoir and Misra-Gries is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Count-Min sketch for heavy hitters.
