#!/usr/bin/env python3
"""Check faberops/faber releases for CRD or eval changes and bump FABER_REF."""

from __future__ import annotations

import argparse
import base64
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

WORKFLOW_FILES = (
    ".github/workflows/validate.yaml",
    ".github/workflows/release.yaml",
)
CRD_DIR_CATALOG = "schemas/crds"
CRD_DIR_FABER = "config/crd/bases"
EVAL_PREFIXES = ("cmd/faber-eval/", "internal/eval/")
WATCHED_PATHS = (CRD_DIR_FABER, "cmd/faber-eval", "internal/eval")

FABER_REF_PATTERN = re.compile(
    r"(FABER_REF:\s*\$\{\{\s*inputs\.faber_ref\s*\|\|\s*vars\.FABER_REF\s*\|\|\s*')([^']+)('\s*\}\})"
)
SEMVER_TAG_PATTERN = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")


def parse_semver_tag(tag: str) -> tuple[int, int, int]:
    """Parse a release tag like v2.4.6 into a (major, minor, patch) tuple."""
    match = SEMVER_TAG_PATTERN.match(tag.strip())
    if not match:
        raise ValueError(f"invalid release tag {tag!r}: expected vMAJOR.MINOR.PATCH")
    return (int(match.group(1)), int(match.group(2)), int(match.group(3)))


def read_pinned_ref(catalog_root: Path) -> str:
    """Read the pinned FABER_REF default from validate.yaml and release.yaml."""
    pins: dict[str, str] = {}
    for rel_path in WORKFLOW_FILES:
        text = (catalog_root / rel_path).read_text(encoding="utf-8")
        match = FABER_REF_PATTERN.search(text)
        if not match:
            raise ValueError(f"FABER_REF default pin not found in {rel_path}")
        pins[rel_path] = match.group(2)

    unique = set(pins.values())
    if len(unique) != 1:
        details = ", ".join(f"{path}={ref}" for path, ref in sorted(pins.items()))
        raise ValueError(f"mismatched FABER_REF pins across workflows: {details}")

    pinned = next(iter(unique))
    parse_semver_tag(pinned)
    return pinned


def fetch_latest_release_tag(
    repo: str = "faberops/faber",
    token: str | None = None,
    api_url: str | None = None,
) -> str:
    """Fetch the latest non-prerelease tag_name from the GitHub Releases API."""
    base = (api_url or os.environ.get("GITHUB_API_URL") or "https://api.github.com").rstrip("/")
    url = f"{base}/repos/{repo}/releases/latest"
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "faberops-catalog-bump",
    }
    if token:
        headers["Authorization"] = f"Bearer {token}"

    request = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(request, timeout=30) as response:
        payload = json.loads(response.read().decode("utf-8"))

    tag = payload.get("tag_name", "")
    parse_semver_tag(tag)
    return tag


def list_relevant_changes(faber_src: Path, current_ref: str, target_ref: str) -> dict[str, list[str]]:
    """List CRD and eval files changed in faber between current_ref and target_ref."""
    cmd = [
        "git",
        "-C",
        str(faber_src),
        "diff",
        "--name-only",
        "--no-renames",
        current_ref,
        target_ref,
        "--",
        *WATCHED_PATHS,
    ]
    result = subprocess.run(cmd, check=True, capture_output=True, text=True)
    changed_paths = [line.strip() for line in result.stdout.splitlines() if line.strip()]

    crds = sorted(p for p in changed_paths if p.startswith(f"{CRD_DIR_FABER}/"))
    evals = sorted(p for p in changed_paths if p.startswith(EVAL_PREFIXES))
    return {"crds": crds, "evals": evals}


