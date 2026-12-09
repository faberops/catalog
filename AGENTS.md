# catalog

The FaberOps Catalog: playbook, connector, signature and validator packs for Faber. `CONTRIBUTING.md` is the full contract for every pack kind, and CI enforces it.

## Commands

Full validation needs Go 1.27, Python 3, `jq` and a checkout of `faberops/faber` next to this one.

| Goal | Run |
|---|---|
| Pack validation and offline evals, as CI runs them on pull requests | `FABER_SRC=../faber scripts/validate-catalog.sh` |
| After editing a pack or its evals | `FABER_SRC=../faber scripts/validate-catalog.sh --write`, then commit only files in your pack directory (including `fixturesDigest`) |
| Rebuild and verify `index.json` locally (automated on `main` after merge) | `FABER_SRC=../faber scripts/validate-catalog.sh --write-index` |
| Check `index.json` matches a rebuild (as `release.yaml` does) | `FABER_SRC=../faber scripts/validate-catalog.sh --check-index` |
| The checker only, without evals | `scripts/validate-catalog.sh --skip-evals` |
| Copy lint, with `faberops/actions` checked out next to this one at the copylint SHA pinned in `.github/workflows/validate.yaml` | `node ../actions/copylint/copy-lint.mjs --root . --paths README.md CONTRIBUTING.md playbooks connectors signatures validators` |

CI validates against the faber revision in `FABER_REF` in `.github/workflows/validate.yaml`. Check out that revision in `../faber` to reproduce a CI result.

## Conventions

- A pack lives in `<category>/<name>/` and starts with a `pack.yaml` whose name equals the directory.
- Pack pull requests commit only files under `<category>/<name>/` (including `fixturesDigest` stamped by `scripts/validate-catalog.sh --write`). Leave `index.json` and `README.md` alone so concurrent pack pull requests merge without conflicts. `.github/workflows/restamp-index.yaml` restamps `index.json` on `main` after merge.
- `spec.safety` in `pack.yaml` mirrors the Playbook. The tier caps the ceiling, and the default trust is Observe or HITL, never higher.
- Every Playbook ships all five evals under `evals/`: positive, negative noop, safety refusal, degraded upstream and regression bad diff.
- No inline credentials, personal domains or references to private repositories. Connectors take credentials through `secretRef` only.
- Prose has no em dashes, en dashes, semicolons or ellipses.
- Commits follow Conventional Commits, for example `feat(playbooks): add a pack for stale device plugins`.

## Done means

`FABER_SRC=../faber scripts/validate-catalog.sh` passes against the pinned faber revision, `fixturesDigest` is restamped in any changed Playbook, pack pull requests leave `index.json` and `README.md` untouched, the copy lint is clean, every new or changed pack has a README that says what it does, and CI is green.
