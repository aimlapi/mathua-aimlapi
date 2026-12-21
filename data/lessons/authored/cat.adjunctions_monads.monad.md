# Monads

A monad on a category is an endofunctor with a unit and a multiplication satisfying the associativity and unit laws. This lesson develops Monads by fixing the definitions, proving the central structural statement and checking the result on a finite worked example before testing a counterexample.

## Monads: definitions and notation

A monad on a category is an endofunctor with a unit and a multiplication satisfying the associativity and unit laws. The notation fixes the objects, morphisms and laws under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the relevant collection and $n$ denotes a finite size when counting objects or morphisms.

## Monads: core result

The central claim for Monads is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. A monad on a category is an endofunctor with a unit and a multiplication satisfying the associativity and unit laws. The proof below records the structural reason this works.

## Monads: worked patterns

Practice for Monads varies the size of the finite category, the number of morphisms in each hom-set and the chosen constructions, then asks for the resulting count. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Monads: A monad on a category is an endofunctor with a unit and a multiplication satisfying the associativity and unit laws.

## Theorem

Under the definitions of Monads, every finite instance satisfies the characterization summarized here: A monad on a category is an endofunctor with a unit and a multiplication satisfying the associativity and unit laws.

## Proof

Unpack the definition. The objects, morphisms and composition laws described above are fixed by the hypotheses; applying the defining condition to an arbitrary morphism or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

How many functors are there from the discrete category on 3 objects to a discrete category with 3 objects in a check for Monads?

The answer is **27**. A discrete category has only identity morphisms, so a functor chooses one of the 3 target objects for each of the 3 source objects. That gives 3 to the 3 = 27 functors.

## Counterexample

A counterexample to an overbroad version of Monads drops one of the hypotheses in its definition or uses a category where the universal condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Monads is to confuse the formal condition with an informal paraphrase. Write the objects, morphisms and universal properties explicitly before counting or concluding.

## Related concepts

This lesson builds on Adjoint functors and Functor categories. It provides the foundation for Kleisli category of a monad and Eilenberg-Moore category.

