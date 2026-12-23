#!/usr/bin/env python3
"""Validate Mathua's Lean 4 formal verification manifest and run kernel checks.

Two modes:
  --manifest-only  Pure Python (no Lean toolchain required). Validates exact
                   toolchain/Mathlib pins, rejects duplicate targets, duplicate
                   declarations, orphan targets, unknown targets and missing
                   Phase 0 smoke coverage, checks live internal/reasoning/*.go
                   and data/concepts/*.json, and extracts real Lean declarations
                   after stripping nested block comments, line comments and
                   string/character literals.
  --verify         Runs --manifest-only, then builds MathuaCore + mathua-audit,
                   replays compiled .olean files through `leanchecker`, and runs
                   `mathua-audit` to reject sorryAx, unsafe declarations and
                   non-standard axioms. Builds MathuaFormal and uses Mathlib
                   only when manifest.json registers at least one MathuaFormal
                   target.

Usage:
  python3 scripts/check_formal.py --manifest-only
  python3 scripts/check_formal.py --verify
"""
from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FORMAL_DIR = ROOT / "formal"
MANIFEST_PATH = FORMAL_DIR / "manifest.json"
CORE_TOOLCHAIN = FORMAL_DIR / "lean-toolchain"
MATHLIB_DIR = FORMAL_DIR / "mathlib"
MATHLIB_TOOLCHAIN = MATHLIB_DIR / "lean-toolchain"
MATHLIB_LAKEFILE = MATHLIB_DIR / "lakefile.toml"
CONCEPTS_DIR = ROOT / "data" / "concepts"
LESSONS_JSON = ROOT / "data" / "lessons" / "lessons.json"
REASONING_DIR = ROOT / "internal" / "reasoning"

EXACT_TOOLCHAIN_RE = re.compile(r"^leanprover/lean4:(v\d+\.\d+\.\d+)$")
EXACT_REV_RE = re.compile(r'^\s*rev\s*=\s*"(v\d+\.\d+\.\d+)"\s*$', re.MULTILINE)

KIND_CONST_TO_VALUE = {
    "KindAssumption": "assumption_identification",
    "KindCounterexample": "counterexample_selection",
    "KindProofOrder": "proof_order",
    "KindFormalProof": "formal_proof",
}

REQUIRED_SMOKE_EXERCISE_KINDS = {
    "assumption_identification",
    "counterexample_selection",
    "proof_order",
}

VALID_TARGET_KINDS = {
    "reasoning_exercise",
    "lesson_theorem",
    "generator_invariant",
}

VALID_LIBRARIES = {"MathuaCore", "MathuaFormal"}

DECL_RE = re.compile(
    r"(?:^|\n)[ \t]*"
    r"(?:(?:private|protected|noncomputable|unsafe|partial|scoped|local|@[A-Za-z0-9_.\[\] ,]+)[ \t]+)*"
    r"(?P<kw>theorem|lemma|def|abbrev|axiom|opaque|structure|inductive|class)[ \t]+"
    r"(?P<name>[A-Za-z_][A-Za-z0-9_'.]*)"
)

NS_OPEN_RE = re.compile(r"^[ \t]*namespace[ \t]+([A-Za-z_][A-Za-z0-9_'.]*)\b")
NS_END_RE = re.compile(r"^[ \t]*end(?:[ \t]+([A-Za-z_][A-Za-z0-9_'.]*))?\s*$")
IMPORT_RE = re.compile(r"^[ \t]*import[ \t]+([A-Za-z_][A-Za-z0-9_.]*)\b")


