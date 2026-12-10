package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const indexSchemaVersion = "v2"

type Index struct {
	SchemaVersion string         `json:"schemaVersion"`
	GeneratedAt   string         `json:"generatedAt"`
	CatalogName   string         `json:"catalogName"`
	APIVersion    string         `json:"apiVersion"`
	Categories    map[string]int `json:"categories"`
	Packs         []IndexEntry   `json:"packs"`
}

type IndexEntry struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	Category         string         `json:"category"`
	Version          string         `json:"version"`
	Title            string         `json:"title"`
	Description      string         `json:"description"`
	Tags             []string       `json:"tags,omitempty"`
	Maintainers      []string       `json:"maintainers"`
	MinFaberVersion  string         `json:"minFaberVersion"`
	Tier             string         `json:"tier"`
	Path             string         `json:"path"`
	Digest           string         `json:"digest"`
	Files            []string       `json:"files"`
	DependsOn        *PackDependsOn `json:"dependsOn,omitempty"`
	OCI              string         `json:"oci,omitempty"`
	Safety           *IndexSafety   `json:"safety,omitempty"`
	EvalKinds        []string       `json:"evalKinds,omitempty"`
	FixturesDigest   string         `json:"fixturesDigest,omitempty"`
	ConnectorType    string         `json:"connectorType,omitempty"`
	Priority         string         `json:"priority,omitempty"`
	Capabilities     []string       `json:"capabilities,omitempty"`
	SignatureSources []string       `json:"signatureSources,omitempty"`
	ValidatorVariant string         `json:"validatorVariant,omitempty"`
	ValidatorImage   string         `json:"validatorImage,omitempty"`
	Profiles         []string       `json:"profiles,omitempty"`
}

type IndexSafety struct {
	Ceiling          string              `json:"ceiling"`
	DefaultTrust     string              `json:"defaultTrust"`
	RollbackStrategy string              `json:"rollbackStrategy"`
	Actions          []IndexSafetyAction `json:"actions"`
	Connectors       []string            `json:"requiredConnectors,omitempty"`
	ValidatorVariant string              `json:"requiredValidator,omitempty"`
}

type IndexSafetyAction struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Ceiling string `json:"ceiling"`
}

// BuildIndex renders the deterministic catalog index from loaded packs.
func BuildIndex(cat *Catalog, generatedAt string) (*Index, error) {
	idx := &Index{
		SchemaVersion: indexSchemaVersion,
		GeneratedAt:   generatedAt,
		CatalogName:   "catalog",
		APIVersion:    faberAPIVersion,
		Categories:    map[string]int{},
	}
	for _, c := range categories {
		idx.Categories[c] = 0
	}
	for _, lp := range cat.Packs {
		files, digest, err := packDigest(filepath.Join(cat.Root, lp.Dir))
		if err != nil {
			return nil, err
		}
		m := lp.Pack.Metadata
		e := IndexEntry{
			ID: lp.ID, Name: m.Name, Category: lp.Category, Version: m.Version,
			Title: m.Title, Description: m.Description, Tags: m.Tags, Maintainers: m.Maintainers,
			MinFaberVersion: lp.Pack.Spec.MinFaberVersion, Tier: lp.Pack.Spec.Tier,
			Path: filepath.ToSlash(lp.Dir), Digest: digest, Files: files, DependsOn: lp.Pack.Spec.DependsOn,
		}
		switch lp.Category {
		case "playbooks":
			e.OCI = fmt.Sprintf("ghcr.io/faberops/catalog/playbooks/%s:%s", m.Name, strings.SplitN(m.Version, ".", 2)[0])
			if s := lp.Pack.Spec.Safety; s != nil {
				is := &IndexSafety{Ceiling: s.Ceiling, DefaultTrust: s.DefaultTrust}
				if s.Rollback != nil {
					is.RollbackStrategy = s.Rollback.Strategy
				}
				for _, a := range s.Actions {
					is.Actions = append(is.Actions, IndexSafetyAction{Name: a.Name, Kind: a.Kind, Ceiling: a.Ceiling})
				}
				if req := rawToMap(s.Requires); req != nil {
					is.Connectors = stringList(req["connectors"])
					if v, ok := req["validator"].(map[string]any); ok {
						is.ValidatorVariant, _ = v["variant"].(string)
					}
				}
				e.Safety = is
			}
			kinds := map[string]bool{}
			for _, ev := range lp.Pack.Spec.Evals {
				kinds[ev.Kind] = true
			}
			for _, k := range requiredEvalKinds {
				if kinds[k] {
					e.EvalKinds = append(e.EvalKinds, k)
				}
			}
			e.FixturesDigest = fixturesDigest(filepath.Join(cat.Root, lp.Dir), lp.Pack.Spec.Evals)
		case "connectors":
			if c := lp.Pack.Spec.Connector; c != nil {
				e.ConnectorType, e.Priority, e.Capabilities = c.Type, c.Priority, c.Capabilities
			}
		case "signatures":
			if s := lp.Pack.Spec.Signature; s != nil {
				e.SignatureSources = s.Sources
			}
		case "validators":
			if v := lp.Pack.Spec.Validator; v != nil {
				e.ValidatorVariant, e.ValidatorImage, e.Profiles = v.Variant, v.Image, v.Profiles
			}
		}
		idx.Categories[lp.Category]++
		idx.Packs = append(idx.Packs, e)
	}
	return idx, nil
}

