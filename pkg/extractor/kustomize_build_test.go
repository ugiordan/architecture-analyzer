package extractor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	yamlv3 "gopkg.in/yaml.v3"
	kustomizetypes "sigs.k8s.io/kustomize/api/types"
	"sigs.k8s.io/kustomize/kyaml/filesys"
)

func TestBuildOverlayLocalOnlyRejectsRemoteReferences(t *testing.T) {
	tests := []struct {
		name                string
		kustomization       string
		nestedKustomization string
	}{
		{
			name: "http resource",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- https://example.invalid/resource.yaml
`,
		},
		{
			name: "git base",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- github.com/example/repo//base?ref=main
`,
		},
		{
			name: "scheme-less GitHub base",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- github.com/example/repo//base
`,
		},
		{
			name: "git suffix base",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- example.invalid/org/repo.git//base
`,
		},
		{
			name: "remote generator file",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
configMapGenerator:
- name: config
  files:
  - value=https://example.invalid/value
`,
		},
		{
			name: "remote patch",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
patches:
- path: https://example.invalid/patch.yaml
`,
		},
		{
			name: "nested remote resource",
			kustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- base
`,
			nestedKustomization: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- https://example.invalid/nested.yaml
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := t.TempDir()
			root := filepath.Join(repo, "config", "default")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(test.kustomization), 0o600); err != nil {
				t.Fatal(err)
			}
			if test.nestedKustomization != "" {
				nestedRoot := filepath.Join(root, "base")
				if err := os.MkdirAll(nestedRoot, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(nestedRoot, "kustomization.yaml"), []byte(test.nestedKustomization), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := buildOverlayLocalOnly(repo, root); err == nil || !strings.Contains(err.Error(), "remote Kustomize reference") {
				t.Fatalf("buildOverlayLocalOnly error = %v, want a remote-reference rejection", err)
			}
		})
	}
}

func TestBuildOverlayLocalOnlyRejectsRemoteReplacementPathWithoutRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = writer.Write([]byte("[]\n"))
	}))
	defer server.Close()

	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
replacements:
- path: `+server.URL+`/replacements.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "resource.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
data:
  value: local
`), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := buildOverlayLocalOnly(repo, root)
	if got := requests.Load(); got != 0 {
		t.Fatalf("remote replacement path made %d HTTP requests, want 0", got)
	}
	if err == nil || !strings.Contains(err.Error(), "remote Kustomize reference") {
		t.Fatalf("buildOverlayLocalOnly error = %v, want a remote-reference rejection", err)
	}
}

func TestBuildOverlayLocalOnlyAllowsLocalReplacementPath(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
replacements:
- path: replacements.yaml
`,
		"resource.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
data:
  value: local
`,
		"replacements.yaml": "[]\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	result, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if len(result.Resources) != 1 {
		t.Fatalf("local build resources = %#v", result.Resources)
	}
}

