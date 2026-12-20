package parser

import (
	"strings"
	"testing"

	"github.com/ugiordan/architecture-analyzer/pkg/graph"
)

func TestGoDocCommentExtraction(t *testing.T) {
	src := []byte(`package main

// Serve starts the HTTP server.
// It blocks until the context is cancelled.
func Serve() {}

/* Legacy wraps the old path. */
func Legacy() {}

func helper() {}
`)
	p := NewGoParser()
	result, err := p.ParseFile("server.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	fns := result.Functions
	if len(fns) != 3 {
		t.Fatalf("expected 3 functions, got %d", len(fns))
	}
	byName := map[string]*struct {
		Doc        string
		IsExported bool
	}{}
	for _, fn := range fns {
		byName[fn.Name] = &struct {
			Doc        string
			IsExported bool
		}{fn.Doc, fn.IsExported}
	}
	if d := byName["Serve"]; d.Doc != "Serve starts the HTTP server.\nIt blocks until the context is cancelled." || !d.IsExported {
		t.Errorf("Serve: doc=%q exported=%v", byName["Serve"].Doc, byName["Serve"].IsExported)
	}
	if d := byName["Legacy"]; d.Doc != "Legacy wraps the old path." || !d.IsExported {
		t.Errorf("Legacy: doc=%q exported=%v", d.Doc, d.IsExported)
	}
	if d := byName["helper"]; d.Doc != "" || d.IsExported {
		t.Errorf("helper: doc=%q exported=%v", d.Doc, d.IsExported)
	}
}

func TestGoDocCommentNotAdjacent(t *testing.T) {
	src := []byte(`package main

// Floating comment separated by a blank line.

func Serve() {}
`)
	p := NewGoParser()
	result, err := p.ParseFile("server.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if len(result.Functions) != 1 || result.Functions[0].Doc != "" {
		t.Errorf("non-adjacent comment must not become a doc, got %+v", result.Functions)
	}
}

func TestRustDocCommentExtraction(t *testing.T) {
	src := []byte(`
/// Serves incoming requests.
/// Retries on transient failures.
pub fn serve() {}

// Plain comments are not docs.
pub fn other() {}

pub(crate) fn visible() {}

fn private() {}
`)
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*struct {
		Doc        string
		IsExported bool
	}{}
	for _, fn := range result.Functions {
		byName[fn.Name] = &struct {
			Doc        string
			IsExported bool
		}{fn.Doc, fn.IsExported}
	}
	if d, ok := byName["serve"]; !ok || d.Doc != "Serves incoming requests.\nRetries on transient failures." || !d.IsExported {
		t.Errorf("serve: %+v", byName["serve"])
	}
	if d, ok := byName["other"]; !ok || d.Doc != "" {
		t.Errorf("plain // must not be a doc: %+v", byName["other"])
	}
	if d, ok := byName["visible"]; !ok || d.Doc != "" || d.IsExported {
		t.Errorf("pub(crate) is not exported API: %+v", byName["visible"])
	}
	if d, ok := byName["private"]; !ok || d.IsExported {
		t.Errorf("private fn must not be exported: %+v", byName["private"])
	}
}

func TestPythonDocstringExtraction(t *testing.T) {
	src := []byte(`
def serve():
    """Serve the request.

    Blocks until done.
    """

def _internal():
    "no doc convention for internals"

def plain():
    pass
`)
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*struct {
		Doc        string
		IsExported bool
	}{}
	for _, fn := range result.Functions {
		byName[fn.Name] = &struct {
			Doc        string
			IsExported bool
		}{fn.Doc, fn.IsExported}
	}
	if d, ok := byName["serve"]; !ok || d.Doc != "Serve the request.\n\nBlocks until done." || !d.IsExported {
		t.Errorf("serve: %+v", byName["serve"])
	}
	if d, ok := byName["_internal"]; !ok || d.IsExported {
		t.Errorf("_internal must not be exported: %+v", byName["_internal"])
	}
	if d, ok := byName["plain"]; !ok || d.Doc != "" {
		t.Errorf("plain: %+v", byName["plain"])
	}
}

func TestRustOrdinaryCommentsNotDocs(t *testing.T) {
	src := []byte(`
//// Ordinary comment with extra slashes.
pub fn a() {}

/*** Ordinary block comment. ***/
pub fn b() {}

/// Real doc.
#[inline]
pub fn c() {}
`)
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["a"] != "" {
		t.Errorf("//// must not be a doc, got %q", byName["a"])
	}
	if byName["b"] != "" {
		t.Errorf("/*** must not be a doc, got %q", byName["b"])
	}
	if byName["c"] != "Real doc." {
		t.Errorf("doc must survive an intervening attribute, got %q", byName["c"])
	}
}

func TestPythonPrefixedDocstrings(t *testing.T) {
	src := []byte(`
def raw():
    r"""Use C:\tmp path."""

def formatted():
    f"status {1}"

def bytes_lit():
    b"payload"

def concat():
    ("Serve " "requests.")
`)
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["raw"] != `Use C:\tmp path.` {
		t.Errorf("raw docstring mishandled: %q", byName["raw"])
	}
	if byName["formatted"] != "" {
		t.Errorf("f-string must not be a docstring, got %q", byName["formatted"])
	}
	if byName["bytes_lit"] != "" {
		t.Errorf("bytes literal must not be a docstring, got %q", byName["bytes_lit"])
	}
	if byName["concat"] != "Serve requests." {
		t.Errorf("concatenated docstring mishandled: %q", byName["concat"])
	}
}

func TestTypeScriptExportedDocAndClause(t *testing.T) {
	src := []byte(`
/** Serve handles the export. */
export function serve() {}

function internal() {}
export { internal as publicAPI };

function localOnly() {}
export { localOnly } from "./other";

function exported() {}
export default exported;

function outer() {
	function serve() {}
}
export { serve };
`)
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string][]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = append(byName[fn.Name], fn)
	}
	serveTop := byName["serve"][0]
	if !serveTop.IsExported || serveTop.Doc != "Serve handles the export." {
		t.Errorf("inline export doc/export wrong: %+v", serveTop)
	}
	if len(byName["internal"]) != 1 || !byName["internal"][0].IsExported {
		t.Errorf("export-clause name must be exported: %+v", byName["internal"])
	}
	if len(byName["localOnly"]) != 1 || byName["localOnly"][0].IsExported {
		t.Errorf("re-export must not mark the local function: %+v", byName["localOnly"])
	}
	if len(byName["exported"]) != 1 || !byName["exported"][0].IsExported {
		t.Errorf("default identifier export must be exported: %+v", byName["exported"])
	}
	for _, serve := range byName["serve"][1:] {
		if serve.IsExported {
			t.Errorf("nested same-name function must stay unexported: %+v", serve)
		}
	}
}

