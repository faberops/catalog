"""Unit tests for scripts/bump-faber-ref.py."""

from __future__ import annotations

import importlib.util
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT_PATH = Path(__file__).resolve().parent / "bump-faber-ref.py"
SPEC = importlib.util.spec_from_file_location("bump_faber_ref", SCRIPT_PATH)
assert SPEC and SPEC.loader
bump = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(bump)

VALIDATE_TEMPLATE = """\
name: Validate Catalog
env:
  FABER_REF: ${{ inputs.faber_ref || vars.FABER_REF || 'v2.4.6' }}
"""

RELEASE_TEMPLATE = """\
name: Release Catalog OCI Artifact
env:
  FABER_REF: ${{ inputs.faber_ref || vars.FABER_REF || 'v2.4.6' }}
"""


def run_git(repo: Path, *args: str) -> None:
    subprocess.run(
        ["git", "-C", str(repo), *args],
        check=True,
        capture_output=True,
        text=True,
    )


def init_catalog(root: Path, validate_text: str = VALIDATE_TEMPLATE, release_text: str = RELEASE_TEMPLATE) -> None:
    workflows = root / ".github" / "workflows"
    workflows.mkdir(parents=True, exist_ok=True)
    (workflows / "validate.yaml").write_text(validate_text, encoding="utf-8")
    (workflows / "release.yaml").write_text(release_text, encoding="utf-8")
    crds = root / "schemas" / "crds"
    crds.mkdir(parents=True, exist_ok=True)
    (crds / "faberops.dev_playbooks.yaml").write_text("kind: CustomResourceDefinition\nversion: old\n", encoding="utf-8")
    (crds / "faberops.dev_obsolete.yaml").write_text("kind: CustomResourceDefinition\n", encoding="utf-8")


def init_faber_repo(repo: Path) -> None:
    repo.mkdir(parents=True, exist_ok=True)
    run_git(repo, "init")
    run_git(repo, "config", "user.name", "Test")
    run_git(repo, "config", "user.email", "test@example.com")

    (repo / "config" / "crd" / "bases").mkdir(parents=True)
    (repo / "cmd" / "faber-eval").mkdir(parents=True)
    (repo / "internal" / "eval").mkdir(parents=True)
    (repo / "config" / "crd" / "bases" / "faberops.dev_playbooks.yaml").write_text(
        "kind: CustomResourceDefinition\nversion: old\n", encoding="utf-8"
    )
    (repo / "config" / "crd" / "bases" / "faberops.dev_obsolete.yaml").write_text(
        "kind: CustomResourceDefinition\n", encoding="utf-8"
    )
    (repo / "cmd" / "faber-eval" / "main.go").write_text("package main\n", encoding="utf-8")
    (repo / "internal" / "eval" / "runner.go").write_text("package eval\n", encoding="utf-8")
    (repo / "README.md").write_text("# Faber\n", encoding="utf-8")

    run_git(repo, "add", ".")
    run_git(repo, "commit", "-m", "initial")
    run_git(repo, "tag", "v2.4.6")


