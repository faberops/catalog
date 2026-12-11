package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// catalogRoot is the real catalog checkout two levels up.
const catalogRoot = "../.."

func crdDir() string { return filepath.Join(catalogRoot, "schemas", "crds") }

// copyCatalog clones the pack directories, index and schemas into a temp dir so a
// test can break one thing and assert the exact rejection code.
func copyCatalog(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	for _, top := range []string{"playbooks", "connectors", "validators", "schemas", "index.json", "README.md"} {
		src := filepath.Join(catalogRoot, top)
		err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(catalogRoot, p)
			target := filepath.Join(dst, rel)
			if d.IsDir() {
				return os.MkdirAll(target, 0o755)
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(target, raw, 0o644)
		})
		if err != nil {
			t.Fatalf("copy %s: %v", top, err)
		}
	}
	return dst
}

func validate(t *testing.T, root string) *Report {
	t.Helper()
	cat, rep, err := Validate(context.Background(), root, filepath.Join(root, "schemas", "crds"))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	checkIndexBuildable(cat, rep)
	return rep
}

func validateWithIndex(t *testing.T, root string) *Report {
	t.Helper()
	cat, rep, err := Validate(context.Background(), root, filepath.Join(root, "schemas", "crds"))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	checkIndex(cat, rep)
	return rep
}

func edit(t *testing.T, path, old, repl string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s does not contain %q", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, repl, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expectCode(t *testing.T, rep *Report, code string) {
	t.Helper()
	if !rep.HasCode(code) {
		var got []string
		for _, i := range rep.Issues {
			got = append(got, i.String())
		}
		t.Fatalf("want issue %s, got:\n%s", code, strings.Join(got, "\n"))
	}
}

// removeEval drops one eval kind from a pack, both the file and the pack.yaml entry.
func removeEval(t *testing.T, root, pack, kind string) {
	t.Helper()
	file := "evals/" + strings.ReplaceAll(kind, "_", "-") + ".yaml"
	dir := filepath.Join(root, "playbooks", pack)
	if err := os.Remove(filepath.Join(dir, file)); err != nil {
		t.Fatal(err)
	}
	edit(t, filepath.Join(dir, "pack.yaml"), "    - kind: "+kind+"\n      file: "+file+"\n", "")
}

func TestRealCatalogIsClean(t *testing.T) {
	rep := validate(t, catalogRoot)
	for _, i := range rep.Issues {
		t.Errorf("%s", i)
	}
}

func TestRealCatalogHasLaunchLineup(t *testing.T) {
	cat, _, err := Validate(context.Background(), catalogRoot, crdDir())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"playbooks": 116, "connectors": 22, "validators": 5}
	got := map[string]int{}
	for _, p := range cat.Packs {
		got[p.Category]++
		if p.Category == "playbooks" && len(p.Pack.Spec.Evals) < len(requiredEvalKinds) {
			t.Errorf("%s ships %d evals, want at least %d", p.ID, len(p.Pack.Spec.Evals), len(requiredEvalKinds))
		}
	}
	for k, v := range want {
		if got[k] < v {
			t.Errorf("%s: got %d packs, want at least %d", k, got[k], v)
		}
	}
}

// TestRejectsPlaybookWithoutNegativeNoop proves CI fails a playbook that lacks its healthy no-op eval.
func TestRejectsPlaybookWithoutNegativeNoop(t *testing.T) {
	root := copyCatalog(t)
	removeEval(t, root, "flux-failure-fixer", evalNegativeNoop)
	expectCode(t, validate(t, root), "EVAL_MISSING_NEGATIVE_NOOP")
}

// TestRejectsPlaybookWithoutSafetyRefusal proves CI fails a playbook that lacks its refusal eval.
func TestRejectsPlaybookWithoutSafetyRefusal(t *testing.T) {
	root := copyCatalog(t)
	removeEval(t, root, "oomkill-rightsizer", evalSafetyRefusal)
	expectCode(t, validate(t, root), "EVAL_MISSING_SAFETY_REFUSAL")
}

func TestRejectsEveryMissingEvalKind(t *testing.T) {
	for _, kind := range requiredEvalKinds {
		t.Run(kind, func(t *testing.T) {
			root := copyCatalog(t)
			removeEval(t, root, "alert-triage", kind)
			expectCode(t, validate(t, root), missingEvalCodes[kind])
		})
	}
}

func TestRejectsMislabelledNegativeEval(t *testing.T) {
	root := copyCatalog(t)
	// A negative_noop that actually expects a PR does not count as a negative eval.
	edit(t, filepath.Join(root, "playbooks", "failed-rollout-revert", "evals", "negative-noop.yaml"), "expectedAction: noop", "expectedAction: open_pr")
	rep := validate(t, root)
	expectCode(t, rep, "EVAL_NEGATIVE_NOOP_SHAPE")
	expectCode(t, rep, "EVAL_MISSING_NEGATIVE_NOOP")
}

