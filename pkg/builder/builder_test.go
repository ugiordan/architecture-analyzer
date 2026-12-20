package builder

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ugiordan/architecture-analyzer/pkg/graph"
	"github.com/ugiordan/architecture-analyzer/pkg/parser"
)

func TestBuildFromDirectory(t *testing.T) {
	b := NewBuilder()
	cpg, err := b.BuildFromDir("../../testdata")
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}

	if len(cpg.Nodes()) == 0 {
		t.Error("expected nodes, got 0")
	}

	fns := cpg.NodesByKind(graph.NodeFunction)
	if len(fns) < 3 {
		t.Errorf("expected at least 3 functions, got %d", len(fns))
	}

	callEdges := 0
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeCalls {
			callEdges++
		}
	}
	if callEdges == 0 {
		t.Error("expected CALLS edges, got 0")
	}
}

func TestBuilderLinksStructLiteralsToFunctions(t *testing.T) {
	b := NewBuilder()
	cpg, err := b.BuildFromDir("../../testdata")
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}

	structLiterals := cpg.NodesByKind(graph.NodeStructLiteral)
	if len(structLiterals) == 0 {
		t.Fatal("expected struct literals from testdata fixtures")
	}

	// Check that at least one struct literal has an incoming DATA_FLOW edge with "contains_struct"
	hasContainment := false
	for _, sl := range structLiterals {
		for _, edge := range cpg.InEdges(sl.ID) {
			if edge.Kind == graph.EdgeDataFlow && edge.Label == "contains_struct" {
				hasContainment = true
				break
			}
		}
		if hasContainment {
			break
		}
	}
	if !hasContainment {
		t.Error("expected at least one struct literal to be linked to its containing function")
	}
}

func TestResolveCallEdgesConfidence(t *testing.T) {
	b := NewBuilder()
	cpg := graph.NewCPG()

	// Same-package function and call site
	cpg.AddNode(&graph.Node{
		ID: "fn1", Kind: graph.NodeFunction, Name: "doStuff",
		File: "pkg/handler/handler.go", Line: 10, EndLine: 20, Language: "go",
	})
	cpg.AddNode(&graph.Node{
		ID: "cs1", Kind: graph.NodeCallSite, Name: "doStuff",
		File: "pkg/handler/handler.go", Line: 15, Language: "go",
	})
	// Cross-package function (same short name, different dir)
	cpg.AddNode(&graph.Node{
		ID: "fn2", Kind: graph.NodeFunction, Name: "doStuff",
		File: "pkg/util/util.go", Line: 5, EndLine: 15, Language: "go",
	})
	// Qualified call to cross-package
	cpg.AddNode(&graph.Node{
		ID: "cs2", Kind: graph.NodeCallSite, Name: "util.doStuff",
		File: "pkg/handler/handler.go", Line: 18, Language: "go",
	})

	b.resolveCallEdges(cpg)

	// cs1 -> fn1 should be CERTAIN (same package, exact name)
	edges1 := cpg.OutEdges("cs1")
	callEdges1 := filterCallEdges(edges1)
	if len(callEdges1) == 0 {
		t.Fatal("expected call edge from cs1")
	}
	if callEdges1[0].Confidence != graph.ConfidenceCertain {
		t.Errorf("expected CERTAIN for same-package call, got %q", callEdges1[0].Confidence)
	}

	// cs2 -> fn2 should be INFERRED (cross-package, short-name match)
	edges2 := cpg.OutEdges("cs2")
	callEdges2 := filterCallEdges(edges2)
	if len(callEdges2) == 0 {
		t.Fatal("expected call edge from cs2")
	}
	for _, e := range callEdges2 {
		if e.To == "fn2" && e.Confidence != graph.ConfidenceInferred {
			t.Errorf("expected INFERRED for cross-package call, got %q", e.Confidence)
		}
	}
}

func filterCallEdges(edges []*graph.Edge) []*graph.Edge {
	var result []*graph.Edge
	for _, e := range edges {
		if e.Kind == graph.EdgeCalls {
			result = append(result, e)
		}
	}
	return result
}

func TestMergeResultIncludesVariablesAndParameters(t *testing.T) {
	cpg := graph.NewCPG()
	b := NewBuilder()

	result := &parser.ParseResult{
		Variables: []*graph.Node{
			{ID: "var_test1", Kind: graph.NodeVariable, Name: "x", File: "test.go", Line: 5},
			{ID: "var_test2", Kind: graph.NodeVariable, Name: "y", File: "test.go", Line: 6},
		},
		Parameters: []*graph.Node{
			{ID: "param_test1", Kind: graph.NodeParameter, Name: "r", File: "test.go", Line: 3},
		},
	}

	if err := b.mergeResult(cpg, result); err != nil {
		t.Fatalf("mergeResult failed: %v", err)
	}

	vars := cpg.NodesByKind(graph.NodeVariable)
	if len(vars) != 2 {
		t.Errorf("got %d variables, want 2", len(vars))
	}

	params := cpg.NodesByKind(graph.NodeParameter)
	if len(params) != 1 {
		t.Errorf("got %d parameters, want 1", len(params))
	}
}

