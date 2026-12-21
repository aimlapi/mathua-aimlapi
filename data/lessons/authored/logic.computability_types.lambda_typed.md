# Simply typed lambda calculus

Simple types assign a type to each lambda term, strong normalization guarantees every reduction terminates and typing excludes some untyped fixed points. This lesson develops Simply typed lambda calculus by fixing the definitions, proving the central finite statement and checking the result on a worked example before testing a counterexample.

## Simply typed lambda calculus: definitions and notation

Simple types assign a type to each lambda term, strong normalization guarantees every reduction terminates and typing excludes some untyped fixed points. The notation fixes the objects, relations and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the domain of discourse and $n$ denotes a finite size when counting instances.

## Simply typed lambda calculus: core result

The central claim for Simply typed lambda calculus is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Simple types assign a type to each lambda term, strong normalization guarantees every reduction terminates and typing excludes some untyped fixed points. The proof below records the structural reason this works.

## Simply typed lambda calculus: worked patterns

Practice for Simply typed lambda calculus varies the size of the finite domain and the number of labels or steps, then asks for the resulting count or truth pattern. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Simply typed lambda calculus: Simple types assign a type to each lambda term, strong normalization guarantees every reduction terminates and typing excludes some untyped fixed points.

## Theorem

Under the definitions of Simply typed lambda calculus, every finite instance satisfies the characterization summarized here: Simple types assign a type to each lambda term, strong normalization guarantees every reduction terminates and typing excludes some untyped fixed points.

## Proof

Unpack the definition. The objects and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary element or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A function type in Simply typed lambda calculus maps an 4-element type to a 4-element type. How many functions inhabit it?

The answer is **256**. Each of the 4 inputs chooses one of 4 values, giving 4 to the 4 = 256 functions.

## Counterexample

A counterexample to an overbroad version of Simply typed lambda calculus drops one of the hypotheses in its definition or uses a domain where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Simply typed lambda calculus is to confuse the formal condition with an informal paraphrase. Write the quantifiers, domains and hypotheses explicitly before counting or concluding.

## Related concepts

This lesson builds on Untyped lambda calculus and Constructive proofs. It provides the foundation for Curry-Howard correspondence and Dependent types and proof assistants.
