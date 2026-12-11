"""Unit tests for the shared GitHub commit client."""

import io
import unittest
import urllib.error
from unittest import mock

import github_commit


class GitHubCommitTest(unittest.TestCase):
    def test_request_reads_http_error_responses(self) -> None:
        url = "https://api.example.test/graphql"
        cases = [(b'{"message":"denied"}', "denied"), (b"unavailable", "unavailable")]
        for raw, message in cases:
            with self.subTest(raw=raw):
                error = urllib.error.HTTPError(url, 403, "Forbidden", {}, io.BytesIO(raw))
                with mock.patch.object(github_commit.urllib.request, "urlopen", side_effect=error):
                    self.assertEqual(
                        github_commit.github_request(url, "test", user_agent="test"), (403, {"message": message})
                    )

    def test_resolve_github_urls_uses_environment_and_overrides(self) -> None:
        default_base = "https://api.github.com"
        with mock.patch.dict("os.environ", {}, clear=True):
            self.assertEqual(
                github_commit.resolve_github_urls(), (default_base, f"{default_base}/graphql")
            )
        with mock.patch.dict("os.environ", {
            "GITHUB_API_URL": "https://api.example.test/",
            "GITHUB_GRAPHQL_URL": "https://gql.example.test/",
        }):
            self.assertEqual(
                github_commit.resolve_github_urls(), ("https://api.example.test", "https://gql.example.test")
            )
            self.assertEqual(
                github_commit.resolve_github_urls(graphql_url="https://override.example.test/"),
                ("https://api.example.test", "https://override.example.test"),
            )

    def test_require_token_rejects_missing_token(self) -> None:
        with self.assertRaisesRegex(ValueError, "GH_TOKEN is required unless --dry-run is set"):
            github_commit.require_token(None)

    def test_create_signed_commit_rejects_http_and_graphql_errors(self) -> None:
        for response in [(503, {}), (200, []), (200, {"errors": [{"message": "rejected"}]})]:
            with self.subTest(response=response):
                with mock.patch.object(github_commit, "github_request", return_value=response):
                    with self.assertRaisesRegex(RuntimeError, rf"createCommitOnBranch failed \({response[0]}\):"):
                        github_commit.create_signed_commit(
                            "https://api.example.test/graphql", "test", repo="faberops/catalog",
                            branch="main", headline="Test", expected_head_oid="test",
                            file_changes={}, user_agent="test",
                        )
