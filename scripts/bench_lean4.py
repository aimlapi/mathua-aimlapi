#!/usr/bin/env python3
"""Phase 3 Lean 4 resource, concurrency and Bubblewrap sandbox benchmark.

Measures real Linux memory (VmHWM, Rss, Pss, Shared_Clean, Private_Dirty via
/proc/<pid>/smaps_rollup), one-shot latency, persistent `lean --server` (LSP)
warm re-check latency, crash-recovery restart time and concurrent worker scaling
under OS mmap page-cache sharing for three import tiers:

  - init_std:           Init/Std only (omega, decide, grind; zero Mathlib)
  - selective_mathlib:  narrow selective Mathlib imports (Ring + Data.Real.Basic)
  - full_mathlib:       full `import Mathlib` (worst-case baseline)

Also benchmarks Bubblewrap (`bwrap`) isolation overhead and verifies adversarial
sandbox boundaries (network disabled, read-only host mounts, maxHeartbeats).

Usage:
  python3 scripts/bench_lean4.py --json-out /tmp/lean4-bench.json
  python3 scripts/bench_lean4.py --skip-full-mathlib --workers 1,2,4
"""
from __future__ import annotations

import argparse
import concurrent.futures
import json
import os
import platform
import shutil
import socket
import statistics
import subprocess
import sys
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FORMAL_DIR = ROOT / "formal"
MATHLIB_DIR = FORMAL_DIR / "mathlib"

TIER_SNIPPETS: dict[str, dict[str, str]] = {
    "init_std": {
        "label": "Init/Std only (zero Mathlib)",
        "warmup": """set_option maxHeartbeats 200000
theorem bench_warmup (a b : Nat) : a + b = b + a := by omega
""",
        "variants": [
            """set_option maxHeartbeats 200000
theorem bench_v0 (n : Nat) : n + 0 = n := by omega
""",
            """set_option maxHeartbeats 200000
theorem bench_v1 (a b c : Int) : (a + b) * c = a * c + b * c := by grind
""",
            """set_option maxHeartbeats 200000
theorem bench_v2 (k m : Int) : (1 + k * m) * 1 - k * m = 1 := by grind
""",
            """set_option maxHeartbeats 200000
theorem bench_v3 (n : Nat) : 2 * (n + 1) = 2 * n + 2 := by omega
""",
            """set_option maxHeartbeats 200000
theorem bench_v4 (x y : Int) (h : x ≤ y) : x + 1 ≤ y + 1 := by omega
""",
        ],
    },
    "selective_mathlib": {
        "label": "Selective Mathlib (Tactic.Ring + Data.Real.Basic)",
        "warmup": """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_warmup (a b : ℝ) : (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2 := by ring
""",
        "variants": [
            """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_v0 (a b : ℝ) : (a - b) * (a + b) = a ^ 2 - b ^ 2 := by ring
""",
            """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_v1 (a b : ℝ) : (a + b) ^ 3 = a ^ 3 + 3 * a ^ 2 * b + 3 * a * b ^ 2 + b ^ 3 := by ring
""",
            """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_v2 (x y : ℝ) : (x ^ 2 + y ^ 2) * 2 = (x + y) ^ 2 + (x - y) ^ 2 := by ring
""",
            """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_v3 (a b c : ℝ) : (a + b + c) ^ 2 = a ^ 2 + b ^ 2 + c ^ 2 + 2 * a * b + 2 * b * c + 2 * c * a := by ring
""",
            """import Mathlib.Tactic.Ring
import Mathlib.Data.Real.Basic
set_option maxHeartbeats 200000
theorem bench_v4 (x : ℝ) : (x + 1) ^ 4 = x ^ 4 + 4 * x ^ 3 + 6 * x ^ 2 + 4 * x + 1 := by ring
""",
        ],
    },
    "full_mathlib": {
        "label": "Full import Mathlib",
        "warmup": """import Mathlib
set_option maxHeartbeats 200000
theorem bench_full_warmup (a b : ℝ) : (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2 := by ring
""",
        "variants": [
            """import Mathlib
set_option maxHeartbeats 200000
theorem bench_full_v0 (a b : ℝ) : (a - b) * (a + b) = a ^ 2 - b ^ 2 := by ring
""",
            """import Mathlib
set_option maxHeartbeats 200000
theorem bench_full_v1 (a b : ℝ) : (a + b) ^ 3 = a ^ 3 + 3 * a ^ 2 * b + 3 * a * b ^ 2 + b ^ 3 := by ring
""",
        ],
    },
}


