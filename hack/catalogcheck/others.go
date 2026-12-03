package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	sigsyaml "sigs.k8s.io/yaml"
)

var connectorPriorities = map[string]bool{"P0": true, "P1": true, "P2": true}

func checkConnectorPack(rep *Report, lp *LoadedPack) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	info := lp.Pack.Spec.Connector
	if info == nil {
		rep.add("CONNECTOR_INFO_MISSING", path, "connector packs must set spec.connector.type, priority and capabilities")
		return
	}
	if lp.Pack.Spec.Safety != nil || len(lp.Pack.Spec.Evals) > 0 || lp.Pack.Spec.Signature != nil || lp.Pack.Spec.Validator != nil {
		rep.add("PACK_SPEC_CATEGORY", path, "connector packs must not set safety, evals, signature or validator")
	}
	if !connectorPriorities[info.Priority] {
		rep.add("CONNECTOR_PRIORITY", path, "spec.connector.priority %q must be P0, P1 or P2", info.Priority)
	}
	if len(lp.Docs) == 0 {
		rep.add("CONNECTOR_MANIFEST_MISSING", path, "connector packs must ship at least one Connector manifest")
	}
	for _, d := range lp.Docs {
		dpath := filepath.Join(lp.Dir, d.File)
		if d.Obj["kind"] != "Connector" {
			rep.add("MANIFEST_KIND", dpath, "connector packs may only ship Connector manifests")
			continue
		}
		spec, _ := d.Obj["spec"].(map[string]any)
		if t, _ := spec["type"].(string); t != info.Type {
			rep.add("CONNECTOR_TYPE_MISMATCH", dpath, "Connector spec.type %q must equal spec.connector.type %q", t, info.Type)
		}
		caps := stringList(spec["capabilities"])
		sort.Strings(caps)
		want := append([]string(nil), info.Capabilities...)
		sort.Strings(want)
		if strings.Join(caps, ",") != strings.Join(want, ",") {
			rep.add("CONNECTOR_CAPABILITIES", dpath, "Connector spec.capabilities %v must equal spec.connector.capabilities %v", caps, want)
		}
		if containsString(caps, "write") {
			rep.add("CONNECTOR_WRITE", dpath, "catalog connectors must not grant the write capability by default")
		}
		if u, _ := spec["url"].(string); !placeholderURL(u) {
			rep.add("CONNECTOR_URL", dpath, "spec.url %q must be an in-cluster service address or an example.com placeholder", u)
		}
		if cfg, ok := spec["config"].(map[string]any); ok {
			for k := range cfg {
				// Keys ending in Key name an entry inside the spec.secretRef Secret.
				if strings.HasSuffix(k, "Key") {
					continue
				}
				lk := strings.ToLower(k)
				if strings.Contains(lk, "token") || strings.Contains(lk, "password") || strings.Contains(lk, "secret") || strings.Contains(lk, "apikey") {
					rep.add("CONNECTOR_INLINE_SECRET", dpath, "config key %q looks like a credential, use spec.secretRef", k)
				}
			}
			if info.Type == "datasource" {
				if kind, _ := cfg["kind"].(string); kind != "" && !datasourceKinds[kind] {
					rep.add("CONNECTOR_DATASOURCE_KIND", dpath, "datasource config.kind %q is not a supported datasource driver", kind)
				}
			}
		}
		if info.Type == "datasource" {
			if u, _ := spec["url"].(string); !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
				rep.add("CONNECTOR_URL", dpath, "datasource spec.url %q must use http:// or https://", u)
			}
		}
	}
}

var datasourceKinds = map[string]bool{
	"github-releases":    true,
	"github-tags":        true,
	"helm-index":         true,
	"grafana-dashboards": true,
	"talos-factory":      true,
	"dockerhub-tags":     true,
	"pypi-releases":      true,
	"npm-registry":       true,
	"terraform-registry": true,
}

// placeholderURL accepts in-cluster DNS names, example domains and the public
// API hosts of hosted vendors whose endpoints are fixed.
func placeholderURL(u string) bool {
	host := u
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	host = strings.SplitN(host, "/", 2)[0]
	host = strings.SplitN(host, ":", 2)[0]
	switch {
	case strings.HasSuffix(host, ".svc.cluster.local"), strings.HasSuffix(host, ".svc"):
		return true
	case host == "example.com", strings.HasSuffix(host, ".example.com"):
		return true
	case host == "slack.com", host == "hooks.slack.com", host == "events.pagerduty.com", host == "api.anthropic.com", host == "api.openai.com", host == "api.github.com", host == "grafana.com", host == "factory.talos.dev", strings.HasSuffix(host, ".pkg.dev"), host == "monitoring.googleapis.com", host == "logging.googleapis.com", host == "hub.docker.com", host == "registry-1.docker.io", host == "pypi.org", host == "registry.npmjs.org", host == "registry.terraform.io":
		return true
	}
	return false
}

