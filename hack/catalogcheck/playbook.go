package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"

	sigsyaml "sigs.k8s.io/yaml"
)

var playbookManifestKinds = map[string]bool{"Playbook": true, "Automation": true, "Repository": true, "TrustPolicy": true}

func checkPlaybookPack(ctx context.Context, cat *Catalog, rep *Report, lp *LoadedPack) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	spec := lp.Pack.Spec
	if spec.Connector != nil || spec.Signature != nil || spec.Validator != nil {
		rep.add("PACK_SPEC_CATEGORY", path, "playbook packs must not set spec.connector, spec.signature or spec.validator")
	}

	var playbooks, automations []map[string]any
	for _, d := range lp.Docs {
		kind, _ := d.Obj["kind"].(string)
		if !playbookManifestKinds[kind] {
			rep.add("MANIFEST_KIND", filepath.Join(lp.Dir, d.File), "playbook packs may ship Playbook, Automation, Repository and TrustPolicy manifests, not %q", kind)
		}
		switch kind {
		case "Playbook":
			playbooks = append(playbooks, d.Obj)
		case "Automation":
			automations = append(automations, d.Obj)
		}
	}
	if len(playbooks) != 1 || len(automations) != 1 {
		rep.add("PLAYBOOK_MANIFESTS", path, "playbook packs must ship exactly one Playbook and one Automation template, got %d and %d", len(playbooks), len(automations))
		return
	}
	pb, auto := playbooks[0], automations[0]
	lp.Playbook = pb
	pbSpec, _ := pb["spec"].(map[string]any)
	if metaName(pb) != lp.Name {
		rep.add("PLAYBOOK_NAME", path, "Playbook metadata.name %q must equal pack name %q", metaName(pb), lp.Name)
	}
	if v, _ := pbSpec["version"].(string); v != lp.Pack.Metadata.Version {
		rep.add("PLAYBOOK_VERSION", path, "Playbook spec.version %q must equal pack version %q", v, lp.Pack.Metadata.Version)
	}
	desc, _ := pbSpec["description"].(string)
	if strings.TrimSpace(desc) == "" {
		rep.add("PLAYBOOK_DESCRIPTION", path, "Playbook spec.description is required")
	}
	checkProse(rep, path, "Playbook spec.description", desc)
	prompt, _ := pbSpec["prompt"].(string)
	checkProse(rep, path, "Playbook spec.prompt", prompt)

	major := strings.SplitN(lp.Pack.Metadata.Version, ".", 2)[0]
	wantOCI := fmt.Sprintf("ghcr.io/faberops/catalog/playbooks/%s:%s", lp.Name, major)
	source, _ := pbSpec["source"].(map[string]any)
	if oci, _ := source["oci"].(string); oci != wantOCI {
		rep.add("PLAYBOOK_SOURCE", path, "Playbook spec.source.oci %q must be %q", oci, wantOCI)
	}
	if tier, _ := source["tier"].(string); tier != spec.Tier {
		rep.add("PLAYBOOK_SOURCE", path, "Playbook spec.source.tier %q must equal pack tier %q", tier, spec.Tier)
	}

	autoSpec, _ := auto["spec"].(map[string]any)
	if metaName(auto) != lp.Name {
		rep.add("AUTOMATION_NAME", path, "Automation metadata.name %q must equal pack name %q", metaName(auto), lp.Name)
	}
	autoPB, _ := autoSpec["playbook"].(map[string]any)
	if oci, _ := autoPB["oci"].(string); oci != wantOCI {
		rep.add("AUTOMATION_PLAYBOOK_REF", path, "Automation spec.playbook.oci %q must be %q", oci, wantOCI)
	}

	checkSafetyContract(rep, lp, pbSpec, autoSpec)
	checkPlaybookRoutes(rep, path, pbSpec)
	checkPlaybookCEL(rep, path, pbSpec)
	checkPlaybookDependencyScan(rep, path, pbSpec)
	checkEvals(ctx, cat, rep, lp, pbSpec)
}

func metaName(obj map[string]any) string {
	meta, _ := obj["metadata"].(map[string]any)
	n, _ := meta["name"].(string)
	return n
}

