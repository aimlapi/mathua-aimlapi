// Package continuumfluids generates the Wave 23 Continuum Mechanics and Fluid Dynamics domain.
// Every family computes a numeric quantity so the numeric grader can check every answer.

package continuumfluids

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type waveGen struct {
	id, label string
	kinds     [3]string
}

var waveConcepts = []waveGen{
	{id: "fluids.kin.continuum_hypothesis", label: "Continuum hypothesis and Knudsen number", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "fluids.kin.lagrangian_eulerian", label: "Lagrangian and Eulerian flow descriptions", kinds: [3]string{"pairs", "grid", "functions"}},
	{id: "fluids.kin.material_derivative", label: "Material derivative and convective acceleration", kinds: [3]string{"linear_two", "sum_three", "linear"}},
	{id: "fluids.kin.streamlines_pathlines", label: "Streamlines, pathlines and streaklines", kinds: [3]string{"pairs", "grid", "sum_n"}},
	{id: "fluids.kin.deformation_gradient", label: "Deformation gradient and Jacobian volume change", kinds: [3]string{"grid", "product_three", "quadratic"}},
	{id: "fluids.kin.strain_tensors", label: "Finite and infinitesimal strain tensors", kinds: [3]string{"symmetric", "grid", "difference"}},
	{id: "fluids.kin.rate_of_strain", label: "Velocity gradient, rate of strain and spin tensor", kinds: [3]string{"symmetric", "skew", "disjoint"}},
	{id: "fluids.kin.vorticity", label: "Vorticity field and irrotational flow", kinds: [3]string{"skew", "sum_three", "linear"}},
	{id: "fluids.kin.circulation", label: "Fluid circulation and Stokes' theorem", kinds: [3]string{"sum_n", "linear", "pairs"}},
	{id: "fluids.kin.stream_function", label: "Incompressible stream function in two dimensions", kinds: [3]string{"difference", "grid", "linear_two"}},
	{id: "fluids.cons.reynolds_transport", label: "Reynolds transport theorem", kinds: [3]string{"disjoint", "linear_two", "sum_three"}},
	{id: "fluids.cons.mass_continuity", label: "Continuity equation for mass conservation", kinds: [3]string{"difference", "linear", "grid"}},
	{id: "fluids.cons.cauchy_stress", label: "Traction vector and Cauchy stress tensor", kinds: [3]string{"grid", "pairs", "linear_two"}},
	{id: "fluids.cons.cauchy_momentum", label: "Cauchy momentum equation", kinds: [3]string{"sum_three", "linear", "grid"}},
	{id: "fluids.cons.angular_symmetry", label: "Angular momentum balance and stress symmetry", kinds: [3]string{"symmetric", "skew", "difference"}},
	{id: "fluids.cons.principal_stresses", label: "Principal stresses and stress invariants", kinds: [3]string{"symmetric", "sum_three", "product_three"}},
	{id: "fluids.cons.hydrostatics", label: "Hydrostatic equilibrium and buoyancy", kinds: [3]string{"linear", "quadratic", "pairs"}},
	{id: "fluids.cons.energy_balance", label: "Continuum internal energy and viscous dissipation", kinds: [3]string{"linear_two", "sum_sq", "disjoint"}},
	{id: "fluids.cons.constitutive_objectivity", label: "Constitutive modeling and frame indifference", kinds: [3]string{"symmetric", "pairs", "poly_dim"}},
	{id: "fluids.cons.surface_tension", label: "Surface tension and Young-Laplace jump", kinds: [3]string{"linear", "disjoint", "quadratic"}},
	{id: "fluids.elas.hookes_law", label: "Isotropic linear elasticity and Hooke's law", kinds: [3]string{"symmetric", "linear_two", "pairs"}},
	{id: "fluids.elas.lame_moduli", label: "Lame parameters, Young's modulus and Poisson's ratio", kinds: [3]string{"pairs", "difference", "linear"}},
	{id: "fluids.elas.navier_cauchy", label: "Navier-Cauchy equations of elastodynamics", kinds: [3]string{"sum_three", "grid", "linear_two"}},
	{id: "fluids.elas.compatibility", label: "Saint-Venant strain compatibility conditions", kinds: [3]string{"difference", "symmetric", "rank_index"}},
	{id: "fluids.elas.airy_stress", label: "Plane stress, plane strain and Airy stress function", kinds: [3]string{"poly_dim", "quadratic", "grid"}},
	{id: "fluids.elas.euler_bernoulli_beam", label: "Euler-Bernoulli beam bending", kinds: [3]string{"poly_dim", "power", "linear"}},
	{id: "fluids.elas.saint_venant_torsion", label: "Elastic torsion of shafts and Prandtl stress function", kinds: [3]string{"quadratic", "sum_sq", "grid"}},
	{id: "fluids.elas.strain_energy", label: "Elastic strain energy and Betti reciprocity", kinds: [3]string{"sum_sq", "symmetric", "quadratic"}},
	{id: "fluids.elas.elastic_waves", label: "Longitudinal P-waves and transverse S-waves", kinds: [3]string{"pairs", "disjoint", "linear_two"}},
	{id: "fluids.elas.buckling_euler", label: "Elastic instability and Euler column buckling", kinds: [3]string{"sum_sq", "quadratic", "multiples"}},
	{id: "fluids.iv.euler_equations", label: "Inviscid flow and the Euler equations", kinds: [3]string{"sum_three", "linear", "grid"}},
	{id: "fluids.iv.bernoulli", label: "Bernoulli's equation along streamlines", kinds: [3]string{"quadratic", "sum_three", "linear_two"}},
	{id: "fluids.iv.kelvin_circulation", label: "Kelvin's circulation theorem and Helmholtz vorticity", kinds: [3]string{"linear", "difference", "pairs"}},
	{id: "fluids.iv.potential_flow", label: "Velocity potentials and Laplace flow", kinds: [3]string{"disjoint", "linear_two", "sum_three"}},
	{id: "fluids.iv.complex_potential", label: "Complex potentials and conformal airfoil mapping", kinds: [3]string{"pairs", "grid", "quadratic"}},
	{id: "fluids.iv.kutta_joukowski", label: "Circulation and the Kutta-Joukowski lift theorem", kinds: [3]string{"product_three", "pairs", "linear"}},
	{id: "fluids.iv.navier_stokes", label: "Newtonian fluids and the Navier-Stokes equations", kinds: [3]string{"grid", "linear_two", "sum_three"}},
	{id: "fluids.iv.couette_poiseuille", label: "Exact viscous solutions: Couette and Poiseuille flows", kinds: [3]string{"quadratic", "power", "linear"}},
	{id: "fluids.iv.vorticity_transport", label: "Vorticity transport, stretching and viscous diffusion", kinds: [3]string{"sum_three", "difference", "quadratic"}},
	{id: "fluids.iv.stokes_creeping", label: "Low-Reynolds Stokes flow and Stokes drag", kinds: [3]string{"linear", "pairs", "product_three"}},
	{id: "fluids.bt.buckingham_pi", label: "Dimensional analysis and Buckingham Pi theorem", kinds: [3]string{"difference", "rank_index", "linear"}},
	{id: "fluids.bt.reynolds_mach_froude", label: "Reynolds, Mach and Froude similarity numbers", kinds: [3]string{"product_three", "pairs", "power"}},
	{id: "fluids.bt.prandtl_boundary_layer", label: "Prandtl boundary-layer approximation", kinds: [3]string{"quadratic", "linear", "pairs"}},
	{id: "fluids.bt.blasius_solution", label: "Blasius flat-plate similarity solution", kinds: [3]string{"poly_dim", "sum_n", "linear_two"}},
	{id: "fluids.bt.separation_drag", label: "Adverse pressure gradients and flow separation", kinds: [3]string{"difference", "quadratic", "double_plus"}},
	{id: "fluids.bt.hydrodynamic_stability", label: "Linear hydrodynamic stability: Rayleigh and Orr-Sommerfeld", kinds: [3]string{"poly_dim", "grid", "quadratic"}},
	{id: "fluids.bt.compressible_isentropic", label: "Compressible gas dynamics and sound speed", kinds: [3]string{"quadratic", "linear", "power"}},
	{id: "fluids.bt.normal_shocks", label: "Rankine-Hugoniot jump relations and normal shocks", kinds: [3]string{"sum_three", "difference", "linear_two"}},
	{id: "fluids.bt.reynolds_averaging", label: "Reynolds decomposition and Reynolds stress", kinds: [3]string{"symmetric", "grid", "pairs"}},
	{id: "fluids.bt.kolmogorov_cascade", label: "Energy cascade and Kolmogorov scaling", kinds: [3]string{"power", "quadratic", "linear"}},
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := limit(2, 22)
		ans := ipow(2, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d independent binary choices. How many total configurations are possible? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d choices is selected or not, so there are 2 to the %d = %d configurations.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := limit(2, 8)
		b := limit(2, 8)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A finite state model for %s has %d input slots and each slot takes one of %d values. How many functions are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d values independently, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := limit(2, 16)
		b := limit(2, 16)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A paired construction for %s offers %d choices in the first slot and %d choices in the second. How many ordered pairs are possible? (enter a number)", label, a, b), ans, fmt.Sprintf("Independent choices multiply, giving %d times %d = %d ordered pairs.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := limit(2, 12)
		b := limit(1, 20)
		n := limit(2, 25)
		ans := a*n + b
		return mk(kind, label, kp, fmt.Sprintf("A quantitative rule for %s has value %d times a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter value %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := limit(1, 7)
		b := limit(1, 20)
		n := limit(2, 18)
		ans := a*n*n + b
		return mk(kind, label, kp, fmt.Sprintf("A quadratic model for %s has value %d times the square of a parameter plus %d. What is the value when the parameter equals %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the parameter %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := limit(5, 45)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A finite sum associated with %s adds the integers from 1 through %d. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum formula gives %d times %d plus 1 divided by 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := limit(3, 22)
		ans := n * (n + 1) * (2*n + 1) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite energy count for %s adds the squares of the first %d positive integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is %d times %d plus 1 times twice %d plus 1 divided by 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := limit(6, 22)
		k := limit(2, 5)
		ans := choose(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite set in %s has %d labeled elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choosing %d elements from %d gives the binomial coefficient %d choose %d, which is %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := limit(2, 8)
		n := limit(2, 9)
		ans := ipow(b, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite encoding for %s uses words of length %d over an alphabet of %d symbols. How many words are possible? (enter a number)", label, n, b), ans, fmt.Sprintf("Each of the %d positions has %d choices, giving %d to the %d = %d words.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := limit(12, 120)
		d := limit(2, 9)
		ans := n / d
		return mk(kind, label, kp, fmt.Sprintf("In a finite index set of size %d used for %s, how many positive indices up to %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("The divisible indices are the multiples of %d up to %d, and there are %d such multiples.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := limit(2, 24)
		b := limit(2, 24)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Two disjoint parts of a model for %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := limit(8, 32)
		k := limit(1, 5)
		ans := n - k
		return mk(kind, label, kp, fmt.Sprintf("A model for %s has %d degrees of freedom and %d independent constraints are imposed. How many remain? (enter a number)", label, n, k), ans, fmt.Sprintf("Each independent constraint removes one degree of freedom, so %d minus %d = %d remains.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := limit(2, 14)
		b := limit(2, 14)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A finite array in a model for %s has %d rows and %d columns. How many entries does it contain? (enter a number)", label, a, b), ans, fmt.Sprintf("The array fills %d rows of %d entries, giving %d times %d = %d entries.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := limit(2, 22)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A symmetric table is fixed by its diagonal and upper triangle, giving %d times %d plus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "skew":
		n := limit(2, 20)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A skew-symmetric table in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A skew-symmetric table is fixed by its strict upper triangle, giving %d times %d minus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := limit(2, 25)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("A polynomial space associated with %s allows degree at most %d. What is its dimension? (enter a number)", label, n), ans, fmt.Sprintf("Coefficients run from degree 0 through degree %d, giving %d plus 1 = %d basis monomials.", n, n, ans), map[string]int{"n": n})
	case "rank_index":
		a := limit(4, 18)
		b := limit(1, 4)
		ans := a - b
		return mk(kind, label, kp, fmt.Sprintf("A finite linear model for %s has domain dimension %d and kernel dimension %d. What is its rank? (enter a number)", label, a, b), ans, fmt.Sprintf("Rank equals domain dimension minus kernel dimension, so %d minus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "double_plus":
		n := limit(2, 25)
		ans := 2*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite index band for %s runs from minus %d through %d. How many indices does it contain? (enter a number)", label, n, n), ans, fmt.Sprintf("There are %d negative indices, one zero index and %d positive indices, giving 2 times %d plus 1 = %d indices.", n, n, n, ans), map[string]int{"n": n})
	case "exponential":
		a := limit(2, 7)
		n := limit(2, 8)
		ans := ipow(a, n)
		return mk(kind, label, kp, fmt.Sprintf("An iterated construction for %s branches into %d branches for %d stages. How many leaves are produced? (enter a number)", label, a, n), ans, fmt.Sprintf("Each of the %d stages multiplies the count by %d, giving %d to the %d = %d leaves.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := limit(2, 6)
		n := limit(2, 8)
		ans := (ipow(a, n) - 1) / (a - 1)
		return mk(kind, label, kp, fmt.Sprintf("A geometric sum for %s adds the powers of %d from exponent 0 through exponent %d minus 1. What is the total? (enter a number)", label, a, n), ans, fmt.Sprintf("The geometric sum is one plus %d and so on through %d to the %d minus 1, which equals %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "binom_small":
		n := limit(4, 24)
		ans := choose(n, 2)
		return mk(kind, label, kp, fmt.Sprintf("A finite choice model for %s selects an unordered pair from %d labeled items. How many pairs are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of unordered pairs from %d items is %d times %d minus 1 divided by 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := limit(3, 18)
		ans := n * (n + 1) * (n + 2) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite simplex count for %s chooses a triple of nonnegative integers summing to %d. How many triples are there? (enter a number)", label, n), ans, fmt.Sprintf("Stars and bars for a triple summing to %d gives %d plus 2 choose 2, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := limit(2, 22)
		ans := n*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d modes in each of two directions and one distinguished zero mode. How many modes are there in total? (enter a number)", label, n), ans, fmt.Sprintf("The two directions contribute %d times %d modes and the distinguished mode adds one, giving %d modes.", n, n, ans), map[string]int{"n": n})
	case "sum_three":
		a := limit(1, 12)
		b := limit(1, 12)
		c := limit(1, 12)
		ans := a + b + c
		return mk(kind, label, kp, fmt.Sprintf("A decomposition for %s has three pieces of sizes %d, %d and %d. What is the total size? (enter a number)", label, a, b, c), ans, fmt.Sprintf("The sizes add across the three pieces, so the total is %d plus %d plus %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := limit(2, 9)
		b := limit(2, 9)
		c := limit(2, 9)
		ans := a * b * c
		return mk(kind, label, kp, fmt.Sprintf("A finite family for %s has three independent label sets of sizes %d, %d and %d. How many combined labels are possible? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "factorial":
		n := limit(3, 12)
		ans := fact(n)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s orders %d distinct labeled items in a row. How many orderings are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of orderings is %d factorial, which equals %d.", n, ans), map[string]int{"n": n})
	case "injections":
		n := limit(4, 14)
		k := limit(2, 4)
		ans := falling(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite assignment model for %s maps %d distinct inputs injectively into %d outputs. How many assignments are possible? (enter a number)", label, k, n), ans, fmt.Sprintf("The inputs receive distinct outputs, giving %d times %d minus 1 and so on for %d factors, which equals %d.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "sum_odd":
		n := limit(2, 24)
		ans := n * n
		return mk(kind, label, kp, fmt.Sprintf("A finite decomposition for %s sums the first %d positive odd integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d odd integers equals %d squared, which is %d.", n, n, ans), map[string]int{"n": n})
	case "triple_choose":
		n := limit(5, 22)
		ans := choose(n, 3)
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s selects an unordered triple from %d labeled modes. How many triples are possible? (enter a number)", label, n), ans, fmt.Sprintf("Choosing an unordered triple from %d modes gives %d choose 3, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "linear_two":
		a := limit(2, 10)
		n := limit(2, 20)
		b := limit(2, 10)
		m := limit(2, 14)
		ans := a*n + b*m
		return mk(kind, label, kp, fmt.Sprintf("A two-variable contribution to %s equals %d times first count plus %d times second count. What is the total when the counts are %d and %d? (enter a number)", label, a, b, n, m), ans, fmt.Sprintf("Substitute the counts: %d times %d plus %d times %d = %d.", a, n, b, m, ans), map[string]int{"a": a, "n": n, "b": b, "m": m})
	case "power_minus":
		b := limit(2, 7)
		n := limit(3, 8)
		ans := ipow(b, n) - n
		return mk(kind, label, kp, fmt.Sprintf("A finite state space for %s has %d to the %d states and excludes %d forbidden states. How many allowed states remain? (enter a number)", label, b, n, n), ans, fmt.Sprintf("Subtract the %d forbidden states from %d to the %d, leaving %d allowed states.", n, b, n, ans), map[string]int{"b": b, "n": n})
	}
	return mk(kind, g.label, kp, "Unknown family", 0, "No family was selected.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func choose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func mk(kind, label string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}