def _lean_prefix() -> Path:
    """Resolve the active Lean toolchain prefix from elan/PATH."""
    res = subprocess.run(["lean", "--print-prefix"], cwd=FORMAL_DIR, capture_output=True, text=True, check=True)
    return Path(res.stdout.strip())


def get_lean_path(tier: str) -> str:
    """Resolve LEAN_PATH from the lake manifest so Lean runs without Lake overhead.

    The benchmark image prunes `.git` and source files from `.lake` to fit
    Fly's rootfs limit; `lake env` treats missing git metadata as a URL change
    and tries to re-clone the packages. The manifest and compiled lib
    directories are all Lean needs.
    """
    project = FORMAL_DIR if tier == "init_std" else MATHLIB_DIR
    entries: list[str] = []
    manifest = project / "lake-manifest.json"
    if manifest.exists():
        data = json.loads(manifest.read_text(encoding="utf-8"))
        for package in reversed(data.get("packages", [])):
            name = package.get("name")
            if name:
                entries.append(str(project / ".lake" / "packages" / name / ".lake" / "build" / "lib" / "lean"))
    entries.append(str(project / ".lake" / "build" / "lib" / "lean"))
    entries.append(str(_lean_prefix() / "lib" / "lean"))
    return os.pathsep.join(entries)


def resolve_lean_bin() -> str:
    """Resolve the concrete Lean 4 binary path from elan/PATH."""
    return str(_lean_prefix() / "bin" / "lean")


def read_proc_memory_kb(pid: int) -> dict[str, int]:
    """Read Rss, Pss, Shared_Clean, Shared_Dirty, Private_Clean, Private_Dirty and VmHWM (kB)."""
    out: dict[str, int] = {}
    smaps = Path(f"/proc/{pid}/smaps_rollup")
    if smaps.exists():
        try:
            for line in smaps.read_text(encoding="utf-8").splitlines():
                for key in ("Rss", "Pss", "Shared_Clean", "Shared_Dirty", "Private_Clean", "Private_Dirty"):
                    if line.startswith(key + ":"):
                        out[key] = int(line.split()[1])
        except OSError:
            out["proc_read_error"] = 1
            return out
    status = Path(f"/proc/{pid}/status")
    if status.exists():
        try:
            for line in status.read_text(encoding="utf-8").splitlines():
                if line.startswith("VmHWM:"):
                    out["VmHWM"] = int(line.split()[1])
                elif line.startswith("VmRSS:") and "Rss" not in out:
                    out["Rss"] = int(line.split()[1])
        except OSError:
            out["proc_read_error"] = 1
            return out
    return out


def find_lean_child_pids(root_pid: int) -> list[int]:
    """Find `lean` processes under a parent PID (handles bwrap wrapper and lean --server workers)."""
    pids: list[int] = []
    # Collect full process tree rooted at root_pid
    children_map: dict[int, list[int]] = {}
    comm_map: dict[int, str] = {}
    for entry in Path("/proc").iterdir():
        if not entry.name.isdigit():
            continue
        p = int(entry.name)
        try:
            stat_txt = (entry / "status").read_text(encoding="utf-8")
            name = ""
            ppid = 0
            for line in stat_txt.splitlines():
                if line.startswith("Name:"):
                    name = line.split(":", 1)[1].strip()
                elif line.startswith("PPid:"):
                    ppid = int(line.split(":", 1)[1].strip())
            comm_map[p] = name
            children_map.setdefault(ppid, []).append(p)
        except OSError:
            continue
    stack = [root_pid]
    seen: set[int] = set()
    while stack:
        cur = stack.pop()
        if cur in seen:
            continue
        seen.add(cur)
        if comm_map.get(cur) == "lean":
            pids.append(cur)
        stack.extend(children_map.get(cur, []))
    return pids


