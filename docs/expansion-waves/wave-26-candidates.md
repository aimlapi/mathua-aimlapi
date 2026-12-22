# Wave 26 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| math_biology | 50 | `mathbio` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `bio.pop.malthusian` | Exponential population growth and doubling time | `bio.populations` | `ode.first_order.separable` |
| `bio.pop.logistic` | Logistic growth and carrying capacity | `bio.populations` | `bio.pop.malthusian`, `ode.first_order.logistic` |
| `bio.pop.allee_effect` | Allee effect and extinction thresholds | `bio.populations` | `bio.pop.logistic` |
| `bio.pop.harvesting_bifurc` | Harvesting, maximum sustainable yield and saddle-node tipping | `bio.populations` | `bio.pop.logistic`, `ode.nonlinear.bifurcation` |
| `bio.pop.spruce_budworm` | Hysteresis and multistable ecological outbreaks | `bio.populations` | `bio.pop.harvesting_bifurc` |
| `bio.pop.discrete_maps` | Discrete-time Ricker and Beverton-Holt models | `bio.populations` | `bio.pop.logistic`, `discrete.sequences.recurrence` |
| `bio.pop.logistic_chaos` | Period doubling and chaos in the discrete logistic map | `bio.populations` | `bio.pop.discrete_maps` |
| `bio.pop.cobweb_stability` | Cobweb diagrams and multiplier stability for maps | `bio.populations` | `bio.pop.discrete_maps` |
| `bio.pop.leslie_matrices` | Age-structured Leslie matrix dynamics | `bio.populations` | `linalg.eigen.concept`, `bio.pop.malthusian` |
| `bio.pop.perron_frobenius_bio` | Stable age distribution and net reproductive rate | `bio.populations` | `bio.pop.leslie_matrices` |
| `bio.int.lv_predator_prey` | Lotka-Volterra predator-prey oscillations | `bio.interacting` | `bio.pop.malthusian`, `ode.systems.predator_prey` |
| `bio.int.lv_competition` | Lotka-Volterra competition and competitive exclusion | `bio.interacting` | `bio.pop.logistic`, `ode.dynamical.nullcline` |
| `bio.int.holling_responses` | Holling Type I, II and III functional responses | `bio.interacting` | `bio.int.lv_predator_prey` |
| `bio.int.rosenzweig_macarthur` | Rosenzweig-MacArthur limit cycles and enrichment paradox | `bio.interacting` | `bio.int.holling_responses`, `ode.dynamical.limit_cycle`, `ode.nonlinear.hopf` |
| `bio.int.mutualism` | Obligate and facultative mutualism dynamics | `bio.interacting` | `bio.int.lv_competition` |
| `bio.int.chemostat` | Chemostat microbial growth and Monod kinetics | `bio.interacting` | `bio.int.holling_responses` |
| `bio.int.levins_metapop` | Levins metapopulation patch dynamics | `bio.interacting` | `bio.pop.logistic` |
| `bio.int.habitat_destruction` | Habitat loss and extinction debt in metapopulations | `bio.interacting` | `bio.int.levins_metapop` |
| `bio.int.community_matrix` | Community Jacobian matrix and local ecological stability | `bio.interacting` | `bio.int.lv_competition`, `ode.stability` |
| `bio.int.may_complexity` | Food-web complexity and May's stability bound | `bio.interacting` | `bio.int.community_matrix` |
| `bio.epi.sir_model` | Kermack-McKendrick SIR epidemic model | `bio.epidemiology` | `bio.int.lv_predator_prey`, `ode.adv.systems` |
| `bio.epi.r0_threshold` | Basic reproduction number and epidemic threshold | `bio.epidemiology` | `bio.epi.sir_model` |
| `bio.epi.final_size` | Epidemic peak and final-size relation | `bio.epidemiology` | `bio.epi.r0_threshold` |
| `bio.epi.herd_immunity` | Herd immunity and critical vaccination threshold | `bio.epidemiology` | `bio.epi.r0_threshold` |
| `bio.epi.sis_endemic` | SIS dynamics and endemic equilibria | `bio.epidemiology` | `bio.epi.r0_threshold`, `bio.pop.logistic` |
| `bio.epi.seir_latency` | SEIR latency and serial-interval dynamics | `bio.epidemiology` | `bio.epi.sir_model` |
| `bio.epi.vital_dynamics` | SIR with births, deaths and damped endemic cycles | `bio.epidemiology` | `bio.epi.sir_model`, `ode.systems.linear_phase` |
| `bio.epi.next_generation` | Structured populations and the next-generation matrix | `bio.epidemiology` | `bio.epi.seir_latency`, `bio.pop.perron_frobenius_bio` |
| `bio.epi.vector_borne` | Ross-Macdonald vector-borne disease dynamics | `bio.epidemiology` | `bio.epi.next_generation` |
| `bio.epi.stochastic_outbreaks` | Branching-process outbreaks and extinction probability | `bio.epidemiology` | `bio.epi.r0_threshold`, `prob.process.branching` |
| `bio.bn.mass_action` | Law of mass action in biochemical reaction networks | `bio.biochem_neuro` | `ode.adv.systems`, `linalg.matrix.mult` |
| `bio.bn.michaelis_menten` | Michaelis-Menten enzyme kinetics and QSSA | `bio.biochem_neuro` | `bio.bn.mass_action`, `ode.asymptotic.singular` |
| `bio.bn.enzyme_inhibition` | Competitive and noncompetitive enzyme inhibition | `bio.biochem_neuro` | `bio.bn.michaelis_menten` |
| `bio.bn.hill_cooperativity` | Cooperative binding and the Hill function | `bio.biochem_neuro` | `bio.bn.michaelis_menten` |
| `bio.bn.gene_toggle` | Genetic toggle switch and transcriptional bistability | `bio.biochem_neuro` | `bio.bn.hill_cooperativity`, `ode.dynamical.nullcline` |
| `bio.bn.repressilator` | Feedback delays and the genetic repressilator | `bio.biochem_neuro` | `bio.bn.gene_toggle`, `ode.nonlinear.hopf` |
| `bio.bn.nernst_goldman` | Membrane potential, Nernst and Goldman equations | `bio.biochem_neuro` | `thermo.pot.chemical_potential`, `em.estat.electric_potential` |
| `bio.bn.hodgkin_huxley` | Hodgkin-Huxley conductance model of action potentials | `bio.biochem_neuro` | `bio.bn.nernst_goldman`, `em.diel.rc_transients` |
| `bio.bn.fitzhugh_nagumo` | FitzHugh-Nagumo phase-plane excitability | `bio.biochem_neuro` | `bio.bn.hodgkin_huxley`, `ode.dynamical.limit_cycle` |
| `bio.bn.integrate_fire` | Leaky integrate-and-fire neurons and firing rate | `bio.biochem_neuro` | `bio.bn.fitzhugh_nagumo` |
| `bio.se.fisher_kpp` | Fisher-KPP reaction-diffusion traveling waves | `bio.spatial_evolution` | `bio.pop.logistic`, `ode.pde.heat` |
| `bio.se.chemotaxis` | Keller-Segel chemotaxis and cellular aggregation | `bio.spatial_evolution` | `bio.se.fisher_kpp`, `calc.vec.divergence` |
| `bio.se.turing_instability` | Two-species reaction-diffusion and Turing patterns | `bio.spatial_evolution` | `bio.se.fisher_kpp`, `bio.int.community_matrix` |
| `bio.se.hardy_weinberg` | Hardy-Weinberg diploid genotype equilibrium | `bio.spatial_evolution` | `stat.prob.compound` |
| `bio.se.natural_selection` | Haploid and diploid selection dynamics | `bio.spatial_evolution` | `bio.se.hardy_weinberg` |
| `bio.se.mutation_selection` | Mutation-selection balance and quasispecies error threshold | `bio.spatial_evolution` | `bio.se.natural_selection` |
| `bio.se.wright_fisher` | Wright-Fisher genetic drift and fixation probability | `bio.spatial_evolution` | `bio.se.hardy_weinberg`, `prob.process.markov_chain` |
| `bio.se.coalescent` | Kingman coalescent and expected time to common ancestor | `bio.spatial_evolution` | `bio.se.wright_fisher` |
| `bio.se.replicator_dynamics` | Replicator equation for evolutionary games | `bio.spatial_evolution` | `games.nf.mixed_strategies`, `bio.se.natural_selection` |
| `bio.se.ess` | Evolutionarily stable strategies | `bio.spatial_evolution` | `bio.se.replicator_dynamics`, `games.nf.pure_nash` |