def strip_lean_comments_and_strings(text: str) -> str:
    """Replace Lean comments (nested /- ... -/ and --) and string/char literals with spaces.

    Preserves newlines so line-anchored declaration and namespace scanning stays exact.
    """
    out: list[str] = []
    i = 0
    n = len(text)
    block_depth = 0

    while i < n:
        ch = text[i]
        nxt = text[i + 1] if i + 1 < n else ""

        if block_depth > 0:
            if ch == "/" and nxt == "-":
                block_depth += 1
                out.append("  ")
                i += 2
            elif ch == "-" and nxt == "/":
                block_depth -= 1
                out.append("  ")
                i += 2
            elif ch == "\n":
                out.append("\n")
                i += 1
            else:
                out.append(" ")
                i += 1
            continue

        # Block comment start
        if ch == "/" and nxt == "-":
            block_depth = 1
            out.append("  ")
            i += 2
            continue

        # Line comment start
        if ch == "-" and nxt == "-":
            while i < n and text[i] != "\n":
                out.append(" ")
                i += 1
            continue

        # Double-quoted string literal
        if ch == '"':
            out.append(" ")
            i += 1
            while i < n:
                c = text[i]
                if c == "\\" and i + 1 < n:
                    out.append("  ")
                    i += 2
                    continue
                if c == '"':
                    out.append(" ")
                    i += 1
                    break
                out.append("\n" if c == "\n" else " ")
                i += 1
            continue

        # Character literal (e.g. 'a' or '\n'); ignore identifier primes like x'
        if ch == "'" and (i == 0 or not (text[i - 1].isalnum() or text[i - 1] in "_'")):
            end_idx = -1
            if i + 2 < n and text[i + 1] != "\\" and text[i + 1] != "\n" and text[i + 2] == "'":
                end_idx = i + 3
            elif i + 3 < n and text[i + 1] == "\\" and text[i + 3] == "'":
                end_idx = i + 4
            if end_idx != -1:
                out.append(" " * (end_idx - i))
                i = end_idx
                continue

        out.append(ch)
        i += 1

    return "".join(out)


def extract_lean_declarations(text: str) -> tuple[dict[str, str], list[str], list[str]]:
    """Extract fully-qualified public declaration names, imports and forbidden tokens.

    Returns (decls_to_kind, imports, forbidden_hits).
    Comment and string contents are stripped before matching.
    """
    stripped = strip_lean_comments_and_strings(text)
    ns_stack: list[list[str]] = []
    decls: dict[str, str] = {}
    imports: list[str] = []
    forbidden: list[str] = []

    for lineno, line in enumerate(stripped.splitlines(), 1):
        imp = IMPORT_RE.match(line)
        if imp:
            imports.append(imp.group(1))
            continue

        ns_open = NS_OPEN_RE.match(line)
        if ns_open:
            ns_stack.append(ns_open.group(1).split("."))
            continue

        ns_end = NS_END_RE.match(line)
        if ns_end:
            target_ns = ns_end.group(1)
            if ns_stack:
                if target_ns is None:
                    ns_stack.pop()
                else:
                    parts = target_ns.split(".")
                    if ns_stack[-1] == parts:
                        ns_stack.pop()
                    else:
                        # Handle section end vs namespace end cleanly
                        for idx in range(len(ns_stack) - 1, -1, -1):
                            if ns_stack[idx] == parts:
                                ns_stack.pop(idx)
                                break
            continue

        # Static safety checks on non-comment, non-string proof code
        if re.search(r"\bsorry\b", line):
            forbidden.append(f"line {lineno}: contains 'sorry'")
        if re.search(r"(?:^|[ \t])unsafe\b", line):
            forbidden.append(f"line {lineno}: contains 'unsafe'")
        if re.search(r"(?:^|[ \t])axiom\b", line):
            forbidden.append(f"line {lineno}: declares custom 'axiom'")
        if re.search(r"@\[[^\]]*\b(?:extern|implemented_by)\b", line):
            forbidden.append(f"line {lineno}: uses '@[extern]' or '@[implemented_by]'")

        m = DECL_RE.match(line)
        if m:
            prefix = line[: m.start("kw")]
            if re.search(r"\bprivate\b", prefix):
                continue
            raw_name = m.group("name")
            flat_ns = [seg for frame in ns_stack for seg in frame]
            full_name = ".".join(flat_ns + [raw_name]) if flat_ns else raw_name
            decls[full_name] = m.group("kw")

    return decls, imports, forbidden


def load_live_concepts(concepts_dir: Path = CONCEPTS_DIR) -> set[str]:
    concepts: set[str] = set()
    for path in sorted(concepts_dir.glob("*.json")):
        if path.name == "enrichment.json":
            continue
        data = json.loads(path.read_text(encoding="utf-8"))
        items = data if isinstance(data, list) else data.get("concepts", [])
        for row in items:
            if isinstance(row, dict) and "id" in row:
                concepts.add(row["id"])
    return concepts