def aggregate_tree_memory_mb(root_pid: int) -> dict[str, float]:
    """Sum memory metrics across all `lean` processes in the worker's process tree."""
    totals = {"Rss": 0, "Pss": 0, "Shared_Clean": 0, "Private_Dirty": 0, "VmHWM": 0}
    pids = find_lean_child_pids(root_pid)
    for pid in pids:
        m = read_proc_memory_kb(pid)
        for k in totals:
            totals[k] += m.get(k, 0)
    return {k: round(v / 1024.0, 2) for k, v in totals.items()} | {"lean_procs": len(pids)}


def build_bwrap_cmd(lean_bin: str, lean_path: str, lean_args: list[str]) -> list[str]:
    """Construct a strict read-only, network-isolated Bubblewrap invocation for Lean 4."""
    cmd = ["bwrap"]
    if os.geteuid() != 0:
        cmd.append("--unshare-user")
    cmd.extend([
        "--die-with-parent",
        "--new-session",
        "--unshare-net",
        "--unshare-pid",
        "--proc", "/proc",
        "--dev", "/dev",
        "--tmpfs", "/tmp",
        "--clearenv",
        "--setenv", "LEAN_PATH", lean_path,
        "--setenv", "PATH", "/usr/bin:/bin",
        "--setenv", "HOME", "/tmp",
        "--setenv", "TZ", "UTC",
    ])
    bound: set[str] = set()
    # Bind standard read-only system directories and timezone data that exist on this host.
    for sysdir in (
        "/usr",
        "/lib",
        "/lib64",
        "/bin",
        "/etc/ld.so.cache",
        "/etc/ld.so.conf",
        "/etc/ld.so.conf.d",
        "/etc/localtime",
    ):
        if os.path.islink(sysdir):
            cmd.extend(["--symlink", os.readlink(sysdir), sysdir])
            bound.add(sysdir)
        elif os.path.exists(sysdir):
            cmd.extend(["--ro-bind", sysdir, sysdir])
            bound.add(sysdir)
    # Bind Lean toolchain prefix read-only when outside already-bound system trees.
    lean_prefix = str(Path(lean_bin).parent.parent)
    if lean_prefix not in bound and not lean_prefix.startswith("/usr"):
        cmd.extend(["--ro-bind", lean_prefix, lean_prefix])
        bound.add(lean_prefix)
    # Bind every LEAN_PATH entry read-only.
    for p in lean_path.split(":"):
        if p and os.path.exists(p) and p not in bound:
            cmd.extend(["--ro-bind", p, p])
            bound.add(p)
    cmd.extend(["--chdir", "/tmp", lean_bin, *lean_args])
    return cmd


def check_bwrap_usable(lean_bin: str, lean_path: str) -> tuple[bool, str]:
    if not shutil.which("bwrap"):
        return False, "bwrap binary not found"
    cmd = build_bwrap_cmd(lean_bin, lean_path, ["--version"])
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode == 0:
        return True, res.stdout.strip()
    return False, (res.stderr.strip() or f"exit {res.returncode}")


