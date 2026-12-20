package parser

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ugiordan/architecture-analyzer/pkg/graph"
)

func TestCParserParseFile(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if len(result.Functions) < 5 {
		t.Errorf("expected at least 5 functions, got %d", len(result.Functions))
		for _, fn := range result.Functions {
			t.Logf("  function: %s", fn.Name)
		}
	}

	names := make(map[string]bool)
	for _, fn := range result.Functions {
		names[fn.Name] = true
	}
	for _, expected := range []string{"add", "create_message", "process_config", "main", "helper_func", "create_matrix"} {
		if !names[expected] {
			t.Errorf("expected function %q not found", expected)
		}
	}

	if len(result.CallSites) == 0 {
		t.Error("expected call sites, got 0")
	}
}

func TestCParserFunctionDetails(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var addFn *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "add" {
			addFn = fn
			break
		}
	}
	if addFn == nil {
		t.Fatal("expected to find add function")
	}

	if addFn.Language != "c" {
		t.Errorf("expected language 'c', got %q", addFn.Language)
	}
	if addFn.EndLine <= addFn.Line {
		t.Errorf("expected EndLine > Line, got Line=%d EndLine=%d", addFn.Line, addFn.EndLine)
	}
	if addFn.ReturnType != "int" {
		t.Errorf("expected return type 'int', got %q", addFn.ReturnType)
	}

	if len(addFn.ParamNames) != 2 {
		t.Fatalf("expected 2 param names, got %d: %v", len(addFn.ParamNames), addFn.ParamNames)
	}
	if addFn.ParamNames[0] != "x" || addFn.ParamNames[1] != "y" {
		t.Errorf("expected params [x, y], got %v", addFn.ParamNames)
	}
	if len(addFn.ParamTypes) != 2 {
		t.Fatalf("expected 2 param types, got %d: %v", len(addFn.ParamTypes), addFn.ParamTypes)
	}
}

func TestCParserDetectsCallSites(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	callNames := make(map[string]bool)
	for _, cs := range result.CallSites {
		callNames[cs.Name] = true
	}

	for _, expected := range []string{"helper_func", "malloc", "snprintf", "printf", "free", "add", "create_message", "process_config", "complex_function"} {
		if !callNames[expected] {
			t.Errorf("expected call to %q not found", expected)
		}
	}
}

func TestCParserDetectsTestFunctions(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var testFn *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "test_add" {
			testFn = fn
			break
		}
	}
	if testFn == nil {
		t.Fatal("expected to find test_add function")
	}
	if !testFn.IsTest {
		t.Error("expected test_add to be marked as test")
	}
}

func TestCParserDetectsStaticFunctions(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var helperFn *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "helper_func" {
			helperFn = fn
			break
		}
	}
	if helperFn == nil {
		t.Fatal("expected to find helper_func")
	}
	if helperFn.Properties["is_static"] != "true" {
		t.Error("expected helper_func to have is_static property")
	}
}

func TestCParserComputesComplexity(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	// complex_function has: base(1) + for(1) + if(1) + &&(1) + while(1) = 5
	// (else-if is not double-counted; || is not counted, consistent with Go/Rust)
	expected := map[string]int{
		"helper_func":      1,
		"add":              1,
		"complex_function": 5,
		"create_message":   2,
	}

	for _, fn := range result.Functions {
		if want, ok := expected[fn.Name]; ok {
			if fn.Complexity != want {
				t.Errorf("function %s: complexity = %d, want %d", fn.Name, fn.Complexity, want)
			}
			delete(expected, fn.Name)
		}
	}
	for name := range expected {
		t.Errorf("function %s not found in parse result", name)
	}
}

func TestCParserExtractsStructs(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if len(result.StructLiterals) == 0 {
		t.Fatal("expected struct definitions, got 0")
	}

	var configStruct *graph.Node
	for _, sl := range result.StructLiterals {
		if sl.Name == "config" {
			configStruct = sl
			break
		}
	}
	if configStruct == nil {
		t.Fatal("expected to find config struct")
	}

	fieldMap := make(map[string]bool)
	for _, f := range configStruct.FieldNames {
		fieldMap[f] = true
	}
	for _, expected := range []string{"port", "hostname", "max_connections"} {
		if !fieldMap[expected] {
			t.Errorf("expected field %q in config struct, got %v", expected, configStruct.FieldNames)
		}
	}
}

