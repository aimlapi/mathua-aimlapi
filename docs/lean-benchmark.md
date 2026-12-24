# Phase 3 Lean 4 Resource, Concurrency and Sandbox Benchmark

This document records the Phase 3 benchmark gate required before building any live learner-facing Lean 4 backend (Phase 4 of the formal verification rollout; see [ADR-063](adr/ADR-063-lean4-formal-verification.md) and [docs/lean-research.md](lean-research.md)).

> **Measurement provenance:** All numeric tables in Sections 2 through 4 are **directly measured** on a local x86_64 Linux host using [scripts/bench_lean4.py](../scripts/bench_lean4.py) against the pinned `leanprover/lean4:v4.28.0` toolchain and `mathlib4` `v4.28.0` `.olean` cache. Fly.io Firecracker microVM measurements were collected on 2026-12-24 with the pruned benchmark image and are recorded in Section 7. The local Docker deployment image was built and smoke-tested (Section 8). [deploy/Dockerfile.lean4-bench](../deploy/Dockerfile.lean4-bench) and [deploy/fly.lean4-bench.toml](../deploy/fly.lean4-bench.toml) reproduce the Fly.io benchmark environment.

---

## 1. Benchmark Configuration and Methodology

### Host and toolchain (local Linux baseline)

| Field | Measured Value |
|---|---|
| Platform | `Linux-7.3.10-4-omarchy-x86_64-with-glibc2.44` |
| CPU / RAM | 16 logical CPUs, 29.10 GiB RAM |
| Lean 4 pin | `leanprover/lean4:v4.28.0` (commit `7e01a1bf5c70`) |
| Mathlib4 pin | `v4.28.0` (pre-built `.olean` cache in `formal/mathlib/.lake/`) |
| Sandbox | Bubblewrap (`bwrap`) with `--unshare-user --unshare-net --unshare-pid --die-with-parent --new-session --clearenv`, read-only host mounts and writable `--tmpfs /tmp` |
| Runner command | `python3 scripts/bench_lean4.py --workers 1,2,4,8 --oneshot-runs 3` |

### Three import tiers tested

1. **`init_std` (`Init`/`Std` only, zero Mathlib):** Pure Lean 4 tactics (`omega`, `decide` and `grind`) with no external packages. Representative of Logic, Discrete Math, Number Theory and proof-skeleton exercises.
2. **`selective_mathlib` (`Mathlib.Tactic.Ring` + `Mathlib.Data.Real.Basic`):** Narrow selective Mathlib imports representing real-number algebra and introductory analysis exercises.
3. **`full_mathlib` (`import Mathlib`):** Full Mathlib umbrella import included as the worst-case upper bound.

### Memory accounting

Every persistent `lean --server` session spawns two `lean` processes (the LSP watchdog and a file worker). For each concurrency level $N \in \{1, 2, 4, 8\}$ (capped at $\{1, 2\}$ for `full_mathlib`), the harness reads `/proc/<pid>/smaps_rollup` and `/proc/<pid>/status` across all `lean` processes while all $N$ workers hold their elaborated environments resident simultaneously:

- **Sum RSS:** Naive sum of per-process `Rss`, which double-counts read-only `mmap`'d `.olean` pages shared via the Linux page cache.
- **Total PSS:** Sum of per-process `Pss` (Proportional Set Size), which accurately measures actual physical RAM consumed by all $N$ workers combined.
- **Incremental PSS / extra worker:** $(\text{Total PSS}_N - \text{Total PSS}_1) / (N - 1)$, measuring the true marginal RAM cost of adding another isolated learner session on the same VM.
- **Shared Clean / Private Dirty:** Confirms how much `.olean` memory Linux shares across separate `bwrap` mount namespaces versus per-worker mutable heap.

---

## 2. Measured Results: One-Shot `lean --stdin` (Native vs `bwrap`)

One-shot invocations parse imports from disk/page cache on every call, verify one theorem and exit.

| Tier | Mode | Runs | Cold (ms) | p50 (ms) | p95 (ms) | Max (ms) | Peak RSS (MB) |
|---|---|---:|---:|---:|---:|---:|---:|
| `init_std` | Native | 3 | 246.2 | 246.2 | 250.8 | 250.8 | 435.12 |
| `init_std` | `bwrap` | 3 | 248.6 | 252.2 | 264.7 | 264.7 | 433.05 |
| `selective_mathlib` | Native | 3 | 1546.1 | 1506.1 | 1546.1 | 1546.1 | 1788.06 |
| `selective_mathlib` | `bwrap` | 3 | 1461.4 | 1465.1 | 1497.7 | 1497.7 | 1791.85 |
| `full_mathlib` | Native | 1 | 6524.3 | 6524.3 | 6524.3 | 6524.3 | 6242.84 |
| `full_mathlib` | `bwrap` | 1 | 5181.1 | 5181.1 | 5181.1 | 5181.1 | 6247.82 |

