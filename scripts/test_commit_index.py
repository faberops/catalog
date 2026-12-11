"""Unit tests for scripts/commit-index.py."""

from __future__ import annotations

import base64
import json
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import github_commit
from script_test_helpers import init_git_repo, load_script_module, run_git

commit_index = load_script_module("commit-index.py")


def init_repo_with_index(repo: Path, index_doc: dict) -> str:
    init_git_repo(repo)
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
            with mock.patch.object(github_commit, "github_request") as mock_gql:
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
            with mock.patch.object(github_commit, "github_request") as mock_gql:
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

            def fake_gql(url: str, token: str, *, method: str, payload: dict, user_agent: str):
                self.assertEqual((url, method, user_agent), ("https://api.example.test/graphql", "POST", "faberops-catalog-restamp"))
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

            with mock.patch.object(github_commit, "github_request", side_effect=fake_gql):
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
            self.assertEqual(gql_input["message"], {"headline": "chore(catalog): restamp index"})
            additions = gql_input["fileChanges"]["additions"]
            self.assertEqual(len(additions), 1)
            self.assertEqual(additions[0]["path"], "index.json")
            self.assertEqual(base64.b64decode(additions[0]["contents"]).decode("utf-8"), updated)


if __name__ == "__main__":
    unittest.main()