func TestCParserExtractsFunctionPointerStructFields(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var opsStruct *graph.Node
	for _, sl := range result.StructLiterals {
		if sl.Name == "ops" {
			opsStruct = sl
			break
		}
	}
	if opsStruct == nil {
		t.Fatal("expected to find ops struct")
	}

	fieldMap := make(map[string]bool)
	for _, f := range opsStruct.FieldNames {
		fieldMap[f] = true
	}
	for _, expected := range []string{"read", "write", "close"} {
		if !fieldMap[expected] {
			t.Errorf("expected field %q in ops struct, got %v", expected, opsStruct.FieldNames)
		}
	}
}

func TestCParserParsesHeaders(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_header.h")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_header.h", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if len(result.Functions) == 0 {
		t.Error("expected function prototypes from header, got 0")
	}

	names := make(map[string]bool)
	for _, fn := range result.Functions {
		names[fn.Name] = true
	}
	for _, expected := range []string{"add", "create_message", "process_config", "complex_function", "create_matrix"} {
		if !names[expected] {
			t.Errorf("expected prototype %q not found", expected)
		}
	}

	// Prototypes should have EndLine == Line
	for _, fn := range result.Functions {
		if fn.Properties["is_prototype"] == "true" && fn.EndLine != fn.Line {
			t.Errorf("prototype %s: expected EndLine == Line, got Line=%d EndLine=%d", fn.Name, fn.Line, fn.EndLine)
		}
	}

	// Verify prototype parameter extraction
	for _, fn := range result.Functions {
		if fn.Name == "add" && fn.Properties["is_prototype"] == "true" {
			if len(fn.ParamNames) != 2 {
				t.Errorf("prototype add: expected 2 params, got %d: %v", len(fn.ParamNames), fn.ParamNames)
			}
			if len(fn.ParamTypes) != 2 {
				t.Errorf("prototype add: expected 2 param types, got %d: %v", len(fn.ParamTypes), fn.ParamTypes)
			}
		}
	}

	// Verify pointer return types on prototypes
	for _, fn := range result.Functions {
		if fn.Name == "create_message" && fn.Properties["is_prototype"] == "true" {
			if !strings.Contains(fn.ReturnType, "*") {
				t.Errorf("prototype create_message: expected pointer return type, got %q", fn.ReturnType)
			}
		}
		if fn.Name == "create_matrix" && fn.Properties["is_prototype"] == "true" {
			if !strings.Contains(fn.ReturnType, "**") {
				t.Errorf("prototype create_matrix: expected double-pointer return type, got %q", fn.ReturnType)
			}
		}
	}

	// Should also find the buffer struct
	if len(result.StructLiterals) == 0 {
		t.Error("expected struct definitions from header, got 0")
	}
	var bufStruct *graph.Node
	for _, sl := range result.StructLiterals {
		if sl.Name == "buffer" {
			bufStruct = sl
			break
		}
	}
	if bufStruct == nil {
		t.Fatal("expected to find buffer struct")
	}
	if len(bufStruct.FieldNames) != 3 {
		t.Errorf("expected 3 fields in buffer struct, got %d: %v", len(bufStruct.FieldNames), bufStruct.FieldNames)
	}
}

func TestCParserLanguageAndExtensions(t *testing.T) {
	p := NewCParser()
	if p.Language() != "c" {
		t.Errorf("expected language 'c', got %q", p.Language())
	}
	exts := p.Extensions()
	if len(exts) != 2 {
		t.Errorf("expected 2 extensions, got %v", exts)
	}
	extMap := make(map[string]bool)
	for _, e := range exts {
		extMap[e] = true
	}
	if !extMap[".c"] || !extMap[".h"] {
		t.Errorf("expected extensions [.c, .h], got %v", exts)
	}
}

func TestCParserPointerReturnType(t *testing.T) {
	content, err := os.ReadFile("../../testdata/c_sample.c")
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	p := NewCParser()
	result, err := p.ParseFile("testdata/c_sample.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	// Single pointer: char *create_message(...)
	var msgFn *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "create_message" {
			msgFn = fn
			break
		}
	}
	if msgFn == nil {
		t.Fatal("expected to find create_message function")
	}
	if !strings.Contains(msgFn.ReturnType, "char") {
		t.Errorf("expected return type containing 'char', got %q", msgFn.ReturnType)
	}
	if !strings.Contains(msgFn.ReturnType, "*") {
		t.Errorf("expected return type containing '*', got %q", msgFn.ReturnType)
	}

	// Double pointer: int **create_matrix(...)
	var matrixFn *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "create_matrix" {
			matrixFn = fn
			break
		}
	}
	if matrixFn == nil {
		t.Fatal("expected to find create_matrix function")
	}
	if !strings.Contains(matrixFn.ReturnType, "**") {
		t.Errorf("expected return type containing '**', got %q", matrixFn.ReturnType)
	}
}

