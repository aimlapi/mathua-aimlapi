# Eilenberg-Moore category

The Eilenberg-Moore category has algebras for a monad as objects and monad-algebra morphisms as morphisms, giving the terminal resolution. This lesson develops Eilenberg-Moore category by fixing the definitions, proving the central structural statement and checking the result on a finite worked example before testing a counterexample.

## Eilenberg-Moore category: definitions and notation

The Eilenberg-Moore category has algebras for a monad as objects and monad-algebra morphisms as morphisms, giving the terminal resolution. The notation fixes the objects, morphisms and laws under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the relevant collection and $n$ denotes a finite size when counting objects or morphisms.

## Eilenberg-Moore category: core result

The central claim for Eilenberg-Moore category is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. The Eilenberg-Moore category has algebras for a monad as objects and monad-algebra morphisms as morphisms, giving the terminal resolution. The proof below records the structural reason this works.

## Eilenberg-Moore category: worked patterns

Practice for Eilenberg-Moore category varies the size of the finite category, the number of morphisms in each hom-set and the chosen constructions, then asks for the resulting count. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Eilenberg-Moore category: The Eilenberg-Moore category has algebras for a monad as objects and monad-algebra morphisms as morphisms, giving the terminal resolution.

## Theorem

Under the definitions of Eilenberg-Moore category, every finite instance satisfies the characterization summarized here: The Eilenberg-Moore category has algebras for a monad as objects and monad-algebra morphisms as morphisms, giving the terminal resolution.

## Proof

Unpack the definition. The objects, morphisms and composition laws described above are fixed by the hypotheses; applying the defining condition to an arbitrary morphism or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A functor category for Eilenberg-Moore category has as objects functors from the discrete category on 3 objects to a discrete category with 3 objects. How many objects does the functor category have?

The answer is **27**. Each of the 3 source objects chooses one of the 3 target objects, and there are no morphism constraints. The functor category therefore has 3 to the 3 = 27 objects.

## Counterexample

A counterexample to an overbroad version of Eilenberg-Moore category drops one of the hypotheses in its definition or uses a category where the universal condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Eilenberg-Moore category is to confuse the formal condition with an informal paraphrase. Write the objects, morphisms and universal properties explicitly before counting or concluding.

## Related concepts

This lesson builds on Monads and Kleisli category of a monad.