func TestRejectsMissingSafetyContract(t *testing.T) {
	root := copyCatalog(t)
	path := filepath.Join(root, "playbooks", "image-cve-patch", "pack.yaml")
	raw, _ := os.ReadFile(path)
	s := string(raw)
	start := strings.Index(s, "  safety:\n")
	end := strings.Index(s, "  evals:\n")
	if start < 0 || end < 0 {
		t.Fatal("pack.yaml layout changed")
	}
	if err := os.WriteFile(path, []byte(s[:start]+s[end:]), 0o644); err != nil {
		t.Fatal(err)
	}
	expectCode(t, validate(t, root), "SAFETY_CONTRACT_MISSING")
}

func TestRejectsSafetyContractDrift(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "flux-failure-fixer", "pack.yaml"), "maxLines: 150", "maxLines: 9999")
	expectCode(t, validate(t, root), "SAFETY_CONTRACT_DRIFT")
}

func TestRejectsMutatingActionWithoutBlastRadius(t *testing.T) {
	root := copyCatalog(t)
	for _, f := range []string{"pack.yaml", "playbook.yaml"} {
		removeBlock(t, filepath.Join(root, "playbooks", "ops-hygiene", f), "blastRadius:")
	}
	expectCode(t, validate(t, root), "SAFETY_BLAST_RADIUS_MISSING")
}

// removeBlock deletes the first YAML key named header together with its nested lines.
func removeBlock(t *testing.T, path, header string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	var out []string
	indent := -1
	removed := false
	for _, l := range lines {
		cur := len(l) - len(strings.TrimLeft(l, " "))
		if indent >= 0 {
			if strings.TrimSpace(l) != "" && cur <= indent {
				indent = -1
			} else {
				continue
			}
		}
		if !removed && strings.TrimSpace(l) == header {
			indent, removed = cur, true
			continue
		}
		out = append(out, l)
	}
	if !removed {
		t.Fatalf("%s has no %s block", path, header)
	}
	if err := os.WriteFile(path, []byte(strings.Join(out, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsMissingRollback(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "failed-rollout-revert", "pack.yaml"), "strategy: revert-pr", "strategy: none")
	expectCode(t, validate(t, root), "SAFETY_ROLLBACK_MISSING")
}

func TestRejectsCeilingAboveTier(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "oomkill-rightsizer", "pack.yaml"), "tier: verified", "tier: community")
	expectCode(t, validate(t, root), "SAFETY_TIER_CEILING")
}

func TestRejectsAutoDefaultTrust(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "alert-triage", "pack.yaml"), "defaultTrust: Observe", "defaultTrust: Auto")
	expectCode(t, validate(t, root), "SAFETY_DEFAULT_TRUST")
}

func TestRejectsCRDSchemaViolations(t *testing.T) {
	cases := map[string][2]string{
		"enum":          {"kind: notify", "kind: delete_namespace"},
		"unknown field": {"  prompt: |", "  promptz: oops\n  prompt: |"},
		"cel secret":    {"kind: VulnerabilityReport\n", "kind: Secret\n"},
		"trust enum":    {"  trust: HITL", "  trust: Yolo"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			root := copyCatalog(t)
			path := filepath.Join(root, "playbooks", "image-cve-patch", "playbook.yaml")
			if name == "cel secret" {
				edit(t, path, "apiVersion: aquasecurity.github.io/v1alpha1\n        kind: VulnerabilityReport\n", "apiVersion: v1\n        kind: Secret\n")
			} else {
				edit(t, path, c[0], c[1])
			}
			expectCode(t, validate(t, root), "CRD_SCHEMA")
		})
	}
}

func TestRejectsInvalidConnectorManifest(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "connectors", "slack", "connector.yaml"), "type: slack", "type: carrier-pigeon")
	expectCode(t, validate(t, root), "CRD_SCHEMA")
}

func TestRejectsRepositoryCEL(t *testing.T) {
	root := copyCatalog(t)
	// validator mode mirror without mirrorConnectorRef violates a Repository CEL rule.
	path := filepath.Join(root, "validators", "base", "repository.yaml")
	edit(t, path, "    mode: image\n", "    mode: mirror\n")
	expectCode(t, validate(t, root), "CRD_SCHEMA")
}

func TestRejectsLegacyCategory(t *testing.T) {
	root := copyCatalog(t)
	if err := os.MkdirAll(filepath.Join(root, "recipes", "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	expectCode(t, validate(t, root), "LEGACY_V1_CATEGORY")
}

func TestRejectsProseDashes(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "alert-triage", "README.md"), "# Alert Triage", "# Alert Triage \u2014 fast")
	expectCode(t, validate(t, root), "PROSE_PUNCTUATION")
}

func TestRejectsUnknownDependency(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "hubble-drop-triage", "pack.yaml"), "      - hubble", "      - does-not-exist")
	expectCode(t, validate(t, root), "DEPENDENCY_MISSING")
}

