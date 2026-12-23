# Lean 4 for Mathua: Capabilities, Architecture and Adoption Research

> Research task (2026-12-22). No code changes.
>
> **Status: external research, not a Mathua decision.** This document evaluates how the Lean 4
> programming language and its official ecosystem can strengthen Mathua across content verification,
> curriculum blueprinting, interactive proof practice and backend architecture. Every external
> technical claim is traced to primary sources (official repositories, official documentation and
> license files), and every Mathua fact is verified against repository files (`docs/reasoning-lab.md`,
> `docs/academic-depth.md`, `docs/completeness-roadmap.md`, `docs/adr/ADR-005-grading-contract.md`,
> `docs/adr/ADR-006-grading-never-penalizes-an-infrastructure-fault.md`, `fly.toml`,
> `deploy/fly.sympy.toml`, `grading/sympy_http_server.py`, `internal/grader/sympy_remote.go`,
> `internal/proof/contract.go` and `internal/reasoning/exercise.go`).

It is an **analytical-tier** document (`AGENTS.md` section 6), so `scripts/check_ste.py` does not
cover it.

---

## Executive summary

Lean 4 is a strong fit for Mathua **if deployed where its strengths are unique and kept out of the
hot path where SymPy already wins**:

1. **Best immediate use (zero production RAM, zero security risk): offline CI verification.** Use
   Lean 4 (`omega`, `decide`, `grind`) plus Mathlib4 (`ring`, `norm_num`, `linarith`, `nlinarith`,
   `positivity`) and `leanchecker` in CI to formally verify all 466 Reasoning Lab exercises, authored
   lesson theorems and counterexamples, and universal identities assumed by Go problem generators.
   This directly closes the limitation recorded in `docs/academic-depth.md` ("No verdict claims a
   theorem is true or a proof is valid") with zero runtime cost.
2. **Best authoring and roadmap multiplier: Mathlib4 + Physlib + blueprint linking.** Use
   Mathlib4's undergraduate/graduate coverage maps (`mathlib4/docs/undergrad.yaml`,
   `mathlib4/docs/100.yaml`) and `Physlib` alongside Verso / LeanBlueprint patterns to map formal
   proofs to Mathua concept IDs as the corpus expands through Pure Mathematics (Waves 12–16),
   Physics (Waves 17–20) and Mathematical Physics (Wave 30).
3. **Best learner-facing upgrade (optional Phase 2): a formal proof mode inside Reasoning Lab.**
   Embed Apache-2.0 `lean4monaco` (with optional Apache-2.0 `ProofWidgets4` and MIT `Paperproof`
   visual proof trees) backed by a dedicated, autoscaled `bwrap`-sandboxed Fly.io worker service
   with narrow selective imports, strict resource caps and `leanchecker` / `SafeVerify` axiom
   verification. **Do not** embed `lean4game` directly into proprietary Mathua code without legal
   review, because `lean4game` is **GPLv3**.
4. **Do not replace SymPy with Lean 4 for algebra/calculus answer grading.** SymPy runs on ~57 MB
   per child process with warm `/grade` latency under 2 s and forgiving student-notation parsing;
   blanket `import Mathlib` consumes 5–10+ GB RAM per process and requires strict typed syntax.
5. **Do not rely on browser WebAssembly (WASM) for Lean 4 + Mathlib in production today.** Both
   `lean4web` and `lean4game` execute Lean server-side because WASM builds carry ~96 MB
   uncompressed binaries plus hundreds of MB of `.olean` packs and lack native multithreading.

---

## Section 1: Concrete ways Lean 4 can make Mathua better

### 1.1 Offline CI verification of Reasoning Lab (highest ROI)

Mathua's Reasoning Lab (`docs/reasoning-lab.md`) currently holds **466 exercises across all 43
corpus domains**, split into:

- **114 assumption identification** exercises (each assumption labeled `necessary`,
  `sufficient_unnecessary` or `irrelevant` in `internal/reasoning/exercise.go`),
- **114 counterexample selection** exercises (exactly one candidate satisfies all hypotheses and
  falsifies the conclusion),