class BumpFaberRefTest(unittest.TestCase):
    def test_parse_semver_tag(self) -> None:
        self.assertEqual(bump.parse_semver_tag("v2.4.6"), (2, 4, 6))
        self.assertGreater(bump.parse_semver_tag("v2.10.0"), bump.parse_semver_tag("v2.4.9"))
        for bad in ("2.4.6", "v2.4", "v2.4.6-rc1", "main", ""):
            with self.assertRaises(ValueError):
                bump.parse_semver_tag(bad)

    def test_read_pinned_ref_matches_and_detects_mismatch(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            init_catalog(root)
            self.assertEqual(bump.read_pinned_ref(root), "v2.4.6")

            mismatch = RELEASE_TEMPLATE.replace("v2.4.6", "v2.4.7")
            (root / ".github" / "workflows" / "release.yaml").write_text(mismatch, encoding="utf-8")
            with self.assertRaises(ValueError):
                bump.read_pinned_ref(root)

    def test_apply_skips_when_only_unrelated_files_change(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            (faber / "README.md").write_text("# Faber updated\n", encoding="utf-8")
            run_git(faber, "add", "README.md")
            run_git(faber, "commit", "-m", "docs update")
            run_git(faber, "tag", "v2.4.7")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.4.7")
            self.assertFalse(report["changed"])
            self.assertEqual(bump.read_pinned_ref(catalog), "v2.4.6")

    def test_apply_bumps_on_eval_change_without_touching_crds(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            (faber / "internal" / "eval" / "runner.go").write_text("package eval\n// v2\n", encoding="utf-8")
            run_git(faber, "add", "internal/eval/runner.go")
            run_git(faber, "commit", "-m", "eval change")
            run_git(faber, "tag", "v2.4.7")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.4.7")
            self.assertTrue(report["changed"])
            self.assertEqual(report["crds"], [])
            self.assertEqual(report["evals"], ["internal/eval/runner.go"])
            self.assertEqual(bump.read_pinned_ref(catalog), "v2.4.7")
            self.assertEqual(
                report["updated_files"],
                [".github/workflows/release.yaml", ".github/workflows/validate.yaml"],
            )

    def test_apply_bumps_and_syncs_crds_on_crd_change(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            crd_dir = faber / "config" / "crd" / "bases"
            (crd_dir / "faberops.dev_playbooks.yaml").write_text(
                "kind: CustomResourceDefinition\nversion: new\n", encoding="utf-8"
            )
            (crd_dir / "faberops.dev_obsolete.yaml").unlink()
            (crd_dir / "faberops.dev_new.yaml").write_text("kind: CustomResourceDefinition\n", encoding="utf-8")
            run_git(faber, "add", "-A")
            run_git(faber, "commit", "-m", "crd change")
            run_git(faber, "tag", "v2.5.0")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.5.0")
            self.assertTrue(report["changed"])
            self.assertEqual(bump.read_pinned_ref(catalog), "v2.5.0")
            self.assertIn("config/crd/bases/faberops.dev_playbooks.yaml", report["crds"])
            self.assertIn("config/crd/bases/faberops.dev_new.yaml", report["crds"])
            self.assertIn("config/crd/bases/faberops.dev_obsolete.yaml", report["crds"])

            self.assertEqual(
                (catalog / "schemas" / "crds" / "faberops.dev_playbooks.yaml").read_text(encoding="utf-8"),
                "kind: CustomResourceDefinition\nversion: new\n",
            )
            self.assertTrue((catalog / "schemas" / "crds" / "faberops.dev_new.yaml").exists())
            self.assertFalse((catalog / "schemas" / "crds" / "faberops.dev_obsolete.yaml").exists())

    def test_apply_syncs_crds_from_target_tag_not_head(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            crd_dir = faber / "config" / "crd" / "bases"
            (crd_dir / "faberops.dev_playbooks.yaml").write_text(
                "kind: CustomResourceDefinition\nversion: v2.5.0\n", encoding="utf-8"
            )
            (crd_dir / "faberops.dev_obsolete.yaml").unlink()
            (crd_dir / "faberops.dev_new.yaml").write_text("kind: CustomResourceDefinition\n", encoding="utf-8")
            run_git(faber, "add", "-A")
            run_git(faber, "commit", "-m", "crd change for v2.5.0")
            run_git(faber, "tag", "v2.5.0")

            # Advance HEAD past v2.5.0 with unreleased CRD changes so the working tree differs from target_ref.
            (crd_dir / "faberops.dev_playbooks.yaml").write_text(
                "kind: CustomResourceDefinition\nversion: unreleased-head\n", encoding="utf-8"
            )
            (crd_dir / "faberops.dev_unreleased.yaml").write_text("kind: CustomResourceDefinition\n", encoding="utf-8")
            run_git(faber, "add", "-A")
            run_git(faber, "commit", "-m", "unreleased crd change on main")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.5.0")
            self.assertTrue(report["changed"])
            self.assertEqual(bump.read_pinned_ref(catalog), "v2.5.0")
            self.assertEqual(
                (catalog / "schemas" / "crds" / "faberops.dev_playbooks.yaml").read_text(encoding="utf-8"),
                "kind: CustomResourceDefinition\nversion: v2.5.0\n",
            )
            self.assertTrue((catalog / "schemas" / "crds" / "faberops.dev_new.yaml").exists())
            self.assertFalse((catalog / "schemas" / "crds" / "faberops.dev_obsolete.yaml").exists())
            self.assertFalse((catalog / "schemas" / "crds" / "faberops.dev_unreleased.yaml").exists())

    def test_render_pr_body_has_no_forbidden_punctuation(self) -> None:
        report = {
            "changed": True,
            "current_ref": "v2.4.6",
            "target_ref": "v2.5.0",
            "crds": ["config/crd/bases/faberops.dev_playbooks.yaml"],
            "evals": ["cmd/faber-eval/main.go"],
        }
        for status in ("passed", "failed"):
            body = bump.render_pr_body(report, status)
            self.assertIn("v2.4.6", body)
            self.assertIn("v2.5.0", body)
            self.assertIn("config/crd/bases/faberops.dev_playbooks.yaml", body)
            self.assertIn("cmd/faber-eval/main.go", body)
            for forbidden in ("\u2014", "\u2013", ";", "..."):
                self.assertNotIn(forbidden, body)


if __name__ == "__main__":
    unittest.main()
