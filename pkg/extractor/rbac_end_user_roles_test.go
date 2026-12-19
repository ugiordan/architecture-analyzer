package extractor

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestResourceNameRestrictedKustomizeRoleDoesNotCoverCRD(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  resourceNames: [bootstrap]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- widget-viewer.yaml
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	missing := 0
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACMissingEndUserRole &&
			annotation.Resource == "widgets" &&
			strings.Contains(annotation.Description, "config/default") {
			missing++
		}
	}
	if missing != 1 {
		t.Errorf("missing-role findings for name-restricted viewer = %d, want 1: %#v", missing, annotations)
	}
}

func TestKustomizeAddedEndUserLabelCountsRole(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/widget-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-access
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get, list, watch]
`)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- widget-role.yaml
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
labels:
- pairs:
    rbac.authorization.k8s.io/aggregate-to-view: "true"
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACMissingEndUserRole && annotation.Resource == "widgets" {
			t.Errorf("rendered aggregate-to-view role should cover widgets: %#v", annotation)
		}
	}
}

func TestTemplateOnlyEndUserRoleLabelDoesNotCountAsCoverage(t *testing.T) {
	tests := []struct {
		name             string
		conditionalLabel bool
		wantMissing      bool
	}{
		{name: "conditional label", conditionalLabel: true, wantMissing: true},
		{name: "unconditional label", wantMissing: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeNamespacedWidgetCRD(t, root)
			writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
`)
			role := `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-access
`
			if test.conditionalLabel {
				role += `{{ if false }}
  labels:
    rbac.authorization.k8s.io/aggregate-to-view: "true"
{{ end }}
`
			} else {
				role += `  labels:
    rbac.authorization.k8s.io/aggregate-to-view: "true"
`
			}
			role += `rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`
			writeAuditFile(t, root, "bundle/widget-access.yaml.tmpl", role)

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundMissing := false
			for _, annotation := range annotations {
				if annotation.Type == securityAnnotationRBACMissingEndUserRole &&
					annotation.Resource == "widgets" &&
					strings.Contains(annotation.Description, "config/default") {
					foundMissing = true
				}
			}
			if foundMissing != test.wantMissing {
				t.Errorf("missing-role finding = %t, want %t: %#v", foundMissing, test.wantMissing, annotations)
			}
		})
	}
}

func TestRenderedEndUserRoleWithBindOnlyDoesNotCoverCRD(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [bind]
`)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- widget-viewer.yaml
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundMissing := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACMissingEndUserRole &&
			annotation.Resource == "widgets" &&
			strings.Contains(annotation.Description, "config/default") {
			foundMissing = true
		}
	}
	if !foundMissing {
		t.Errorf("rendered bind-only Role should not cover widgets: %#v", annotations)
	}
}

func TestRenderedCRDIdentityChangeRetainsEndUserRoleCoverageCheck(t *testing.T) {
	tests := []struct {
		name        string
		role        string
		wantMissing bool
	}{
		{name: "missing rendered grant", wantMissing: true},
		{
			name: "rendered identity grant",
			role: `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [renamed.example.com]
  resources: [renamedwidgets]
  verbs: [get]
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeNamespacedWidgetCRD(t, root)
			kustomization := `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
`
			if test.role != "" {
				kustomization += "- ../rbac\n"
				writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- widget-viewer.yaml
`)
				writeAuditFile(t, root, "config/rbac/widget-viewer.yaml", test.role)
			}
			kustomization += `patches:
- path: crd-identity-patch.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: widgets.widgets.example.com
`
			writeAuditFile(t, root, "config/default/crd-identity-patch.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: renamed.example.com
  names:
    plural: renamedwidgets
`)
			writeAuditFile(t, root, "config/default/kustomization.yaml", kustomization)

			result, err := buildOverlayLocalOnly(root, filepath.Join(root, "config/default"))
			if err != nil {
				t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
			}
			renderedIdentityFound := false
			for _, document := range result.Resources {
				if document["kind"] != "CustomResourceDefinition" {
					continue
				}
				spec, _ := document["spec"].(map[string]interface{})
				names, _ := spec["names"].(map[string]interface{})
				renderedIdentityFound = spec["group"] == "renamed.example.com" &&
					names["plural"] == "renamedwidgets"
			}
			if !renderedIdentityFound {
				t.Fatalf("rendered CRD identity was not patched: %#v", result.Resources)
			}

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundMissing := false
			var missingDescription string
			for _, annotation := range annotations {
				if annotation.Type == securityAnnotationRBACMissingEndUserRole &&
					annotation.Resource == "widgets" &&
					strings.Contains(annotation.Description, "config/default") {
					foundMissing = true
					missingDescription = annotation.Description
				}
			}
			if foundMissing != test.wantMissing {
				t.Errorf("missing-role finding = %t, want %t: %#v", foundMissing, test.wantMissing, annotations)
			}
			if test.wantMissing &&
				!strings.Contains(missingDescription, "Rendered API identities: config/default=renamedwidgets.renamed.example.com") {
				t.Errorf("missing-role finding does not show rendered CRD identity: %s", missingDescription)
			}
		})
	}
}

