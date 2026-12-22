# Wave 25 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| actuarial_math | 50 | `actuarial` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `act.surv.future_lifetime` | Future lifetime random variable and survival probabilities | `act.survival` | `prob.rel.survival`, `prob.cond.definition` |
| `act.surv.force_mortality` | Force of mortality and hazard integration | `act.survival` | `act.surv.future_lifetime`, `prob.rel.hazard` |
| `act.surv.curtate_lifetime` | Curtate future lifetime and life expectancy | `act.survival` | `act.surv.future_lifetime` |
| `act.surv.life_tables` | Life tables and radix survivorship counts | `act.survival` | `act.surv.curtate_lifetime` |
| `act.surv.fractional_udd` | Uniform distribution of deaths fractional-age assumption | `act.survival` | `act.surv.life_tables` |
| `act.surv.constant_force` | Constant force and Balducci fractional-age assumptions | `act.survival` | `act.surv.fractional_udd`, `act.surv.force_mortality` |
| `act.surv.gompertz_makeham` | Gompertz and Makeham mortality laws | `act.survival` | `act.surv.force_mortality` |
| `act.surv.select_ultimate` | Select-and-ultimate mortality tables | `act.survival` | `act.surv.life_tables` |
| `act.surv.central_death_rate` | Central death rate and exposure estimation | `act.survival` | `act.surv.life_tables`, `stat.data.mean` |
| `act.surv.de_moivre_weibull` | De Moivre and Weibull survival models | `act.survival` | `act.surv.gompertz_makeham`, `prob.rel.weibull` |
| `act.lc.whole_life_ins` | Whole-life insurance present value | `act.life_contingencies` | `act.surv.force_mortality`, `finmath.fi.pv_cashflows` |
| `act.lc.term_endowment` | Term, pure endowment and endowment insurances | `act.life_contingencies` | `act.lc.whole_life_ins` |
| `act.lc.ins_variance` | Variance of insurance present value and rule of moments | `act.life_contingencies` | `act.lc.term_endowment`, `stat.adv.variance` |
| `act.lc.life_annuities_due` | Life annuities-due and annuities-immediate | `act.life_contingencies` | `act.lc.whole_life_ins` |
| `act.lc.annuity_insurance_rel` | Annuity-insurance identity and continuous annuities | `act.life_contingencies` | `act.lc.life_annuities_due` |
| `act.lc.mthly_payments` | Monthly and m-thly payable annuities and Woolhouse | `act.life_contingencies` | `act.lc.annuity_insurance_rel`, `act.surv.fractional_udd` |
| `act.lc.varying_benefits` | Increasing and decreasing insurances and annuities | `act.life_contingencies` | `act.lc.life_annuities_due` |
| `act.lc.joint_life` | Joint-life and last-survivor statuses | `act.life_contingencies` | `act.lc.whole_life_ins`, `prob.cond.multiplication` |
| `act.lc.reversionary_contingent` | Reversionary annuities and contingent insurances | `act.life_contingencies` | `act.lc.joint_life` |
| `act.lc.multiple_decrement` | Multiple-decrement models and associated single decrements | `act.life_contingencies` | `act.surv.force_mortality`, `act.lc.term_endowment` |
| `act.pr.equivalence_principle` | Equivalence principle and net level premiums | `act.premiums_reserves` | `act.lc.annuity_insurance_rel` |
| `act.pr.loss_at_issue` | Future loss-at-issue random variable | `act.premiums_reserves` | `act.pr.equivalence_principle`, `act.lc.ins_variance` |
| `act.pr.gross_premiums` | Gross premiums, expenses and profit loading | `act.premiums_reserves` | `act.pr.loss_at_issue` |
| `act.pr.prospective_reserves` | Prospective policy values and net premium reserves | `act.premiums_reserves` | `act.pr.loss_at_issue` |
| `act.pr.retrospective_reserves` | Retrospective reserves and equivalence equality | `act.premiums_reserves` | `act.pr.prospective_reserves` |
| `act.pr.recursion_reserves` | Recursive reserve relations and net amount at risk | `act.premiums_reserves` | `act.pr.prospective_reserves` |
| `act.pr.thiele_de` | Thiele's differential equation for continuous reserves | `act.premiums_reserves` | `act.pr.recursion_reserves`, `ode.first_order.linear` |
| `act.pr.hattendorff` | Hattendorff's theorem and annual loss orthogonality | `act.premiums_reserves` | `act.pr.recursion_reserves`, `stat.adv.covariance` |
| `act.pr.markov_multistate` | Markov multi-state insurance models | `act.premiums_reserves` | `act.pr.thiele_de`, `prob.process.markov_chain` |
| `act.pr.profit_testing` | Cash-flow profit testing and asset shares | `act.premiums_reserves` | `act.pr.gross_premiums`, `act.pr.recursion_reserves` |
| `act.loss.frequency_severity` | Claim frequency and severity distributions | `act.loss_models` | `prob.dist.binomial`, `prob.dist.poisson_process` |
| `act.loss.individual_risk` | Individual risk model for fixed portfolios | `act.loss_models` | `act.loss.frequency_severity`, `stat.adv.variance` |
| `act.loss.collective_risk` | Collective risk model and compound distributions | `act.loss_models` | `act.loss.frequency_severity`, `prob.expect.total` |
| `act.loss.compound_poisson` | Compound Poisson additivity and thinning | `act.loss_models` | `act.loss.collective_risk` |
| `act.loss.compound_negbin` | Poisson-gamma mixing and compound negative binomial | `act.loss_models` | `act.loss.compound_poisson` |
| `act.loss.panjer_recursion` | Ab0 class and Panjer recursion for aggregate claims | `act.loss_models` | `act.loss.compound_negbin` |
| `act.loss.deductibles` | Ordinary and franchise deductibles and loss elimination | `act.loss_models` | `act.loss.frequency_severity` |
| `act.loss.policy_limits` | Policy limits, coinsurance and limited expected value | `act.loss_models` | `act.loss.deductibles` |
| `act.loss.reinsurance_xl` | Quota-share and excess-of-loss reinsurance | `act.loss_models` | `act.loss.policy_limits`, `act.loss.compound_poisson` |
| `act.loss.stop_loss` | Aggregate stop-loss reinsurance and heavy tails | `act.loss_models` | `act.loss.reinsurance_xl`, `act.loss.panjer_recursion` |
| `act.cr.limited_fluctuation` | Limited fluctuation classical credibility | `act.credibility_ruin` | `act.loss.collective_risk`, `prob.chf.clt` |
| `act.cr.bayesian_credibility` | Exact Bayesian credibility and conjugate priors | `act.credibility_ruin` | `act.cr.limited_fluctuation`, `prob.bayes.prior` |
| `act.cr.buhlmann` | Buhlmann linear empirical Bayes credibility | `act.credibility_ruin` | `act.cr.bayesian_credibility`, `stat.adv.variance` |
| `act.cr.buhlmann_straub` | Buhlmann-Straub exposure-weighted credibility | `act.credibility_ruin` | `act.cr.buhlmann` |
| `act.cr.cramer_lundberg` | Cramer-Lundberg classical surplus process | `act.credibility_ruin` | `act.loss.compound_poisson`, `prob.process.renewal` |
| `act.cr.adjustment_coeff` | Net profit condition and Lundberg adjustment coefficient | `act.credibility_ruin` | `act.cr.cramer_lundberg` |
| `act.cr.lundberg_ruin` | Lundberg inequality and exact exponential ruin | `act.credibility_ruin` | `act.cr.adjustment_coeff` |
| `act.cr.var` | Value-at-Risk quantile capital measure | `act.credibility_ruin` | `act.loss.collective_risk` |
| `act.cr.tvar_es` | Tail Value-at-Risk and expected shortfall | `act.credibility_ruin` | `act.cr.var` |
| `act.cr.coherent_risk` | Artzner axioms and coherent risk measures | `act.credibility_ruin` | `act.cr.tvar_es` |