func TestCParserClone(t *testing.T) {
	p := NewCParser()
	clone := p.Clone()
	if clone == nil {
		t.Fatal("Clone() returned nil")
	}
	if clone.Language() != "c" {
		t.Errorf("clone language = %q, want 'c'", clone.Language())
	}

	// Verify the clone can actually parse a file
	content := []byte(`int add(int a, int b) { return a + b; }`)
	result, err := clone.ParseFile("test.c", content)
	if err != nil {
		t.Fatalf("Clone ParseFile failed: %v", err)
	}
	if len(result.Functions) != 1 {
		t.Errorf("clone: expected 1 function, got %d", len(result.Functions))
	}
}

func TestCParserVoidParam(t *testing.T) {
	p := NewCParser()
	content := []byte(`int main(void) { return 0; }`)
	result, err := p.ParseFile("test.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if len(result.Functions) != 1 {
		t.Fatalf("expected 1 function, got %d", len(result.Functions))
	}
	fn := result.Functions[0]
	if len(fn.ParamTypes) != 0 {
		t.Errorf("expected empty ParamTypes for main(void), got %v", fn.ParamTypes)
	}
	if len(fn.ParamNames) != 0 {
		t.Errorf("expected empty ParamNames for main(void), got %v", fn.ParamNames)
	}
}

func TestCParserRejectsFunctionPointerVariables(t *testing.T) {
	p := NewCParser()
	content := []byte(`void (*handler)(int);
void foo(void) {
    int (*cmp)(const void *, const void *);
}`)
	result, err := p.ParseFile("test.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	for _, fn := range result.Functions {
		if fn.Name == "handler" || fn.Name == "cmp" {
			t.Errorf("function pointer variable %q should not be extracted as a function", fn.Name)
		}
	}

	// foo should still be extracted
	found := false
	for _, fn := range result.Functions {
		if fn.Name == "foo" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find function foo")
	}
}