func TestRustBlankLineAfterAttributeEndsDocRun(t *testing.T) {
	src := []byte("/// Floating.\n#[inline]\n\npub fn serve() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name == "serve" && fn.Doc != "" {
			t.Errorf("blank line before the function must end the doc run, got %q", fn.Doc)
		}
	}
}

func TestPythonDocstringEdgeCases(t *testing.T) {
	src := []byte(`
def commented():
    (
        # explanation
        "Serve requests."
    )

def tuple_first():
    "not documentation", 1
`)
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["commented"] != "Serve requests." {
		t.Errorf("comment inside parens must not break the docstring, got %q", byName["commented"])
	}
	if byName["tuple_first"] != "" {
		t.Errorf("tuple expression is not a docstring, got %q", byName["tuple_first"])
	}
}

func TestRustBlankLineEndsDocRun(t *testing.T) {
	src := []byte("/// Floating.\n\npub fn serve() {}\n\n/// Attached.\npub fn other() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["serve"] != "" {
		t.Errorf("blank line must end the doc run, got %q", byName["serve"])
	}
	if byName["other"] != "Attached." {
		t.Errorf("adjacent doc must be kept, got %q", byName["other"])
	}
}

func TestTypeScriptArrowExportMetadata(t *testing.T) {
	src := []byte(`
/** Serve handles the export. */
export const serve = () => {};

/** Clause export. */
const handler = () => {};
export { handler };

const privateOne = () => {};
`)
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn
	}
	serve := byName["serve"]
	if serve == nil || !serve.IsExported || serve.Doc != "Serve handles the export." {
		t.Errorf("inline arrow export metadata wrong: %+v", serve)
	}
	handler := byName["handler"]
	if handler == nil || !handler.IsExported || handler.Doc != "Clause export." {
		t.Errorf("clause-exported arrow metadata wrong: %+v", handler)
	}
	privateOne := byName["privateOne"]
	if privateOne == nil || privateOne.IsExported {
		t.Errorf("unexported arrow must stay unexported: %+v", privateOne)
	}
}

