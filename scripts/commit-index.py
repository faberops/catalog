#!/usr/bin/env python3
"""Commit a restamped index.json to main through the GitHub GraphQL API."""

from __future__ import annotations

import argparse
import base64
import json
import os
import subprocess
import urllib.error
import urllib.request
from pathlib import Path

DEFAULT_HEADLINE = "chore(catalog): restamp index"

CREATE_COMMIT_MUTATION = """\
mutation($input: CreateCommitOnBranchInput!) {
  createCommitOnBranch(input: $input) {
    commit {
      oid
      url
      signature {
        isValid
        state
      }
    }
  }
}
"""


def index_changed_ignoring_generated_at(old_raw: bytes | None, new_raw: bytes) -> bool:
    """Return True when new_raw differs from old_raw ignoring generatedAt."""
    if old_raw is None:
        return True
    try:
        old_doc = json.loads(old_raw.decode("utf-8"))
        new_doc = json.loads(new_raw.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError):
        return old_raw != new_raw
    if isinstance(old_doc, dict) and isinstance(new_doc, dict):
        old_copy = dict(old_doc)
        new_copy = dict(new_doc)
        old_copy.pop("generatedAt", None)
        new_copy.pop("generatedAt", None)
        return old_copy != new_copy
    return old_raw != new_raw


def read_head_index(catalog_root: Path) -> bytes | None:
    """Read HEAD:index.json from git, or return None if absent."""
    res = subprocess.run(
        ["git", "-C", str(catalog_root), "show", "HEAD:index.json"],
        capture_output=True,
    )
    if res.returncode != 0:
        return None
    return res.stdout


def read_head_oid(catalog_root: Path) -> str:
    """Read the current HEAD commit SHA."""
    res = subprocess.run(
        ["git", "-C", str(catalog_root), "rev-parse", "HEAD"],
        check=True,
        capture_output=True,
        text=True,
    )
    return res.stdout.strip()


def graphql_request(url: str, token: str, payload: dict) -> tuple[int, dict]:
    """Send a JSON GraphQL request to the GitHub API."""
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {token}",
        "Content-Type": "application/json",
        "User-Agent": "faberops-catalog-restamp",
    }
    data = json.dumps(payload).encode("utf-8")
    request = urllib.request.Request(url, data=data, headers=headers, method="POST")
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            body = response.read().decode("utf-8")
            return response.status, json.loads(body) if body else {}
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        try:
            parsed = json.loads(body) if body else {}
        except json.JSONDecodeError:
            parsed = {"message": body}
        return exc.code, parsed


def commit_restamped_index(
    catalog_root: Path,
    repo: str,
    branch: str = "main",
    headline: str = DEFAULT_HEADLINE,
    expected_head_oid: str = "",
    token: str | None = None,
    dry_run: bool = False,
    graphql_url: str | None = None,
) -> dict:
    """Commit index.json via GraphQL createCommitOnBranch if it changed."""
    index_path = catalog_root / "index.json"
    new_raw = index_path.read_bytes()
    old_raw = read_head_index(catalog_root)

    if not index_changed_ignoring_generated_at(old_raw, new_raw):
        return {
            "status": "unchanged",
            "repo": repo,
            "branch": branch,
            "path": "index.json",
        }

    head_oid = expected_head_oid.strip() or read_head_oid(catalog_root)
    encoded = base64.b64encode(new_raw).decode("ascii")

    if dry_run:
        return {
            "status": "dry_run",
            "repo": repo,
            "branch": branch,
            "expected_head_oid": head_oid,
            "headline": headline,
            "path": "index.json",
            "bytes": len(new_raw),
        }

    if not token:
        raise ValueError("GH_TOKEN is required unless --dry-run is set")

    rest_base = (os.environ.get("GITHUB_API_URL") or "https://api.github.com").rstrip("/")
    gql_url = (graphql_url or os.environ.get("GITHUB_GRAPHQL_URL") or f"{rest_base}/graphql").rstrip("/")

    payload = {
        "query": CREATE_COMMIT_MUTATION,
        "variables": {
            "input": {
                "branch": {
                    "repositoryNameWithOwner": repo,
                    "branchName": branch,
                },
                "message": {
                    "headline": headline,
                },
                "fileChanges": {
                    "additions": [
                        {
                            "path": "index.json",
                            "contents": encoded,
                        }
                    ]
                },
                "expectedHeadOid": head_oid,
            }
        },
    }

    status, resp = graphql_request(gql_url, token, payload)
    if status != 200 or not isinstance(resp, dict) or resp.get("errors"):
        raise RuntimeError(f"createCommitOnBranch failed ({status}): {resp}")

    commit = resp["data"]["createCommitOnBranch"]["commit"]
    signature = commit.get("signature") or {}
    return {
        "status": "committed",
        "repo": repo,
        "branch": branch,
        "headline": headline,
        "commit_oid": commit["oid"],
        "commit_url": commit["url"],
        "commit_signed": bool(signature.get("isValid")),
        "commit_signature_state": signature.get("state", ""),
    }


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalog-root", default=".")
    parser.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", "faberops/catalog"))
    parser.add_argument("--branch", default="main")
    parser.add_argument("--headline", default=DEFAULT_HEADLINE)
    parser.add_argument("--expected-head-oid", default="")
    parser.add_argument("--dry-run", action="store_true")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    result = commit_restamped_index(
        catalog_root=Path(args.catalog_root),
        repo=args.repo,
        branch=args.branch,
        headline=args.headline,
        expected_head_oid=args.expected_head_oid,
        token=os.environ.get("GH_TOKEN"),
        dry_run=args.dry_run,
    )
    print(json.dumps(result, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
