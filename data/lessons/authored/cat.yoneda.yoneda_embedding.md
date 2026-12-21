# Yoneda embedding

The Yoneda embedding sends an object to its representable presheaf and a morphism to the induced natural transformation. This lesson develops Yoneda embedding by fixing the definitions, proving the central structural statement and checking the result on a finite worked example before testing a counterexample.

## Yoneda embedding: definitions and notation

The Yoneda embedding sends an object to its representable presheaf and a morphism to the induced natural transformation. The notation fixes the objects, morphisms and laws under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the relevant collection and $n$ denotes a finite size when counting objects or morphisms.

## Yoneda embedding: core result

The central claim for Yoneda embedding is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. The Yoneda embedding sends an object to its representable presheaf and a morphism to the induced natural transformation. The proof below records the structural reason this works.

## Yoneda embedding: worked patterns

Practice for Yoneda embedding varies the size of the finite category, the number of morphisms in each hom-set and the chosen constructions, then asks for the resulting count. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Yoneda embedding: The Yoneda embedding sends an object to its representable presheaf and a morphism to the induced natural transformation.

## Theorem

Under the definitions of Yoneda embedding, every finite instance satisfies the characterization summarized here: The Yoneda embedding sends an object to its representable presheaf and a morphism to the induced natural transformation.

## Proof

Unpack the definition. The objects, morphisms and composition laws described above are fixed by the hypotheses; applying the defining condition to an arbitrary morphism or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A functor category for Yoneda embedding has as objects functors from the discrete category on 3 objects to a discrete category with 3 objects. How many objects does the functor category have?

The answer is **27**. Each of the 3 source objects chooses one of the 3 target objects, and there are no morphism constraints. The functor category therefore has 3 to the 3 = 27 objects.

## Counterexample

A counterexample to an overbroad version of Yoneda embedding drops one of the hypotheses in its definition or uses a category where the universal condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Yoneda embedding is to confuse the formal condition with an informal paraphrase. Write the objects, morphisms and universal properties explicitly before counting or concluding.

## Related concepts

This lesson builds on Yoneda lemma and Functor categories. It provides the foundation for Fully faithful Yoneda embedding, Cayley embedding via Yoneda and Dedekind-MacNeille completion via Yoneda.

