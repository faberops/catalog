package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	yamlv3 "go.yaml.in/yaml/v3"
	sigsyaml "sigs.k8s.io/yaml"
)

// Issue is one validation failure with a stable machine-readable code.
type Issue struct {
	Code    string `json:"code"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

func (i Issue) String() string {
	if i.Path != "" {
		return fmt.Sprintf("[%s] %s: %s", i.Code, i.Path, i.Message)
	}
	return fmt.Sprintf("[%s] %s", i.Code, i.Message)
}

// Report collects issues across the whole catalog.
type Report struct {
	Issues []Issue
}

func (r *Report) add(code, path, format string, args ...any) {
	r.Issues = append(r.Issues, Issue{Code: code, Path: filepath.ToSlash(path), Message: fmt.Sprintf(format, args...)})
}

// HasCode reports whether any issue carries code.
func (r *Report) HasCode(code string) bool {
	for _, i := range r.Issues {
		if i.Code == code {
			return true
		}
	}
	return false
}

type manifestDoc struct {
	File string
	Obj  map[string]any
}

// LoadedPack is one parsed pack directory.
type LoadedPack struct {
	ID        string
	Category  string
	Name      string
	Dir       string // relative to the catalog root
	Pack      *Pack
	Docs      []manifestDoc
	Playbook  map[string]any
	Signature *FailureSignature
	dirAbs    string
}

// Catalog is a fully loaded Catalog v2 repository.
type Catalog struct {
	Root  string
	CRDs  *crdSet
	Packs []*LoadedPack
}

var (
	dnsNameRe  = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	semverRe   = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	vSemverRe  = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	durationRe = regexp.MustCompile(`^([0-9]+(\.[0-9]+)?(ns|us|ms|s|m|h))+$`)
	ociRefRe   = regexp.MustCompile(`^ghcr\.io/faberops/catalog/playbooks/([a-z0-9-]+):([0-9]+)$`)
	imageRefRe = regexp.MustCompile(`^[a-z0-9.-]+(:[0-9]+)?(/[a-z0-9._-]+)+(:[A-Za-z0-9._-]+)?(@sha256:[0-9a-f]{64})?$`)
)

// Validate loads root and returns every catalog violation.
func Validate(ctx context.Context, root, crdDir string) (*Catalog, *Report, error) {
	crds, err := loadCRDs(crdDir)
	if err != nil {
		return nil, nil, err
	}
	rep := &Report{}
	cat := &Catalog{Root: root, CRDs: crds}

	for _, legacy := range legacyCategories {
		if info, statErr := os.Stat(filepath.Join(root, legacy)); statErr == nil && info.IsDir() {
			rep.add("LEGACY_V1_CATEGORY", legacy, "Catalog v1 directory %s/ must be removed, use playbooks/, connectors/, signatures/ or validators/", legacy)
		}
	}

	for _, category := range categories {
		catDir := filepath.Join(root, category)
		entries, readErr := os.ReadDir(catDir)
		if readErr != nil {
			rep.add("CATEGORY_MISSING", category, "category directory is missing: %v", readErr)
			continue
		}
		for _, e := range entries {
			rel := filepath.Join(category, e.Name())
			if !e.IsDir() {
				rep.add("STRAY_FILE", rel, "only pack directories may live directly under %s/", category)
				continue
			}
			lp := loadPack(ctx, cat, rep, category, e.Name())
			if lp != nil {
				cat.Packs = append(cat.Packs, lp)
			}
		}
	}
	sort.Slice(cat.Packs, func(i, j int) bool { return cat.Packs[i].ID < cat.Packs[j].ID })
	if len(cat.Packs) == 0 {
		rep.add("CATALOG_EMPTY", "", "catalog contains zero packs")
	}

	checkCrossPack(cat, rep)
	checkHygiene(root, rep)
	return cat, rep, nil
}

func loadPack(ctx context.Context, cat *Catalog, rep *Report, category, name string) *LoadedPack {
	rel := filepath.Join(category, name)
	dir := filepath.Join(cat.Root, rel)
	raw, err := os.ReadFile(filepath.Join(dir, "pack.yaml")) // #nosec G304 -- catalog content
	if err != nil {
		rep.add("PACK_METADATA_MISSING", rel, "pack.yaml is required: %v", err)
		return nil
	}
	var p Pack
	if err := sigsyaml.UnmarshalStrict(raw, &p); err != nil {
		rep.add("PACK_METADATA_INVALID", filepath.Join(rel, "pack.yaml"), "strict decode failed: %v", err)
		return nil
	}
	lp := &LoadedPack{ID: category + "/" + name, Category: category, Name: name, Dir: rel, Pack: &p}
	path := filepath.Join(rel, "pack.yaml")

	if p.APIVersion != packAPIVersion || p.Kind != packKind {
		rep.add("PACK_API_VERSION", path, "want apiVersion %s kind %s, got %s %s", packAPIVersion, packKind, p.APIVersion, p.Kind)
	}
	m := p.Metadata
	if m.Name != name || !dnsNameRe.MatchString(m.Name) {
		rep.add("PACK_NAME", path, "metadata.name %q must be DNS-1123 and equal the directory name %q", m.Name, name)
	}
	if m.Category != category {
		rep.add("PACK_CATEGORY", path, "metadata.category %q must equal parent directory %q", m.Category, category)
	}
	if !semverRe.MatchString(m.Version) {
		rep.add("PACK_VERSION", path, "metadata.version %q must be strict SemVer", m.Version)
	}
	if strings.TrimSpace(m.Title) == "" || strings.TrimSpace(m.Description) == "" {
		rep.add("PACK_METADATA_INCOMPLETE", path, "metadata.title and metadata.description are required")
	}
	if len(m.Maintainers) == 0 {
		rep.add("PACK_METADATA_INCOMPLETE", path, "metadata.maintainers must list at least one maintainer")
	}
	if !vSemverRe.MatchString(p.Spec.MinFaberVersion) {
		rep.add("PACK_MIN_FABER_VERSION", path, "spec.minFaberVersion %q must look like v2.0.0", p.Spec.MinFaberVersion)
	}
	if _, ok := tierMaxCeiling[p.Spec.Tier]; !ok {
		rep.add("PACK_TIER", path, "spec.tier %q must be verified, community or experimental", p.Spec.Tier)
	}
	if _, err := os.Stat(filepath.Join(dir, "README.md")); err != nil {
		rep.add("PACK_README_MISSING", rel, "README.md is required")
	}
	checkProse(rep, path, "metadata.title", m.Title)
	checkProse(rep, path, "metadata.description", m.Description)

	for _, f := range p.Spec.Manifests {
		docs, err := readManifest(dir, f)
		if err != nil {
			rep.add("MANIFEST_UNREADABLE", filepath.Join(rel, f), "%v", err)
			continue
		}
		for i, obj := range docs {
			for _, msg := range cat.CRDs.validate(ctx, obj) {
				rep.add("CRD_SCHEMA", fmt.Sprintf("%s#%d", filepath.Join(rel, f), i), "%s", msg)
			}
			lp.Docs = append(lp.Docs, manifestDoc{File: f, Obj: obj})
		}
	}
	checkUnlistedYAML(rep, lp, dir)

	switch category {
	case "playbooks":
		checkPlaybookPack(ctx, cat, rep, lp)
	case "connectors":
		checkConnectorPack(rep, lp)
	case "signatures":
		checkSignaturePack(rep, lp, dir)
	case "validators":
		checkValidatorPack(rep, lp)
	}
	return lp
}

// checkUnlistedYAML rejects YAML files at the pack root that pack.yaml does not reference,
// so nothing ships unvalidated.
func checkUnlistedYAML(rep *Report, lp *LoadedPack, dir string) {
	listed := map[string]bool{"pack.yaml": true}
	for _, f := range lp.Pack.Spec.Manifests {
		listed[f] = true
	}
	if lp.Pack.Spec.Signature != nil {
		listed[lp.Pack.Spec.Signature.File] = true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			if e.Name() != "evals" || lp.Category != "playbooks" {
				rep.add("PACK_STRAY_DIR", filepath.Join(lp.Dir, e.Name()), "unexpected directory inside pack")
			}
			continue
		}
		if isYAML(e.Name()) && !listed[e.Name()] {
			// Playbook packs may keep repository.yaml as an eval-only fixture without shipping it in spec.manifests.
			if lp.Category == "playbooks" && e.Name() == "repository.yaml" {
				continue
			}
			rep.add("PACK_UNLISTED_FILE", filepath.Join(lp.Dir, e.Name()), "YAML file is not referenced by pack.yaml")
		}
	}
}

func readManifest(dir, file string) ([]map[string]any, error) {
	if file != filepath.Base(file) {
		return nil, errors.New("manifest paths must be plain file names inside the pack")
	}
	raw, err := os.ReadFile(filepath.Join(dir, file)) // #nosec G304 -- catalog content
	if err != nil {
		return nil, err
	}
	return decodeYAMLDocs(raw)
}

func decodeYAMLDocs(raw []byte) ([]map[string]any, error) {
	dec := yamlv3.NewDecoder(bytes.NewReader(raw))
	var out []map[string]any
	for {
		var node yamlv3.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		chunk, err := yamlv3.Marshal(&node)
		if err != nil {
			return nil, err
		}
		jsonRaw, err := sigsyaml.YAMLToJSON(chunk)
		if err != nil {
			return nil, err
		}
		if string(bytes.TrimSpace(jsonRaw)) == "null" {
			continue
		}
		var obj map[string]any
		if err := sigsyaml.Unmarshal(jsonRaw, &obj); err != nil {
			return nil, err
		}
		out = append(out, obj)
	}
	if len(out) == 0 {
		return nil, errors.New("file contains no YAML documents")
	}
	return out, nil
}

func (c *Catalog) pack(id string) *LoadedPack {
	for _, p := range c.Packs {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func checkCrossPack(cat *Catalog, rep *Report) {
	connectorTypes := map[string]string{}
	validatorVariants := map[string]string{}
	for _, p := range cat.Packs {
		if p.Category == "connectors" && p.Pack.Spec.Connector != nil {
			ct := p.Pack.Spec.Connector.Type
			if prev, dup := connectorTypes[ct]; dup && ct != "datasource" {
				rep.add("CONNECTOR_TYPE_DUPLICATE", p.Dir, "connector type %q is already provided by %s", ct, prev)
			}
			connectorTypes[ct] = p.ID
		}
		if p.Category == "validators" && p.Pack.Spec.Validator != nil {
			validatorVariants[p.Pack.Spec.Validator.Variant] = p.ID
		}
	}
	evalNames := map[string]string{}
	for _, p := range cat.Packs {
		path := filepath.Join(p.Dir, "pack.yaml")
		if d := p.Pack.Spec.DependsOn; d != nil {
			for _, n := range d.Connectors {
				if cat.pack("connectors/"+n) == nil {
					rep.add("DEPENDENCY_MISSING", path, "dependsOn.connectors %q has no connectors/%s pack", n, n)
				}
			}
			for _, n := range d.Signatures {
				if cat.pack("signatures/"+n) == nil {
					rep.add("DEPENDENCY_MISSING", path, "dependsOn.signatures %q has no signatures/%s pack", n, n)
				}
			}
			for _, n := range d.Validators {
				if cat.pack("validators/"+n) == nil {
					rep.add("DEPENDENCY_MISSING", path, "dependsOn.validators %q has no validators/%s pack", n, n)
				}
			}
		}
		if p.Category != "playbooks" || p.Playbook == nil {
			continue
		}
		spec, _ := p.Playbook["spec"].(map[string]any)
		requires, _ := spec["requires"].(map[string]any)
		for _, t := range stringList(requires["connectors"]) {
			if _, ok := connectorTypes[t]; !ok {
				rep.add("REQUIRED_CONNECTOR_UNPUBLISHED", path, "requires.connectors type %q has no connectors/ pack in this catalog", t)
			}
		}
		if v, ok := requires["validator"].(map[string]any); ok {
			if variant, _ := v["variant"].(string); variant != "" {
				if _, ok := validatorVariants[variant]; !ok {
					rep.add("REQUIRED_VALIDATOR_UNPUBLISHED", path, "requires.validator.variant %q has no validators/ pack", variant)
				}
			}
		}
		for _, ref := range signatureRefs(spec) {
			if builtinSignaturePacks[ref] {
				continue
			}
			if cat.pack("signatures/"+ref) == nil {
				rep.add("SIGNATURE_UNKNOWN", path, "trigger signaturePack %q has no signatures/%s pack", ref, ref)
			}
			if !containsString(dependsOnList(p, "signatures"), ref) {
				rep.add("SIGNATURE_NOT_DECLARED", path, "trigger signaturePack %q must be listed under spec.dependsOn.signatures", ref)
			}
		}
		for _, n := range p.evalCaseNames() {
			if prev, dup := evalNames[n]; dup {
				rep.add("EVAL_NAME_DUPLICATE", p.Dir, "eval case name %q is also used by %s", n, prev)
			}
			evalNames[n] = p.ID
		}
	}
}

// builtinSignaturePacks are compiled into the Faber controller and need no catalog pack.
var builtinSignaturePacks = map[string]bool{
	"db-pool-exhausted":          true,
	"tls-cert-expired-in-memory": true,
	"redis-readonly-failover":    true,
	"soft-oom-heap":              true,
	"dns-wedged":                 true,
}

func dependsOnList(p *LoadedPack, kind string) []string {
	d := p.Pack.Spec.DependsOn
	if d == nil {
		return nil
	}
	switch kind {
	case "connectors":
		return d.Connectors
	case "signatures":
		return d.Signatures
	default:
		return d.Validators
	}
}

func signatureRefs(spec map[string]any) []string {
	var out []string
	triggers, _ := spec["triggers"].([]any)
	for _, t := range triggers {
		tm, _ := t.(map[string]any)
		conn, _ := tm["connector"].(map[string]any)
		if s, _ := conn["signaturePack"].(string); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func stringList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, it := range items {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
