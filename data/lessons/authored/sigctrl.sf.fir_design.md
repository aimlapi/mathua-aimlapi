# Linear-phase FIR digital filters

Symmetric finite-impulse-response taps guarantee BIBO stability and exact linear phase with constant group delay equal to half the filter order. This lesson develops Linear-phase FIR digital filters by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Linear-phase FIR digital filters: definitions and notation

Symmetric finite-impulse-response taps guarantee BIBO stability and exact linear phase with constant group delay equal to half the filter order. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Linear-phase FIR digital filters: core result

The central claim for Linear-phase FIR digital filters is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Symmetric finite-impulse-response taps guarantee BIBO stability and exact linear phase with constant group delay equal to half the filter order. The derivation below records the structural reason this works.

## Linear-phase FIR digital filters: worked patterns

Practice for Linear-phase FIR digital filters varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Linear-phase FIR digital filters: Symmetric finite-impulse-response taps guarantee BIBO stability and exact linear phase with constant group delay equal to half the filter order.

## Theorem

Under the definitions of Linear-phase FIR digital filters, every finite instance satisfies the characterization summarized here: Symmetric finite-impulse-response taps guarantee BIBO stability and exact linear phase with constant group delay equal to half the filter order.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

A finite index band for Linear-phase FIR digital filters runs from minus 13 through 13. How many indices does it contain?

The answer is **27**. There are 13 negative indices, one zero index and 13 positive indices, giving 2 times 13 plus 1 = 27 indices.

## Counterexample

A counterexample to an overbroad version of Linear-phase FIR digital filters drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Linear-phase FIR digital filters is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Finite windowing and spectral leakage and Z-transform and discrete regions of convergence. It provides the foundation for Decimation, interpolation and polyphase resampling.