func TestBuildFromDirectoryIncludesDataFlow(t *testing.T) {
	b := NewBuilder()
	cpg, err := b.BuildFromDir("../../testdata")
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}

	// Verify NodeVariable and NodeParameter nodes appear in CPG
	vars := cpg.NodesByKind(graph.NodeVariable)
	if len(vars) == 0 {
		t.Error("expected NodeVariable nodes in CPG, got 0")
	}

	params := cpg.NodesByKind(graph.NodeParameter)
	if len(params) == 0 {
		t.Error("expected NodeParameter nodes in CPG, got 0")
	}

	// Verify EdgeDataFlow edges with data flow labels appear
	dataFlowLabels := make(map[string]bool)
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeDataFlow {
			dataFlowLabels[e.Label] = true
		}
	}

	for _, label := range []string{"declares", "assigns"} {
		if !dataFlowLabels[label] {
			t.Errorf("expected EdgeDataFlow with label %q in CPG", label)
		}
	}

	t.Logf("CPG contains %d variables, %d parameters", len(vars), len(params))
	t.Logf("Data flow labels found: %v", dataFlowLabels)
}

func TestMergeResultIncludesBasicBlocks(t *testing.T) {
	b := NewBuilder()
	cpg := graph.NewCPG()

	result := &parser.ParseResult{
		BasicBlocks: []*graph.Node{
			{ID: "bb_entry", Kind: graph.NodeBasicBlock, Name: "entry", File: "main.go", Line: 10, ParentID: "fn_abc"},
			{ID: "bb_exit", Kind: graph.NodeBasicBlock, Name: "exit", File: "main.go", Line: 0, ParentID: "fn_abc"},
		},
		Edges: []*graph.Edge{
			{From: "fn_abc", To: "bb_entry", Kind: graph.EdgeControlFlow, Label: "entry", Confidence: graph.ConfidenceCertain},
		},
	}

	if err := b.mergeResult(cpg, result); err != nil {
		t.Fatalf("mergeResult failed: %v", err)
	}

	bbs := cpg.NodesByKind(graph.NodeBasicBlock)
	if len(bbs) != 2 {
		t.Errorf("got %d BasicBlock nodes, want 2", len(bbs))
	}

	cfEdges := 0
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeControlFlow {
			cfEdges++
		}
	}
	if cfEdges != 1 {
		t.Errorf("got %d CONTROL_FLOW edges, want 1", cfEdges)
	}
}

func TestBuildFromDirectoryIncludesCFG(t *testing.T) {
	b := NewBuilder()
	cpg, err := b.BuildFromDir("../../testdata")
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}

	// Verify BasicBlock nodes exist in the CPG
	bbs := cpg.NodesByKind(graph.NodeBasicBlock)
	if len(bbs) == 0 {
		t.Error("expected BasicBlock nodes in CPG, got 0")
	}

	// Verify all basic blocks have ParentID set
	for _, bb := range bbs {
		if bb.ParentID == "" {
			t.Errorf("BasicBlock %q has empty ParentID", bb.Name)
		}
	}

	// Verify EdgeControlFlow edges exist
	cfEdges := 0
	cfLabels := make(map[string]bool)
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeControlFlow {
			cfEdges++
			cfLabels[e.Label] = true
		}
	}
	if cfEdges == 0 {
		t.Error("expected CONTROL_FLOW edges in CPG, got 0")
	}

	// Verify at least entry and exit labels exist
	if !cfLabels["entry"] {
		t.Error("expected 'entry' label in CONTROL_FLOW edges")
	}
	if !cfLabels["exit"] {
		t.Error("expected 'exit' label in CONTROL_FLOW edges")
	}

	t.Logf("CPG has %d BasicBlock nodes, %d CONTROL_FLOW edges, labels: %v", len(bbs), cfEdges, cfLabels)
}