def run_oneshot_bench(
    lean_bin: str,
    lean_path: str,
    tier: str,
    use_bwrap: bool,
    runs: int,
    memory_mb: int,
) -> dict:
    """Measure one-shot `lean --stdin` wall-clock latency and peak RSS."""
    snippet = TIER_SNIPPETS[tier]["warmup"]
    lean_args = ["-M", str(memory_mb), "--stdin"]
    latencies_ms: list[float] = []
    peak_rss_mb: list[float] = []
    env = {"PATH": os.environ.get("PATH", ""), "LEAN_PATH": lean_path}

    for _ in range(runs):
        cmd = build_bwrap_cmd(lean_bin, lean_path, lean_args) if use_bwrap else [lean_bin, *lean_args]
        t0 = time.perf_counter()
        proc = subprocess.Popen(
            cmd,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=None if use_bwrap else env,
        )
        assert proc.stdin is not None
        proc.stdin.write(snippet.encode("utf-8"))
        proc.stdin.close()
        # Python 3.11's communicate() flushes stdin even after an explicit
        # close, raising ValueError. Drop the closed pipe so it only drains
        # stdout and stderr.
        proc.stdin = None

        max_hwm_mb = 0.0
        while proc.poll() is None:
            mem = aggregate_tree_memory_mb(proc.pid)
            if mem["VmHWM"] > max_hwm_mb:
                max_hwm_mb = mem["VmHWM"]
            if mem["Rss"] > max_hwm_mb:
                max_hwm_mb = mem["Rss"]
            time.sleep(0.01)

        stdout, stderr = proc.communicate()
        elapsed_ms = (time.perf_counter() - t0) * 1000.0
        if proc.returncode != 0:
            return {
                "ok": False,
                "error": f"exit {proc.returncode}: {stderr.decode('utf-8', 'replace')[:400]} {stdout.decode('utf-8', 'replace')[:400]}",
            }
        latencies_ms.append(round(elapsed_ms, 1))
        peak_rss_mb.append(round(max_hwm_mb, 2))

    lat_sorted = sorted(latencies_ms)
    p95_idx = min(len(lat_sorted) - 1, max(0, int(round(0.95 * (len(lat_sorted) - 1)))))
    return {
        "ok": True,
        "runs": runs,
        "bwrap": use_bwrap,
        "cold_ms": latencies_ms[0],
        "p50_ms": round(statistics.median(latencies_ms), 1),
        "p95_ms": lat_sorted[p95_idx],
        "max_ms": max(latencies_ms),
        "latencies_ms": latencies_ms,
        "sampled_peak_rss_mb": max(peak_rss_mb) if peak_rss_mb else 0.0,
    }


