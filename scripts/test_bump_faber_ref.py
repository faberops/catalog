"""Unit tests for scripts/bump-faber-ref.py."""

from __future__ import annotations

import base64
import importlib.util
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest import mock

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

    def test_build_file_changes_separates_additions_and_deletions(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            init_catalog(catalog)
            (catalog / "schemas" / "crds" / "faberops.dev_obsolete.yaml").unlink()

            changes = bump.build_file_changes(
                catalog,
                [
                    ".github/workflows/validate.yaml",
                    "schemas/crds/faberops.dev_playbooks.yaml",
                    "schemas/crds/faberops.dev_obsolete.yaml",
                ],
            )
            additions = {item["path"]: base64.b64decode(item["contents"]) for item in changes["additions"]}
            self.assertEqual(
                sorted(additions.keys()),
                [".github/workflows/validate.yaml", "schemas/crds/faberops.dev_playbooks.yaml"],
            )
            self.assertEqual(
                additions["schemas/crds/faberops.dev_playbooks.yaml"],
                b"kind: CustomResourceDefinition\nversion: old\n",
            )
            self.assertEqual(changes["deletions"], [{"path": "schemas/crds/faberops.dev_obsolete.yaml"}])

    def test_publish_bump_pr_dry_run_makes_no_api_calls(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            (faber / "config" / "crd" / "bases" / "faberops.dev_obsolete.yaml").unlink()
            (faber / "config" / "crd" / "bases" / "faberops.dev_new.yaml").write_text(
                "kind: CustomResourceDefinition\n", encoding="utf-8"
            )
            run_git(faber, "add", "-A")
            run_git(faber, "commit", "-m", "crd change")
            run_git(faber, "tag", "v2.5.0")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.5.0")
            with mock.patch.object(bump, "github_request") as mock_req:
                result = bump.publish_bump_pr(
                    catalog_root=catalog,
                    report=report,
                    repo="faberops/catalog",
                    base_branch="main",
                    branch="chore/bump-faber-ref-v2.5.0",
                    validation_status="passed",
                    dry_run=True,
                )
                mock_req.assert_not_called()

            self.assertEqual(result["status"], "dry_run")
            self.assertEqual(result["title"], "chore(ci): bump FABER_REF to v2.5.0")
            self.assertIn(".github/workflows/validate.yaml", result["additions"])
            self.assertIn("schemas/crds/faberops.dev_new.yaml", result["additions"])
            self.assertEqual(result["deletions"], ["schemas/crds/faberops.dev_obsolete.yaml"])

    def test_publish_bump_pr_creates_signed_commit_via_graphql(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            faber = Path(tmp) / "faber"
            init_catalog(catalog)
            init_faber_repo(faber)

            (faber / "internal" / "eval" / "runner.go").write_text("package eval\n// v2\n", encoding="utf-8")
            run_git(faber, "add", "-A")
            run_git(faber, "commit", "-m", "eval change")
            run_git(faber, "tag", "v2.4.7")

            report = bump.apply_bump(catalog, faber, "v2.4.6", "v2.4.7")
            calls: list[tuple[str, str, dict | None]] = []

            def fake_request(url: str, token: str, method: str = "GET", payload: dict | None = None):
                calls.append((method, url, payload))
                if method == "GET" and "/pulls?" in url:
                    return 200, []
                if method == "GET" and url.endswith("/git/ref/heads/main"):
                    return 200, {"object": {"sha": "abc123base"}}
                if method == "GET" and url.endswith("/git/ref/heads/chore/bump-faber-ref-v2.4.7"):
                    return 404, {"message": "Not Found"}
                if method == "POST" and url.endswith("/git/refs"):
                    return 201, {"ref": "refs/heads/chore/bump-faber-ref-v2.4.7"}
                if method == "POST" and url.endswith("/graphql"):
                    return 200, {
                        "data": {
                            "createCommitOnBranch": {
                                "commit": {
                                    "oid": "def456signed",
                                    "url": "https://example.com/commit/def456signed",
                                    "signature": {"isValid": True, "state": "VALID"},
                                }
                            }
                        }
                    }
                if method == "POST" and url.endswith("/pulls"):
                    return 201, {"number": 42, "html_url": "https://example.com/pull/42"}
                raise AssertionError(f"unexpected request: {method} {url}")

            with mock.patch.object(bump, "github_request", side_effect=fake_request):
                result = bump.publish_bump_pr(
                    catalog_root=catalog,
                    report=report,
                    repo="faberops/catalog",
                    base_branch="main",
                    branch="chore/bump-faber-ref-v2.4.7",
                    validation_status="passed",
                    token="test-token",
                    api_url="https://api.example.test",
                )

            self.assertEqual(result["status"], "created")
            self.assertEqual(result["commit_oid"], "def456signed")
            self.assertTrue(result["commit_signed"])
            self.assertEqual(result["pr_number"], 42)
            gql_call = [c for c in calls if c[1].endswith("/graphql")][0]
            gql_input = gql_call[2]["variables"]["input"]
            self.assertEqual(gql_input["expectedHeadOid"], "abc123base")
            self.assertEqual(gql_input["branch"]["branchName"], "chore/bump-faber-ref-v2.4.7")
            self.assertEqual(
                [a["path"] for a in gql_input["fileChanges"]["additions"]],
                [".github/workflows/release.yaml", ".github/workflows/validate.yaml"],
            )

    def test_publish_bump_pr_skips_when_pr_already_open(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            catalog = Path(tmp) / "catalog"
            init_catalog(catalog)
            report = {
                "changed": True,
                "current_ref": "v2.4.6",
                "target_ref": "v2.4.7",
                "crds": [],
                "evals": ["internal/eval/runner.go"],
                "updated_files": [".github/workflows/validate.yaml"],
            }
            with mock.patch.object(
                bump,
                "github_request",
                return_value=(200, [{"number": 99, "html_url": "https://example.com/pull/99"}]),
            ) as mock_req:
                result = bump.publish_bump_pr(
                    catalog_root=catalog,
                    report=report,
                    repo="faberops/catalog",
                    base_branch="main",
                    branch="chore/bump-faber-ref-v2.4.7",
                    validation_status="passed",
                    token="test-token",
                    api_url="https://api.example.test",
                )

            self.assertEqual(result["status"], "already_open")
            self.assertEqual(result["pr_number"], 99)
            self.assertEqual(mock_req.call_count, 1)


if __name__ == "__main__":
    unittest.main()
