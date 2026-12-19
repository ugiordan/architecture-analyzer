package extractor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEvalRepositoryRBACCRDConsistency(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/services/v1alpha1/groupversion_info.go", `// +groupName=services.platform.opendatahub.io
package v1alpha1
`)
	writeAuditFile(t, root, "api/services/v1alpha1/auth_types.go", `package v1alpha1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=auths,scope=Namespaced
type Auth struct{}
`)
	writeAuditFile(t, root, "config/crd/bases/services.platform.opendatahub.io_auths.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: auths.services.platform.opendatahub.io
spec:
  group: services.platform.opendatahub.io
  scope: Namespaced
  names:
    plural: auths
    kind: Auth
  versions:
  - name: v1alpha1
    served: true
    storage: true
    subresources:
      status: {}
  - name: v1beta1
    served: false
    storage: false
    subresources:
      scale: {}
`)
	writeAuditFile(t, root, "config/crd/bases/infrastructure.opendatahub.io_hardwareprofiles.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: hardwareprofiles.infrastructure.opendatahub.io
spec:
  group: infrastructure.opendatahub.io
  scope: Namespaced
  names:
    plural: hardwareprofiles
    kind: HardwareProfile
  versions: []
`)
	writeAuditFile(t, root, "config/crd/Kustomization", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- bases/services.platform.opendatahub.io_auths.yaml
- bases/infrastructure.opendatahub.io_hardwareprofiles.yaml
`)
	writeAuditFile(t, root, "api/dashboard/v1/groupversion_info.go", `// +groupName=dashboard.opendatahub.io
package v1
`)
	writeAuditFile(t, root, "api/dashboard/v1/dashboard_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=odhapplications,scope=Cluster
type OdhApplication struct{}

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=odhdocuments,scope=Cluster
type OdhDocument struct{}
`)
	writeAuditFile(t, root, "api/infrastructure/v1alpha1/groupversion_info.go", `// +groupName=infrastructure.opendatahub.io
package v1alpha1
`)
	writeAuditFile(t, root, "api/infrastructure/v1alpha1/hardwareprofile_types.go", `package v1alpha1

// +kubebuilder:object:root=true
type HardwareProfile struct{}
`)
	writeAuditFile(t, root, "internal/controller/datasciencecluster/kubebuilder_rbac.go", `package datasciencecluster

// +kubebuilder:rbac:groups="opendatahub.io",resources=odhdashboardconfigs,verbs=get;list
// +kubebuilder:rbac:groups="services.opendatahub.io",resources=auths,verbs=get
`)
	writeAuditFile(t, root, "prefetched-manifests/nim-account.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: accounts.nim.opendatahub.io
spec:
  group: nim.opendatahub.io
  scope: Cluster
  names:
    plural: accounts
    kind: Account
  versions: []
`)
	writeAuditFile(t, root, "prefetched-manifests/vendor-widget.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.vendor.example
spec:
  group: widgets.vendor.example
  scope: Cluster
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "opt/manifests/dashboard/common/crd/odhdashboardconfigs.opendatahub.io.crd.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: odhdashboardconfigs.opendatahub.io
spec:
  group: opendatahub.io
  scope: Namespaced
  names:
    plural: odhdashboardconfigs
    kind: OdhDashboardConfig
  versions: []
`)
	writeAuditFile(t, root, "config/rbac/auth-viewer-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: auth-viewer-role
rules:
- apiGroups: [services.platform.opendatahub.io]
  resources: [auths]
  verbs: [get]
- apiGroups: [services.platform.opendatahub.io]
  resources: [auths/status]
  verbs: [get]
- apiGroups: [apps]
  resources: [deployments]
  verbs: [get]
- apiGroups: [batch]
  resources: [jobs]
  verbs: [get]
- apiGroups: [route.openshift.io]
  resources: [routes]
  verbs: [get]
- apiGroups: [console.openshift.io]
  resources: [consoles]
  verbs: [get]
- apiGroups: [template.openshift.io]
  resources: [templates]
  verbs: [get]
- apiGroups: [monitoring.coreos.com]
  resources: [servicemonitors]
  verbs: [get]
- apiGroups: [kubeflow.org]
  resources: [profiles]
  verbs: [get]
- apiGroups: [serving.kserve.io]
  resources: [inferenceservices]
  verbs: [get]
- apiGroups: [kueue.x-k8s.io]
  resources: [clusterqueues]
  verbs: [get]
- apiGroups: [nim.opendatahub.io]
  resources: [accounts]
  verbs: [get]
- apiGroups: [""]
  resources: [pods]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/rbac/uninstalled-hardwareprofile-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: hardwareprofile-viewer
rules:
- apiGroups: [infrastructure.opendatahub.io]
  resources: [hardwareprofiles]
  verbs: [get, list, watch]
`)
	writeAuditFile(t, root, "config/rbac/unrelated-vendor-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: unrelated-vendor-role
rules:
- apiGroups: [other.vendor.example]
  resources: [widgets]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/rbac/removed-hardwareprofile-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: removed-hardwareprofile-viewer
rules:
- apiGroups: [infrastructure.opendatahub.io]
  resources: [hardwareprofiles]
  verbs: [get, list, watch]
`)
	writeAuditFile(t, root, "config/rbac/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- auth-viewer-role.yaml
- removed-hardwareprofile-viewer.yaml
patches:
- path: patches/remove-hardwareprofile-viewer.yaml
`)
	writeAuditFile(t, root, "config/default/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- ../crd
- ../rbac
`)
	writeAuditFile(t, root, "config/rbac/patches/remove-hardwareprofile-viewer.yaml", `$patch: delete
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: removed-hardwareprofile-viewer
`)
	writeAuditFile(t, root, "internal/controller/services/auth/auth_controller_support.go", `package auth

import "embed"

//go:embed resources
var resourcesFS embed.FS

const AdminGroupRoleTemplate = "resources/data-science-admingroup-role.tmpl.yaml"
`)
	writeAuditFile(t, root, "internal/controller/services/auth/auth_controller_actions.go", `package auth

func applyAdminRole() ([]byte, error) {
	return resourcesFS.ReadFile(AdminGroupRoleTemplate)
}
`)
	writeAuditFile(t, root, "internal/controller/services/auth/resources/data-science-admingroup-role.tmpl.yaml", `{{- if .Enabled }}
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: data-science-admingroup-role
rules:
- apiGroups:
  - services.opendatahub.io
  resources:
  - auths/status
  verbs:
  - get
- apiGroups:
  - opendatahub.io
  resources:
  - odhdashboardconfigs
  verbs:
  - get
- apiGroups:
  - infrastructure.opendatahub.io
  resources:
  - hardwareprofiles
  verbs:
  - get
{{- end }}
`)
	writeAuditFile(t, root, "bundle/manifests/operator.clusterserviceversion.yaml", `apiVersion: operators.coreos.com/v1alpha1
kind: ClusterServiceVersion
metadata:
  name: operator.v1.0.0
spec:
  install:
    spec:
      permissions:
      - serviceAccountName: operator
        rules:
        - apiGroups: [services.opendatahub.io]
          resources: [auths]
          verbs: [get]
      clusterPermissions:
      - serviceAccountName: operator
        rules:
        - apiGroups: [services.opendatahub.io]
          resources: [auths]
          verbs: [get]
`)
	writeAuditFile(t, root, "examples/dead-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: example-viewer
rules:
- apiGroups: [services.opendatahub.io]
  resources: [auths/status]
  verbs: [get]
- apiGroups: [services.platform.opendatahub.io]
  resources: [unknownresources]
  verbs: [get]
- apiGroups: [dashboard.opendatahub.io]
  resources: [odhdashboardconfigs]
  verbs: [get]
- apiGroups: [services.platform.opendatahub.io]
  resources: [auths/scale]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/crd/patches/webhook_in_auths.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: auths.services.opendatahub.io
spec:
  group: services.opendatahub.io
  names:
    plural: auths
`)

	arch := &ComponentArchitecture{}
	annotations := EvaluateSecurityAnnotations(arch, root)
	authResourceFound := false
	dashboardResourceFound := false
	dashboardGroupFound := false
	hardwareProfileFound := false
	nimResourceExternal := false
	for _, api := range arch.RBACAPIInventory {
		switch {
		case api.Group == "services.platform.opendatahub.io" && api.Plural == "auths":
			authResourceFound = true
			if len(api.Subresources) != 1 || api.Subresources[0] != "status" {
				t.Errorf("auth subresources = %v, want [status]", api.Subresources)
			}
		case api.Group == "opendatahub.io" && api.Plural == "odhdashboardconfigs":
			dashboardResourceFound = true
		case api.Group == "dashboard.opendatahub.io" && api.Plural == "":
			dashboardGroupFound = api.OwnedByRepo
		case api.Group == "infrastructure.opendatahub.io" && api.Plural == "hardwareprofiles":
			hardwareProfileFound = api.OwnedByRepo && api.Scope == "Namespaced"
		case api.Group == "nim.opendatahub.io" && api.Plural == "accounts":
			nimResourceExternal = !api.OwnedByRepo
		}
	}
	if len(arch.RBACAPIInventory) != 5 {
		t.Errorf("security API inventory = %#v, want 4 referenced pairs plus the declared dashboard group", arch.RBACAPIInventory)
	}
	if !authResourceFound || !dashboardResourceFound || !dashboardGroupFound || !hardwareProfileFound || !nimResourceExternal {
		t.Errorf("RBAC API context missing expected entries: auth=%t dashboard=%t dashboardGroup=%t hardwareprofiles=%t externalNIM=%t",
			authResourceFound, dashboardResourceFound, dashboardGroupFound, hardwareProfileFound, nimResourceExternal)
	}
	var dead []SecurityAnnotation
	var patches []SecurityAnnotation
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			dead = append(dead, annotation)
		case securityAnnotationCRDStalePatchReference:
			patches = append(patches, annotation)
		}
	}

	if len(dead) != 8 {
		t.Fatalf("dead API group/resource findings = %d, want 8: %#v", len(dead), dead)
	}
	runtimeFindings := 0
	markerFindings := 0
	csvFindings := 0
	exampleFindings := 0
	resourceFindings := 0
	foundWrongDashboardResource := false
	foundAuthsScaleMismatch := false
	for _, finding := range dead {
		switch {
		case strings.Contains(finding.Description, "go:embed runtime template"):
			runtimeFindings++
			if finding.Severity != "high" {
				t.Errorf("runtime finding severity = %q, want high", finding.Severity)
			}
		case strings.Contains(finding.Description, "kubebuilder RBAC marker"):
			markerFindings++
			if finding.Severity != "medium" {
				t.Errorf("Go marker finding severity = %q, want medium", finding.Severity)
			}
		case strings.HasPrefix(finding.Source, "bundle/"):
			csvFindings++
			if !strings.Contains(finding.Description, "CSV-embedded") {
				t.Errorf("CSV delivery context missing: %s", finding.Description)
			}
		case strings.HasPrefix(finding.Source, "examples/"):
			exampleFindings++
			if !strings.Contains(finding.Description, "example manifest") {
				t.Errorf("example delivery context missing: %s", finding.Description)
			}
		}
		if strings.Contains(finding.Description, "declared API group exists") {
			resourceFindings++
		}
		if len(finding.APIGroups) == 1 && finding.APIGroups[0] == "dashboard.opendatahub.io" &&
			finding.Resource == "odhdashboardconfigs" {
			foundWrongDashboardResource = true
		}
		if len(finding.APIGroups) == 1 && finding.APIGroups[0] == "services.platform.opendatahub.io" &&
			finding.Resource == "auths/status" {
			t.Error("auths/status should be valid when the CRD declares its status subresource")
		}
		if len(finding.APIGroups) == 1 && finding.APIGroups[0] == "services.platform.opendatahub.io" &&
			finding.Resource == "auths/scale" {
			foundAuthsScaleMismatch = true
		}
		if strings.Contains(finding.Description, "services.opendatahub.io") &&
			!strings.Contains(finding.Description, "services.platform.opendatahub.io") {
			t.Errorf("service group suggestion missing: %s", finding.Description)
		}
		if strings.Contains(finding.Description, "opendatahub.io") &&
			strings.Contains(finding.Description, "odhdashboardconfigs") &&
			!strings.Contains(finding.Description, "dashboard.opendatahub.io") {
			t.Errorf("dashboard group suggestion missing: %s", finding.Description)
		}
		if strings.Contains(finding.Description, "Declared apiGroup: opendatahub.io; resources: [odhdashboardconfigs]") {
			t.Errorf("valid dashboard API group was flagged: %s", finding.Description)
		}
	}
	if runtimeFindings != 1 || markerFindings != 1 || csvFindings != 2 || exampleFindings != 4 || resourceFindings != 3 {
		t.Errorf("finding counts runtime=%d markers=%d CSV=%d examples=%d invalid-resources=%d", runtimeFindings, markerFindings, csvFindings, exampleFindings, resourceFindings)
	}
	if !foundWrongDashboardResource {
		t.Error("dashboard.opendatahub.io/odhdashboardconfigs should be rejected as an invalid resource/group pair")
	}
	if !foundAuthsScaleMismatch {
		t.Error("auths/scale should be rejected because the CRD does not declare a scale subresource")
	}
	if len(patches) != 1 || !strings.Contains(patches[0].Description, "auths.services.platform.opendatahub.io") {
		t.Errorf("stale CRD patch finding = %#v", patches)
	}
}