func TestCParserParamSliceAlignment(t *testing.T) {
	p := NewCParser()
	content := []byte(`int query(int, const char *sql, float);`)
	result, err := p.ParseFile("test.h", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if len(result.Functions) != 1 {
		t.Fatalf("expected 1 function, got %d", len(result.Functions))
	}
	fn := result.Functions[0]
	if len(fn.ParamNames) != len(fn.ParamTypes) {
		t.Fatalf("ParamNames/ParamTypes length mismatch: names=%d types=%d", len(fn.ParamNames), len(fn.ParamTypes))
	}
	// The named param "sql" should be paired with "const char *"
	for i, name := range fn.ParamNames {
		if name == "sql" && !strings.Contains(fn.ParamTypes[i], "char") {
			t.Errorf("param 'sql' paired with wrong type %q", fn.ParamTypes[i])
		}
	}
}

func TestCParserNoPrototypesInsideFunctions(t *testing.T) {
	p := NewCParser()
	content := []byte(`
void caller(void) {
    extern int helper(int x);
    helper(42);
}
`)
	result, err := p.ParseFile("test.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	for _, fn := range result.Functions {
		if fn.Name == "helper" {
			t.Error("local extern declaration should not be extracted as a prototype")
		}
	}

	found := false
	for _, fn := range result.Functions {
		if fn.Name == "caller" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find function caller")
	}
}

func TestCParserEmptyFile(t *testing.T) {
	p := NewCParser()
	result, err := p.ParseFile("empty.c", []byte{})
	if err != nil {
		t.Fatalf("ParseFile on empty file should not error, got: %v", err)
	}
	if len(result.Functions) != 0 {
		t.Errorf("expected 0 functions from empty file, got %d", len(result.Functions))
	}
}

func TestCParserMaxFileSize(t *testing.T) {
	p := NewCParser()
	huge := make([]byte, MaxFileSize+1)
	_, err := p.ParseFile("huge.c", huge)
	if err == nil {
		t.Error("expected error for file exceeding MaxFileSize")
	}
}

func TestCParserStringArgs(t *testing.T) {
	p := NewCParser()
	content := []byte(`void foo(void) { printf("hello %s", "world"); }`)
	result, err := p.ParseFile("test.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var printfCall *graph.Node
	for _, cs := range result.CallSites {
		if cs.Name == "printf" {
			printfCall = cs
			break
		}
	}
	if printfCall == nil {
		t.Fatal("expected to find printf call site")
	}
	sa := printfCall.Properties["string_args"]
	if sa == "" {
		t.Error("expected string_args property on printf call")
	}
	if !strings.Contains(sa, "hello %s") {
		t.Errorf("expected string_args to contain 'hello %%s', got %q", sa)
	}
}

func TestLooksLikeDataDump(t *testing.T) {
	dump := []byte("const uint8_t cat[] = {\n" +
		strings.Repeat("0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0,\n", 40) +
		"};\n")
	if !looksLikeDataDump(dump) {
		t.Error("expected hex byte-array content to be detected as a data dump")
	}

	code := []byte(strings.Repeat(
		"static int helper(int x) { return x * 2 + 1; }\n"+
			"int caller(void) { return helper(21) + helper(3); }\n", 40))
	if looksLikeDataDump(code) {
		t.Error("expected normal C code to not be detected as a data dump")
	}

	empty := []byte("int main(void) { return 0; }\n")
	if looksLikeDataDump(empty) {
		t.Error("expected short file to not be detected as a data dump")
	}
}

func TestCParserPointerParamDepth(t *testing.T) {
	content := []byte("int main(int argc, char **argv) { return process(argc, argv); }\n")
	p := NewCParser()
	result, err := p.ParseFile("main.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var main *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "main" {
			main = fn
		}
	}
	if main == nil {
		t.Fatal("main not found")
	}
	if len(main.ParamTypes) != 2 || main.ParamTypes[1] != "char **" {
		t.Errorf("expected param types [int, char **], got %v", main.ParamTypes)
	}
	if main.Properties["param_types"] != "int,char **" {
		t.Errorf("unexpected param_types property: %q", main.Properties["param_types"])
	}
}

func TestCParserPriorStaticDeclarationFixesLinkage(t *testing.T) {
	content := []byte(`static int hidden(void);
extern int hidden(void);
int hidden(void) { return 0; }

int visible(void) { return 1; }
`)
	p := NewCParser()
	result, err := p.ParseFile("svc.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string][]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = append(byName[fn.Name], fn)
	}
	if len(byName["hidden"]) != 3 {
		t.Fatalf("expected 3 hidden declarations, got %d", len(byName["hidden"]))
	}
	for _, fn := range byName["hidden"] {
		if fn.IsExported || fn.Properties["is_static"] != "true" {
			t.Errorf("hidden must keep internal linkage at line %d: %+v", fn.Line, fn)
		}
	}
	visible := byName["visible"]
	if len(visible) != 1 || !visible[0].IsExported {
		t.Errorf("visible must stay exported: %+v", visible)
	}
}

func TestCParserConditionalIncludeNotTUEvidence(t *testing.T) {
	content := []byte(`#include "api.h"
#if 0
#include "helper.h"
#endif

int run(void) { return helper(); }
`)
	p := NewCParser()
	result, err := p.ParseFile("client.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, cs := range result.CallSites {
		if cs.Name != "helper" {
			continue
		}
		var includes []string
		if err := json.Unmarshal([]byte(cs.Properties["tu_includes"]), &includes); err != nil {
			t.Fatalf("tu_includes is not valid JSON: %v", err)
		}
		for _, inc := range includes {
			if inc == "helper.h" {
				t.Error("include inside #if 0 must not count as translation-unit evidence")
			}
		}
		found := false
		for _, inc := range includes {
			if inc == "api.h" {
				found = true
			}
		}
		if !found {
			t.Error("unconditional include must be recorded")
		}
		return
	}
	t.Fatal("helper call site not found")
}

func TestCParserConditionalStaticDoesNotFixLinkage(t *testing.T) {
	content := []byte(`#if 0
static int foo(void);
#endif
int foo(void) { return 0; }
`)
	p := NewCParser()
	result, err := p.ParseFile("svc.c", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var def *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "foo" && fn.Properties["is_prototype"] != "true" {
			def = fn
		}
	}
	if def == nil {
		t.Fatal("foo definition not found")
	}
	if def.Properties["is_static"] == "true" || !def.IsExported {
		t.Errorf("inactive static declaration must not fix linkage: %+v", def)
	}
}

func TestCParserUnnamedPointerParamDepth(t *testing.T) {
	content := []byte("void update(char **);\n")
	p := NewCParser()
	result, err := p.ParseFile("proto.h", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "update" {
			continue
		}
		if len(fn.ParamTypes) != 1 || fn.ParamTypes[0] != "char **" {
			t.Errorf("unnamed pointer parameter must keep its depth, got %v", fn.ParamTypes)
		}
		if fn.Properties["param_types"] != "char **" {
			t.Errorf("unexpected param_types property: %q", fn.Properties["param_types"])
		}
		return
	}
	t.Fatal("update not found")
}
