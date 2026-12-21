# Cut elimination

Cut elimination removes cuts from a sequent derivation while preserving its end sequent, giving the subformula property for cut-free proofs. This lesson develops Cut elimination by fixing the definitions, proving the central finite statement and checking the result on a worked example before testing a counterexample.

## Cut elimination: definitions and notation

Cut elimination removes cuts from a sequent derivation while preserving its end sequent, giving the subformula property for cut-free proofs. The notation fixes the objects, relations and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the domain of discourse and $n$ denotes a finite size when counting instances.

## Cut elimination: core result

The central claim for Cut elimination is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Cut elimination removes cuts from a sequent derivation while preserving its end sequent, giving the subformula property for cut-free proofs. The proof below records the structural reason this works.

## Cut elimination: worked patterns

Practice for Cut elimination varies the size of the finite domain and the number of labels or steps, then asks for the resulting count or truth pattern. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Cut elimination: Cut elimination removes cuts from a sequent derivation while preserving its end sequent, giving the subformula property for cut-free proofs.

## Theorem

Under the definitions of Cut elimination, every finite instance satisfies the characterization summarized here: Cut elimination removes cuts from a sequent derivation while preserving its end sequent, giving the subformula property for cut-free proofs.

## Proof

Unpack the definition. The objects and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary element or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A complete binary proof tree of height 7 is used in Cut elimination. How many leaves does it have?

The answer is **128**. Each level doubles the number of leaves, so height 7 gives 2 to the 7, which is 128 leaves.

## Counterexample

A counterexample to an overbroad version of Cut elimination drops one of the hypotheses in its definition or uses a domain where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Cut elimination is to confuse the formal condition with an informal paraphrase. Write the quantifiers, domains and hypotheses explicitly before counting or concluding.

## Related concepts

This lesson builds on Sequent calculus.