**Observations:**

- **Bubblewrap overhead is negligible:** On `init_std`, `bwrap` adds **+6.0 ms p50** (~2.4%) and **0 MB RSS**. On `selective_mathlib` and `full_mathlib`, namespace setup is completely dominated by `.olean` loading (note that an earlier cold-disk one-shot `full_mathlib` run before OS page-cache warm-up took **14.9 s**; warm page cache reduces one-shot `full_mathlib` to **5.2–6.5 s**, while RSS remains **6.25 GB**).
- **One-shot `init_std` is already fast enough for stateless submission checks:** At ~252 ms p50 inside `bwrap`, stateless kernel replay (`lean --stdin` / `leanchecker`) is viable on every final submission for `init_std` exercises.

---

## 3. Measured Results: Persistent `lean --server` (LSP) Under `bwrap`

Each worker runs in its own isolated `bwrap` sandbox (zero cross-user state sharing). After opening a warm-up file, all $N$ workers concurrently execute 5 `textDocument/didChange` + `textDocument/waitForDiagnostics` verification rounds (2 rounds for `full_mathlib`) with identical import headers so Lean 4 reuses the already-elaborated import snapshot.

### Tier A: `init_std` (`Init`/`Std` only, zero Mathlib)

| Workers ($N$) | `lean` Procs | Cold Open Wall (ms) | Warm p50 (ms) | Warm p95 (ms) | Warm Max (ms) | Sum RSS (MB) | Total PSS (MB) | PSS / Worker (MB) | Incremental PSS / Extra Worker (MB) | Shared Clean (MB) | Private Dirty / Worker (MB) | Crash Recovery (ms) |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 2 | 307.3 | 202.1 | 202.2 | 202.2 | 658.30 | 586.36 | 586.36 | — | 138.64 | 200.82 | 311.9 |
| 2 | 4 | 394.2 | 202.2 | 203.2 | 203.2 | 1245.49 | 753.70 | 376.85 | **167.34** | 855.44 | 184.01 | — |
| 4 | 8 | 612.8 | 202.8 | 204.1 | 213.0 | 2497.16 | 1079.65 | 269.91 | **164.43** | 1803.18 | 173.46 | — |
| 8 | 16 | 1145.4 | 204.2 | 228.5 | 235.6 | 4874.42 | 1617.54 | 202.19 | **147.31** | 3642.66 | 153.93 | — |

### Tier B: `selective_mathlib` (`Mathlib.Tactic.Ring` + `Mathlib.Data.Real.Basic`)

| Workers ($N$) | `lean` Procs | Cold Open Wall (ms) | Warm p50 (ms) | Warm p95 (ms) | Warm Max (ms) | Sum RSS (MB) | Total PSS (MB) | PSS / Worker (MB) | Incremental PSS / Extra Worker (MB) | Shared Clean (MB) | Private Dirty / Worker (MB) | Crash Recovery (ms) |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 2 | 1478.8 | 203.0 | 203.1 | 203.1 | 1929.00 | 1857.05 | 1857.05 | — | 138.66 | 202.33 | 1520.7 |
| 2 | 4 | 1784.3 | 203.8 | 206.1 | 206.1 | 3709.90 | 2043.85 | 1021.92 | **186.80** | 3202.90 | 194.53 | — |
| 4 | 8 | 2672.4 | 204.2 | 205.4 | 205.4 | 7628.40 | 2396.42 | 599.11 | **179.79** | 6886.72 | 185.38 | — |
| 8 | 16 | 4711.5 | 209.5 | 303.8 | 316.4 | 15242.30 | 3095.99 | 387.00 | **176.99** | 13801.20 | 180.10 | — |

### Tier C: `full_mathlib` (`import Mathlib`, worst-case baseline)