func TestPluralizeKind(t *testing.T) {
	tests := map[string]string{
		"HardwareProfile": "hardwareprofiles",
		"Policy":          "policies",
		"Route":           "routes",
		"Status":          "statuses",
	}
	for kind, want := range tests {
		if got := pluralizeKind(kind); got != want {
			t.Errorf("pluralizeKind(%q) = %q, want %q", kind, got, want)
		}
	}
}

func TestParseGoResourceMarkerQuotedValues(t *testing.T) {
	plural, scope := parseGoResourceMarker(`+kubebuilder:resource:path="widgets",scope="Namespaced"`)
	if plural != "widgets" || scope != "Namespaced" {
		t.Fatalf("resource marker = (%q, %q), want (widgets, Namespaced)", plural, scope)
	}
}

func TestParseAuditedRBACRulesResolvesAliasesAtUseSite(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "role.yaml")
	writeAuditFile(t, root, "role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: alias-role
rules:
- apiGroups: &groups
  - services.opendatahub.io
  resources: &resources
  - auths/status
  verbs: [get]
- apiGroups: *groups
  resources: *resources
  verbs: [get]
`)
	docs, _, complete, _, _ := parseRBACAuditYAML(path)
	if !complete || len(docs) != 1 {
		t.Fatalf("YAML parse complete=%t documents=%d, want complete with 1 document", complete, len(docs))
	}
	rules := parseAuditedRBACRules(docs[0])
	if len(rules) != 2 || len(rules[1].APIGroups) != 1 ||
		rules[1].APIGroups[0] != "services.opendatahub.io" ||
		len(rules[1].Resources) != 1 || rules[1].Resources[0] != "auths/status" {
		t.Fatalf("aliased RBAC rule = %#v", rules)
	}
	if rules[1].APIGroupsLine[0] != 11 {
		t.Errorf("aliased apiGroup line = %d, want use-site line 11", rules[1].APIGroupsLine[0])
	}
}

func TestParseAuditedRBACRulesResolvesMergeKeys(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "role.yaml")
	writeAuditFile(t, root, "role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: merged-role
defaults: &baseRule
  apiGroups: [services.opendatahub.io]
  resources: [auths/status]
rules:
- <<: *baseRule
  verbs: [get]
`)
	docs, _, complete, _, _ := parseRBACAuditYAML(path)
	if !complete || len(docs) != 1 {
		t.Fatalf("YAML parse complete=%t documents=%d, want complete with 1 document", complete, len(docs))
	}
	rules := parseAuditedRBACRules(docs[0])
	if len(rules) != 1 || len(rules[0].APIGroups) != 1 ||
		rules[0].APIGroups[0] != "services.opendatahub.io" ||
		len(rules[0].Resources) != 1 || rules[0].Resources[0] != "auths/status" {
		t.Fatalf("merged RBAC rule = %#v", rules)
	}
	if rules[0].APIGroupsLine[0] != 9 {
		t.Errorf("merged apiGroup line = %d, want merge use-site line 9", rules[0].APIGroupsLine[0])
	}
}

func TestExternalOpenDataHubGroupsDoNotMaskStaleServiceGroup(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/services/v1/groupversion_info.go", `// +groupName=services.platform.opendatahub.io
package v1
`)
	writeAuditFile(t, root, "api/services/v1/auth_types.go", `package v1

// +kubebuilder:object:root=true
type Auth struct{}
`)
	writeAuditFile(t, root, "config/rbac/operator-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: operator
rules:
- apiGroups: [opendatahub.io]
  resources: [odhdashboardconfigs]
  verbs: [get]
- apiGroups: [dashboard.opendatahub.io]
  resources: [odhapplications]
  verbs: [get]
- apiGroups: [nim.opendatahub.io]
  resources: [accounts]
  verbs: [get]
- apiGroups: [services.opendatahub.io]
  resources: [auths/status]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	var deadGroups []string
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup {
			deadGroups = append(deadGroups, strings.Join(annotation.APIGroups, ","))
		}
	}
	if len(deadGroups) != 1 || deadGroups[0] != "services.opendatahub.io" {
		t.Errorf("dead API groups = %v, want only services.opendatahub.io", deadGroups)
	}
}

func TestPrefetchedPartialGroupDoesNotEstablishRepositoryOwnership(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "prefetched-manifests/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.vendor.example
spec:
  group: widgets.vendor.example
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "config/rbac/vendor-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: vendor-reader
rules:
- apiGroups: [widgets.vendor.example]
  resources: [gadgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			strings.Contains(annotation.Description, "widgets.vendor.example") {
			t.Errorf("partial prefetched group was treated as repository-owned: %#v", annotation)
		}
	}
}

func TestIncompleteCRDYAMLSuppressesAbsenceFindings(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  group: example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
---
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec: [unclosed
`)
	writeAuditFile(t, root, "config/rbac/role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [example.com]
  resources: [gadgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	deadFindings := 0
	crdCoverageFindings := 0
	var coverageSources []string
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			deadFindings++
		case securityAnnotationRBACCRDAuditIncomplete:
			coverageSources = append(coverageSources, annotation.Source)
			if annotation.Source == "config/crd/bases/widgets.yaml" {
				crdCoverageFindings++
			}
		}
	}
	if deadFindings != 0 || crdCoverageFindings != 1 {
		t.Errorf("findings: dead=%d CRD incomplete=%d sources=%v, want dead=0 CRD incomplete=1",
			deadFindings, crdCoverageFindings, coverageSources)
	}
}

func TestRBACTemplateProvenanceDoesNotMatchLiteralNames(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "config/rbac/literal-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: literal-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [template-value-configs]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/rbac/template-role.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: template-reader
rules:
- apiGroups: ["{{ .Group }}"]
  resources: ["{{ .Resource }}-configs"]
  verbs: [get]
- apiGroups: [widgets.example.com]
  resources: ["{{ template \"resourceName\" . }}"]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundLiteralDeadResource := false
	foundLiteralTemplateWarning := false
	expressionWarnings := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			if annotation.Source == "config/rbac/literal-role.yaml" &&
				strings.Contains(annotation.Description, "template-value-configs") {
				foundLiteralDeadResource = true
			}
		case securityAnnotationRBACCRDAuditIncomplete:
			if annotation.Source == "config/rbac/literal-role.yaml" {
				foundLiteralTemplateWarning = true
			}
			if annotation.Source == "config/rbac/template-role.yaml" &&
				strings.Contains(annotation.Description, "Go template expression") {
				expressionWarnings++
			}
		}
	}
	if !foundLiteralDeadResource || foundLiteralTemplateWarning || expressionWarnings != 2 {
		t.Errorf("template provenance: literal dead=%t literal warning=%t expression warnings=%d: %#v",
			foundLiteralDeadResource, foundLiteralTemplateWarning, expressionWarnings, annotations)
	}
}

func TestDeadAPIFindingExcludesDynamicResourcePlaceholder(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [wodgets.example.com]
  resources:
  - "{{ .Resource }}"
  - widgets
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundFinding := false
	for _, annotation := range annotations {
		if annotation.Type != securityAnnotationRBACDeadAPIGroup ||
			len(annotation.APIGroups) != 1 || annotation.APIGroups[0] != "wodgets.example.com" {
			continue
		}
		foundFinding = true
		if annotation.Resource != "widgets" ||
			!strings.Contains(annotation.Description, "resources: [widgets]") ||
			strings.Contains(annotation.Description, "__rbac_audit_template_value_") {
			t.Errorf("dead API finding includes a dynamic marker or mismatched resources: %#v", annotation)
		}
	}
	if !foundFinding {
		t.Fatalf("expected a static dead API group finding: %#v", annotations)
	}
}

func TestTemplateElseBranchRuleIsUnresolvedWithoutSuppressingStaticRules(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources:
  {{ if .UseWidgets }}
  - widgets
  {{ else }}
  - gadgets
  {{ end }}
  verbs: [get]
- apiGroups: [widgets.example.com]
  resources: [gizmos]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	templateWarning := false
	staticDeadResource := false
	conditionalDeadResource := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			if annotation.Source == "config/rbac/widget-reader.yaml" &&
				strings.Contains(annotation.Description, "conditional branch") {
				templateWarning = true
			}
		case securityAnnotationRBACDeadAPIGroup:
			if strings.Contains(annotation.Description, "gizmos") {
				staticDeadResource = true
			}
			if strings.Contains(annotation.Resource, "gadgets") ||
				strings.Contains(annotation.Resource, "widgets") {
				conditionalDeadResource = true
			}
		}
	}
	if !templateWarning || !staticDeadResource || conditionalDeadResource {
		t.Errorf("conditional warning=%t static dead=%t conditional dead=%t: %#v",
			templateWarning, staticDeadResource, conditionalDeadResource, annotations)
	}
}

func TestTemplateIfBranchWithoutElseIsUnresolved(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources:
  {{ if .UseWidgets }}
  - widgets
  {{ end }}
  verbs: [get]
- apiGroups: [widgets.example.com]
  resources: [gizmos]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	templateWarning := false
	staticDeadResource := false
	conditionalDeadResource := false
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			if annotation.Source == "config/rbac/widget-reader.yaml" &&
				strings.Contains(annotation.Description, "conditional branch") {
				templateWarning = true
			}
		case securityAnnotationRBACDeadAPIGroup:
			if strings.Contains(annotation.Description, "gizmos") {
				staticDeadResource = true
			}
			if strings.Contains(annotation.Resource, "widgets") {
				conditionalDeadResource = true
			}
		}
	}
	if !templateWarning || !staticDeadResource || conditionalDeadResource {
		t.Errorf("conditional warning=%t static dead=%t conditional dead=%t: %#v",
			templateWarning, staticDeadResource, conditionalDeadResource, annotations)
	}
}

func TestTemplateConditionalVerbsDoNotSuppressStaticResourceChecks(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	source := "config/rbac/widget-reader.yaml"
	writeAuditFile(t, root, source, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs:
  {{ if .UseGet }}
  - get
  {{ else }}
  - list
  {{ end }}
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundDeadResource := false
	foundTemplateWarning := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			strings.Contains(annotation.Description, "gadgets") {
			foundDeadResource = true
		}
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete && annotation.Source == source {
			foundTemplateWarning = true
		}
	}
	if !foundDeadResource || foundTemplateWarning {
		t.Errorf("dead resource=%t template warning=%t: %#v", foundDeadResource, foundTemplateWarning, annotations)
	}
}

func TestTemplateConditionalSequenceEntriesDoNotSuppressStaticResourceChecks(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	source := "config/rbac/widget-reader.yaml"
	writeAuditFile(t, root, source, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups:
  - widgets.example.com
  {{ if .UseOtherGroup }}
  - other.example.com
  {{ end }}
  resources:
  - gadgets
  {{ if .UseWidgets }}
  - widgets
  {{ end }}
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundStaticDeadResource := false
	foundIncomplete := false
	foundOtherGroupDeadResource := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			annotation.Source == source && strings.Contains(annotation.Description, "conditional branch") {
			foundIncomplete = true
		}
		if annotation.Type != securityAnnotationRBACDeadAPIGroup {
			continue
		}
		if len(annotation.APIGroups) > 0 && annotation.APIGroups[0] == "widgets.example.com" &&
			strings.Contains(annotation.Description, "Unknown resource(s): [gadgets]") {
			foundStaticDeadResource = true
		}
		if len(annotation.APIGroups) > 0 && annotation.APIGroups[0] == "other.example.com" {
			foundOtherGroupDeadResource = true
		}
	}
	if !foundStaticDeadResource || !foundIncomplete || foundOtherGroupDeadResource {
		t.Errorf("static dead=%t incomplete=%t conditional group dead=%t: %#v",
			foundStaticDeadResource, foundIncomplete, foundOtherGroupDeadResource, annotations)
	}
}

func TestRBACAPIContextExcludesConditionalResources(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	source := "config/rbac/widget-reader.yaml"
	writeAuditFile(t, root, source, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources:
  - gadgets
  {{ if .UseWidgets }}
  - widgets
  {{ end }}
  verbs: [get]
`)

	annotations, resources := evalRepositoryRBACCRDContext(root)
	foundStaticDeadResource := false
	foundConditionalResource := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			annotation.Source == source && annotation.Resource == "gadgets" {
			foundStaticDeadResource = true
		}
	}
	for _, resource := range resources {
		if resource.Group == "widgets.example.com" && resource.Plural == "widgets" {
			foundConditionalResource = true
		}
	}
	if !foundStaticDeadResource || foundConditionalResource {
		t.Errorf("static dead resource=%t conditional resource in context=%t: annotations=%#v resources=%#v",
			foundStaticDeadResource, foundConditionalResource, annotations, resources)
	}
}

func TestConditionalAliasRBACResourcesAreDynamicAtUseSite(t *testing.T) {
	tests := []struct {
		name string
		role string
	}{
		{
			name: "sequence alias",
			role: `resource-list: &conditionalResources
  - gadgets
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  {{ if .UseGadgets }}
  resources: *conditionalResources
  {{ end }}
  verbs: [get]
`,
		},
		{
			name: "merge-generated alias",
			role: `defaults: &baseRule
  apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs: [get]
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
-
  {{ if .UseRule }}
  <<: *baseRule
  {{ end }}
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
			writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
			source := "config/rbac/widget-reader.yaml"
			writeAuditFile(t, root, source, test.role)

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundDeadGadgets := false
			foundIncomplete := false
			for _, annotation := range annotations {
				if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
					strings.Contains(annotation.Description, "Unknown resource(s): [gadgets]") {
					foundDeadGadgets = true
				}
				if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
					annotation.Source == source && strings.Contains(annotation.Description, "conditional branch") {
					foundIncomplete = true
				}
			}
			if foundDeadGadgets || !foundIncomplete {
				t.Errorf("dead gadgets=%t incomplete=%t: %#v", foundDeadGadgets, foundIncomplete, annotations)
			}
		})
	}
}

