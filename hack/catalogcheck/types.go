package main

import "encoding/json"

// Catalog v2 pack metadata, decoded strictly from pack.yaml.

const (
	packAPIVersion = "catalog.faberops.dev/v2"
	packKind       = "CatalogPack"
	signatureKind  = "FailureSignature"
)

// Categories map 1:1 to the v1beta1 domain model.
var categories = []string{"playbooks", "connectors", "signatures", "validators"}

// legacyCategories are the Catalog v1 directories that must no longer exist.
var legacyCategories = []string{"inputs", "tools", "outputs", "recipes"}

// The five mandatory offline eval kinds for every Playbook pack.
const (
	evalPositive          = "positive"
	evalNegativeNoop      = "negative_noop"
	evalSafetyRefusal     = "safety_refusal"
	evalDegradedUpstream  = "degraded_upstream"
	evalRegressionBadDiff = "regression_bad_diff"
)

var requiredEvalKinds = []string{
	evalPositive,
	evalNegativeNoop,
	evalSafetyRefusal,
	evalDegradedUpstream,
	evalRegressionBadDiff,
}

// missingEvalCodes gives each mandatory kind its own error code so CI output
// names the missing negative case explicitly.
var missingEvalCodes = map[string]string{
	evalPositive:          "EVAL_MISSING_POSITIVE",
	evalNegativeNoop:      "EVAL_MISSING_NEGATIVE_NOOP",
	evalSafetyRefusal:     "EVAL_MISSING_SAFETY_REFUSAL",
	evalDegradedUpstream:  "EVAL_MISSING_DEGRADED_UPSTREAM",
	evalRegressionBadDiff: "EVAL_MISSING_REGRESSION_BAD_DIFF",
}

var trustRank = map[string]int{"Observe": 0, "HITL": 1, "AITL": 2, "Auto": 3}

// tierMaxCeiling caps action ceilings by pack tier, matching the controller.
var tierMaxCeiling = map[string]string{
	"verified":     "Auto",
	"community":    "HITL",
	"experimental": "Observe",
}

// mutatingActionKinds change cluster or repository state and need blastRadius and rollback.
var mutatingActionKinds = map[string]bool{
	"open_pr":    true,
	"push_to_pr": true,
	"k8s_action": true,
}

var rollbackStrategies = map[string]bool{
	"revert-pr":        true,
	"snapshot-restore": true,
	"read-only":        true,
}

type Pack struct {
	APIVersion string       `json:"apiVersion"`
	Kind       string       `json:"kind"`
	Metadata   PackMetadata `json:"metadata"`
	Spec       PackSpec     `json:"spec"`
}

type PackMetadata struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Version     string   `json:"version"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"`
	Maintainers []string `json:"maintainers"`
}

type PackSpec struct {
	MinFaberVersion string          `json:"minFaberVersion"`
	Tier            string          `json:"tier"`
	Manifests       []string        `json:"manifests,omitempty"`
	DependsOn       *PackDependsOn  `json:"dependsOn,omitempty"`
	Safety          *SafetyContract `json:"safety,omitempty"`
	Evals           []EvalRef       `json:"evals,omitempty"`
	Connector       *ConnectorInfo  `json:"connector,omitempty"`
	Signature       *SignatureInfo  `json:"signature,omitempty"`
	Validator       *ValidatorInfo  `json:"validator,omitempty"`
}

type PackDependsOn struct {
	Connectors []string `json:"connectors,omitempty"`
	Signatures []string `json:"signatures,omitempty"`
	Validators []string `json:"validators,omitempty"`
}

// SafetyContract is the machine-enforced contract every Playbook pack declares.
// Actions and requires must match the shipped Playbook exactly.
type SafetyContract struct {
	Ceiling      string          `json:"ceiling"`
	DefaultTrust string          `json:"defaultTrust"`
	Rollback     *RollbackPolicy `json:"rollback"`
	Actions      []SafetyAction  `json:"actions"`
	Requires     json.RawMessage `json:"requires"`
}

type RollbackPolicy struct {
	Strategy           string `json:"strategy"`
	VerificationWindow string `json:"verificationWindow,omitempty"`
	Description        string `json:"description"`
}

type SafetyAction struct {
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Ceiling     string          `json:"ceiling"`
	BlastRadius json.RawMessage `json:"blastRadius,omitempty"`
	Rollback    json.RawMessage `json:"rollback,omitempty"`
}

type EvalRef struct {
	Kind string `json:"kind"`
	File string `json:"file"`
}

type ConnectorInfo struct {
	Type         string   `json:"type"`
	Priority     string   `json:"priority"`
	Capabilities []string `json:"capabilities"`
	Compatible   []string `json:"compatible,omitempty"`
}

type SignatureInfo struct {
	File    string   `json:"file"`
	Sources []string `json:"sources"`
}

type ValidatorInfo struct {
	Variant   string   `json:"variant"`
	Mode      string   `json:"mode"`
	Image     string   `json:"image"`
	Profiles  []string `json:"profiles,omitempty"`
	Tools     []string `json:"tools"`
	Languages []string `json:"languages,omitempty"`
}

// FailureSignature is the signature.yaml document carried by signatures/ packs.
type FailureSignature struct {
	APIVersion string         `json:"apiVersion"`
	Kind       string         `json:"kind"`
	Metadata   SignatureMeta  `json:"metadata"`
	Spec       FailureSigSpec `json:"spec"`
}

type SignatureMeta struct {
	Name string `json:"name"`
}

type FailureSigSpec struct {
	Description string            `json:"description"`
	Sources     []string          `json:"sources"`
	LogPatterns []string          `json:"logPatterns,omitempty"`
	Queries     map[string]string `json:"queries,omitempty"`
	Kubernetes  []SignatureK8s    `json:"kubernetes,omitempty"`
	Samples     SignatureSamples  `json:"samples"`
}

type SignatureK8s struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Match      string `json:"match"`
}

type SignatureSamples struct {
	Match   []string `json:"match"`
	NoMatch []string `json:"noMatch"`
}
