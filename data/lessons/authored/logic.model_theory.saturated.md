# Saturated models

A model is saturated when every type over a parameter set smaller than the model is realized inside the model. This lesson develops Saturated models by fixing the definitions, proving the central finite statement and checking the result on a worked example before testing a counterexample.

## Saturated models: definitions and notation

A model is saturated when every type over a parameter set smaller than the model is realized inside the model. The notation fixes the objects, relations and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ ranges over the domain of discourse and $n$ denotes a finite size when counting instances.

## Saturated models: core result

The central claim for Saturated models is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. A model is saturated when every type over a parameter set smaller than the model is realized inside the model. The proof below records the structural reason this works.

## Saturated models: worked patterns

Practice for Saturated models varies the size of the finite domain and the number of labels or steps, then asks for the resulting count or truth pattern. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Saturated models: A model is saturated when every type over a parameter set smaller than the model is realized inside the model.

## Theorem

Under the definitions of Saturated models, every finite instance satisfies the characterization summarized here: A model is saturated when every type over a parameter set smaller than the model is realized inside the model.

## Proof

Unpack the definition. The objects and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary element or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite structure for Saturated models has domain size 4 and codomain size 4. How many functions are there from the domain to the codomain?

The answer is **256**. Each of the 4 inputs chooses one of 4 outputs independently, giving 4 to the power 4, which is 256 functions.

## Counterexample

A counterexample to an overbroad version of Saturated models drops one of the hypotheses in its definition or uses a domain where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Saturated models is to confuse the formal condition with an informal paraphrase. Write the quantifiers, domains and hypotheses explicitly before counting or concluding.

## Related concepts

This lesson builds on Types and type spaces and Compactness theorem.