func TestEndUserRoleCoverageIsEvaluatedPerInstallRoot(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- widget-viewer.yaml
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)
	writeAuditFile(t, root, "config/rhoai/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
	writeAuditFile(t, root, "config/rhoai/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../../crd
- ../rbac
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	missingRoots := 0
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACMissingEndUserRole && annotation.Resource == "widgets" {
			missingRoots++
			if !strings.Contains(annotation.Description, "config/rhoai/default") ||
				strings.Contains(annotation.Description, "config/default") {
				t.Errorf("missing-root finding = %#v", annotation)
			}
		}
	}
	if missingRoots != 1 {
		t.Errorf("missing-root findings = %d, want 1: %#v", missingRoots, annotations)
	}
}

func TestBundleRoleCoverageIsScopedToInstallRoot(t *testing.T) {
	tests := []struct {
		name            string
		bundleRolePath  string
		expectedMissing string
		expectedCovered string
	}{
		{
			name:            "ODH bundle",
			bundleRolePath:  "odh-bundle/manifests/widget-viewer.yaml",
			expectedMissing: "config/rhoai/default",
			expectedCovered: "config/default",
		},
		{
			name:            "RHOAI bundle",
			bundleRolePath:  "rhoai-bundle/manifests/widget-viewer.yaml",
			expectedMissing: "config/default",
			expectedCovered: "config/rhoai/default",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeNamespacedWidgetCRD(t, root)
			writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
`)
			writeAuditFile(t, root, "config/rhoai/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../../crd
`)
			writeAuditFile(t, root, test.bundleRolePath, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundMissing := false
			foundIncorrectScope := false
			for _, annotation := range annotations {
				if annotation.Type != securityAnnotationRBACMissingEndUserRole ||
					annotation.Resource != "widgets" {
					continue
				}
				if strings.Contains(annotation.Description, test.expectedMissing) {
					foundMissing = true
				}
				if strings.Contains(annotation.Description, test.expectedCovered) {
					foundIncorrectScope = true
				}
			}
			if !foundMissing || foundIncorrectScope {
				t.Errorf("bundle coverage missing-root=%t covered-root-reported-missing=%t: %#v",
					foundMissing, foundIncorrectScope, annotations)
			}
		})
	}
}

func TestGenericBundleRoleScopeIsReportedIncompleteAcrossInstallRoots(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
`)
	writeAuditFile(t, root, "config/rhoai/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../../crd
`)
	writeAuditFile(t, root, "bundle/manifests/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundMissing := false
	foundMissingBothRoots := false
	foundIncomplete := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACMissingEndUserRole:
			foundMissing = annotation.Resource == "widgets"
			foundMissingBothRoots = annotation.Resource == "widgets" &&
				strings.Contains(annotation.Description, "config/default") &&
				strings.Contains(annotation.Description, "config/rhoai/default")
		case securityAnnotationRBACCRDAuditIncomplete:
			foundIncomplete = annotation.Source == "bundle/manifests/widget-viewer.yaml" &&
				strings.Contains(annotation.Description, "generic bundle artifact could not be associated")
		}
	}
	if !foundMissing || !foundMissingBothRoots || !foundIncomplete {
		t.Errorf("ambiguous bundle scope missing-role=%t missing-both-roots=%t incomplete=%t: %#v",
			foundMissing, foundMissingBothRoots, foundIncomplete, annotations)
	}
}