// packDigest hashes every file in a pack directory in path order.
func packDigest(dir string) ([]string, string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(dir, f)) // #nosec G304 -- catalog content
		if err != nil {
			return nil, "", err
		}
		fmt.Fprintf(h, "%s\x00", f)
		h.Write(raw)
		h.Write([]byte{0})
	}
	return files, "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func marshalIndex(idx *Index) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(idx); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// checkIndexBuildable proves BuildIndex succeeds for the loaded packs without
// requiring the committed index.json to match. Pack pull requests use this so
// concurrent pack additions do not conflict on index.json.
func checkIndexBuildable(cat *Catalog, rep *Report) {
	rebuilt, err := BuildIndex(cat, "1970-01-01T00:00:00Z")
	if err != nil {
		rep.add("INDEX_INVALID", "index.json", "rebuild failed: %v", err)
		return
	}
	if _, err := marshalIndex(rebuilt); err != nil {
		rep.add("INDEX_INVALID", "index.json", "encode failed: %v", err)
	}
}

// checkIndex compares the committed index.json with a rebuild, ignoring generatedAt.
func checkIndex(cat *Catalog, rep *Report) {
	raw, err := os.ReadFile(filepath.Join(cat.Root, "index.json")) // #nosec G304 -- catalog content
	if err != nil {
		rep.add("INDEX_MISSING", "index.json", "index.json is required: %v", err)
		return
	}
	var committed Index
	if err := json.Unmarshal(raw, &committed); err != nil {
		rep.add("INDEX_INVALID", "index.json", "decode failed: %v", err)
		return
	}
	rebuilt, err := BuildIndex(cat, committed.GeneratedAt)
	if err != nil {
		rep.add("INDEX_INVALID", "index.json", "rebuild failed: %v", err)
		return
	}
	want, _ := marshalIndex(rebuilt)
	if !bytes.Equal(want, raw) {
		rep.add("INDEX_DRIFT", "index.json", "index.json does not match the rebuilt index (ignoring generatedAt), run scripts/validate-catalog.sh --write-index")
	}
}

// writeIndex rewrites index.json, keeping generatedAt when nothing else changed.
func writeIndex(cat *Catalog, now time.Time) error {
	path := filepath.Join(cat.Root, "index.json")
	if raw, err := os.ReadFile(path); err == nil { // #nosec G304 -- catalog content
		var committed Index
		if json.Unmarshal(raw, &committed) == nil && committed.SchemaVersion == indexSchemaVersion {
			if same, err := BuildIndex(cat, committed.GeneratedAt); err == nil {
				if out, _ := marshalIndex(same); bytes.Equal(out, raw) {
					return nil
				}
			}
		}
	}
	idx, err := BuildIndex(cat, now.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	out, err := marshalIndex(idx)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644) // #nosec G306 -- public catalog index
}

var fixturesDigestLineRe = regexp.MustCompile(`(?m)^(\s*fixturesDigest:\s*).*$`)

// writeFixturesDigests stamps the current eval suite digest into each playbook.yaml.
func writeFixturesDigests(cat *Catalog) error {
	for _, lp := range cat.Packs {
		if lp.Category != "playbooks" {
			continue
		}
		dir := filepath.Join(cat.Root, lp.Dir)
		path := filepath.Join(dir, "playbook.yaml")
		raw, err := os.ReadFile(path) // #nosec G304 -- catalog content
		if err != nil {
			continue
		}
		digest := fixturesDigest(dir, lp.Pack.Spec.Evals)
		if !fixturesDigestLineRe.Match(raw) {
			return fmt.Errorf("%s has no spec.fixturesDigest line to update", path)
		}
		out := fixturesDigestLineRe.ReplaceAll(raw, []byte("${1}\""+digest+"\""))
		if !bytes.Equal(out, raw) {
			if err := os.WriteFile(path, out, 0o644); err != nil { // #nosec G306 -- public catalog content
				return err
			}
		}
	}
	return nil
}