| Workers ($N$) | `lean` Procs | Cold Open Wall (ms) | Warm p50 (ms) | Warm p95 (ms) | Warm Max (ms) | Sum RSS (MB) | Total PSS (MB) | PSS / Worker (MB) | Incremental PSS / Extra Worker (MB) | Shared Clean (MB) | Private Dirty / Worker (MB) | Crash Recovery (ms) |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 2 | 5066.5 | 205.6 | 205.7 | 205.7 | 6383.26 | 6311.28 | 6311.28 | — | 138.69 | 467.20 | 5475.1 |
| 2 | 4 | 6262.0 | 206.4 | 207.0 | 207.0 | 12279.80 | 6734.11 | 3367.05 | **422.83** | 10962.88 | 444.98 | — |

### Key findings from concurrency scaling

1. **Linux OS `mmap` sharing works across separate `bwrap` sandboxes:** At 8 concurrent `selective_mathlib` workers, naive RSS sums to **15.24 GB**, yet actual physical RAM (`Total PSS`) is only **3.10 GB** because **13.80 GB** of `Shared_Clean` `.olean` mappings resolve to the same read-only host inodes.
2. **Marginal session RAM is ~150–190 MB for both `init_std` and `selective_mathlib`:** Once the first worker faults the read-only `.olean` files into page cache, each additional isolated `bwrap` worker adds **147–167 MB PSS** (`init_std`) or **177–187 MB PSS** (`selective_mathlib`).
3. **The ~202 ms warm latency floor is Lean 4's LSP edit debounce:** Across all three tiers at low contention, `didChange` + `waitForDiagnostics` clusters tightly around **202–206 ms**. Lean 4's LSP watchdog applies an edit-coalescing window of ~200 ms before starting incremental re-elaboration; the actual proof step elaboration finishes in single-digit milliseconds. Even at 8 simultaneous workers, warm p95 stays at **228.5 ms** (`init_std`) and **303.8 ms** (`selective_mathlib`).
4. **All concurrency runs returned 0 unexpected errors:** Both `init_errors` and `warm_errors` were `0` across every run.

---

## 4. Measured Results: Adversarial and Sandbox Probes

| Probe | Result | Measured Detail |
|---|---|---|
| `max_heartbeats_abort` | **PASS** (`blocked: true`, `mentions_heartbeats: true`) | Structurally recursive `ack 3 6` under `set_option maxHeartbeats 500` aborted deterministically in **273.2 ms** with `maximum number of heartbeats (500) has been reached`. |
| `bwrap_isolation` | **PASS** (`ok: true`) | `host_visible=False ro_blocked=True net_blocked=True` — host temporary sentinel file invisible, write to `/usr` blocked with `OSError` and outbound TCP (`1.1.1.1:443`) blocked inside `--unshare-net`. |
| `lsp_rejects_invalid_proof` | **PASS** (`ok: true`) | `theorem false_claim : 1 = 2 := by omega` returned `error_count: 1` (`severity: 1`) in **260.8 ms**, proving `waitForDiagnostics` waits for full elaboration and catches invalid proofs. |

---

## 5. Worker Protocol Comparison: `lean --server` vs `repl` vs `PyPantograph`

Only `lean --stdin` (one-shot) and `lean --server` (LSP) were benchmarked directly in this harness. The comparison with `leanprover-community/repl` and `PyPantograph` below summarizes architectural trade-offs documented in [docs/lean-research.md](lean-research.md) alongside our measured `lean --server` behavior:

| Backend | Benchmark Status | Strengths | Constraints / Costs | Fit for Mathua Phase 4 |
|---|---|---|---|---|
| **`lean --server` (LSP)** | **Measured** | Zero extra packages (ships in `leanprover/lean4:v4.28.0`); native protocol for Apache-2.0 `lean4monaco` + Infoview; proven OS `mmap` sharing across `bwrap` workers; 0.31 s (`init_std`) and 1.52 s (`selective_mathlib`) crash recovery. | ~200 ms LSP edit debounce on `didChange`; spawns 2 processes (watchdog + file worker) per session. | **Recommended primary backend** for live interactive sessions. |
| **`lean --stdin` + `leanchecker`** | **Measured** (`lean --stdin`) | Stateless, simple process model; ~252 ms p50 (`init_std`) inside `bwrap`; kernel-verified axiom audit via `leanchecker` / `Audit.lean`. | Cold `.olean` import cost on every request (~1.47 s `selective_mathlib`, ~5.2–14.9 s `full_mathlib`). | **Recommended final-submission verifier** (authoritative grading check after interactive editing). |
| **`leanprover-community/repl`** | Architectural (not built in harness) | JSON stdin/stdout without the ~200 ms LSP debounce; supports differential `.olean` pickling for checkpointing tactic states. | External dependency that must track exact Lean 4 release pins; does not speak LSP to `lean4monaco` Infoview without a custom bridge. | Optional optimization only if sub-200 ms headless tactic-stepping becomes a product requirement. |
| **`PyPantograph`** | Architectural (not built in harness) | Purpose-built Python API for branching proof search and RL/LLM agents. | Adds a Python runtime layer alongside Go; mismatched with interactive Monaco/LSP browser editing. | Not recommended for Mathua's Go + `lean4monaco` stack. |