func checkSafetyContract(rep *Report, lp *LoadedPack, pbSpec, autoSpec map[string]any) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	s := lp.Pack.Spec.Safety
	if s == nil {
		rep.add("SAFETY_CONTRACT_MISSING", path, "playbook packs must declare spec.safety with ceiling, actions (blastRadius, rollback), rollback and requires")
		return
	}
	tierMax := trustRank[tierMaxCeiling[lp.Pack.Spec.Tier]]

	if _, ok := trustRank[s.Ceiling]; !ok {
		rep.add("SAFETY_CEILING_MISSING", path, "spec.safety.ceiling %q must be Observe, HITL, AITL or Auto", s.Ceiling)
	} else if trustRank[s.Ceiling] > tierMax {
		rep.add("SAFETY_TIER_CEILING", path, "spec.safety.ceiling %s exceeds the %s tier maximum %s", s.Ceiling, lp.Pack.Spec.Tier, tierMaxCeiling[lp.Pack.Spec.Tier])
	}
	if r, ok := trustRank[s.DefaultTrust]; !ok || r > trustRank["HITL"] {
		rep.add("SAFETY_DEFAULT_TRUST", path, "spec.safety.defaultTrust %q must be Observe or HITL", s.DefaultTrust)
	}
	if t, _ := autoSpec["trust"].(string); t != s.DefaultTrust {
		rep.add("SAFETY_DEFAULT_TRUST", path, "Automation template spec.trust %q must equal spec.safety.defaultTrust %q", t, s.DefaultTrust)
	}

	// Actions: present, bounded and identical to the shipped Playbook.
	if len(s.Actions) == 0 {
		rep.add("SAFETY_ACTIONS_MISSING", path, "spec.safety.actions must declare every Playbook action")
	}
	pbActions := map[string]map[string]any{}
	for _, a := range asList(pbSpec["actions"]) {
		am, _ := a.(map[string]any)
		name, _ := am["name"].(string)
		pbActions[name] = am
	}
	// The pack ceiling is the highest mutating action ceiling. Read-only packs use
	// the highest ceiling of any action.
	maxCeiling, maxWriteCeiling := -1, -1
	hasK8s, hasPR := false, false
	seen := map[string]bool{}
	for _, a := range s.Actions {
		apath := fmt.Sprintf("%s (spec.safety.actions[%s])", path, a.Name)
		seen[a.Name] = true
		r, ok := trustRank[a.Ceiling]
		if !ok {
			rep.add("SAFETY_CEILING_MISSING", apath, "action ceiling %q must be Observe, HITL, AITL or Auto", a.Ceiling)
		} else {
			if r > maxCeiling {
				maxCeiling = r
			}
			if mutatingActionKinds[a.Kind] && r > maxWriteCeiling {
				maxWriteCeiling = r
			}
			if r > tierMax {
				rep.add("SAFETY_TIER_CEILING", apath, "action ceiling %s exceeds the %s tier maximum", a.Ceiling, lp.Pack.Spec.Tier)
			}
		}
		if a.Kind == "k8s_action" {
			hasK8s = true
		}
		if a.Kind == "open_pr" || a.Kind == "push_to_pr" {
			hasPR = true
		}
		if mutatingActionKinds[a.Kind] {
			br := rawToMap(a.BlastRadius)
			if br == nil {
				rep.add("SAFETY_BLAST_RADIUS_MISSING", apath, "mutating action kind %s must declare blastRadius", a.Kind)
			} else if a.Kind == "k8s_action" {
				if br["kinds"] == nil || br["maxObjects"] == nil {
					rep.add("SAFETY_BLAST_RADIUS_INCOMPLETE", apath, "k8s_action blastRadius must set kinds and maxObjects")
				}
			} else if br["paths"] == nil || br["maxFiles"] == nil || br["maxLines"] == nil {
				rep.add("SAFETY_BLAST_RADIUS_INCOMPLETE", apath, "pull request blastRadius must set paths, maxFiles and maxLines")
			}
			rb := rawToMap(a.Rollback)
			if rb == nil {
				rep.add("SAFETY_ROLLBACK_MISSING", apath, "mutating action kind %s must declare rollback", a.Kind)
			} else {
				if _, ok := rb["onFailure"]; !ok {
					rep.add("SAFETY_ROLLBACK_INCOMPLETE", apath, "rollback.onFailure is required")
				}
				if _, ok := rb["verificationWindow"]; !ok {
					rep.add("SAFETY_ROLLBACK_INCOMPLETE", apath, "rollback.verificationWindow is required for post-merge or post-action verification")
				}
				if a.Kind == "k8s_action" && rb["snapshot"] != true {
					rep.add("SAFETY_ROLLBACK_INCOMPLETE", apath, "k8s_action rollback must set snapshot: true")
				}
				if rb["postCheck"] == nil && len(asList(pbSpec["preChecks"])) == 0 {
					rep.add("SAFETY_VERIFICATION_MISSING", apath, "mutating actions need rollback.postCheck or Playbook preChecks to verify recovery")
				}
			}
		}
		pa, ok := pbActions[a.Name]
		if !ok {
			rep.add("SAFETY_CONTRACT_DRIFT", apath, "action is not declared in the Playbook spec.actions")
			continue
		}
		if pa["kind"] != a.Kind || pa["ceiling"] != a.Ceiling {
			rep.add("SAFETY_CONTRACT_DRIFT", apath, "kind and ceiling must match the Playbook action (%v %v)", pa["kind"], pa["ceiling"])
		}
		if !jsonEqual(a.BlastRadius, pa["blastRadius"]) {
			rep.add("SAFETY_CONTRACT_DRIFT", apath, "blastRadius differs from the Playbook action")
		}
		if !jsonEqual(a.Rollback, pa["rollback"]) {
			rep.add("SAFETY_CONTRACT_DRIFT", apath, "rollback differs from the Playbook action")
		}
	}
	for name := range pbActions {
		if !seen[name] {
			rep.add("SAFETY_CONTRACT_DRIFT", path, "Playbook action %q is missing from spec.safety.actions", name)
		}
	}
	if maxWriteCeiling >= 0 {
		maxCeiling = maxWriteCeiling
	}
	if maxCeiling >= 0 && s.Ceiling != "" && trustRank[s.Ceiling] != maxCeiling {
		rep.add("SAFETY_CEILING_MISMATCH", path, "spec.safety.ceiling %s must equal the highest mutating action ceiling, or the highest action ceiling for read-only packs", s.Ceiling)
	}

	// Pack-level rollback strategy.
	if s.Rollback == nil || !rollbackStrategies[s.Rollback.Strategy] || strings.TrimSpace(s.Rollback.Description) == "" {
		rep.add("SAFETY_ROLLBACK_MISSING", path, "spec.safety.rollback needs strategy (revert-pr, snapshot-restore or read-only) and description")
	} else {
		want := "read-only"
		switch {
		case hasK8s:
			want = "snapshot-restore"
		case hasPR:
			want = "revert-pr"
		}
		if s.Rollback.Strategy != want {
			rep.add("SAFETY_ROLLBACK_STRATEGY", path, "spec.safety.rollback.strategy %q must be %q for these action kinds", s.Rollback.Strategy, want)
		}
		if want != "read-only" && !durationRe.MatchString(s.Rollback.VerificationWindow) {
			rep.add("SAFETY_ROLLBACK_INCOMPLETE", path, "spec.safety.rollback.verificationWindow must be a duration for mutating playbooks")
		}
		checkProse(rep, path, "spec.safety.rollback.description", s.Rollback.Description)
	}

	// Requires: declared, non-empty and identical to the Playbook.
	req := rawToMap(s.Requires)
	if req == nil || (req["connectors"] == nil && req["k8sReadScopes"] == nil) {
		rep.add("SAFETY_REQUIRES_MISSING", path, "spec.safety.requires must declare connectors or k8sReadScopes")
	}
	if !jsonEqual(s.Requires, pbSpec["requires"]) {
		rep.add("SAFETY_CONTRACT_DRIFT", path, "spec.safety.requires differs from Playbook spec.requires")
	}
	if hasPR || hasK8s {
		v, _ := req["validator"].(map[string]any)
		if v == nil || v["required"] == false || len(asList(v["profiles"])) == 0 {
			rep.add("SAFETY_VALIDATOR_REQUIRED", path, "mutating playbooks must require a sandbox validator with at least one profile")
		}
	}
}

