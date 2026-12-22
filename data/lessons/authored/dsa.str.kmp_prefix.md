# Prefix function and Knuth-Morris-Pratt matching

Precomputing longest proper border lengths lets KMP scan text without ever backing up, finding all pattern occurrences in O(n + m) time. This lesson develops Prefix function and Knuth-Morris-Pratt matching by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Prefix function and Knuth-Morris-Pratt matching: definitions and notation

Precomputing longest proper border lengths lets KMP scan text without ever backing up, finding all pattern occurrences in O(n + m) time. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Prefix function and Knuth-Morris-Pratt matching: core result

The central claim for Prefix function and Knuth-Morris-Pratt matching is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Precomputing longest proper border lengths lets KMP scan text without ever backing up, finding all pattern occurrences in O(n + m) time. The derivation below records the structural reason this works.

## Prefix function and Knuth-Morris-Pratt matching: worked patterns

Practice for Prefix function and Knuth-Morris-Pratt matching varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Prefix function and Knuth-Morris-Pratt matching: Precomputing longest proper border lengths lets KMP scan text without ever backing up, finding all pattern occurrences in O(n + m) time.

## Theorem

Under the definitions of Prefix function and Knuth-Morris-Pratt matching, every finite instance satisfies the characterization summarized here: Precomputing longest proper border lengths lets KMP scan text without ever backing up, finding all pattern occurrences in O(n + m) time.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

Two disjoint parts of a model for Prefix function and Knuth-Morris-Pratt matching have sizes 13 and 13. What is the size of their union?

The answer is **26**. Disjointness makes the union size 13 plus 13 = 26.

## Counterexample

A counterexample to an overbroad version of Prefix function and Knuth-Morris-Pratt matching drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Prefix function and Knuth-Morris-Pratt matching is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Arrays, loops and loop invariants. It provides the foundation for Z-array and linear-time pattern search, Boyer-Moore bad-character and good-suffix shifts, Aho-Corasick multi-pattern automaton and Lyndon words and Duval's factorization.