- **120 proof-order** exercises (four to six steps forming an acyclic dependency DAG), and
- **118 Lean 4 formal-proof** exercises checked by the kernel in Bubblewrap.

Today, mathematical soundness of the 466 informal exercises relies on manual review
(`docs/audit/reasoning-lab-review.md`). Lean 4 can mechanically verify all three informal families in CI and already kernel-checks the 118 interactive formal-proof drills:

- **Counterexample items:** For each valid counterexample candidate, state and prove
  `Hypotheses c ∧ ¬ Conclusion c` in Lean; for each invalid candidate, prove either
  `¬ Hypotheses c` or `Conclusion c`.
- **Assumption items:** Prove the full theorem under the `necessary` assumptions, and for each
  `necessary` assumption prove a counterexample showing the conclusion fails when that assumption
  is dropped.
- **Proof-order items:** Encode each step as a typed lemma whose hypotheses match its declared
  dependency edges (`Dependency { From, To }` in `internal/proof/contract.go` and
  `internal/reasoning/exercise.go`), proving that every topological ordering accepted by Mathua's
  grader is genuinely sound.

Because verification runs offline in CI (never on a learner request), it introduces **zero
production RAM, zero latency and zero sandboxing surface**.

### 1.2 Machine-checked theorems and counterexamples in authored lessons

`docs/academic-depth.md` notes that `scripts/audit_depth.py` checks structural presence of
definitions, theorems, proofs and counterexamples, while explicitly stating that automated rules do
not verify mathematical truth. During the academic depth campaign
(`docs/audit/depth-campaign-progress.md`), human review caught real mathematical slips (for
example, false Betti-number claims in topology, a false logistic-gap theorem in precalculus and a
wrong improper-fraction inequality).

Two official Lean 4 authoring tools directly address this problem:

