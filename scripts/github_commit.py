"""GitHub API helpers for catalog automation that publishes signed commits."""

from __future__ import annotations

import json
import os
import urllib.error
import urllib.request


def github_request(
    url: str,
    token: str,
    method: str = "GET",
    payload: dict | None = None,
    *,
    user_agent: str,
) -> tuple[int, dict | list]:
    """Perform a JSON request against the GitHub REST or GraphQL API."""
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {token}",
        "User-Agent": user_agent,
    }
    data = None
    if payload is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(payload).encode("utf-8")

    request = urllib.request.Request(url, data=data, headers=headers, method=method)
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


def require_token(token: str | None) -> str:
    if not token:
        raise ValueError("GH_TOKEN is required unless --dry-run is set")
    return token


def resolve_github_urls(api_url: str | None = None, graphql_url: str | None = None) -> tuple[str, str]:
    rest_base = (api_url or os.environ.get("GITHUB_API_URL") or "https://api.github.com").rstrip("/")
    gql_url = (graphql_url or os.environ.get("GITHUB_GRAPHQL_URL") or f"{rest_base}/graphql").rstrip("/")
    return rest_base, gql_url


def create_signed_commit(
    url: str,
    token: str,
    *,
    repo: str,
    branch: str,
    headline: str,
    expected_head_oid: str,
    file_changes: dict,
    user_agent: str,
    body: str | None = None,
) -> dict:
    message = {"headline": headline}
    if body is not None:
        message["body"] = body
    payload = {
        "query": CREATE_COMMIT_MUTATION,
        "variables": {
            "input": {
                "branch": {"repositoryNameWithOwner": repo, "branchName": branch},
                "message": message,
                "fileChanges": file_changes,
                "expectedHeadOid": expected_head_oid,
            }
        },
    }
    status, response = github_request(url, token, method="POST", payload=payload, user_agent=user_agent)
    if status != 200 or not isinstance(response, dict) or response.get("errors"):
        raise RuntimeError(f"createCommitOnBranch failed ({status}): {response}")

    commit = response["data"]["createCommitOnBranch"]["commit"]
    signature = commit.get("signature") or {}
    return {
        "commit_oid": commit["oid"],
        "commit_url": commit["url"],
        "commit_signed": bool(signature.get("isValid")),
        "commit_signature_state": signature.get("state", ""),
    }