def load_live_lessons(lessons_json: Path = LESSONS_JSON) -> set[str]:
    rows = json.loads(lessons_json.read_text(encoding="utf-8"))
    return {row["concept_id"] for row in rows if isinstance(row, dict) and "concept_id" in row}


def load_live_reasoning_exercises(reasoning_dir: Path = REASONING_DIR) -> dict[str, dict[str, str]]:
    """Parse live Reasoning Lab Exercise entries from internal/reasoning/catalogue_*.go."""
    exercises: dict[str, dict[str, str]] = {}
    id_re = re.compile(r'^\t\tID:\s*"([^"]+)",\s*$')
    concept_re = re.compile(r'^\t\tConceptID:\s*"([^"]+)",\s*$')
    kind_re = re.compile(r"^\t\tKind:\s*(Kind[A-Za-z]+),\s*$")

    for path in sorted(reasoning_dir.glob("catalogue_*.go")):
        current: dict[str, str] | None = None
        for line in path.read_text(encoding="utf-8").splitlines():
            m_id = id_re.match(line)
            if m_id:
                current = {"id": m_id.group(1), "file": path.name}
                exercises[current["id"]] = current
                continue
            if current is None:
                continue
            m_c = concept_re.match(line)
            if m_c:
                current["concept_id"] = m_c.group(1)
                continue
            m_k = kind_re.match(line)
            if m_k:
                const_name = m_k.group(1)
                current["kind"] = KIND_CONST_TO_VALUE.get(const_name, const_name)
                continue
    return exercises


def module_to_path(library: str, module: str, formal_dir: Path = FORMAL_DIR) -> Path:
    base = formal_dir if library == "MathuaCore" else formal_dir / "mathlib"
    return base / (module.replace(".", "/") + ".lean")