class LeanLSPWorker:
    """Minimal JSON-RPC client for `lean --server` to benchmark warm checks and mmap sharing."""

    def __init__(self, lean_bin: str, lean_path: str, use_bwrap: bool, memory_mb: int) -> None:
        self.lean_bin = lean_bin
        self.lean_path = lean_path
        self.use_bwrap = use_bwrap
        self.memory_cap_mb = memory_mb
        self._id = 1000
        self.proc: subprocess.Popen[bytes] | None = None

    def spawn(self) -> None:
        """Spawn the bwrap/lean child on the caller's thread (safe with bwrap --die-with-parent)."""
        lean_args = ["--server", "-M", str(self.memory_cap_mb)]
        cmd = build_bwrap_cmd(self.lean_bin, self.lean_path, lean_args) if self.use_bwrap else [self.lean_bin, *lean_args]
        env = {"PATH": os.environ.get("PATH", ""), "LEAN_PATH": self.lean_path}
        self.proc = subprocess.Popen(
            cmd,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=None if self.use_bwrap else env,
        )

    def start(self) -> float:
        t0 = time.perf_counter()
        if self.proc is None:
            self.spawn()
        req_id = self._send_request("initialize", {"processId": None, "rootUri": "file:///tmp", "capabilities": {}})
        self._read_until(lambda msg: "method" not in msg and msg.get("id") == req_id, timeout_s=60.0)
        self._send_notification("initialized", {})
        return (time.perf_counter() - t0) * 1000.0

    def _write(self, payload: dict) -> None:
        assert self.proc is not None and self.proc.stdin is not None
        body = json.dumps(payload).encode("utf-8")
        header = f"Content-Length: {len(body)}\r\n\r\n".encode("ascii")
        self.proc.stdin.write(header + body)
        self.proc.stdin.flush()

    def _send_request(self, method: str, params: dict) -> int:
        self._id += 1
        self._write({"jsonrpc": "2.0", "id": self._id, "method": method, "params": params})
        return self._id

    def _send_notification(self, method: str, params: dict) -> None:
        self._write({"jsonrpc": "2.0", "method": method, "params": params})

    def _read_message(self) -> dict:
        assert self.proc is not None and self.proc.stdout is not None
        content_len = 0
        while True:
            line = self.proc.stdout.readline()
            if not line:
                stderr_txt = ""
                if self.proc.stderr is not None:
                    try:
                        stderr_txt = self.proc.stderr.read().decode("utf-8", "replace")[:400]
                    except (OSError, ValueError) as exc:
                        stderr_txt = f"<stderr unavailable: {exc}>"
                raise EOFError(f"lean --server closed stdout (stderr: {stderr_txt!r})")
            if line in (b"\r\n", b"\n"):
                break
            if line.lower().startswith(b"content-length:"):
                content_len = int(line.split(b":", 1)[1].strip())
        body = self.proc.stdout.read(content_len)
        return json.loads(body.decode("utf-8"))

    def _read_until(self, predicate, timeout_s: float) -> dict:
        deadline = time.monotonic() + timeout_s
        while time.monotonic() < deadline:
            msg = self._read_message()
            if "method" in msg and "id" in msg:
                # Acknowledge server-to-client JSON-RPC requests (e.g. workspace/inlayHint/refresh).
                self._write({"jsonrpc": "2.0", "id": msg["id"], "result": None})
                continue
            if predicate(msg):
                return msg
        raise TimeoutError(f"timed out after {timeout_s}s waiting for Lean LSP message")

    def _wait_for_diagnostics(self, uri: str, version: int, timeout_s: float) -> list[dict]:
        req_id = self._send_request("textDocument/waitForDiagnostics", {"uri": uri, "version": version})
        diagnostics: list[dict] = []
        deadline = time.monotonic() + timeout_s
        while time.monotonic() < deadline:
            msg = self._read_message()
            if "method" in msg and "id" in msg:
                self._write({"jsonrpc": "2.0", "id": msg["id"], "result": None})
                continue
            if msg.get("method") == "textDocument/publishDiagnostics":
                params = msg.get("params", {})
                if params.get("uri") == uri and params.get("version") == version:
                    diagnostics = params.get("diagnostics", [])
            elif "method" not in msg and msg.get("id") == req_id:
                if "error" in msg:
                    raise RuntimeError(f"waitForDiagnostics error: {msg['error']}")
                return diagnostics
        raise TimeoutError(f"waitForDiagnostics timed out for {uri} v{version}")

    def open_and_wait(self, uri: str, text: str, timeout_s: float = 120.0) -> tuple[float, list[dict]]:
        t0 = time.perf_counter()
        self._send_notification(
            "textDocument/didOpen",
            {"textDocument": {"uri": uri, "languageId": "lean4", "version": 1, "text": text}},
        )
        diagnostics = self._wait_for_diagnostics(uri, 1, timeout_s)
        return (time.perf_counter() - t0) * 1000.0, diagnostics

    def change_and_wait(self, uri: str, version: int, text: str, timeout_s: float = 60.0) -> tuple[float, list[dict]]:
        t0 = time.perf_counter()
        self._send_notification(
            "textDocument/didChange",
            {
                "textDocument": {"uri": uri, "version": version},
                "contentChanges": [{"text": text}],
            },
        )
        diagnostics = self._wait_for_diagnostics(uri, version, timeout_s)
        return (time.perf_counter() - t0) * 1000.0, diagnostics

    def get_memory_mb(self) -> dict[str, float]:
        assert self.proc is not None
        return aggregate_tree_memory_mb(self.proc.pid)

    def stop(self) -> None:
        if self.proc is None:
            return
        try:
            self.proc.terminate()
            self.proc.wait(timeout=5)
        except Exception:
            self.proc.kill()
        self.proc = None