func TestGoTemplateBlockBodyRemainsParseable(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "role.tmpl.yaml")
	writeAuditFile(t, root, "role.tmpl.yaml", `{{ block "role" . }}
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules: []
{{ end }}
`)

	docs, _, complete, _, _ := parseRBACAuditYAML(path)
	if !complete || len(docs) != 1 || yamlNodeString(yamlNodeValue(docs[0], "kind")) != "ClusterRole" {
		t.Errorf("block template parse: complete=%t documents=%#v", complete, docs)
	}
}

func TestRBACAuditIgnoresGoTemplateCommentsAndVariableAssignments(t *testing.T) {
	root := t.TempDir()
	source := "config/rbac/widget-reader.yaml"
	writeAuditFile(t, root, source, `{{/* role metadata */}}
{{ $roleName := .RoleName }}
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

	inventory, artifacts, _ := collectRBACCRDAuditData(root)
	if inventory.rbacCoverageIncomplete || len(inventory.incompleteFiles) != 0 {
		t.Fatalf("no-output actions marked RBAC coverage incomplete: %#v", inventory.incompleteFiles)
	}
	if len(artifacts) != 1 || artifacts[0].Source != source || len(artifacts[0].Rules) != 1 {
		t.Fatalf("RBAC artifacts = %#v, want the statically parsed rule", artifacts)
	}
}

func TestTemplateOutputActionsMarkAuditCoverageIncomplete(t *testing.T) {
	tests := []struct {
		name              string
		source            string
		content           string
		crdDefinitions    bool
		rbacArtifacts     bool
		checkDeadFindings bool
	}{
		{
			name:   "Helm include for CRDs",
			source: "charts/sample/templates/crds.yaml",
			content: `{{ include "crds" . }}
`,
			crdDefinitions:    true,
			checkDeadFindings: true,
		},
		{
			name:   "piped Helm include",
			source: "charts/sample/templates/crds.yaml",
			content: `apiVersion: v1
kind: ConfigMap
metadata:
  name: rendered-crds
data:
  definitions: {{ .Values.definitions | include "crds" }}
`,
			crdDefinitions:    true,
			checkDeadFindings: true,
		},
		{
			name:   "standalone RBAC pipeline",
			source: "charts/sample/templates/widget-role.yaml",
			content: `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
  {{ toYaml .RoleRules | nindent 2 }}
`,
			rbacArtifacts: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
			writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
			if test.checkDeadFindings {
				writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs: [get]
`)
			}
			writeAuditFile(t, root, test.source, test.content)

			inventory, artifacts, _ := collectRBACCRDAuditData(root)
			foundIncomplete := false
			for _, incomplete := range inventory.incompleteFiles {
				if incomplete.Source == test.source &&
					incomplete.CRDDefinitions == test.crdDefinitions &&
					incomplete.RBACArtifacts == test.rbacArtifacts {
					foundIncomplete = true
				}
			}
			if !foundIncomplete {
				t.Fatalf("template action did not mark the expected audit coverage incomplete: %#v", inventory.incompleteFiles)
			}
			if test.checkDeadFindings {
				for _, annotation := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
					if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
						len(annotation.APIGroups) == 1 && annotation.APIGroups[0] == "widgets.example.com" {
						t.Errorf("hidden Helm CRD content did not suppress a definitive dead-resource finding: %#v", annotation)
					}
				}
			}
		})
	}
}

func TestTemplateCRDIdentityDoesNotEnterInventory(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	source := "config/crd/bases/gadgets.yaml"
	writeAuditFile(t, root, source, `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: gadgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: '{{ template "plural" . }}'
    kind: Gadget
`)
	writeAuditFile(t, root, "config/rbac/gadget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gadget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs: [get]
`)

	inventory, artifacts, _ := collectRBACCRDAuditData(root)
	for resource := range inventory.resources["widgets.example.com"] {
		if strings.Contains(resource, "__rbac_audit_template_value_") {
			t.Fatalf("template marker was accepted as a CRD plural: %q", resource)
		}
	}
	if !inventory.crdCoverageIncomplete {
		t.Fatal("dynamic CRD identity did not mark definition coverage incomplete")
	}
	for _, finding := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
		if finding.Type == securityAnnotationRBACDeadAPIGroup && finding.Resource == "gadgets" {
			t.Errorf("dynamic CRD identity produced a definitive dead-resource finding: %#v", finding)
		}
	}
	foundIncomplete := false
	for _, finding := range evalIncompleteRBACCRDAudit(inventory) {
		if finding.Source == source && strings.Contains(finding.Description, "unresolved template expression") {
			foundIncomplete = true
		}
	}
	if !foundIncomplete {
		t.Fatal("dynamic CRD identity did not report incomplete definition coverage")
	}
}

func TestTemplateCSVOwnedCRDIdentityDoesNotEnterInventory(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	source := "bundle/manifests/operator.clusterserviceversion.yaml"
	writeAuditFile(t, root, source, `apiVersion: operators.coreos.com/v1alpha1
kind: ClusterServiceVersion
metadata:
  name: operator
spec:
  customresourcedefinitions:
    owned:
    - name: '{{ template "plural" . }}.widgets.example.com'
      kind: Gadget
`)
	writeAuditFile(t, root, "config/rbac/gadget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gadget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs: [get]
`)

	inventory, artifacts, _ := collectRBACCRDAuditData(root)
	for resource := range inventory.resources["widgets.example.com"] {
		if strings.Contains(resource, "__rbac_audit_template_value_") {
			t.Fatalf("template marker was accepted as a CSV-owned CRD plural: %q", resource)
		}
	}
	if !inventory.crdCoverageIncomplete {
		t.Fatal("dynamic CSV-owned identity did not mark definition coverage incomplete")
	}
	for _, finding := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
		if finding.Type == securityAnnotationRBACDeadAPIGroup && finding.Resource == "gadgets" {
			t.Errorf("dynamic CSV-owned identity produced a definitive dead-resource finding: %#v", finding)
		}
	}
	foundIncomplete := false
	for _, finding := range evalIncompleteRBACCRDAudit(inventory) {
		if finding.Source == source && strings.Contains(finding.Description, "unresolved template expression") {
			foundIncomplete = true
		}
	}
	if !foundIncomplete {
		t.Fatal("dynamic CSV-owned identity did not report incomplete definition coverage")
	}
}

func TestTemplateCRDPatchIdentitiesAreNotResolved(t *testing.T) {
	root := t.TempDir()
	directPatch := "config/crd/patches/direct-patch.yaml"
	writeAuditFile(t, root, directPatch, `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: gadgets.{{ template "group" . }}
`)
	kustomization := "config/crd/Kustomization"
	writeAuditFile(t, root, kustomization, `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
patches:
- path: patches/missing.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: gadgets.{{ .Group }}
- patch: |-
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
      name: widgets.{{ .Group }}
`)

	inventory, _, patchRefs := collectRBACCRDAuditData(root)
	if len(patchRefs) != 0 {
		t.Fatalf("unresolved template patch identities were recorded: %#v", patchRefs)
	}
	if !inventory.crdCoverageIncomplete {
		t.Fatal("unresolved template patch identities did not mark definition coverage incomplete")
	}
	for _, source := range []string{directPatch, kustomization} {
		found := false
		for _, incomplete := range inventory.incompleteFiles {
			if incomplete.Source == source && strings.Contains(incomplete.Reason, "template expression") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unresolved patch identity from %s was not marked incomplete: %#v", source, inventory.incompleteFiles)
		}
	}
}

func TestRBACAuditMarksTemplateInvocationCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	source := "config/rbac/reader-role.tmpl.yaml"
	writeAuditFile(t, root, source, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: reader
rules:
  {{ template "reader-rules" . }}
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete && annotation.Source == source {
			return
		}
	}
	t.Fatalf("template invocation was not reported as incomplete audit coverage: %#v", annotations)
}

func TestMalformedKustomizationMarksCRDAndRBACCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/deploy/Kustomization", `kind: ClusterRole
patches: [unclosed
`)

	inventory, _, _ := collectRBACCRDAuditData(root)
	foundKustomization := false
	for _, incomplete := range inventory.incompleteFiles {
		if incomplete.Source == "config/deploy/Kustomization" {
			foundKustomization = true
			if !incomplete.CRDDefinitions || !incomplete.RBACArtifacts {
				t.Errorf("Kustomization coverage = CRD:%t RBAC:%t, want both incomplete",
					incomplete.CRDDefinitions, incomplete.RBACArtifacts)
			}
		}
	}
	if !foundKustomization || !inventory.crdCoverageIncomplete || !inventory.rbacCoverageIncomplete {
		t.Errorf("malformed Kustomization coverage: found=%t inventory=%#v", foundKustomization, inventory)
	}
}

func TestYAMLQuotedMergeKeyIsNotTreatedAsMergeDirective(t *testing.T) {
	var document yaml.Node
	source := `"<<": &quoted
  plural: unexpected
target:
  "<<": *quoted
  kind: Widget
`
	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatal(err)
	}
	target := yamlNodeValue(document.Content[0], "target")
	value, complete := yamlNodeValueWithMerges(target, "plural", 100)
	if !complete || value != nil {
		t.Errorf("quoted merge-key lookup = (%v, %t), want (nil, true)", yamlNodeString(value), complete)
	}
}

func TestYAMLRootResolutionFailureMarksAuditCoverageIncomplete(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing-repository")
	annotations := evalRepositoryRBACCRDConsistency(root)
	incomplete := 0
	dead := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			incomplete++
			if !strings.Contains(annotation.Description, "repository root could not be resolved") {
				t.Errorf("root-resolution diagnostic = %q", annotation.Description)
			}
		case securityAnnotationRBACDeadAPIGroup:
			dead++
		}
	}
	if incomplete != 1 || dead != 0 {
		t.Errorf("root-resolution findings: incomplete=%d dead=%d, want incomplete=1 dead=0: %#v",
			incomplete, dead, annotations)
	}
}

func TestYAMLDirectoryWalkErrorSuppressesAbsenceFindings(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.example.com_widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gadgets]
  verbs: [get]
`)
	blocked := filepath.Join(root, "config", "crd", "blocked")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chmod(blocked, 0o700)
	}()
	if _, err := os.ReadDir(blocked); err == nil {
		t.Skip("filesystem permissions do not prevent directory traversal")
	}

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundWalkFailure := false
	foundDeadResource := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			annotation.Source == "config/crd/blocked" &&
			strings.Contains(annotation.Description, "YAML directory traversal failed") {
			foundWalkFailure = true
		}
		if annotation.Type == securityAnnotationRBACDeadAPIGroup {
			foundDeadResource = true
		}
	}
	if !foundWalkFailure || foundDeadResource {
		t.Errorf("walk failure=%t dead finding=%t: %#v", foundWalkFailure, foundDeadResource, annotations)
	}
}