func TestResolveCallEdgesPrefersDefinitionsOverPrototypes(t *testing.T) {
	cpg := graph.NewCPG()
	definition := &graph.Node{
		ID: "def", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.c",
		Line: 5, EndLine: 9, Language: "c",
	}
	prototype := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.h",
		Line: 3, EndLine: 3, Language: "c",
		Properties: map[string]string{"is_prototype": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 7, Language: "c",
	}
	for _, n := range []*graph.Node{definition, prototype, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	// Containment edge so the caller is known.
	cpg.AddEdge(&graph.Edge{From: definition.ID, To: callSite.ID, Kind: graph.EdgeDataFlow, Label: "contains_call"})

	b := &Builder{}
	b.resolveCallEdges(cpg)

	calls := 0
	for _, e := range cpg.Edges() {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		calls++
		if e.To == prototype.ID {
			t.Error("call edge must not target the prototype node")
		}
		if e.To != definition.ID {
			t.Errorf("unexpected call edge target %s", e.To)
		}
		if e.Confidence != graph.ConfidenceCertain {
			t.Errorf("definition-only match should be CERTAIN, got %s", e.Confidence)
		}
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 call edge, got %d", calls)
	}
}

func TestResolveCallEdgesFallsBackToPrototypeOnly(t *testing.T) {
	cpg := graph.NewCPG()
	prototype := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "bar", File: "src/bar.h",
		Line: 2, EndLine: 2, Language: "c",
		Properties: map[string]string{"is_prototype": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "bar", File: "src/main.c",
		Line: 4, Language: "c",
	}
	for _, n := range []*graph.Node{prototype, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	b := &Builder{}
	b.resolveCallEdges(cpg)

	found := false
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeCalls && e.To == prototype.ID {
			found = true
		}
	}
	if !found {
		t.Error("prototype-only declaration should still receive the call edge")
	}
}

func TestResolveCallEdgesLanguageFilterBeforePrototypePreference(t *testing.T) {
	cpg := graph.NewCPG()
	goFn := &graph.Node{
		ID: "gofn", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.go",
		Line: 3, EndLine: 8, Language: "go",
	}
	prototype := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.h",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 5, Language: "c",
	}
	for _, n := range []*graph.Node{goFn, prototype, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	b := &Builder{}
	b.resolveCallEdges(cpg)

	calls := 0
	for _, e := range cpg.Edges() {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		calls++
		if e.To == goFn.ID {
			t.Error("cross-language match must be rejected before prototype preference")
		}
		if e.To != prototype.ID {
			t.Errorf("compatible prototype must survive as fallback, got target %s", e.To)
		}
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 call edge to the prototype, got %d", calls)
	}
}

func TestResolveCallEdgesStaticDoesNotDisplacePrototype(t *testing.T) {
	cpg := graph.NewCPG()
	staticDef := &graph.Node{
		ID: "sdef", Kind: graph.NodeFunction, Name: "foo", File: "src/private.c",
		Line: 2, EndLine: 4, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	prototype := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/api.h",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
	}
	for _, n := range []*graph.Node{staticDef, prototype, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	b := &Builder{}
	b.resolveCallEdges(cpg)

	type edgeInfo struct {
		target     string
		confidence graph.EdgeConfidence
	}
	var edges []edgeInfo
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeCalls {
			edges = append(edges, edgeInfo{e.To, e.Confidence})
		}
	}
	foundProto := false
	for _, e := range edges {
		if e.target == prototype.ID {
			foundProto = true
			if e.confidence != graph.ConfidenceUncertain {
				t.Errorf("same-file alternative must stay UNCERTAIN, got %s", e.confidence)
			}
		}
	}
	if !foundProto {
		t.Error("an other-file static must not silently displace the external prototype")
	}
}

func TestResolveCallEdgesSameFileDefinitionWins(t *testing.T) {
	cpg := graph.NewCPG()
	sameFileDef := &graph.Node{
		ID: "sdef", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 10, EndLine: 12, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 20, Language: "c",
	}
	for _, n := range []*graph.Node{sameFileDef, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	b := &Builder{}
	b.resolveCallEdges(cpg)

	callEdges := 0
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		callEdges++
		if e.To != sameFileDef.ID {
			t.Errorf("same-file static must win, got target %s", e.To)
		}
		if e.Confidence != graph.ConfidenceCertain {
			t.Errorf("same-file match should be CERTAIN, got %s", e.Confidence)
		}
	}
	if callEdges != 1 {
		t.Errorf("expected exactly 1 call edge, got %d", callEdges)
	}
}

func TestResolveCallEdgesGoMethodAmbiguityPreserved(t *testing.T) {
	cpg := graph.NewCPG()
	closeA := &graph.Node{
		ID: "closeA", Kind: graph.NodeFunction, Name: "Close", File: "pkg/a.go",
		Line: 5, EndLine: 8, Language: "go",
	}
	closeB := &graph.Node{
		ID: "closeB", Kind: graph.NodeFunction, Name: "Close", File: "pkg/b.go",
		Line: 3, EndLine: 6, Language: "go",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "b.Close", File: "pkg/a.go",
		Line: 10, Language: "go",
	}
	for _, n := range []*graph.Node{closeA, closeB, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	b := &Builder{}
	b.resolveCallEdges(cpg)

	targets := make(map[string]graph.EdgeConfidence)
	for _, e := range cpg.Edges() {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = e.Confidence
		}
	}
	_, hasA := targets[closeA.ID]
	_, hasB := targets[closeB.ID]
	if !hasA || !hasB {
		t.Errorf("both same-name method candidates must keep edges, got %v", targets)
	}
	if len(targets) == 2 {
		for _, conf := range targets {
			if conf != graph.ConfidenceUncertain {
				t.Errorf("ambiguous method resolution must stay UNCERTAIN, got %s", conf)
			}
		}
	}
}

func TestResolveCallEdgesHeaderStaticRequiresInclusion(t *testing.T) {
	newFixture := func(includes string) (*graph.CPG, *graph.Node, *graph.Node, *graph.Node) {
		cpg := graph.NewCPG()
		headerStatic := &graph.Node{
			ID: "hdef", Kind: graph.NodeFunction, Name: "foo", File: "src/helper.h",
			Line: 2, EndLine: 4, Language: "c",
			Properties: map[string]string{"is_static": "true"},
		}
		externalDef := &graph.Node{
			ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/other.c",
			Line: 3, EndLine: 8, Language: "c",
		}
		callSite := &graph.Node{
			ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
			Line: 5, Language: "c",
		}
		if includes != "" {
			callSite.Properties = map[string]string{"tu_includes": includes}
		}
		for _, n := range []*graph.Node{headerStatic, externalDef, callSite} {
			if err := cpg.AddNode(n); err != nil {
				t.Fatal(err)
			}
		}
		return cpg, headerStatic, externalDef, callSite
	}

	t.Run("included header static wins", func(t *testing.T) {
		cpg, headerStatic, _, callSite := newFixture(`["api.h","helper.h"]`)
		(&Builder{}).resolveCallEdges(cpg)
		edges := 0
		for _, e := range cpg.OutEdges(callSite.ID) {
			if e.Kind != graph.EdgeCalls {
				continue
			}
			edges++
			if e.To != headerStatic.ID {
				t.Errorf("included header static must win, got %s", e.To)
			}
		}
		if edges != 1 {
			t.Errorf("expected exactly 1 call edge, got %d", edges)
		}
	})

	t.Run("unknown inclusion keeps uncertainty", func(t *testing.T) {
		cpg, headerStatic, externalDef, callSite := newFixture("")
		(&Builder{}).resolveCallEdges(cpg)
		targets := make(map[string]bool)
		for _, e := range cpg.OutEdges(callSite.ID) {
			if e.Kind == graph.EdgeCalls {
				targets[e.To] = true
			}
		}
		if !targets[headerStatic.ID] || !targets[externalDef.ID] {
			t.Errorf("both candidates must keep uncertain edges, got %v", targets)
		}
	})
}

func TestResolveCallEdgesIncludeResolutionNotBasename(t *testing.T) {
	cpg := graph.NewCPG()
	headerStatic := &graph.Node{
		ID: "hdef", Kind: graph.NodeFunction, Name: "foo", File: "src/api.h",
		Line: 2, EndLine: 4, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
		// "other/api.h" is a different header; it must not match src/api.h.
		Properties: map[string]string{"tu_includes": `["other/api.h"]`},
	}
	for _, n := range []*graph.Node{headerStatic, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[externalDef.ID] {
		t.Errorf("external definition must be preserved on a non-matching include path")
	}
	if len(targets) == 1 && targets[headerStatic.ID] {
		t.Error("basename collision must not promote the unrelated header static")
	}
}

func TestResolveCallEdgesConditionalHeaderStaticNotPromoted(t *testing.T) {
	cpg := graph.NewCPG()
	headerStatic := &graph.Node{
		ID: "hdef", Kind: graph.NodeFunction, Name: "foo", File: "src/helper.h",
		Line: 2, EndLine: 4, Language: "c",
		Properties: map[string]string{"is_static": "true", "preproc_conditional": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/foo.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
		Properties: map[string]string{"tu_includes": `["helper.h"]`},
	}
	for _, n := range []*graph.Node{headerStatic, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[externalDef.ID] {
		t.Errorf("a conditional header definition must not displace the external definition")
	}
}

func TestResolveCallEdgesSameFileStaticPrototypeFixesLinkage(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/client.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/other.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
	}
	for _, n := range []*graph.Node{staticProto, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	callEdges := 0
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		callEdges++
		if e.To != staticProto.ID {
			t.Errorf("a same-file static declaration fixes internal linkage; external def is ineligible, got %s", e.To)
		}
	}
	if callEdges != 1 {
		t.Errorf("expected exactly 1 call edge, got %d", callEdges)
	}
}

func TestResolveCallEdgesSameFileDefinitionOutranksPrototype(t *testing.T) {
	cpg := graph.NewCPG()
	def := &graph.Node{
		ID: "def", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 10, EndLine: 12, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	proto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
	}
	for _, n := range []*graph.Node{def, proto, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	callEdges := 0
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		callEdges++
		if e.To != def.ID {
			t.Errorf("same-file definition must outrank its prototype, got %s", e.To)
		}
	}
	if callEdges != 1 {
		t.Errorf("expected exactly 1 call edge, got %d", callEdges)
	}
}

func TestResolveCallEdgesConditionalSameFileDefinitionUncertain(t *testing.T) {
	cpg := graph.NewCPG()
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 10, EndLine: 12, Language: "c",
		Properties: map[string]string{"is_static": "true", "preproc_conditional": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/other.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
	}
	for _, n := range []*graph.Node{condDef, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[condDef.ID] || !targets[externalDef.ID] {
		t.Errorf("conditional same-file definition must stay uncertain alongside the external, got %v", targets)
	}
}

func TestResolveCallEdgesStaticPrototypeKeepsConditionalDefinition(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 10, EndLine: 12, Language: "c",
		Properties: map[string]string{"is_static": "true", "preproc_conditional": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
	}
	for _, n := range []*graph.Node{staticProto, condDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[staticProto.ID] || !targets[condDef.ID] {
		t.Errorf("a static prototype must keep possible conditional implementations uncertain, got %v", targets)
	}
}

func TestResolveCallEdgesConditionalHeaderDefinitionKept(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	condHeaderDef := &graph.Node{
		ID: "hdef", Kind: graph.NodeFunction, Name: "foo", File: "src/impl.h",
		Line: 5, EndLine: 9, Language: "c",
		Properties: map[string]string{"preproc_conditional": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
		Properties: map[string]string{"tu_includes": `["impl.h"]`},
	}
	for _, n := range []*graph.Node{staticProto, condHeaderDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[staticProto.ID] || !targets[condHeaderDef.ID] {
		t.Errorf("a conditional header definition must stay a possible implementation, got %v", targets)
	}
}

func TestResolveCallEdgesUnprovenHeaderStaticNotConfirmed(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 10, EndLine: 12, Language: "c",
		Properties: map[string]string{"is_static": "true", "preproc_conditional": "true"},
	}
	unprovenHeaderStatic := &graph.Node{
		ID: "uhdef", Kind: graph.NodeFunction, Name: "foo", File: "src/unrelated.h",
		Line: 2, EndLine: 4, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
	}
	for _, n := range []*graph.Node{staticProto, condDef, unprovenHeaderStatic, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	confidences := make(map[string]graph.EdgeConfidence)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
			confidences[e.To] = e.Confidence
		}
	}
	if confidences[unprovenHeaderStatic.ID] == graph.ConfidenceCertain {
		t.Error("an unproven header static must never be the sole confirmed target")
	}
	if !targets[staticProto.ID] || !targets[condDef.ID] || !targets[unprovenHeaderStatic.ID] {
		t.Errorf("all candidates must keep edges when nothing is provably confirmed, got %v", targets)
	}
}

func TestResolveCallEdgesIncludedStaticPrototypeFixesLinkage(t *testing.T) {
	cpg := graph.NewCPG()
	headerProto := &graph.Node{
		ID: "hproto", Kind: graph.NodeFunction, Name: "foo", File: "src/api.h",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/other.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
		Properties: map[string]string{"tu_includes": `["api.h"]`},
	}
	for _, n := range []*graph.Node{headerProto, externalDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	callEdges := 0
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		callEdges++
		if e.To != headerProto.ID {
			t.Errorf("included static declaration fixes internal linkage; external def is ineligible, got %s", e.To)
		}
	}
	if callEdges != 1 {
		t.Errorf("expected exactly 1 call edge, got %d", callEdges)
	}
}

func TestResolveCallEdgesIndirectIncludeRetainsDefinition(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	headerDef := &graph.Node{
		ID: "hdef", Kind: graph.NodeFunction, Name: "foo", File: "src/impl.h",
		Line: 5, EndLine: 9, Language: "c",
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 15, Language: "c",
		// wrapper.h includes impl.h indirectly; direct inclusion unproven.
		Properties: map[string]string{"tu_includes": `["wrapper.h"]`},
	}
	for _, n := range []*graph.Node{staticProto, headerDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[staticProto.ID] || !targets[headerDef.ID] {
		t.Errorf("indirectly included definition must stay a possible implementation, got %v", targets)
	}
}

func TestResolveCallEdgesOtherFileConditionalKeepsPrototype(t *testing.T) {
	cpg := graph.NewCPG()
	proto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/client.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true"},
	}
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/optional.c",
		Line: 3, EndLine: 8, Language: "c",
		Properties: map[string]string{"preproc_conditional": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/client.c",
		Line: 5, Language: "c",
	}
	for _, n := range []*graph.Node{proto, condDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
			if e.Confidence != graph.ConfidenceUncertain {
				t.Errorf("conditional alternative must stay UNCERTAIN, got %s", e.Confidence)
			}
		}
	}
	if !targets[proto.ID] || !targets[condDef.ID] {
		t.Errorf("prototype and conditional definition must both stay, got %v", targets)
	}
}

func TestReconcileInheritedLinkageFromIncludedHeader(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "private.h"), []byte("static int foo(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "private.c"), []byte("#include \"private.h\"\n\nint foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "client.c"), []byte("int foo(void);\n\nint call(void) { return foo(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	found := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "private.c" || n.Properties["is_prototype"] == "true" {
			continue
		}
		found = true
		if n.Properties["is_static"] != "true" || n.IsExported {
			t.Errorf("definition must inherit internal linkage from the included declaration: %+v", n)
		}
	}
	if !found {
		t.Fatal("private.c foo definition not found; BuildFromDir produced no matching node")
	}
}

func TestReconcileInheritedLinkageChainsThroughHeaders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.h"), []byte("static int foo(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wrapper.h"), []byte("#include \"base.h\"\n\nint foo(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte("#include \"wrapper.h\"\n\nint foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	found := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "main.c" || n.Properties["is_prototype"] == "true" {
			continue
		}
		found = true
		if n.Properties["is_static"] != "true" || n.IsExported {
			t.Errorf("linkage must propagate through the wrapper header chain: %+v", n)
		}
	}
	if !found {
		t.Fatal("main.c foo definition not found")
	}
}