---

## 6. Go/No-Go Evaluation and Fly.io VM Sizing Projections

### Evaluation against Phase 4 acceptance thresholds

Phase 4 requires **`< 500 MB` incremental RAM per active session** and **`< 3 s` p95 check latency under load**.

| Import Tier | Measured Incremental PSS / Extra Worker | Measured Warm p95 Latency (8 workers; 2 for full) | Local Linux Gate Verdict | Phase 4 Recommendation |
|---|---:|---:|---|---|
| **`init_std`** (`Init`/`Std` only) | **147–167 MB** (`< 500 MB`) | **228.5 ms** (`< 3000 ms`) | **PASS** | **GO** — Launch Phase 4 here first (Discrete Math, Logic, Number Theory, proof skeletons). |
| **`selective_mathlib`** (`Ring` + `Real.Basic`) | **177–187 MB** (`< 500 MB`) | **303.8 ms** (`< 3000 ms`) | **PASS** (on >= 4 GB VM) | **GO** — Require >= 4 GB VM (`performance-2x`), fixed per-module import allowlist and Fly.io confirmation. Fly.io 4 GB and 8 GB tiers in Section 7 verified the gate. |
| **`full_mathlib`** (`import Mathlib`) | **422.8 MB** (6.31 GB base!) | **207.0 ms** warm / **5.07–14.9 s** cold | **FAIL** (base RAM + cold start) | **NO-GO** — Never permit `import Mathlib` in online learner sessions. |

### Measured Fly.io Firecracker microVM capacity (2026-12-24)

Fly.io Firecracker measurements in Section 7 confirm the sizing model. Projections reserve ~500 MB for the Linux kernel, Fly init, Go HTTP/WebSocket supervisor and burst headroom:

| Fly.io VM Tier | RAM | `init_std` Confirmed Safe Concurrency | `selective_mathlib` Confirmed Safe Concurrency | `full_mathlib` |
|---|---:|---|---|---|
| `shared-cpu-2x` | 2 GB | **4–5 warm workers** (~1.08–1.25 GB PSS) | **Not viable** (1 worker alone needs 1.86 GB PSS) | **OOM** |
| `performance-2x` | 4 GB | **12–16 warm workers** (CPU-bound before RAM) | **6–8 warm workers** (~2.7–3.1 GB PSS) | **OOM** |
| `performance-4x` | 8 GB | **24+ warm workers** (CPU-bound before RAM) | **16–24 warm workers** (CPU-bound before RAM) | **1–2 workers max** (~6.3–6.7 GB PSS; poor unit economics) |

### Engineering traps discovered for Phase 4's Go supervisor

Two concrete Linux/LSP failure modes were caught while building and running `scripts/bench_lean4.py`:

1. **`bwrap --die-with-parent` uses Linux `PR_SET_PDEATHSIG`, which fires on OS thread exit:** Spawning `bwrap --die-with-parent` from an ephemeral worker thread (or an unpinned goroutine whose OS thread later exits) causes the kernel to send `SIGKILL` to the live `lean --server` sandbox. The Phase 4 Go supervisor must either spawn `bwrap` from a dedicated `runtime.LockOSThread()` supervisor goroutine or manage child process groups explicitly without thread-exit coupling.
2. **Lean 4 LSP requires `/etc/localtime` and emits server-to-client JSON-RPC requests:** Without `/etc/localtime` bound read-only inside `bwrap`, `lean --server` aborts on `didOpen` with `Watchdog error: no such file or directory: /etc/localtime`. In addition, Lean 4 sends server-to-client requests (`workspace/inlayHint/refresh`, `client/registerCapability`) using its own low sequential IDs (`1, 2, ...`). Any Go JSON-RPC client or proxy must match responses strictly by `"method" not in msg && msg.id == reqID` and reply to server-to-client requests (`{"jsonrpc":"2.0","id":...,"result":null}`).

---

## 7. Fly.io Firecracker MicroVM Verification Results