func TestRepositoryRootSymlinkResolvesForAudit(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repository")
	link := filepath.Join(parent, "repository-link")
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
type Widget struct{}
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [wodgets]
  verbs: [get]
`)
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("cannot create repository-root symlink: %v", err)
	}

	realAnnotations := evalRepositoryRBACCRDConsistency(root)
	symlinkAnnotations := evalRepositoryRBACCRDConsistency(link)
	if len(realAnnotations) == 0 || len(realAnnotations) != len(symlinkAnnotations) {
		t.Fatalf("real-root findings=%#v, symlink-root findings=%#v", realAnnotations, symlinkAnnotations)
	}
	for index, real := range realAnnotations {
		symlink := symlinkAnnotations[index]
		if real.Type != symlink.Type || real.Source != symlink.Source ||
			real.Resource != symlink.Resource || real.Line != symlink.Line ||
			strings.Join(real.APIGroups, ",") != strings.Join(symlink.APIGroups, ",") {
			t.Errorf("symlink-root finding %d = %#v, want %#v", index, symlink, real)
		}
	}
}

func TestOversizedYAMLMarksAuditCoverageUnknown(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "config/rbac/widget-viewer.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-viewer
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)
	installPath := filepath.Join(root, "deploy", "install.yaml")
	if err := os.MkdirAll(filepath.Dir(installPath), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(installPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(int64(maxFileSize) + 1); err != nil {
		if closeErr := file.Close(); closeErr != nil {
			t.Errorf("close oversized fixture: %v", closeErr)
		}
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	annotations := evalRepositoryRBACCRDConsistency(root)
	deadFindings := 0
	coverageFindings := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			deadFindings++
		case securityAnnotationRBACCRDAuditIncomplete:
			coverageFindings++
			if annotation.Source != "deploy/install.yaml" {
				t.Errorf("coverage source = %q", annotation.Source)
			}
		}
	}
	if deadFindings != 0 || coverageFindings != 1 {
		t.Errorf("findings: dead=%d incomplete=%d, want dead=0 incomplete=1", deadFindings, coverageFindings)
	}
}

func TestYAMLMergeLookupBudgetMarksAuditCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	var document strings.Builder
	document.WriteString(`apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: merge-role
`)
	for i := 0; i <= maxRBACAuditYAMLMergeNodes; i++ {
		fmt.Fprintf(&document, "anchor%d: &anchor%d {}\n", i, i)
	}
	document.WriteString("rules:\n- <<: [")
	for i := 0; i <= maxRBACAuditYAMLMergeNodes; i++ {
		if i > 0 {
			document.WriteString(", ")
		}
		fmt.Fprintf(&document, "*anchor%d", i)
	}
	document.WriteString("]\n  verbs: [get]\n")
	writeAuditFile(t, root, "config/rbac/merge-role.yaml", document.String())

	annotations := evalRepositoryRBACCRDConsistency(root)
	incomplete := 0
	dead := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			incomplete++
			if annotation.Source != "config/rbac/merge-role.yaml" ||
				!strings.Contains(annotation.Description, "audit traversal bound") {
				t.Errorf("merge coverage finding = %#v", annotation)
			}
		case securityAnnotationRBACDeadAPIGroup:
			dead++
		}
	}
	if incomplete != 1 || dead != 0 {
		t.Errorf("merge findings: incomplete=%d dead=%d, want incomplete=1 dead=0", incomplete, dead)
	}
}

func TestYAMLMergeLookupMemoizesRepeatedReferences(t *testing.T) {
	var document strings.Builder
	document.WriteString("a0: &a0 {}\n")
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(&document, "a%d: &a%d {<<: [*a%d, *a%d]}\n", i, i, i-1, i-1)
	}
	document.WriteString("target: &target {<<: [*a30, *a30]}\n")
	var parsed yaml.Node
	if err := yaml.Unmarshal([]byte(document.String()), &parsed); err != nil {
		t.Fatal(err)
	}
	target := yamlNodeValue(parsed.Content[0], "target")
	value, complete := yamlNodeValueWithMerges(target, "missing", 64)
	if value != nil || !complete {
		t.Errorf("memoized merge lookup = (%v, %t), want (nil, true)", value, complete)
	}
}

func TestYAMLMergeLookupMarksDepthLimitIncomplete(t *testing.T) {
	buildChain := func(depth int) *yaml.Node {
		node := &yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "plural"},
				{Kind: yaml.ScalarNode, Value: "widgets"},
			},
		}
		for i := 0; i < depth; i++ {
			node = &yaml.Node{
				Kind: yaml.MappingNode,
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode, Value: "<<", Tag: "!!merge"},
					{Kind: yaml.AliasNode, Alias: node},
				},
			}
		}
		return node
	}

	value, complete := yamlNodeValueWithMerges(buildChain(32), "plural", 100)
	if !complete || yamlNodeString(value) != "widgets" {
		t.Errorf("merge lookup at depth 32 = (%v, %t), want (widgets, true)", yamlNodeString(value), complete)
	}
	value, complete = yamlNodeValueWithMerges(buildChain(33), "plural", 100)
	if complete || value != nil {
		t.Errorf("merge lookup beyond depth limit = (%v, %t), want (nil, false)", yamlNodeString(value), complete)
	}
}

func TestKubebuilderMarkerSemicolonValues(t *testing.T) {
	values := parseKubebuilderMarker(`groups=apps;services.opendatahub.io,resources=deployments;auths,verbs=get`)
	if got := normalizeMarkerValues(values["groups"]); len(got) != 2 || got[1] != "services.opendatahub.io" {
		t.Fatalf("groups = %v, want [apps services.opendatahub.io]", got)
	}
	if got := normalizeMarkerValues(values["resources"]); len(got) != 2 || got[1] != "auths" {
		t.Fatalf("resources = %v, want [deployments auths]", got)
	}
}

func TestOwnDomainGroupHonorsExplicitRepositoryOwnership(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:       "widgets.example.openshift.io",
		Plural:      "widgets",
		OwnedByRepo: true,
	})
	if !inventory.isOwnDomainGroup("widgets.example.openshift.io") {
		t.Error("explicitly repository-owned OpenShift-suffix group should be audited")
	}
	if inventory.isOwnDomainGroup("route.openshift.io") {
		t.Error("unowned platform group should remain excluded")
	}
}

func TestOwnDomainGroupUsesRegistrableDomain(t *testing.T) {
	ownedGroup := "widgets.acme.co.uk"
	inventory := &rbacCRDInventory{
		ownDomains:  map[string]struct{}{apiGroupDomainSuffix(ownedGroup): {}},
		ownedGroups: map[string]struct{}{ownedGroup: {}},
	}
	if got := apiGroupDomainSuffix(ownedGroup); got != "acme.co.uk" {
		t.Fatalf("registrable domain = %q, want acme.co.uk", got)
	}
	if !inventory.isOwnDomainGroup("auths.acme.co.uk") {
		t.Error("a sibling API group in the owned registrable domain should be audited")
	}
	if inventory.isOwnDomainGroup("widgets.other.co.uk") || inventory.isOwnDomainGroup("co.uk") {
		t.Error("an unrelated group or public suffix must not inherit repository ownership")
	}
}

func TestGoAPICollectionKeepsExplicitListNamedResource(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=allowlists,scope=Namespaced
type AllowList struct{}

// +kubebuilder:object:root=true
type WidgetList struct {
	Items []Widget
}
`)
	writeAuditFile(t, root, "config/rbac/allow-list-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: allow-list-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [allowlists]
  verbs: [get]
`)

	inventory, artifacts, _ := collectRBACCRDAuditData(root)
	if !inventory.hasResource("widgets.example.com", "allowlists") {
		t.Fatal("the explicitly marked AllowList resource was not inventoried")
	}
	if inventory.hasResource("widgets.example.com", "widgetlists") {
		t.Error("the generated WidgetList wrapper should not be inventoried as a resource")
	}
	for _, finding := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
		if finding.Type == securityAnnotationRBACDeadAPIGroup && finding.Resource == "allowlists" {
			t.Errorf("valid AllowList RBAC rule reported as dead: %#v", finding)
		}
	}
}

func TestGoAPICollectionResolvesSchemeGroupVersionOutsideGroupversionFile(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/register.go", `package v1

var SchemeGroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1"}
`)
	writeAuditFile(t, root, "api/v1/group_name.go", `package v1

const GroupAlias = "widgets.example.com"
const GroupName = GroupAlias
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gizmos]
  verbs: [get]
`)

	inventory, artifacts, _ := collectRBACCRDAuditData(root)
	if !inventory.hasGroup("widgets.example.com") || !inventory.hasResource("widgets.example.com", "widgets") {
		t.Fatalf("Go group-version declaration was not resolved: %#v", inventory.crds)
	}
	foundDeadResource := false
	for _, finding := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
		if finding.Type == securityAnnotationRBACDeadAPIGroup && finding.Resource == "gizmos" {
			foundDeadResource = true
		}
	}
	if !foundDeadResource {
		t.Fatal("invalid RBAC resource was skipped for a group declared outside groupversion_info.go")
	}
}

func TestGoAPICollectionSkipsListWrapperWithAliasedItems(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}
`)
	writeAuditFile(t, root, "api/v1/widget_list.go", `package v1

type WidgetItems = []Widget

// +kubebuilder:object:root=true
type WidgetList struct {
	Items WidgetItems
}
`)

	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	collectGoAPIsForRBACAudit(root, inventory)
	if !inventory.hasResource("widgets.example.com", "widgets") {
		t.Fatal("Widget resource was not inventoried")
	}
	if inventory.hasResource("widgets.example.com", "widgetlists") {
		t.Error("WidgetList wrapper with aliased Items was inventoried as a CRD")
	}
}