def validate_manifest(
    formal_dir: Path = FORMAL_DIR,
    concepts_dir: Path = CONCEPTS_DIR,
    lessons_json: Path = LESSONS_JSON,
    reasoning_dir: Path = REASONING_DIR,
) -> tuple[list[str], dict]:
    """Validate formal/manifest.json, toolchain pins and Lean declarations."""
    errors: list[str] = []
    manifest_path = formal_dir / "manifest.json"
    core_tc_path = formal_dir / "lean-toolchain"
    mathlib_tc_path = formal_dir / "mathlib" / "lean-toolchain"
    mathlib_lake_path = formal_dir / "mathlib" / "lakefile.toml"

    if not manifest_path.exists():
        return [f"missing manifest: {manifest_path}"], {}

    try:
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    except Exception as exc:
        return [f"invalid JSON in {manifest_path}: {exc}"], {}

    # 1. Exact toolchain and Mathlib version pinning
    if not core_tc_path.exists():
        errors.append(f"missing {core_tc_path}")
        core_tc = ""
    else:
        core_tc = core_tc_path.read_text(encoding="utf-8").strip()
        m_tc = EXACT_TOOLCHAIN_RE.match(core_tc)
        if not m_tc:
            errors.append(
                f"{core_tc_path}: must pin an exact release like 'leanprover/lean4:v4.28.0', got {core_tc!r}"
            )
        else:
            pinned_tag = m_tc.group(1)
            if manifest.get("toolchain") != core_tc:
                errors.append(
                    f"manifest toolchain {manifest.get('toolchain')!r} disagrees with {core_tc_path} ({core_tc!r})"
                )
            if manifest.get("mathlib_rev") != pinned_tag:
                errors.append(
                    f"manifest mathlib_rev {manifest.get('mathlib_rev')!r} disagrees with Lean tag {pinned_tag!r}"
                )
            if not mathlib_tc_path.exists():
                errors.append(f"missing {mathlib_tc_path}")
            else:
                ml_tc = mathlib_tc_path.read_text(encoding="utf-8").strip()
                if ml_tc != core_tc:
                    errors.append(
                        f"{mathlib_tc_path} ({ml_tc!r}) disagrees with {core_tc_path} ({core_tc!r})"
                    )
            if not mathlib_lake_path.exists():
                errors.append(f"missing {mathlib_lake_path}")
            else:
                lake_txt = mathlib_lake_path.read_text(encoding="utf-8")
                m_rev = EXACT_REV_RE.search(lake_txt)
                if not m_rev:
                    errors.append(f"{mathlib_lake_path}: missing exact mathlib rev = \"vX.Y.Z\"")
                elif m_rev.group(1) != pinned_tag:
                    errors.append(
                        f"{mathlib_lake_path}: mathlib rev {m_rev.group(1)!r} disagrees with Lean tag {pinned_tag!r}"
                    )

    # 2. Load live Mathua authorities
    live_concepts = load_live_concepts(concepts_dir)
    live_lessons = load_live_lessons(lessons_json)
    live_reasoning = load_live_reasoning_exercises(reasoning_dir)

    targets = manifest.get("targets")
    if not isinstance(targets, list) or not targets:
        errors.append("manifest 'targets' must be a non-empty list")
        return errors, manifest

    seen_targets: set[str] = set()
    seen_decls: dict[str, str] = {}
    parsed_modules: dict[Path, tuple[dict[str, str], list[str], list[str]]] = {}
    referenced_files: set[Path] = set()
    target_by_id: dict[str, dict] = {}
    mathua_core_imports: set[str] = set()
    mathua_formal_imports: set[str] = set()

    core_root = formal_dir / "MathuaCore.lean"
    if core_root.exists():
        _, root_imports, _ = extract_lean_declarations(core_root.read_text(encoding="utf-8"))
        mathua_core_imports = set(root_imports)
    else:
        errors.append(f"missing root library file: {core_root}")

    formal_root = formal_dir / "mathlib" / "MathuaFormal.lean"
    if formal_root.exists():
        _, formal_root_imports, _ = extract_lean_declarations(formal_root.read_text(encoding="utf-8"))
        mathua_formal_imports = set(formal_root_imports)
    else:
        errors.append(f"missing root library file: {formal_root}")

    # 3. Validate each registered target
    for idx, entry in enumerate(targets):
        if not isinstance(entry, dict):
            errors.append(f"targets[{idx}]: entry must be a JSON object")
            continue

        tid = entry.get("target_id", "")
        kind = entry.get("kind", "")
        lib = entry.get("library", "")
        mod = entry.get("module", "")
        concept_id = entry.get("concept_id", "")
        decls = entry.get("declarations")

        if not tid or not isinstance(tid, str):
            errors.append(f"targets[{idx}]: missing string target_id")
            continue

        if tid in seen_targets:
            errors.append(f"duplicate target_id in manifest: {tid!r}")
        else:
            seen_targets.add(tid)
            target_by_id[tid] = entry

        if kind not in VALID_TARGET_KINDS:
            errors.append(f"target {tid!r}: unknown kind {kind!r}")

        if lib not in VALID_LIBRARIES:
            errors.append(f"target {tid!r}: unknown library {lib!r}")

        if not mod or not isinstance(mod, str):
            errors.append(f"target {tid!r}: missing string module")
            continue

        if lib in VALID_LIBRARIES and not (mod == lib or mod.startswith(lib + ".")):
            errors.append(f"target {tid!r}: module {mod!r} does not belong to library {lib!r}")

        # Validate live target existence (rejects unknown and orphan targets)
        if kind == "reasoning_exercise":
            if tid not in live_reasoning:
                errors.append(
                    f"orphan or unknown reasoning target {tid!r}: not found in internal/reasoning/catalogue_*.go"
                )
            else:
                ex = live_reasoning[tid]
                if concept_id != ex.get("concept_id"):
                    errors.append(
                        f"target {tid!r}: concept_id {concept_id!r} disagrees with Go catalogue ({ex.get('concept_id')!r})"
                    )
                ex_kind = entry.get("exercise_kind", "")
                if ex_kind != ex.get("kind"):
                    errors.append(
                        f"target {tid!r}: exercise_kind {ex_kind!r} disagrees with Go catalogue ({ex.get('kind')!r})"
                    )
                if concept_id not in live_concepts:
                    errors.append(f"target {tid!r}: concept_id {concept_id!r} not in data/concepts/*.json")
        elif kind == "lesson_theorem":
            if tid not in live_concepts or tid not in live_lessons:
                errors.append(f"orphan or unknown lesson target {tid!r}: not mapped in concepts/lessons")
            if concept_id and concept_id != tid:
                errors.append(f"target {tid!r}: lesson_theorem concept_id {concept_id!r} must match target_id")
        elif kind == "generator_invariant":
            if concept_id not in live_concepts:
                errors.append(f"orphan or unknown generator target {tid!r}: concept_id {concept_id!r} not in data/concepts/*.json")

        # Validate module file & declarations
        if not isinstance(decls, list) or not decls:
            errors.append(f"target {tid!r}: declarations must be a non-empty list")
            continue

        mod_path = module_to_path(lib, mod, formal_dir)
        referenced_files.add(mod_path.resolve())
        if not mod_path.exists():
            errors.append(f"target {tid!r}: missing Lean file {mod_path}")
            continue

        if lib == "MathuaCore" and mod not in mathua_core_imports:
            errors.append(f"target {tid!r}: module {mod!r} is not imported by formal/MathuaCore.lean")
        if lib == "MathuaFormal" and mod not in mathua_formal_imports:
            errors.append(f"target {tid!r}: module {mod!r} is not imported by formal/mathlib/MathuaFormal.lean")

        if mod_path not in parsed_modules:
            parsed_modules[mod_path] = extract_lean_declarations(mod_path.read_text(encoding="utf-8"))

        mod_decls, mod_imports, mod_forbidden = parsed_modules[mod_path]

        if lib == "MathuaCore":
            for imp in mod_imports:
                if imp == "Mathlib" or imp.startswith("Mathlib."):
                    errors.append(
                        f"target {tid!r}: MathuaCore module {mod!r} must stay on Init/Std only (found 'import {imp}')"
                    )

        for hit in mod_forbidden:
            errors.append(f"{mod_path}: forbidden construct in proof module ({hit})")

        for decl in decls:
            if not isinstance(decl, str) or not decl:
                errors.append(f"target {tid!r}: declaration must be a non-empty string")
                continue
            if decl in seen_decls:
                errors.append(
                    f"duplicate declaration {decl!r}: registered by both {seen_decls[decl]!r} and {tid!r}"
                )
            else:
                seen_decls[decl] = tid
            if decl not in mod_decls:
                errors.append(
                    f"target {tid!r}: declaration {decl!r} not found in {mod_path} (comments and strings ignored)"
                )

    # 4. Reject orphan proof files and unregistered public theorems in proof modules
    for mod_path, (mod_decls, _, _) in parsed_modules.items():
        for decl_name, kw in mod_decls.items():
            if kw in ("theorem", "lemma") and decl_name not in seen_decls:
                errors.append(
                    f"orphan theorem {decl_name!r} in {mod_path}: public theorem not registered in manifest.json"
                )

    proof_dirs = [
        formal_dir / "MathuaCore" / "Smoke",
        formal_dir / "MathuaCore" / "Reasoning",
        formal_dir / "MathuaCore" / "Generators",
        formal_dir / "mathlib" / "MathuaFormal" / "Reasoning",
        formal_dir / "mathlib" / "MathuaFormal" / "Lessons",
    ]
    for pdir in proof_dirs:
        if not pdir.exists():
            continue
        for lean_file in sorted(pdir.rglob("*.lean")):
            if lean_file.resolve() not in referenced_files:
                errors.append(f"orphan Lean proof file not referenced by manifest.json: {lean_file}")

    # 5. Enforce complete coverage of Phase 0 smoke targets across all three exercise kinds
    required_smoke = manifest.get("required_smoke_targets")
    if not isinstance(required_smoke, list) or not required_smoke:
        errors.append("manifest missing non-empty 'required_smoke_targets'")
    else:
        seen_req: set[str] = set()
        covered_kinds: set[str] = set()
        for smoke_id in required_smoke:
            if smoke_id in seen_req:
                errors.append(f"duplicate entry in required_smoke_targets: {smoke_id!r}")
                continue
            seen_req.add(smoke_id)
            if smoke_id not in target_by_id:
                errors.append(f"missing required Phase 0 smoke target in manifest: {smoke_id!r}")
                continue
            entry = target_by_id[smoke_id]
            if entry.get("library") != "MathuaCore":
                errors.append(f"smoke target {smoke_id!r} must use library 'MathuaCore' (Init/Std only)")
            ex_kind = entry.get("exercise_kind", "")
            if ex_kind:
                covered_kinds.add(ex_kind)
        missing_kinds = sorted(REQUIRED_SMOKE_EXERCISE_KINDS - covered_kinds)
        if missing_kinds:
            errors.append(
                f"Phase 0 smoke targets do not cover all three Reasoning Lab exercise kinds; missing: {missing_kinds}"
            )

    return errors, manifest