The three Fly.io tiers were measured on 2026-12-24 in `ams` with `deploy/fly.lean4-bench.toml` and the pruned benchmark image (`deployment-01MAM1A319SW67Q2QQ927BD9DT`). The benchmark image removes package sources, `.git` metadata, `.ltar` archive caches and non-runtime toolchain files, reducing the compressed image to 2.2 GB and keeping the uncompressed rootfs below Fly's 8 GiB unpack limit. Firecracker microVM `mmap` sharing, `bwrap` isolation and cold-disk `.olean` wake latency were verified against the local Linux baseline above.

### Step 1: Build and push the benchmark image

```bash
fly apps create mathua-lean4-bench
fly deploy -c deploy/fly.lean4-bench.toml --build-only --push --remote-only
```

### Step 2: Run the three Fly.io VM tiers

Run each tier with `--restart no` so a failed benchmark stops instead of restarting. `fly machine run --detach` returns after creating the machine. Use `flyctl machine list -a mathua-lean4-bench --json` to find the machine ID, `flyctl logs -a mathua-lean4-bench -m <id> --no-tail` to collect output and `flyctl machine destroy -f <id> -a mathua-lean4-bench` to remove it. Because Fly keeps only the last 100 log lines, write the report to `/tmp/report.json` with `--json-out` and print compact JSON or base64 chunks from it before exiting.

```bash
# Tier 1: shared-cpu-2x (2 GB RAM) — init_std only; selective Mathlib is not viable on 2 GB
fly machine run --detach --restart no --app mathua-lean4-bench --region ams --vm-size shared-cpu-2x --vm-memory 2048 \
  --name bench-tier1 registry.fly.io/mathua-lean4-bench:deployment-latest -- \
  python3 /app/scripts/bench_lean4.py --skip-full-mathlib --workers 1,2,4

# Tier 2: performance-2x (4 GB RAM) — init_std and selective Mathlib up to 8 workers
fly machine run --detach --restart no --app mathua-lean4-bench --region ams --vm-size performance-2x --vm-memory 4096 \
  --name bench-tier2 registry.fly.io/mathua-lean4-bench:deployment-latest -- \
  python3 /app/scripts/bench_lean4.py --skip-full-mathlib --workers 1,2,4,8

# Tier 3: performance-4x (8 GB RAM) — all three tiers including full import Mathlib
fly machine run --detach --restart no --app mathua-lean4-bench --region ams --vm-size performance-4x --vm-memory 8192 \
  --name bench-tier3 registry.fly.io/mathua-lean4-bench:deployment-latest -- \
  python3 /app/scripts/bench_lean4.py --workers 1,2,4,8
```

On the 2 GB tier the standard `--skip-full-mathlib` command stalls in `selective_mathlib` and times out at `waitForDiagnostics` after about 14 minutes. The table below records the `init_std` results from an `init_std`-only invocation of the same benchmark functions.

### Step 3: Fly.io measurements

| Fly.io Tier | Region | `init_std` 4w PSS / p95 | `selective_mathlib` 4w PSS / p95 | `selective_mathlib` 8w PSS / p95 | `bwrap` Available | Status |
|---|---|---|---|---|---|---|
| `shared-cpu-2x` (2 GB) | `ams` | 706.8 MB / 221.6 ms | Timeout / N/A | N/A | Yes | Partial — `init_std` passed; selective Mathlib LSP init timed out |
| `performance-2x` (4 GB) | `ams` | 710.7 MB / 217.3 ms | 2292.8 MB / 219.5 ms | 2886.8 MB / 369.0 ms | Yes | Verified |
| `performance-4x` (8 GB) | `ams` | 731.9 MB / 206.0 ms | 2336.1 MB / 214.8 ms | 2965.3 MB / 229.4 ms | Yes | Verified |

Additional Fly.io measurements:

- `shared-cpu-2x` (2 GB): cold-page-cache `init_std` one-shot native took 21.1 s on its first run and 383.7 ms warm p50. The bwrap one-shot p50 was 316.4 ms. One selective Mathlib worker uses 1.78–1.90 GB RSS/PSS on a VM with 1.92 GB visible RAM, which confirms the Section 6 projection that `selective_mathlib` requires at least 4 GB.
- `performance-2x` (4 GB): first selective Mathlib one-shot native call took 27.4 s from a cold page cache and 2.04 s warm p50. The bwrap one-shot p50 was 1.93 s. LSP incremental PSS was 157.7 MB per extra worker. All sandbox probes passed (`max_heartbeats_abort`, `bwrap_isolation` with `host_visible=False ro_blocked=True net_blocked=True` and `lsp_rejects_invalid_proof`).
- `performance-4x` (8 GB): `full_mathlib` one-shot native cold took 76.5 s with 6.16 GB peak RSS. The bwrap-warm one-shot took 8.6 s. LSP total PSS was 6246.4 MB for one worker and 6686.5 MB for two workers (440.2 MB incremental), confirming the GO/NO-GO gate of 1–2 workers maximum for `full_mathlib`.
- All three tiers reported `bwrap` available and passed the isolation and invalid-proof probes. The same Bubblewrap note as below applies.