func TestGoAPICollectionMarksImportedListItemsIncomplete(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/shared/items.go", `package shared

type WidgetItems []struct{}
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

import shared "example.com/shared"

// +kubebuilder:object:root=true
type WidgetList struct {
	Items shared.WidgetItems
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=allowlists,scope=Namespaced
type AllowList struct {
	Items shared.WidgetItems
}
`)

	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	collectGoAPIsForRBACAudit(root, inventory)
	if inventory.hasResource("widgets.example.com", "widgetlists") {
		t.Error("List type with an unresolved imported Items type was inventoried as a confirmed CRD")
	}
	if !inventory.hasResource("widgets.example.com", "allowlists") {
		t.Error("the explicitly marked AllowList resource was not inventoried")
	}
	foundIncomplete := false
	for _, incomplete := range inventory.incompleteFiles {
		if incomplete.Source == "api/v1/widget_types.go" &&
			strings.Contains(incomplete.Reason, "unresolved Items field type") {
			foundIncomplete = true
		}
	}
	if !foundIncomplete || !inventory.crdCoverageIncomplete {
		t.Errorf("unresolved List type coverage incomplete=%t, records=%#v",
			inventory.crdCoverageIncomplete, inventory.incompleteFiles)
	}
}

func TestCRDInventorySubresourcesUseHighestRank(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:  "widgets.example.com",
		Plural: "widgets",
		Rank:   3,
	})
	inventory.addCRD(auditedCRD{
		Group:        "widgets.example.com",
		Plural:       "widgets",
		Subresources: []string{"status"},
		Rank:         2,
	})
	if inventory.hasSubresource("widgets.example.com", "widgets", "status") {
		t.Error("lower-ranked subresource evidence must not override the authoritative CRD")
	}
}

func TestYAMLCRDSubresourcesResolveAliasesForServedVersions(t *testing.T) {
	var document yaml.Node
	source := `spec:
  versions:
  - name: v1alpha1
    served: false
    subresources: &status
      status: {}
  - name: v1
    served: true
    subresources: *status
  - name: v1beta1
    served: false
    subresources:
      scale: {}
`
	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatal(err)
	}
	subresources := yamlCRDSubresources(yamlNodeValue(document.Content[0], "spec"))
	if strings.Join(subresources, ",") != "status" {
		t.Errorf("CRD subresources = %v, want [status]", subresources)
	}
}

func TestYAMLCRDSubresourcesResolveMergeKeysForServedVersions(t *testing.T) {
	var document yaml.Node
	source := `spec:
  commonSubresources: &subresources
    status: {}
  versions:
  - name: v1
    served: true
    subresources:
      <<: *subresources
      scale: {}
`
	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatal(err)
	}
	subresources := yamlCRDSubresources(yamlNodeValue(document.Content[0], "spec"))
	if strings.Join(subresources, ",") != "status,scale" {
		t.Errorf("merged CRD subresources = %v, want [status scale]", subresources)
	}
}

func TestCRDInventoryMergesEqualRankSubresourcesDeterministically(t *testing.T) {
	definitions := []auditedCRD{
		{
			Group:        "widgets.example.com",
			Plural:       "widgets",
			Scope:        "Namespaced",
			Subresources: []string{"status"},
			Source:       "config/crd/z-widgets.yaml",
			Rank:         3,
		},
		{
			Group:        "widgets.example.com",
			Plural:       "widgets",
			Scope:        "Namespaced",
			Subresources: []string{"scale"},
			Source:       "config/crd/a-widgets.yaml",
			Rank:         3,
		},
	}
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		inventory := &rbacCRDInventory{
			groups:       make(map[string]struct{}),
			resources:    make(map[string]map[string]struct{}),
			subresources: make(map[string]map[string]map[string]struct{}),
			crds:         make(map[string]auditedCRD),
			ownDomains:   make(map[string]struct{}),
			ownedGroups:  make(map[string]struct{}),
		}
		for _, index := range order {
			inventory.addCRD(definitions[index])
		}
		crd := inventory.crds["widgets.example.com/widgets"]
		if crd.Source != "config/crd/a-widgets.yaml" {
			t.Errorf("selected source = %q, want config/crd/a-widgets.yaml", crd.Source)
		}
		if got := strings.Join(crd.Subresources, ","); got != "scale,status" {
			t.Errorf("merged subresources = %q, want scale,status", got)
		}
		for _, subresource := range []string{"scale", "status"} {
			if !inventory.hasSubresource("widgets.example.com", "widgets", subresource) {
				t.Errorf("missing merged %q subresource", subresource)
			}
		}
	}
}

func TestRepositoryCRDDefinitionDoesNotInheritPrefetchedSubresources(t *testing.T) {
	definitions := []auditedCRD{
		{
			Group:        "widgets.example.com",
			Plural:       "widgets",
			Subresources: []string{"status"},
			Source:       "prefetched-manifests/widgets.yaml",
			Rank:         3,
		},
		{
			Group:                "widgets.example.com",
			Plural:               "widgets",
			Source:               "config/crd/bases/widgets.example.com_widgets.yaml",
			Rank:                 3,
			OwnedByRepo:          true,
			RepositoryDefinition: true,
		},
	}
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		inventory := &rbacCRDInventory{
			groups:       make(map[string]struct{}),
			resources:    make(map[string]map[string]struct{}),
			subresources: make(map[string]map[string]map[string]struct{}),
			crds:         make(map[string]auditedCRD),
			ownDomains:   make(map[string]struct{}),
			ownedGroups:  make(map[string]struct{}),
		}
		for _, index := range order {
			inventory.addCRD(definitions[index])
		}
		crd := inventory.crds["widgets.example.com/widgets"]
		if crd.Source != "config/crd/bases/widgets.example.com_widgets.yaml" || !crd.OwnedByRepo {
			t.Errorf("selected CRD = %#v, want the repository definition", crd)
		}
		if inventory.hasSubresource("widgets.example.com", "widgets", "status") {
			t.Error("prefetched status subresource must not be merged into a repository CRD")
		}
	}
}

func TestCSVOwnershipEntryDoesNotValidateCRDPatch(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:       "widgets.example.com",
		Plural:      "widgets",
		Source:      "bundle/manifests/operator.csv.yaml",
		Rank:        1,
		OwnedByRepo: true,
	})
	ref := staleCRDPatchReference{
		Name:   "widgets.widgets.example.com",
		Source: "config/crd/patches/widgets.yaml",
		Line:   1,
	}
	if findings := evalStaleCRDPatchReferences(inventory, []staleCRDPatchReference{ref}); len(findings) != 1 {
		t.Fatalf("CSV-only patch findings = %d, want 1", len(findings))
	}
	inventory.addCRD(auditedCRD{
		Group:                "widgets.example.com",
		Plural:               "widgets",
		Source:               "config/crd/bases/widgets.example.com_widgets.yaml",
		Rank:                 3,
		OwnedByRepo:          true,
		RepositoryDefinition: true,
	})
	if findings := evalStaleCRDPatchReferences(inventory, []staleCRDPatchReference{ref}); len(findings) != 0 {
		t.Errorf("repository-defined patch findings = %#v, want none", findings)
	}
}

func TestKustomizeTargetNameSelectorMatchesRepositoryCRDName(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   map[string]struct{}{"example.com": {}},
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:                "example.com",
		Plural:               "widgetsxwidgets",
		Rank:                 3,
		OwnedByRepo:          true,
		RepositoryDefinition: true,
	})
	selector := staleCRDPatchReference{
		Name:     "widgets.widgets.example.com",
		Source:   "config/crd/Kustomization",
		Line:     10,
		Selector: true,
	}
	if findings := evalStaleCRDPatchReferences(inventory, []staleCRDPatchReference{selector}); len(findings) != 0 {
		t.Errorf("matching Kustomize selector findings = %#v, want none", findings)
	}
	literal := selector
	literal.Selector = false
	if findings := evalStaleCRDPatchReferences(inventory, []staleCRDPatchReference{literal}); len(findings) != 1 {
		t.Errorf("literal CRD patch findings = %#v, want one", findings)
	}
}

func TestKustomizeRegexSelectorsDoNotSuppressOtherAbsenceFindings(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [gizmos]
  verbs: [get]
`)
	writeAuditFile(t, root, "config/crd/Kustomization", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
patches:
- target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: .*
  patch: |-
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
      name: widgets.widgets.example.com
- target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: gadgets.*
  patch: |-
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
      name: gadgets.widgets.example.com
`)

	inventory, artifacts, patchRefs := collectRBACCRDAuditData(root)
	if inventory.crdCoverageIncomplete {
		t.Fatalf("valid regex selectors made CRD coverage incomplete: %#v", inventory.incompleteFiles)
	}
	if len(patchRefs) != 2 || !patchRefs[0].Selector || !patchRefs[1].Selector {
		t.Fatalf("Kustomize selectors = %#v, want two selector references", patchRefs)
	}
	var foundDeadResource, foundStalePatch, foundUnresolvedSelector bool
	for _, finding := range evalDeadRBACAPIGroups(root, inventory, artifacts) {
		if finding.Type == securityAnnotationRBACDeadAPIGroup && finding.Resource == "gizmos" {
			foundDeadResource = true
		}
	}
	for _, finding := range evalStaleCRDPatchReferences(inventory, patchRefs) {
		switch finding.Type {
		case securityAnnotationCRDStalePatchReference:
			foundStalePatch = true
		case securityAnnotationRBACCRDAuditIncomplete:
			foundUnresolvedSelector = true
		}
	}
	if !foundDeadResource || foundStalePatch || !foundUnresolvedSelector {
		t.Errorf("dead resource=%t stale selector=%t unresolved selector=%t",
			foundDeadResource, foundStalePatch, foundUnresolvedSelector)
	}
}

func TestKustomizeCRDPatchTargetWithoutKindMarksCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/patches/gadgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: gadgets.widgets.example.com
spec: {}
`)
	kustomization := "config/crd/Kustomization"
	writeAuditFile(t, root, kustomization, `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
patches:
- path: patches/gadgets.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    name: gadgets.widgets.example.com
`)

	inventory, _, patchRefs := collectRBACCRDAuditData(root)
	if len(patchRefs) != 0 {
		t.Fatalf("unresolved target was recorded as a literal patch reference: %#v", patchRefs)
	}
	if !inventory.crdCoverageIncomplete {
		t.Fatal("target without kind did not mark CRD coverage incomplete")
	}
	for _, incomplete := range inventory.incompleteFiles {
		if incomplete.Source == kustomization &&
			strings.Contains(incomplete.Reason, "omits kind") {
			return
		}
	}
	t.Fatalf("target without kind was not reported as unresolved: %#v", inventory.incompleteFiles)
}

func TestKustomizeRegexKindAndGroupTargetsMarkCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	for _, path := range []string{
		"config/crd/patches/kind-pattern.yaml",
		"config/crd/patches/group-pattern.yaml",
	} {
		writeAuditFile(t, root, path, `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: missing.widgets.example.com
spec: {}
`)
	}
	kustomization := "config/crd/Kustomization"
	writeAuditFile(t, root, kustomization, `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
patches:
- path: patches/kind-pattern.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: .*
    name: missing.widgets.example.com
- path: patches/group-pattern.yaml
  target:
    group: apiextensions.*
    version: v1
    kind: CustomResourceDefinition
    name: missing.widgets.example.com
`)

	inventory, _, patchRefs := collectRBACCRDAuditData(root)
	if !inventory.crdCoverageIncomplete {
		t.Fatalf("regex targets that can select CRDs did not mark coverage incomplete")
	}
	if len(patchRefs) != 0 {
		t.Fatalf("unresolved regex targets were recorded as complete patch references: %#v", patchRefs)
	}
	unresolvedTargets := 0
	for _, incomplete := range inventory.incompleteFiles {
		if incomplete.Source == kustomization &&
			strings.Contains(incomplete.Reason, "Kustomize CRD patch target") {
			unresolvedTargets++
		}
	}
	if unresolvedTargets != 2 {
		t.Errorf("unresolved regex target count = %d, records = %#v", unresolvedTargets, inventory.incompleteFiles)
	}
}

func TestKustomizeReferencesIdentifyCRDPatchesAndResourceDefinitions(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/auths.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: auths.services.platform.opendatahub.io
spec:
  group: services.platform.opendatahub.io
  scope: Namespaced
  names:
    plural: auths
    kind: Auth
  versions: []
`)
	writeAuditFile(t, root, "config/crd/patches/legacythings.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: legacythings.services.platform.opendatahub.io
spec:
  group: services.platform.opendatahub.io
  scope: Namespaced
  names:
    plural: legacythings
    kind: LegacyThing
  versions: []
`)
	writeAuditFile(t, root, "config/crd/stale-auth-patch.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: auths.services.opendatahub.io
spec:
  group: services.opendatahub.io
  scope: Namespaced
  names:
    plural: auths
    kind: Auth
  versions: []
`)
	writeAuditFile(t, root, "config/crd/Kustomization", `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- bases/auths.yaml
- patches/legacythings.yaml
patches:
- path: stale-auth-patch.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: auths.services.opendatahub.io
`)

	inventory, _, patchRefs := collectRBACCRDAuditData(root)
	if !inventory.hasRepositoryCRDDefinition("services.platform.opendatahub.io", "legacythings") {
		t.Errorf("a CRD file listed as a Kustomize resource must remain definition evidence: resource files=%#v patch files=%#v",
			inventory.kustomizeResourceFiles, inventory.kustomizePatchFiles)
	}
	if len(patchRefs) != 1 || patchRefs[0].Source != "config/crd/Kustomization" ||
		patchRefs[0].Name != "auths.services.opendatahub.io" || !patchRefs[0].Selector {
		t.Errorf("Kustomize-referenced CRD patches = %#v, want the stale auth patch", patchRefs)
	}
	annotations := evalRepositoryRBACCRDConsistency(root)
	stalePatchFindings := 0
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationCRDStalePatchReference {
			stalePatchFindings++
			if annotation.Source != "config/crd/Kustomization" {
				t.Errorf("stale patch source = %q", annotation.Source)
			}
		}
	}
	if stalePatchFindings != 1 {
		t.Errorf("stale patch findings = %d, want 1: %#v", stalePatchFindings, annotations)
	}
}

func TestKustomizeDirectoryResourceReferencesMarkContainedFiles(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "config/crd/Kustomization", `kind: Kustomization
resources:
- bases/
`)

	inventory, _, _ := collectRBACCRDAuditData(root)
	if inventory.crdCoverageIncomplete {
		t.Errorf("local directory resource made coverage incomplete: %#v", inventory.incompleteFiles)
	}
	if !inventory.kustomizeResourceFiles["config/crd/bases/widgets.yaml"] {
		t.Errorf("directory resource did not mark its CRD files: %#v", inventory.kustomizeResourceFiles)
	}
	if !inventory.hasRepositoryCRDDefinition("widgets.example.com", "widgets") {
		t.Errorf("directory resource CRD was not collected: %#v", inventory.crds)
	}
}

func TestRemoteKustomizeResourceReferenceMarksCoverageIncomplete(t *testing.T) {
	references := []struct {
		name  string
		value string
	}{
		{
			name:  "HTTPS URL",
			value: "https://github.com/example/remote-crds//config/crd/bases?ref=main",
		},
		{
			name:  "git protocol prefix",
			value: "git::git@github.com:example/remote-crds.git//config/crd/bases",
		},
		{
			name:  "query ref",
			value: "example.invalid/org/remote-crds.git//config/crd/bases?ref=v1",
		},
		{
			name:  "query version",
			value: "example.invalid/org/remote-crds.git//config/crd/bases?version=v1",
		},
	}
	for _, reference := range references {
		t.Run(reference.name, func(t *testing.T) {
			root := t.TempDir()
			writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
			writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)
			writeAuditFile(t, root, "config/crd/Kustomization", fmt.Sprintf(`kind: Kustomization
resources:
- %q
`, reference.value))

			annotations := evalRepositoryRBACCRDConsistency(root)
			foundIncomplete := false
			foundDead := false
			for _, annotation := range annotations {
				switch annotation.Type {
				case securityAnnotationRBACCRDAuditIncomplete:
					if annotation.Source == "config/crd/Kustomization" &&
						strings.Contains(annotation.Description, "resource reference could not be inspected") {
						foundIncomplete = true
					}
				case securityAnnotationRBACDeadAPIGroup:
					if len(annotation.APIGroups) == 1 && annotation.APIGroups[0] == "widgets.example.com" {
						foundDead = true
					}
				}
			}
			if !foundIncomplete || foundDead {
				t.Errorf("reference=%q incomplete=%t dead finding=%t: %#v",
					reference.value, foundIncomplete, foundDead, annotations)
			}
		})
	}
}

func TestKustomizeCRDTargetsOverridePatchBodiesAndSupportJSONAndInlinePatches(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "config/crd/bases/widgets.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  scope: Namespaced
  names:
    plural: widgets
    kind: Widget
  versions: []
`)
	writeAuditFile(t, root, "config/crd/patches/strategic.yaml", `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.widgets.example.com
spec:
  group: widgets.example.com
  names:
    plural: widgets
`)
	writeAuditFile(t, root, "config/crd/patches/json6902.json", `[{"op":"replace","path":"/spec/scope","value":"Namespaced"}]`)
	writeAuditFile(t, root, "config/crd/Kustomization", `kind: Kustomization
patchesStrategicMerge:
- |
  apiVersion: apiextensions.k8s.io/v1
  kind: CustomResourceDefinition
  metadata:
    name: archivedwidgets.widgets.example.com
  spec: {}
patches:
- path: patches/strategic.yaml
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: gadgets.widgets.example.com
- path: patches/json6902.json
  target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: legacywidgets.widgets.example.com
- target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: retiredwidgets.widgets.example.com
  patch: |-
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
      name: widgets.widgets.example.com
    spec: {}
`)

	inventory, _, patchRefs := collectRBACCRDAuditData(root)
	patchNames := make(map[string]bool)
	for _, reference := range patchRefs {
		patchNames[reference.Name] = true
		if reference.Source != "config/crd/Kustomization" {
			t.Errorf("targeted patch source = %q, want the Kustomization target line", reference.Source)
		}
	}
	for _, name := range []string{
		"gadgets.widgets.example.com",
		"legacywidgets.widgets.example.com",
		"retiredwidgets.widgets.example.com",
		"archivedwidgets.widgets.example.com",
	} {
		if !patchNames[name] {
			t.Errorf("missing explicit CRD target %q in %#v", name, patchRefs)
		}
	}
	if patchNames["widgets.widgets.example.com"] || len(patchRefs) != 4 {
		t.Errorf("patch body identity overrode explicit targets: %#v", patchRefs)
	}
	if !inventory.hasRepositoryCRDDefinition("widgets.example.com", "widgets") ||
		inventory.hasRepositoryCRDDefinition("widgets.example.com", "gadgets") {
		t.Errorf("patch body inventory mismatch: %#v", inventory.crds)
	}
	annotations := evalRepositoryRBACCRDConsistency(root)
	staleCount := 0
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationCRDStalePatchReference {
			staleCount++
		}
	}
	if staleCount != 4 {
		t.Errorf("stale explicit and inline target findings = %d, want 4: %#v", staleCount, annotations)
	}
}

