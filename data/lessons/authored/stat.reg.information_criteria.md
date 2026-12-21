# Information criteria for model selection

Information criteria compare models by balancing fit against complexity.

This lesson develops Information criteria for model selection in statistics. It brings together Compute AIC, Compute BIC and Compare two models and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Compute AIC

AIC is twice the negative log-likelihood plus twice the number of parameters. A smaller AIC is better. The penalty discourages an unnecessarily large model.

## Compute BIC

BIC uses the same fit term but a penalty of log n times the number of parameters. It penalises complexity more strongly for large samples. The model with the smaller BIC is preferred.

## Compare two models

Compare the criteria on the same data and the same response. A difference of a few points is weak evidence. The comparison is relative, not an absolute goodness-of-fit test.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

Two models are fitted to the same response with $n = 100$ observations, so $\ln n = 4.605$.

Model A uses 2 parameters and has $-2\log L = 120$. Model B uses 4 parameters and has $-2\log L = 112$.

For model A, $AIC = 120 + 2(2) = 124$ and $BIC = 120 + 2(4.605) = 129.21$.

For model B, $AIC = 112 + 2(4) = 120$ and $BIC = 112 + 4(4.605) = 130.42$.

AIC prefers model B, because the gain of 8 in fit outweighs the penalty of 4. BIC prefers model A, because the larger penalty of 9.21 per parameter outweighs the same gain. The two criteria disagree here, and that is the normal reason to report which one was used.

## Derivation

Both criteria estimate the expected discrepancy between the fitted model and the truth, and both start from the maximised log-likelihood. The in-sample log-likelihood is optimistic, because the same data chose the parameters. A second-order expansion shows that the optimism is approximately the number of parameters, so

$$AIC = -2\log L + 2k$$

corrects the bias and targets predictive performance. It is not consistent: as $n$ grows it still prefers the larger of two models with positive probability.

BIC comes from a different question. Approximating the posterior probability of each model by Laplace's method gives a penalty of $\tfrac{1}{2}\log n$ per parameter on the log-likelihood scale, hence

$$BIC = -2\log L + k\ln n.$$

With a penalty that grows with the sample, BIC is consistent for choosing the true model when it is among the candidates. AIC tends to do better at prediction when no candidate is exactly true.

Both are relative: constants that are common to the compared models cancel, and the response and the observations must be identical. Comparing AIC across different transformations of $y$ is meaningless unless the likelihood is adjusted for the Jacobian.

## Definition

AIC is twice the negative log-likelihood plus twice the number of parameters.

### Common mistake

A common mistake when working with Information criteria for model selection is to skip the step "State the governing relation for information criteria for model selection" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on Multiple regression and The coefficient of determination and applies them to Information criteria for model selection.