def update_workflow_pins(catalog_root: Path, target_ref: str) -> list[str]:
    """Update the default FABER_REF pin in all catalog workflows."""
    parse_semver_tag(target_ref)
    updated: list[str] = []
    for rel_path in WORKFLOW_FILES:
        file_path = catalog_root / rel_path
        original = file_path.read_text(encoding="utf-8")
        replaced, count = FABER_REF_PATTERN.subn(rf"\g<1>{target_ref}\g<3>", original, count=1)
        if count != 1:
            raise ValueError(f"FABER_REF default pin not found in {rel_path}")
        if replaced != original:
            file_path.write_text(replaced, encoding="utf-8")
            updated.append(rel_path)
    return updated


def read_crds_at_ref(faber_src: Path, target_ref: str) -> dict[str, bytes]:
    """Read config/crd/bases/*.yaml blobs from faber at target_ref."""
    tree_ref = f"{target_ref}:{CRD_DIR_FABER}"
    check = subprocess.run(
        ["git", "-C", str(faber_src), "cat-file", "-t", tree_ref],
        capture_output=True,
        text=True,
    )
    if check.returncode != 0 or check.stdout.strip() != "tree":
        raise ValueError(f"CRD directory not found in faber at {target_ref}: {CRD_DIR_FABER}")

    ls = subprocess.run(
        ["git", "-C", str(faber_src), "ls-tree", "-z", tree_ref],
        check=True,
        capture_output=True,
        text=True,
    )
    crds: dict[str, bytes] = {}
    for entry in ls.stdout.split("\0"):
        if not entry:
            continue
        meta, name = entry.split("\t", 1)
        _, obj_type, oid = meta.split(" ", 2)
        if obj_type != "blob" or not name.endswith(".yaml"):
            continue
        blob = subprocess.run(
            ["git", "-C", str(faber_src), "cat-file", "blob", oid],
            check=True,
            capture_output=True,
        )
        crds[name] = blob.stdout
    return crds


def sync_crds(catalog_root: Path, faber_src: Path, target_ref: str) -> list[str]:
    """Sync schemas/crds/*.yaml from faber's config/crd/bases/*.yaml at target_ref."""
    src_files = read_crds_at_ref(faber_src, target_ref)
    dst_dir = catalog_root / CRD_DIR_CATALOG
    dst_dir.mkdir(parents=True, exist_ok=True)

    dst_files = {p.name: p for p in sorted(dst_dir.glob("*.yaml"))}
    changed: list[str] = []

    for name, content in sorted(src_files.items()):
        dst_path = dst_dir / name
        if not dst_path.exists() or dst_path.read_bytes() != content:
            dst_path.write_bytes(content)
            changed.append(f"{CRD_DIR_CATALOG}/{name}")

    for name, dst_path in dst_files.items():
        if name not in src_files:
            dst_path.unlink()
            changed.append(f"{CRD_DIR_CATALOG}/{name}")

    return sorted(changed)


def apply_bump(catalog_root: Path, faber_src: Path, current_ref: str, target_ref: str) -> dict:
    """Apply the FABER_REF bump if CRDs or evals changed between current_ref and target_ref."""
    parse_semver_tag(current_ref)
    parse_semver_tag(target_ref)
    changes = list_relevant_changes(faber_src, current_ref, target_ref)
    crds = changes["crds"]
    evals = changes["evals"]

    if not crds and not evals:
        return {
            "changed": False,
            "current_ref": current_ref,
            "target_ref": target_ref,
            "crds": [],
            "evals": [],
            "updated_files": [],
        }

    updated_files = update_workflow_pins(catalog_root, target_ref)
    if crds:
        updated_files.extend(sync_crds(catalog_root, faber_src, target_ref))

    return {
        "changed": True,
        "current_ref": current_ref,
        "target_ref": target_ref,
        "crds": crds,
        "evals": evals,
        "updated_files": sorted(updated_files),
    }


