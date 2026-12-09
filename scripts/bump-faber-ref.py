#!/usr/bin/env python3
"""Check faberops/faber releases for CRD or eval changes and bump FABER_REF."""

from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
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

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    return args.func(args)


if __name__ == "__main__":
    raise SystemExit(main())
