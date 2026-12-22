# Wave 23 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| continuum_fluid_mechanics | 50 | `fluids` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `fluids.kin.continuum_hypothesis` | Continuum hypothesis and Knudsen number | `fluids.kinematics` | `thermo.kin.mean_free_path`, `mech.kin.dimensional_analysis` |
| `fluids.kin.lagrangian_eulerian` | Lagrangian and Eulerian flow descriptions | `fluids.kinematics` | `fluids.kin.continuum_hypothesis`, `mech.kin.position_velocity` |
| `fluids.kin.material_derivative` | Material derivative and convective acceleration | `fluids.kinematics` | `fluids.kin.lagrangian_eulerian`, `calc.deriv.chain_multi` |
| `fluids.kin.streamlines_pathlines` | Streamlines, pathlines and streaklines | `fluids.kinematics` | `fluids.kin.lagrangian_eulerian`, `ode.basics.concept` |
| `fluids.kin.deformation_gradient` | Deformation gradient and Jacobian volume change | `fluids.kinematics` | `fluids.kin.lagrangian_eulerian`, `calc.deriv.jacobian` |
| `fluids.kin.strain_tensors` | Finite and infinitesimal strain tensors | `fluids.kinematics` | `fluids.kin.deformation_gradient`, `linalg.matrix.mult` |
| `fluids.kin.rate_of_strain` | Velocity gradient, rate of strain and spin tensor | `fluids.kinematics` | `fluids.kin.material_derivative`, `fluids.kin.strain_tensors` |
| `fluids.kin.vorticity` | Vorticity field and irrotational flow | `fluids.kinematics` | `fluids.kin.rate_of_strain`, `calc.vec.curl` |
| `fluids.kin.circulation` | Fluid circulation and Stokes' theorem | `fluids.kinematics` | `fluids.kin.vorticity`, `calc.vec.greens_theorem` |
| `fluids.kin.stream_function` | Incompressible stream function in two dimensions | `fluids.kinematics` | `fluids.kin.streamlines_pathlines`, `calc.vec.divergence` |
| `fluids.cons.reynolds_transport` | Reynolds transport theorem | `fluids.conservation` | `fluids.kin.material_derivative`, `calc.vec.divergence_theorem` |
| `fluids.cons.mass_continuity` | Continuity equation for mass conservation | `fluids.conservation` | `fluids.cons.reynolds_transport` |
| `fluids.cons.cauchy_stress` | Traction vector and Cauchy stress tensor | `fluids.conservation` | `fluids.cons.reynolds_transport`, `mech.newt.free_body` |
| `fluids.cons.cauchy_momentum` | Cauchy momentum equation | `fluids.conservation` | `fluids.cons.cauchy_stress`, `mech.cons.linear_momentum` |
| `fluids.cons.angular_symmetry` | Angular momentum balance and stress symmetry | `fluids.conservation` | `fluids.cons.cauchy_momentum`, `mech.rot.torque_angmom` |
| `fluids.cons.principal_stresses` | Principal stresses and stress invariants | `fluids.conservation` | `fluids.cons.angular_symmetry`, `linalg.eigen.diagonalization` |
| `fluids.cons.hydrostatics` | Hydrostatic equilibrium and buoyancy | `fluids.conservation` | `fluids.cons.cauchy_momentum` |
| `fluids.cons.energy_balance` | Continuum internal energy and viscous dissipation | `fluids.conservation` | `fluids.cons.cauchy_momentum`, `thermo.laws.heat_first_law` |
| `fluids.cons.constitutive_objectivity` | Constitutive modeling and frame indifference | `fluids.conservation` | `fluids.cons.angular_symmetry`, `fluids.kin.rate_of_strain` |
| `fluids.cons.surface_tension` | Surface tension and Young-Laplace jump | `fluids.conservation` | `fluids.cons.hydrostatics`, `calc.vec.curvature` |
| `fluids.elas.hookes_law` | Isotropic linear elasticity and Hooke's law | `fluids.elasticity` | `fluids.cons.constitutive_objectivity`, `fluids.kin.strain_tensors` |
| `fluids.elas.lame_moduli` | Lame parameters, Young's modulus and Poisson's ratio | `fluids.elasticity` | `fluids.elas.hookes_law` |
| `fluids.elas.navier_cauchy` | Navier-Cauchy equations of elastodynamics | `fluids.elasticity` | `fluids.elas.lame_moduli`, `fluids.cons.cauchy_momentum` |
| `fluids.elas.compatibility` | Saint-Venant strain compatibility conditions | `fluids.elasticity` | `fluids.kin.strain_tensors`, `fluids.elas.navier_cauchy` |
| `fluids.elas.airy_stress` | Plane stress, plane strain and Airy stress function | `fluids.elasticity` | `fluids.elas.compatibility` |
| `fluids.elas.euler_bernoulli_beam` | Euler-Bernoulli beam bending | `fluids.elasticity` | `fluids.elas.lame_moduli`, `ode.boundary_value` |
| `fluids.elas.saint_venant_torsion` | Elastic torsion of shafts and Prandtl stress function | `fluids.elasticity` | `fluids.elas.airy_stress`, `ode.pde.laplace_eq` |
| `fluids.elas.strain_energy` | Elastic strain energy and Betti reciprocity | `fluids.elasticity` | `fluids.elas.hookes_law`, `mech.cons.work_energy` |
| `fluids.elas.elastic_waves` | Longitudinal P-waves and transverse S-waves | `fluids.elasticity` | `fluids.elas.navier_cauchy`, `ode.pde.wave` |
| `fluids.elas.buckling_euler` | Elastic instability and Euler column buckling | `fluids.elasticity` | `fluids.elas.euler_bernoulli_beam`, `ode.boundary.eigenfunction` |
| `fluids.iv.euler_equations` | Inviscid flow and the Euler equations | `fluids.inviscid_viscous` | `fluids.cons.cauchy_momentum`, `fluids.cons.mass_continuity` |
| `fluids.iv.bernoulli` | Bernoulli's equation along streamlines | `fluids.inviscid_viscous` | `fluids.iv.euler_equations`, `mech.cons.energy_conservation` |
| `fluids.iv.kelvin_circulation` | Kelvin's circulation theorem and Helmholtz vorticity | `fluids.inviscid_viscous` | `fluids.iv.euler_equations`, `fluids.kin.circulation` |
| `fluids.iv.potential_flow` | Velocity potentials and Laplace flow | `fluids.inviscid_viscous` | `fluids.iv.kelvin_circulation`, `ode.pde.laplace_eq` |
| `fluids.iv.complex_potential` | Complex potentials and conformal airfoil mapping | `fluids.inviscid_viscous` | `fluids.iv.potential_flow`, `complex.adv.conformal` |
| `fluids.iv.kutta_joukowski` | Circulation and the Kutta-Joukowski lift theorem | `fluids.inviscid_viscous` | `fluids.iv.complex_potential`, `complex.adv.residue` |
| `fluids.iv.navier_stokes` | Newtonian fluids and the Navier-Stokes equations | `fluids.inviscid_viscous` | `fluids.cons.constitutive_objectivity`, `fluids.iv.euler_equations` |
| `fluids.iv.couette_poiseuille` | Exact viscous solutions: Couette and Poiseuille flows | `fluids.inviscid_viscous` | `fluids.iv.navier_stokes` |
| `fluids.iv.vorticity_transport` | Vorticity transport, stretching and viscous diffusion | `fluids.inviscid_viscous` | `fluids.iv.navier_stokes`, `fluids.kin.vorticity` |
| `fluids.iv.stokes_creeping` | Low-Reynolds Stokes flow and Stokes drag | `fluids.inviscid_viscous` | `fluids.iv.navier_stokes` |
| `fluids.bt.buckingham_pi` | Dimensional analysis and Buckingham Pi theorem | `fluids.boundary_turbulence` | `mech.kin.dimensional_analysis`, `fluids.iv.navier_stokes` |
| `fluids.bt.reynolds_mach_froude` | Reynolds, Mach and Froude similarity numbers | `fluids.boundary_turbulence` | `fluids.bt.buckingham_pi` |
| `fluids.bt.prandtl_boundary_layer` | Prandtl boundary-layer approximation | `fluids.boundary_turbulence` | `fluids.bt.reynolds_mach_froude`, `ode.asymptotic.boundary_layer` |
| `fluids.bt.blasius_solution` | Blasius flat-plate similarity solution | `fluids.boundary_turbulence` | `fluids.bt.prandtl_boundary_layer` |
| `fluids.bt.separation_drag` | Adverse pressure gradients and flow separation | `fluids.boundary_turbulence` | `fluids.bt.blasius_solution` |
| `fluids.bt.hydrodynamic_stability` | Linear hydrodynamic stability: Rayleigh and Orr-Sommerfeld | `fluids.boundary_turbulence` | `fluids.iv.navier_stokes`, `ode.stability` |
| `fluids.bt.compressible_isentropic` | Compressible gas dynamics and sound speed | `fluids.boundary_turbulence` | `fluids.iv.euler_equations`, `thermo.laws.adiabatic_process` |
| `fluids.bt.normal_shocks` | Rankine-Hugoniot jump relations and normal shocks | `fluids.boundary_turbulence` | `fluids.bt.compressible_isentropic`, `thermo.ent.second_law` |
| `fluids.bt.reynolds_averaging` | Reynolds decomposition and Reynolds stress | `fluids.boundary_turbulence` | `fluids.iv.navier_stokes`, `stat.adv.covariance` |
| `fluids.bt.kolmogorov_cascade` | Energy cascade and Kolmogorov scaling | `fluids.boundary_turbulence` | `fluids.bt.reynolds_averaging`, `fluids.bt.buckingham_pi` |