def run_cmd(cmd: list[str], cwd: Path) -> int:
    print(f"$ (cd {cwd.relative_to(ROOT)} && {' '.join(cmd)})")
    res = subprocess.run(cmd, cwd=cwd)
    return res.returncode


def run_verify(formal_dir: Path = FORMAL_DIR) -> int:
    errors, manifest = validate_manifest(formal_dir=formal_dir)
    if errors:
        for e in errors:
            print(f"ERROR: {e}", file=sys.stderr)
        return 1

    lake = shutil.which("lake")
    if not lake:
        print(
            "ERROR: 'lake' is not on PATH. Install elan and the toolchain in formal/lean-toolchain "
            f"({(formal_dir / 'lean-toolchain').read_text(encoding='utf-8').strip()}) to run --verify.",
            file=sys.stderr,
        )
        return 1

    # 1. Build and kernel-check MathuaCore (zero Mathlib download)
    for cmd in (
        ["lake", "build", "MathuaCore", "mathua-audit"],
        ["lake", "env", "leanchecker", "MathuaCore"],
        ["lake", "exe", "mathua-audit", "manifest.json", "MathuaCore"],
    ):
        rc = run_cmd(cmd, formal_dir)
        if rc != 0:
            return rc

    # 2. Conditionally build and check MathuaFormal only when manifest registers MathuaFormal targets
    mathlib_targets = [
        t for t in manifest.get("targets", []) if t.get("library") == "MathuaFormal"
    ]
    if not mathlib_targets:
        print("OK: MathuaFormal has 0 registered targets; skipping Mathlib build and cache.")
        return 0

    mathlib_dir = formal_dir / "mathlib"
    rc = run_cmd(["lake", "build", "MathuaFormal"], mathlib_dir)
    if rc != 0:
        return rc
    # `leanchecker MathuaFormal` treats the argument as a prefix and replays
    # every matching module concurrently, which can exceed host memory once the
    # library has many Mathlib-backed modules. Replay each registered module in
    # turn instead: every module still goes through the kernel checker, but the
    # peak memory stays bounded by one replay environment.
    modules = sorted({t["module"] for t in mathlib_targets if t.get("module")})
    for module in modules:
        rc = run_cmd(["lake", "env", "leanchecker", module], mathlib_dir)
        if rc != 0:
            return rc

    return run_cmd(
        ["lake", "env", str(formal_dir / ".lake" / "build" / "bin" / "mathua-audit"), str(formal_dir / "manifest.json"), "MathuaFormal"],
        mathlib_dir,
    )