func TestRenderedCRDScopeControlsEndUserRoleCoverage(t *testing.T) {
	tests := []struct {
		name                string
		sourceScope         string
		defaultScope        string
		rhoaiScope          string
		expectedMissingRoot string
		unexpectedRoot      string
	}{
		{
			name:                "cluster CRD becomes namespaced in ODH root",
			sourceScope:         "Cluster",
			defaultScope:        "Namespaced",
			rhoaiScope:          "Cluster",
			expectedMissingRoot: endUserRBACInstallRootODH,
			unexpectedRoot:      endUserRBACInstallRootRHOAI,
		},
		{
			name:                "namespaced CRD becomes cluster-scoped in ODH root",
			sourceScope:         "Namespaced",
			defaultScope:        "Cluster",
			rhoaiScope:          "Namespaced",
			expectedMissingRoot: endUserRBACInstallRootRHOAI,
			unexpectedRoot:      endUserRBACInstallRootODH,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeWidgetCRDWithScope(t, root, test.sourceScope)
			writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
			writeAuditFile(t, root, "config/rhoai/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
			writeEndUserRoleInstallRoot(t, root, endUserRBACInstallRootODH, "../crd", "../rbac", test.defaultScope)
			writeEndUserRoleInstallRoot(t, root, endUserRBACInstallRootRHOAI, "../../crd", "../rbac", test.rhoaiScope)

			annotations := evalRepositoryRBACCRDConsistency(root)
			missingCount := 0
			foundExpectedRoot := false
			foundUnexpectedRoot := false
			for _, annotation := range annotations {
				if annotation.Type != securityAnnotationRBACMissingEndUserRole ||
					annotation.Resource != "widgets" {
					continue
				}
				missingCount++
				foundExpectedRoot = strings.Contains(annotation.Description, test.expectedMissingRoot)
				foundUnexpectedRoot = strings.Contains(annotation.Description, test.unexpectedRoot)
			}
			if missingCount != 1 || !foundExpectedRoot || foundUnexpectedRoot {
				t.Errorf("rendered-scope findings count=%d expected-root=%t unexpected-root=%t: %#v",
					missingCount, foundExpectedRoot, foundUnexpectedRoot, annotations)
			}
		})
	}
}

func TestRuntimeTemplateScopeIsIncompleteAcrossInstallRoots(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
	writeAuditFile(t, root, "config/rhoai/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
	writeEndUserRoleInstallRoot(t, root, endUserRBACInstallRootODH, "../crd", "../rbac", "")
	writeEndUserRoleInstallRoot(t, root, endUserRBACInstallRootRHOAI, "../../crd", "../rbac", "")
	writeAuditFile(t, root, "internal/controller/widgets/actions.go", `package widgets

import "embed"

//go:embed resources
var resourcesFS embed.FS

const widgetViewerRolePath = "resources/widget-viewer.tmpl.yaml"

type TemplateInfo struct {
	FS   embed.FS
	Path string
}

func roleTemplates(product string) []TemplateInfo {
	if product == "rhoai" {
		return []TemplateInfo{{FS: resourcesFS, Path: widgetViewerRolePath}}
	}
	return nil
}
`)
	writeAuditFile(t, root, "internal/controller/widgets/resources/widget-viewer.tmpl.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundMissingBothRoots := false
	foundIncompleteRuntimeScope := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACMissingEndUserRole:
			foundMissingBothRoots = annotation.Resource == "widgets" &&
				strings.Contains(annotation.Description, endUserRBACInstallRootODH) &&
				strings.Contains(annotation.Description, endUserRBACInstallRootRHOAI)
		case securityAnnotationRBACCRDAuditIncomplete:
			foundIncompleteRuntimeScope = annotation.Source == "internal/controller/widgets/resources/widget-viewer.tmpl.yaml" &&
				strings.Contains(annotation.Description, "runtime RBAC template could not be associated")
		}
	}
	if !foundMissingBothRoots || !foundIncompleteRuntimeScope {
		t.Errorf("runtime template scope missing-both-roots=%t incomplete=%t: %#v",
			foundMissingBothRoots, foundIncompleteRuntimeScope, annotations)
	}
}

