package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	apiextensionsinternal "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	structuralschema "k8s.io/apiextensions-apiserver/pkg/apiserver/schema"
	celvalidator "k8s.io/apiextensions-apiserver/pkg/apiserver/schema/cel"
	schemadefaulting "k8s.io/apiextensions-apiserver/pkg/apiserver/schema/defaulting"
	schemapruning "k8s.io/apiextensions-apiserver/pkg/apiserver/schema/pruning"
	apiservervalidation "k8s.io/apiextensions-apiserver/pkg/apiserver/validation"
	"k8s.io/apimachinery/pkg/runtime"
	celconfig "k8s.io/apiserver/pkg/apis/cel"
	sigsyaml "sigs.k8s.io/yaml"
)

// faberAPIVersion is the only Faber API version accepted in Catalog v2 manifests.
const faberAPIVersion = "faberops.dev/v1beta1"

// expectedKinds lists the seven faberops.dev/v1beta1 kinds locked by ADR 0001.
var expectedKinds = []string{
	"Automation",
	"AutomationRun",
	"Connector",
	"Playbook",
	"Repository",
	"TargetCluster",
	"TrustPolicy",
}

type crdValidator struct {
	schemaValidator apiservervalidation.SchemaValidator
	structural      *structuralschema.Structural
	cel             *celvalidator.Validator
}

// crdSet validates unstructured objects against the real OpenAPI and CEL rules of
// the faberops.dev/v1beta1 CustomResourceDefinitions.
type crdSet struct {
	byKind map[string]*crdValidator
}

func loadCRDs(dir string) (*crdSet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read CRD dir %s: %w", dir, err)
	}
	set := &crdSet{byKind: map[string]*crdValidator{}}
	for _, entry := range entries {
		if entry.IsDir() || !isYAML(entry.Name()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		raw, err := os.ReadFile(path) // #nosec G304 -- CRD directory chosen by the operator
		if err != nil {
			return nil, err
		}
		var v1CRD apiextensionsv1.CustomResourceDefinition
		if err := sigsyaml.Unmarshal(raw, &v1CRD); err != nil {
			return nil, fmt.Errorf("decode CRD %s: %w", path, err)
		}
		if v1CRD.Spec.Group != "faberops.dev" {
			return nil, fmt.Errorf("CRD %s has group %q, want faberops.dev", path, v1CRD.Spec.Group)
		}
		apiextensionsv1.SetObjectDefaults_CustomResourceDefinition(&v1CRD)
		var internal apiextensionsinternal.CustomResourceDefinition
		if err := apiextensionsv1.Convert_v1_CustomResourceDefinition_To_apiextensions_CustomResourceDefinition(&v1CRD, &internal, nil); err != nil {
			return nil, fmt.Errorf("convert CRD %s: %w", path, err)
		}
		var props *apiextensionsinternal.JSONSchemaProps
		for i := range internal.Spec.Versions {
			v := internal.Spec.Versions[i]
			if v.Name == "v1beta1" && v.Schema != nil {
				props = v.Schema.OpenAPIV3Schema
			}
		}
		// Single-version CRDs are converted with the schema in Spec.Validation.
		if props == nil && internal.Spec.Validation != nil {
			props = internal.Spec.Validation.OpenAPIV3Schema
		}
		if props == nil {
			return nil, fmt.Errorf("CRD %s has no v1beta1 OpenAPI schema", path)
		}
		sv, _, err := apiservervalidation.NewSchemaValidator(props)
		if err != nil {
			return nil, fmt.Errorf("build schema validator for %s: %w", path, err)
		}
		structural, err := structuralschema.NewStructural(props)
		if err != nil {
			return nil, fmt.Errorf("build structural schema for %s: %w", path, err)
		}
		set.byKind[v1CRD.Spec.Names.Kind] = &crdValidator{
			schemaValidator: sv,
			structural:      structural,
			cel:             celvalidator.NewValidator(structural, true, celconfig.PerCallLimit),
		}
	}
	var got []string
	for k := range set.byKind {
		got = append(got, k)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(expectedKinds, ",") {
		return nil, fmt.Errorf("CRD dir %s must hold exactly the 7 v1beta1 kinds %v, got %v", dir, expectedKinds, got)
	}
	return set, nil
}

// validate returns every schema, pruning and CEL violation for obj.
func (s *crdSet) validate(ctx context.Context, obj map[string]any) []string {
	apiVersion, _ := obj["apiVersion"].(string)
	kind, _ := obj["kind"].(string)
	if apiVersion != faberAPIVersion {
		return []string{fmt.Sprintf("apiVersion %q is not %s", apiVersion, faberAPIVersion)}
	}
	v, ok := s.byKind[kind]
	if !ok {
		return []string{fmt.Sprintf("kind %q is not one of the 7 v1beta1 kinds %v", kind, expectedKinds)}
	}
	var errs []string
	if _, hasStatus := obj["status"]; hasStatus {
		errs = append(errs, "catalog manifests must not carry a status block")
	}
	pruned := runtime.DeepCopyJSON(obj)
	for _, path := range schemapruning.PruneWithOptions(pruned, v.structural, true, structuralschema.UnknownFieldPathOptions{TrackUnknownFieldPaths: true}) {
		errs = append(errs, "unknown field "+path)
	}
	defaulted := runtime.DeepCopyJSON(obj)
	schemadefaulting.Default(defaulted, v.structural)
	for _, ferr := range apiservervalidation.ValidateCustomResource(nil, defaulted, v.schemaValidator) {
		errs = append(errs, ferr.Error())
	}
	celErrs, _ := v.cel.Validate(ctx, nil, v.structural, defaulted, nil, celconfig.RuntimeCELCostBudget)
	for _, ferr := range celErrs {
		errs = append(errs, ferr.Error())
	}
	return errs
}

func isYAML(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}