def main() -> int:
    parser = argparse.ArgumentParser(description="Check Mathua Lean 4 formal verification manifest.")
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument(
        "--manifest-only",
        action="store_true",
        help="Run pure-Python manifest, toolchain pin and declaration checks (no Lean toolchain needed).",
    )
    group.add_argument(
        "--verify",
        action="store_true",
        help="Run manifest checks plus lake build, leanchecker and Audit.lean.",
    )
    group.add_argument(
        "--needs-mathlib",
        action="store_true",
        help="Print 'true' if manifest.json registers any MathuaFormal target, else 'false'.",
    )
    args = parser.parse_args()

    if args.needs_mathlib:
        manifest = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
        needs = any(t.get("library") == "MathuaFormal" for t in manifest.get("targets", []))
        print("true" if needs else "false")
        return 0

    if args.manifest_only:
        errors, manifest = validate_manifest()
        if errors:
            for e in errors:
                print(f"ERROR: {e}", file=sys.stderr)
            return 1
        targets = manifest["targets"]
        decl_count = sum(len(t["declarations"]) for t in targets)
        print(
            f"OK: formal manifest valid ({len(targets)} targets, {decl_count} declarations, "
            f"toolchain {manifest['toolchain']}, mathlib {manifest['mathlib_rev']})"
        )
        return 0

    return run_verify()


if __name__ == "__main__":
    raise SystemExit(main())
