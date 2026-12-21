# Counting polygon diagonals

This lesson develops Counting polygon diagonals in geometry. It brings together Counting diagonals, Recovering the side count and All segments and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Counting diagonals

A diagonal joins two nonadjacent vertices of a polygon. From each vertex there are n - 3 diagonals, and each diagonal is counted twice, so the total is n(n - 3)/2.

The formula applies to convex polygons and to simple polygons counted combinatorially. It counts segments, not crossings.

## Recovering the side count

If the number of diagonals is known, solve n(n - 3)/2 = D. The positive integer solution is the number of sides. A quick estimate places n between the square root of 2D and that value plus 3.

Check the solution by substituting it back into the formula. A non-integer solution means the given diagonal count does not belong to a polygon.

## All segments

The total number of segments joining pairs of vertices is n(n - 1)/2. This includes the n sides and all diagonals. Subtracting n sides leaves the diagonal count.

The two formulas are consistent. Use the total-segment formula as a check on the diagonal formula.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (Number of diagonals)

A convex n-gon has n(n − 3)/2 diagonals.

## Derivation

Each vertex joins to n − 1 others, but two are its neighbours, so n − 3 diagonals leave each vertex. Summing over n vertices counts each diagonal twice, hence the division by 2.

## Worked example

How many diagonals has a decagon? **Step 1.** n = 10, so n − 3 = 7. **Step 2.** 10·7/2 = 35. **Step 3.** The number grows quadratically. **Answer.** 35. **Check.** A pentagon gives 5·2/2 = 5, the familiar star shape's five diagonals.

## Definition

From each vertex there are n - 3 diagonals, and each diagonal is counted twice, so the total is n(n - 3)/2.

## Notation

Angles are named with the angle symbol, for example \(\angle ABC\), and angle measures are written \(m\angle ABC\) in degrees. Lengths such as \(AB\) and relations such as \(a^2+b^2=c^2\) follow standard geometric notation.

### Common mistake

A common mistake when working with Counting polygon diagonals is to skip the step "Identify the given information for counting diagonals" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on The interior-angle sum of a polygon and applies them to Counting polygon diagonals.