func TestGoTrailingCommentNotDoc(t *testing.T) {
	src := []byte(`package main

func A() {} // A implementation note

// B does something.
func B() {}
`)
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["B"] != "B does something." {
		t.Errorf("standalone lead comment must be kept, got %q", byName["B"])
	}
	if strings.Contains(byName["B"], "A implementation note") {
		t.Errorf("trailing comment leaked into B's doc: %q", byName["B"])
	}
}

func TestRustSameRowAttributeTransparent(t *testing.T) {
	src := []byte("/// Serve requests.\n#[inline] pub fn serve() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if serve.Doc != "Serve requests." {
		t.Errorf("same-row attribute must be transparent, got %q", serve.Doc)
	}
}

func TestCDocAndExported(t *testing.T) {
	src := []byte(`#include "api.h"

/** Serve the request. */
int serve(int c) { return c; }

/// Internal helper.
static int helper(int c) { return c; }
`)
	p := NewCParser()
	result, err := p.ParseFile("svc.c", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn
	}
	serve := byName["serve"]
	if serve == nil || serve.Doc != "Serve the request." || !serve.IsExported {
		t.Errorf("external C definition doc/exported wrong: %+v", serve)
	}
	helper := byName["helper"]
	if helper == nil || helper.Doc != "Internal helper." || helper.IsExported {
		t.Errorf("static C definition doc/exported wrong: %+v", helper)
	}
}

func TestTypeScriptNestedExportIgnored(t *testing.T) {
	src := []byte(`
function local() {}
declare module "virtual" {
    function local(): void;
    export { local };
}
`)
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name == "local" && fn.IsExported {
			t.Error("nested export clause must not mark the root function exported")
		}
	}
}

func TestGoIndentedDocCommentAccepted(t *testing.T) {
	src := []byte("package main\n\n    // Serve handles requests.\nfunc Serve() {}\n")
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "Serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("Serve not found")
	}
	if serve.Doc != "Serve handles requests." {
		t.Errorf("indented lead comment must be kept, got %q", serve.Doc)
	}
}

func TestJsDocThreeStarExcluded(t *testing.T) {
	src := []byte("/*** Implementation note. */\nexport function serve() {}\n\n/** Real doc. */\nexport function other() {}\n")
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if byName["serve"] != "" {
		t.Errorf("/*** is not JSDoc, got %q", byName["serve"])
	}
	if byName["other"] != "Real doc." {
		t.Errorf("/** must be kept, got %q", byName["other"])
	}
}

func TestRustSameRowBlockDoc(t *testing.T) {
	src := []byte("/** Serve requests. */ pub fn serve() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if serve.Doc != "Serve requests." {
		t.Errorf("same-row block doc must be kept, got %q", serve.Doc)
	}
}

