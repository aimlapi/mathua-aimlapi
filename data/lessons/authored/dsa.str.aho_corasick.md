# Aho-Corasick multi-pattern automaton

Adding KMP-style failure links to a keyword trie matches an entire dictionary of patterns simultaneously in O(text + output) time. This lesson develops Aho-Corasick multi-pattern automaton by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Aho-Corasick multi-pattern automaton: definitions and notation

Adding KMP-style failure links to a keyword trie matches an entire dictionary of patterns simultaneously in O(text + output) time. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Aho-Corasick multi-pattern automaton: core result

The central claim for Aho-Corasick multi-pattern automaton is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Adding KMP-style failure links to a keyword trie matches an entire dictionary of patterns simultaneously in O(text + output) time. The derivation below records the structural reason this works.

## Aho-Corasick multi-pattern automaton: worked patterns

Practice for Aho-Corasick multi-pattern automaton varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Aho-Corasick multi-pattern automaton: Adding KMP-style failure links to a keyword trie matches an entire dictionary of patterns simultaneously in O(text + output) time.

## Theorem

Under the definitions of Aho-Corasick multi-pattern automaton, every finite instance satisfies the characterization summarized here: Adding KMP-style failure links to a keyword trie matches an entire dictionary of patterns simultaneously in O(text + output) time.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

Two disjoint parts of a model for Aho-Corasick multi-pattern automaton have sizes 13 and 13. What is the size of their union?

The answer is **26**. Disjointness makes the union size 13 plus 13 = 26.

## Counterexample

A counterexample to an overbroad version of Aho-Corasick multi-pattern automaton drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Aho-Corasick multi-pattern automaton is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Prefix tries and compressed radix trees and Prefix function and Knuth-Morris-Pratt matching.
