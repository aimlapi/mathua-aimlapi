# Manacher's linear-time palindromic substrings

Mirroring palindrome radii around the rightmost palindrome center finds every maximal odd and even palindrome in O(n) time. This lesson develops Manacher's linear-time palindromic substrings by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Manacher's linear-time palindromic substrings: definitions and notation

Mirroring palindrome radii around the rightmost palindrome center finds every maximal odd and even palindrome in O(n) time. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Manacher's linear-time palindromic substrings: core result

The central claim for Manacher's linear-time palindromic substrings is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Mirroring palindrome radii around the rightmost palindrome center finds every maximal odd and even palindrome in O(n) time. The derivation below records the structural reason this works.

## Manacher's linear-time palindromic substrings: worked patterns

Practice for Manacher's linear-time palindromic substrings varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Manacher's linear-time palindromic substrings: Mirroring palindrome radii around the rightmost palindrome center finds every maximal odd and even palindrome in O(n) time.

## Theorem

Under the definitions of Manacher's linear-time palindromic substrings, every finite instance satisfies the characterization summarized here: Mirroring palindrome radii around the rightmost palindrome center finds every maximal odd and even palindrome in O(n) time.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite index band for Manacher's linear-time palindromic substrings runs from minus 13 through 13. How many indices does it contain?

The answer is **27**. There are 13 negative indices, one zero index and 13 positive indices, giving 2 times 13 plus 1 = 27 indices.

## Counterexample

A counterexample to an overbroad version of Manacher's linear-time palindromic substrings drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Manacher's linear-time palindromic substrings is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Z-array and linear-time pattern search.