func TestRBACWildcardSubresourceMatching(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:        "widgets.example.com",
		Plural:       "widgets",
		Subresources: []string{"status"},
	})
	if hasRBACResource(inventory, "widgets.example.com", "widgets/*") {
		t.Error("widgets/* must not match widgets/status")
	}
	if !hasRBACResource(inventory, "widgets.example.com", "*/status") {
		t.Error("*/status should match a declared status subresource")
	}
	if !hasRBACResource(inventory, "widgets.example.com", "*") {
		t.Error("* should match a resource wildcard")
	}
}

func TestCSVOnlyCRDSubresourceEvidenceIsIncomplete(t *testing.T) {
	group := "widgets.example.com"
	tests := []struct {
		name                  string
		crd                   auditedCRD
		resource              string
		wantDead              bool
		wantIncompleteFinding bool
	}{
		{
			name:     "csv-only status evidence",
			resource: "widgets/status",
			crd: auditedCRD{
				Group:       group,
				Plural:      "widgets",
				Rank:        1,
				OwnedByRepo: true,
			},
			wantIncompleteFinding: true,
		},
		{
			name:     "csv-only scale evidence",
			resource: "widgets/scale",
			crd: auditedCRD{
				Group:       group,
				Plural:      "widgets",
				Rank:        1,
				OwnedByRepo: true,
			},
			wantIncompleteFinding: true,
		},
		{
			name:     "repository definition without status",
			resource: "widgets/status",
			crd: auditedCRD{
				Group:                group,
				Plural:               "widgets",
				Rank:                 3,
				OwnedByRepo:          true,
				RepositoryDefinition: true,
				SubresourcesKnown:    true,
			},
			wantDead: true,
		},
		{
			name:     "repository definition without scale",
			resource: "widgets/scale",
			crd: auditedCRD{
				Group:                group,
				Plural:               "widgets",
				Rank:                 3,
				OwnedByRepo:          true,
				RepositoryDefinition: true,
				SubresourcesKnown:    true,
			},
			wantDead: true,
		},
		{
			name:     "repository definition with status",
			resource: "widgets/status",
			crd: auditedCRD{
				Group:                group,
				Plural:               "widgets",
				Subresources:         []string{"status"},
				SubresourcesKnown:    true,
				Rank:                 3,
				OwnedByRepo:          true,
				RepositoryDefinition: true,
			},
		},
		{
			name:     "repository definition with scale",
			resource: "widgets/scale",
			crd: auditedCRD{
				Group:                group,
				Plural:               "widgets",
				Subresources:         []string{"scale"},
				SubresourcesKnown:    true,
				Rank:                 3,
				OwnedByRepo:          true,
				RepositoryDefinition: true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			inventory := &rbacCRDInventory{
				groups:       make(map[string]struct{}),
				resources:    make(map[string]map[string]struct{}),
				subresources: make(map[string]map[string]map[string]struct{}),
				crds:         make(map[string]auditedCRD),
				ownDomains:   make(map[string]struct{}),
				ownedGroups:  make(map[string]struct{}),
			}
			inventory.addCRD(test.crd)
			artifacts := []auditedRBACArtifact{{
				Source: "config/rbac/widget-reader.yaml",
				Rules: []auditedRBACRule{{
					APIGroups: []string{group},
					Resources: []string{test.resource},
				}},
			}}

			var foundDead, foundIncomplete bool
			for _, finding := range evalDeadRBACAPIGroups("", inventory, artifacts) {
				if finding.Type == securityAnnotationRBACDeadAPIGroup {
					foundDead = true
				}
				if finding.Type == securityAnnotationRBACCRDAuditIncomplete &&
					strings.Contains(finding.Description, "subresource presence could not be confirmed") {
					foundIncomplete = true
				}
			}
			if foundDead != test.wantDead || foundIncomplete != test.wantIncompleteFinding {
				t.Errorf("dead finding=%t incomplete subresource finding=%t, want %t/%t",
					foundDead, foundIncomplete, test.wantDead, test.wantIncompleteFinding)
			}
		})
	}
}

func TestRBACAPIContextExpandsWildcardGroups(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{Group: "widgets.example.com", Plural: "widgets", OwnedByRepo: true})
	inventory.addCRD(auditedCRD{Group: "widgets.vendor.example", Plural: "widgets"})
	artifacts := []auditedRBACArtifact{{
		Rules: []auditedRBACRule{{APIGroups: []string{"*"}, Resources: []string{"widgets"}}},
	}}
	resources := inventory.apiResources(artifacts, nil)
	groups := map[string]bool{}
	for _, resource := range resources {
		groups[resource.Group] = true
	}
	if !groups["widgets.example.com"] || !groups["widgets.vendor.example"] || groups["*"] {
		t.Errorf("wildcard group inventory = %#v", resources)
	}
}

func TestRBACAPIContextMatchesSubresourceForWildcardGroups(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:        "widgets.example.com",
		Plural:       "widgets",
		Subresources: []string{"status"},
	})
	inventory.addCRD(auditedCRD{Group: "widgets.vendor.example", Plural: "widgets"})
	artifacts := []auditedRBACArtifact{{
		Rules: []auditedRBACRule{{
			APIGroups: []string{"*"},
			Resources: []string{"widgets/status"},
		}},
	}}

	resources := inventory.apiResources(artifacts, nil)
	if len(resources) != 1 || resources[0].Group != "widgets.example.com" ||
		resources[0].Plural != "widgets" {
		t.Errorf("wildcard-group subresource inventory = %#v, want only widgets.example.com/widgets", resources)
	}
}

func TestRBACAPIContextDoesNotMatchUndeclaredSubresourceInFallback(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   map[string]struct{}{"example.com": {}},
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{
		Group:       "widgets.example.com",
		Plural:      "widgets",
		OwnedByRepo: true,
	})
	artifacts := []auditedRBACArtifact{{
		Rules: []auditedRBACRule{{
			APIGroups: []string{"widgtes.example.com"},
			Resources: []string{"widgets/status"},
		}},
	}}

	if resources := inventory.apiResources(artifacts, nil); len(resources) != 0 {
		t.Errorf("context for undeclared subresource = %#v, want no matched API resources", resources)
	}
}

func TestRBACAPIContextExpandsSubresourceWildcardsToConcreteCRDs(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	inventory.addCRD(auditedCRD{Group: "widgets.example.com", Plural: "widgets", Subresources: []string{"status"}})
	inventory.addCRD(auditedCRD{Group: "widgets.example.com", Plural: "gadgets", Subresources: []string{"scale"}})
	inventory.addCRD(auditedCRD{Group: "widgets.vendor.example", Plural: "widgets", Subresources: []string{"status"}})

	for _, test := range []struct {
		group string
		want  map[string]bool
	}{
		{group: "widgets.example.com", want: map[string]bool{"widgets.example.com/widgets": true}},
		{group: "*", want: map[string]bool{
			"widgets.example.com/widgets":    true,
			"widgets.vendor.example/widgets": true,
		}},
	} {
		artifacts := []auditedRBACArtifact{{
			Rules: []auditedRBACRule{{APIGroups: []string{test.group}, Resources: []string{"*/status"}}},
		}}
		resources := inventory.apiResources(artifacts, nil)
		got := make(map[string]bool, len(resources))
		for _, resource := range resources {
			if resource.Plural == "" {
				t.Errorf("wildcard subresource produced an empty CRD entry: %#v", resource)
			}
			got[resource.Group+"/"+resource.Plural] = true
		}
		if len(got) != len(test.want) {
			t.Errorf("group %q subresource inventory = %#v, want %#v", test.group, got, test.want)
			continue
		}
		for key := range test.want {
			if !got[key] {
				t.Errorf("group %q subresource inventory missing %q: %#v", test.group, key, got)
			}
		}
	}
}

func TestGoResourceMarkerDoesNotLeakToNeighboringTypes(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
type Widget struct{}

type WidgetSpec struct{}
`)

	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	collectGoAPIsForRBACAudit(root, inventory)
	if !inventory.hasResource("widgets.example.com", "widgets") {
		t.Error("marked Widget type should derive the widgets plural")
	}
	if inventory.hasResource("widgets.example.com", "widgetspecs") {
		t.Error("unmarked neighboring WidgetSpec type must not become a CRD")
	}
}

func TestGoAPISourceParseFailureMarksCRDCoverageIncomplete(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
type Widget struct {
`)
	writeAuditFile(t, root, "config/rbac/widget-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundIncomplete := false
	foundDead := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			annotation.Source == "api/v1/widget_types.go" {
			foundIncomplete = true
		}
		if annotation.Type == securityAnnotationRBACDeadAPIGroup {
			foundDead = true
		}
	}
	if !foundIncomplete || foundDead {
		t.Errorf("Go API parse coverage incomplete=%t dead finding=%t: %#v", foundIncomplete, foundDead, annotations)
	}
}

func TestGoTypeWithoutExplicitPluralDoesNotProduceDefinitiveAbsence(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/people/v1/groupversion_info.go", `// +groupName=people.example.com
package v1
`)
	writeAuditFile(t, root, "api/people/v1/person_types.go", `package v1

// +kubebuilder:object:root=true
type Person struct{}
`)
	writeAuditFile(t, root, "config/rbac/people-reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: people-reader
rules:
- apiGroups: [people.example.com]
  resources: [people]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundIncomplete := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			strings.Contains(annotation.Description, "people") {
			t.Errorf("inferred Go plural produced a definitive absence finding: %#v", annotation)
		}
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			strings.Contains(annotation.Description, "inferred plural") {
			foundIncomplete = true
		}
	}
	if !foundIncomplete {
		t.Errorf("missing incomplete-audit warning for inferred Go plural: %#v", annotations)
	}
}

func TestUnrelatedInferredPluralDoesNotSuppressKnownSubresourceAbsence(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widgets,scope=Namespaced
type Widget struct{}

// +kubebuilder:object:root=true
type Person struct{}
`)
	writeAuditFile(t, root, "config/rbac/reader.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: reader
rules:
- apiGroups: [widgets.example.com]
  resources: [widgets/status]
  verbs: [get]
- apiGroups: [widgets.example.com]
  resources: [people]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundKnownMissingSubresource := false
	foundUncertainPeoplePlural := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			annotation.Resource == "widgets/status" {
			foundKnownMissingSubresource = true
		}
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			strings.Contains(annotation.Description, "inferred plural") {
			if strings.Contains(annotation.Description, "unknown resource(s): [people]") {
				foundUncertainPeoplePlural = true
			}
			if strings.Contains(annotation.Description, "widgets/status") {
				t.Errorf("known missing subresource was classified as uncertain: %#v", annotation)
			}
		}
	}
	if !foundKnownMissingSubresource || !foundUncertainPeoplePlural {
		t.Errorf("known missing subresource=%t uncertain people plural=%t: %#v",
			foundKnownMissingSubresource, foundUncertainPeoplePlural, annotations)
	}
}

func TestInferredGoPluralMakesStaleCRDPatchUncertain(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/people/v1/groupversion_info.go", `// +groupName=people.example.com
package v1
`)
	writeAuditFile(t, root, "api/people/v1/person_types.go", `package v1

// +kubebuilder:object:root=true
type Person struct{}
`)
	writeAuditFile(t, root, "config/crd/Kustomization", `kind: Kustomization
patches:
- target:
    group: apiextensions.k8s.io
    version: v1
    kind: CustomResourceDefinition
    name: people.people.example.com
  patch: |-
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
      name: people.people.example.com
    spec: {}
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	foundIncomplete := false
	foundStale := false
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationCRDStalePatchReference {
			foundStale = true
		}
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete &&
			annotation.Source == "config/crd/Kustomization" &&
			strings.Contains(annotation.Description, "inferred plural") {
			foundIncomplete = true
		}
	}
	if !foundIncomplete || foundStale {
		t.Errorf("inferred patch incomplete=%t stale finding=%t: %#v", foundIncomplete, foundStale, annotations)
	}
}