def run_lsp_concurrency_bench(
    lean_bin: str,
    lean_path: str,
    tier: str,
    use_bwrap: bool,
    worker_counts: list[int],
    memory_mb: int,
) -> dict:
    """Benchmark 1..N concurrent persistent `lean --server` workers, measuring mmap Pss and warm latency."""
    spec = TIER_SNIPPETS[tier]
    results_by_n: dict[str, dict] = {}

    for n in worker_counts:
        workers: list[LeanLSPWorker] = []
        try:
            t_start = time.perf_counter()
            for _ in range(n):
                w = LeanLSPWorker(lean_bin, lean_path, use_bwrap, memory_mb)
                w.spawn()
                workers.append(w)

            def init_worker(idx_w: tuple[int, LeanLSPWorker]) -> tuple[float, float, int]:
                idx, w = idx_w
                init_ms = w.start()
                open_ms, diags = w.open_and_wait(f"file:///tmp/bench_{tier}_{idx}.lean", spec["warmup"])
                errors = [d for d in diags if d.get("severity") == 1]
                return init_ms, open_ms, len(errors)

            with concurrent.futures.ThreadPoolExecutor(max_workers=n) as pool:
                init_stats = list(pool.map(init_worker, enumerate(workers)))

            cold_wall_ms = (time.perf_counter() - t_start) * 1000.0
            open_ms_list = [s[1] for s in init_stats]
            init_errors = sum(s[2] for s in init_stats)

            # Warm concurrent incremental verification across all N live workers
            warm_latencies: list[float] = []
            warm_errors = 0
            variants = spec["variants"]
            for v_idx, variant_code in enumerate(variants, start=2):
                def run_change(idx_w: tuple[int, LeanLSPWorker]) -> tuple[float, int]:
                    idx, w = idx_w
                    dt_ms, diags = w.change_and_wait(f"file:///tmp/bench_{tier}_{idx}.lean", v_idx, variant_code)
                    errs = [d for d in diags if d.get("severity") == 1]
                    return dt_ms, len(errs)

                with concurrent.futures.ThreadPoolExecutor(max_workers=n) as pool:
                    step_res = list(pool.map(run_change, enumerate(workers)))
                warm_latencies.extend(r[0] for r in step_res)
                warm_errors += sum(r[1] for r in step_res)

            # Snapshot memory while ALL N workers are simultaneously resident with loaded oleans!
            mem_snapshots = [w.get_memory_mb() for w in workers]
            total_rss = round(sum(m["Rss"] for m in mem_snapshots), 2)
            total_pss = round(sum(m["Pss"] for m in mem_snapshots), 2)
            total_shared = round(sum(m["Shared_Clean"] for m in mem_snapshots), 2)
            total_priv = round(sum(m["Private_Dirty"] for m in mem_snapshots), 2)
            total_hwm = round(sum(m["VmHWM"] for m in mem_snapshots), 2)
            total_lean_procs = sum(int(m["lean_procs"]) for m in mem_snapshots)

            warm_sorted = sorted(warm_latencies)
            p95_idx = min(len(warm_sorted) - 1, max(0, int(round(0.95 * (len(warm_sorted) - 1)))))

            # Crash recovery benchmark (kill worker 0, restart + cold check) on N=1
            crash_recovery_ms = None
            if n == 1:
                workers[0].proc.kill()  # type: ignore[union-attr]
                workers[0].proc.wait(timeout=5)  # type: ignore[union-attr]
                workers[0].proc = None
                t_rec = time.perf_counter()
                workers[0].start()
                _, _ = workers[0].open_and_wait(f"file:///tmp/bench_{tier}_recover.lean", spec["warmup"])
                crash_recovery_ms = round((time.perf_counter() - t_rec) * 1000.0, 1)

            results_by_n[str(n)] = {
                "workers": n,
                "bwrap": use_bwrap,
                "init_errors": init_errors,
                "warm_errors": warm_errors,
                "cold_open_wall_ms": round(cold_wall_ms, 1),
                "cold_open_max_ms": round(max(open_ms_list), 1),
                "warm_p50_ms": round(statistics.median(warm_latencies), 1),
                "warm_p95_ms": round(warm_sorted[p95_idx], 1),
                "warm_max_ms": round(max(warm_latencies), 1),
                "total_rss_mb": total_rss,
                "total_pss_mb": total_pss,
                "pss_per_worker_mb": round(total_pss / n, 2),
                "total_shared_clean_mb": total_shared,
                "total_private_dirty_mb": total_priv,
                "private_dirty_per_worker_mb": round(total_priv / n, 2),
                "total_vmhwm_mb": total_hwm,
                "lean_procs": total_lean_procs,
                "crash_recovery_ms": crash_recovery_ms,
            }
        finally:
            for w in workers:
                w.stop()

    # Compute measured incremental RAM per additional worker vs N=1
    if "1" in results_by_n:
        base_pss = results_by_n["1"]["total_pss_mb"]
        for k, row in results_by_n.items():
            n = int(k)
            if n > 1:
                row["incremental_pss_per_extra_worker_mb"] = round((row["total_pss_mb"] - base_pss) / (n - 1), 2)
    return results_by_n


