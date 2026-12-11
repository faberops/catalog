#!/usr/bin/env python3
"""Commit a restamped index.json to main through the GitHub GraphQL API."""

from __future__ import annotations

import argparse
import base64
import json
import os
import subprocess
from pathlib import Path

import github_commit

DEFAULT_HEADLINE = "chore(catalog): restamp index"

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

    token = github_commit.require_token(token)
    _, gql_url = github_commit.resolve_github_urls(graphql_url=graphql_url)
    commit = github_commit.create_signed_commit(
        gql_url,
        token,
        repo=repo,
        branch=branch,
        headline=headline,
        file_changes={"additions": [{"path": "index.json", "contents": encoded}]},
        expected_head_oid=head_oid,
        user_agent="faberops-catalog-restamp",
    )
    return {
        "status": "committed",
        "repo": repo,
        "branch": branch,
        "headline": headline,
        **commit,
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