func TestRustOrdinaryCommentTransparentBetweenDocs(t *testing.T) {
	src := []byte("/// Serve requests.\n// Implementation note.\npub fn serve() {}\n\n// Only ordinary.\npub fn other() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if _, ok := byName["serve"]; !ok {
		t.Fatal("serve not found")
	}
	if byName["serve"] != "Serve requests." {
		t.Errorf("ordinary comment must not break the doc run, got %q", byName["serve"])
	}
	if _, ok := byName["other"]; !ok {
		t.Fatal("other not found")
	}
	if byName["other"] != "" {
		t.Errorf("ordinary comment alone must not be documentation, got %q", byName["other"])
	}
}

func TestGoDocPreservesIndentation(t *testing.T) {
	src := []byte("package main\n\n// Example:\n//\n//\tcode := f(x)\nfunc Serve() {}\n")
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "Serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("Serve not found")
	}
	if !strings.Contains(serve.Doc, "Example:") || !strings.Contains(serve.Doc, "\tcode := f(x)") {
		t.Errorf("relative indentation must be preserved, got %q", serve.Doc)
	}
}

func TestPythonDocstringPreservesRelativeIndentation(t *testing.T) {
	src := []byte(`
def example():
    """
    Usage:

        x = f(1)

    Done.
    """
`)
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var example *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "example" {
			example = fn
		}
	}
	if example == nil {
		t.Fatal("example not found")
	}
	if !strings.Contains(example.Doc, "    x = f(1)") {
		t.Errorf("relative indentation must be preserved, got %q", example.Doc)
	}
}

func TestPythonDocstringTabExpansion(t *testing.T) {
	// The tab (expanding to 8 columns) and the 8-space line share the
	// same margin, so both dedent equally and end up flush.
	src := []byte("def example():\n    \"\"\"Summary.\n    \tDetails.\n        Next.\n    \"\"\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var example *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "example" {
			example = fn
		}
	}
	if example == nil {
		t.Fatal("example not found")
	}
	if !strings.Contains(example.Doc, "Summary.\nDetails.\nNext.") {
		t.Errorf("tab expansion must equalize indentation, got %q", example.Doc)
	}
}

func TestPythonDocstringMarginIncludesSummaryLine(t *testing.T) {
	src := []byte("def example():\n    \"\"\"\n    Usage:\n\n        x = f(1)\n    \"\"\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var example *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "example" {
			example = fn
		}
	}
	if example == nil {
		t.Fatal("example not found")
	}
	// The margin (4, from "    Usage:") is measured before blank-line
	// removal, so the code block keeps its 4-column relative indent.
	if !strings.Contains(example.Doc, "Usage:\n\n    x = f(1)") {
		t.Errorf("margin must include the summary line, got %q", example.Doc)
	}
}

func TestGoBlockCommentPreservesCodeIndentation(t *testing.T) {
	src := []byte(`package main

/*
Example:

    x := f()
*/
func Serve() {}
`)
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "Serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("Serve not found")
	}
	if !strings.Contains(serve.Doc, "Example:") || !strings.Contains(serve.Doc, "    x := f()") {
		t.Errorf("undecorated block comment must keep relative indentation, got %q", serve.Doc)
	}
}

func TestGoDocCommentPreservesExtraSlashes(t *testing.T) {
	src := []byte("package main\n\n// /api/path is the endpoint.\nfunc Serve() {}\n")
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "Serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("Serve not found")
	}
	if serve.Doc != "/api/path is the endpoint." {
		t.Errorf("the third slash belongs to the text, got %q", serve.Doc)
	}
}

func TestCDocCommentRejectsTrailingMemberMarkers(t *testing.T) {
	src := []byte("int value;\n/**< Value documentation. */\nint run(void) { return value; }\n\n/// Real doc.\nint walk(void) { return 0; }\n")
	p := NewCParser()
	result, err := p.ParseFile("svc.c", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		if fn.Properties["is_prototype"] != "true" {
			byName[fn.Name] = fn.Doc
		}
	}
	if _, ok := byName["run"]; !ok {
		t.Fatal("run not found")
	}
	if byName["run"] != "" {
		t.Errorf("trailing-member marker must not attach to the next function, got %q", byName["run"])
	}
	if _, ok := byName["walk"]; !ok {
		t.Fatal("walk not found")
	}
	if byName["walk"] != "Real doc." {
		t.Errorf("ordinary leading doc must be kept, got %q", byName["walk"])
	}
}