def render_pr_body(report: dict, validation_status: str) -> str:
    """Render a clean pull request body for a FABER_REF bump."""
    current_ref = report["current_ref"]
    target_ref = report["target_ref"]
    crds = report.get("crds", [])
    evals = report.get("evals", [])

    lines = [
        f"Bumps `FABER_REF` from `{current_ref}` to `{target_ref}` in `.github/workflows/validate.yaml` and `.github/workflows/release.yaml`.",
    ]
    if crds:
        lines.append("Syncs `schemas/crds/` from `faberops/faber` `config/crd/bases/`.")

    lines.append("")
    lines.append("## Triggering changes in faberops/faber")
    lines.append("")
    if crds:
        lines.append("CRDs:")
        for path in crds:
            lines.append(f"- `{path}`")
    if evals:
        if crds:
            lines.append("")
        lines.append("Evals:")
        for path in evals:
            lines.append(f"- `{path}`")

    lines.append("")
    lines.append("## Validation")
    lines.append("")
    if validation_status == "passed":
        lines.append(f"`scripts/validate-catalog.sh` passed against `faberops/faber` `{target_ref}`.")
    else:
        lines.append(
            f"`scripts/validate-catalog.sh` failed against `faberops/faber` `{target_ref}`. Review the workflow logs to update affected packs or evals."
        )
    lines.append("")
    return "\n".join(lines)


def build_file_changes(catalog_root: Path, updated_files: list[str]) -> dict[str, list[dict[str, str]]]:
    """Build GraphQL createCommitOnBranch fileChanges from updated_files."""
    additions: list[dict[str, str]] = []
    deletions: list[dict[str, str]] = []
    for rel_path in sorted(set(updated_files)):
        file_path = catalog_root / rel_path
        if file_path.exists():
            encoded = base64.b64encode(file_path.read_bytes()).decode("ascii")
            additions.append({"path": rel_path, "contents": encoded})
        else:
            deletions.append({"path": rel_path})
    if not additions and not deletions:
        raise ValueError("no file changes to commit")
    changes: dict[str, list[dict[str, str]]] = {}
    if additions:
        changes["additions"] = additions
    if deletions:
        changes["deletions"] = deletions
    return changes


def github_request(
    url: str,
    token: str,
    method: str = "GET",
    payload: dict | None = None,
) -> tuple[int, dict | list]:
    """Perform a JSON request against the GitHub REST or GraphQL API."""
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {token}",
        "User-Agent": "faberops-catalog-bump",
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


