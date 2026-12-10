#!/usr/bin/env bash
# Validate the FaberOps Catalog v2 end to end.
#
# Checks, in order:
#   1. every pack against the catalog rules (safety contract, five eval kinds,
#      signatures, validators, hygiene) and every manifest against the real
#      faberops.dev/v1beta1 OpenAPI and CEL schemas in schemas/crds
#   2. index.json can be built cleanly (and matches a rebuild ignoring generatedAt
#      when --check-index or --write-index is passed)
#   3. self-tests proving the checker rejects broken packs, including a
#      playbook without a negative eval
#   4. schemas/crds matches the CRDs of a faber checkout (when FABER_SRC is set)
#   5. every playbook eval passes in the faber-eval offline engine
#
# Usage:
#   scripts/validate-catalog.sh               validate packs, evals and buildable index
#   scripts/validate-catalog.sh --write       restamp fixturesDigest in playbooks first
#   scripts/validate-catalog.sh --write-index rebuild index.json and verify it matches
#   scripts/validate-catalog.sh --check-index fail when committed index.json drifted
#   scripts/validate-catalog.sh --skip-evals
#
# Environment:
#   FABER_SRC   path to a faberops/faber checkout, used to build faber-eval and check CRD drift
#   FABER_EVAL  path to a prebuilt faber-eval binary (overrides FABER_SRC for evals)
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
write=false
write_index=false
check_index=false
skip_evals=false
for arg in "$@"; do
  case "$arg" in
    --write) write=true ;;
    --write-index) write_index=true; check_index=true ;;
    --check-index) check_index=true ;;
    --skip-evals) skip_evals=true ;;
    -h|--help) sed -n '2,28p' "${BASH_SOURCE[0]}"; exit 0 ;;
    *) echo "unknown argument: $arg" >&2; exit 2 ;;
  esac
done

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0

step() { printf '\n==> %s\n' "$*"; }

step "Build catalogcheck"
CGO_ENABLED=0 go -C "$root/hack/catalogcheck" build -trimpath -o "$work/catalogcheck" .

if [[ "$write" == true ]]; then
  step "Restamp fixturesDigest in playbooks"
  "$work/catalogcheck" stamp-fixtures --root "$root"
fi

if [[ "$write_index" == true ]]; then
  step "Rebuild index.json"
  "$work/catalogcheck" build-index --root "$root"
fi

validate_args=(validate --root "$root")
if [[ "$check_index" == true ]]; then
  validate_args+=(--check-index)
  step "Validate packs, v1beta1 manifests and index.json"
else
  step "Validate packs and v1beta1 manifests"
fi
if ! "$work/catalogcheck" "${validate_args[@]}"; then
  echo "FAIL: catalog validation" >&2
  fail=1
fi

step "Self-test: checker unit tests"
if ! go -C "$root/hack/catalogcheck" test -count=1 ./...; then
  echo "FAIL: catalogcheck self-tests" >&2
  fail=1
fi

step "Self-test: catalog script unit tests"
if ! python3 -m unittest discover -s "$root/scripts" -p 'test_*.py' -v; then
  echo "FAIL: catalog script unit tests" >&2
  fail=1
fi

# reject_without_eval copies the catalog, drops one eval kind from one playbook
# and asserts the checker exits non-zero with the explicit missing-eval code.
reject_without_eval() {
  local pack="$1" kind="$2" code="$3"
  local copy="$work/selftest-$kind"
  local file="evals/${kind//_/-}.yaml"
  mkdir -p "$copy"
  cp -R "$root/playbooks" "$root/connectors" "$root/signatures" "$root/validators" "$root/schemas" "$root/index.json" "$copy/"
  rm "$copy/playbooks/$pack/$file"
  python3 - "$copy/playbooks/$pack/pack.yaml" "$kind" "$file" <<'PY'
import sys
path, kind, file = sys.argv[1:]
text = open(path).read()
entry = "    - kind: %s\n      file: %s\n" % (kind, file)
if entry not in text:
    sys.exit("eval entry not found in " + path)
open(path, "w").write(text.replace(entry, ""))
PY
  local out
  if out="$("$work/catalogcheck" validate --root "$copy" 2>&1)"; then
    echo "FAIL: checker accepted $pack without its $kind eval" >&2
    return 1
  fi
  if ! grep -q "\[$code\]" <<<"$out"; then
    echo "FAIL: checker rejected $pack without $kind but did not report $code" >&2
    echo "$out" >&2
    return 1
  fi
  echo "ok: $pack without $kind is rejected with $code"
}