func TestGoBlockCommentPreservesTextAsterisks(t *testing.T) {
	src := []byte("package main\n\n/*\n**Warning:** resets state.\n*/\nfunc Serve() {}\n")
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "Serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("Serve not found")
	}
	if !strings.Contains(serve.Doc, "**Warning:** resets state.") {
		t.Errorf("text asterisks must be preserved, got %q", serve.Doc)
	}
}

func TestPythonDocstringDecodesEscapes(t *testing.T) {
	src := []byte("def serve():\n    \"Summary.\\nDetails.\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if !strings.Contains(serve.Doc, "Summary.\nDetails.") {
		t.Errorf("non-raw escapes must be decoded, got %q", serve.Doc)
	}
}

func TestPythonRawDocstringKeepsBackslashes(t *testing.T) {
	src := []byte("def serve():\n    r\"Use C:\\tmp.\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if serve.Doc != `Use C:\tmp.` {
		t.Errorf("raw backslashes must survive, got %q", serve.Doc)
	}
}

func TestRustCompactBlockDocMarker(t *testing.T) {
	src := []byte("/**Summary*/\npub fn serve() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if serve.Doc != "Summary" {
		t.Errorf("full /** marker must be removed, got %q", serve.Doc)
	}
}

func TestPythonDocstringNumericAndUnicodeEscapes(t *testing.T) {
	src := []byte("def serve():\n    \"\\u0041\\x42\\103\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	var serve *graph.Node
	for _, fn := range result.Functions {
		if fn.Name == "serve" {
			serve = fn
		}
	}
	if serve == nil {
		t.Fatal("serve not found")
	}
	if serve.Doc != "ABC" {
		t.Errorf("numeric and Unicode escapes must decode, got %q", serve.Doc)
	}
}

func TestRustEmptyBlockCommentTransparent(t *testing.T) {
	src := []byte("/**/\npub fn serve() {}\n\n/// Real doc.\npub fn other() {}\n")
	p := NewRustParser()
	result, err := p.ParseFile("lib.rs", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if _, ok := byName["serve"]; !ok {
		t.Fatal("serve not found")
	}
	if byName["serve"] != "" {
		t.Errorf("empty block comment must not document, got %q", byName["serve"])
	}
	if _, ok := byName["other"]; !ok {
		t.Fatal("other not found")
	}
	if byName["other"] != "Real doc." {
		t.Errorf("real doc must be kept, got %q", byName["other"])
	}
}

func TestPythonDocstringHexTwoDigitsAndNamedEscapes(t *testing.T) {
	src := []byte("def serve():\n    \"\\x41BC\"\n\ndef named():\n    \"\\N{LATIN CAPITAL LETTER A}\\N{DIGIT THREE}\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]string{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.Doc
	}
	if _, ok := byName["serve"]; !ok {
		t.Fatal("serve not found")
	}
	if byName["serve"] != "ABC" {
		t.Errorf("hex escape must consume exactly two digits, got %q", byName["serve"])
	}
	if _, ok := byName["named"]; !ok {
		t.Fatal("named not found")
	}
	if byName["named"] != "A3" {
		t.Errorf("named escapes must decode, got %q", byName["named"])
	}
}

func TestPythonDocstringNonAsciiEscapeIsUTF8(t *testing.T) {
	src := []byte("def serve():\n    \"\\xE9\\351\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "serve" {
			continue
		}
		if !strings.ContainsRune(fn.Doc, 'é') || fn.Doc != "éé" {
			t.Errorf("numeric escapes must encode as UTF-8 runes, got %q", fn.Doc)
		}
		return
	}
	t.Fatal("serve not found")
}

func TestPythonDocstringPunctuationNamesAndCRLF(t *testing.T) {
	src := []byte("def f():\n    \"\\N{LEFT CURLY BRACKET}\\N{RIGHT CURLY BRACKET}\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "f" {
			continue
		}
		if fn.Doc != "{}" {
			t.Errorf("punctuation names must decode, got %q", fn.Doc)
		}
		return
	}
	t.Fatal("f not found")
}

