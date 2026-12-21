# Wave 18 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| electromagnetism | 50 | `em` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `em.estat.coulomb_law` | Coulomb's law and superposition of point charges | `em.electrostatics` | `mech.newt.second_law`, `linalg.vector.add` |
| `em.estat.electric_field` | Electric field and field lines | `em.electrostatics` | `em.estat.coulomb_law`, `calc.multi.triple_integral_box` |
| `em.estat.gauss_law` | Gauss's law for electric flux | `em.electrostatics` | `em.estat.electric_field`, `calc.vec.divergence_theorem` |
| `em.estat.electric_potential` | Electric potential and conservative electrostatic fields | `em.electrostatics` | `em.estat.electric_field`, `calc.vec.line_integral`, `calc.deriv.gradient` |
| `em.estat.poisson_laplace` | Poisson and Laplace equations in electrostatics | `em.electrostatics` | `em.estat.gauss_law`, `em.estat.electric_potential`, `ode.pde.laplace_eq` |
| `em.estat.energy_electrostatic` | Electrostatic potential energy and field energy density | `em.electrostatics` | `em.estat.electric_potential`, `mech.cons.work_energy` |
| `em.estat.conductors_shielding` | Electrostatic equilibrium in conductors and shielding | `em.electrostatics` | `em.estat.gauss_law`, `em.estat.electric_potential` |
| `em.estat.uniqueness_boundary` | Uniqueness theorems for electrostatic potentials | `em.electrostatics` | `em.estat.poisson_laplace`, `em.estat.conductors_shielding` |
| `em.estat.method_of_images` | Method of images in electrostatics | `em.electrostatics` | `em.estat.uniqueness_boundary`, `ode.pde.images` |
| `em.estat.multipole_expansion` | Multipole expansion and electric dipoles | `em.electrostatics` | `em.estat.electric_potential`, `calc.series.taylor` |
| `em.diel.capacitance` | Capacitance and capacitor networks | `em.dielectrics_circuits` | `em.estat.conductors_shielding`, `em.estat.energy_electrostatic` |
| `em.diel.polarization_bound` | Dielectric polarization and bound charges | `em.dielectrics_circuits` | `em.estat.multipole_expansion`, `calc.vec.divergence` |
| `em.diel.displacement_field` | Electric displacement D and linear dielectrics | `em.dielectrics_circuits` | `em.diel.polarization_bound`, `em.estat.gauss_law` |
| `em.diel.boundary_conditions` | Electrostatic boundary conditions across dielectrics | `em.dielectrics_circuits` | `em.diel.displacement_field`, `calc.vec.curl` |
| `em.diel.current_continuity` | Electric current density and charge continuity | `em.dielectrics_circuits` | `em.estat.gauss_law`, `calc.vec.divergence` |
| `em.diel.ohms_law_resistance` | Ohm's law, resistivity and Joule heating | `em.dielectrics_circuits` | `em.diel.current_continuity`, `mech.cons.power_efficiency` |
| `em.diel.kirchhoff_laws` | Kirchhoff's junction and loop rules | `em.dielectrics_circuits` | `em.diel.ohms_law_resistance`, `linalg.systems.matrix` |
| `em.diel.rc_transients` | RC charging and discharging transients | `em.dielectrics_circuits` | `em.diel.capacitance`, `em.diel.kirchhoff_laws`, `ode.first_order.linear` |
| `em.diel.rlc_oscillations` | RLC transient response and damping | `em.dielectrics_circuits` | `em.diel.rc_transients`, `mech.osc.damped_oscillator` |
| `em.diel.ac_impedance` | Phasors and AC complex impedance | `em.dielectrics_circuits` | `em.diel.rlc_oscillations`, `complex.adv.exponential` |
| `em.mag.lorentz_force` | Magnetic Lorentz force and cyclotron motion | `em.magnetostatics` | `em.estat.electric_field`, `mech.kin.circular_motion` |
| `em.mag.force_on_currents` | Magnetic force and torque on current loops | `em.magnetostatics` | `em.mag.lorentz_force`, `mech.rot.torque_angmom` |
| `em.mag.biot_savart` | Biot-Savart law for steady currents | `em.magnetostatics` | `em.mag.lorentz_force`, `em.diel.current_continuity` |
| `em.mag.ampere_law` | Ampere's circuital law and magnetostatic curl | `em.magnetostatics` | `em.mag.biot_savart`, `calc.vec.greens_theorem`, `calc.vec.curl` |
| `em.mag.vector_potential` | Magnetic vector potential and Coulomb gauge | `em.magnetostatics` | `em.mag.ampere_law`, `calc.vec.divergence` |
| `em.mag.magnetic_dipoles` | Magnetic dipole moments and far fields | `em.magnetostatics` | `em.mag.vector_potential`, `em.estat.multipole_expansion` |
| `em.mag.magnetization_bound` | Magnetization and bound currents | `em.magnetostatics` | `em.mag.magnetic_dipoles`, `calc.vec.curl` |
| `em.mag.auxiliary_field_h` | Auxiliary magnetic field H and linear media | `em.magnetostatics` | `em.mag.magnetization_bound`, `em.mag.ampere_law` |
| `em.mag.magnetic_boundary` | Magnetostatic boundary conditions across media | `em.magnetostatics` | `em.mag.auxiliary_field_h` |
| `em.mag.ferromagnetism` | Paramagnetism, diamagnetism and ferromagnetism | `em.magnetostatics` | `em.mag.auxiliary_field_h` |
| `em.edyn.faraday_law` | Faraday's law of electromagnetic induction | `em.electrodynamics` | `em.mag.ampere_law`, `calc.vec.curl` |
| `em.edyn.lenz_motional` | Lenz's law and motional EMF | `em.electrodynamics` | `em.edyn.faraday_law`, `em.mag.lorentz_force` |
| `em.edyn.self_inductance` | Self-inductance and magnetic field energy | `em.electrodynamics` | `em.edyn.faraday_law`, `mech.cons.work_energy` |
| `em.edyn.mutual_inductance` | Mutual inductance and coupled transformers | `em.electrodynamics` | `em.edyn.self_inductance`, `em.diel.ac_impedance` |
| `em.edyn.displacement_current` | Maxwell's displacement current | `em.electrodynamics` | `em.mag.ampere_law`, `em.diel.current_continuity` |
| `em.edyn.maxwell_differential` | Maxwell equations in differential form | `em.electrodynamics` | `em.estat.gauss_law`, `em.edyn.faraday_law`, `em.edyn.displacement_current` |
| `em.edyn.maxwell_integral` | Maxwell equations in integral form and media | `em.electrodynamics` | `em.edyn.maxwell_differential`, `em.diel.displacement_field`, `em.mag.auxiliary_field_h` |
| `em.edyn.poynting_theorem` | Poynting vector and electromagnetic energy balance | `em.electrodynamics` | `em.edyn.maxwell_differential`, `em.estat.energy_electrostatic`, `em.edyn.self_inductance` |
| `em.edyn.em_momentum` | Electromagnetic momentum and Maxwell stress tensor | `em.electrodynamics` | `em.edyn.poynting_theorem`, `mech.cons.linear_momentum` |
| `em.edyn.gauge_potentials` | Electrodynamic potentials and Lorenz gauge | `em.electrodynamics` | `em.mag.vector_potential`, `em.edyn.maxwell_differential` |
| `em.wave.wave_equation` | Electromagnetic wave equation in vacuum | `em.waves_relativity` | `em.edyn.maxwell_differential`, `ode.pde.wave` |
| `em.wave.plane_polarization` | Plane electromagnetic waves and polarization | `em.waves_relativity` | `em.wave.wave_equation`, `complex.adv.exponential` |
| `em.wave.fresnel_reflection` | Reflection, refraction and Fresnel equations | `em.waves_relativity` | `em.wave.plane_polarization`, `em.diel.boundary_conditions`, `em.mag.magnetic_boundary` |
| `em.wave.conductors_skin` | Electromagnetic waves in conductors and skin depth | `em.waves_relativity` | `em.wave.plane_polarization`, `em.diel.ohms_law_resistance` |
| `em.wave.waveguides` | Rectangular waveguides and cutoff frequencies | `em.waves_relativity` | `em.wave.conductors_skin`, `ode.boundary.eigenfunction` |
| `em.wave.resonant_cavities` | Electromagnetic resonant cavities and quality factor | `em.waves_relativity` | `em.wave.waveguides`, `mech.osc.driven_resonance` |
| `em.wave.retarded_potentials` | Retarded potentials and causal propagation | `em.waves_relativity` | `em.edyn.gauge_potentials`, `em.wave.wave_equation` |
| `em.wave.dipole_radiation` | Electric dipole radiation and Larmor formula | `em.waves_relativity` | `em.wave.retarded_potentials`, `em.edyn.poynting_theorem` |
| `em.wave.field_tensor` | Relativistic electromagnetic field tensor | `em.waves_relativity` | `em.edyn.gauge_potentials`, `mech.osc.four_momentum` |
| `em.wave.covariant_maxwell` | Covariant Maxwell equations and field invariants | `em.waves_relativity` | `em.wave.field_tensor`, `mech.osc.lorentz_kinematics` |