func TestConditionalRuntimeTemplateDoesNotCoverCRD(t *testing.T) {
	tests := []struct {
		name           string
		conditional    bool
		wantMissing    bool
		wantIncomplete bool
	}{
		{
			name:           "conditional document",
			conditional:    true,
			wantMissing:    true,
			wantIncomplete: true,
		},
		{
			name: "unconditional document",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeNamespacedWidgetCRD(t, root)
			writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
			writeEndUserRoleInstallRoot(t, root, endUserRBACInstallRootODH, "../crd", "../rbac", "")
			writeAuditFile(t, root, "internal/controller/widgets/actions.go", `package widgets

import "embed"

//go:embed resources
var resourcesFS embed.FS

const widgetViewerRolePath = "resources/widget-viewer.tmpl.yaml"

type TemplateInfo struct {
	FS   embed.FS
	Path string
}

func roleTemplates() []TemplateInfo {
	return []TemplateInfo{{FS: resourcesFS, Path: widgetViewerRolePath}}
}
`)
			role := `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`
			if test.conditional {
				role = "{{ if false }}\n" + role + "{{ end }}\n"
			}
			writeAuditFile(t, root, "internal/controller/widgets/resources/widget-viewer.tmpl.yaml", role)

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundMissing := false
			foundIncomplete := false
			for _, annotation := range annotations {
				switch annotation.Type {
				case securityAnnotationRBACMissingEndUserRole:
					foundMissing = annotation.Resource == "widgets" &&
						strings.Contains(annotation.Description, endUserRBACInstallRootODH)
				case securityAnnotationRBACCRDAuditIncomplete:
					foundIncomplete = annotation.Source == "internal/controller/widgets/resources/widget-viewer.tmpl.yaml" &&
						strings.Contains(annotation.Description, "conditional template branch")
				}
			}
			if foundMissing != test.wantMissing || foundIncomplete != test.wantIncomplete {
				t.Errorf("conditional template coverage missing=%t incomplete=%t, want %t/%t: %#v",
					foundMissing, foundIncomplete, test.wantMissing, test.wantIncomplete, annotations)
			}
		})
	}
}

func TestConditionalBundleRoleRuleDoesNotCoverCRD(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
`)
	writeAuditFile(t, root, "odh-bundle/manifests/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [""]
  resources: [pods]
  verbs: [get]
{{ if false }}
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
{{ end }}
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundMissing := false
	foundConditional := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACMissingEndUserRole:
			foundMissing = annotation.Resource == "widgets" &&
				strings.Contains(annotation.Description, "config/default")
		case securityAnnotationRBACCRDAuditIncomplete:
			foundConditional = annotation.Source == "odh-bundle/manifests/widget-viewer.yaml" &&
				strings.Contains(annotation.Description, "conditional branch")
		}
	}
	if !foundMissing || !foundConditional {
		t.Errorf("conditional bundle rule missing=%t incomplete=%t: %#v",
			foundMissing, foundConditional, annotations)
	}
}

func TestFailedInstallRootDoesNotSuppressSuccessfulRootFinding(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)
	writeAuditFile(t, root, "config/rhoai/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- https://example.invalid/remote.yaml
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundMissingDefault := false
	foundIncompleteRhoai := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACMissingEndUserRole:
			foundMissingDefault = annotation.Resource == "widgets" &&
				strings.Contains(annotation.Description, "config/default")
		case securityAnnotationRBACCRDAuditIncomplete:
			foundIncompleteRhoai = annotation.Source == "config/rhoai/default/kustomization.yaml"
		}
	}
	if !foundMissingDefault || !foundIncompleteRhoai {
		t.Errorf("install-root findings missing-default=%t incomplete-rhoai=%t: %#v",
			foundMissingDefault, foundIncompleteRhoai, annotations)
	}
}

func TestIncompleteRBACSourceSuppressesMissingEndUserRoleFinding(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
`)
	writeAuditFile(t, root, "config/rbac/unparsed-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules: [unclosed
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundIncompleteRBAC := false
	foundMissingRole := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			foundIncompleteRBAC = annotation.Source == "config/rbac/unparsed-role.yaml"
		case securityAnnotationRBACMissingEndUserRole:
			foundMissingRole = annotation.Resource == "widgets"
		}
	}
	if !foundIncompleteRBAC || foundMissingRole {
		t.Errorf("incomplete RBAC source incomplete=%t missing-role=%t: %#v",
			foundIncompleteRBAC, foundMissingRole, annotations)
	}
}

func TestNamespacedCRDWithoutInstallRootReportsIncompleteCoverage(t *testing.T) {
	root := t.TempDir()
	writeNamespacedWidgetCRD(t, root)
	annotations := evalRepositoryRBACCRDConsistency(root)
	missing := 0
	incomplete := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACMissingEndUserRole:
			missing++
		case securityAnnotationRBACCRDAuditIncomplete:
			if strings.Contains(annotation.Description, "no supported customer Kustomize install root") {
				incomplete++
			}
		}
	}
	if missing != 0 || incomplete != 1 {
		t.Errorf("no-root findings: missing=%d incomplete=%d, want missing=0 incomplete=1: %#v",
			missing, incomplete, annotations)
	}
}