func TestPythonDocstringCRLFContinuation(t *testing.T) {
	// Physical CRLF: backslash + line ending is a continuation, so the
	// docstring value is "ab".
	content := []byte("def f():\r\n    \"a\\\r\nb\"\r\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "f" {
			continue
		}
		if fn.Doc != "ab" {
			t.Errorf("CRLF continuation must decode to ab, got %q", fn.Doc)
		}
		return
	}
	t.Fatal("f not found")
}

func TestTypeScriptMethodDocsAndParenthesizedDefault(t *testing.T) {
	src := []byte(`
class Service {
    /** Handles requests. */
    handle() {}
}

function serve() {}
export default (serve);
`)
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn
	}
	handle, ok := byName["handle"]
	if !ok {
		t.Fatal("handle method not found")
	}
	if handle.Doc != "Handles requests." {
		t.Errorf("class method must carry its JSDoc, got %q", handle.Doc)
	}
	serve, ok := byName["serve"]
	if !ok {
		t.Fatal("serve not found")
	}
	if !serve.IsExported {
		t.Error("parenthesized default export must mark the function exported")
	}
}

func TestTypeScriptNestedParenthesizedDefaultExport(t *testing.T) {
	src := []byte("function serve() {}\nexport default ((serve));\n")
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name == "serve" && !fn.IsExported {
			t.Error("nested parenthesized default export must mark the function exported")
		}
	}
}

func TestPythonDocstringLatinDiacriticNames(t *testing.T) {
	src := []byte("def f():\n    \"\\N{LATIN SMALL LETTER E WITH ACUTE}\"\n")
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "f" {
			continue
		}
		if !strings.ContainsRune(fn.Doc, 'é') {
			t.Errorf("precomposed Latin diacritic names must decode, got %q", fn.Doc)
		}
		return
	}
	t.Fatal("f not found")
}

func TestPythonNestedFunctionNotExported(t *testing.T) {
	src := []byte(`
def outer():
    def helper():
        return 1
    return helper

def module_level():
    return 2
`)
	p := NewPythonParser()
	result, err := p.ParseFile("svc.py", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]bool{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn.IsExported
	}
	if byName["helper"] {
		t.Error("a function local to another function must not be exported")
	}
	if !byName["module_level"] {
		t.Error("module-level public functions must stay exported")
	}
}

func TestGoDocCommentFirstLineIndentationPreserved(t *testing.T) {
	src := []byte("package main\n\n//\tindented first\n//\tindented second\nfunc Serve() {}\n")
	p := NewGoParser()
	result, err := p.ParseFile("main.go", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	for _, fn := range result.Functions {
		if fn.Name != "Serve" {
			continue
		}
		if fn.Doc != "\tindented first\n\tindented second" {
			t.Errorf("first-line indentation must be preserved, got %q", fn.Doc)
		}
		return
	}
	t.Fatal("Serve not found")
}

func TestTypeScriptArrayBindingNotFunction(t *testing.T) {
	src := []byte("const callbacks = [() => {}];\nexport { callbacks };\n\nconst handler = () => {};\nexport { handler };\n")
	p := NewTypeScriptParser()
	result, err := p.ParseFile("svc.ts", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	byName := map[string]*graph.Node{}
	for _, fn := range result.Functions {
		byName[fn.Name] = fn
	}
	if cb, ok := byName["callbacks"]; ok && cb.IsExported {
		t.Error("an array binding containing arrows is data, not an exported function")
	}
	if h, ok := byName["handler"]; !ok || !h.IsExported {
		t.Errorf("direct arrow initializers must stay exported: %+v", byName["handler"])
	}
}