func TestResolveCallEdgesIncludedCFileStatic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "helper.c"), []byte("static int foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte("#include \"helper.c\"\n\nint call(void) { return foo(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.c"), []byte("int foo(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	var callSite *graph.Node
	for _, n := range cpg.NodesByKind(graph.NodeCallSite) {
		if n.Name == "foo" {
			callSite = n
		}
	}
	if callSite == nil {
		t.Fatal("foo call site not found")
	}
	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	helperID := ""
	otherID := ""
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.Properties["is_prototype"] == "true" {
			continue
		}
		if n.File == "helper.c" {
			helperID = n.ID
		}
		if n.File == "other.c" {
			otherID = n.ID
		}
	}
	if helperID == "" || !targets[helperID] {
		t.Errorf("the included .c static must remain a target, got %v", targets)
	}
	if len(targets) == 1 && targets[otherID] {
		t.Error("the external definition must not be the sole target")
	}
}

func TestResolveCallEdgesConditionalIncludedCFile(t *testing.T) {
	cpg := graph.NewCPG()
	staticProto := &graph.Node{
		ID: "proto", Kind: graph.NodeFunction, Name: "foo", File: "src/main.c",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/impl.c",
		Line: 3, EndLine: 8, Language: "c",
		Properties: map[string]string{"preproc_conditional": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 5, Language: "c",
		Properties: map[string]string{"tu_includes": `["impl.c"]`},
	}
	for _, n := range []*graph.Node{staticProto, condDef, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[staticProto.ID] || !targets[condDef.ID] {
		t.Errorf("conditional definition in an included .c must stay uncertain beside the prototype, got %v", targets)
	}
}

func TestReconcileInheritedLinkageConditionalTarget(t *testing.T) {
	cpg := graph.NewCPG()
	staticDecl := &graph.Node{
		ID: "sdecl", Kind: graph.NodeFunction, Name: "foo", File: "src/private.h",
		Line: 1, EndLine: 1, Language: "c",
		Properties: map[string]string{"is_prototype": "true", "is_static": "true"},
	}
	condDef := &graph.Node{
		ID: "cdef", Kind: graph.NodeFunction, Name: "foo", File: "src/impl.c",
		Line: 3, EndLine: 8, Language: "c",
		Properties: map[string]string{"preproc_conditional": "true", "tu_includes": `["private.h"]`},
	}
	for _, n := range []*graph.Node{staticDecl, condDef} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).reconcileInheritedLinkage(cpg)

	if condDef.Properties["is_static"] != "true" || condDef.IsExported {
		t.Errorf("conditional target must inherit established linkage: %+v", condDef)
	}
	// And it must not have become predecessor evidence: no unconditional
	// non-static node exists here to check, so assert the flag directly.
	if condDef.Properties["preproc_conditional"] != "true" {
		t.Error("conditional marker must be preserved")
	}
}

func TestResolveCallEdgesHeaderCallSeesIncluderStatic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "api.h"), []byte("int call(void);\n\nstatic int use(void) { return call(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int call(void);\n\n#include \"api.h\"\n\nstatic int call(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.c"), []byte("int call(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	var callSite *graph.Node
	for _, n := range cpg.NodesByKind(graph.NodeCallSite) {
		if n.Name == "call" && n.File == "api.h" {
			callSite = n
		}
	}
	if callSite == nil {
		t.Fatal("call site in api.h not found")
	}
	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	aStatic := ""
	bExternal := ""
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "call" || n.Properties["is_prototype"] == "true" {
			continue
		}
		if n.File == "a.c" {
			aStatic = n.ID
		}
		if n.File == "b.c" {
			bExternal = n.ID
		}
	}
	if aStatic == "" || !targets[aStatic] {
		t.Errorf("the includer's static definition must remain a target for the header call, got %v", targets)
	}
	if len(targets) == 1 && targets[bExternal] {
		t.Error("the unrelated external definition must not be the sole target")
	}
}

