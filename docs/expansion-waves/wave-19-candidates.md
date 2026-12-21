# Wave 19 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| thermodynamics_statmech | 50 | `thermo` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `thermo.laws.zeroth_temperature` | Thermal equilibrium and the zeroth law | `thermo.laws` | `mech.cons.energy_conservation` |
| `thermo.laws.ideal_gas` | Ideal gas equation of state | `thermo.laws` | `thermo.laws.zeroth_temperature`, `mech.kin.dimensional_analysis` |
| `thermo.laws.van_der_waals` | Real gases and the van der Waals equation | `thermo.laws` | `thermo.laws.ideal_gas` |
| `thermo.laws.quasistatic_work` | Quasistatic work and indicator diagrams | `thermo.laws` | `thermo.laws.ideal_gas`, `calc.integral.definite` |
| `thermo.laws.heat_first_law` | Heat, internal energy and the first law | `thermo.laws` | `thermo.laws.quasistatic_work`, `mech.cons.work_energy` |
| `thermo.laws.heat_capacities` | Heat capacities at constant volume and pressure | `thermo.laws` | `thermo.laws.heat_first_law`, `calc.deriv.partial` |
| `thermo.laws.isothermal_process` | Isothermal processes and reversible work | `thermo.laws` | `thermo.laws.heat_first_law`, `thermo.laws.ideal_gas` |
| `thermo.laws.adiabatic_process` | Adiabatic processes and polytropic relations | `thermo.laws` | `thermo.laws.heat_capacities`, `ode.first_order.separable` |
| `thermo.laws.enthalpy_throttling` | Enthalpy and Joule-Thomson throttling | `thermo.laws` | `thermo.laws.heat_capacities` |
| `thermo.laws.heat_transfer_modes` | Conduction, convection and thermal diffusion | `thermo.laws` | `thermo.laws.heat_first_law`, `ode.pde.heat` |
| `thermo.ent.second_law` | Second law of thermodynamics: Kelvin and Clausius | `thermo.entropy_engines` | `thermo.laws.heat_first_law` |
| `thermo.ent.carnot_cycle` | Carnot cycle and reversible efficiency | `thermo.entropy_engines` | `thermo.ent.second_law`, `thermo.laws.isothermal_process`, `thermo.laws.adiabatic_process` |
| `thermo.ent.refrigerators_pumps` | Refrigerators, heat pumps and coefficients of performance | `thermo.entropy_engines` | `thermo.ent.carnot_cycle` |
| `thermo.ent.clausius_theorem` | Clausius inequality and thermodynamic entropy | `thermo.entropy_engines` | `thermo.ent.carnot_cycle`, `calc.vec.line_integral` |
| `thermo.ent.entropy_changes` | Entropy calculation for ideal gases and mixing | `thermo.entropy_engines` | `thermo.ent.clausius_theorem`, `thermo.laws.heat_capacities` |
| `thermo.ent.irreversibility_exergy` | Irreversible entropy production and lost work | `thermo.entropy_engines` | `thermo.ent.entropy_changes` |
| `thermo.ent.fundamental_relation` | Fundamental thermodynamic identity | `thermo.entropy_engines` | `thermo.ent.clausius_theorem`, `thermo.laws.heat_first_law` |
| `thermo.ent.third_law` | Nernst heat theorem and the third law | `thermo.entropy_engines` | `thermo.ent.entropy_changes` |
| `thermo.ent.engine_cycles` | Otto, Diesel and Brayton thermodynamic cycles | `thermo.entropy_engines` | `thermo.ent.carnot_cycle`, `thermo.laws.adiabatic_process` |
| `thermo.ent.entropy_maximum` | Maximum entropy and minimum energy principles | `thermo.entropy_engines` | `thermo.ent.fundamental_relation`, `optim.convex_set` |
| `thermo.pot.helmholtz` | Helmholtz free energy and constant-T equilibrium | `thermo.potentials` | `thermo.ent.fundamental_relation`, `ode.variational.legendre` |
| `thermo.pot.gibbs` | Gibbs free energy and constant-T-P equilibrium | `thermo.potentials` | `thermo.pot.helmholtz`, `thermo.laws.enthalpy_throttling` |
| `thermo.pot.maxwell_relations` | Maxwell thermodynamic relations | `thermo.potentials` | `thermo.pot.gibbs`, `calc.deriv.clairaut` |
| `thermo.pot.thermodynamic_identities` | Response functions and thermodynamic identities | `thermo.potentials` | `thermo.pot.maxwell_relations`, `thermo.laws.heat_capacities` |
| `thermo.pot.chemical_potential` | Chemical potential and diffusive equilibrium | `thermo.potentials` | `thermo.pot.gibbs` |
| `thermo.pot.gibbs_duhem` | Extensivity and the Gibbs-Duhem relation | `thermo.potentials` | `thermo.pot.chemical_potential` |
| `thermo.pot.phase_coexistence` | Phase coexistence and Gibbs phase rule | `thermo.potentials` | `thermo.pot.gibbs_duhem` |
| `thermo.pot.clausius_clapeyron` | Clausius-Clapeyron coexistence slope | `thermo.potentials` | `thermo.pot.phase_coexistence`, `thermo.laws.enthalpy_throttling` |
| `thermo.pot.critical_points` | Phase diagrams, critical points and Maxwell construction | `thermo.potentials` | `thermo.pot.clausius_clapeyron`, `thermo.laws.van_der_waals` |
| `thermo.pot.chemical_equilibrium` | Law of mass action in chemical thermodynamics | `thermo.potentials` | `thermo.pot.chemical_potential` |
| `thermo.kin.kinetic_pressure` | Kinetic theory of ideal gas pressure and temperature | `thermo.kinetic_ensembles` | `thermo.laws.ideal_gas`, `mech.cons.elastic_collisions` |
| `thermo.kin.maxwell_boltzmann` | Maxwell-Boltzmann speed distribution | `thermo.kinetic_ensembles` | `thermo.kin.kinetic_pressure`, `prob.dist.exponential_family` |
| `thermo.kin.mean_free_path` | Collision cross section, mean free path and transport | `thermo.kinetic_ensembles` | `thermo.kin.maxwell_boltzmann` |
| `thermo.kin.microstates_boltzmann` | Microstates, multiplicity and Boltzmann entropy | `thermo.kinetic_ensembles` | `thermo.ent.entropy_changes`, `discrete.combinatorics.combinations` |
| `thermo.kin.microcanonical` | Microcanonical ensemble and phase-space volume | `thermo.kinetic_ensembles` | `thermo.kin.microstates_boltzmann`, `mech.osc.hamiltonian_phase_space` |
| `thermo.kin.canonical_boltzmann` | Canonical ensemble and Boltzmann weights | `thermo.kinetic_ensembles` | `thermo.kin.microcanonical`, `thermo.pot.helmholtz` |
| `thermo.kin.partition_function` | Canonical partition function and free energy | `thermo.kinetic_ensembles` | `thermo.kin.canonical_boltzmann` |
| `thermo.kin.energy_fluctuations` | Energy fluctuations and heat capacity in canonical ensembles | `thermo.kinetic_ensembles` | `thermo.kin.partition_function`, `stat.adv.variance` |
| `thermo.kin.grand_canonical` | Grand canonical ensemble and grand potential | `thermo.kinetic_ensembles` | `thermo.kin.partition_function`, `thermo.pot.chemical_potential` |
| `thermo.kin.sackur_tetrode` | Classical ideal gas partition function and Gibbs paradox | `thermo.kinetic_ensembles` | `thermo.kin.partition_function`, `thermo.kin.microstates_boltzmann` |
| `thermo.qstat.equipartition` | Equipartition theorem and its quantum failure | `thermo.quantum_stat` | `thermo.kin.partition_function`, `thermo.laws.heat_capacities` |
| `thermo.qstat.density_of_states` | Quantum density of states in momentum space | `thermo.quantum_stat` | `thermo.kin.microcanonical`, `calc.multi.triple_integral_box` |
| `thermo.qstat.quantum_occupations` | Indistinguishable bosons and fermions in grand canonical ensembles | `thermo.quantum_stat` | `thermo.kin.grand_canonical`, `thermo.qstat.density_of_states` |
| `thermo.qstat.fermi_dirac` | Fermi-Dirac statistics and Fermi energy | `thermo.quantum_stat` | `thermo.qstat.quantum_occupations` |
| `thermo.qstat.degenerate_fermi_gas` | Degenerate Fermi gas and Sommerfeld expansion | `thermo.quantum_stat` | `thermo.qstat.fermi_dirac` |
| `thermo.qstat.bose_einstein` | Bose-Einstein statistics and chemical potential bounds | `thermo.quantum_stat` | `thermo.qstat.quantum_occupations` |
| `thermo.qstat.bec` | Bose-Einstein condensation | `thermo.quantum_stat` | `thermo.qstat.bose_einstein` |
| `thermo.qstat.planck_blackbody` | Photon gas and Planck blackbody radiation | `thermo.quantum_stat` | `thermo.qstat.bose_einstein`, `em.wave.resonant_cavities` |
| `thermo.qstat.debye_solids` | Phonons and the Debye model of solids | `thermo.quantum_stat` | `thermo.qstat.planck_blackbody`, `mech.osc.coupled_normal_modes` |
| `thermo.qstat.ising_mean_field` | Ising model and mean-field phase transitions | `thermo.quantum_stat` | `thermo.kin.canonical_boltzmann`, `thermo.pot.critical_points` |
