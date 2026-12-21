# Wave 17 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| classical_mechanics | 50 | `mech` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `mech.kin.position_velocity` | Position, displacement and velocity in mechanics | `mech.kinematics` | `calc.deriv.concept`, `linalg.vector.concept` |
| `mech.kin.acceleration_1d` | Acceleration and constant-acceleration kinematics | `mech.kinematics` | `mech.kin.position_velocity`, `calc.integral.definite` |
| `mech.kin.projectile_motion` | Projectile motion in uniform gravity | `mech.kinematics` | `mech.kin.acceleration_1d`, `linalg.vector.add` |
| `mech.kin.circular_motion` | Uniform and nonuniform circular motion | `mech.kinematics` | `mech.kin.position_velocity`, `calc.deriv.trig` |
| `mech.kin.polar_velocity` | Velocity in polar and cylindrical coordinates | `mech.kinematics` | `mech.kin.circular_motion`, `calc.polar.slope` |
| `mech.kin.polar_acceleration` | Acceleration in polar and cylindrical coordinates | `mech.kinematics` | `mech.kin.polar_velocity`, `calc.deriv.product_rule` |
| `mech.kin.relative_velocity` | Galilean relative velocity and frames | `mech.kinematics` | `mech.kin.position_velocity`, `linalg.vector.add` |
| `mech.kin.intrinsic_coords` | Tangential and normal acceleration components | `mech.kinematics` | `mech.kin.circular_motion`, `calc.vec.curvature` |
| `mech.kin.dimensional_analysis` | Dimensional analysis and physical scaling | `mech.kinematics` | `mech.kin.acceleration_1d`, `linalg.systems.matrix` |
| `mech.kin.kinematic_constraints` | Kinematic constraints and degrees of freedom | `mech.kinematics` | `mech.kin.polar_acceleration`, `linalg.matrix.rank` |
| `mech.newt.first_law` | Inertia and Newton's first law | `mech.newtonian` | `mech.kin.relative_velocity` |
| `mech.newt.second_law` | Newton's second law and equation of motion | `mech.newtonian` | `mech.newt.first_law`, `mech.kin.acceleration_1d`, `ode.first_order.separable` |
| `mech.newt.third_law` | Action-reaction pairs and Newton's third law | `mech.newtonian` | `mech.newt.second_law` |
| `mech.newt.free_body` | Free-body diagrams and force decomposition | `mech.newtonian` | `mech.newt.second_law`, `linalg.vector.dot` |
| `mech.newt.static_kinetic_friction` | Static and kinetic dry friction | `mech.newtonian` | `mech.newt.free_body` |
| `mech.newt.fluid_drag` | Linear and quadratic fluid drag | `mech.newtonian` | `mech.newt.second_law`, `ode.first_order.linear` |
| `mech.newt.constrained_pulleys` | Atwood machines and constrained dynamics | `mech.newtonian` | `mech.newt.free_body`, `mech.kin.kinematic_constraints` |
| `mech.newt.center_of_mass` | Center of mass of particle systems | `mech.newtonian` | `mech.newt.third_law`, `calc.integral.mass_density` |
| `mech.newt.particle_systems` | Internal forces and many-particle dynamics | `mech.newtonian` | `mech.newt.center_of_mass` |
| `mech.newt.equilibrium_statics` | Static equilibrium of rigid assemblies | `mech.newtonian` | `mech.newt.free_body`, `mech.newt.particle_systems` |
| `mech.cons.work_energy` | Mechanical work and the work-energy theorem | `mech.conservation` | `mech.newt.second_law`, `calc.vec.line_integral` |
| `mech.cons.power_efficiency` | Mechanical power and energy transfer rate | `mech.conservation` | `mech.cons.work_energy` |
| `mech.cons.conservative_forces` | Conservative forces and potential energy | `mech.conservation` | `mech.cons.work_energy`, `calc.vec.conservative_test`, `calc.deriv.gradient` |
| `mech.cons.energy_conservation` | Conservation of mechanical energy and turning points | `mech.conservation` | `mech.cons.conservative_forces` |
| `mech.cons.stability_equilibria` | Equilibria and potential-energy stability | `mech.conservation` | `mech.cons.energy_conservation`, `calc.deriv.applications` |
| `mech.cons.linear_momentum` | Linear momentum and impulse | `mech.conservation` | `mech.newt.particle_systems`, `calc.integral.definite` |
| `mech.cons.elastic_collisions` | Elastic collisions in one and two dimensions | `mech.conservation` | `mech.cons.linear_momentum`, `mech.cons.energy_conservation` |
| `mech.cons.inelastic_collisions` | Inelastic collisions and restitution | `mech.conservation` | `mech.cons.linear_momentum` |
| `mech.cons.cm_frame_collisions` | Center-of-mass frame collision analysis | `mech.conservation` | `mech.cons.elastic_collisions`, `mech.newt.center_of_mass` |
| `mech.cons.rocket_equation` | Variable-mass systems and the Tsiolkovsky rocket equation | `mech.conservation` | `mech.cons.linear_momentum`, `ode.first_order.separable` |
| `mech.rot.torque_angmom` | Torque and angular momentum of a particle | `mech.rotation_gravity` | `mech.newt.second_law`, `linalg.vector.concept` |
| `mech.rot.moment_of_inertia` | Moment of inertia and parallel-axis theorem | `mech.rotation_gravity` | `mech.rot.torque_angmom`, `calc.multi.triple_integral_box` |
| `mech.rot.rolling_motion` | Rigid-body rotation and rolling without slipping | `mech.rotation_gravity` | `mech.rot.moment_of_inertia`, `mech.cons.energy_conservation` |
| `mech.rot.inertia_tensor` | Inertia tensor and principal axes | `mech.rotation_gravity` | `mech.rot.moment_of_inertia`, `linalg.eigen.diagonalization` |
| `mech.rot.euler_equations` | Euler equations for rigid-body dynamics | `mech.rotation_gravity` | `mech.rot.inertia_tensor`, `ode.adv.systems` |
| `mech.rot.noninertial_frames` | Rotating reference frames and fictitious forces | `mech.rotation_gravity` | `mech.kin.polar_acceleration`, `mech.rot.torque_angmom` |
| `mech.rot.coriolis_effects` | Coriolis deflection and Foucault motion | `mech.rotation_gravity` | `mech.rot.noninertial_frames` |
| `mech.rot.newton_gravitation` | Newtonian gravitation and Gauss's law for gravity | `mech.rotation_gravity` | `mech.cons.conservative_forces`, `calc.vec.divergence_theorem` |
| `mech.rot.central_force` | Central-force reduction and effective potential | `mech.rotation_gravity` | `mech.rot.newton_gravitation`, `mech.rot.torque_angmom` |
| `mech.rot.kepler_orbits` | Kepler's laws and orbital mechanics | `mech.rotation_gravity` | `mech.rot.central_force` |
| `mech.osc.simple_harmonic` | Simple harmonic oscillator dynamics | `mech.oscillations_analytical` | `mech.cons.stability_equilibria`, `ode.second_order.homogeneous` |
| `mech.osc.damped_oscillator` | Damped harmonic oscillators | `mech.oscillations_analytical` | `mech.osc.simple_harmonic`, `mech.newt.fluid_drag` |
| `mech.osc.driven_resonance` | Driven oscillators and resonance | `mech.oscillations_analytical` | `mech.osc.damped_oscillator`, `ode.second_order.nonhomogeneous` |
| `mech.osc.coupled_normal_modes` | Coupled oscillators and normal modes | `mech.oscillations_analytical` | `mech.osc.simple_harmonic`, `linalg.eigen.concept` |
| `mech.osc.generalized_coords` | Generalized coordinates and virtual work | `mech.oscillations_analytical` | `mech.kin.kinematic_constraints`, `mech.cons.work_energy` |
| `mech.osc.lagrangian_mechanics` | Lagrangian mechanics for physical systems | `mech.oscillations_analytical` | `mech.osc.generalized_coords`, `ode.variational.euler_lagrange` |
| `mech.osc.symmetries_cyclic` | Cyclic coordinates and physical conservation laws | `mech.oscillations_analytical` | `mech.osc.lagrangian_mechanics`, `ode.variational.noether` |
| `mech.osc.hamiltonian_phase_space` | Hamiltonian dynamics and phase space | `mech.oscillations_analytical` | `mech.osc.lagrangian_mechanics`, `ode.variational.hamilton_equations` |
| `mech.osc.lorentz_kinematics` | Special relativity and Lorentz transformations | `mech.oscillations_analytical` | `mech.kin.relative_velocity`, `linalg.matrix.mult` |
| `mech.osc.four_momentum` | Relativistic energy and four-momentum | `mech.oscillations_analytical` | `mech.osc.lorentz_kinematics`, `mech.cons.linear_momentum` |
