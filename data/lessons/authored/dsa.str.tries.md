# Prefix tries and compressed radix trees

Tries index strings character by character along root-to-node edges for O(L) prefix lookup, while radix trees compress unary chains. This lesson develops Prefix tries and compressed radix trees by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Prefix tries and compressed radix trees: definitions and notation

Tries index strings character by character along root-to-node edges for O(L) prefix lookup, while radix trees compress unary chains. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Prefix tries and compressed radix trees: core result

The central claim for Prefix tries and compressed radix trees is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Tries index strings character by character along root-to-node edges for O(L) prefix lookup, while radix trees compress unary chains. The derivation below records the structural reason this works.

## Prefix tries and compressed radix trees: worked patterns

Practice for Prefix tries and compressed radix trees varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Prefix tries and compressed radix trees: Tries index strings character by character along root-to-node edges for O(L) prefix lookup, while radix trees compress unary chains.

## Theorem

Under the definitions of Prefix tries and compressed radix trees, every finite instance satisfies the characterization summarized here: Tries index strings character by character along root-to-node edges for O(L) prefix lookup, while radix trees compress unary chains.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite encoding for Prefix tries and compressed radix trees uses words of length 5 over an alphabet of 5 symbols. How many words are possible?

The answer is **3125**. Each of the 5 positions has 5 choices, giving 5 to the 5 = 3125 words.

## Counterexample

A counterexample to an overbroad version of Prefix tries and compressed radix trees drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Prefix tries and compressed radix trees is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Binary search trees. It provides the foundation for Aho-Corasick multi-pattern automaton and Suffix trees and Ukkonen's online construction.