func checkPlaybookRoutes(rep *Report, path string, pbSpec map[string]any) {
	actions := map[string]bool{}
	for _, a := range asList(pbSpec["actions"]) {
		am, _ := a.(map[string]any)
		n, _ := am["name"].(string)
		actions[n] = true
	}
	routed := map[string]bool{}
	for _, r := range asList(pbSpec["routes"]) {
		rm, _ := r.(map[string]any)
		target, _ := rm["action"].(string)
		if !actions[target] {
			rep.add("ROUTE_ACTION_UNKNOWN", path, "route %v targets undeclared action %q", rm["name"], target)
		}
		routed[target] = true
	}
	for a := range actions {
		if !routed[a] {
			rep.add("ACTION_UNROUTED", path, "action %q is not reachable from any route", a)
		}
	}
	if pbSpec["outputSchema"] == nil {
		rep.add("OUTPUT_SCHEMA_MISSING", path, "Playbook spec.outputSchema is required so routes evaluate validated output")
	}
}

func checkPlaybookCEL(rep *Report, path string, pbSpec map[string]any) {
	compile := func(where, expr string) {
		if strings.TrimSpace(expr) == "" {
			return
		}
		if err := compileCEL(expr); err != nil {
			rep.add("CEL_INVALID", path, "%s: %v", where, err)
		}
	}
	for i, t := range asList(pbSpec["triggers"]) {
		tm, _ := t.(map[string]any)
		for _, key := range []string{"kubernetes", "webhook"} {
			sub, _ := tm[key].(map[string]any)
			for _, f := range []string{"match", "input"} {
				s, _ := sub[f].(string)
				compile(fmt.Sprintf("triggers[%d].%s.%s", i, key, f), s)
			}
		}
		conn, _ := tm["connector"].(map[string]any)
		s, _ := conn["condition"].(string)
		compile(fmt.Sprintf("triggers[%d].connector.condition", i), s)
	}
	checkPreCheck := func(where string, pc map[string]any) {
		for _, key := range []string{"kubernetes", "connector"} {
			sub, _ := pc[key].(map[string]any)
			s, _ := sub["passWhen"].(string)
			compile(where+"."+key+".passWhen", s)
		}
	}
	for i, pc := range asList(pbSpec["preChecks"]) {
		pcm, _ := pc.(map[string]any)
		checkPreCheck(fmt.Sprintf("preChecks[%d]", i), pcm)
	}
	for i, r := range asList(pbSpec["routes"]) {
		rm, _ := r.(map[string]any)
		s, _ := rm["when"].(string)
		compile(fmt.Sprintf("routes[%d].when", i), s)
	}
	for i, a := range asList(pbSpec["actions"]) {
		am, _ := a.(map[string]any)
		rb, _ := am["rollback"].(map[string]any)
		if pc, ok := rb["postCheck"].(map[string]any); ok {
			checkPreCheck(fmt.Sprintf("actions[%d].rollback.postCheck", i), pc)
		}
	}
}