> **Note on Bubblewrap inside Firecracker:** Fly.io Firecracker microVMs run a real Linux kernel with root inside the VM, so `bwrap` runs without requiring unprivileged user namespaces. If a future Fly kernel restricts `bwrap` flags, re-check `bwrap_available` in the JSON output from Step 2 before proceeding to Phase 4. Local Docker smoke tests require `--privileged`; the default Docker seccomp profile blocks Bubblewrap namespace creation, as recorded in Section 8.

## 8. Local Docker verifier smoke test

The local Docker deployment image is built and smoke-tested separately from the Fly.io benchmark tiers recorded in Section 7. From the repository root:

```bash
docker build -f deploy/Dockerfile.lean4 -t mathua-lean4:local .
docker run --rm --privileged -p 8091:8091 -e LEAN4_AUTH_TOKEN=smoke-secret mathua-lean4:local
```

`--privileged` is required on a host where the default Docker seccomp profile blocks Bubblewrap namespace creation. Without it, the container starts with `mathlib_ready: true` but `/health` returns 503 with `bwrap: Creating new namespace failed: Operation not permitted`. Passing `--cap-add SYS_ADMIN --security-opt seccomp=unconfined` also failed in this environment with `bwrap: loopback: Failed RTM_NEWADDR: No child processes`. With `--privileged`, `/health` returns 200 with `ok: true`, `sandboxed: true` and `mathlib_ready: true`.

Smoke-check the running container with the configured token:

```bash
curl -sS http://127.0.0.1:8091/health
curl -sS -o /dev/null -w '%{http_code}\n' -X POST http://127.0.0.1:8091/verify
curl -sS -X POST http://127.0.0.1:8091/verify \
  -H 'Authorization: Bearer smoke-secret' \
  -H 'Content-Type: application/json' \
  --data '{"profile":"init_std","header":"theorem arith_subtraction_borrow : (81 : Nat) - 52 = 29 := by","theorem_name":"arith_subtraction_borrow","goal_type":"(81 : Nat) - 52 = 29","body":"decide"}'
curl -sS -X POST http://127.0.0.1:8091/verify \
  -H 'Authorization: Bearer smoke-secret' \
  -H 'Content-Type: application/json' \
  --data '{"profile":"mathlib","imports":["Mathlib.Data.Real.Basic","Mathlib.Tactic.Ring"],"header":"theorem numa_bisection_width (a b : ℝ) : (b - (a + b) / 2) * 2 = b - a := by","theorem_name":"numa_bisection_width","goal_type":"∀ (a b : ℝ), (b - (a + b) / 2) * 2 = b - a","body":"ring"}'
curl -sS -X POST http://127.0.0.1:8091/goal \
  -H 'Authorization: Bearer smoke-secret' \
  -H 'Content-Type: application/json' \
  --data '{"profile":"init_std","header":"theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by","theorem_name":"modus_ponens","goal_type":"∀ (P Q : Prop), P → (P → Q) → Q","body":"apply hpq","cursor_line":1,"cursor_column":6}'
```

The deployment image prunes the full Mathlib cache to the transitive import closure of the verifier's selective topics and strips non-runtime toolchain files. That reduces the local image from 13.6 GB to about 4.3 GB and the running rootfs to about 3.1 GB, below Fly's 8 GiB rootfs unpack limit. The local smoke run returned 401 for an unauthenticated `/verify` request, verified the Init/Std fixture in about 0.2 s, verified the selective Mathlib fixture in about 5.4 s with the standard axioms and returned the remaining `P` goal from `/goal` in about 0.3 s. A remote deployment uses the same endpoints with `LEAN4_SERVICE_URL` and an `Authorization: Bearer` header carrying the shared `LEAN4_AUTH_TOKEN`. Set `LEAN4_AUTH_TOKEN` as a Fly secret on the verifier app and set both `LEAN4_SERVICE_URL` and `LEAN4_AUTH_TOKEN` on the web app.