def publish_bump_pr(
    catalog_root: Path,
    report: dict,
    repo: str,
    base_branch: str,
    branch: str,
    validation_status: str,
    token: str | None = None,
    dry_run: bool = False,
    api_url: str | None = None,
    graphql_url: str | None = None,
) -> dict:
    """Create a GitHub-signed commit via GraphQL and open the FABER_REF bump pull request."""
    current_ref = report["current_ref"]
    target_ref = report["target_ref"]
    parse_semver_tag(current_ref)
    parse_semver_tag(target_ref)

    file_changes = build_file_changes(catalog_root, report.get("updated_files", []))
    title = f"chore(ci): bump FABER_REF to {target_ref}"
    commit_body = f"Bumps FABER_REF from {current_ref} to {target_ref}."
    if report.get("crds"):
        commit_body += "\n\nSyncs schemas/crds/ from faberops/faber config/crd/bases/."
    pr_body = render_pr_body(report, validation_status)

    if dry_run:
        return {
            "status": "dry_run",
            "repo": repo,
            "base_branch": base_branch,
            "branch": branch,
            "title": title,
            "commit_headline": title,
            "commit_body": commit_body,
            "additions": [item["path"] for item in file_changes.get("additions", [])],
            "deletions": [item["path"] for item in file_changes.get("deletions", [])],
            "pr_body": pr_body,
        }

    if not token:
        raise ValueError("GH_TOKEN is required unless --dry-run is set")

    rest_base = (api_url or os.environ.get("GITHUB_API_URL") or "https://api.github.com").rstrip("/")
    gql_url = (graphql_url or os.environ.get("GITHUB_GRAPHQL_URL") or f"{rest_base}/graphql").rstrip("/")
    owner = repo.split("/", 1)[0]

    query = urllib.parse.urlencode({"state": "open", "head": f"{owner}:{branch}", "base": base_branch})
    status, existing = github_request(f"{rest_base}/repos/{repo}/pulls?{query}", token)
    if status != 200 or not isinstance(existing, list):
        raise RuntimeError(f"failed to list pull requests ({status}): {existing}")
    if existing:
        pr = existing[0]
        return {
            "status": "already_open",
            "pr_number": pr["number"],
            "pr_url": pr["html_url"],
            "branch": branch,
        }

    base_ref_enc = urllib.parse.quote(base_branch, safe="/")
    status, base_ref = github_request(f"{rest_base}/repos/{repo}/git/ref/heads/{base_ref_enc}", token)
    if status != 200 or not isinstance(base_ref, dict):
        raise RuntimeError(f"failed to read base branch ref {base_branch} ({status}): {base_ref}")
    base_oid = base_ref["object"]["sha"]

    branch_enc = urllib.parse.quote(branch, safe="/")
    status, _ = github_request(f"{rest_base}/repos/{repo}/git/ref/heads/{branch_enc}", token)
    if status == 404:
        create_status, create_resp = github_request(
            f"{rest_base}/repos/{repo}/git/refs",
            token,
            method="POST",
            payload={"ref": f"refs/heads/{branch}", "sha": base_oid},
        )
        if create_status not in (200, 201):
            raise RuntimeError(f"failed to create branch {branch} ({create_status}): {create_resp}")
    elif status == 200:
        patch_status, patch_resp = github_request(
            f"{rest_base}/repos/{repo}/git/refs/heads/{branch_enc}",
            token,
            method="PATCH",
            payload={"sha": base_oid, "force": True},
        )
        if patch_status != 200:
            raise RuntimeError(f"failed to reset branch {branch} ({patch_status}): {patch_resp}")
    else:
        raise RuntimeError(f"failed to check branch {branch} ({status})")

    gql_payload = {
        "query": CREATE_COMMIT_MUTATION,
        "variables": {
            "input": {
                "branch": {
                    "repositoryNameWithOwner": repo,
                    "branchName": branch,
                },
                "message": {
                    "headline": title,
                    "body": commit_body,
                },
                "fileChanges": file_changes,
                "expectedHeadOid": base_oid,
            }
        },
    }
    gql_status, gql_resp = github_request(gql_url, token, method="POST", payload=gql_payload)
    if gql_status != 200 or not isinstance(gql_resp, dict) or gql_resp.get("errors"):
        raise RuntimeError(f"createCommitOnBranch failed ({gql_status}): {gql_resp}")

    commit = gql_resp["data"]["createCommitOnBranch"]["commit"]
    signature = commit.get("signature") or {}

    pr_status, pr_resp = github_request(
        f"{rest_base}/repos/{repo}/pulls",
        token,
        method="POST",
        payload={
            "title": title,
            "head": branch,
            "base": base_branch,
            "body": pr_body,
        },
    )
    if pr_status not in (200, 201) or not isinstance(pr_resp, dict):
        raise RuntimeError(f"failed to open pull request ({pr_status}): {pr_resp}")

    return {
        "status": "created",
        "branch": branch,
        "commit_oid": commit["oid"],
        "commit_url": commit["url"],
        "commit_signed": bool(signature.get("isValid")),
        "commit_signature_state": signature.get("state", ""),
        "pr_number": pr_resp["number"],
        "pr_url": pr_resp["html_url"],
    }


def write_github_output(output_path: Path | None, values: dict[str, str]) -> None:
    """Append key=value outputs to the GitHub Actions output file."""
    if not output_path:
        return
    with output_path.open("a", encoding="utf-8") as handle:
        for key, value in values.items():
            handle.write(f"{key}={value}\n")


