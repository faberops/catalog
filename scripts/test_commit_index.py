"""Unit tests for scripts/commit-index.py."""

from __future__ import annotations

import base64
import importlib.util
import json
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest import mock

SCRIPT_PATH = Path(__file__).resolve().parent / "commit-index.py"
SPEC = importlib.util.spec_from_file_location("commit_index", SCRIPT_PATH)
assert SPEC and SPEC.loader
commit_index = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(commit_index)


def run_git(repo: Path, *args: str) -> str:
    res = subprocess.run(
        ["git", "-C", str(repo), *args],
        check=True,
        capture_output=True,
        text=True,
    )
    return res.stdout.strip()


def init_repo_with_index(repo: Path, index_doc: dict) -> str:
    repo.mkdir(parents=True, exist_ok=True)
    run_git(repo, "init")
    run_git(repo, "config", "user.name", "Test")
    run_git(repo, "config", "user.email", "test@example.com")
    (repo / "index.json").write_text(json.dumps(index_doc, indent=2) + "\n", encoding="utf-8")
    run_git(repo, "add", "index.json")
    run_git(repo, "commit", "--no-gpg-sign", "-m", "initial")
    return run_git(repo, "rev-parse", "HEAD")


class CommitIndexTest(unittest.TestCase):
    def test_skips_when_only_generated_at_changed(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp) / "catalog"
            init_repo_with_index(repo, {"schemaVersion": "v2", "generatedAt": "2026-01-01T00:00:00Z", "packs": []})
            (repo / "index.json").write_text(
                json.dumps({"schemaVersion": "v2", "generatedAt": "2026-12-09T00:00:00Z", "packs": []}, indent=2)
                + "\n",
                encoding="utf-8",
            )
            with mock.patch.object(commit_index, "graphql_request") as mock_gql:
                result = commit_index.commit_restamped_index(
                    catalog_root=repo,
                    repo="faberops/catalog",
                    token="test-token",
                )
                mock_gql.assert_not_called()
            self.assertEqual(result["status"], "unchanged")

    def test_dry_run_makes_no_api_calls(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp) / "catalog"
            head = init_repo_with_index(repo, {"schemaVersion": "v2", "generatedAt": "2026-01-01T00:00:00Z", "packs": []})
            (repo / "index.json").write_text(
                json.dumps({"schemaVersion": "v2", "generatedAt": "2026-12-09T00:00:00Z", "packs": [{"id": "a"}]}, indent=2)
                + "\n",
                encoding="utf-8",
            )
            with mock.patch.object(commit_index, "graphql_request") as mock_gql:
                result = commit_index.commit_restamped_index(
                    catalog_root=repo,
                    repo="faberops/catalog",
                    dry_run=True,
                )
                mock_gql.assert_not_called()
            self.assertEqual(result["status"], "dry_run")
            self.assertEqual(result["expected_head_oid"], head)
            self.assertEqual(result["headline"], "chore(catalog): restamp index")

    def test_commits_signed_index_via_graphql(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp) / "catalog"
            head = init_repo_with_index(repo, {"schemaVersion": "v2", "generatedAt": "2026-01-01T00:00:00Z", "packs": []})
            updated = json.dumps(
                {"schemaVersion": "v2", "generatedAt": "2026-12-09T00:00:00Z", "packs": [{"id": "new-pack"}]},
                indent=2,
            ) + "\n"
            (repo / "index.json").write_text(updated, encoding="utf-8")

            captured: list[dict] = []

            def fake_gql(url: str, token: str, payload: dict):
                captured.append(payload)
                return 200, {
                    "data": {
                        "createCommitOnBranch": {
                            "commit": {
                                "oid": "signed123",
                                "url": "https://example.com/commit/signed123",
                                "signature": {"isValid": True, "state": "VALID"},
                            }
                        }
                    }
                }

            with mock.patch.object(commit_index, "graphql_request", side_effect=fake_gql):
                result = commit_index.commit_restamped_index(
                    catalog_root=repo,
                    repo="faberops/catalog",
                    token="test-token",
                    graphql_url="https://api.example.test/graphql",
                )

            self.assertEqual(result["status"], "committed")
            self.assertTrue(result["commit_signed"])
            self.assertEqual(result["commit_oid"], "signed123")
            gql_input = captured[0]["variables"]["input"]
            self.assertEqual(gql_input["expectedHeadOid"], head)
            self.assertEqual(gql_input["branch"]["branchName"], "main")
            self.assertEqual(gql_input["message"]["headline"], "chore(catalog): restamp index")
            additions = gql_input["fileChanges"]["additions"]
            self.assertEqual(len(additions), 1)
            self.assertEqual(additions[0]["path"], "index.json")
            self.assertEqual(base64.b64decode(additions[0]["contents"]).decode("utf-8"), updated)


if __name__ == "__main__":
    unittest.main()
