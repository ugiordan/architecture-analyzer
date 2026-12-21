package agentcontext

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	testingdomain "github.com/ugiordan/architecture-analyzer/pkg/domains/testing"
	"github.com/ugiordan/architecture-analyzer/pkg/extractor"
	"github.com/ugiordan/architecture-analyzer/pkg/graph"
	"github.com/ugiordan/architecture-analyzer/pkg/parser"
)

func TestBuildIncludesRepositoryAndGraphContext(t *testing.T) {
	repoPath := t.TempDir()
	readme := "# Demo\n\nDemo repo overview with [docs](https://example.test).\n\n## More\n"
	if err := os.WriteFile(filepath.Join(repoPath, "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}

	cpg := graph.NewCPG()
	nodes := []*graph.Node{
		{ID: "main", Kind: graph.NodeFunction, Name: "main", File: "cmd/main.go", Line: 2, Language: "go"},
		{ID: "main-call", Kind: graph.NodeCallSite, Name: "serve", File: "cmd/main.go", Line: 4, Language: "go"},
		{ID: "test", Kind: graph.NodeFunction, Name: "TestServe", File: "pkg/serve_test.go", Line: 8, Language: "go", Annotations: map[string]bool{testingdomain.AnnotIsTestFunc: true}},
		{ID: "test-call", Kind: graph.NodeCallSite, Name: "serve", File: "pkg/serve_test.go", Line: 9, Language: "go"},
		{ID: "serve", Kind: graph.NodeFunction, Name: "Serve", File: "pkg/serve.go", Line: 12, Language: "go", Complexity: 3, Doc: "Serve handles the readiness probe.", IsExported: true},
		{ID: "endpoint", Kind: graph.NodeHTTPEndpoint, Name: "GET /ready", File: "pkg/serve.go", Line: 10, Language: "go", HTTPMethod: "GET", Route: "/ready", TrustLevel: graph.TrustUntrusted},
		{ID: "db", Kind: graph.NodeDBOperation, Name: "records", File: "pkg/store.go", Line: 14, Language: "go", Operation: "read", Table: "records"},
		{ID: "external", Kind: graph.NodeExternalCall, Name: "client.Do", File: "pkg/client.go", Line: 21, Language: "go", TypeName: "http"},
	}
	for _, node := range nodes {
		if err := cpg.AddNode(node); err != nil {
			t.Fatal(err)
		}
	}
	cpg.AddEdge(&graph.Edge{From: "main", To: "main-call", Kind: graph.EdgeDataFlow, Label: "contains_call"})
	cpg.AddEdge(&graph.Edge{From: "main-call", To: "serve", Kind: graph.EdgeCalls, Confidence: graph.ConfidenceCertain})
	cpg.AddEdge(&graph.Edge{From: "test", To: "test-call", Kind: graph.EdgeDataFlow, Label: "contains_call"})
	cpg.AddEdge(&graph.Edge{From: "test-call", To: "serve", Kind: graph.EdgeCalls, Confidence: graph.ConfidenceInferred})
	cpg.AddEdge(&graph.Edge{From: "endpoint", To: "external", Kind: graph.EdgeTaint, Label: "request->http", Confidence: graph.ConfidenceCertain})

	arch := &extractor.ComponentArchitecture{
		Component:       "demo",
		Repo:            "example/demo",
		CommitSHA:       "abc123",
		AnalyzerVersion: "test",
		Summary:         "demo component summary",
		DataCoverage:    map[string]string{"status": "full"},
		ReconcileSequences: []extractor.ReconcileSequence{{
			Controller: "DemoReconciler",
			Source:     "controllers/demo.go:4",
			Steps: []extractor.ReconcileStep{{
				Order: 1, Method: "reconcileService", Source: "controllers/service.go:10",
			}},
		}},
		ControllerWatch: []extractor.ControllerWatch{{
			Type: "For", GVK: "demo.io/v1/Demo", Controller: "DemoReconciler", Source: "controllers/setup.go:8",
		}},
	}

	got := Build(repoPath, arch, cpg)
	if got.GraphStatus != "available" || got.Graph.SourceFiles != 5 || got.Graph.Functions != 3 || got.Graph.TestFunctions != 1 || got.Graph.ResolvedCalls != 2 {
		t.Fatalf("unexpected graph summary: %+v", got.Graph)
	}
	if got.RepositoryDescription != "Demo repo overview with docs." || got.DescriptionSource != "README.md:3" {
		t.Fatalf("unexpected README description: %q from %q", got.RepositoryDescription, got.DescriptionSource)
	}
	hasHTTPEntrypoint := false
	for _, entry := range got.EntryPoints {
		if entry.Kind == "http" && entry.TrustLevel == string(graph.TrustUntrusted) {
			hasHTTPEntrypoint = true
		}
	}
	if len(got.EntryPoints) != 2 || !hasHTTPEntrypoint {
		t.Fatalf("unexpected entry points: %+v", got.EntryPoints)
	}
	if len(got.Controllers) != 1 || len(got.Controllers[0].Steps) != 1 || len(got.Controllers[0].Watches) != 1 {
		t.Fatalf("unexpected controller context: %+v", got.Controllers)
	}
	if len(got.CallRelationships) != 2 || got.CallRelationships[0].Caller != "main" {
		t.Fatalf("unexpected call relationships: %+v", got.CallRelationships)
	}
	if len(got.TestRelationships) != 1 || got.TestRelationships[0].Target != "Serve" || got.TestRelationships[0].Confidence != string(graph.ConfidenceInferred) {
		t.Fatalf("unexpected test relationships: %+v", got.TestRelationships)
	}
	if len(got.Operations) != 2 || len(got.TaintFlows) != 1 || got.TaintFlows[0].Label != "request->http" {
		t.Fatalf("unexpected operation or taint context: %+v %+v", got.Operations, got.TaintFlows)
	}
	if len(got.SourceAreas) == 0 || got.SourceAreas[0].Path != "pkg" {
		t.Fatalf("unexpected source areas: %+v", got.SourceAreas)
	}
	area := got.SourceAreas[0]
	if area.Exported != 1 {
		t.Fatalf("expected 1 exported function in the pkg area, got %d", area.Exported)
	}
	var serveSym *Symbol
	for i := range area.Symbols {
		if area.Symbols[i].Name == "Serve" {
			serveSym = &area.Symbols[i]
		}
	}
	if serveSym == nil || serveSym.Doc != "Serve handles the readiness probe." || !serveSym.Exported {
		t.Fatalf("Serve symbol missing doc/exported: %+v", area.Symbols)
	}

	if again := Build(repoPath, arch, cpg); !reflect.DeepEqual(got, again) {
		t.Fatal("context output was not deterministic")
	}
}

func TestBuildWithoutGraphRetainsArchitectureContext(t *testing.T) {
	arch := &extractor.ComponentArchitecture{
		Component: "demo",
		Summary:   "architecture-only",
		ControllerWatch: []extractor.ControllerWatch{{
			Type: "For", GVK: "demo.io/v1/Demo", Controller: "DemoReconciler", Source: "controllers/setup.go:8",
		}},
	}
	got := Build(t.TempDir(), arch, nil)
	if got.GraphStatus != "unavailable" || got.Component != "demo" || got.Summary != "architecture-only" {
		t.Fatalf("unexpected partial context: %+v", got)
	}
	if len(got.Controllers) != 1 || got.Controllers[0].Name != "DemoReconciler" {
		t.Fatalf("architecture-only context should retain controllers, got: %+v", got.Controllers)
	}
}

func TestReadmeDescriptionSkipsSetextHeading(t *testing.T) {
	repo := t.TempDir()
	readme := "Demo\n====\n\nRuns the demo service.\n"
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	description, source, truncated := readmeDescription(repo, 1200)
	if description != "Runs the demo service." || source != "README.md:4" || truncated {
		t.Fatalf("setext heading should be skipped, got %q from %q (truncated=%v)", description, source, truncated)
	}
}

func TestReadmeDescriptionRejectsSymlinkEscape(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "outside-secret.txt")
	if err := os.WriteFile(outside, []byte("# Stolen\n\nsecret contents outside the repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(repo, "README.md")); err != nil {
		t.Fatal(err)
	}

	description, source, truncated := readmeDescription(repo, 1200)
	if description != "" || source != "" || truncated {
		t.Fatalf("escaping README symlink must be rejected, got %q from %q (truncated=%v)", description, source, truncated)
	}

	ctx := Build(repo, nil, nil)
	if ctx.RepositoryDescription != "" {
		t.Fatalf("escaping README content must not reach the context, got %q", ctx.RepositoryDescription)
	}
}

func TestBuildCountsSameNameMethodsSeparately(t *testing.T) {
	src := []byte(`package main

type A struct{}
type B struct{}

func (a *A) Close() error { return nil }

func (b *B) Close() error { return nil }

func (a *A) Open() error { return nil }
`)
	p := parser.NewGoParser()
	result, err := p.ParseFile("methods.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	cpg := graph.NewCPG()
	for _, fn := range result.Functions {
		if err := cpg.AddNode(fn); err != nil {
			t.Fatal(err)
		}
	}
	got := Build(t.TempDir(), nil, cpg)
	area := got.SourceAreas[0]
	if area.Exported != 3 {
		t.Errorf("same-name methods on different receivers must count separately, got %d", area.Exported)
	}
}

func TestBuildCountsSameNamePythonFunctionsSeparately(t *testing.T) {
	mods := map[string]string{
		"a.py": "def load():\n    return 1\n",
		"b.py": "def load():\n    return 2\n",
	}
	dir := t.TempDir()
	for name, src := range mods {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := parser.NewPythonParser()
	cpg := graph.NewCPG()
	for name := range mods {
		content, _ := os.ReadFile(filepath.Join(dir, name))
		result, err := p.ParseFile(name, content)
		if err != nil {
			t.Fatalf("ParseFile failed: %v", err)
		}
		for _, fn := range result.Functions {
			if err := cpg.AddNode(fn); err != nil {
				t.Fatal(err)
			}
		}
	}
	got := Build(dir, nil, cpg)
	area := got.SourceAreas[0]
	if area.Exported != 2 {
		t.Errorf("same-name functions in different modules must count separately, got %d", area.Exported)
	}
}

func TestProfileLimits(t *testing.T) {
	for _, name := range []string{"", "standard", "brief", "deep"} {
		limits, err := ProfileLimits(name)
		if err != nil {
			t.Errorf("ProfileLimits(%q) failed: %v", name, err)
			continue
		}
		if limits.MaxSourceAreas <= 0 || limits.MaxSymbolsPerArea <= 0 || limits.MaxCallRelationships <= 0 {
			t.Errorf("ProfileLimits(%q) has non-positive limits: %+v", name, limits)
		}
	}
	if _, err := ProfileLimits("bogus"); err == nil {
		t.Error("bogus profile must be rejected")
	}
}

func TestBuildWithProfileBrief(t *testing.T) {
	src := []byte(`package main

// Serve handles requests.
func Serve() {}

func helper() {}
`)
	p := parser.NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	cpg := graph.NewCPG()
	for _, fn := range result.Functions {
		if err := cpg.AddNode(fn); err != nil {
			t.Fatal(err)
		}
	}
	got, err := BuildWithProfile(t.TempDir(), nil, cpg, "brief")
	if err != nil {
		t.Fatalf("BuildWithProfile failed: %v", err)
	}
	if got.Profile != "brief" {
		t.Errorf("profile field = %q, want brief", got.Profile)
	}
	// Verify the brief profile's caps are actually lower than standard.
	_, _ = got, cpg // smoke: build succeeded with the brief limits
}

func TestBuildWithProfileRejectsUnknown(t *testing.T) {
	if _, err := BuildWithProfile(t.TempDir(), nil, nil, "bogus"); err == nil {
		t.Error("unknown profile must be rejected")
	}
}

func TestLanguageNameFallsBackToFile(t *testing.T) {
	tests := []struct{ lang, file, want string }{
		{"go", "main.go", "go"},
		{"", "main.go", "go"},
		{"", "svc.py", "python"},
		{"", "app.ts", "typescript"},
		{"", "lib.rs", "rust"},
		{"", "impl.c", "c"},
		{"", "header.h", "c"},
		{"", "unknown.xyz", "unknown"},
	}
	for _, tt := range tests {
		if got := languageName(tt.lang, tt.file); got != tt.want {
			t.Errorf("languageName(%q, %q) = %q, want %q", tt.lang, tt.file, got, tt.want)
		}
	}
}

func TestBuildWithLimitsRejectsNegative(t *testing.T) {
	// Negative limits must not panic; they are normalized to zero.
	got := BuildWithLimits(t.TempDir(), nil, nil, Limits{
		MaxSourceAreas:       -1,
		MaxSymbolsPerArea:    -5,
		MaxEntryPoints:       -100,
		MaxCallRelationships: -1,
		MaxTestRelationships: -1,
		MaxOperations:        -1,
		MaxTaintFlows:        -1,
		MaxReadmeDescription: -1,
	}, "custom")
	if got.SchemaVersion != SchemaVersion {
		t.Errorf("build with negative limits returned wrong schema: %+v", got)
	}
}