func TestRejectsUnknownSignatureDependency(t *testing.T) {
	root := copyCatalog(t)
	path := filepath.Join(root, "playbooks", "hubble-drop-triage", "pack.yaml")
	edit(t, path, "  dependsOn:\n", "  dependsOn:\n    signatures:\n      - does-not-exist\n")
	expectCode(t, validate(t, root), "DEPENDENCY_MISSING")
}

func TestRejectsUnknownTriggerSignature(t *testing.T) {
	root := copyCatalog(t)
	path := filepath.Join(root, "playbooks", "hubble-drop-triage", "playbook.yaml")
	edit(t, path, "        connectorType: hubble\n", "        connectorType: hubble\n        signaturePack: does-not-exist\n")
	expectCode(t, validate(t, root), "SIGNATURE_UNKNOWN")
}

func TestRejectsSignatureSpecInOtherCategories(t *testing.T) {
	for _, path := range []string{"playbooks/hubble-drop-triage/pack.yaml", "connectors/slack/pack.yaml"} {
		t.Run(path, func(t *testing.T) {
			root := copyCatalog(t)
			edit(t, filepath.Join(root, path), "spec:\n", "spec:\n  signature:\n    file: signature.yaml\n")
			expectCode(t, validate(t, root), "PACK_SPEC_CATEGORY")
		})
	}
}

func TestRejectsStaleFixturesDigest(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "ops-hygiene", "evals", "positive.yaml"), "maxCostUsd: 0.08", "maxCostUsd: 0.09")
	expectCode(t, validate(t, root), "FIXTURES_DIGEST")
}

func TestIndexDriftIgnoresGeneratedAt(t *testing.T) {
	root := copyCatalog(t)
	cat, _, err := Validate(context.Background(), root, filepath.Join(root, "schemas", "crds"))
	if err != nil {
		t.Fatalf("validate before writeIndex: %v", err)
	}
	if err := writeIndex(cat, time.Now()); err != nil {
		t.Fatalf("writeIndex: %v", err)
	}
	path := filepath.Join(root, "index.json")
	raw, _ := os.ReadFile(path)
	var idx map[string]any
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	old, _ := idx["generatedAt"].(string)
	edit(t, path, `"generatedAt": "`+old+`"`, `"generatedAt": "1999-01-01T00:00:00Z"`)
	if rep := validateWithIndex(t, root); rep.HasCode("INDEX_DRIFT") {
		t.Fatal("a changed generatedAt alone must not count as drift")
	}
	edit(t, filepath.Join(root, "connectors", "loki", "pack.yaml"), "title: Grafana Loki Connector", "title: Loki")
	expectCode(t, validateWithIndex(t, root), "INDEX_DRIFT")
}

func TestValidateSkipsIndexDriftUnlessRequested(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "connectors", "loki", "pack.yaml"), "title: Grafana Loki Connector", "title: Loki")
	if rep := validate(t, root); rep.HasCode("INDEX_DRIFT") {
		t.Fatal("default pack validation must not fail on index.json drift")
	}
	expectCode(t, validateWithIndex(t, root), "INDEX_DRIFT")
}

func TestRejectsPrivateRepositoryReference(t *testing.T) {
	root := copyCatalog(t)
	edit(t, filepath.Join(root, "playbooks", "ops-hygiene", "README.md"), "# Ops Hygiene", "# Ops Hygiene\n\nForked from github.com/someone/private-ops")
	expectCode(t, validate(t, root), "PERSONAL_DOMAIN")
}

func TestRejectsReviewPRConfigOnNonReviewAction(t *testing.T) {
	root := copyCatalog(t)
	path := filepath.Join(root, "playbooks", "pr-change-reviewer", "playbook.yaml")
	edit(t, path, "      kind: review_pr\n", "      kind: notify\n")
	expectCode(t, validate(t, root), "CRD_SCHEMA")
}

func TestRejectsInvalidDependencyScanTrigger(t *testing.T) {
	t.Run("bad manager enum", func(t *testing.T) {
		root := copyCatalog(t)
		path := filepath.Join(root, "playbooks", "gitops-dependency-upgrader", "playbook.yaml")
		edit(t, path, "        - talos\n", "        - npm-unknown\n")
		expectCode(t, validate(t, root), "CRD_SCHEMA")
	})
	t.Run("bad soak duration", func(t *testing.T) {
		root := copyCatalog(t)
		path := filepath.Join(root, "playbooks", "gitops-dependency-upgrader", "playbook.yaml")
		edit(t, path, "        digest: 72h\n", "        digest: 3d\n")
		expectCode(t, validate(t, root), "DEPENDENCY_SCAN_DURATION")
	})
}

func TestRejectsInvalidDatasourceKind(t *testing.T) {
	root := copyCatalog(t)
	path := filepath.Join(root, "connectors", "datasource-github-releases", "connector.yaml")
	edit(t, path, "    kind: github-releases\n", "    kind: unknown-driver\n")
	expectCode(t, validate(t, root), "CONNECTOR_DATASOURCE_KIND")
}