func TestReconcileInheritedLinkageThroughIncludeOnlyWrapper(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.h"), []byte("static int foo(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// wrapper.h only includes base.h; it declares nothing itself.
	if err := os.WriteFile(filepath.Join(dir, "wrapper.h"), []byte("#include \"base.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte("#include \"wrapper.h\"\n\nint foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	found := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "main.c" || n.Properties["is_prototype"] == "true" {
			continue
		}
		found = true
		if n.Properties["is_static"] != "true" || n.IsExported {
			t.Errorf("linkage must propagate through the include-only wrapper: %+v", n)
		}
	}
	if !found {
		t.Fatal("main.c foo definition not found")
	}
}

func TestResolveCallEdgesConditionalIncludeRetainsStatic(t *testing.T) {
	cpg := graph.NewCPG()
	externalDef := &graph.Node{
		ID: "edef", Kind: graph.NodeFunction, Name: "foo", File: "src/other.c",
		Line: 3, EndLine: 8, Language: "c",
	}
	implStatic := &graph.Node{
		ID: "sdef", Kind: graph.NodeFunction, Name: "foo", File: "src/impl.c",
		Line: 2, EndLine: 4, Language: "c",
		Properties: map[string]string{"is_static": "true"},
	}
	callSite := &graph.Node{
		ID: "cs", Kind: graph.NodeCallSite, Name: "foo", File: "src/main.c",
		Line: 5, Language: "c",
		// impl.c is included under #ifdef; membership is possible.
		Properties: map[string]string{"tu_cond_includes": `["impl.c"]`},
	}
	for _, n := range []*graph.Node{externalDef, implStatic, callSite} {
		if err := cpg.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	(&Builder{}).resolveCallEdges(cpg)

	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	if !targets[implStatic.ID] {
		t.Errorf("a conditionally included static must remain a possible target, got %v", targets)
	}
	if !targets[externalDef.ID] {
		t.Errorf("the external definition must also remain a candidate, got %v", targets)
	}
}

func TestResolveCallEdgesTransitiveIncluderChain(t *testing.T) {
	dir := t.TempDir()
	// api.h declares foo and calls it; wrapper.h only includes api.h.
	if err := os.WriteFile(filepath.Join(dir, "api.h"), []byte("int foo(void);\n\nstatic int use(void) { return foo(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wrapper.h"), []byte("#include \"api.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// a.c pulls wrapper.h (and with it api.h) and defines static foo.
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int foo(void);\n\n#include \"wrapper.h\"\n\nstatic int foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.c"), []byte("int foo(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	var callSite *graph.Node
	for _, n := range cpg.NodesByKind(graph.NodeCallSite) {
		if n.Name == "foo" && n.File == "api.h" {
			callSite = n
		}
	}
	if callSite == nil {
		t.Fatal("foo call site in api.h not found")
	}
	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	aStatic := ""
	bExternal := ""
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.Properties["is_prototype"] == "true" {
			continue
		}
		if n.File == "a.c" {
			aStatic = n.ID
		}
		if n.File == "b.c" {
			bExternal = n.ID
		}
	}
	if aStatic == "" || !targets[aStatic] {
		t.Errorf("the transitive includer's static must remain a target, got %v", targets)
	}
	if len(targets) == 1 && targets[bExternal] {
		t.Error("the unrelated external definition must not be the sole certain target")
	}
}

func TestResolveCallEdgesStaticThroughTransitiveInclude(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "impl.c"), []byte("static int foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wrapper.h"), []byte("#include \"impl.c\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte("static int foo(void);\n\n#include \"wrapper.h\"\n\nint call(void) { return foo(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.c"), []byte("int foo(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	var callSite *graph.Node
	for _, n := range cpg.NodesByKind(graph.NodeCallSite) {
		if n.Name == "foo" && n.File == "main.c" {
			callSite = n
		}
	}
	if callSite == nil {
		t.Fatal("foo call site in main.c not found")
	}
	targets := make(map[string]bool)
	for _, e := range cpg.OutEdges(callSite.ID) {
		if e.Kind == graph.EdgeCalls {
			targets[e.To] = true
		}
	}
	implStatic := ""
	otherExternal := ""
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.Properties["is_prototype"] == "true" {
			continue
		}
		if n.File == "impl.c" {
			implStatic = n.ID
		}
		if n.File == "other.c" {
			otherExternal = n.ID
		}
	}
	if implStatic == "" || !targets[implStatic] {
		t.Errorf("the transitively included static must be the target, got %v", targets)
	}
	if len(targets) == 1 && targets[otherExternal] {
		t.Error("the external definition must not be the sole certain target")
	}
}

func TestReconcileInheritedLinkageFromIncluderDeclaration(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "impl.h"), []byte("int foo(void);\n\nint foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int foo(void);\n\n#include \"impl.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	found := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "impl.h" || n.Properties["is_prototype"] == "true" {
			continue
		}
		found = true
		if n.Properties["is_static"] != "true" || n.IsExported {
			t.Errorf("header definition must inherit linkage from the includer's declaration: %+v", n)
		}
	}
	if !found {
		t.Fatal("impl.h foo definition not found")
	}
}

