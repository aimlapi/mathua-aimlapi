# Suffix trees and Ukkonen's online construction

Compacting all suffixes into an explicit tree with suffix links builds a linear-space index answering longest repeated and common substring queries in O(n). This lesson develops Suffix trees and Ukkonen's online construction by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Suffix trees and Ukkonen's online construction: definitions and notation

Compacting all suffixes into an explicit tree with suffix links builds a linear-space index answering longest repeated and common substring queries in O(n). The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Suffix trees and Ukkonen's online construction: core result

The central claim for Suffix trees and Ukkonen's online construction is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Compacting all suffixes into an explicit tree with suffix links builds a linear-space index answering longest repeated and common substring queries in O(n). The derivation below records the structural reason this works.

## Suffix trees and Ukkonen's online construction: worked patterns

Practice for Suffix trees and Ukkonen's online construction varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Suffix trees and Ukkonen's online construction: Compacting all suffixes into an explicit tree with suffix links builds a linear-space index answering longest repeated and common substring queries in O(n).

## Theorem

Under the definitions of Suffix trees and Ukkonen's online construction, every finite instance satisfies the characterization summarized here: Compacting all suffixes into an explicit tree with suffix links builds a linear-space index answering longest repeated and common substring queries in O(n).

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite index band for Suffix trees and Ukkonen's online construction runs from minus 13 through 13. How many indices does it contain?

The answer is **27**. There are 13 negative indices, one zero index and 13 positive indices, giving 2 times 13 plus 1 = 27 indices.

## Counterexample

A counterexample to an overbroad version of Suffix trees and Ukkonen's online construction drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Suffix trees and Ukkonen's online construction is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Prefix tries and compressed radix trees and LCP arrays and Kasai's linear-time algorithm. It provides the foundation for Suffix automaton and endpos equivalence classes.