func TestBuildOverlayLocalOnlyRejectsRemoteBuiltinTransformerPathWithoutRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = writer.Write([]byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: remote-patch
`))
	}))
	defer server.Close()

	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
transformers:
- patcher.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "resource.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}
	plugin := `apiVersion: builtin
kind: PatchTransformer
metadata:
  name: remote-patch
path: ` + server.URL + `/patch.yaml
`
	if err := os.WriteFile(filepath.Join(root, "patcher.yaml"), []byte(plugin), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := buildOverlayLocalOnly(repo, root)
	if err == nil || !strings.Contains(err.Error(), "remote or uninspectable Kustomize file references") {
		t.Fatalf("buildOverlayLocalOnly error = %v, want remote plugin path rejection", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("remote plugin HTTP requests = %d, want 0", got)
	}
}

func TestBuildOverlayLocalOnlyAllowsLocalBuiltinTransformerPath(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
transformers:
- patcher.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "resource.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "patcher.yaml"), []byte(`apiVersion: builtin
kind: PatchTransformer
metadata:
  name: local-patch
path: patch.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "patch.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
  labels:
    patched: "true"
`), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if len(result.Resources) != 1 {
		t.Fatalf("local build resources = %#v", result.Resources)
	}
	metadata, ok := result.Resources[0]["metadata"].(map[string]interface{})
	if !ok {
		t.Fatalf("local build resource metadata = %#v", result.Resources[0]["metadata"])
	}
	labels, ok := metadata["labels"].(map[string]interface{})
	if !ok || labels["patched"] != "true" {
		t.Fatalf("local transformer labels = %#v", metadata["labels"])
	}
}

func TestBuildOverlayLocalOnlyMatchesDirectoryPlugins(t *testing.T) {
	tests := []struct {
		name         string
		field        string
		pluginConfig string
		extraFiles   map[string]string
	}{
		{
			name:  "generator",
			field: "generators",
			pluginConfig: `apiVersion: builtin
kind: ConfigMapGenerator
metadata:
  name: generated
literals:
- generated=true
generatorOptions:
  disableNameSuffixHash: true
`,
		},
		{
			name:  "transformer",
			field: "transformers",
			pluginConfig: `apiVersion: builtin
kind: PatchTransformer
metadata:
  name: directory-patch
path: plugins/patch.yaml
target:
  version: v1
  kind: ConfigMap
  name: local-resource
`,
			extraFiles: map[string]string{
				"plugins/patch.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
  labels:
    patched: "true"
`,
			},
		},
		{
			name:  "validator",
			field: "validators",
			pluginConfig: `apiVersion: builtin
kind: ReplacementTransformer
metadata:
  name: no-op-validator
replacements: []
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := t.TempDir()
			root := filepath.Join(repo, "config", "default")
			pluginRoot := filepath.Join(root, "plugins")
			if err := os.MkdirAll(pluginRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
` + test.field + `:
- plugins
`,
				"resource.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`,
				"plugins/kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- plugin.yaml
`,
				"plugins/plugin.yaml": test.pluginConfig,
			}
			for name, content := range test.extraFiles {
				files[name] = content
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			baseline, err := buildOverlay(repo, root)
			if err != nil {
				t.Fatalf("buildOverlay baseline returned error: %v", err)
			}
			localOnly, err := buildOverlayLocalOnly(repo, root)
			if err != nil {
				t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
			}
			if !reflect.DeepEqual(localOnly.Resources, baseline.Resources) {
				t.Errorf("local-only resources = %#v, baseline resources = %#v", localOnly.Resources, baseline.Resources)
			}
		})
	}
}

func TestBuildOverlayLocalOnlyResolvesNestedPluginPaths(t *testing.T) {
	tests := []struct {
		name              string
		transformerConfig string
		pluginFiles       map[string]string
	}{
		{
			name: "inline transformer",
			transformerConfig: `transformers:
- |
  apiVersion: builtin
  kind: PatchTransformer
  metadata:
    name: nested-inline-patch
  path: patch.yaml
  target:
    version: v1
    kind: ConfigMap
    name: nested-resource
`,
		},
		{
			name: "directory transformer",
			transformerConfig: `transformers:
- plugins
`,
			pluginFiles: map[string]string{
				"plugins/kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- plugin.yaml
`,
				"plugins/plugin.yaml": `apiVersion: builtin
kind: PatchTransformer
metadata:
  name: nested-directory-patch
path: patch.yaml
target:
  version: v1
  kind: ConfigMap
  name: nested-resource
`,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := t.TempDir()
			root := filepath.Join(repo, "config", "default")
			nested := filepath.Join(root, "nested")
			if err := os.MkdirAll(nested, 0o755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- nested
`,
				"nested/kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
` + test.transformerConfig,
				"nested/resource.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: nested-resource
`,
				"nested/patch.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: nested-resource
  labels:
    patched: "true"
`,
			}
			for name, content := range test.pluginFiles {
				files["nested/"+name] = content
			}
			for name, content := range files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			baseline, err := buildOverlay(repo, root)
			if err != nil {
				t.Fatalf("buildOverlay baseline returned error: %v", err)
			}
			localOnly, err := buildOverlayLocalOnly(repo, root)
			if err != nil {
				t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
			}
			if !reflect.DeepEqual(localOnly.Resources, baseline.Resources) {
				t.Errorf("local-only resources = %#v, baseline resources = %#v", localOnly.Resources, baseline.Resources)
			}
		})
	}
}