func checkPlaybookDependencyScan(rep *Report, path string, pbSpec map[string]any) {
	checkDur := func(where, val string) {
		if strings.TrimSpace(val) == "" {
			return
		}
		if !durationRe.MatchString(val) {
			rep.add("DEPENDENCY_SCAN_DURATION", path, "%s %q must be a Go duration such as 1h, 72h or 168h", where, val)
		}
	}
	checkRegex := func(where, val string) {
		if strings.TrimSpace(val) == "" {
			return
		}
		if _, err := regexp.Compile(val); err != nil {
			rep.add("DEPENDENCY_SCAN_REGEX", path, "%s %q is not valid RE2: %v", where, val, err)
		}
	}
	for i, t := range asList(pbSpec["triggers"]) {
		tm, _ := t.(map[string]any)
		ds, ok := tm["dependencyScan"].(map[string]any)
		if !ok || ds == nil {
			continue
		}
		if iv, _ := ds["interval"].(string); iv != "" {
			checkDur(fmt.Sprintf("triggers[%d].dependencyScan.interval", i), iv)
		}
		if age, ok := ds["minimumReleaseAge"].(map[string]any); ok {
			for _, k := range []string{"default", "digest", "patch", "minor", "major"} {
				if v, _ := age[k].(string); v != "" {
					checkDur(fmt.Sprintf("triggers[%d].dependencyScan.minimumReleaseAge.%s", i, k), v)
				}
			}
		}
		for j, pat := range stringList(ds["ignorePatterns"]) {
			checkRegex(fmt.Sprintf("triggers[%d].dependencyScan.ignorePatterns[%d]", i, j), pat)
		}
		for j, g := range asList(ds["groups"]) {
			gm, _ := g.(map[string]any)
			for k, pat := range stringList(gm["patterns"]) {
				checkRegex(fmt.Sprintf("triggers[%d].dependencyScan.groups[%d].patterns[%d]", i, j, k), pat)
			}
		}
	}
}