func TestAuthoritativeCRDReplacesInferredPluralRegardlessOfOrder(t *testing.T) {
	definitions := []auditedCRD{
		{
			Group:                "people.example.com",
			Plural:               "persons",
			Kind:                 "Person",
			Subresources:         []string{"status"},
			SubresourcesKnown:    true,
			Rank:                 2,
			OwnedByRepo:          true,
			RepositoryDefinition: true,
			PluralInferred:       true,
		},
		{
			Group:                "people.example.com",
			Plural:               "people",
			Kind:                 "Person",
			SubresourcesKnown:    true,
			Rank:                 3,
			OwnedByRepo:          true,
			RepositoryDefinition: true,
		},
	}
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		inventory := &rbacCRDInventory{
			groups:       make(map[string]struct{}),
			resources:    make(map[string]map[string]struct{}),
			subresources: make(map[string]map[string]map[string]struct{}),
			crds:         make(map[string]auditedCRD),
			ownDomains:   make(map[string]struct{}),
			ownedGroups:  make(map[string]struct{}),
		}
		for _, index := range order {
			inventory.addCRD(definitions[index])
		}
		if !inventory.hasResource("people.example.com", "people") ||
			inventory.hasResource("people.example.com", "persons") {
			t.Errorf("resource inventory for insertion order %v = %#v",
				order, inventory.resources["people.example.com"])
		}
		if _, exists := inventory.crds["people.example.com/persons"]; exists {
			t.Errorf("inferred CRD retained for insertion order %v: %#v", order, inventory.crds)
		}
		if inventory.hasUncertainInferredPlural("people.example.com") {
			t.Errorf("inferred plural uncertainty retained for insertion order %v", order)
		}
		if inventory.hasSubresource("people.example.com", "people", "status") {
			t.Errorf("lower-ranked inferred subresource overrode the authoritative CRD for order %v", order)
		}
	}
}

func TestGoCRDInferredPluralMergesEqualRankSubresourcesRegardlessOfOrder(t *testing.T) {
	definitions := []auditedCRD{
		{
			Group:                "widgets.example.com",
			Plural:               "widgetses",
			Kind:                 "Widget",
			Subresources:         []string{"status"},
			SubresourcesKnown:    true,
			Rank:                 2,
			OwnedByRepo:          true,
			RepositoryDefinition: true,
			PluralInferred:       true,
		},
		{
			Group:                "widgets.example.com",
			Plural:               "widgets",
			Kind:                 "Widget",
			SubresourcesKnown:    true,
			Rank:                 2,
			OwnedByRepo:          true,
			RepositoryDefinition: true,
		},
	}
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		inventory := &rbacCRDInventory{
			groups:       make(map[string]struct{}),
			resources:    make(map[string]map[string]struct{}),
			subresources: make(map[string]map[string]map[string]struct{}),
			crds:         make(map[string]auditedCRD),
			ownDomains:   make(map[string]struct{}),
			ownedGroups:  make(map[string]struct{}),
		}
		for _, index := range order {
			inventory.addCRD(definitions[index])
		}
		if !inventory.hasResource("widgets.example.com", "widgets") ||
			inventory.hasResource("widgets.example.com", "widgetses") {
			t.Errorf("resource inventory for insertion order %v = %#v",
				order, inventory.resources["widgets.example.com"])
		}
		if !inventory.hasSubresource("widgets.example.com", "widgets", "status") {
			t.Errorf("status subresource lost for insertion order %v: %#v", order, inventory.crds)
		}
		if inventory.hasUncertainInferredPlural("widgets.example.com") {
			t.Errorf("inferred plural uncertainty retained for insertion order %v", order)
		}
	}
}

func TestGoAPICollectionWithoutAPIDirectoryIsComplete(t *testing.T) {
	root := t.TempDir()
	annotations := evalRepositoryRBACCRDConsistency(root)
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACCRDAuditIncomplete {
			t.Errorf("repository without an api directory should not be incomplete: %#v", annotation)
		}
	}
}