var signatureSources = map[string]bool{
	"kubernetes": true, "prometheus": true, "loki": true, "victorialogs": true,
	"alertmanager": true, "grafana": true, "hubble": true, "tetragon": true,
}

func checkSignaturePack(rep *Report, lp *LoadedPack, dir string) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	info := lp.Pack.Spec.Signature
	if info == nil || info.File != "signature.yaml" {
		rep.add("SIGNATURE_INFO_MISSING", path, "signature packs must set spec.signature.file: signature.yaml and sources")
		return
	}
	if len(lp.Pack.Spec.Manifests) > 0 || lp.Pack.Spec.Safety != nil || len(lp.Pack.Spec.Evals) > 0 {
		rep.add("PACK_SPEC_CATEGORY", path, "signature packs carry data only, no manifests, safety or evals")
	}
	spath := filepath.Join(lp.Dir, info.File)
	raw, err := os.ReadFile(filepath.Join(dir, info.File)) // #nosec G304 -- catalog content
	if err != nil {
		rep.add("SIGNATURE_FILE_MISSING", spath, "%v", err)
		return
	}
	var sig FailureSignature
	if err := sigsyaml.UnmarshalStrict(raw, &sig); err != nil {
		rep.add("SIGNATURE_INVALID", spath, "strict decode failed: %v", err)
		return
	}
	lp.Signature = &sig
	if sig.APIVersion != packAPIVersion || sig.Kind != signatureKind || sig.Metadata.Name != lp.Name {
		rep.add("SIGNATURE_INVALID", spath, "want apiVersion %s kind %s metadata.name %s", packAPIVersion, signatureKind, lp.Name)
	}
	checkProse(rep, spath, "spec.description", sig.Spec.Description)
	srcs := append([]string(nil), sig.Spec.Sources...)
	pinfo := append([]string(nil), info.Sources...)
	sort.Strings(srcs)
	sort.Strings(pinfo)
	if strings.Join(srcs, ",") != strings.Join(pinfo, ",") || len(srcs) == 0 {
		rep.add("SIGNATURE_SOURCES", spath, "spec.sources %v must be non-empty and equal pack spec.signature.sources %v", srcs, pinfo)
	}
	for _, s := range srcs {
		if !signatureSources[s] {
			rep.add("SIGNATURE_SOURCES", spath, "source %q is not a supported signature source", s)
		}
	}
	if len(sig.Spec.LogPatterns) == 0 && len(sig.Spec.Kubernetes) == 0 && len(sig.Spec.Queries) == 0 {
		rep.add("SIGNATURE_EMPTY", spath, "a signature needs logPatterns, kubernetes matchers or queries")
	}
	var compiled []*regexp.Regexp
	for _, p := range sig.Spec.LogPatterns {
		if len(p) > 512 {
			rep.add("SIGNATURE_PATTERN", spath, "pattern exceeds 512 characters")
			continue
		}
		re, err := regexp.Compile(p)
		if err != nil {
			rep.add("SIGNATURE_PATTERN", spath, "pattern %q is not valid RE2: %v", p, err)
			continue
		}
		compiled = append(compiled, re)
	}
	if len(compiled) > 0 {
		if len(sig.Spec.Samples.Match) == 0 || len(sig.Spec.Samples.NoMatch) == 0 {
			rep.add("SIGNATURE_SAMPLES", spath, "signatures with logPatterns must ship samples.match and samples.noMatch lines")
		}
		for _, line := range sig.Spec.Samples.Match {
			if !anyMatch(compiled, line) {
				rep.add("SIGNATURE_SAMPLES", spath, "sample %q should match but no pattern matches it", line)
			}
		}
		for _, line := range sig.Spec.Samples.NoMatch {
			if anyMatch(compiled, line) {
				rep.add("SIGNATURE_SAMPLES", spath, "sample %q must not match but a pattern does", line)
			}
		}
	}
	for q := range sig.Spec.Queries {
		if !containsString([]string{"victorialogs", "loki", "promql", "hubble", "tetragon"}, q) {
			rep.add("SIGNATURE_QUERY", spath, "query key %q must be victorialogs, loki, promql, hubble or tetragon", q)
		}
	}
	for i, k := range sig.Spec.Kubernetes {
		if k.APIVersion == "" || k.Kind == "" || k.Match == "" {
			rep.add("SIGNATURE_K8S", spath, "kubernetes[%d] needs apiVersion, kind and match", i)
			continue
		}
		if strings.EqualFold(k.Kind, "Secret") {
			rep.add("SIGNATURE_K8S", spath, "kubernetes[%d] must not match Secret objects", i)
		}
		if err := compileCEL(k.Match); err != nil {
			rep.add("CEL_INVALID", spath, "kubernetes[%d].match: %v", i, err)
		}
	}
}

