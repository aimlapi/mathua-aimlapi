# Wave 21 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| game_theory | 50 | `games` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `games.nf.strategic_form` | Normal-form games and payoff matrices | `games.normal_form` | `optim.zero_sum_game`, `prob.expect.total` |
| `games.nf.strict_dominance` | Strict dominance and dominant-strategy equilibria | `games.normal_form` | `games.nf.strategic_form` |
| `games.nf.weak_dominance` | Weak dominance and iterated elimination | `games.normal_form` | `games.nf.strict_dominance` |
| `games.nf.best_response` | Best-response correspondences | `games.normal_form` | `games.nf.strategic_form` |
| `games.nf.pure_nash` | Pure-strategy Nash equilibrium | `games.normal_form` | `games.nf.best_response` |
| `games.nf.mixed_strategies` | Mixed strategies and expected payoffs | `games.normal_form` | `games.nf.pure_nash`, `prob.expect.total` |
| `games.nf.indifference_support` | Indifference principle and support enumeration | `games.normal_form` | `games.nf.mixed_strategies` |
| `games.nf.nash_existence` | Nash's existence theorem for finite games | `games.normal_form` | `games.nf.indifference_support` |
| `games.nf.correlated_equilibrium` | Correlated equilibrium and linear constraints | `games.normal_form` | `games.nf.nash_existence`, `optim.lp_standard_form` |
| `games.nf.potential_congestion` | Potential games and congestion equilibria | `games.normal_form` | `games.nf.pure_nash` |
| `games.ef.game_trees` | Extensive-form games and information sets | `games.extensive_form` | `games.nf.strategic_form`, `discrete.graphs.trees` |
| `games.ef.backward_induction` | Backward induction in perfect-information games | `games.extensive_form` | `games.ef.game_trees` |
| `games.ef.subgame_perfect` | Subgame-perfect Nash equilibrium | `games.extensive_form` | `games.ef.backward_induction`, `games.nf.pure_nash` |
| `games.ef.credible_threats` | Commitment, credible threats and Stackelberg leadership | `games.extensive_form` | `games.ef.subgame_perfect` |
| `games.ef.finitely_repeated` | Finitely repeated games and unraveling | `games.extensive_form` | `games.ef.subgame_perfect` |
| `games.ef.infinitely_repeated` | Infinitely repeated games and discounted payoffs | `games.extensive_form` | `games.ef.finitely_repeated` |
| `games.ef.grim_trigger` | Trigger strategies and patience thresholds | `games.extensive_form` | `games.ef.infinitely_repeated` |
| `games.ef.folk_theorem` | Folk theorem for repeated games | `games.extensive_form` | `games.ef.grim_trigger` |
| `games.ef.rubinstein_bargaining` | Alternating-offer Rubinstein bargaining | `games.extensive_form` | `games.ef.infinitely_repeated` |
| `games.ef.behavioral_kuhn` | Perfect recall and Kuhn's equivalence theorem | `games.extensive_form` | `games.ef.game_trees`, `games.nf.mixed_strategies` |
| `games.inc.bayesian_games` | Bayesian games and private types | `games.incomplete_info` | `games.nf.mixed_strategies`, `prob.bayes.prior` |
| `games.inc.bayes_nash` | Bayesian Nash equilibrium | `games.incomplete_info` | `games.inc.bayesian_games` |
| `games.inc.signaling_games` | Signaling games and Spence education | `games.incomplete_info` | `games.inc.bayes_nash`, `games.ef.game_trees` |
| `games.inc.perfect_bayesian` | Perfect Bayesian equilibrium and belief updating | `games.incomplete_info` | `games.inc.signaling_games`, `games.ef.subgame_perfect` |
| `games.inc.separating_pooling` | Separating, pooling and hybrid signaling equilibria | `games.incomplete_info` | `games.inc.perfect_bayesian` |
| `games.inc.cheap_talk` | Cheap talk and Crawford-Sobel partitions | `games.incomplete_info` | `games.inc.perfect_bayesian` |
| `games.inc.screening_selection` | Screening menus and adverse selection | `games.incomplete_info` | `games.inc.bayes_nash` |
| `games.inc.moral_hazard` | Moral hazard and hidden-action contracts | `games.incomplete_info` | `games.inc.screening_selection` |
| `games.inc.global_games` | Global games and equilibrium selection | `games.incomplete_info` | `games.inc.bayes_nash` |
| `games.inc.reputation_incomplete` | Reputation building under incomplete information | `games.incomplete_info` | `games.inc.perfect_bayesian`, `games.ef.finitely_repeated` |
| `games.coop.tu_games` | Transferable-utility coalitional games | `games.cooperative` | `games.nf.strategic_form`, `discrete.sets.powerset` |
| `games.coop.core_imputations` | Imputations and the core of a coalitional game | `games.cooperative` | `games.coop.tu_games` |
| `games.coop.bondareva_shapley` | Balanced collections and the Bondareva-Shapley theorem | `games.cooperative` | `games.coop.core_imputations`, `optim.strong_duality` |
| `games.coop.shapley_value` | Shapley value and marginal contributions | `games.cooperative` | `games.coop.tu_games`, `discrete.combinatorics.factorial` |
| `games.coop.banzhaf_index` | Weighted voting games and Banzhaf power index | `games.cooperative` | `games.coop.shapley_value` |
| `games.coop.nucleolus` | Excess vectors and the nucleolus | `games.cooperative` | `games.coop.core_imputations` |
| `games.coop.convex_games` | Supermodular convex cooperative games | `games.cooperative` | `games.coop.shapley_value`, `games.coop.core_imputations` |
| `games.coop.stable_matching` | Two-sided matching and Gale-Shapley deferred acceptance | `games.cooperative` | `games.coop.core_imputations`, `graph.stable_matching` |
| `games.coop.top_trading_cycles` | House allocation and top trading cycles | `games.cooperative` | `games.coop.stable_matching` |
| `games.coop.coalition_formation` | Hedonic games and coalition structure stability | `games.cooperative` | `games.coop.tu_games` |
| `games.mech.social_choice` | Social choice rules and Condorcet paradox | `games.mechanisms_auctions` | `games.nf.strategic_form` |
| `games.mech.arrow_impossibility` | Arrow's impossibility theorem | `games.mechanisms_auctions` | `games.mech.social_choice` |
| `games.mech.gibbard_satterthwaite` | Strategy-proofness and Gibbard-Satterthwaite | `games.mechanisms_auctions` | `games.mech.arrow_impossibility` |
| `games.mech.revelation_principle` | Direct mechanisms and the revelation principle | `games.mechanisms_auctions` | `games.inc.bayes_nash`, `games.mech.gibbard_satterthwaite` |
| `games.mech.vickrey_second_price` | Second-price Vickrey and ascending English auctions | `games.mechanisms_auctions` | `games.mech.revelation_principle` |
| `games.mech.first_price_dutch` | First-price sealed-bid and Dutch auctions | `games.mechanisms_auctions` | `games.mech.vickrey_second_price` |
| `games.mech.revenue_equivalence` | Revenue equivalence theorem | `games.mechanisms_auctions` | `games.mech.first_price_dutch` |
| `games.mech.myerson_optimal` | Virtual valuations and Myerson optimal auctions | `games.mechanisms_auctions` | `games.mech.revenue_equivalence` |
| `games.mech.vcg_mechanisms` | Vickrey-Clarke-Groves mechanisms | `games.mechanisms_auctions` | `games.mech.vickrey_second_price`, `games.coop.tu_games` |
| `games.mech.budget_balance_ms` | Myerson-Satterthwaite bilateral trade impossibility | `games.mechanisms_auctions` | `games.mech.myerson_optimal`, `games.mech.vcg_mechanisms` |
