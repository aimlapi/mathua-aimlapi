# Wave 12 candidate ledger

Status: implemented on 2026-12-21.

Wave 12 adds 50 concepts in the `logic` domain and the `logic` course. Every id was checked
against the existing corpus before installation. The first ten form the pilot review order.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| logic | university | 50 | 50 | +0 | `logic` |
| **Total** | | | | **+0** | |

## Subdomains

| Subdomain | Concepts |
|---|---:|
| `logic.computability_types` | 10 |
| `logic.first_order` | 10 |
| `logic.model_theory` | 10 |
| `logic.proof_theory` | 10 |
| `logic.set_theory` | 10 |

## Candidate concepts

### `logic.computability_types`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `logic.computability_types.recursive_functions` | Recursive and computable functions | `discrete.automata.turing`, `discrete.proof.induction` | linear_eval, sum_range, quadratic_eval |
| `logic.computability_types.turing_machines` | Turing machines and computability | `discrete.automata.turing`, `logic.computability_types.recursive_functions` | tree_leaves, binary_strings, linear_eval |
| `logic.computability_types.halting_problem` | Halting problem undecidability | `logic.computability_types.turing_machines`, `discrete.proof.diagonal` | subsets, tree_leaves, binary_strings |
| `logic.computability_types.rice_theorem` | Rice theorem | `logic.computability_types.halting_problem` | choose, subsets, truth_assignments |
| `logic.computability_types.turing_degrees` | Turing degrees | `logic.computability_types.halting_problem`, `discrete.sets.countable` | injections, binary_strings, functions |
| `logic.computability_types.arithmetical_hierarchy` | Arithmetical hierarchy | `logic.computability_types.recursive_functions`, `discrete.logic.predicates` | formula_nodes, truth_assignments, conjunction_models |
| `logic.computability_types.lambda_untyped` | Untyped lambda calculus | `logic.computability_types.recursive_functions` | linear_eval, formula_nodes, binary_strings |
| `logic.computability_types.lambda_typed` | Simply typed lambda calculus | `logic.computability_types.lambda_untyped`, `discrete.proof.constructive` | type_cardinality, functions, injections |
| `logic.computability_types.curry_howard` | Curry-Howard correspondence | `logic.computability_types.lambda_typed`, `discrete.proof.constructive` | proof_nodes, formula_nodes, type_cardinality |
| `logic.computability_types.dependent_types` | Dependent types and proof assistants | `logic.computability_types.curry_howard`, `logic.computability_types.lambda_typed` | vector_count, type_cardinality, functions |

### `logic.first_order`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `logic.first_order.syntax` | Syntax of first-order logic | `discrete.logic.predicates` | free_variables, formula_nodes, binary_strings |
| `logic.first_order.structures` | Structures and interpretations | `logic.first_order.syntax`, `discrete.sets.relations` | functions, binary_relations, ordered_pairs |
| `logic.first_order.assignments` | Variable assignments | `logic.first_order.structures` | functions, subsets, ordered_pairs |
| `logic.first_order.satisfaction` | Tarski satisfaction and truth | `logic.first_order.assignments`, `discrete.logic.quantifiers` | implication_models, conjunction_models, truth_assignments |
| `logic.first_order.consequence` | Validity and semantic consequence | `logic.first_order.satisfaction`, `discrete.logic.satisfiability` | truth_assignments, implication_models, conjunction_models |
| `logic.first_order.soundness` | Soundness of proof systems | `logic.first_order.consequence`, `discrete.proof.cases` | proof_nodes, formula_nodes, truth_assignments |
| `logic.first_order.completeness` | Godel completeness theorem | `logic.first_order.soundness`, `discrete.proof.contradiction` | truth_assignments, subsets, choose |
| `logic.first_order.compactness` | Compactness theorem | `logic.first_order.completeness`, `ra.order.completeness` | choose, subsets, sum_range |
| `logic.first_order.lowenheim` | Lowenheim-Skolem theorem | `logic.first_order.satisfaction`, `ra.order.countable`, `discrete.proof.cases` | binary_relations, subsets, functions |
| `logic.first_order.ultraproduct` | Ultraproducts and Los theorem | `logic.first_order.compactness`, `ra.order.zorn` | ordered_pairs, functions, choice_functions |

