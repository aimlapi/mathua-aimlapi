#!/usr/bin/env python3
"""Prune a Mathlib .lake cache to the modules used by the live verifier.

`lake exe cache get` downloads the complete Mathlib build cache, about 7 GB
after unpacking. The verifier only serves proofs with the selective Mathlib
imports below, so keeping the full cache makes the runtime image exceed Fly's
8 GiB rootfs unpack limit. Compute the transitive import closure from the
pinned sources and keep only the four artifacts Lean 4.28 loads for each
module: .olean, .olean.server, .olean.private and .ir.
"""
from __future__ import annotations

import os
import re
import sys
from pathlib import Path

ROOTS = (
    "Mathlib.Algebra.Group.Basic",
    "Mathlib.Data.Int.ModEq",
    "Mathlib.Data.Nat.Basic",
    "Mathlib.Data.Nat.Prime.Basic",
    "Mathlib.Data.Real.Basic",
    "Mathlib.Tactic.Linarith",
    "Mathlib.Tactic.Ring",
)
ARTIFACT_SUFFIXES = (".olean", ".olean.server", ".olean.private", ".ir")
IMPORT_RE = re.compile(
    r"^\s*(?:(?:public|private|meta)\s+)*import\s+(?:all\s+)?([A-Za-z0-9_.]+)",
    re.MULTILINE,
)


def collect_sources(packages: Path) -> dict[str, Path]:
    sources: dict[str, Path] = {}
    for package in packages.iterdir():
        if not package.is_dir():
            continue
        for path in package.rglob("*.lean"):
            rel = path.relative_to(package)
            if not rel.parts or rel.parts[0] in (".lake", ".git"):
                continue
            sources.setdefault(".".join(rel.with_suffix("").parts), path)
    return sources


def import_closure(sources: dict[str, Path], roots: tuple[str, ...]) -> set[str]:
    seen: set[str] = set()
    stack = list(roots)
    while stack:
        module = stack.pop()
        if module in seen:
            continue
        seen.add(module)
        source = sources.get(module)
        if source is None:
            continue
        text = source.read_text(encoding="utf-8", errors="ignore")
        for imported in IMPORT_RE.findall(text):
            if imported not in seen:
                stack.append(imported)
    return seen


def keep_paths(packages: Path, modules: set[str]) -> set[Path]:
    kept: set[Path] = set()
    lib_roots = []
    for package in packages.iterdir():
        if not package.is_dir():
            continue
        lib = package / ".lake" / "build" / "lib" / "lean"
        if lib.is_dir():
            lib_roots.append(lib)
    for module in modules:
        rel = Path(*module.split("."))
        for lib in lib_roots:
            for suffix in ARTIFACT_SUFFIXES:
                candidate = lib / (str(rel) + suffix)
                if candidate.is_file() and not candidate.is_symlink():
                    kept.add(candidate.resolve())
    return kept


def main() -> int:
    if len(sys.argv) != 2:
        print("usage: prune_lean4_cache.py <formal/mathlib/.lake>", file=sys.stderr)
        return 2
    lake = Path(sys.argv[1]).resolve()
    packages = lake / "packages"
    if not packages.is_dir():
        print(f"missing packages directory: {packages}", file=sys.stderr)
        return 1

    sources = collect_sources(packages)
    missing_roots = [root for root in ROOTS if root not in sources]
    if missing_roots:
        print(f"missing import roots: {', '.join(missing_roots)}", file=sys.stderr)
        return 1
    modules = import_closure(sources, ROOTS)
    kept = keep_paths(packages, modules)

    removed = 0
    for root, dirs, files in os.walk(lake, topdown=False, followlinks=False):
        for name in files:
            path = Path(root) / name
            if path.is_symlink() or path.resolve() not in kept:
                path.unlink()
                removed += 1
        for name in dirs:
            path = Path(root) / name
            if path.is_symlink():
                path.unlink()
                removed += 1
                continue
            try:
                path.rmdir()
            except OSError:
                pass

    print(f"kept {len(kept)} artifacts for {len(modules)} modules, removed {removed} paths")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
