# Curry-Howard correspondence

The Curry-Howard correspondence identifies propositions with types and proofs with programs, turning proof normalization into computation. This lesson develops Curry-Howard correspondence by fixing the definitions, proving the central finite statement and checking the result on a worked example before testing a counterexample.

## Curry-Howard correspondence: definitions and notation

The Curry-Howard correspondence identifies propositions with types and proofs with programs, turning proof normalization into computation. The notation fixes the objects, relations and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the domain of discourse and $n$ denotes a finite size when counting instances.

## Curry-Howard correspondence: core result

The central claim for Curry-Howard correspondence is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. The Curry-Howard correspondence identifies propositions with types and proofs with programs, turning proof normalization into computation. The proof below records the structural reason this works.

## Curry-Howard correspondence: worked patterns

Practice for Curry-Howard correspondence varies the size of the finite domain and the number of labels or steps, then asks for the resulting count or truth pattern. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Curry-Howard correspondence: The Curry-Howard correspondence identifies propositions with types and proofs with programs, turning proof normalization into computation.

## Theorem

Under the definitions of Curry-Howard correspondence, every finite instance satisfies the characterization summarized here: The Curry-Howard correspondence identifies propositions with types and proofs with programs, turning proof normalization into computation.

## Proof

Unpack the definition. The objects and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary element or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A binary proof tree for Curry-Howard correspondence has 12 leaves. How many nodes does it have in total?

The answer is **23**. A full binary tree with 12 leaves has 12 minus 1 internal nodes, so 2 times 12 minus 1 = 23 nodes.

## Counterexample

A counterexample to an overbroad version of Curry-Howard correspondence drops one of the hypotheses in its definition or uses a domain where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Curry-Howard correspondence is to confuse the formal condition with an informal paraphrase. Write the quantifiers, domains and hypotheses explicitly before counting or concluding.

## Related concepts

This lesson builds on Simply typed lambda calculus and Constructive proofs. It provides the foundation for Dependent types and proof assistants.