func TestEndUserRoleClassifier(t *testing.T) {
	if isEndUserFacingRole("data-science-admingroup-role", nil) {
		t.Error("operator admin-group Role should not count as tenant-facing access")
	}
	if !isEndUserFacingRole("auth-viewer-role", nil) {
		t.Error("viewer Role should count as end-user-facing")
	}
}

func TestEndUserRoleClassifierUsesUnconditionalMergedMetadata(t *testing.T) {
	tests := []struct {
		name string
		data string
		want bool
	}{
		{
			name: "static merged label",
			data: `defaults: &defaults
  labels:
    rbac.authorization.k8s.io/aggregate-to-view: "true"
kind: ClusterRole
metadata:
  name: controller
  <<: *defaults
`,
			want: true,
		},
		{
			name: "conditional metadata alias",
			data: `defaults: &defaults
  name: widget-viewer-role
kind: ClusterRole
{{ if false }}
metadata: *defaults
{{ end }}
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content, markers := stripGoTemplateDirectivesForRBACAudit(test.data)
			var document yaml.Node
			if err := yaml.Unmarshal([]byte(content), &document); err != nil {
				t.Fatalf("cannot parse role YAML: %v", err)
			}
			if len(document.Content) != 1 {
				t.Fatalf("parsed document = %#v, want one mapping", document.Content)
			}
			root := document.Content[0]
			traversal := &yamlAuditTraversal{
				active:               make(map[*yaml.Node]bool),
				templateMarkers:      markers,
				templateBranchRanges: goTemplateBranchRanges(test.data),
				documentLineRange:    yamlNodeLineRange(root),
			}
			metadata := yamlNodeValue(root, "metadata", traversal)
			name := yamlNodeString(yamlNodeValue(metadata, "name", traversal))
			if got := isEndUserFacingRole(name, metadata, traversal); got != test.want {
				t.Errorf("isEndUserFacingRole() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestStatusOnlyRoleDoesNotGrantParentCRD(t *testing.T) {
	crd := auditedCRD{Group: "services.platform.opendatahub.io", Plural: "auths"}
	statusOnly := auditedRBACRule{
		APIGroups: []string{crd.Group},
		Resources: []string{"auths/status"},
	}
	if ruleGrantsCRD(statusOnly, crd) {
		t.Error("status-only permission must not count as access to the parent CRD")
	}
	parent := auditedRBACRule{
		APIGroups: []string{crd.Group},
		Resources: []string{"auths"},
		Verbs:     []string{"get"},
	}
	if !ruleGrantsCRD(parent, crd) {
		t.Error("parent resource permission should grant access to the CRD")
	}
	nameRestricted := auditedRBACRule{
		APIGroups:     []string{crd.Group},
		Resources:     []string{crd.Plural},
		ResourceNames: []string{"bootstrap"},
	}
	if ruleGrantsCRD(nameRestricted, crd) {
		t.Error("name-restricted access must not count as coverage for every CRD object")
	}
}

func TestRuleGrantsCRDRequiresStaticResourceAccess(t *testing.T) {
	crd := auditedCRD{Group: "widgets.example.com", Plural: "widgets"}
	tests := []struct {
		name string
		rule auditedRBACRule
		want bool
	}{
		{
			name: "static viewer",
			rule: auditedRBACRule{
				APIGroups: []string{crd.Group},
				Resources: []string{crd.Plural},
				Verbs:     []string{"get"},
			},
			want: true,
		},
		{
			name: "wildcard verb",
			rule: auditedRBACRule{
				APIGroups: []string{crd.Group},
				Resources: []string{crd.Plural},
				Verbs:     []string{"*"},
			},
			want: true,
		},
		{
			name: "bind only",
			rule: auditedRBACRule{
				APIGroups: []string{crd.Group},
				Resources: []string{crd.Plural},
				Verbs:     []string{"bind"},
			},
		},
		{
			name: "escalate only",
			rule: auditedRBACRule{
				APIGroups: []string{crd.Group},
				Resources: []string{crd.Plural},
				Verbs:     []string{"escalate"},
			},
		},
		{
			name: "noncanonical verb casing",
			rule: auditedRBACRule{
				APIGroups: []string{crd.Group},
				Resources: []string{crd.Plural},
				Verbs:     []string{"GET"},
			},
		},
		{
			name: "conditional branch",
			rule: auditedRBACRule{
				APIGroups:      []string{crd.Group},
				Resources:      []string{crd.Plural},
				Verbs:          []string{"get"},
				TemplateBranch: true,
			},
		},
		{
			name: "dynamic API group",
			rule: auditedRBACRule{
				APIGroups:        []string{crd.Group},
				DynamicAPIGroups: []bool{true},
				Resources:        []string{crd.Plural},
				Verbs:            []string{"get"},
			},
		},
		{
			name: "dynamic resource",
			rule: auditedRBACRule{
				APIGroups:        []string{crd.Group},
				Resources:        []string{crd.Plural},
				DynamicResources: []bool{true},
				Verbs:            []string{"get"},
			},
		},
		{
			name: "dynamic verb",
			rule: auditedRBACRule{
				APIGroups:    []string{crd.Group},
				Resources:    []string{crd.Plural},
				Verbs:        []string{"get"},
				DynamicVerbs: []bool{true},
			},
		},
		{
			name: "static grant with unrelated dynamic values",
			rule: auditedRBACRule{
				APIGroups:        []string{crd.Group, "{{ .APIGroup }}"},
				DynamicAPIGroups: []bool{false, true},
				Resources:        []string{crd.Plural, "{{ .Resource }}"},
				DynamicResources: []bool{false, true},
				Verbs:            []string{"get", "{{ .Verb }}"},
				DynamicVerbs:     []bool{false, true},
			},
			want: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ruleGrantsCRD(test.rule, crd); got != test.want {
				t.Errorf("ruleGrantsCRD() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestParseAuditedRBACRulesPreservesConditionalVerbProvenance(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "widget-viewer.yaml")
	writeAuditFile(t, root, "widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs:
  {{ if .UseGet }}
  - get
  {{ else }}
  - list
  {{ end }}
`)
	docs, _, complete, markers, branches := parseRBACAuditYAML(path)
	if !complete || len(docs) != 1 {
		t.Fatalf("YAML parse complete=%t documents=%d", complete, len(docs))
	}
	traversal := &yamlAuditTraversal{
		templateMarkers:      markers,
		templateBranchRanges: branches,
	}
	rules := parseAuditedRBACRules(docs[0], traversal)
	if len(rules) != 1 || len(rules[0].Verbs) != 2 ||
		len(rules[0].DynamicVerbs) != 2 ||
		!rules[0].DynamicVerbs[0] || !rules[0].DynamicVerbs[1] {
		t.Fatalf("parsed verb provenance = %#v", rules)
	}
	if ruleGrantsCRD(rules[0], auditedCRD{Group: "widgets.example.com", Plural: "widgets"}) {
		t.Fatal("conditional verbs must not count as verified CRD access")
	}
}

func TestParseAuditedRBACRulesPreservesResourceNames(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "role.yaml")
	writeAuditFile(t, root, "role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  resourceNames: [bootstrap]
  verbs: [get]
`)
	docs, _, complete, _, _ := parseRBACAuditYAML(path)
	if !complete || len(docs) != 1 {
		t.Fatalf("YAML parse complete=%t documents=%d", complete, len(docs))
	}
	rules := parseAuditedRBACRules(docs[0])
	if len(rules) != 1 || len(rules[0].ResourceNames) != 1 || rules[0].ResourceNames[0] != "bootstrap" {
		t.Fatalf("parsed resourceNames = %#v", rules)
	}
}

func writeNamespacedWidgetCRD(t *testing.T, root string) {
	writeWidgetCRDWithScope(t, root, "Namespaced")
}

func writeWidgetCRDWithScope(t *testing.T, root, scope string) {
	t.Helper()
	writeAuditFile(t, root, "config/crd/bases/widgets.example.com_widgets.yaml", fmt.Sprintf(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: %s
  names:
    plural: widgets
    kind: Widget
  versions: []
`, scope))
	writeAuditFile(t, root, "config/crd/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- bases/widgets.example.com_widgets.yaml
`)
}

func writeEndUserRoleInstallRoot(
	t *testing.T, root, installRoot, crdReference, rbacReference, scope string,
) {
	t.Helper()
	kustomization := fmt.Sprintf(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- %s
- %s
`, crdReference, rbacReference)
	if scope != "" {
		kustomization += "\npatches:\n- path: scope-patch.yaml\n"
		writeAuditFile(t, root, filepath.Join(installRoot, "scope-patch.yaml"), fmt.Sprintf(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  scope: %s
`, scope))
	}
	writeAuditFile(t, root, filepath.Join(installRoot, "kustomization.yaml"), kustomization)
}
