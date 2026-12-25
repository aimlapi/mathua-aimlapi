#!/usr/bin/env python3
"""Regression tests for scripts/bench_lean4.py."""
from __future__ import annotations

import io
import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent))
import bench_lean4


class FakeStdin:
    def __init__(self, writes: list[bytes]) -> None:
        self.writes = writes
        self.closed = False

    def write(self, data: bytes) -> int:
        self.writes.append(data)
        return len(data)

    def close(self) -> None:
        self.closed = True


class FakePopen:
    """Reproduce Python 3.11 communicate() failing on a closed stdin pipe."""

    instances: list[FakePopen] = []

    def __init__(self, cmd: list[str], **kwargs: object) -> None:
        self.cmd = cmd
        self.kwargs = kwargs
        self.writes: list[bytes] = []
        self._stdin = FakeStdin(self.writes)
        self.stdin: FakeStdin | None = self._stdin
        self.stdout = io.BytesIO()
        self.stderr = io.BytesIO()
        self.returncode = 0
        FakePopen.instances.append(self)

    def poll(self) -> int:
        return self.returncode

    def communicate(self) -> tuple[bytes, bytes]:
        if self.stdin is not None:
            raise ValueError("flush of closed file")
        return self.stdout.getvalue(), self.stderr.getvalue()


class BenchLeanPathTests(unittest.TestCase):
    def test_get_lean_path_reads_manifest_without_lake(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            formal = root / "formal"
            mathlib = formal / "mathlib"
            mathlib.mkdir(parents=True)
            manifest = {
                "packages": [
                    {"name": "mathlib"},
                    {"name": "plausible"},
                    {"name": "batteries"},
                    {"name": "Cli"},
                ]
            }
            (mathlib / "lake-manifest.json").write_text(json.dumps(manifest), encoding="utf-8")
            toolchain = root / "toolchain"
            with (
                mock.patch.object(bench_lean4, "FORMAL_DIR", formal),
                mock.patch.object(bench_lean4, "MATHLIB_DIR", mathlib),
                mock.patch.object(bench_lean4, "_lean_prefix", return_value=toolchain),
                mock.patch.object(
                    bench_lean4.subprocess,
                    "run",
                    side_effect=AssertionError("get_lean_path must not invoke lake or lean"),
                ),
            ):
                value = bench_lean4.get_lean_path("selective_mathlib")

        expected = os.pathsep.join(
            [
                str(mathlib / ".lake/packages/Cli/.lake/build/lib/lean"),
                str(mathlib / ".lake/packages/batteries/.lake/build/lib/lean"),
                str(mathlib / ".lake/packages/plausible/.lake/build/lib/lean"),
                str(mathlib / ".lake/packages/mathlib/.lake/build/lib/lean"),
                str(mathlib / ".lake/build/lib/lean"),
                str(toolchain / "lib/lean"),
            ]
        )
        self.assertEqual(value, expected)

    def test_get_lean_path_init_std_project_paths(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            formal = root / "formal"
            formal.mkdir(parents=True)
            toolchain = root / "toolchain"
            with (
                mock.patch.object(bench_lean4, "FORMAL_DIR", formal),
                mock.patch.object(bench_lean4, "_lean_prefix", return_value=toolchain),
            ):
                value = bench_lean4.get_lean_path("init_std")

        expected = os.pathsep.join(
            [
                str(formal / ".lake/build/lib/lean"),
                str(toolchain / "lib/lean"),
            ]
        )
        self.assertEqual(value, expected)

    def test_resolve_lean_bin_uses_toolchain_prefix(self) -> None:
        with mock.patch.object(bench_lean4, "_lean_prefix", return_value=Path("/opt/lean")) as prefix:
            value = bench_lean4.resolve_lean_bin()
        self.assertEqual(value, str(Path("/opt/lean/bin/lean")))
        prefix.assert_called_once_with()


class BenchOneShotTests(unittest.TestCase):
    def test_run_oneshot_bench_clears_closed_stdin_before_communicate(self) -> None:
        FakePopen.instances.clear()
        with mock.patch.object(bench_lean4.subprocess, "Popen", FakePopen):
            result = bench_lean4.run_oneshot_bench(
                "/bin/lean",
                "/tmp/lean-lib",
                "init_std",
                use_bwrap=False,
                runs=1,
                memory_mb=512,
            )

        self.assertTrue(result["ok"])
        self.assertEqual(result["runs"], 1)
        self.assertEqual(len(FakePopen.instances), 1)
        proc = FakePopen.instances[0]
        self.assertIsNone(proc.stdin)
        self.assertTrue(proc._stdin.closed)
        self.assertEqual(proc.writes, [bench_lean4.TIER_SNIPPETS["init_std"]["warmup"].encode("utf-8")])


if __name__ == "__main__":
    unittest.main()