def cmd_resolve(args: argparse.Namespace) -> int:
    catalog_root = Path(args.catalog_root)
    current_ref = read_pinned_ref(catalog_root)
    target_ref = args.target_ref.strip() if args.target_ref else ""
    if not target_ref:
        target_ref = fetch_latest_release_tag(repo=args.faber_repo, token=os.environ.get("GH_TOKEN"))
    else:
        parse_semver_tag(target_ref)

    should_check = parse_semver_tag(target_ref) > parse_semver_tag(current_ref)
    branch = f"chore/bump-faber-ref-{target_ref}"
    result = {
        "current_ref": current_ref,
        "target_ref": target_ref,
        "branch": branch,
        "should_check": should_check,
    }
    write_github_output(
        Path(args.github_output) if args.github_output else None,
        {
            "current_ref": current_ref,
            "target_ref": target_ref,
            "branch": branch,
            "should_check": "true" if should_check else "false",
        },
    )
    print(json.dumps(result, indent=2))
    return 0


def cmd_apply(args: argparse.Namespace) -> int:
    report = apply_bump(
        catalog_root=Path(args.catalog_root),
        faber_src=Path(args.faber_src),
        current_ref=args.current_ref,
        target_ref=args.target_ref,
    )
    if args.report_out:
        Path(args.report_out).write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    write_github_output(
        Path(args.github_output) if args.github_output else None,
        {
            "changed": "true" if report["changed"] else "false",
            "crds_changed": "true" if report["crds"] else "false",
            "evals_changed": "true" if report["evals"] else "false",
        },
    )
    print(json.dumps(report, indent=2))
    return 0


def cmd_render_pr_body(args: argparse.Namespace) -> int:
    report = json.loads(Path(args.report).read_text(encoding="utf-8"))
    sys.stdout.write(render_pr_body(report, args.validation_status))
    return 0


def cmd_publish_pr(args: argparse.Namespace) -> int:
    report = json.loads(Path(args.report).read_text(encoding="utf-8"))
    result = publish_bump_pr(
        catalog_root=Path(args.catalog_root),
        report=report,
        repo=args.repo,
        base_branch=args.base_branch,
        branch=args.branch,
        validation_status=args.validation_status,
        token=os.environ.get("GH_TOKEN"),
        dry_run=args.dry_run,
    )
    print(json.dumps(result, indent=2))
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)

    resolve = subparsers.add_parser("resolve", help="Resolve current and target Faber release tags.")
    resolve.add_argument("--catalog-root", required=True)
    resolve.add_argument("--faber-repo", default="faberops/faber")
    resolve.add_argument("--target-ref", default="")
    resolve.add_argument("--github-output", default="")
    resolve.set_defaults(func=cmd_resolve)

    apply_cmd = subparsers.add_parser("apply", help="Apply FABER_REF bump when CRDs or evals changed.")
    apply_cmd.add_argument("--catalog-root", required=True)
    apply_cmd.add_argument("--faber-src", required=True)
    apply_cmd.add_argument("--current-ref", required=True)
    apply_cmd.add_argument("--target-ref", required=True)
    apply_cmd.add_argument("--report-out", default="")
    apply_cmd.add_argument("--github-output", default="")
    apply_cmd.set_defaults(func=cmd_apply)

    render = subparsers.add_parser("render-pr-body", help="Render the pull request body from a report.")
    render.add_argument("--report", required=True)
    render.add_argument("--validation-status", choices=("passed", "failed"), required=True)
    render.set_defaults(func=cmd_render_pr_body)

    publish = subparsers.add_parser(
        "publish-pr",
        help="Create a signed commit through the GitHub GraphQL API and open the bump pull request.",
    )
    publish.add_argument("--catalog-root", required=True)
    publish.add_argument("--report", required=True)
    publish.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", "faberops/catalog"))
    publish.add_argument("--base-branch", default="main")
    publish.add_argument("--branch", required=True)
    publish.add_argument("--validation-status", choices=("passed", "failed"), required=True)
    publish.add_argument("--dry-run", action="store_true")
    publish.set_defaults(func=cmd_publish_pr)

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    return args.func(args)


if __name__ == "__main__":
    raise SystemExit(main())
