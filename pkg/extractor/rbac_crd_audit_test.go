package extractor

import (
	"fmt"
	"go/parser"
	"io/fs"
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
	writeAuditFile(t, root, "config/crd/kustomization.yaml", `apiVersion: kustomize.config.k8s.io/v1beta1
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
	docs, _, complete := parseRBACAuditYAML(path)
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
	docs, _, complete := parseRBACAuditYAML(path)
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
	coverageFindings := 0
	var coverageSources []string
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			deadFindings++
		case securityAnnotationRBACCRDAuditIncomplete:
			coverageFindings++
			coverageSources = append(coverageSources, annotation.Source)
			if annotation.Source != "config/crd/bases/widgets.yaml" {
				t.Errorf("incomplete coverage source = %q", annotation.Source)
			}
		}
	}
	if deadFindings != 0 || coverageFindings != 1 {
		t.Errorf("findings: dead=%d incomplete=%d sources=%v, want dead=0 incomplete=1", deadFindings, coverageFindings, coverageSources)
	}
}

func TestYAMLDirectoryWalkFailureMarksAuditCoverageIncomplete(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing-repository")
	annotations := evalRepositoryRBACCRDConsistency(root)
	incomplete := 0
	dead := 0
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACCRDAuditIncomplete:
			incomplete++
		case securityAnnotationRBACDeadAPIGroup:
			dead++
		}
	}
	if incomplete != 1 || dead != 0 {
		t.Errorf("walk-failure findings: incomplete=%d dead=%d, want incomplete=1 dead=0: %#v",
			incomplete, dead, annotations)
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

func TestYAMLMergeLookupDepthAndCycleMarkAuditCoverageIncomplete(t *testing.T) {
	depthNode := &yaml.Node{Kind: yaml.MappingNode}
	for i := 0; i <= maxRBACAuditYAMLMergeDepth; i++ {
		depthNode = &yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "<<"},
				{Kind: yaml.AliasNode, Alias: depthNode},
			},
		}
	}
	cycleNode := &yaml.Node{Kind: yaml.MappingNode}
	cycleNode.Content = []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "<<"},
		{Kind: yaml.AliasNode, Alias: cycleNode},
	}

	for _, test := range []struct {
		name string
		node *yaml.Node
	}{
		{name: "depth limit", node: depthNode},
		{name: "cycle", node: cycleNode},
	} {
		t.Run(test.name, func(t *testing.T) {
			traversal := &yamlAuditTraversal{}
			if value := yamlNodeValue(test.node, "missing", traversal); value != nil {
				t.Errorf("lookup value = %#v, want nil", value)
			}
			if !traversal.incomplete {
				t.Error("bounded merge lookup should mark audit traversal incomplete")
			}
		})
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
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	ownedGroup := "widgets.example.co.uk"
	inventory.ownedGroups[ownedGroup] = struct{}{}
	inventory.ownDomains[apiGroupRegistrableDomain(ownedGroup)] = struct{}{}

	if !inventory.isOwnDomainGroup("other.example.co.uk") {
		t.Error("API group under the repository's registrable domain should be audited")
	}
	if inventory.isOwnDomainGroup("other.co.uk") {
		t.Error("an unrelated domain sharing only the public suffix must not be audited")
	}
}

func TestOwnDomainGroupExcludesKnownOpenDataHubOperandGroups(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   map[string]struct{}{"opendatahub.io": {}},
		ownedGroups:  make(map[string]struct{}),
	}
	for _, group := range []string{"opendatahub.io", "dashboard.opendatahub.io", "nim.opendatahub.io"} {
		if inventory.isOwnDomainGroup(group) {
			t.Errorf("external operand API group %q should not inherit repository ownership", group)
		}
	}
	if !inventory.isOwnDomainGroup("services.opendatahub.io") {
		t.Error("service API group under the repository domain should remain audited")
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

func TestYAMLCRDSubresourcesResolveMergedKeysForServedVersions(t *testing.T) {
	var document yaml.Node
	source := `spec:
  baseSubresources: &base
    status: {}
  versions:
  - name: v1
    served: true
    subresources:
      <<: *base
      scale: {}
`
	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatal(err)
	}
	traversal := &yamlAuditTraversal{}
	subresources := yamlCRDSubresources(yamlNodeValue(document.Content[0], "spec", traversal), traversal)
	got := make(map[string]bool, len(subresources))
	for _, subresource := range subresources {
		got[subresource] = true
	}
	if len(got) != 2 || !got["status"] || !got["scale"] || got["<<"] {
		t.Errorf("CRD subresources = %v, want inherited status and scale keys", subresources)
	}
	if traversal.incomplete {
		t.Error("valid merged subresource mapping should have complete coverage")
	}
}

func TestYAMLCRDSubresourceMergeBoundsMarkCoverageIncomplete(t *testing.T) {
	depthNode := &yaml.Node{Kind: yaml.MappingNode}
	for i := 0; i <= maxRBACAuditYAMLMergeDepth; i++ {
		depthNode = &yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "<<", Tag: "!!merge"},
				{Kind: yaml.AliasNode, Alias: depthNode},
			},
		}
	}
	cycleNode := &yaml.Node{Kind: yaml.MappingNode}
	cycleNode.Content = []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "<<", Tag: "!!merge"},
		{Kind: yaml.AliasNode, Alias: cycleNode},
	}

	for _, test := range []struct {
		name string
		node *yaml.Node
	}{
		{name: "depth limit", node: depthNode},
		{name: "cycle", node: cycleNode},
	} {
		t.Run(test.name, func(t *testing.T) {
			version := &yaml.Node{
				Kind: yaml.MappingNode,
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode, Value: "served"},
					{Kind: yaml.ScalarNode, Value: "true"},
					{Kind: yaml.ScalarNode, Value: "subresources"},
					test.node,
				},
			}
			spec := &yaml.Node{
				Kind: yaml.MappingNode,
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode, Value: "versions"},
					{Kind: yaml.SequenceNode, Content: []*yaml.Node{version}},
				},
			}
			traversal := &yamlAuditTraversal{}
			yamlCRDSubresources(spec, traversal)
			if !traversal.incomplete {
				t.Error("bounded subresource merge should mark audit traversal incomplete")
			}
		})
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

func TestGoAPIAuditErrorsMarkCoverageIncomplete(t *testing.T) {
	for _, mode := range []string{"walk", "read", "parse"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			typePath := filepath.Join(root, "api", "v1", "widget_types.go")
			writeAuditFile(t, root, "api/v1/groupversion_info.go", `// +groupName=widgets.example.com
package v1
`)
			typeSource := `package v1

// +kubebuilder:object:root=true
type Widget struct{}
`
			if mode == "parse" {
				typeSource += "type Broken struct {\n"
			}
			writeAuditFile(t, root, "api/v1/widget_types.go", typeSource)

			walkDir := filepath.WalkDir
			readFile := os.ReadFile
			switch mode {
			case "walk":
				walkDir = func(root string, walkFn fs.WalkDirFunc) error {
					return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
						if path == typePath && walkErr == nil {
							return walkFn(path, nil, fs.ErrPermission)
						}
						return walkFn(path, entry, walkErr)
					})
				}
			case "read":
				readFile = func(path string) ([]byte, error) {
					if path == typePath {
						return nil, fs.ErrPermission
					}
					return os.ReadFile(path)
				}
			}

			inventory := &rbacCRDInventory{
				groups:       make(map[string]struct{}),
				resources:    make(map[string]map[string]struct{}),
				subresources: make(map[string]map[string]map[string]struct{}),
				crds:         make(map[string]auditedCRD),
				ownDomains:   make(map[string]struct{}),
				ownedGroups:  make(map[string]struct{}),
			}
			collectGoAPIsForRBACAuditWith(root, inventory, walkDir, readFile)
			if !inventory.crdCoverageIncomplete {
				t.Fatal("Go API source failure did not mark CRD coverage incomplete")
			}
			if len(inventory.incompleteFiles) != 1 {
				t.Fatalf("incomplete files = %#v, want one source", inventory.incompleteFiles)
			}
			incomplete := inventory.incompleteFiles[0]
			if incomplete.Source != "api/v1/widget_types.go" ||
				!incomplete.CRDDefinitions || !incomplete.SuppressAbsenceChecks {
				t.Errorf("incomplete source = %#v", incomplete)
			}
			findings := evalDeadRBACAPIGroups(root, inventory, []auditedRBACArtifact{{
				Rules: []auditedRBACRule{{
					APIGroups: []string{"widgets.example.com"},
					Resources: []string{"widgets"},
				}},
			}})
			if len(findings) != 0 {
				t.Errorf("absence findings = %#v, want none while Go API coverage is incomplete", findings)
			}
		})
	}
}

func TestGoAPIAuditWithoutAPIRootIsComplete(t *testing.T) {
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	collectGoAPIsForRBACAudit(t.TempDir(), inventory)
	if inventory.crdCoverageIncomplete || len(inventory.incompleteFiles) != 0 {
		t.Errorf("missing optional api directory marked incomplete: %#v", inventory.incompleteFiles)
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
	patterns := parseGoEmbedPatterns(`resources/*.yaml "my dir/file.tmpl.yaml" all:"other dir/*"`)
	want := []goEmbedPattern{
		{Path: "resources/*.yaml"},
		{Path: "my dir/file.tmpl.yaml"},
		{Path: "other dir/*", IncludeHidden: true},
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
	for _, path := range []string{"_internal/hidden.yaml", "testdata/sample.yaml", "regular.yaml"} {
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
	if ordinary["_internal/hidden.yaml"] || !ordinary["testdata/sample.yaml"] || !ordinary["regular.yaml"] {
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
	if !all["_internal/hidden.yaml"] || !all["testdata/sample.yaml"] || !all["regular.yaml"] {
		t.Errorf("all: directory embed files = %#v", all)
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
	if goFileUsesEmbeddedResource(path, diagnostic, "resourcesFS", "widgetRolePath", pathConstant) {
		t.Error("logging the embedded filesystem and path must not count as reading the resource")
	}

	read := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func readRole() {
	_, _ = resourcesFS.ReadFile(widgetRolePath)
}
`
	if !goFileUsesEmbeddedResource(path, read, "resourcesFS", "widgetRolePath", pathConstant) {
		t.Error("a ReadFile call on the embedded filesystem should count as runtime use")
	}

	pathExpression, err := parser.ParseExpr(`[]string{widgetRolePath, "unrelated.yaml"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !goNodeReferencesEmbeddedPath(nil, pathExpression, "widgetRolePath", pathConstant) {
		t.Error("a later unrelated string must not clear an earlier embedded-path match")
	}

	readThenCall := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func readRole() {
	_, _ = resourcesFS.ReadFile(widgetRolePath)
	log.Printf("finished")
}
`
	if !goFileUsesEmbeddedResource(path, readThenCall, "resourcesFS", "widgetRolePath", pathConstant) {
		t.Error("a later unrelated call must not clear an earlier embedded-resource read")
	}

	readThenComposite := `package auth
import "embed"
//go:embed all:resources
var resourcesFS embed.FS
const widgetRolePath = "resources/_internal/widget-role.tmpl.yaml"
func readRole() {
	_, _ = resourcesFS.ReadFile(widgetRolePath)
	_ = struct{}{}
}
`
	if !goFileUsesEmbeddedResource(path, readThenComposite, "resourcesFS", "widgetRolePath", pathConstant) {
		t.Error("a later unrelated composite literal must not clear an earlier embedded-resource read")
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
	if !goFileUsesEmbeddedResource(path, templateRegistration, "resourcesFS", "widgetRolePath", pathConstant) {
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
	if goFileUsesEmbeddedResource(path, diagnosticComposite, "resourcesFS", "widgetRolePath", pathConstant) {
		t.Error("a generic diagnostic composite literal must not count as runtime template use")
	}

	directValue := `package auth
import _ "embed"
//go:embed resources/widget-role.tmpl.yaml
var roleYAML []byte
func parseRole() {
	_ = yaml.Unmarshal(roleYAML, &role)
}
`
	directDiagnostic := `package auth
import _ "embed"
//go:embed resources/widget-role.tmpl.yaml
var roleYAML []byte
func logRole() {
	log.Printf("%s", roleYAML)
}
`
	if goFileUsesEmbeddedResource(path, directDiagnostic, "roleYAML", "", "resources/widget-role.tmpl.yaml") {
		t.Error("logging the directly embedded value must not count as runtime use")
	}
	if !goFileUsesEmbeddedResource(path, directValue, "roleYAML", "", "resources/widget-role.tmpl.yaml") {
		t.Error("consuming a directly embedded YAML value should count as runtime use")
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
	if _, err := os.Stat(mainTemplatePath); err != nil {
		t.Skip("fixture does not contain the opendatahub-operator main runtime template")
	}
	annotations := evalRepositoryRBACCRDConsistency(root)
	_, artifacts, _ := collectRBACCRDAuditData(root)
	expectedAuthsStatusRules := authsStatusRulesFromTemplate(t, mainTemplatePath)
	var collectedAuthsStatusRules []authsStatusSourceRule
	expectedRuntimeAuthsDead := false
	expectedRuntimeAuthsValid := false
	expectedDeadLines := make(map[int]bool)
	for _, rule := range expectedAuthsStatusRules {
		for index, group := range rule.Groups {
			if group == "services.opendatahub.io" {
				expectedRuntimeAuthsDead = true
				if index < len(rule.GroupLines) {
					expectedDeadLines[rule.GroupLines[index]] = true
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
	foundRuntimeAuthsDead := false
	foundViewerRole := false
	foundEditorRole := false
	foundPatchReference := false
	runtimeTemplateDeadCount := 0
	var runtimeTemplateDeadFindings []string
	var runtimeTemplateDeadLines []int
	servicesAuthPatchCount := 0
	var incompleteSources []string
	platformGroups := map[string]bool{
		"": true, "apps": true, "batch": true, "route.openshift.io": true,
		"console.openshift.io": true, "template.openshift.io": true,
		"serving.kserve.io": true, "nim.opendatahub.io": true,
		"monitoring.coreos.com": true, "kubeflow.org": true, "kueue.x-k8s.io": true,
	}
	for _, annotation := range annotations {
		switch annotation.Type {
		case securityAnnotationRBACDeadAPIGroup:
			source := filepath.ToSlash(annotation.Source)
			if strings.HasSuffix(source, "data-science-admingroup-role.tmpl.yaml") {
				runtimeTemplateDeadCount++
				runtimeTemplateDeadFindings = append(runtimeTemplateDeadFindings, annotation.Description)
				runtimeTemplateDeadLines = append(runtimeTemplateDeadLines, annotation.Line)
			}
			if strings.HasSuffix(source, "data-science-admingroup-role.tmpl.yaml") &&
				strings.Contains(annotation.Description, "Declared apiGroup: services.opendatahub.io; resources: [auths/status]") &&
				strings.Contains(annotation.Description, "Closest valid API group: services.platform.opendatahub.io") &&
				annotation.Severity == "high" && expectedDeadLines[annotation.Line] {
				foundRuntimeAuthsDead = true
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
	if expectedRuntimeAuthsDead != foundRuntimeAuthsDead {
		t.Errorf("runtime auths/status finding = %t, want dead=%t; incomplete YAML files: %v",
			foundRuntimeAuthsDead, expectedRuntimeAuthsDead, incompleteSources)
	}
	expectedRuntimeTemplateDeadCount := len(expectedDeadLines)
	if runtimeTemplateDeadCount != expectedRuntimeTemplateDeadCount {
		t.Errorf("runtime template dead-rule findings = %d, want %d: lines=%v findings=%v expected lines=%v",
			runtimeTemplateDeadCount, expectedRuntimeTemplateDeadCount, runtimeTemplateDeadLines, runtimeTemplateDeadFindings, expectedDeadLines)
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
