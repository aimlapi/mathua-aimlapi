# Levenshtein edit distance and Hirschberg linear space

Dynamic programming computes minimum insertions, deletions and substitutions in O(nm), while Hirschberg's divide-and-conquer recovers alignments in O(min(n,m)) space. This lesson develops Levenshtein edit distance and Hirschberg linear space by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Levenshtein edit distance and Hirschberg linear space: definitions and notation

Dynamic programming computes minimum insertions, deletions and substitutions in O(nm), while Hirschberg's divide-and-conquer recovers alignments in O(min(n,m)) space. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Levenshtein edit distance and Hirschberg linear space: core result

The central claim for Levenshtein edit distance and Hirschberg linear space is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Dynamic programming computes minimum insertions, deletions and substitutions in O(nm), while Hirschberg's divide-and-conquer recovers alignments in O(min(n,m)) space. The derivation below records the structural reason this works.

## Levenshtein edit distance and Hirschberg linear space: worked patterns

Practice for Levenshtein edit distance and Hirschberg linear space varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Levenshtein edit distance and Hirschberg linear space: Dynamic programming computes minimum insertions, deletions and substitutions in O(nm), while Hirschberg's divide-and-conquer recovers alignments in O(min(n,m)) space.

## Theorem

Under the definitions of Levenshtein edit distance and Hirschberg linear space, every finite instance satisfies the characterization summarized here: Dynamic programming computes minimum insertions, deletions and substitutions in O(nm), while Hirschberg's divide-and-conquer recovers alignments in O(min(n,m)) space.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite array in a model for Levenshtein edit distance and Hirschberg linear space has 8 rows and 8 columns. How many entries does it contain?

The answer is **64**. The array fills 8 rows of 8 entries, giving 8 times 8 = 64 entries.

## Counterexample

A counterexample to an overbroad version of Levenshtein edit distance and Hirschberg linear space drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Levenshtein edit distance and Hirschberg linear space is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Dynamic programming. It provides the foundation for Bit-parallel string matching and k-mismatch search.
