# Bit-parallel string matching and k-mismatch search

Packing NFA state transitions into machine-word bitmasks executes exact and approximate k-error matching in O(n * ceil(m/w)) word operations. This lesson develops Bit-parallel string matching and k-mismatch search by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Bit-parallel string matching and k-mismatch search: definitions and notation

Packing NFA state transitions into machine-word bitmasks executes exact and approximate k-error matching in O(n * ceil(m/w)) word operations. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Bit-parallel string matching and k-mismatch search: core result

The central claim for Bit-parallel string matching and k-mismatch search is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Packing NFA state transitions into machine-word bitmasks executes exact and approximate k-error matching in O(n * ceil(m/w)) word operations. The derivation below records the structural reason this works.

## Bit-parallel string matching and k-mismatch search: worked patterns

Practice for Bit-parallel string matching and k-mismatch search varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Bit-parallel string matching and k-mismatch search: Packing NFA state transitions into machine-word bitmasks executes exact and approximate k-error matching in O(n * ceil(m/w)) word operations.

## Theorem

Under the definitions of Bit-parallel string matching and k-mismatch search, every finite instance satisfies the characterization summarized here: Packing NFA state transitions into machine-word bitmasks executes exact and approximate k-error matching in O(n * ceil(m/w)) word operations.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite model for Bit-parallel string matching and k-mismatch search has 12 independent binary choices. How many total configurations are possible?

The answer is **4096**. Each of the 12 choices is selected or not, so there are 2 to the 12 = 4096 configurations.

## Counterexample

A counterexample to an overbroad version of Bit-parallel string matching and k-mismatch search drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Bit-parallel string matching and k-mismatch search is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Levenshtein edit distance and Hirschberg linear space.
