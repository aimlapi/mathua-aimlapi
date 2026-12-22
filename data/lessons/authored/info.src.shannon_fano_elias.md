# Shannon-Fano-Elias and arithmetic coding

Arithmetic coding maps an entire message sequence into a subinterval of the unit interval using cumulative probabilities, eliminating per-symbol rounding loss. This lesson develops Shannon-Fano-Elias and arithmetic coding by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Shannon-Fano-Elias and arithmetic coding: definitions and notation

Arithmetic coding maps an entire message sequence into a subinterval of the unit interval using cumulative probabilities, eliminating per-symbol rounding loss. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Shannon-Fano-Elias and arithmetic coding: core result

The central claim for Shannon-Fano-Elias and arithmetic coding is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Arithmetic coding maps an entire message sequence into a subinterval of the unit interval using cumulative probabilities, eliminating per-symbol rounding loss. The derivation below records the structural reason this works.

## Shannon-Fano-Elias and arithmetic coding: worked patterns

Practice for Shannon-Fano-Elias and arithmetic coding varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Shannon-Fano-Elias and arithmetic coding: Arithmetic coding maps an entire message sequence into a subinterval of the unit interval using cumulative probabilities, eliminating per-symbol rounding loss.

## Theorem

Under the definitions of Shannon-Fano-Elias and arithmetic coding, every finite instance satisfies the characterization summarized here: Arithmetic coding maps an entire message sequence into a subinterval of the unit interval using cumulative probabilities, eliminating per-symbol rounding loss.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite encoding for Shannon-Fano-Elias and arithmetic coding uses words of length 5 over an alphabet of 5 symbols. How many words are possible?

The answer is **3125**. Each of the 5 positions has 5 choices, giving 5 to the 5 = 3125 words.

## Counterexample

A counterexample to an overbroad version of Shannon-Fano-Elias and arithmetic coding drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Shannon-Fano-Elias and arithmetic coding is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Shannon's noiseless source coding theorem. It provides the foundation for Dictionary parsing and Lempel-Ziv compression.