def run_sandbox_probes(lean_bin: str, lean_path: str, use_bwrap: bool) -> dict:
    """Verify deterministic resource limits and bwrap isolation probes."""
    probes: dict[str, dict] = {}

    # 1. Deterministic maxHeartbeats abort on runaway kernel reduction
    hb_code = """set_option maxHeartbeats 500
def ack : Nat → Nat → Nat
  | 0, n => n + 1
  | m + 1, 0 => ack m 1
  | m + 1, n + 1 => ack m (ack (m + 1) n)
theorem bad : ack 3 6 = 509 := by rfl
"""
    t0 = time.perf_counter()
    lean_args = ["-M", "512", "--stdin"]
    cmd = build_bwrap_cmd(lean_bin, lean_path, lean_args) if use_bwrap else [lean_bin, *lean_args]
    res = subprocess.run(
        cmd,
        input=hb_code,
        capture_output=True,
        text=True,
        timeout=30,
        env=None if use_bwrap else {"PATH": os.environ.get("PATH", ""), "LEAN_PATH": lean_path},
    )
    probes["max_heartbeats_abort"] = {
        "blocked": res.returncode != 0,
        "elapsed_ms": round((time.perf_counter() - t0) * 1000.0, 1),
        "mentions_heartbeats": "heartbeats" in (res.stdout + res.stderr).lower(),
    }

    # 2. bwrap read-only filesystem + zero-network isolation
    if use_bwrap:
        with tempfile.TemporaryDirectory() as td:
            sentinel = Path(td) / "host_sentinel.txt"
            sentinel.write_text("host-only", encoding="utf-8")
            # Try reading host_sentinel.txt or writing to /usr inside bwrap
            bwrap_fs = build_bwrap_cmd(
                "/usr/bin/python3",
                lean_path,
                [
                    "-c",
                    f"import os, socket\n"
                    f"host_visible = os.path.exists({str(sentinel)!r})\n"
                    f"ro_blocked = False\n"
                    f"try:\n  open('/usr/mathua_escape_test', 'w')\nexcept OSError:\n  ro_blocked = True\n"
                    f"net_blocked = False\n"
                    f"try:\n  s = socket.create_connection(('1.1.1.1', 443), timeout=1)\n  s.close()\nexcept OSError:\n  net_blocked = True\n"
                    f"print(f'host_visible={{host_visible}} ro_blocked={{ro_blocked}} net_blocked={{net_blocked}}')\n",
                ],
            )
            fs_res = subprocess.run(bwrap_fs, capture_output=True, text=True, timeout=15)
            out_txt = fs_res.stdout.strip()
            probes["bwrap_isolation"] = {
                "ok": fs_res.returncode == 0
                and "host_visible=False" in out_txt
                and "ro_blocked=True" in out_txt
                and "net_blocked=True" in out_txt,
                "output": out_txt,
            }

    # 3. Sanity check: LSP server must actually report severity=1 diagnostics on an invalid proof.
    w = LeanLSPWorker(lean_bin, lean_path, use_bwrap, 1024)
    try:
        w.spawn()
        w.start()
        uri = "file:///tmp/bench_invalid_probe.lean"
        dt_ms, diags = w.open_and_wait(uri, "theorem false_claim : 1 = 2 := by omega\n")
        err_diags = [d for d in diags if d.get("severity") == 1]
        probes["lsp_rejects_invalid_proof"] = {
            "ok": len(err_diags) > 0,
            "elapsed_ms": round(dt_ms, 1),
            "error_count": len(err_diags),
        }
    finally:
        w.stop()

    return probes


