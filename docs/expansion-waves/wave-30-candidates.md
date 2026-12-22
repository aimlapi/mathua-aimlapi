# Wave 30 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| mathematical_physics | 50 | `mathphys` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `mathphys.symp.symplectic_manifolds` | Symplectic manifolds and nondegenerate two-forms | `mathphys.symplectic` | `diffgeo.manifolds.tensor_forms`, `mech.osc.hamiltonian_phase_space` |
| `mathphys.symp.darboux_theorem` | Darboux's theorem and local canonical coordinates | `mathphys.symplectic` | `mathphys.symp.symplectic_manifolds`, `diffgeo.manifolds.lie_derivative` |
| `mathphys.symp.hamiltonian_vf` | Hamiltonian vector fields and Liouville volume | `mathphys.symplectic` | `mathphys.symp.symplectic_manifolds` |
| `mathphys.symp.poisson_brackets` | Poisson brackets and Poisson manifolds | `mathphys.symplectic` | `mathphys.symp.hamiltonian_vf`, `diffgeo.lie.algebras` |
| `mathphys.symp.canonical_transforms` | Symplectomorphisms and generating functions | `mathphys.symplectic` | `mathphys.symp.darboux_theorem`, `mathphys.symp.poisson_brackets` |
| `mathphys.symp.lagrangian_submanifolds` | Lagrangian submanifolds and Hamilton-Jacobi geometry | `mathphys.symplectic` | `mathphys.symp.canonical_transforms` |
| `mathphys.symp.liouville_integrability` | Liouville-Arnold integrability and invariant tori | `mathphys.symplectic` | `mathphys.symp.poisson_brackets`, `diffgeo.manifolds.frobenius` |
| `mathphys.symp.action_angle` | Action-angle coordinates and adiabatic invariants | `mathphys.symplectic` | `mathphys.symp.liouville_integrability` |
| `mathphys.symp.momentum_maps` | Hamiltonian group actions and equivariant momentum maps | `mathphys.symplectic` | `mathphys.symp.poisson_brackets`, `diffgeo.lie.adjoint` |
| `mathphys.symp.marsden_weinstein` | Marsden-Weinstein symplectic reduction | `mathphys.symplectic` | `mathphys.symp.momentum_maps`, `diffgeo.bundles.principal` |
| `mathphys.qs.hilbert_axioms` | Dirac-von Neumann Hilbert-space axioms of quantum mechanics | `mathphys.quantum_spectral` | `fa.spectral_theory.self_adjoint`, `qm.form.hermitian_observables` |
| `mathphys.qs.stone_unitary` | Stone's theorem and strongly continuous unitary groups | `mathphys.quantum_spectral` | `fa.spectral_theory.stone_theorem`, `qm.form.time_evolution` |
| `mathphys.qs.deficiency_indices` | Symmetric extensions and von Neumann deficiency indices | `mathphys.quantum_spectral` | `fa.spectral_theory.symmetric_domain`, `mathphys.qs.hilbert_axioms` |
| `mathphys.qs.kato_rellich` | Relative boundedness and the Kato-Rellich theorem | `mathphys.quantum_spectral` | `mathphys.qs.deficiency_indices`, `fa.distributions_sobolev.sobolev_spaces` |
| `mathphys.qs.schrodinger_spectrum` | Discrete and essential spectrum of Schrodinger operators | `mathphys.quantum_spectral` | `mathphys.qs.kato_rellich`, `fa.compact_fredholm.essential_spectrum` |
| `mathphys.qs.minmax_courant` | Courant-Fischer min-max principle for eigenvalues | `mathphys.quantum_spectral` | `mathphys.qs.schrodinger_spectrum`, `qm.spin.variational_principle` |
| `mathphys.qs.quadratic_forms` | Friedrichs extension and semibounded quadratic forms | `mathphys.quantum_spectral` | `mathphys.qs.kato_rellich`, `fa.distributions_sobolev.lax_milgram` |
| `mathphys.qs.moller_scattering` | Scattering theory, Moller wave operators and S-matrix | `mathphys.quantum_spectral` | `mathphys.qs.stone_unitary`, `qm.oned.scattering_matrix` |
| `mathphys.qs.wiener_feynman_kac` | Wiener measure and the Feynman-Kac formula | `mathphys.quantum_spectral` | `mathphys.qs.stone_unitary`, `prob.process.brownian` |
| `mathphys.qs.path_integrals` | Trotter product formula and Feynman path integrals | `mathphys.quantum_spectral` | `mathphys.qs.wiener_feynman_kac` |
| `mathphys.sym.wigner_theorem` | Wigner's theorem on symmetry transformations | `mathphys.symmetry_reps` | `mathphys.qs.hilbert_axioms` |
| `mathphys.sym.projective_reps` | Projective representations and central extensions | `mathphys.symmetry_reps` | `mathphys.sym.wigner_theorem`, `diffgeo.lie.homomorphisms` |
| `mathphys.sym.su2_so3_spinors` | SU(2) double cover of SO(3) and spinor representations | `mathphys.symmetry_reps` | `mathphys.sym.projective_reps`, `qm.spin.spin_pauli`, `diffgeo.lie.matrix_groups` |
| `mathphys.sym.wigner_eckart` | Spherical tensor operators and the Wigner-Eckart theorem | `mathphys.symmetry_reps` | `mathphys.sym.su2_so3_spinors`, `qm.spin.addition_angmom` |
| `mathphys.sym.lorentz_group` | Lorentz group structure and SL(2,C) cover | `mathphys.symmetry_reps` | `mathphys.sym.su2_so3_spinors`, `mech.osc.lorentz_kinematics` |
| `mathphys.sym.poincare_algebra` | Poincare group, Casimir invariants and Lie algebra | `mathphys.symmetry_reps` | `mathphys.sym.lorentz_group`, `diffgeo.lie.algebras` |
| `mathphys.sym.wigner_classification` | Induced representations and Wigner's particle classification | `mathphys.symmetry_reps` | `mathphys.sym.poincare_algebra`, `abstract.rep.induced` |
| `mathphys.sym.clifford_algebras` | Clifford algebras and gamma-matrix representations | `mathphys.symmetry_reps` | `mathphys.sym.lorentz_group`, `linalg.matrix.mult` |
| `mathphys.sym.dirac_equation` | Dirac equation, spinors and antiparticles | `mathphys.symmetry_reps` | `mathphys.sym.clifford_algebras`, `qm.found.tdse` |
| `mathphys.sym.cpt_discrete` | Parity, charge conjugation and time-reversal symmetries | `mathphys.symmetry_reps` | `mathphys.sym.dirac_equation`, `mathphys.sym.wigner_theorem` |
| `mathphys.sm.lattice_gibbs` | Lattice spin models and finite-volume Gibbs measures | `mathphys.statmech_rigorous` | `thermo.qstat.ising_mean_field`, `prob.cond.definition` |
| `mathphys.sm.dlr_equations` | Infinite-volume Gibbs states and DLR equations | `mathphys.statmech_rigorous` | `mathphys.sm.lattice_gibbs` |
| `mathphys.sm.thermodynamic_limit` | Existence of the thermodynamic limit for free energy | `mathphys.statmech_rigorous` | `mathphys.sm.lattice_gibbs`, `thermo.kin.partition_function` |
| `mathphys.sm.transfer_matrix` | Transfer-matrix solution of the one-dimensional Ising model | `mathphys.statmech_rigorous` | `mathphys.sm.lattice_gibbs`, `linalg.eigen.diagonalization` |
| `mathphys.sm.peierls_argument` | Peierls contour argument for 2D Ising phase transition | `mathphys.statmech_rigorous` | `mathphys.sm.dlr_equations`, `mathphys.sm.transfer_matrix` |
| `mathphys.sm.high_temp_cluster` | High-temperature and cluster expansions | `mathphys.statmech_rigorous` | `mathphys.sm.dlr_equations` |
| `mathphys.sm.griffiths_fkg` | Correlation inequalities: Griffiths and FKG | `mathphys.statmech_rigorous` | `mathphys.sm.lattice_gibbs` |
| `mathphys.sm.lee_yang` | Lee-Yang circle theorem and analyticity of free energy | `mathphys.statmech_rigorous` | `mathphys.sm.thermodynamic_limit`, `complex.adv.analytic` |
| `mathphys.sm.block_spin_rg` | Real-space renormalization group and coarse graining | `mathphys.statmech_rigorous` | `mathphys.sm.transfer_matrix` |
| `mathphys.sm.rg_universality` | RG fixed points, scaling dimensions and universality | `mathphys.statmech_rigorous` | `mathphys.sm.block_spin_rg` |
| `mathphys.rg.lorentzian_causal` | Lorentzian manifolds, light cones and causal structure | `mathphys.relativity_gauge` | `diffgeo.riemannian.metric`, `mech.osc.lorentz_kinematics` |
| `mathphys.rg.timelike_geodesics` | Spacetime geodesics, proper time and geodesic deviation | `mathphys.relativity_gauge` | `mathphys.rg.lorentzian_causal`, `diffgeo.curvature.jacobi` |
| `mathphys.rg.einstein_equations` | Stress-energy conservation and Einstein field equations | `mathphys.relativity_gauge` | `mathphys.rg.timelike_geodesics`, `diffgeo.curvature.bianchi`, `diffgeo.curvature.ricci` |
| `mathphys.rg.schwarzschild` | Schwarzschild spacetime, event horizon and Birkhoff theorem | `mathphys.relativity_gauge` | `mathphys.rg.einstein_equations` |
| `mathphys.rg.kerr_black_holes` | Rotating Kerr metric, ergosphere and frame dragging | `mathphys.relativity_gauge` | `mathphys.rg.schwarzschild` |
| `mathphys.rg.energy_singularities` | Raychaudhuri equation, energy conditions and singularities | `mathphys.relativity_gauge` | `mathphys.rg.einstein_equations`, `diffgeo.curvature.comparison` |
| `mathphys.rg.gauge_bundles` | Principal bundles, gauge potentials and covariant derivatives | `mathphys.relativity_gauge` | `diffgeo.bundles.connection`, `em.wave.field_tensor` |
| `mathphys.rg.yang_mills` | Yang-Mills curvature, action and field equations | `mathphys.relativity_gauge` | `mathphys.rg.gauge_bundles`, `diffgeo.bundles.curvature_form`, `em.wave.covariant_maxwell` |
| `mathphys.rg.instantons_selfdual` | Self-dual Yang-Mills fields and BPST instantons | `mathphys.relativity_gauge` | `mathphys.rg.yang_mills`, `diffgeo.bundles.chern_classes` |
| `mathphys.rg.topological_charges` | Chern-Simons forms, monopoles and topological invariants | `mathphys.relativity_gauge` | `mathphys.rg.instantons_selfdual`, `diffgeo.bundles.characteristic_classes` |