func TestReconcileInheritedLinkageSharedHeaderNoContamination(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "common.h"), []byte("int foo(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// a.c defines static foo before including common.h.
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int foo(void) { return 1; }\n\n#include \"common.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// b.c includes common.h and defines an external foo.
	if err := os.WriteFile(filepath.Join(dir, "b.c"), []byte("#include \"common.h\"\n\nint foo(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	foundProto := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" {
			continue
		}
		if n.File == "common.h" && n.Properties["is_prototype"] == "true" {
			foundProto = true
			if n.Properties["is_static"] == "true" {
				t.Errorf("the shared header prototype must not receive a.c's linkage: %+v", n)
			}
		}
		if n.File == "b.c" && n.Properties["is_prototype"] != "true" &&
			(n.Properties["is_static"] == "true" || !n.IsExported) {
			t.Errorf("b.c's external definition must not inherit a.c's static linkage through the shared header: %+v", n)
		}
	}
	if !foundProto {
		t.Fatal("api.h foo prototype not found")
	}
}

func TestReconcileInheritedLinkageTURootCounting(t *testing.T) {
	dir := t.TempDir()
	// impl.h is reachable through wrapper.h from a.c: one TU root.
	if err := os.WriteFile(filepath.Join(dir, "impl.h"), []byte("int foo(void);\n\nint foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wrapper.h"), []byte("#include \"impl.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int foo(void);\n\n#include \"wrapper.h\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	found := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "impl.h" || n.Properties["is_prototype"] == "true" {
			continue
		}
		found = true
		if n.Properties["is_static"] != "true" || n.IsExported {
			t.Errorf("one TU root through a wrapper must still establish linkage: %+v", n)
		}
	}
	if !found {
		t.Fatal("impl.h foo definition not found")
	}
}

func TestReconcileInheritedLinkageConditionalConsumerShares(t *testing.T) {
	dir := t.TempDir()
	// api.h shared between a.c (unconditional, static) and b.c (conditional).
	if err := os.WriteFile(filepath.Join(dir, "api.h"), []byte("int foo(void);\n\nint use(void) { return foo(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte("static int foo(void);\n\n#include \"api.h\"\n\nstatic int foo(void) { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.c"), []byte("#ifdef USE_API\n#include \"api.h\"\n#endif\n\nint foo(void) { return 2; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder()
	cpg, err := b.BuildFromDir(dir)
	if err != nil {
		t.Fatalf("BuildFromDir failed: %v", err)
	}
	foundProto := false
	for _, n := range cpg.NodesByKind(graph.NodeFunction) {
		if n.Name != "foo" || n.File != "api.h" {
			continue
		}
		if n.Properties["is_prototype"] == "true" {
			foundProto = true
			if n.Properties["is_static"] == "true" {
				t.Errorf("a conditional consumer makes the header shared; linkage from a.c must not apply: %+v", n)
			}
		}
	}
	if !foundProto {
		t.Fatal("api.h foo prototype not found")
	}
}