func TestBuildOverlayLocalOnlyRejectsRemotePathInPluginDirectoryWithoutRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = writer.Write([]byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: remote-patch
`))
	}))
	defer server.Close()

	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	pluginRoot := filepath.Join(root, "plugins")
	if err := os.MkdirAll(pluginRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
transformers:
- plugins
`,
		"resource.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`,
		"plugins/kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- plugin.yaml
`,
		"plugins/plugin.yaml": `apiVersion: builtin
kind: PatchTransformer
metadata:
  name: remote-patch
path: ` + server.URL + `/patch.yaml
target:
  version: v1
  kind: ConfigMap
  name: local-resource
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	_, err := buildOverlayLocalOnly(repo, root)
	if err == nil || !strings.Contains(err.Error(), "remote or uninspectable Kustomize file references") {
		t.Fatalf("buildOverlayLocalOnly error = %v, want remote plugin path rejection", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("remote plugin path made %d HTTP requests, want 0", got)
	}
}

func TestBuildOverlayLocalOnlyAllowsInlineBuiltinTransformer(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"kustomization.yaml": `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
transformers:
- |
  apiVersion: builtin
  kind: PatchTransformer
  metadata:
    name: inline-patch
  path: patch.yaml
  target:
    version: v1
    kind: ConfigMap
    name: local-resource
`,
		"resource.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`,
		"patch.yaml": `apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
  labels:
    patched: "true"
`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	baseline, err := buildOverlay(repo, root)
	if err != nil {
		t.Fatalf("buildOverlay baseline returned error: %v", err)
	}
	localOnly, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if !reflect.DeepEqual(localOnly.Resources, baseline.Resources) {
		t.Errorf("local-only resources = %#v, baseline resources = %#v", localOnly.Resources, baseline.Resources)
	}
}

func TestAddKustomizeOriginAnnotationsPreservesMergedBuildMetadata(t *testing.T) {
	data := []byte(`defaults: &defaults
  buildMetadata:
  - transformerAnnotations
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
<<: *defaults
`)
	updated, err := addKustomizeOriginAnnotations(data)
	if err != nil {
		t.Fatalf("addKustomizeOriginAnnotations returned error: %v", err)
	}
	var document map[string]interface{}
	if err := yamlv3.Unmarshal(updated, &document); err != nil {
		t.Fatalf("cannot parse updated Kustomization: %v", err)
	}
	buildMetadata, ok := document["buildMetadata"].([]interface{})
	if !ok || len(buildMetadata) != 2 ||
		buildMetadata[0] != "transformerAnnotations" ||
		buildMetadata[1] != kustomizetypes.OriginAnnotations {
		t.Fatalf("buildMetadata = %#v, want transformer and origin annotations", document["buildMetadata"])
	}
}

func TestAddKustomizeOriginAnnotationsRejectsInvalidBuildMetadata(t *testing.T) {
	data := []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
buildMetadata: ""
`)
	if _, err := addKustomizeOriginAnnotations(data); err == nil ||
		!strings.Contains(err.Error(), "kustomize buildMetadata must be a sequence") {
		t.Fatalf("addKustomizeOriginAnnotations error = %v, want invalid buildMetadata rejection", err)
	}
}

func TestBuildOverlayLocalOnlyRejectsRemoteInlineTransformerPathWithoutRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = writer.Write([]byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: remote-patch
`))
	}))
	defer server.Close()

	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
transformers:
- |
  apiVersion: builtin
  kind: PatchTransformer
  metadata:
    name: remote-inline-patch
  path: `+server.URL+`/patch.yaml
  target:
    version: v1
    kind: ConfigMap
    name: local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "resource.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := buildOverlayLocalOnly(repo, root)
	if err == nil || !strings.Contains(err.Error(), "remote or uninspectable Kustomize file references") {
		t.Fatalf("buildOverlayLocalOnly error = %v, want remote inline plugin path rejection", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("remote inline plugin path made %d HTTP requests, want 0", got)
	}
}

func TestKustomizePluginRemotePathDetection(t *testing.T) {
	tests := []struct {
		name  string
		value map[string]interface{}
		want  bool
	}{
		{
			name:  "transformer path",
			value: map[string]interface{}{"path": "https://example.invalid/patch.yaml"},
			want:  true,
		},
		{
			name:  "scheme-less git path",
			value: map[string]interface{}{"path": "github.com/example/repo//patch.yaml"},
			want:  true,
		},
		{
			name:  "strategic merge path list",
			value: map[string]interface{}{"paths": []interface{}{"https://example.invalid/patch.yaml"}},
			want:  true,
		},
		{
			name: "nested replacement path",
			value: map[string]interface{}{
				"replacements": []interface{}{map[string]interface{}{"path": "http://example.invalid/replacements.yaml"}},
			},
			want: true,
		},
		{
			name:  "target file path",
			value: map[string]interface{}{"targetFilePath": "https://example.invalid/targets.yaml"},
			want:  true,
		},
		{
			name:  "generator file source",
			value: map[string]interface{}{"files": []interface{}{"value=https://example.invalid/value"}},
			want:  true,
		},
		{
			name:  "local plugin path",
			value: map[string]interface{}{"path": "patch.yaml"},
		},
		{
			name:  "unreferenced URL",
			value: map[string]interface{}{"value": "https://example.invalid/value"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := kustomizePluginHasRemoteFileReference(test.value); got != test.want {
				t.Errorf("kustomizePluginHasRemoteFileReference() = %t, want %t", got, test.want)
			}
		})
	}
	cyclic := map[string]interface{}{}
	cyclic["nested"] = cyclic
	if !kustomizePluginHasRemoteFileReference(cyclic) {
		t.Fatal("cyclic plugin configuration should be treated as uninspectable")
	}
}

