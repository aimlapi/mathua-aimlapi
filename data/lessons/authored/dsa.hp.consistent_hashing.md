# Consistent hashing on a hash ring

Mapping keys and servers onto a circular hash ring with virtual nodes moves only O(1/k) keys when a server joins or leaves a distributed cluster. This lesson develops Consistent hashing on a hash ring by fixing the definitions, focusing on the governing equations and checking the result on a worked example before testing a counterexample.

## Consistent hashing on a hash ring: definitions and notation

Mapping keys and servers onto a circular hash ring with virtual nodes moves only O(1/k) keys when a server joins or leaves a distributed cluster. The notation fixes the variables, objects and conditions under discussion so that each claim can be checked against a concrete finite instance. Here $x$ denotes a typical state or variable and $n$ denotes a finite count or parameter.

## Consistent hashing on a hash ring: core result

The central claim for Consistent hashing on a hash ring is checked by unpacking the definitions in the previous section and applying the stated hypotheses one at a time. Mapping keys and servers onto a circular hash ring with virtual nodes moves only O(1/k) keys when a server joins or leaves a distributed cluster. The derivation below records the structural reason this works.

## Consistent hashing on a hash ring: worked patterns

Practice for Consistent hashing on a hash ring varies the size of the state space, the number of steps and the numerical parameters, then asks for the resulting quantity. Work the concrete example first, then change one parameter and check the same reasoning.

## Definition

Consistent hashing on a hash ring: Mapping keys and servers onto a circular hash ring with virtual nodes moves only O(1/k) keys when a server joins or leaves a distributed cluster.

## Theorem

Under the definitions of Consistent hashing on a hash ring, every finite instance satisfies the characterization summarized here: Mapping keys and servers onto a circular hash ring with virtual nodes moves only O(1/k) keys when a server joins or leaves a distributed cluster.

## Derivation

Unpack the definition. The objects, variables and relations described above are fixed by the hypotheses; applying the defining condition to an arbitrary state or finite instance yields the stated conclusion. Each step uses only the conditions named in the statement, so no additional assumption is needed.

## Worked example

In a finite index set of size 66 used for Consistent hashing on a hash ring, how many positive indices up to 66 are divisible by 5?

The answer is **13**. The divisible indices are the multiples of 5 up to 66, and there are 13 such multiples.

## Counterexample

A counterexample to an overbroad version of Consistent hashing on a hash ring drops one of the hypotheses in its definition or uses a state where the condition fails. Checking such an instance shows why the hypothesis is stated in the definition and prevents applying the result outside its scope.

### Common mistake

A common mistake in Consistent hashing on a hash ring is to confuse the formal condition with an informal paraphrase. Write the equations, domains and hypotheses explicitly before computing or concluding.

## Related concepts

This lesson builds on Universal hash families and collision bounds.
