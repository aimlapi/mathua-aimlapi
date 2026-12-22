#!/usr/bin/env python3
"""Unit tests for scripts/check_formal.py."""
from __future__ import annotations

import json
import shutil
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check_formal


class CheckFormalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = Path(tempfile.mkdtemp(prefix="mathua-formal-test-"))
        self.formal = self.tmp / "formal"
        shutil.copytree(check_formal.FORMAL_DIR, self.formal, ignore=shutil.ignore_patterns(".lake"))

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp)

    def _load_manifest(self) -> dict:
        return json.loads((self.formal / "manifest.json").read_text(encoding="utf-8"))

    def _save_manifest(self, data: dict) -> None:
        (self.formal / "manifest.json").write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")

    def test_live_manifest_passes(self) -> None:
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertEqual(errors, [])

    def test_rejects_duplicate_target(self) -> None:
        m = self._load_manifest()
        m["targets"].append(dict(m["targets"][0]))
        self._save_manifest(m)
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("duplicate target_id" in e for e in errors), errors)

    def test_rejects_duplicate_declaration(self) -> None:
        m = self._load_manifest()
        m["targets"][0]["declarations"].append(m["targets"][0]["declarations"][0])
        self._save_manifest(m)
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("duplicate declaration" in e for e in errors), errors)

    def test_rejects_unknown_or_orphan_target(self) -> None:
        m = self._load_manifest()
        m["targets"][0]["target_id"] = "reason.assumption.does_not_exist"
        self._save_manifest(m)
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("orphan or unknown reasoning target" in e for e in errors), errors)

    def test_rejects_missing_smoke_coverage(self) -> None:
        m = self._load_manifest()
        m["required_smoke_targets"] = ["reason.assumption.induction_parts"]
        self._save_manifest(m)
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("do not cover all three Reasoning Lab exercise kinds" in e for e in errors), errors)

    def test_ignores_declarations_in_comments_and_strings(self) -> None:
        sample = '''
namespace Fake
-- theorem ghost_line_comment : True := trivial
/-
  theorem ghost_block_comment : True := trivial
  /- nested block comment
     theorem ghost_nested_comment : True := trivial
  -/
  still in comment: theorem ghost_after_nested : True := trivial
-/
def note : String := "theorem ghost_in_string : True := trivial"
theorem real_thm : True := trivial
end Fake
'''
        decls, _, _ = check_formal.extract_lean_declarations(sample)
        self.assertIn("Fake.real_thm", decls)
        self.assertNotIn("Fake.ghost_line_comment", decls)
        self.assertNotIn("Fake.ghost_block_comment", decls)
        self.assertNotIn("Fake.ghost_nested_comment", decls)
        self.assertNotIn("Fake.ghost_after_nested", decls)
        self.assertNotIn("Fake.ghost_in_string", decls)

    def test_rejects_mathlib_import_in_mathua_core(self) -> None:
        smoke_file = self.formal / "MathuaCore" / "Smoke" / "Reasoning.lean"
        smoke_file.write_text("import Mathlib.Data.Nat.Basic\n" + smoke_file.read_text(encoding="utf-8"), encoding="utf-8")
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("must stay on Init/Std only" in e for e in errors), errors)

    def test_rejects_non_exact_toolchain_pin(self) -> None:
        (self.formal / "lean-toolchain").write_text(">= v4.28.0\n", encoding="utf-8")
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("must pin an exact release" in e for e in errors), errors)

    def test_rejects_orphan_lean_file(self) -> None:
        orphan = self.formal / "MathuaCore" / "Smoke" / "Orphan.lean"
        orphan.write_text("theorem unused_file_thm : True := trivial\n", encoding="utf-8")
        errors, _ = check_formal.validate_manifest(formal_dir=self.formal)
        self.assertTrue(any("orphan Lean proof file" in e for e in errors), errors)


if __name__ == "__main__":
    unittest.main()