- **Verso** ([`https://github.com/leanprover/verso`](https://github.com/leanprover/verso),
  Apache-2.0): Lean 4's official literate documentation and textbook authoring system (used to
  build the official Lean Language Reference at
  [`https://lean-lang.org/doc/reference/latest/`](https://lean-lang.org/doc/reference/latest/);
  templates at
  [`https://github.com/leanprover/verso-templates`](https://github.com/leanprover/verso-templates)).
  Verso elaborates `{lean}` blocks inside `DocElabM` with the real Lean parser and kernel at build
  time, supports named code blocks bound to informal theorem directives, exports static HTML via
  `lake query :literateHtml` (with `literate.toml`), and includes a blueprint genre
  ([`https://github.com/leanprover/verso-blueprint`](https://github.com/leanprover/verso-blueprint)).
- **LeanBlueprint**
  ([`https://github.com/PatrickMassot/leanblueprint`](https://github.com/PatrickMassot/leanblueprint),
  Apache-2.0): Layers over `plasTeX` and `plastexdepgraph` to link informal mathematical prose to
  formal Lean declarations via `\label{...}`, `\uses{...}`, `\lean{lean_name}`, `\leanok` and
  `\mathlibok`, generating a live dependency graph of formalized vs. unformalized statements.

**How Mathua can adopt this without rewriting the Markdown lesson corpus:** Keep Mathua's existing
Markdown + KaTeX lesson format and attach a parallel `formal/` Lean 4 verification suite indexed by
`concept_id` (starting with `proof`-band concepts in `real_analysis`, `abstract_algebra`,
`topology` and the newer pure-mathematics domains). A CI script verifies that every claimed
theorem and counterexample in `formal/<domain>/<concept_id>.lean` compiles cleanly and passes
`leanchecker` using only standard axioms.

### 1.3 Universal mathematical verification of Go problem generators

In Wave 11 (`docs/expansion-waves/wave-11-review.md`), adding independent fact-recomputation tests
caught nine wrong-answer generator families that syntax checks missed. Independent recomputation in
Go tests sampled instances, whereas Lean 4 can prove the **underlying parameterized identities and
edge-case guards for all inputs**:

- **Core Lean 4 tactics (zero Mathlib import overhead):**
  - `omega`: Presburger arithmetic over `Nat` and `Int` (linear inequalities, constant multiples,
    divisibility and literal `div`/`mod`)
    ([`https://lean-lang.org/doc/reference/latest/`](https://lean-lang.org/doc/reference/latest/)).
  - `decide`: evaluates computable `Decidable` propositions inside the kernel
    ([`https://lean-lang.org/doc/reference/latest/`](https://lean-lang.org/doc/reference/latest/)).
  - **`grind`** (officially released in Lean **`v4.22.0`** on 2025-08-14;
    [`https://lean-lang.org/doc/reference/latest/The-grind-tactic.html`](https://lean-lang.org/doc/reference/latest/The-grind-tactic.html)):
    SMT-style kernel-checked prover combining congruence closure, E-matching (`@[grind]`), `cutsat`
    linear integer arithmetic, a Groebner basis solver for commutative rings and fields, constraint
    propagation and case splitting.
- **Mathlib4 tactics**
  ([`https://github.com/leanprover-community/mathlib4/tree/master/Mathlib/Tactic`](https://github.com/leanprover-community/mathlib4/tree/master/Mathlib/Tactic)):
  `norm_num` (concrete arithmetic over $\mathbb{N}, \mathbb{Z}, \mathbb{Q}, \mathbb{R}$), `ring`
  (polynomial identities), `linarith` / `nlinarith` (linear and nonlinear inequalities) and
  `positivity` (strict/nonnegative sign proofs).

Examples directly useful for Mathua generators: proving that a generated quadratic/cubic always has
distinct integer roots in the stated range, proving a generated matrix is guaranteed invertible
(`det != 0`), proving a step-size or penalty bound never loops or proving an algebraic closed form
matches its recurrence for all $n \ge 0$.

### 1.4 Curriculum completeness benchmarking via Mathlib4 and Physlib

Mathua's expansion roadmap (`docs/completeness-roadmap.md`) targets full Pure Mathematics
(Waves 12–16), Physics (Waves 17–20), Applied Mathematics (Waves 21–29) and Mathematical Physics
(Wave 30). Mathlib4 provides a ready-made, formally structured reference corpus:

- **Scale and license:** [`https://github.com/leanprover-community/mathlib4`](https://github.com/leanprover-community/mathlib4)
  is **Apache-2.0**
  ([`LICENSE`](https://github.com/leanprover-community/mathlib4/blob/master/LICENSE)) with over
  300,000 theorems, 146,000+ definitions and ~2 million lines of Lean
  ([`https://leanprover-community.github.io/mathlib_stats.html`](https://leanprover-community.github.io/mathlib_stats.html)).
- **Machine-readable curriculum checklists:**
  - Undergraduate math mapped against the French undergraduate / Agregation syllabus:
    [`https://leanprover-community.github.io/undergrad.html`](https://leanprover-community.github.io/undergrad.html)
    and [`mathlib4/docs/undergrad.yaml`](https://github.com/leanprover-community/mathlib4/blob/master/docs/undergrad.yaml).
  - Wiedijk's 100 Theorems (all 100 formalized):
    [`https://leanprover-community.github.io/100.html`](https://leanprover-community.github.io/100.html)
    and [`mathlib4/docs/100.yaml`](https://github.com/leanprover-community/mathlib4/blob/master/docs/100.yaml).
  - Broad subject overview:
    [`https://leanprover-community.github.io/mathlib-overview.html`](https://leanprover-community.github.io/mathlib-overview.html).
- **Direct alignment with Mathua's planned waves:**
  - Very strong coverage in `Mathlib/Analysis` (real and complex analysis, integration, Taylor,
    holomorphic functions, Cauchy integral theorem, residues), `Mathlib/Algebra` (groups, Sylow,
    rings, UFDs/PIDs, Galois theory), `Mathlib/LinearAlgebra`, `Mathlib/Topology`,
    `Mathlib/Probability` (measure-theoretic probability, conditional expectation, Markov kernels),
    `Mathlib/CategoryTheory`, `Mathlib/AlgebraicGeometry` (including schemes) and `Mathlib/Logic`.
  - Lighter coverage in applied statistics/data fitting and engineering applied math.
  - **Physics:** Mathlib focuses on pure-math foundations; dedicated Lean 4 physics formalization
    lives in **Physlib**
    ([`https://github.com/leanprover-community/physlib`](https://github.com/leanprover-community/physlib)),
    which unified `HEPLean`, `PhysLean` and `Lean-QuantumInfo` on top of Mathlib4.

Cross-referencing `data/curriculum-coverage.json` (Stage 2 of
`docs/completeness-roadmap.md`) against `undergrad.yaml`, `100.yaml` and `Physlib` helps catch
missing classical theorems and prerequisite inversions during wave proposals.

### 1.5 Interactive learner-facing formal proof practice (Reasoning Lab v2)

Mathua already has a dedicated practice surface for mathematical argument (`docs/reasoning-lab.md`)
and a versioned proof grading contract (`internal/proof/contract.go`). Lean 4 enables a natural
fourth tier beyond assumption selection, counterexample selection and step ordering: **guided
formal proof construction** for upper-division proof courses (Discrete Math, Logic, Real Analysis,
Abstract Algebra, Topology, Category Theory).

Primary building blocks for Mathua's Next.js frontend:

- **`lean4monaco`** ([`https://github.com/leanprover/lean4monaco`](https://github.com/leanprover/lean4monaco),
  **Apache-2.0**, `npm install lean4monaco`): Embeds Monaco plus the VS Code Lean Infoview directly
  inside a web app (`LeanMonaco` and `LeanMonacoEditor`), connecting over WebSockets to a custom
  LSP backend.
- **`lean4web`** ([`https://github.com/leanprover-community/lean4web`](https://github.com/leanprover-community/lean4web),
  **Apache-2.0**; live at [`https://live.lean-lang.org`](https://live.lean-lang.org)): Reference
  implementation pairing `lean4monaco` with a Node WebSocket server (`server/index.mjs`) that
  launches `bwrap`-sandboxed Lean processes. Also supports zero-backend link-out or `iframe`
  embedding via URL hashes (`#code=`, `#codez=`, `#url=`, `#project=`) for low-cost prototyping.
- **`ProofWidgets4`**
  ([`https://github.com/leanprover-community/ProofWidgets4`](https://github.com/leanprover-community/ProofWidgets4),
  **Apache-2.0**): Renders interactive React/TypeScript widgets inside the Lean Infoview, backed by
  `Server.Rpc` (`@[server_rpc_method]`, `RpcEncodable`), with prebuilt JS checked in so Lean builds
  need no Node step. Enables interactive diagrams and click-driven proof steps rather than raw
  text-only tactics.
- **`Paperproof`** ([`https://github.com/Paper-Proof/paperproof`](https://github.com/Paper-Proof/paperproof),
  **MIT**): Renders Lean 4 tactic states as structured pen-and-paper proof trees showing how
  hypotheses and goals evolve across `apply`, `rw` and `cases`, with LaTeX rendering. This is an
  ideal bridge between Mathua's existing informal proof-order exercises and full Lean proofs.
- **Pedagogical pattern from `lean4game`**
  ([`https://github.com/leanprover-community/lean4game`](https://github.com/leanprover-community/lean4game)):
  Games like Natural Number Game 4
  ([`https://github.com/hhu-adam/NNG4`](https://github.com/hhu-adam/NNG4), Apache-2.0) and Real
  Analysis Game
  ([`https://github.com/AlexKontorovich/RealAnalysisGame`](https://github.com/AlexKontorovich/RealAnalysisGame))
  unlock tactics and theorems progressively (`NewTactic`, `NewTheorem`, `DisabledTactic`,
  `OnlyTactic`) across a DAG of Worlds and Levels—structurally identical to Mathua's concept DAG.
  **Critical license constraint:** `lean4game` itself is **GPLv3**
  ([`LICENSE`](https://github.com/leanprover-community/lean4game/blob/main/LICENSE)). Mathua should
  not fork or bundle `lean4game` into a proprietary codebase without legal sign-off; instead,
  adopt its progressive tactic-gating pedagogy on top of Apache-2.0 `lean4monaco` and a custom Go
  or Node backend (or link out to externally hosted games).

### 1.6 Automated hints and branching proof search (REPL and Pantograph)

If Mathua later adds automated step verification or interactive hints for formal proofs, three
official/first-party headless interfaces exist:

1. **`leanprover-community/repl`**
   ([`https://github.com/leanprover-community/repl`](https://github.com/leanprover-community/repl),
   Apache-2.0): Invoked via `lake exe repl`, speaking blank-line-separated JSON over `stdin`/`stdout`.
   Supports command mode (`{"cmd": "...", "env": N}`), tactic mode against `sorry` proof states
   (`{"tactic": "...", "proofState": M}`) and differential `.olean` pickling (`pickleTo` /
   `unpickleEnvFrom` / `unpickleProofStateFrom`) for fast state restoration. Easy to drive from Go
   via `os/exec`, **but** upstream issues document lack of a built-in command timeout (`#94`),
   process termination after heavy command volume (`#77`), fork/CPU caveats (`#87`, `#91`) and zero
   built-in sandboxing
   ([`https://github.com/leanprover-community/repl/issues`](https://github.com/leanprover-community/repl/issues)).
   A Go worker pool would need process recycling, Go context timeouts and OS sandboxing.
2. **Pantograph / PyPantograph**
   ([`https://github.com/stanford-centaur/PyPantograph`](https://github.com/stanford-centaur/PyPantograph),
   Apache-2.0): Lean-native proof-state engine (JSON stdio REPL + FFI) with a Python wrapper
   (`server.py`, `search.py`). Built for machine-to-machine proof search, supporting `goal_tactic`,
   coupled metavariables across branching proof states and whole-file specification checking
   (`check_track`). Better fit than `repl` for hint search or branching grading.
3. **Official Lean 4 LSP (`lean --server`)**
   ([`https://github.com/leanprover/lean4/blob/master/src/Lean/Server/README.md`](https://github.com/leanprover/lean4/blob/master/src/Lean/Server/README.md),
   Apache-2.0): Watchdog plus isolated per-file worker processes over JSON-RPC stdio. The watchdog
   caches open files, multiplexes hover/diagnostics/infoview RPC and reaps crashed or looping
   workers. Best fit for live editor sessions via `lean4monaco`, not stateless HTTP grading.

---

## Section 2: Practical trade-offs vs. SymPy for Mathua

Mathua's current grading architecture (`docs/adr/ADR-005-grading-contract.md`,
`docs/adr/ADR-006-grading-never-penalizes-an-infrastructure-fault.md`, `fly.toml`,
`deploy/fly.sympy.toml`, `grading/sympy_http_server.py`, `internal/grader/sympy_remote.go`) runs
six pure-Go graders plus an autoscaled SymPy HTTP service (`mathua-sympy`, `performance-2x`, 4 GB
RAM, `SYMPY_WORKERS=4`, `GRADE_TIMEOUT_SECONDS=2.0`, Fly Proxy wake measured at 2.3–2.8 s, SymPy
child footprint ~57 MB).

| Dimension | Current SymPy grader | Lean 4 (`Init` / `Std` only) | Lean 4 (`import Mathlib`) |
| --- | --- | --- | --- |
| **RAM per worker** | ~57 MB child (`fly.toml`); 4 workers comfortably on 4 GB (`deploy/fly.sympy.toml`) | Low (tens to low hundreds of MB; exact RSS varies by task) | **5–10+ GB RAM** per standard Lean process |
| **Fit on 1–2 GB Fly VM** | Comfortable (Mathua web uses 1 GB `shared-cpu-1x` with `GOMEMLIMIT=700MiB`) | Feasible for 1–2 tightly capped (`-M`) sandboxed workers | **Infeasible** on 1–2 GB VMs; tight on 4 GB without narrow selective imports and OS `mmap` sharing |
| **Startup and warm latency** | Cold Fly wake 2.3–2.8 s; warm `/grade` < 2 s | `< 1 s` on small files | Several seconds to **10–15 s** from `.olean` cache (requires warm pools or pickled envs) |
| **Concurrent capacity** | High (`SYMPY_WORKERS=4`, semaphore of 16 in-flight/queued on 4 GB) | Moderate on 2–4 GB with pooled, recycled workers | Low per GB unless using narrow submodule imports and shared `mmap` page cache |
| **Free-form algebra and calculus grading** | **Strong:** accepts `sin^2(x)`, implicit multiplication, `ln\|x\|`, `+ C`; symbolic simplification plus 10-point numerical fallback (`evalf(30)`, tol `1e-6`) | **Poor fit:** requires strict typed Lean syntax; transcendental/integral equivalence is brittle | Same syntax friction; `ring`/`norm_num`/`grind` prove algebraic goals, not raw student LaTeX |
| **Proof and logic checking** | **Cannot do:** cannot verify quantifiers, induction, proof validity or assumption necessity | **Strong** for discrete math, logic and integer/natural arithmetic (`omega`, `decide`, `grind`) | **Very strong** across undergraduate and graduate mathematics |
| **Failure modes** | Numerical-fallback edge cases near singularities/branch cuts; 2 s timeout; preprocessing regex quirks | Syntax/elaboration errors intimidating novices; `maxHeartbeats`/OOM; sandbox risk if untrusted code is not isolated | All `Init`/`Std` risks plus severe RAM pressure, slow cold loads and Mathlib API churn across Lean versions |

**Operational conclusion:** Keep SymPy as the canonical symbolic/expression grader under ADR-005.
Any future online Lean service must follow the exact isolation and failure pattern of
`deploy/fly.sympy.toml` and ADR-006: a separate autoscaled Fly.io app returning `Unavailable` on
timeout/OOM so an infrastructure fault never penalizes a learner.

---

## Section 3: Browser WASM status

Upstream `leanprover/lean4`
([`https://github.com/leanprover/lean4`](https://github.com/leanprover/lean4)) maintains Emscripten
CMake hooks and a CI Wasm test, and community projects such as `Qedium/lean4-wasm`
([`https://github.com/Qedium/lean4-wasm`](https://github.com/Qedium/lean4-wasm)) and
`cauli/lean4-wasm-in-browser`
([`https://github.com/cauli/lean4-wasm-in-browser`](https://github.com/cauli/lean4-wasm-in-browser))
demonstrate Lean inside browser Web Workers. However, **no official upstream drop-in browser WASM
bundle exists for Lean 4 + Mathlib**, and three constraints block production classroom use today:

1. **Asset weight:** `lean.wasm` is ~96 MB uncompressed before adding core and Mathlib `.olean`
   packs (hundreds of MB, requiring lazy CDN fetching and IndexedDB caching).
2. **Performance and threading:** Emscripten builds disable native multithreading or require
   `SharedArrayBuffer` (COOP/COEP headers that complicate third-party embeds/payments) and run
   substantially slower than native binaries.
3. **Plugin loading:** Dynamic tactic/plugin loading for Mathlib remains fragile in WASM.

For those reasons, both `lean4web` and `lean4game` run Lean server-side. Mathua should not bet a
learner-facing feature on browser WASM until upstream ships a compact, supported target.

---

## Section 4: Security, sandboxing and cheat prevention

Lean 4 is a full general-purpose programming language that compiles to C and supports `IO`
([`https://github.com/leanprover/lean4`](https://github.com/leanprover/lean4)). Accepting untrusted
learner submissions without strict isolation creates two distinct threat classes:

1. **Host compromise and DoS:** `#eval`, macros and `MetaM`/`CoreM` tactics execute arbitrary code
   during elaboration; `unsafe`, `@[extern]` and `@[implemented_by]` escape the type system and
   call native OS/C functions; runaway typeclass search or recursion can exhaust CPU or RAM.
2. **Proof spoofing:** A submission can smuggle `sorry` (introducing `sorryAx`), declare a custom
   `axiom`, alter the theorem statement or mutate the environment via metaprogramming
   ([`https://github.com/leanprover/lean-eval`](https://github.com/leanprover/lean-eval),
   [`https://github.com/GasStationManager/SafeVerify`](https://github.com/GasStationManager/SafeVerify)).

Any online Lean grading or editor service for Mathua must enforce **all four defenses**:

1. **OS-level sandboxing:** Run `lean` / `lake` inside **Bubblewrap (`bwrap`)** with unshared
   namespaces, read-only filesystem mounts and zero network access (matching `lean4web` and
   `lean4game`; note Ubuntu 24.04+ requires an AppArmor profile for `--unshare-user`). Never share
   one long-lived Lean process across untrusted users (a risk `lean4game`'s hosting docs explicitly
   warn against:
   [`https://github.com/leanprover-community/lean4game/blob/main/doc/hosting.md`](https://github.com/leanprover-community/lean4game/blob/main/doc/hosting.md)).
2. **Deterministic + OS resource bounds:** Set `set_option maxHeartbeats 200000` (default `200000`,
   deterministic allocation counter in Lean 4 core), `lean -M <MB>` (memory cap), `lean -T <num>`
   (per-task allocation cap), plus Linux cgroup memory limits and hard Go wall-clock timeouts.
3. **Trusted-specification separation:** Keep the theorem statement in a trusted server-side
   header/file; never let the learner edit the goal declaration.
4. **Kernel replay and axiom whitelisting:** Verify compiled `.olean` output with **`leanchecker`**
   (originally `leanprover/lean4checker`, merged into the official Lean 4 toolchain starting in
   **`v4.28.0`**;
   [`https://github.com/leanprover/lean4checker`](https://github.com/leanprover/lean4checker)) or
   **`SafeVerify`**
   ([`https://github.com/GasStationManager/SafeVerify`](https://github.com/GasStationManager/SafeVerify)),
   and inspect `Lean.collectAxioms`
   ([`src/Lean/Util/CollectAxioms.lean`](https://github.com/leanprover/lean4/blob/master/src/Lean/Util/CollectAxioms.lean))
   to permit **only** Lean's three standard axioms (`propext`, `Quot.sound` and
   `Classical.choice`;
   [`https://lean-lang.org/doc/reference/latest/Axioms.html`](https://lean-lang.org/doc/reference/latest/Axioms.html))
   while rejecting `sorryAx`, custom axioms and `unsafe` declarations.

---

## Section 5: License compatibility matrix

| Project | Primary repository | Verified license | Fit for Mathua |
| --- | --- | --- | --- |
| Lean 4 | `leanprover/lean4` | Apache-2.0 | Permissive; safe for CI and backend |
| Mathlib4 | `leanprover-community/mathlib4` | Apache-2.0 | Permissive; safe for CI and backend |
| Verso | `leanprover/verso` | Apache-2.0 | Permissive; safe for authoring/CI |
| LeanBlueprint | `PatrickMassot/leanblueprint` | Apache-2.0 | Permissive; safe for CI/docs |
| Lean 4 REPL | `leanprover-community/repl` | Apache-2.0 | Permissive; needs external timeout + sandbox |
| PyPantograph | `stanford-centaur/PyPantograph` | Apache-2.0 | Permissive; strong for branching search |
| `lean4web` | `leanprover-community/lean4web` | Apache-2.0 | Permissive; reference WebSocket + `bwrap` server |
| `lean4monaco` | `leanprover/lean4monaco` | Apache-2.0 | Permissive; direct Next.js editor embedding |
| `ProofWidgets4` | `leanprover-community/ProofWidgets4` | Apache-2.0 | Permissive; interactive Infoview widgets |
| `Paperproof` | `Paper-Proof/paperproof` | MIT | Permissive; visual proof-tree UI |
| Natural Number Game 4 | `hhu-adam/NNG4` | Apache-2.0 | Permissive content model |
| **`lean4game`** | `leanprover-community/lean4game` | **GPLv3** | **Copyleft warning:** do not embed/modify in proprietary code without legal review |

---

## Section 6: Recommended phased adoption plan

1. **Phase 0 — Offline CI pilot on Reasoning Lab (lowest cost, immediate trust gain):**
   - Create a standalone `formal/` Lake project pinned to Lean $\ge$ `v4.28.0` (for built-in `grind`
     and `leanchecker`) using `lake exe cache get` for Mathlib `.olean` artifacts in CI.
   - Formalize the 36 Real Analysis and Abstract Algebra Reasoning Lab exercises first (counterexample
     validity, assumption necessity and proof-step entailment), then expand to every exercise in the
     Reasoning Lab catalogue.
   - Gate merges with `lake build` + `leanchecker` + an axiom check permitting only `propext`,
     `Quot.sound` and `Classical.choice`.
2. **Phase 1 — Lesson theorem verification and generator proof checks (aligns with Roadmap Stages 1–3):**
   - Require formal Lean verification for new `proof`-band waves (Logic, Category Theory, Algebraic
     Geometry, Functional Analysis, Differential Geometry) via a `formal/<domain>/<concept_id>.lean`
     mapping indexed alongside `data/curriculum-coverage.json`.
   - Use `Init`/`Std` tactics (`omega`, `decide`, `grind`) to prove universal generator invariants
     (domain guards, non-degeneracy, algebraic identities) where Go fuzz tests only sample.
3. **Phase 2 — Fly.io resource benchmark before committing to online Lean:**
   - Measure actual RSS memory, cold-start wake time and concurrent `mmap` page-cache sharing on a
     Fly.io Firecracker microVM for (a) `Init`/`Std` only, (b) narrow selective Mathlib imports
     (e.g., `Mathlib.Tactic.Ring`, `Mathlib.Data.Real.Basic`) and (c) full `import Mathlib`.
   - Use those real numbers (not estimates) to decide VM sizing and unit economics before writing
     any production server code.
4. **Phase 3 — Optional interactive formal-proof track in Reasoning Lab (Mathua Plus):**
   - Build a fourth Reasoning Lab mode on **Apache-2.0 `lean4monaco`** + **MIT `Paperproof`**
     (avoiding GPLv3 `lean4game`), backed by a dedicated `deploy/fly.lean4.toml` `bwrap`-sandboxed
     service following ADR-006 (`Unavailable` never penalizes a learner).
   - Start with `Init`/`Std`-only discrete math and logic drills (sub-second startup, low RAM),
     then add selective-import analysis/algebra worlds if Phase 2 benchmarks confirm acceptable
     cost per concurrent learner.

---

## Section 7: Verified vs. not verified audit

- **Verified directly from primary sources:** All 12 repository licenses in Section 5 (including
  `lean4game` GPLv3); Lean 4 kernel architecture, standard axioms (`propext`, `Quot.sound`,
  `Classical.choice`), `maxHeartbeats` default (`200000`), `Lean.collectAxioms` and `sorryAx`;
  `grind` release in Lean `v4.22.0` (2025-08-14); `leanchecker` inclusion in Lean `v4.28.0`;
  `lean --server` watchdog/worker architecture; `bwrap` sandboxing in `lean4web` and `lean4game`;
  `repl` JSON/pickle protocol and open timeout/stability issues; `PyPantograph` architecture;
  Mathlib4 coverage pages (`undergrad.yaml`, `100.yaml`, `mathlib_stats.html`) and `Physlib`
  consolidation; Mathua's Reasoning Lab count (466 exercises across 43 domains and 118 Lean 4
  formal-proof drills), Fly.io VM sizing, SymPy RAM (~57 MB child) and wake latency (2.3–2.8 s) from
  local repo files.
- **Not verified from a primary benchmark (must be measured before Phase 3):** Exact RSS memory and
  cold-start milliseconds on Fly.io Firecracker microVMs for `Init`-only vs. narrow selective
  Mathlib submodule imports, and exact concurrent user density per GB under Linux `mmap` page-cache
  sharing inside Fly.io containers.