func anyMatch(res []*regexp.Regexp, line string) bool {
	for _, re := range res {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

var validatorVariants = map[string]string{"base": "", "security": "", "iac": "", "gitops": "", "byo": ""}

func checkValidatorPack(rep *Report, lp *LoadedPack) {
	path := filepath.Join(lp.Dir, "pack.yaml")
	info := lp.Pack.Spec.Validator
	if info == nil {
		rep.add("VALIDATOR_INFO_MISSING", path, "validator packs must set spec.validator")
		return
	}
	if lp.Pack.Spec.Safety != nil || len(lp.Pack.Spec.Evals) > 0 {
		rep.add("PACK_SPEC_CATEGORY", path, "validator packs must not set safety or evals")
	}
	if _, ok := validatorVariants[info.Variant]; !ok {
		rep.add("VALIDATOR_VARIANT", path, "spec.validator.variant %q must be base, security, iac, gitops or byo", info.Variant)
	}
	if info.Mode != "image" && info.Mode != "mirror" {
		rep.add("VALIDATOR_MODE", path, "spec.validator.mode %q must be image or mirror", info.Mode)
	}
	if !imageRefRe.MatchString(info.Image) {
		rep.add("VALIDATOR_IMAGE", path, "spec.validator.image %q is not a valid image reference", info.Image)
	}
	if info.Variant != "byo" && !strings.HasPrefix(info.Image, "ghcr.io/faberops/faber-sandbox") {
		rep.add("VALIDATOR_IMAGE", path, "FaberOps validator variants must use a ghcr.io/faberops/faber-sandbox image")
	}
	if len(info.Tools) == 0 {
		rep.add("VALIDATOR_TOOLS", path, "spec.validator.tools must list the offline tools in the image")
	}
	if info.Variant == "byo" && len(info.Languages) == 0 {
		rep.add("VALIDATOR_LANGUAGES", path, "the byo validator must list example languages")
	}
	repos := 0
	for _, d := range lp.Docs {
		dpath := filepath.Join(lp.Dir, d.File)
		if d.Obj["kind"] != "Repository" {
			rep.add("MANIFEST_KIND", dpath, "validator packs ship Repository examples only")
			continue
		}
		repos++
		spec, _ := d.Obj["spec"].(map[string]any)
		v, _ := spec["validator"].(map[string]any)
		if v == nil {
			rep.add("VALIDATOR_REPOSITORY", dpath, "Repository example must set spec.validator")
			continue
		}
		if m, _ := v["mode"].(string); m != info.Mode {
			rep.add("VALIDATOR_REPOSITORY", dpath, "spec.validator.mode %q must equal pack mode %q", m, info.Mode)
		}
		if img, _ := v["image"].(string); img != "" && img != info.Image {
			rep.add("VALIDATOR_REPOSITORY", dpath, "spec.validator.image %q must equal pack image %q", img, info.Image)
		}
		got := stringList(v["profiles"])
		sort.Strings(got)
		want := append([]string(nil), info.Profiles...)
		sort.Strings(want)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			rep.add("VALIDATOR_REPOSITORY", dpath, "spec.validator.profiles %v must equal pack profiles %v", got, want)
		}
		g, _ := spec["guardrails"].(map[string]any)
		if g["requireValidation"] == false {
			rep.add("VALIDATOR_REPOSITORY", dpath, "Repository examples must keep guardrails.requireValidation enabled")
		}
	}
	if repos == 0 {
		rep.add("VALIDATOR_REPOSITORY", path, "validator packs must ship a Repository example using the validator")
	}
}
