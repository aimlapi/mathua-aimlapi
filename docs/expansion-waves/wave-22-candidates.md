# Wave 22 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| information_theory | 50 | `infotheory` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `info.meas.joint_conditional` | Joint and conditional Shannon entropy | `info.measures` | `prob.info.entropy`, `discrete.coding.entropy` |
| `info.meas.chain_rules` | Chain rules for entropy and information | `info.measures` | `info.meas.joint_conditional` |
| `info.meas.mutual_information` | Mutual information and symmetry | `info.measures` | `info.meas.joint_conditional` |
| `info.meas.conditional_mi` | Conditional mutual information and chain rule | `info.measures` | `info.meas.mutual_information`, `info.meas.chain_rules` |
| `info.meas.kl_gibbs` | Kullback-Leibler divergence and Gibbs' inequality | `info.measures` | `prob.info.kl`, `info.meas.mutual_information` |
| `info.meas.jensen_logsum` | Jensen and log-sum inequalities in information theory | `info.measures` | `info.meas.kl_gibbs`, `optim.convex_set` |
| `info.meas.conditioning_reduces` | Conditioning reduces entropy and subadditivity | `info.measures` | `info.meas.jensen_logsum` |
| `info.meas.data_processing` | Markov chains and the data-processing inequality | `info.measures` | `info.meas.conditional_mi`, `prob.process.markov_chain` |
| `info.meas.fano_inequality` | Fano's inequality and error bounds | `info.measures` | `info.meas.data_processing` |
| `info.meas.entropy_rate` | Entropy rate of stationary stochastic processes | `info.measures` | `info.meas.chain_rules`, `prob.process.stationary` |
| `info.src.aep` | Asymptotic equipartition property | `info.source_coding` | `info.meas.entropy_rate`, `prob.conv.in_probability` |
| `info.src.typical_sets` | Typical sets and volume bounds | `info.source_coding` | `info.src.aep` |
| `info.src.prefix_codes` | Uniquely decodable and prefix-free codes | `info.source_coding` | `info.src.typical_sets`, `discrete.graphs.trees` |
| `info.src.kraft_mcmillan` | Kraft and McMillan codeword-length inequalities | `info.source_coding` | `info.src.prefix_codes` |
| `info.src.shannon_source` | Shannon's noiseless source coding theorem | `info.source_coding` | `info.src.kraft_mcmillan`, `info.meas.kl_gibbs` |
| `info.src.huffman_optimality` | Optimality and redundancy of Huffman coding | `info.source_coding` | `info.src.shannon_source`, `discrete.alg.huffman` |
| `info.src.shannon_fano_elias` | Shannon-Fano-Elias and arithmetic coding | `info.source_coding` | `info.src.shannon_source` |
| `info.src.lempel_ziv` | Dictionary parsing and Lempel-Ziv compression | `info.source_coding` | `info.src.shannon_fano_elias`, `info.meas.entropy_rate` |
| `info.src.universal_redundancy` | Universal source coding and minimax redundancy | `info.source_coding` | `info.src.lempel_ziv`, `info.meas.kl_gibbs` |
| `info.src.shannon_source_markov` | Block source coding for Markov sources | `info.source_coding` | `info.src.shannon_source`, `prob.process.transition_matrix` |
| `info.chan.dmc` | Discrete memoryless channels and transition matrices | `info.channel_capacity` | `info.meas.mutual_information`, `prob.process.transition_matrix` |
| `info.chan.bsc_bec` | Binary symmetric and binary erasure channels | `info.channel_capacity` | `info.chan.dmc` |
| `info.chan.capacity_def` | Information channel capacity optimization | `info.channel_capacity` | `info.chan.bsc_bec`, `optim.convex_set` |
| `info.chan.symmetric_channels` | Weakly symmetric channels and uniform capacity | `info.channel_capacity` | `info.chan.capacity_def` |
| `info.chan.joint_typicality` | Jointly typical sequences and packing lemma | `info.channel_capacity` | `info.src.typical_sets`, `info.chan.dmc` |
| `info.chan.coding_achievability` | Shannon's noisy-channel coding achievability | `info.channel_capacity` | `info.chan.joint_typicality` |
| `info.chan.coding_converse` | Channel coding converse via Fano's inequality | `info.channel_capacity` | `info.chan.coding_achievability`, `info.meas.fano_inequality` |
| `info.chan.feedback_capacity` | Feedback invariance of memoryless channel capacity | `info.channel_capacity` | `info.chan.coding_converse` |
| `info.chan.source_channel_sep` | Source-channel separation theorem | `info.channel_capacity` | `info.src.shannon_source`, `info.chan.coding_converse` |
| `info.chan.error_exponents` | Random-coding error exponents and reliability function | `info.channel_capacity` | `info.chan.coding_achievability` |
| `info.cont.differential_entropy` | Differential entropy of continuous random variables | `info.continuous` | `info.meas.joint_conditional`, `calc.integral.improper` |
| `info.cont.gaussian_max_ent` | Gaussian maximizes differential entropy | `info.continuous` | `info.cont.differential_entropy`, `info.meas.kl_gibbs` |
| `info.cont.quantization_ent` | Uniform quantization and differential entropy limit | `info.continuous` | `info.cont.differential_entropy` |
| `info.cont.awgn_channel` | Additive white Gaussian noise channel | `info.continuous` | `info.cont.gaussian_max_ent`, `info.chan.capacity_def` |
| `info.cont.shannon_hartley` | Bandlimited channels and the Shannon-Hartley theorem | `info.continuous` | `info.cont.awgn_channel`, `ode.transforms.fourier` |
| `info.cont.power_bandwidth` | Power-bandwidth tradeoff and Shannon limit | `info.continuous` | `info.cont.shannon_hartley` |
| `info.cont.parallel_gaussian` | Parallel Gaussian channels and water-filling | `info.continuous` | `info.cont.awgn_channel`, `optim.equality_lagrange` |
| `info.cont.colored_gaussian` | Colored Gaussian noise and spectral water-filling | `info.continuous` | `info.cont.parallel_gaussian` |
| `info.cont.mimo_capacity` | Multi-antenna MIMO Gaussian channels | `info.continuous` | `info.cont.parallel_gaussian`, `linalg.decomp.svd` |
| `info.cont.epi` | Entropy power inequality | `info.continuous` | `info.cont.gaussian_max_ent` |
| `info.adv.rate_distortion` | Lossy compression and the rate-distortion function | `info.advanced` | `info.src.shannon_source`, `info.chan.capacity_def` |
| `info.adv.rd_binary_gaussian` | Binary and Gaussian rate-distortion curves | `info.advanced` | `info.adv.rate_distortion`, `info.cont.gaussian_max_ent` |
| `info.adv.blahut_arimoto` | Blahut-Arimoto alternating optimization | `info.advanced` | `info.adv.rate_distortion`, `optim.alternating_direction` |
| `info.adv.fisher_debruijn` | Fisher information and de Bruijn's identity | `info.advanced` | `info.cont.epi`, `stat.adv.variance` |
| `info.adv.max_entropy_dist` | Maximum-entropy distributions under moment constraints | `info.advanced` | `info.meas.kl_gibbs`, `optim.equality_lagrange` |
| `info.adv.method_of_types` | Method of types and empirical distributions | `info.advanced` | `info.src.typical_sets`, `discrete.combinatorics.combinations` |
| `info.adv.sanov_theorem` | Sanov's theorem and large-deviation exponents | `info.advanced` | `info.adv.method_of_types` |
| `info.adv.mac_capacity` | Multiple-access channel capacity region | `info.advanced` | `info.chan.coding_achievability` |
| `info.adv.slepian_wolf` | Distributed source coding and Slepian-Wolf theorem | `info.advanced` | `info.src.shannon_source`, `info.adv.mac_capacity` |
| `info.adv.broadcast_degraded` | Degraded broadcast channels and superposition coding | `info.advanced` | `info.adv.mac_capacity` |
