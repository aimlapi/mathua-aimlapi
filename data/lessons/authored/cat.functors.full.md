# Full functors

A functor is full when every morphism between its images of two objects comes from a morphism between the source objects. This lesson develops Full functors by fixing the definitions, proving the central structural statement and checking the result on a finite worked example before testing a counterexample.

## Full functors: definitions and notation

A functor is full when every morphism between its images of two objects comes from a morphism between the source objects. The notation fixes the objects, morphisms and laws under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the relevant collection and $n$ denotes a finite size when counting objects or morphisms.

## Full functors: core result

The central claim for Full functors is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. A functor is full when every morphism between its images of two objects comes from a morphism between the source objects. The proof below records the structural reason this works.

## Full functors: worked patterns

Practice for Full functors varies the size of the finite category, the number of morphisms in each hom-set and the chosen constructions, then asks for the resulting count. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Full functors: A functor is full when every morphism between its images of two objects comes from a morphism between the source objects.

## Theorem

Under the definitions of Full functors, every finite instance satisfies the characterization summarized here: A functor is full when every morphism between its images of two objects comes from a morphism between the source objects.

## Proof

Unpack the definition. The objects, morphisms and composition laws described above are fixed by the hypotheses; applying the defining condition to an arbitrary morphism or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

In the category of finite sets, how many epimorphisms go from an 4-element set to a 3-element set in a check for Full functors?

The answer is **36**. An epimorphism in the category of sets is a surjection. Counting all functions and subtracting those that miss one or more of the 3 target elements gives 36 surjections.

## Counterexample

A counterexample to an overbroad version of Full functors drops one of the hypotheses in its definition or uses a category where the universal condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Full functors is to confuse the formal condition with an informal paraphrase. Write the objects, morphisms and universal properties explicitly before counting or concluding.

## Related concepts

This lesson builds on Covariant functors. It provides the foundation for Equivalence of categories and Fully faithful Yoneda embedding.

