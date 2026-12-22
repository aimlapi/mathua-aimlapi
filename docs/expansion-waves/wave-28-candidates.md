# Wave 28 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| operations_research | 50 | `or` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `or.net.min_cost_flow` | Minimum-cost network flow and total unimodularity | `or.network_flows` | `graph.max_flow`, `optim.lp_standard_form` |
| `or.net.network_simplex` | Spanning-tree bases and network simplex | `or.network_flows` | `or.net.min_cost_flow`, `optim.simplex_pivot` |
| `or.net.transportation_assign` | Transportation and assignment problems | `or.network_flows` | `or.net.min_cost_flow`, `optim.transportation` |
| `or.net.multicommodity` | Multi-commodity flow and LP relaxations | `or.network_flows` | `or.net.min_cost_flow`, `optim.column_generation` |
| `or.net.cpm_scheduling` | Critical path method and activity slack | `or.network_flows` | `graph.dag_paths` |
| `or.net.pert_uncertainty` | PERT stochastic project scheduling | `or.network_flows` | `or.net.cpm_scheduling`, `stat.adv.variance` |
| `or.net.time_cost_crashing` | Project crashing and time-cost tradeoffs | `or.network_flows` | `or.net.cpm_scheduling`, `optim.lp_standard_form` |
| `or.net.facility_location` | Uncapacitated and capacitated facility location | `or.network_flows` | `optim.facility_location`, `or.net.transportation_assign` |
| `or.net.tsp_vrp` | Traveling salesman and vehicle routing formulations | `or.network_flows` | `optim.tsp_relaxation`, `or.net.facility_location` |
| `or.net.steiner_network_design` | Fixed-charge network design and cut inequalities | `or.network_flows` | `or.net.multicommodity`, `optim.cutting_plane` |
| `or.inv.eoq` | Economic order quantity and square-root law | `or.inventory_supply` | `calc.deriv.optimization` |
| `or.inv.eoq_discounts` | Production lot size and quantity discounts | `or.inventory_supply` | `or.inv.eoq` |
| `or.inv.wagner_whitin` | Dynamic lot sizing and Wagner-Whitin property | `or.inventory_supply` | `or.inv.eoq`, `discrete.algorithms.dynamic_programming` |
| `or.inv.newsvendor` | Single-period newsvendor model and critical fractile | `or.inventory_supply` | `prob.expect.total`, `calc.deriv.optimization` |
| `or.inv.base_stock` | Periodic-review base-stock policies | `or.inventory_supply` | `or.inv.newsvendor` |
| `or.inv.s_s_policy` | Fixed ordering costs and (s, S) inventory policies | `or.inventory_supply` | `or.inv.base_stock`, `or.inv.wagner_whitin` |
| `or.inv.qr_safety_stock` | Continuous-review (Q, R) policies and safety stock | `or.inventory_supply` | `or.inv.eoq`, `or.inv.newsvendor` |
| `or.inv.risk_pooling` | Inventory risk pooling and square-root consolidation | `or.inventory_supply` | `or.inv.qr_safety_stock`, `stat.adv.variance` |
| `or.inv.multi_echelon` | Multi-echelon serial supply chains and Clark-Scarf | `or.inventory_supply` | `or.inv.base_stock` |
| `or.inv.bullwhip` | Information distortion and the bullwhip effect | `or.inventory_supply` | `or.inv.multi_echelon` |
| `or.q.kendall_little` | Kendall notation and Little's law | `or.queueing` | `prob.process.queue`, `prob.process.renewal` |
| `or.q.mm1` | M/M/1 birth-death queue and stability | `or.queueing` | `or.q.kendall_little`, `prob.process.stationary` |
| `or.q.mmc` | Multi-server M/M/c queues and Erlang C formula | `or.queueing` | `or.q.mm1` |
| `or.q.finite_erlang_b` | Finite-buffer M/M/c/K and Erlang B loss systems | `or.queueing` | `or.q.mmc` |
| `or.q.mg1_pk` | M/G/1 queue and Pollaczek-Khinchine formula | `or.queueing` | `or.q.mm1`, `stat.adv.variance` |
| `or.q.priority_queues` | Nonpreemptive priority queues and c-mu rule | `or.queueing` | `or.q.mg1_pk` |
| `or.q.burke_tandem` | Burke's theorem and tandem exponential queues | `or.queueing` | `or.q.mm1` |
| `or.q.jackson_open` | Open Jackson queueing networks | `or.queueing` | `or.q.burke_tandem`, `linalg.systems.matrix` |
| `or.q.closed_gordon_newell` | Closed queueing networks and mean-value analysis | `or.queueing` | `or.q.jackson_open` |
| `or.q.kingman_heavy_traffic` | G/G/1 Kingman approximation and heavy traffic | `or.queueing` | `or.q.mg1_pk` |
| `or.mdp.finite_dp` | Finite-horizon dynamic programming and Bellman recursion | `or.mdp_dp` | `discrete.algorithms.dynamic_programming`, `prob.process.markov_chain` |
| `or.mdp.discounted_mdp` | Infinite-horizon discounted Markov decision processes | `or.mdp_dp` | `or.mdp.finite_dp` |
| `or.mdp.value_iteration` | Value iteration and contraction error bounds | `or.mdp_dp` | `or.mdp.discounted_mdp` |
| `or.mdp.policy_iteration` | Policy evaluation and Howard policy iteration | `or.mdp_dp` | `or.mdp.discounted_mdp`, `linalg.systems.matrix` |
| `or.mdp.lp_mdp` | Linear programming formulation of discounted MDPs | `or.mdp_dp` | `or.mdp.discounted_mdp`, `optim.lp_dual` |
| `or.mdp.average_reward` | Average-reward MDPs and relative value iteration | `or.mdp_dp` | `or.mdp.policy_iteration`, `prob.process.stationary` |
| `or.mdp.optimal_stopping` | Optimal stopping and the secretary problem | `or.mdp_dp` | `or.mdp.finite_dp`, `prob.martingale.stopping` |
| `or.mdp.multi_armed_bandits` | Multi-armed bandits and regret lower bounds | `or.mdp_dp` | `or.mdp.discounted_mdp`, `info.meas.kl_gibbs` |
| `or.mdp.gittins_ucb` | Gittins index and upper confidence bound algorithms | `or.mdp_dp` | `or.mdp.multi_armed_bandits` |
| `or.mdp.approximate_dp` | Approximate dynamic programming and curse of dimensionality | `or.mdp_dp` | `or.mdp.value_iteration` |
| `or.rel.coherent_systems` | Coherent reliability systems and structure functions | `or.reliability_sim` | `prob.rel.series`, `prob.rel.parallel` |
| `or.rel.k_out_of_n` | Series, parallel and k-out-of-n system reliability | `or.reliability_sim` | `or.rel.coherent_systems`, `prob.dist.binomial` |
| `or.rel.birnbaum_importance` | Birnbaum importance and fault-tree analysis | `or.reliability_sim` | `or.rel.k_out_of_n` |
| `or.rel.renewal_reward` | Renewal-reward theorem and age replacement | `or.reliability_sim` | `prob.process.renewal`, `prob.rel.weibull` |
| `or.rel.block_maintenance` | Block replacement and inspection policies | `or.reliability_sim` | `or.rel.renewal_reward` |
| `or.rel.des_architecture` | Discrete-event simulation and event-calendar scheduling | `or.reliability_sim` | `or.q.kendall_little`, `dsa.sorting.heap` |
| `or.rel.inverse_transform` | Inverse-transform and acceptance-rejection sampling | `or.reliability_sim` | `numa.stochastic.rng` |
| `or.rel.crn_antithetic` | Common random numbers and antithetic variates | `or.reliability_sim` | `or.rel.inverse_transform`, `numa.stochastic.antithetic` |
| `or.rel.control_stratified` | Control variates and stratified simulation sampling | `or.reliability_sim` | `or.rel.crn_antithetic`, `numa.stochastic.control_variates` |
| `or.rel.steady_state_sim` | Warm-up bias, batch means and output confidence intervals | `or.reliability_sim` | `or.rel.des_architecture`, `stat.adv.variance` |