### `logic.model_theory`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `logic.model_theory.elem_equivalence` | Elementary equivalence | `logic.first_order.satisfaction`, `logic.first_order.consequence` | binary_relations, binary_strings, truth_assignments |
| `logic.model_theory.embeddings` | Elementary embeddings and substructures | `logic.first_order.structures`, `logic.model_theory.elem_equivalence` | injections, ordered_pairs, choose |
| `logic.model_theory.quantifier_elim` | Quantifier elimination | `logic.first_order.consequence`, `logic.model_theory.elem_equivalence` | truth_assignments, conjunction_models, implication_models |
| `logic.model_theory.back_and_forth` | Back-and-forth method | `logic.model_theory.embeddings`, `discrete.sets.relations` | injections, ordered_pairs, functions |
| `logic.model_theory.categoricity` | Categoricity in cardinalities | `logic.model_theory.elem_equivalence`, `discrete.sets.countable` | factorial, choose, binary_relations |
| `logic.model_theory.types` | Types and type spaces | `logic.model_theory.quantifier_elim`, `discrete.sets.relations` | truth_assignments, subsets, choose |
| `logic.model_theory.saturated` | Saturated models | `logic.model_theory.types`, `logic.first_order.compactness` | functions, injections, subsets |
| `logic.model_theory.ominality` | O-minimal structures | `logic.model_theory.quantifier_elim`, `ra.order.completeness` | divisible_count, sum_range, choose |
| `logic.model_theory.definable_sets` | Definable sets | `logic.first_order.satisfaction`, `logic.model_theory.quantifier_elim` | subsets, truth_assignments, binary_relations |
| `logic.model_theory.decidable_theory` | Decidable and complete theories | `logic.first_order.completeness`, `discrete.automata.decidability` | binary_strings, truth_assignments, proof_nodes |

### `logic.proof_theory`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `logic.proof_theory.natural_deduction` | Natural deduction | `discrete.proof.cases` | proof_nodes, formula_nodes, sum_range |
| `logic.proof_theory.sequent_calculus` | Sequent calculus | `logic.proof_theory.natural_deduction` | tree_leaves, proof_nodes, formula_nodes |
| `logic.proof_theory.cut_elimination` | Cut elimination | `logic.proof_theory.sequent_calculus` | tree_leaves, binary_strings, proof_nodes |
| `logic.proof_theory.peano_axioms` | Peano axioms | `discrete.proof.induction` | linear_eval, sum_range, ordinal_sum |
| `logic.proof_theory.representability` | Representability of recursive functions | `logic.proof_theory.peano_axioms`, `discrete.automata.turing` | godel_pair, formula_nodes, proof_nodes |
| `logic.proof_theory.godel_numbering` | Godel numbering and diagonalization | `logic.proof_theory.representability`, `discrete.automata.turing` | godel_pair, binary_strings, factorial |
| `logic.proof_theory.first_incompleteness` | Godel first incompleteness theorem | `logic.proof_theory.godel_numbering`, `discrete.proof.diagonal` | binary_strings, truth_assignments, formula_nodes |
| `logic.proof_theory.second_incompleteness` | Godel second incompleteness theorem | `logic.proof_theory.first_incompleteness` | proof_nodes, tree_leaves, godel_pair |
| `logic.proof_theory.tarski_undefinability` | Tarski undefinability theorem | `logic.proof_theory.godel_numbering`, `discrete.proof.diagonal` | truth_assignments, choose, subsets |
| `logic.proof_theory.lob_theorem` | Lob theorem | `logic.proof_theory.first_incompleteness` | proof_nodes, tree_leaves, formula_nodes |

### `logic.set_theory`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `logic.set_theory.zfc_axioms` | ZFC axioms | `discrete.sets.operations`, `discrete.sets.partial_order` | subsets, ordered_pairs, disjoint_union |
| `logic.set_theory.ordinals` | Ordinals and well-ordering | `logic.set_theory.zfc_axioms`, `discrete.sets.partial_order` | ordinal_sum, sum_range, linear_eval |
| `logic.set_theory.transfinite_induction` | Transfinite induction and recursion | `logic.set_theory.ordinals`, `discrete.proof.strong_induction` | linear_eval, sum_range, quadratic_eval |
| `logic.set_theory.cardinals` | Cardinal arithmetic of sets | `logic.set_theory.ordinals`, `discrete.sets.cardinality`, `ra.order.countable` | subsets, functions, disjoint_union |
| `logic.set_theory.cofinality` | Cofinality and regular cardinals | `logic.set_theory.ordinals`, `logic.set_theory.cardinals` | choose, sum_range, divisible_count |
| `logic.set_theory.axiom_of_choice` | Axiom of choice and equivalents | `logic.set_theory.zfc_axioms`, `ra.order.zorn` | choice_functions, functions, injections |
| `logic.set_theory.continuum_hypothesis` | Continuum hypothesis | `logic.set_theory.cardinals`, `logic.set_theory.axiom_of_choice` | subsets, truth_assignments, binary_strings |
| `logic.set_theory.constructible` | Constructible universe L | `logic.set_theory.zfc_axioms`, `logic.set_theory.ordinals`, `discrete.proof.cases` | subsets, binary_strings, factorial |
| `logic.set_theory.forcing` | Forcing and generic extensions | `logic.set_theory.zfc_axioms`, `logic.set_theory.constructible`, `discrete.sets.relations` | downsets_linear, choose, subsets |
| `logic.set_theory.independence_ch` | Independence of the continuum hypothesis | `logic.set_theory.continuum_hypothesis`, `logic.set_theory.forcing` | truth_assignments, binary_strings, choose |

## Pilot order

1. `logic.first_order.syntax`
2. `logic.first_order.structures`
3. `logic.first_order.assignments`
4. `logic.first_order.satisfaction`
5. `logic.first_order.consequence`
6. `logic.first_order.soundness`
7. `logic.first_order.completeness`
8. `logic.first_order.compactness`
9. `logic.first_order.lowenheim`
10. `logic.first_order.ultraproduct`