func TestRuntimeTemplateSeverityRequiresGoEmbedUse(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
	writeAuditFile(t, root, "api/v1/widget_types.go", `package v1

// +kubebuilder:object:root=true
type Widget struct{}
`)
	writeAuditFile(t, root, "internal/controller/widgets/resources/widget-role.tmpl.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-role
rules:
- apiGroups: [wodgets.example.com]
  resources: [widgets]
  verbs: [get]
`)

	annotations := evalRepositoryRBACCRDConsistency(root)
	for _, annotation := range annotations {
		if annotation.Type == securityAnnotationRBACDeadAPIGroup &&
			annotation.Source == "internal/controller/widgets/resources/widget-role.tmpl.yaml" {
			if annotation.Severity != "medium" ||
				!strings.Contains(annotation.Description, "go:embed/runtime use was not verified") {
				t.Errorf("unverified runtime template finding = %#v", annotation)
			}
			return
		}
	}
	t.Fatal("missing dead API group finding for runtime template candidate")
}

func TestParseGoEmbedPatternsPreservesQuotedSpaces(t *testing.T) {
	patterns := parseGoEmbedPatterns(`resources/*.yaml "my dir/file.tmpl.yaml" "all:other dir/*" all:resources`)
	want := []goEmbedPattern{
		{Path: "resources/*.yaml"},
		{Path: "my dir/file.tmpl.yaml"},
		{Path: "other dir/*", IncludeHidden: true},
		{Path: "resources", IncludeHidden: true},
	}
	if len(patterns) != len(want) {
		t.Fatalf("embed patterns = %v, want %v", patterns, want)
	}
	for i := range want {
		if patterns[i] != want[i] {
			t.Fatalf("embed patterns = %v, want %v", patterns, want)
		}
	}
}

func TestGoEmbedAllIncludesHiddenDirectoriesAndTestdata(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{
		"_internal/hidden.yaml", "testdata/sample.yaml", "regular.yaml",
		".draft.yaml", "_draft.yaml", ".hidden/hidden.yaml",
	} {
		fullPath := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("content"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	ordinary := make(map[string]bool)
	for _, path := range goEmbedFiles(root, false) {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		ordinary[filepath.ToSlash(relative)] = true
	}
	if ordinary["_internal/hidden.yaml"] || ordinary[".draft.yaml"] || ordinary["_draft.yaml"] ||
		ordinary[".hidden/hidden.yaml"] || !ordinary["testdata/sample.yaml"] || !ordinary["regular.yaml"] {
		t.Errorf("ordinary directory embed files = %#v", ordinary)
	}

	all := make(map[string]bool)
	for _, path := range goEmbedFiles(root, true) {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		all[filepath.ToSlash(relative)] = true
	}
	if !all["_internal/hidden.yaml"] || !all[".draft.yaml"] || !all["_draft.yaml"] ||
		!all[".hidden/hidden.yaml"] || !all["testdata/sample.yaml"] || !all["regular.yaml"] {
		t.Errorf("all: directory embed files = %#v", all)
	}
	if files := goEmbedFiles(filepath.Join(root, "_draft.yaml"), false); len(files) != 1 {
		t.Errorf("explicit hidden file embed matches = %v, want the direct match", files)
	}
}

func TestGoFileUsesEmbeddedResourceRequiresReadOrDataUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roles.go")
	pathConstant := "resources/_internal/widget-role.tmpl.yaml"
	diagnostic := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func logRolePath() {
	log.Printf("%v %s", resourcesFS, widgetRolePath)
}
`
	if goFileUsesEmbeddedResource(path, diagnostic, "resourcesFS", "widgetRolePath", pathConstant, false) {
		t.Error("logging the embedded filesystem and path must not count as reading the resource")
	}

	read := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func readRole() {
	_, _ = resourcesFS.ReadFile(widgetRolePath)
	log.Printf("read completed")
}
`
	if !goFileUsesEmbeddedResource(path, read, "resourcesFS", "widgetRolePath", pathConstant, false) {
		t.Error("a ReadFile call on the embedded filesystem should count as runtime use")
	}

	templateRegistration := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
type TemplateInfo struct {
	FS embed.FS
	Path string
}
var registered = []TemplateInfo{{FS: resourcesFS, Path: widgetRolePath}}
`
	if !goFileUsesEmbeddedResource(path, templateRegistration, "resourcesFS", "widgetRolePath", pathConstant, false) {
		t.Error("an FS/path pair registered as a TemplateInfo should count as runtime use")
	}

	diagnosticComposite := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
type DebugFields struct {
	FS embed.FS
	Path string
}
var debugFields = DebugFields{FS: resourcesFS, Path: widgetRolePath}
`
	if goFileUsesEmbeddedResource(path, diagnosticComposite, "resourcesFS", "widgetRolePath", pathConstant, false) {
		t.Error("a generic diagnostic composite literal must not count as runtime template use")
	}

	directValue := `package auth
import _ "embed"
//go:embed resources/widget-role.tmpl.yaml
var roleYAML []byte
func parseRole() {
	_ = yaml.Unmarshal([]byte(roleYAML), &role)
}
`
	directDiagnostic := `package auth
import _ "embed"
//go:embed resources/widget-role.tmpl.yaml
var roleYAML []byte
func logRole() {
	log.Printf("%s %v", string(roleYAML), []byte(roleYAML))
}
`
	if goFileUsesEmbeddedResource(path, directDiagnostic, "roleYAML", "", "resources/widget-role.tmpl.yaml", true) {
		t.Error("logging conversions of the directly embedded value must not count as runtime use")
	}
	if !goFileUsesEmbeddedResource(path, directValue, "roleYAML", "", "resources/widget-role.tmpl.yaml", true) {
		t.Error("consuming a directly embedded YAML value should count as runtime use")
	}

	nestedDiagnostic := `package auth
import _ "embed"
import "fmt"
//go:embed resources/widget-role.tmpl.yaml
var roleYAML []byte
func applyRole(data []byte) error {
	return nil
}
func failRole() error {
	return fmt.Errorf("apply failed: %w", applyRole(roleYAML))
}
`
	if !goFileUsesEmbeddedResource(path, nestedDiagnostic, "roleYAML", "", "resources/widget-role.tmpl.yaml", true) {
		t.Error("a runtime call nested inside a diagnostic call should count as use")
	}
}

func TestGoEmbedRuntimeDetectionResolvesPackageValueAliases(t *testing.T) {
	root := t.TempDir()
	embeddedPath := "internal/controller/widgets/resources/widget-role.tmpl.yaml"
	writeAuditFile(t, root, embeddedPath, `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widget-reader
`)
	writeAuditFile(t, root, "internal/controller/widgets/roles.go", `package widgets

import (
	_ "embed"
	"gopkg.in/yaml.v3"
)

//go:embed resources/widget-role.tmpl.yaml
var roleYAML RoleContent

var role interface{}

func applyRole() {
	_ = yaml.Unmarshal(roleYAML, &role)
}
`)
	writeAuditFile(t, root, "internal/controller/widgets/role_types.go", `package widgets

type RoleBytes []byte
type RoleContent = (RoleBytes)
`)

	used := collectGoEmbeddedRuntimeRBACPaths(root, []string{embeddedPath})
	if !used[embeddedPath] {
		t.Errorf("embedded resource was not recognized through named byte-slice aliases: %#v", used)
	}
}

func TestGoEmbedFSRequiresFileSpecificEvidence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roles.go")
	source := `package auth
import "embed"
//go:embed resources
var resourcesFS embed.FS
func readRole() {
	_, _ = resourcesFS.ReadFile("resources/used.yaml")
}
`
	if goFileUsesEmbeddedResource(path, source, "resourcesFS", "", "resources/unused.yaml", false) {
		t.Error("reading one embed.FS path must not mark a different resource as used")
	}
	if !goFileUsesEmbeddedResource(path, source, "resourcesFS", "", "resources/used.yaml", false) {
		t.Error("a direct embed.FS path literal should count as file-specific use")
	}

	multiPathParseFS := `package auth
import "embed"
//go:embed resources
var resourcesFS embed.FS
func parseRoles() {
	_, _ = template.ParseFS(resourcesFS, "resources/used.yaml", "resources/other.yaml")
}
`
	if !goFileUsesEmbeddedResource(
		path, multiPathParseFS, "resourcesFS", "", "resources/used.yaml", false) {
		t.Error("a matching ParseFS path should remain recognized when later sibling paths do not match")
	}
}

func TestEmbeddedResourceConstantSupportsTypedDeclarations(t *testing.T) {
	source := `package auth
const rolePath string = "resources/role.yaml"
`
	if got := embeddedResourceConstant(source, "resources/role.yaml"); got != "rolePath" {
		t.Errorf("typed path constant = %q, want rolePath", got)
	}
}

func TestEmbeddedResourceConstantsCollectsEveryMatch(t *testing.T) {
	source := `package auth
const oldRolePath string = "resources/role.yaml"
const rolePath = "resources/role.yaml"
`
	constants := embeddedResourceConstants([]string{"paths.go"}, map[string]string{"paths.go": source}, "resources/role.yaml")
	if strings.Join(constants, ",") != "oldRolePath,rolePath" {
		t.Errorf("matching path constants = %v, want [oldRolePath rolePath]", constants)
	}
}

func TestEmbeddedRuntimeResolvesPackageBindingsAcrossFiles(t *testing.T) {
	root := t.TempDir()
	base := "internal/controller/services/auth"
	writeAuditFile(t, root, base+"/embed.go", `package auth
import "embed"
//go:embed resources
var resourcesFS embed.FS
`)
	writeAuditFile(t, root, base+"/paths.go", `package auth
const oldRolePath string = "resources/widget-role.tmpl.yaml"
const rolePath string = "resources/widget-role.tmpl.yaml"
`)
	writeAuditFile(t, root, base+"/resources/widget-role.tmpl.yaml", "kind: ClusterRole\n")
	candidate := filepath.ToSlash(filepath.Join(base, "resources/widget-role.tmpl.yaml"))

	writeAuditFile(t, root, base+"/apply.go", `package auth
import "embed"
func apply(resourcesFS embed.FS) {
	_, _ = resourcesFS.ReadFile(rolePath)
}
`)
	if used := collectGoEmbeddedRuntimeRBACPaths(root, []string{candidate})[candidate]; used {
		t.Error("a shadowed filesystem parameter must not count as an embedded runtime read")
	}

	writeAuditFile(t, root, base+"/apply.go", `package auth
func apply() {
	_, _ = resourcesFS.ReadFile(rolePath)
}
`)
	if used := collectGoEmbeddedRuntimeRBACPaths(root, []string{candidate})[candidate]; !used {
		t.Error("a package-level embedded filesystem and path constant across files should count as runtime use")
	}
}

func TestCollectGoEmbeddedRuntimeRBACPathsIncludesAllHiddenDirectory(t *testing.T) {
	root := t.TempDir()
	source := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func readRole() {
	_, _ = resourcesFS.ReadFile(widgetRolePath)
}
`
	writeAuditFile(t, root, "internal/controller/widgets/roles.go", source)
	writeAuditFile(t, root, "internal/controller/widgets/resources/_internal/widget-role.tmpl.yaml", "kind: ClusterRole\n")

	path := "internal/controller/widgets/resources/_internal/widget-role.tmpl.yaml"
	if !collectGoEmbeddedRuntimeRBACPaths(root, []string{path})[path] {
		t.Error("all: embed should include resources in hidden directories")
	}
}

func TestAuthsStatusRulesFromTemplateCollectsEveryMatch(t *testing.T) {
	root := t.TempDir()
	writeAuditFile(t, root, "role.tmpl.yaml", `apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: auth-viewer
rules:
- apiGroups: [services.platform.opendatahub.io]
  resources: [auths/status]
  verbs: [get]
- apiGroups: [services.platform.opendatahub.io]
  resources: [auths/status]
  verbs: [list]
`)
	rules := authsStatusRulesFromTemplate(t, filepath.Join(root, "role.tmpl.yaml"))
	if len(rules) != 2 {
		t.Fatalf("auths/status source rules = %d, want 2: %#v", len(rules), rules)
	}
	for _, rule := range rules {
		if len(rule.Groups) != 1 || rule.Groups[0] != "services.platform.opendatahub.io" ||
			len(rule.GroupLines) != 1 || rule.GroupLines[0] <= 0 {
			t.Errorf("auths/status source rule = %#v", rule)
		}
	}
}

func TestEvalOpendatahubOperatorMainFixture(t *testing.T) {
	root := os.Getenv("OPENDATAHUB_OPERATOR_PATH")
	if root == "" {
		t.Skip("OPENDATAHUB_OPERATOR_PATH is not set")
	}
	mainTemplatePath := filepath.Join(root, "internal/controller/services/auth/resources/data-science-admingroup-role.tmpl.yaml")
	info, err := os.Stat(mainTemplatePath)
	if err != nil {
		t.Fatalf("configured OPENDATAHUB_OPERATOR_PATH %q does not contain the main runtime template: %v", root, err)
	}
	if info.IsDir() {
		t.Fatalf("configured OPENDATAHUB_OPERATOR_PATH %q resolves the main runtime template to a directory", root)
	}
	annotations := evalRepositoryRBACCRDConsistency(root)
	_, artifacts, _ := collectRBACCRDAuditData(root)
	expectedAuthsStatusRules := authsStatusRulesFromTemplate(t, mainTemplatePath)
	var collectedAuthsStatusRules []authsStatusSourceRule
	expectedRuntimeAuthsDead := false
	expectedRuntimeAuthsValid := false
	expectedDeadLines := make(map[int]int)
	for _, rule := range expectedAuthsStatusRules {
		for index, group := range rule.Groups {
			if group == "services.opendatahub.io" {
				expectedRuntimeAuthsDead = true
				if index < len(rule.GroupLines) {
					expectedDeadLines[rule.GroupLines[index]]++
				}
			}
			expectedRuntimeAuthsValid = expectedRuntimeAuthsValid || group == "services.platform.opendatahub.io"
		}
	}
	for _, artifact := range artifacts {
		if !strings.HasSuffix(artifact.Source, "data-science-admingroup-role.tmpl.yaml") {
			continue
		}
		for _, rule := range artifact.Rules {
			hasAuthsStatus := false
			for _, resource := range rule.Resources {
				if resource == "auths/status" {
					hasAuthsStatus = true
					break
				}
			}
			if !hasAuthsStatus {
				continue
			}
			collectedAuthsStatusRules = append(collectedAuthsStatusRules, authsStatusSourceRule{
				Groups:     append([]string(nil), rule.APIGroups...),
				GroupLines: append([]int(nil), rule.APIGroupsLine...),
			})
		}
	}
	foundDashboardFalsePositive := false
	foundViewerRole := false
	foundEditorRole := false
	foundPatchReference := false
	runtimeTemplateDeadCount := 0
	var runtimeTemplateDeadFindings []string
	runtimeTemplateDeadCounts := make(map[int]int)
	runtimeAuthsDeadCounts := make(map[int]int)
	servicesAuthPatchCount := 0
	var incompleteSources []string
	platformGroups := map[string]bool{
		"": true, "apps": true, "batch": true, "route.openshift.io": true,
		"console.openshift.io": true, "template.openshift.io": true,
		"serving.kserve.io": true, "nim.opendatahub.io": true,
		"monitoring.coreos.com": true, "kubeflow.org": true, "kueue.x-k8s.io": true,
		"dashboard.opendatahub.io": true,
	}
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			source := filepath.ToSlash(annotation.Source)
			if strings.HasSuffix(source, "data-science-admingroup-role.tmpl.yaml") {
				runtimeTemplateDeadCount++
				runtimeTemplateDeadCounts[annotation.Line]++
				runtimeTemplateDeadFindings = append(runtimeTemplateDeadFindings, annotation.Description)
				if strings.Contains(annotation.Description, "Declared apiGroup: services.opendatahub.io; resources: [auths/status]") {
					runtimeAuthsDeadCounts[annotation.Line]++
					if annotation.Severity != "high" {
						t.Errorf("runtime auths/status finding severity = %q, want high: %#v", annotation.Severity, annotation)
					}
					if !strings.Contains(annotation.Description, "Closest valid API group: services.platform.opendatahub.io") {
						t.Errorf("runtime auths/status group suggestion missing: %#v", annotation)
					}
				}
			}
			if strings.Contains(source, "services_auth_viewer_role.yaml") &&
				strings.Contains(annotation.Description, "services.opendatahub.io") {
				foundViewerRole = true
			}
			if strings.Contains(source, "services_auth_editor_role.yaml") &&
				strings.Contains(annotation.Description, "services.opendatahub.io") {
				foundEditorRole = true
			}
			if len(annotation.APIGroups) == 1 && annotation.APIGroups[0] == "opendatahub.io" &&
				annotation.Resource == "odhdashboardconfigs" {
				foundDashboardFalsePositive = true
			}
			for _, group := range annotation.APIGroups {
				if platformGroups[group] {
					t.Errorf("platform/external API group %q was reported: %s", group, annotation.Description)
				}
			}
		case securityAnnotationCRDStalePatchReference:
			if strings.Contains(annotation.Source, "config/crd/patches/") &&
				strings.Contains(annotation.Source, "_in_services_auths.yaml") {
				foundPatchReference = true
				servicesAuthPatchCount++
			}
		case securityAnnotationRBACCRDAuditIncomplete:
			incompleteSources = append(incompleteSources, annotation.Source+": "+annotation.Description)
		}
	}
	if expectedRuntimeAuthsDead && expectedRuntimeAuthsValid {
		t.Error("template fixture declares auths/status under both the dead and valid API groups")
	}
	if len(collectedAuthsStatusRules) != len(expectedAuthsStatusRules) {
		t.Errorf("collected auths/status rules = %v, want source rules %v", collectedAuthsStatusRules, expectedAuthsStatusRules)
	} else {
		for index := range expectedAuthsStatusRules {
			if strings.Join(collectedAuthsStatusRules[index].Groups, ",") != strings.Join(expectedAuthsStatusRules[index].Groups, ",") ||
				fmt.Sprint(collectedAuthsStatusRules[index].GroupLines) != fmt.Sprint(expectedAuthsStatusRules[index].GroupLines) {
				t.Errorf("collected auths/status rule %d = %v, want source rule %v",
					index, collectedAuthsStatusRules[index], expectedAuthsStatusRules[index])
			}
		}
	}
	if expectedRuntimeAuthsDead != (len(runtimeAuthsDeadCounts) > 0) {
		t.Errorf("runtime auths/status finding lines = %v, want dead=%t; incomplete YAML files: %v",
			runtimeAuthsDeadCounts, expectedRuntimeAuthsDead, incompleteSources)
	}
	expectedRuntimeTemplateDeadCount := 0
	for line, expected := range expectedDeadLines {
		expectedRuntimeTemplateDeadCount += expected
		if got := runtimeAuthsDeadCounts[line]; got != expected {
			t.Errorf("runtime auths/status findings at line %d = %d, want %d", line, got, expected)
		}
		if got := runtimeTemplateDeadCounts[line]; got != expected {
			t.Errorf("runtime template findings at expected line %d = %d, want %d", line, got, expected)
		}
	}
	for line, got := range runtimeAuthsDeadCounts {
		if expected := expectedDeadLines[line]; got != expected {
			t.Errorf("runtime auths/status findings at line %d = %d, want %d", line, got, expected)
		}
	}
	for line, got := range runtimeTemplateDeadCounts {
		if expected := expectedDeadLines[line]; got != expected {
			t.Errorf("runtime template findings at line %d = %d, want %d", line, got, expected)
		}
	}
	if runtimeTemplateDeadCount != expectedRuntimeTemplateDeadCount {
		t.Errorf("runtime template dead-rule findings = %d, want %d: findings=%v expected lines=%v actual counts=%v",
			runtimeTemplateDeadCount, expectedRuntimeTemplateDeadCount, runtimeTemplateDeadFindings, expectedDeadLines,
			runtimeTemplateDeadCounts)
	}
	if foundDashboardFalsePositive {
		t.Error("opendatahub.io/odhdashboardconfigs is valid and must not be reported")
	}
	if !foundViewerRole || !foundEditorRole {
		t.Errorf("dead config roles not both reported: viewer=%t editor=%t", foundViewerRole, foundEditorRole)
	}
	if !foundPatchReference {
		t.Error("missing stale Kustomize CRD patch finding")
	}
	if servicesAuthPatchCount != 2 {
		t.Errorf("stale services auth patch findings = %d, want 2", servicesAuthPatchCount)
	}
}

func writeAuditFile(t *testing.T, root, relativePath, content string) {
	t.Helper()
	path := filepath.Join(root, relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

type authsStatusSourceRule struct {
	Groups     []string
	GroupLines []int
}

func authsStatusRulesFromTemplate(t *testing.T, path string) []authsStatusSourceRule {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(stripGoTemplateDirectives(string(data))), &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Content) == 0 {
		return nil
	}
	root := document.Content[0]
	rulesNode := sourceYAMLValue(root, "rules")
	if rulesNode == nil || rulesNode.Kind != yaml.SequenceNode {
		return nil
	}
	var matching []authsStatusSourceRule
	for _, rule := range rulesNode.Content {
		resourcesNode := sourceYAMLValue(rule, "resources")
		hasAuthStatus := false
		if resourcesNode != nil && resourcesNode.Kind == yaml.SequenceNode {
			for _, resource := range resourcesNode.Content {
				if resource.Value == "auths/status" {
					hasAuthStatus = true
					break
				}
			}
		}
		if !hasAuthStatus {
			continue
		}
		groupsNode := sourceYAMLValue(rule, "apiGroups")
		if groupsNode == nil || groupsNode.Kind != yaml.SequenceNode || len(groupsNode.Content) == 0 {
			matching = append(matching, authsStatusSourceRule{})
			continue
		}
		sourceRule := authsStatusSourceRule{}
		for _, group := range groupsNode.Content {
			sourceRule.Groups = append(sourceRule.Groups, group.Value)
			sourceRule.GroupLines = append(sourceRule.GroupLines, group.Line)
		}
		matching = append(matching, sourceRule)
	}
	return matching
}

func sourceYAMLValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
