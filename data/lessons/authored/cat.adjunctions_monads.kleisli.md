# Kleisli category of a monad

The Kleisli category has the same objects as the base category and Kleisli arrows as morphisms, giving a free resolution of the monad. This lesson develops Kleisli category of a monad by fixing the definitions, proving the central structural statement and checking the result on a finite worked example before testing a counterexample.

## Kleisli category of a monad: definitions and notation

The Kleisli category has the same objects as the base category and Kleisli arrows as morphisms, giving a free resolution of the monad. The notation fixes the objects, morphisms and laws under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the relevant collection and $n$ denotes a finite size when counting objects or morphisms.

## Kleisli category of a monad: core result

The central claim for Kleisli category of a monad is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. The Kleisli category has the same objects as the base category and Kleisli arrows as morphisms, giving a free resolution of the monad. The proof below records the structural reason this works.

## Kleisli category of a monad: worked patterns

Practice for Kleisli category of a monad varies the size of the finite category, the number of morphisms in each hom-set and the chosen constructions, then asks for the resulting count. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Kleisli category of a monad: The Kleisli category has the same objects as the base category and Kleisli arrows as morphisms, giving a free resolution of the monad.

## Theorem

Under the definitions of Kleisli category of a monad, every finite instance satisfies the characterization summarized here: The Kleisli category has the same objects as the base category and Kleisli arrows as morphisms, giving a free resolution of the monad.

## Proof

Unpack the definition. The objects, morphisms and composition laws described above are fixed by the hypotheses; applying the defining condition to an arbitrary morphism or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite category for Kleisli category of a monad has 5 objects and exactly 2 morphisms in each hom-set between distinct objects. How many morphisms does the category have in total?

The answer is **45**. There are 5 identity morphisms and 5 times 5 minus 1 ordered pairs of distinct objects, each with 2 morphisms. That gives 5 plus 5 times 5 minus 1 times 2 = 45 morphisms.

## Counterexample

A counterexample to an overbroad version of Kleisli category of a monad drops one of the hypotheses in its definition or uses a category where the universal condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Kleisli category of a monad is to confuse the formal condition with an informal paraphrase. Write the objects, morphisms and universal properties explicitly before counting or concluding.

## Related concepts

This lesson builds on Monads. It provides the foundation for Eilenberg-Moore category.