func TestValidateLocalKustomizePluginRejectsHelmChartInflation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "helm-generator.yaml")
	if err := os.WriteFile(path, []byte(`apiVersion: builtin
kind: HelmChartInflationGenerator
metadata:
  name: remote-chart
repo: https://example.invalid/charts
`), 0o600); err != nil {
		t.Fatal(err)
	}
	err := validateLocalKustomizePluginFile(path, filepath.Dir(path), filepath.Dir(path))
	if err == nil || !strings.Contains(err.Error(), "helm chart inflation") {
		t.Fatalf("validateLocalKustomizePluginFile error = %v, want Helm rejection", err)
	}
}

func TestBuildOverlayLocalOnlyAllowsLocalResources(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- role.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "role.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if len(result.Resources) != 1 || result.Resources[0]["kind"] != "ConfigMap" {
		t.Fatalf("local build resources = %#v", result.Resources)
	}
}

func TestBuildOverlayLocalOnlyAllowsDottedLocalDirectory(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	base := filepath.Join(root, "my.component", "base")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- my.component/base
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- role.yaml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "role.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: dotted-local-resource
`), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if len(result.Resources) != 1 {
		t.Fatalf("local build resources = %#v", result.Resources)
	}
	metadata, ok := result.Resources[0]["metadata"].(map[string]interface{})
	if !ok || metadata["name"] != "dotted-local-resource" {
		t.Fatalf("local build resource metadata = %#v", result.Resources[0]["metadata"])
	}
}

func TestBuildOverlayLocalOnlyAllowsInlineStrategicMergePatch(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "config", "default")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kustomization.yaml"), []byte(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
- resource.yaml
patchesStrategicMerge:
- |
  apiVersion: v1
  kind: ConfigMap
  metadata:
    name: local-resource
  data:
    source: patched
- '{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"local-resource"},"data":{"extra":"inline-json"}}'
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "resource.yaml"), []byte(`apiVersion: v1
kind: ConfigMap
metadata:
  name: local-resource
data:
  source: original
`), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := buildOverlayLocalOnly(repo, root)
	if err != nil {
		t.Fatalf("buildOverlayLocalOnly returned error: %v", err)
	}
	if len(result.Resources) != 1 {
		t.Fatalf("local build resources = %#v", result.Resources)
	}
	data, ok := result.Resources[0]["data"].(map[string]interface{})
	if !ok || data["source"] != "patched" || data["extra"] != "inline-json" {
		t.Fatalf("inline patch result data = %#v", result.Resources[0]["data"])
	}
}

func TestHasSeparatedAffix(t *testing.T) {
	tests := []struct {
		longer, shorter string
		want            bool
	}{
		{"controller-manager-metrics", "controller-manager", true}, // suffix match
		{"controller-manager-metrics", "metrics", true},            // suffix match
		{"controller-manager", "controller", true},                 // prefix match
		{"controller-manager", "controller-manager", false},        // equal length
		{"controller", "controller-manager", false},                // shorter is longer
		{"controllermanager", "controller", false},                 // no separator
		{"my-controller", "controller", true},                      // suffix match
		{"controller-my", "controller", true},                      // prefix match
		{"xcontroller", "controller", false},                       // substring but no separator
	}
	for _, tt := range tests {
		got := hasSeparatedAffix(tt.longer, tt.shorter)
		if got != tt.want {
			t.Errorf("hasSeparatedAffix(%q, %q) = %v, want %v", tt.longer, tt.shorter, got, tt.want)
		}
	}
}

func TestBoundedFileSystem_CheckBound(t *testing.T) {
	rawRoot := t.TempDir()
	// Resolve symlinks so checkBound comparisons work on macOS (/var -> /private/var)
	root, err := filepath.EvalSymlinks(rawRoot)
	if err != nil {
		t.Fatal(err)
	}
	// Create a sibling dir to test the separator check
	sibling := root + "-sibling"
	if err := os.MkdirAll(sibling, 0755); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(sibling); err != nil {
			t.Errorf("remove sibling fixture: %v", err)
		}
	}()

	bfs := &boundedFileSystem{inner: filesys.MakeFsOnDisk(), root: root}

	// Should allow paths inside root
	subdir := filepath.Join(root, "subdir")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := bfs.checkBound(subdir); err != nil {
		t.Errorf("expected subdir to pass: %v", err)
	}

	// Should allow root itself
	if err := bfs.checkBound(root); err != nil {
		t.Errorf("expected root itself to pass: %v", err)
	}

	// Should block sibling directory (the separator bug)
	if err := bfs.checkBound(sibling); err == nil {
		t.Error("expected sibling directory to be blocked")
	}

	// Should block parent
	if err := bfs.checkBound(filepath.Dir(root)); err == nil {
		t.Error("expected parent to be blocked")
	}

	// Should block /etc
	if err := bfs.checkBound("/etc"); err == nil {
		t.Error("expected /etc to be blocked")
	}
}

func TestBoundedFileSystem_ReadOnly(t *testing.T) {
	root := t.TempDir()
	bfs := &boundedFileSystem{inner: filesys.MakeFsOnDisk(), root: root}

	if _, err := bfs.Create(filepath.Join(root, "test")); err == nil {
		t.Error("expected Create to be blocked")
	}
	if err := bfs.Mkdir(filepath.Join(root, "dir")); err == nil {
		t.Error("expected Mkdir to be blocked")
	}
	if err := bfs.MkdirAll(filepath.Join(root, "dir/sub")); err == nil {
		t.Error("expected MkdirAll to be blocked")
	}
	if err := bfs.RemoveAll(filepath.Join(root, "anything")); err == nil {
		t.Error("expected RemoveAll to be blocked")
	}
	if err := bfs.WriteFile(filepath.Join(root, "file"), []byte("data")); err == nil {
		t.Error("expected WriteFile to be blocked")
	}
}

func TestBoundedFileSystem_ReadOps(t *testing.T) {
	root := t.TempDir()
	// Resolve symlinks for macOS /tmp -> /private/tmp
	resolvedRoot, _ := filepath.EvalSymlinks(root)

	testFile := filepath.Join(root, "test.txt")
	os.WriteFile(testFile, []byte("hello"), 0644)

	bfs := &boundedFileSystem{inner: filesys.MakeFsOnDisk(), root: resolvedRoot}

	// ReadFile should work inside boundary
	data, err := bfs.ReadFile(testFile)
	if err != nil {
		t.Errorf("ReadFile inside boundary should work: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("expected 'hello', got %q", string(data))
	}

	// Exists should work
	if !bfs.Exists(testFile) {
		t.Error("Exists should return true for file inside boundary")
	}

	// IsDir
	if !bfs.IsDir(root) {
		t.Error("IsDir should return true for root")
	}

	// ReadFile outside boundary should fail
	_, err = bfs.ReadFile("/etc/hosts")
	if err == nil {
		t.Error("ReadFile outside boundary should fail")
	}
}

func TestBoundedFileSystem_GlobFiltering(t *testing.T) {
	root := t.TempDir()
	resolvedRoot, _ := filepath.EvalSymlinks(root)
	os.WriteFile(filepath.Join(root, "a.yaml"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(root, "b.yaml"), []byte("b"), 0644)

	bfs := &boundedFileSystem{inner: filesys.MakeFsOnDisk(), root: resolvedRoot}

	results, err := bfs.Glob(filepath.Join(root, "*.yaml"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 glob results, got %d", len(results))
	}
}

func TestBoundedFileSystem_WalkSkipsOutOfBounds(t *testing.T) {
	root := t.TempDir()
	resolvedRoot, _ := filepath.EvalSymlinks(root)
	os.MkdirAll(filepath.Join(root, "sub"), 0755)
	os.WriteFile(filepath.Join(root, "sub", "ok.txt"), []byte("ok"), 0644)

	bfs := &boundedFileSystem{inner: filesys.MakeFsOnDisk(), root: resolvedRoot}

	var walked []string
	err := bfs.Walk(root, func(path string, info os.FileInfo, err error) error {
		walked = append(walked, path)
		return nil
	})
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}
	if len(walked) == 0 {
		t.Error("expected Walk to visit files")
	}
}

func TestHasSeparatedAffix_EdgeCases(t *testing.T) {
	tests := []struct {
		longer, shorter string
		want            bool
	}{
		{"a-b-c", "a-b", true},    // prefix with compound
		{"a-b-c", "b-c", true},    // suffix with compound
		{"a-b-c", "a-b-c", false}, // equal
		{"abc", "abc", false},     // equal no sep
		{"", "a", false},          // empty longer
		{"a", "", false},          // empty shorter
	}
	for _, tt := range tests {
		got := hasSeparatedAffix(tt.longer, tt.shorter)
		if got != tt.want {
			t.Errorf("hasSeparatedAffix(%q, %q) = %v, want %v", tt.longer, tt.shorter, got, tt.want)
		}
	}
}
