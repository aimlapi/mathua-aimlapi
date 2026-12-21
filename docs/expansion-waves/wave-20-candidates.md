# Wave 20 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| quantum_mechanics | 50 | `qm` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `qm.wave.traveling_waves` | Traveling waves and the linear wave equation | `qm.waves_optics` | `mech.osc.simple_harmonic`, `ode.pde.wave` |
| `qm.wave.standing_waves` | Standing waves and boundary harmonics | `qm.waves_optics` | `qm.wave.traveling_waves`, `ode.boundary.eigenfunction` |
| `qm.wave.superposition_beats` | Wave superposition and beat frequencies | `qm.waves_optics` | `qm.wave.traveling_waves` |
| `qm.wave.doppler_effect` | Acoustic and relativistic Doppler shifts | `qm.waves_optics` | `qm.wave.traveling_waves`, `mech.osc.lorentz_kinematics` |
| `qm.wave.phase_group_velocity` | Dispersion relations, phase velocity and group velocity | `qm.waves_optics` | `qm.wave.superposition_beats`, `calc.deriv.concept` |
| `qm.wave.geometric_optics` | Fermat's principle, mirrors and thin lenses | `qm.waves_optics` | `em.wave.fresnel_reflection` |
| `qm.wave.double_slit` | Coherence and Young's double-slit interference | `qm.waves_optics` | `qm.wave.superposition_beats`, `em.wave.plane_polarization` |
| `qm.wave.thin_films` | Thin-film interference and phase shifts | `qm.waves_optics` | `qm.wave.double_slit`, `em.wave.fresnel_reflection` |
| `qm.wave.fraunhofer_diffraction` | Single-slit and grating Fraunhofer diffraction | `qm.waves_optics` | `qm.wave.double_slit`, `ode.transforms.fourier` |
| `qm.wave.rayleigh_resolution` | Circular apertures and the Rayleigh resolution criterion | `qm.waves_optics` | `qm.wave.fraunhofer_diffraction` |
| `qm.found.photoelectric` | Quanta of light and the photoelectric effect | `qm.foundations` | `thermo.qstat.planck_blackbody`, `mech.cons.energy_conservation` |
| `qm.found.compton_scattering` | Compton scattering and photon momentum | `qm.foundations` | `qm.found.photoelectric`, `mech.osc.four_momentum` |
| `qm.found.de_broglie` | de Broglie matter waves and electron diffraction | `qm.foundations` | `qm.found.compton_scattering`, `qm.wave.double_slit` |
| `qm.found.wave_packets` | Gaussian wave packets and dispersion | `qm.foundations` | `qm.found.de_broglie`, `qm.wave.phase_group_velocity`, `ode.transforms.fourier` |
| `qm.found.heisenberg_uncertainty` | Heisenberg position-momentum uncertainty relation | `qm.foundations` | `qm.found.wave_packets`, `stat.adv.variance` |
| `qm.found.born_rule` | Wavefunctions and the Born probability interpretation | `qm.foundations` | `qm.found.wave_packets`, `complex.ops.modulus` |
| `qm.found.tdse` | Time-dependent Schrodinger equation | `qm.foundations` | `qm.found.born_rule`, `ode.pde.heat`, `complex.adv.exponential` |
| `qm.found.tise_stationary` | Stationary states and the time-independent Schrodinger equation | `qm.foundations` | `qm.found.tdse`, `linalg.eigen.concept` |
| `qm.found.probability_current` | Probability current and local conservation | `qm.foundations` | `qm.found.tdse`, `em.diel.current_continuity` |
| `qm.found.ehrenfest` | Expectation values and Ehrenfest's theorem | `qm.foundations` | `qm.found.tise_stationary`, `mech.newt.second_law` |
| `qm.oned.infinite_well` | Infinite square well and quantized energies | `qm.one_d` | `qm.found.tise_stationary`, `qm.wave.standing_waves` |
| `qm.oned.finite_well` | Finite square well and bound-state parity | `qm.one_d` | `qm.oned.infinite_well` |
| `qm.oned.step_potential` | Step potentials, reflection and transmission | `qm.one_d` | `qm.found.probability_current`, `qm.oned.finite_well` |
| `qm.oned.tunneling` | Potential barriers and quantum tunneling | `qm.one_d` | `qm.oned.step_potential` |
| `qm.oned.delta_potential` | Delta-function well and barrier potentials | `qm.one_d` | `qm.oned.finite_well`, `qm.found.probability_current` |
| `qm.oned.qho_analytic` | Quantum harmonic oscillator analytic eigenfunctions | `qm.one_d` | `qm.oned.infinite_well`, `mech.osc.simple_harmonic` |
| `qm.oned.qho_ladder` | Creation and annihilation ladder operators | `qm.one_d` | `qm.oned.qho_analytic` |
| `qm.oned.coherent_states` | Coherent states of the harmonic oscillator | `qm.one_d` | `qm.oned.qho_ladder` |
| `qm.oned.scattering_matrix` | One-dimensional scattering and transfer matrices | `qm.one_d` | `qm.oned.tunneling`, `linalg.matrix.mult` |
| `qm.oned.double_well` | Double-well tunneling and level splitting | `qm.one_d` | `qm.oned.tunneling`, `qm.oned.finite_well` |
| `qm.form.dirac_braket` | Hilbert space and Dirac bra-ket notation | `qm.formalism_3d` | `qm.found.tise_stationary`, `linalg.inner_product` |
| `qm.form.hermitian_observables` | Hermitian operators and spectral measurement | `qm.formalism_3d` | `qm.form.dirac_braket`, `linalg.eigen.diagonalization` |
| `qm.form.commutators_uncertainty` | Commutators and generalized uncertainty | `qm.formalism_3d` | `qm.form.hermitian_observables`, `qm.found.heisenberg_uncertainty` |
| `qm.form.time_evolution` | Unitary time evolution and Heisenberg picture | `qm.formalism_3d` | `qm.form.commutators_uncertainty`, `qm.found.tdse` |
| `qm.form.orbital_angmom` | Orbital angular momentum algebra | `qm.formalism_3d` | `qm.form.commutators_uncertainty`, `mech.rot.torque_angmom` |
| `qm.form.spherical_harmonics` | Spherical harmonics and angular wavefunctions | `qm.formalism_3d` | `qm.form.orbital_angmom`, `ode.pde.spherical_harmonics` |
| `qm.form.central_potentials` | Radial Schrodinger equation in central potentials | `qm.formalism_3d` | `qm.form.spherical_harmonics`, `mech.rot.central_force` |
| `qm.form.hydrogen_spectrum` | Hydrogen atom energy spectrum and degeneracy | `qm.formalism_3d` | `qm.form.central_potentials`, `em.estat.electric_potential` |
| `qm.form.hydrogen_wavefunctions` | Hydrogen radial wavefunctions and orbital nodes | `qm.formalism_3d` | `qm.form.hydrogen_spectrum` |
| `qm.form.landau_levels` | Charged particle in a magnetic field and Landau levels | `qm.formalism_3d` | `qm.oned.qho_ladder`, `em.mag.vector_potential` |
| `qm.spin.spin_pauli` | Electron spin-half and Pauli matrices | `qm.spin_approx` | `qm.form.orbital_angmom` |
| `qm.spin.stern_gerlach` | Stern-Gerlach quantization and sequential measurement | `qm.spin_approx` | `qm.spin.spin_pauli`, `em.mag.magnetic_dipoles` |
| `qm.spin.addition_angmom` | Addition of angular momentum and Clebsch-Gordan series | `qm.spin_approx` | `qm.spin.spin_pauli`, `qm.form.orbital_angmom` |
| `qm.spin.identical_particles` | Identical particles, bosons, fermions and Pauli exclusion | `qm.spin_approx` | `qm.spin.addition_angmom`, `thermo.qstat.quantum_occupations` |
| `qm.spin.perturbation_nondeg` | Time-independent nondegenerate perturbation theory | `qm.spin_approx` | `qm.form.hermitian_observables`, `calc.series.power` |
| `qm.spin.perturbation_deg` | Degenerate perturbation theory and fine structure | `qm.spin_approx` | `qm.spin.perturbation_nondeg`, `qm.form.hydrogen_spectrum` |
| `qm.spin.variational_principle` | Rayleigh-Ritz variational principle | `qm.spin_approx` | `qm.form.hermitian_observables`, `calc.deriv.optimization` |
| `qm.spin.wkb_approximation` | WKB semiclassical approximation and quantization | `qm.spin_approx` | `qm.oned.tunneling`, `ode.asymptotic.wkb` |
| `qm.spin.fermi_golden_rule` | Time-dependent perturbations and Fermi's golden rule | `qm.spin_approx` | `qm.form.time_evolution`, `thermo.qstat.density_of_states` |
| `qm.spin.entanglement_bell` | Quantum entanglement and Bell inequalities | `qm.spin_approx` | `qm.spin.stern_gerlach`, `qm.spin.addition_angmom` |