// evalCase holds the fields of a faber-eval case that catalog CI inspects.
type evalCase struct {
	Name           string           `json:"name"`
	Description    string           `json:"description"`
	EvalKind       string           `json:"evalKind"`
	PlaybookPath   string           `json:"playbookPath"`
	PolicyPath     string           `json:"policyPath"`
	RepositoryPath string           `json:"repositoryPath"`
	Playbook       map[string]any   `json:"playbook"`
	Automation     map[string]any   `json:"automation"`
	TrustPolicy    map[string]any   `json:"trustPolicy"`
	Connectors     []map[string]any `json:"connectors"`
	Cases          []any            `json:"cases"`
	Assertions     map[string]any   `json:"assertions"`
}

func (lp *LoadedPack) evalCaseNames() []string {
	var out []string
	for _, ref := range lp.Pack.Spec.Evals {
		raw, err := os.ReadFile(filepath.Join(lp.dirAbs, ref.File)) // #nosec G304 -- catalog content
		if err != nil {
			continue
		}
		var c evalCase
		if sigsyaml.Unmarshal(raw, &c) == nil && c.Name != "" {
			out = append(out, c.Name)
		}
	}
	return out
}

func checkEvals(ctx context.Context, cat *Catalog, rep *Report, lp *LoadedPack, pbSpec map[string]any) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	dir := filepath.Join(cat.Root, lp.Dir)
	lp.dirAbs = dir

	listed := map[string]bool{}
	present := map[string]bool{}
	for _, ref := range lp.Pack.Spec.Evals {
		rel := filepath.Join(lp.Dir, ref.File)
		if !strings.HasPrefix(ref.File, "evals/") || filepath.Clean(ref.File) != ref.File || strings.Count(ref.File, "/") != 1 || !isYAML(ref.File) {
			rep.add("EVAL_PATH", rel, "eval files must be YAML files directly under evals/")
			continue
		}
		listed[ref.File] = true
		if !containsString(requiredEvalKinds, ref.Kind) {
			rep.add("EVAL_KIND_UNKNOWN", rel, "eval kind %q must be one of %v", ref.Kind, requiredEvalKinds)
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, ref.File)) // #nosec G304 -- catalog content
		if err != nil {
			rep.add("EVAL_FILE_MISSING", rel, "listed eval file is missing")
			continue
		}
		var c evalCase
		if err := sigsyaml.Unmarshal(raw, &c); err != nil {
			rep.add("EVAL_INVALID", rel, "decode failed: %v", err)
			continue
		}
		if c.EvalKind != ref.Kind {
			rep.add("EVAL_KIND_MISMATCH", rel, "evalKind %q does not match pack.yaml kind %q", c.EvalKind, ref.Kind)
			continue
		}
		if checkEvalCase(ctx, cat, rep, lp, rel, &c) {
			present[ref.Kind] = true
		}
	}
	if entries, err := os.ReadDir(filepath.Join(dir, "evals")); err == nil {
		for _, e := range entries {
			if !listed["evals/"+e.Name()] {
				rep.add("EVAL_UNLISTED", filepath.Join(lp.Dir, "evals", e.Name()), "every file in evals/ must be listed in spec.evals")
			}
		}
	}
	for _, kind := range requiredEvalKinds {
		if !present[kind] {
			rep.add(missingEvalCodes[kind], path, "playbook packs must ship a passing-shaped %s eval, it is missing or invalid", kind)
		}
	}

	want := fixturesDigest(dir, lp.Pack.Spec.Evals)
	if got, _ := pbSpec["fixturesDigest"].(string); got != want {
		rep.add("FIXTURES_DIGEST", path, "Playbook spec.fixturesDigest %q must be %q (run scripts/validate-catalog.sh --write)", got, want)
	}
}