def main() -> int:
    parser = argparse.ArgumentParser(description="Mathua Phase 3 Lean 4 resource benchmark.")
    parser.add_argument("--workers", default="1,2,4,8", help="Comma-separated concurrent worker counts.")
    parser.add_argument("--oneshot-runs", type=int, default=3, help="Number of one-shot runs per tier.")
    parser.add_argument("--memory-mb", type=int, default=2048, help="Lean -M heap cap in MB.")
    parser.add_argument("--skip-full-mathlib", action="store_true", help="Skip full `import Mathlib` tier.")
    parser.add_argument("--no-bwrap", action="store_true", help="Force unsandboxed execution.")
    parser.add_argument("--json-out", default="", help="Optional path to write full JSON report.")
    args = parser.parse_args()

    worker_counts = [int(x.strip()) for x in args.workers.split(",") if x.strip()]
    lean_bin = resolve_lean_bin()
    lean_ver = subprocess.run([lean_bin, "--version"], capture_output=True, text=True, check=True).stdout.strip()

    init_lean_path = get_lean_path("init_std")
    mathlib_lean_path = get_lean_path("selective_mathlib")

    bwrap_ok, bwrap_note = (False, "disabled by --no-bwrap") if args.no_bwrap else check_bwrap_usable(lean_bin, init_lean_path)

    mem_total_gb = 0.0
    if Path("/proc/meminfo").exists():
        for line in Path("/proc/meminfo").read_text(encoding="utf-8").splitlines():
            if line.startswith("MemTotal:"):
                mem_total_gb = round(int(line.split()[1]) / (1024.0 * 1024.0), 2)
                break

    report: dict = {
        "host": {
            "platform": platform.platform(),
            "arch": platform.machine(),
            "cpus": os.cpu_count(),
            "ram_gb": mem_total_gb,
            "hostname": socket.gethostname(),
            "lean_version": lean_ver,
            "toolchain_pin": (FORMAL_DIR / "lean-toolchain").read_text(encoding="utf-8").strip(),
            "bwrap_available": bwrap_ok,
            "bwrap_note": bwrap_note,
        },
        "tiers": {},
        "sandbox_probes": run_sandbox_probes(lean_bin, init_lean_path, bwrap_ok),
    }

    tiers_to_run = ["init_std", "selective_mathlib"]
    if not args.skip_full_mathlib:
        tiers_to_run.append("full_mathlib")

    for tier in tiers_to_run:
        lp = init_lean_path if tier == "init_std" else mathlib_lean_path
        t_workers = worker_counts if tier != "full_mathlib" else [w for w in worker_counts if w <= 2]
        t_mem_cap = args.memory_mb if tier != "full_mathlib" else max(args.memory_mb, 8192)
        t_runs = args.oneshot_runs if tier != "full_mathlib" else 1
        print(f"=== Benchmarking tier: {tier} ({TIER_SNIPPETS[tier]['label']}) ===", flush=True)
        oneshot_native = run_oneshot_bench(lean_bin, lp, tier, use_bwrap=False, runs=t_runs, memory_mb=t_mem_cap)
        oneshot_bwrap = (
            run_oneshot_bench(lean_bin, lp, tier, use_bwrap=True, runs=t_runs, memory_mb=t_mem_cap)
            if bwrap_ok
            else {"ok": False, "skipped": bwrap_note}
        )
        lsp_conc = run_lsp_concurrency_bench(
            lean_bin, lp, tier, use_bwrap=bwrap_ok, worker_counts=t_workers, memory_mb=t_mem_cap
        )
        report["tiers"][tier] = {
            "label": TIER_SNIPPETS[tier]["label"],
            "oneshot_native": oneshot_native,
            "oneshot_bwrap": oneshot_bwrap,
            "lsp_concurrency": lsp_conc,
        }

    if args.json_out:
        Path(args.json_out).parent.mkdir(parents=True, exist_ok=True)
        Path(args.json_out).write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")

    print(json.dumps(report, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
