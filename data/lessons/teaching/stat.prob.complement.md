This lesson develops Complement of an event in statistics. It brings together The complement of an event, Worked example and Derivation and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## The complement of an event

The complement of an event $A$ is the set of outcomes in the sample space that are not in $A$, written $A^c$. Because an experiment must produce some outcome, $A$ and $A^c$ are disjoint and together fill the sample space. That makes the complement the natural tool for questions phrased as "at least one" or "not". Computing the probability directly can mean adding many disjoint cases, while the complement is often a single product or a single known number. The two probabilities always add to exactly one, so knowing either gives the other.

## Worked example

Four independent rolls of a fair die: what is the probability of at least one six?

The direct route splits into one six, two sixes, three sixes and four sixes, and those cases are disjoint, so their probabilities add. The complement is simpler. "No six" has probability $(5/6)^4 = 625/1296$ on all four rolls, so

$$P(\text{at least one six}) = 1 - \frac{625}{1296} = \frac{671}{1296} \approx 0.518.$$

The complement rule turns a union of four cases into one product. That is the usual reason to reach for it: "at least one" is awkward directly and easy through its negation.

## Derivation

For any event $A$, the event and its complement are disjoint and together fill the sample space:

$$A \cap A^c = \varnothing, \qquad A \cup A^c = S.$$

Additivity on disjoint events and normalisation give

$$P(A) + P(A^c) = P(A \cup A^c) = P(S) = 1,$$

so $P(A^c) = 1 - P(A)$. The identity holds for every event, and it is exact, not an approximation. It also explains why probabilities of complementary events must sum to one: if a forecast says a $70\%$ chance of rain, the implied chance of no rain is $30\%$, and the two statements carry the same information.

## Practice

1. A fair coin is tossed five times. Find the probability of at least one head.
2. A weather model gives a 0.35 probability of snow tomorrow. What is the probability that it does not snow?

Answers: (1) $1 - (1/2)^5 = 31/32$. (2) $1 - 0.35 = 0.65$.

## Definition

The complement of an event $A$ is the set of outcomes in the sample space that are not in $A$, written $A^c$.

### Common mistake

A common mistake when working with Complement of an event is to skip the step "List the outcomes outside A as A^c" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on Basic probability: P(event) = favourable / total and provides the foundation for Compound events: and / or.