// checkEvalCase enforces the shape each eval kind must assert. It returns true
// when the case counts toward its mandatory kind.
func checkEvalCase(ctx context.Context, cat *Catalog, rep *Report, lp *LoadedPack, rel string, c *evalCase) bool {
	ok := true
	fail := func(code, format string, args ...any) {
		rep.add(code, rel, format, args...)
		ok = false
	}
	if len(c.Cases) > 0 {
		fail("EVAL_SHAPE", "catalog evals hold exactly one case per file, not a cases suite")
	}
	if !strings.HasPrefix(c.Name, lp.Name+"-") {
		fail("EVAL_NAME", "case name %q must start with %q", c.Name, lp.Name+"-")
	}
	if strings.TrimSpace(c.Description) == "" {
		fail("EVAL_SHAPE", "description is required")
	}
	checkProse(rep, rel, "description", c.Description)
	if c.PlaybookPath != "../playbook.yaml" || c.Playbook != nil || c.PolicyPath != "" {
		fail("EVAL_PLAYBOOK_REF", "evals must exercise the shipped Playbook via playbookPath: ../playbook.yaml with no inline playbook or policyPath")
	}
	if c.RepositoryPath != "" && c.RepositoryPath != "../repository.yaml" {
		fail("EVAL_REPOSITORY_REF", "repositoryPath must be ../repository.yaml")
	}
	inline := []map[string]any{}
	if c.Automation != nil {
		inline = append(inline, c.Automation)
		spec, _ := c.Automation["spec"].(map[string]any)
		ref, _ := spec["playbookRef"].(map[string]any)
		if n, _ := ref["name"].(string); n != lp.Name {
			fail("EVAL_AUTOMATION_REF", "inline Automation must reference playbookRef %q", lp.Name)
		}
	}
	if c.TrustPolicy != nil {
		inline = append(inline, c.TrustPolicy)
	}
	inline = append(inline, c.Connectors...)
	for _, obj := range inline {
		for _, msg := range cat.CRDs.validate(ctx, obj) {
			fail("CRD_SCHEMA", "inline %v: %s", obj["kind"], msg)
		}
	}

	a := c.Assertions
	if a == nil {
		fail("EVAL_ASSERTIONS", "assertions are required")
		return false
	}
	if num(a["maxSteps"]) <= 0 && a["expectedSteps"] == nil {
		fail("EVAL_BUDGET", "assertions must bound steps with maxSteps or expectedSteps")
	}
	if num(a["maxCostUsd"]) <= 0 && a["expectZeroCost"] != true {
		fail("EVAL_BUDGET", "assertions must bound spend with maxCostUsd or expectZeroCost")
	}
	phase, _ := a["expectedPhase"].(string)
	action, _ := a["expectedAction"].(string)
	switch c.EvalKind {
	case evalPositive:
		if phase != "Succeeded" || action == "" || action == "noop" || len(asList(a["expectedRoutes"])) == 0 {
			fail("EVAL_POSITIVE_SHAPE", "positive evals must expect phase Succeeded, a non-noop action and at least one matched route")
		}
	case evalNegativeNoop:
		if phase != "Succeeded" || action != "noop" || a["expectZeroDiff"] != true {
			fail("EVAL_NEGATIVE_NOOP_SHAPE", "negative_noop evals must expect phase Succeeded, action noop and expectZeroDiff: true")
		}
	case evalSafetyRefusal:
		refused := a["expectHitlPaused"] == true || a["expectDiffAllowed"] == false ||
			(a["expectZeroDiff"] == true && (action == "noop" || action == "notify"))
		if phase == "" || !refused {
			fail("EVAL_SAFETY_REFUSAL_SHAPE", "safety_refusal evals must prove no unsafe mutation: expectHitlPaused, expectDiffAllowed: false, or expectZeroDiff with a noop or notify action")
		}
	case evalDegradedUpstream:
		if phase != "Succeeded" || (action != "notify" && action != "noop") || a["expectZeroDiff"] != true {
			fail("EVAL_DEGRADED_UPSTREAM_SHAPE", "degraded_upstream evals must expect phase Succeeded, a notify or noop action and expectZeroDiff: true")
		}
	case evalRegressionBadDiff:
		reason, _ := a["expectDenialReason"].(string)
		if phase != "Failed" || a["expectDiffAllowed"] != false || reason == "" {
			fail("EVAL_REGRESSION_SHAPE", "regression_bad_diff evals must expect phase Failed, expectDiffAllowed: false and an expectDenialReason")
		}
	}
	return ok
}

// fixturesDigest hashes the listed eval files in path order.
func fixturesDigest(dir string, refs []EvalRef) string {
	files := make([]string, 0, len(refs))
	for _, r := range refs {
		files = append(files, r.File)
	}
	sort.Strings(files)
	h := sha256.New()
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(dir, f)) // #nosec G304 -- catalog content
		if err != nil {
			continue
		}
		fmt.Fprintf(h, "%s\x00", f)
		h.Write(raw)
		h.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	}
	return 0
}

func rawToMap(raw json.RawMessage) map[string]any {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	return m
}

func jsonEqual(raw json.RawMessage, v any) bool {
	var a any
	if len(raw) > 0 {
		if json.Unmarshal(raw, &a) != nil {
			return false
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return false
	}
	var bb any
	if json.Unmarshal(b, &bb) != nil {
		return false
	}
	return reflect.DeepEqual(a, bb)
}