step "Self-test: CI rejects a playbook without a negative eval"
reject_without_eval flux-failure-fixer negative_noop EVAL_MISSING_NEGATIVE_NOOP || fail=1
reject_without_eval alert-triage safety_refusal EVAL_MISSING_SAFETY_REFUSAL || fail=1

if [[ -n "${FABER_SRC:-}" ]]; then
  step "Check schemas/crds against $FABER_SRC/config/crd/bases"
  for crd in "$root"/schemas/crds/*.yaml; do
    if ! diff -u "$crd" "$FABER_SRC/config/crd/bases/$(basename "$crd")"; then
      echo "FAIL: schemas/crds/$(basename "$crd") drifted from faber" >&2
      fail=1
    fi
  done
fi

if [[ "$skip_evals" == true ]]; then
  step "Skip playbook evals (--skip-evals)"
else
  faber_eval="${FABER_EVAL:-}"
  if [[ -z "$faber_eval" ]]; then
    if [[ -z "${FABER_SRC:-}" ]]; then
      echo "FAIL: set FABER_SRC or FABER_EVAL to run playbook evals, or pass --skip-evals" >&2
      exit 1
    fi
    step "Build faber-eval from $FABER_SRC"
    CGO_ENABLED=0 go -C "$FABER_SRC" build -trimpath -o "$work/faber-eval" ./cmd/faber-eval
    faber_eval="$work/faber-eval"
  fi
  eval_jobs="${CATALOG_EVAL_JOBS:-$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4)}"
  step "Run playbook evals offline ($eval_jobs parallel workers)"
  run_pack_eval() {
    local dir="$1"
    local pack report out expected total failed
    pack="$(basename "$(dirname "$dir")")"
    report="$EVAL_WORK/eval-$pack.json"
    out="$EVAL_WORK/out-$pack.txt"
    expected="$(find "$dir" -maxdepth 1 \( -name '*.yaml' -o -name '*.yml' \) | wc -l | tr -d ' ')"
    "$FABER_EVAL_BIN" --json --fixtures "$dir" >"$report" 2>/dev/null || true
    total="$(jq -r '.totalCases // 0' "$report" 2>/dev/null || echo 0)"
    failed="$(jq -r '.failedCases // 0' "$report" 2>/dev/null || echo 1)"
    if [[ "$total" -lt 5 || "$total" -ne "$expected" || "$failed" -ne 0 ]]; then
      {
        echo "FAIL: $pack evals ran $total case(s) with $failed failure(s), want $expected passing (minimum 5)"
        jq -r '.cases[]? | select(.passed == false) | "  \(.name): \(.error // "assertion failed")"' "$report" 2>/dev/null || true
      } >"$out"
      touch "$EVAL_WORK/failed-$pack"
    else
      echo "ok: $pack $total/$expected evals pass" >"$out"
    fi
  }
  export -f run_pack_eval
  export FABER_EVAL_BIN="$faber_eval" EVAL_WORK="$work"
  eval_dirs=()
  for dir in "$root"/playbooks/*/evals; do
    eval_dirs+=("$dir")
  done
  printf '%s\0' "${eval_dirs[@]}" | xargs -0 -n 1 -P "$eval_jobs" bash -c 'run_pack_eval "$1"' _
  for dir in "${eval_dirs[@]}"; do
    pack="$(basename "$(dirname "$dir")")"
    if [[ -f "$work/failed-$pack" ]]; then
      cat "$work/out-$pack.txt" >&2
      fail=1
    else
      cat "$work/out-$pack.txt"
    fi
  done
fi

if [[ "$fail" -ne 0 ]]; then
  printf '\nCatalog validation FAILED\n' >&2
  exit 1
fi
printf '\nCatalog validation passed\n'
