package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/c"

	"github.com/ugiordan/architecture-analyzer/pkg/dataflow"
	"github.com/ugiordan/architecture-analyzer/pkg/graph"
)

// CParser extracts code property graph nodes from C source files using tree-sitter.
// Each goroutine MUST use its own CParser instance (tree-sitter parsers are not thread-safe).
type CParser struct {
	parser *sitter.Parser
}

// NewCParser creates a parser for C source files backed by tree-sitter.
func NewCParser() *CParser {
	p := sitter.NewParser()
	p.SetLanguage(c.GetLanguage())
	return &CParser{parser: p}
}

func (cp *CParser) Language() string     { return "c" }
func (cp *CParser) Extensions() []string { return []string{".c", ".h"} }
func (cp *CParser) Clone() Parser {
	p := sitter.NewParser()
	p.SetLanguage(c.GetLanguage())
	return &CParser{parser: p}
}

// rebuildParser replaces the underlying tree-sitter parser with a fresh
// instance. A stale cancellation flag (set when a previous parse's context
// watcher lost the completion race near its deadline) lives in the old
// parser's memory and is not cleared by Reset, so rebuilding is the only
// way to make the parser usable again.
func (cp *CParser) rebuildParser() {
	old := cp.parser
	p := sitter.NewParser()
	p.SetLanguage(c.GetLanguage())
	cp.parser = p
	if old != nil {
		old.Close()
	}
}

// computeCComplexity counts decision points in a C function body.
// Complexity = 1 (base) + count of: if, for, while, do, switch case, &&, ternary.
func computeCComplexity(node *sitter.Node) int {
	count := 1
	countCDecisionPoints(node, &count)
	return count
}

func countCDecisionPoints(node *sitter.Node, count *int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "if_statement":
		parent := node.Parent()
		if parent == nil || parent.Type() != "else_clause" {
			*count++
		}
	case "for_statement":
		*count++
	case "while_statement":
		*count++
	case "do_statement":
		*count++
	case "case_statement":
		*count++
	case "conditional_expression":
		*count++
	case "binary_expression":
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child != nil && child.Type() == "&&" {
				*count++
				break
			}
		}
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		countCDecisionPoints(node.Child(i), count)
	}
}

// looksLikeDataDump reports whether content is mostly hex byte-array
// data: images and binary blobs compiled into C source as long
// 0x-prefixed initializer lists. Tree-sitter's C error recovery is
// pathological on these files (multi-hour parses on sub-1MB inputs),
// and they contain no functions or calls, so indexing them yields
// nothing while risking a near-infinite parse.
func looksLikeDataDump(content []byte) bool {
	const sample = 128 * 1024
	if len(content) > sample {
		content = content[:sample]
	}
	lines, dump := 0, 0
	for len(content) > 0 {
		line := content
		if i := bytes.IndexByte(content, '\n'); i >= 0 {
			line, content = content[:i], content[i+1:]
		} else {
			content = nil
		}
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		lines++
		if bytes.Count(line, []byte("0x")) >= 4 {
			dump++
		}
	}
	return lines > 16 && dump*10 > lines*7
}

// ParseFile parses a C source file and returns extracted nodes and edges.
func (cp *CParser) ParseFile(path string, content []byte) (*ParseResult, error) {
	if len(content) > MaxFileSize {
		return nil, fmt.Errorf("file too large (%d bytes, max %d)", len(content), MaxFileSize)
	}
	if looksLikeDataDump(content) {
		return &ParseResult{}, nil
	}
	// Bound the parse: tree-sitter's C error recovery is pathological on
	// some generated inputs, and one file must not consume the whole job.
	// Reset first so a previous parse can never leak state into this one.
	cp.parser.Reset()
	parseCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	// Intentionally never call cancel(): the go-tree-sitter watcher
	// goroutine races ctx.Done() against parse completion, and a late
	// cancel can set the parser-wide cancellation flag after a successful
	// parse, poisoning the next file. The watcher exits via the parse
	// completion channel and the timer dies at its deadline on its own.
	_ = cancel
	tree, err := cp.parser.ParseCtx(parseCtx, nil, content)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		// A stale cancellation flag (set when a previous parse's watcher
		// lost the completion race near its deadline) makes the parser
		// fail with ErrOperationLimit. Rebuild the parser from scratch
		// and retry once; a genuine timeout is not retried.
		cp.rebuildParser()
		retryCtx, retryCancel := context.WithTimeout(context.Background(), 30*time.Second)
		_ = retryCancel
		tree, err = cp.parser.ParseCtx(retryCtx, nil, content)
	}
	if err != nil {
		return nil, fmt.Errorf("tree-sitter parse failed: %w", err)
	}
	defer tree.Close()

	result := &ParseResult{}
	root := tree.RootNode()
	includes, condIncludes := collectQuotedIncludes(root, content)
	cp.walk(root, content, path, result, includes, condIncludes)
	reconcileInternalLinkage(result.Functions)
	dir := filepath.ToSlash(filepath.Dir(path))
	if len(includes) > 0 {
		resolved := make([]string, 0, len(includes))
		for _, inc := range includes {
			resolved = append(resolved, filepath.ToSlash(filepath.Clean(filepath.Join(dir, inc))))
		}
		if result.IncludeEdges == nil {
			result.IncludeEdges = make(map[string][]string)
		}
		result.IncludeEdges[path] = resolved
	}
	if len(condIncludes) > 0 {
		resolved := make([]string, 0, len(condIncludes))
		for _, inc := range condIncludes {
			resolved = append(resolved, filepath.ToSlash(filepath.Clean(filepath.Join(dir, inc))))
		}
		if result.CondIncludeEdges == nil {
			result.CondIncludeEdges = make(map[string][]string)
		}
		result.CondIncludeEdges[path] = resolved
	}
	return result, nil
}

// collectQuotedIncludes returns the quoted (#include "...") targets of a
// file. Includes guarded by preprocessor conditionals (#if/#ifdef) are
// recorded separately as possible membership: without evaluating the
// condition they are not evidence of translation-unit membership, but
// the inclusion may be active.
func collectQuotedIncludes(root *sitter.Node, src []byte) (unconditional, conditional []string) {
	var visit func(node *sitter.Node, cond bool)
	visit = func(node *sitter.Node, cond bool) {
		if node == nil {
			return
		}
		kind := node.Type()
		if kind == "preproc_if" || kind == "preproc_ifdef" {
			cond = true
		}
		if kind == "preproc_include" {
			if pathNode := node.ChildByFieldName("path"); pathNode != nil {
				text := strings.TrimSpace(pathNode.Content(src))
				if len(text) >= 2 && strings.HasPrefix(text, `"`) && strings.HasSuffix(text, `"`) {
					target := strings.Trim(text, `"`)
					if cond {
						conditional = append(conditional, target)
					} else {
						unconditional = append(unconditional, target)
					}
				}
			}
		}
		for i := 0; i < int(node.ChildCount()); i++ {
			visit(node.Child(i), cond)
		}
	}
	visit(root, false)
	return unconditional, conditional
}

// reconcileInternalLinkage applies C linkage rules within a file: once a
// name has an unconditional static declaration, every later declaration
// and the definition of that name keep internal linkage, even if
// re-declared extern. Declarations inside preprocessor conditional
// groups cannot establish linkage (their activity is unknown), though
// they still inherit linkage from earlier unconditional declarations.
func reconcileInternalLinkage(functions []*graph.Node) {
	byFile := make(map[string][]*graph.Node)
	for _, fn := range functions {
		if fn.Language != "c" {
			continue
		}
		byFile[fn.File] = append(byFile[fn.File], fn)
	}
	for _, fns := range byFile {
		sorted := make([]*graph.Node, len(fns))
		copy(sorted, fns)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Line < sorted[j].Line })
		staticSeen := make(map[string]bool)
		for _, fn := range sorted {
			if fn.Properties["is_static"] == "true" && fn.Properties["preproc_conditional"] != "true" {
				staticSeen[fn.Name] = true
			}
			if staticSeen[fn.Name] {
				fn.Properties["is_static"] = "true"
				fn.IsExported = false
			}
		}
	}
}

func (cp *CParser) walk(node *sitter.Node, src []byte, file string, result *ParseResult, includes, condIncludes []string) {
	cp.walkCtx(node, src, file, result, 0, false, includes, condIncludes, false)
}

func (cp *CParser) walkCtx(node *sitter.Node, src []byte, file string, result *ParseResult, depth int, inFunction bool, includes, condIncludes []string, conditional bool) {
	if depth > dataflow.MaxASTDepth {
		return
	}

	nextInFunction := inFunction
	nextConditional := conditional
	switch node.Type() {
	case "function_definition":
		cp.extractFunction(node, src, file, result, conditional, includes, condIncludes)
		nextInFunction = true
	case "declaration":
		if !inFunction {
			cp.extractPrototype(node, src, file, result, conditional, includes, condIncludes)
		}
	case "call_expression":
		cp.extractCallSite(node, src, file, result, includes, condIncludes)
	case "struct_specifier":
		cp.extractStruct(node, src, file, result)
	case "preproc_include":
		// Includes are parsed but not emitted as nodes for now.
	case "preproc_if", "preproc_ifdef":
		nextConditional = true
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil {
			cp.walkCtx(child, src, file, result, depth+1, nextInFunction, includes, condIncludes, nextConditional)
		}
	}
}

// extractFunction creates a Function node from a function_definition.
func (cp *CParser) extractFunction(node *sitter.Node, src []byte, file string, result *ParseResult, conditional bool, includes, condIncludes []string) {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}

	name := extractCFuncName(declarator, src)
	if name == "" {
		return
	}

	line := int(node.StartPoint().Row) + 1
	col := int(node.StartPoint().Column)

	fn := &graph.Node{
		ID:          NodeID(graph.NodeFunction, name, file, line, col),
		Kind:        graph.NodeFunction,
		Name:        name,
		File:        file,
		Line:        line,
		Column:      col,
		EndLine:     int(node.EndPoint().Row) + 1,
		Language:    "c",
		Annotations: make(map[string]bool),
		Properties:  make(map[string]string),
	}

	// Extract return type from the type specifier
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		retType := typeNode.Content(src)
		fn.ReturnType = retType
		fn.Properties["return_type"] = retType
	}

	// Check for storage class specifiers (static, extern)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "storage_class_specifier" {
			spec := child.Content(src)
			if spec == "static" {
				fn.Properties["is_static"] = "true"
			}
			if spec == "extern" {
				fn.Properties["is_extern"] = "true"
				fn.IsExtern = true
			}
		}
	}
	fn.Doc = cDocComment(node, src)
	// Record includes so cross-file linkage reconciliation can see the
	// translation unit this definition belongs to.
	if len(includes) > 0 {
		if encoded, err := json.Marshal(includes); err == nil {
			fn.Properties["tu_includes"] = string(encoded)
		}
	}
	if len(condIncludes) > 0 {
		if encoded, err := json.Marshal(condIncludes); err == nil {
			fn.Properties["tu_cond_includes"] = string(encoded)
		}
	}
	fn.IsExported = fn.Properties["is_static"] != "true"
	if conditional {
		fn.Properties["preproc_conditional"] = "true"
	}

	// Extract parameters
	paramList := findChildOfType(declarator, "parameter_list")
	if paramList != nil {
		cp.extractParams(paramList, src, fn)
	}

	// Count pointer depth from wrapping pointer_declarators.
	// For char *f(...), tree-sitter produces: pointer_declarator > function_declarator > identifier.
	// For int **f(...): pointer_declarator > pointer_declarator > function_declarator > identifier.
	ptrDepth := countPointerDepth(declarator)
	if ptrDepth > 0 {
		fn.ReturnType = fn.ReturnType + " " + strings.Repeat("*", ptrDepth)
		fn.Properties["return_type"] = fn.ReturnType
	}

	// Compute cyclomatic complexity from function body
	body := node.ChildByFieldName("body")
	if body != nil {
		fn.Complexity = computeCComplexity(body)
	}

	// Detect test functions
	if isTestFunction(name, file) {
		fn.IsTest = true
		fn.Properties["is_test"] = "true"
	}

	result.Functions = append(result.Functions, fn)
}

// extractPrototype checks if a top-level declaration is a function prototype
// (a declaration whose declarator contains a parameter_list). Prototypes
// produce a Function node with EndLine == Line to distinguish them from
// definitions.
func (cp *CParser) extractPrototype(node *sitter.Node, src []byte, file string, result *ParseResult, conditional bool, includes, condIncludes []string) {
	// A function prototype is a declaration with a function_declarator child.
	// e.g.: int add(int a, int b);
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}

	// Unwrap nested pointer_declarators to reach the function_declarator.
	// e.g. char *strdup(const char *s); -> pointer_declarator > function_declarator
	// e.g. int **get_items(void);       -> pointer_declarator > pointer_declarator > function_declarator
	funcDecl := declarator
	for funcDecl.Type() == "pointer_declarator" {
		found := false
		for i := 0; i < int(funcDecl.ChildCount()); i++ {
			child := funcDecl.Child(i)
			if child == nil {
				continue
			}
			if child.Type() == "pointer_declarator" || child.Type() == "function_declarator" {
				funcDecl = child
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	if funcDecl.Type() != "function_declarator" {
		return
	}

	// Reject function pointer variable declarations like: void (*handler)(int);
	// These have a parenthesized_declarator as the function_declarator's inner declarator,
	// while real prototypes have an identifier.
	innerDecl := funcDecl.ChildByFieldName("declarator")
	if innerDecl != nil && innerDecl.Type() == "parenthesized_declarator" {
		return
	}

	name := extractCFuncName(funcDecl, src)
	if name == "" {
		return
	}

	line := int(node.StartPoint().Row) + 1
	col := int(node.StartPoint().Column)

	fn := &graph.Node{
		ID:          NodeID(graph.NodeFunction, name, file, line, col),
		Kind:        graph.NodeFunction,
		Name:        name,
		File:        file,
		Line:        line,
		Column:      col,
		EndLine:     line,
		Language:    "c",
		Annotations: make(map[string]bool),
		Properties:  map[string]string{"is_prototype": "true"},
	}

	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		fn.ReturnType = typeNode.Content(src)
		fn.Properties["return_type"] = fn.ReturnType
	}

	fn.Doc = cDocComment(node, src)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "storage_class_specifier" && child.Content(src) == "static" {
			fn.Properties["is_static"] = "true"
		}
	}
	if conditional {
		fn.Properties["preproc_conditional"] = "true"
	}
	if isTestFunction(name, file) {
		fn.IsTest = true
		fn.Properties["is_test"] = "true"
	}
	// Record includes so cross-file linkage reconciliation can see the
	// translation unit this definition belongs to.
	if len(includes) > 0 {
		if encoded, err := json.Marshal(includes); err == nil {
			fn.Properties["tu_includes"] = string(encoded)
		}
	}
	if len(condIncludes) > 0 {
		if encoded, err := json.Marshal(condIncludes); err == nil {
			fn.Properties["tu_cond_includes"] = string(encoded)
		}
	}
	fn.IsExported = fn.Properties["is_static"] != "true"

	// Count pointer depth from the original declarator (before unwrapping).
	ptrDepth := countPointerDepth(declarator)
	if ptrDepth > 0 {
		fn.ReturnType = fn.ReturnType + " " + strings.Repeat("*", ptrDepth)
		fn.Properties["return_type"] = fn.ReturnType
	}

	paramList := findChildOfType(funcDecl, "parameter_list")
	if paramList != nil {
		cp.extractParams(paramList, src, fn)
	}

	result.Functions = append(result.Functions, fn)
}

// extractParams populates ParamNames and ParamTypes on fn from a parameter_list node.
func (cp *CParser) extractParams(paramList *sitter.Node, src []byte, fn *graph.Node) {
	var paramNames []string
	var paramTypes []string

	for i := 0; i < int(paramList.ChildCount()); i++ {
		child := paramList.Child(i)
		if child == nil {
			continue
		}
		if child.Type() != "parameter_declaration" {
			continue
		}

		// Extract type
		typeNode := child.ChildByFieldName("type")
		typeName := ""
		if typeNode != nil {
			typeName = typeNode.Content(src)
		}

		// Extract name from declarator
		declNode := child.ChildByFieldName("declarator")

		// Skip (void) parameter: type is "void" with no declarator.
		if typeName == "void" && declNode == nil {
			continue
		}

		paramName := ""
		if declNode != nil {
			paramName = extractIdentifier(declNode, src)
			if depth := countPointerDepth(declNode); depth > 0 {
				typeName = typeName + " " + strings.Repeat("*", depth)
			}
		}

		// Always append to both slices together to keep them aligned.
		// Unnamed parameters (common in prototypes) get an empty name.
		paramNames = append(paramNames, paramName)
		paramTypes = append(paramTypes, typeName)
	}

	if len(paramNames) > 0 {
		fn.ParamNames = paramNames
	}
	if len(paramTypes) > 0 {
		fn.ParamTypes = paramTypes
		fn.Properties["param_types"] = strings.Join(paramTypes, ",")
	}
}

// extractCallSite creates a CallSite node from a call_expression.
func (cp *CParser) extractCallSite(node *sitter.Node, src []byte, file string, result *ParseResult, includes, condIncludes []string) {
	fnNode := node.ChildByFieldName("function")
	if fnNode == nil {
		return
	}

	callText := fnNode.Content(src)
	line := int(node.StartPoint().Row) + 1
	col := int(node.StartPoint().Column)

	cs := &graph.Node{
		ID:         NodeID(graph.NodeCallSite, callText, file, line, col),
		Kind:       graph.NodeCallSite,
		Name:       callText,
		File:       file,
		Line:       line,
		Column:     col,
		Language:   "c",
		Properties: make(map[string]string),
	}

	// Tag function pointer calls for downstream consumers.
	if fnNode.Type() == "parenthesized_expression" {
		cs.Properties["is_fn_ptr"] = "true"
	}
	// Record the file's quoted includes so call resolution can apply
	// translation-unit semantics (header statics belong to includers).
	// JSON encoding avoids delimiter collisions with odd filenames.
	if len(includes) > 0 {
		if encoded, err := json.Marshal(includes); err == nil {
			cs.Properties["tu_includes"] = string(encoded)
		}
	}
	if len(condIncludes) > 0 {
		if encoded, err := json.Marshal(condIncludes); err == nil {
			cs.Properties["tu_cond_includes"] = string(encoded)
		}
	}

	// Extract string arguments
	args := node.ChildByFieldName("arguments")
	if args != nil {
		var stringArgs []string
		collectStringArgs(args, src, &stringArgs)
		if len(stringArgs) > 0 {
			cs.Properties["string_args"] = strings.Join(stringArgs, ",")
		}
	}

	result.CallSites = append(result.CallSites, cs)
}

// extractStruct creates a StructLiteral node from a struct_specifier.
func (cp *CParser) extractStruct(node *sitter.Node, src []byte, file string, result *ParseResult) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)

	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}

	var fieldNames []string
	for i := 0; i < int(body.ChildCount()); i++ {
		child := body.Child(i)
		if child == nil || child.Type() != "field_declaration" {
			continue
		}
		declNode := child.ChildByFieldName("declarator")
		if declNode != nil {
			fieldName := extractFieldIdentifier(declNode, src)
			if fieldName != "" {
				fieldNames = append(fieldNames, fieldName)
			}
		}
	}

	line := int(node.StartPoint().Row) + 1
	col := int(node.StartPoint().Column)

	sl := &graph.Node{
		ID:         NodeID(graph.NodeStructLiteral, name, file, line, col),
		Kind:       graph.NodeStructLiteral,
		Name:       name,
		File:       file,
		Line:       line,
		Column:     col,
		Language:   "c",
		StructType: name,
		FieldNames: fieldNames,
		Properties: make(map[string]string),
	}
	result.StructLiterals = append(result.StructLiterals, sl)
}

// extractCFuncName extracts the function name from a declarator node.
// Handles both plain identifiers and pointer declarators (*func_name).
func extractCFuncName(declarator *sitter.Node, src []byte) string {
	switch declarator.Type() {
	case "function_declarator":
		// The declarator field inside function_declarator holds the name.
		inner := declarator.ChildByFieldName("declarator")
		if inner != nil {
			return extractCFuncName(inner, src)
		}
		// Fallback: look for an identifier child
		return findIdentifier(declarator, src)
	case "pointer_declarator":
		// *func_name or **func_name: recurse into children
		for i := 0; i < int(declarator.ChildCount()); i++ {
			child := declarator.Child(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "function_declarator", "pointer_declarator", "identifier":
				name := extractCFuncName(child, src)
				if name != "" {
					return name
				}
			}
		}
		return ""
	case "identifier":
		return declarator.Content(src)
	case "parenthesized_declarator":
		// ((func_name)): recurse
		for i := 0; i < int(declarator.ChildCount()); i++ {
			child := declarator.Child(i)
			if child != nil {
				name := extractCFuncName(child, src)
				if name != "" {
					return name
				}
			}
		}
		return ""
	default:
		return findIdentifier(declarator, src)
	}
}

// findIdentifier searches direct children for an identifier node.
func findIdentifier(node *sitter.Node, src []byte) string {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "identifier" {
			return child.Content(src)
		}
	}
	return ""
}

// extractFieldIdentifier extracts a field name from a struct field declarator.
// Struct fields use field_identifier instead of identifier. For function pointer
// fields like int (*read)(int fd), the field_identifier is nested inside
// function_declarator > parenthesized_declarator > pointer_declarator.
func extractFieldIdentifier(node *sitter.Node, src []byte) string {
	switch node.Type() {
	case "field_identifier":
		return node.Content(src)
	case "pointer_declarator", "array_declarator", "function_declarator", "parenthesized_declarator":
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child == nil {
				continue
			}
			name := extractFieldIdentifier(child, src)
			if name != "" {
				return name
			}
		}
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "field_identifier" {
			return child.Content(src)
		}
	}
	return ""
}

// extractIdentifier extracts the innermost identifier from a declarator,
// handling pointer_declarator and array_declarator wrapping.
func extractIdentifier(node *sitter.Node, src []byte) string {
	switch node.Type() {
	case "identifier":
		return node.Content(src)
	case "pointer_declarator", "array_declarator":
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child == nil {
				continue
			}
			name := extractIdentifier(child, src)
			if name != "" {
				return name
			}
		}
	case "function_declarator":
		inner := node.ChildByFieldName("declarator")
		if inner != nil {
			return extractIdentifier(inner, src)
		}
	}
	return findIdentifier(node, src)
}

// isPointerDeclarator returns true if the declarator is or wraps a pointer_declarator.
// Retained for callers that only need the boolean; countPointerDepth gives
// the full indirection level.
func isPointerDeclarator(node *sitter.Node) bool {
	return node.Type() == "pointer_declarator"
}

// countPointerDepth counts how many pointer_declarator wrappers surround a
// function_declarator. For `char *f()` the top-level declarator is
// pointer_declarator > function_declarator, so depth = 1. For `int **f()`
// it is pointer_declarator > pointer_declarator > function_declarator, depth = 2.
func countPointerDepth(declarator *sitter.Node) int {
	depth := 0
	cur := declarator
	for cur != nil && (cur.Type() == "pointer_declarator" || cur.Type() == "abstract_pointer_declarator") {
		depth++
		cur = nil
		for i := 0; i < int(declarator.ChildCount()); i++ {
			child := declarator.Child(i)
			if child == nil {
				continue
			}
			if child.Type() == "pointer_declarator" || child.Type() == "abstract_pointer_declarator" || child.Type() == "function_declarator" {
				cur = child
				declarator = child
				break
			}
		}
	}
	return depth
}

// findChildOfType does a breadth-first search for a child of the given type.
func findChildOfType(node *sitter.Node, nodeType string) *sitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == nodeType {
			return child
		}
	}
	// Second pass: recurse one level
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		found := findChildOfType(child, nodeType)
		if found != nil {
			return found
		}
	}
	return nil
}

// isTestFunction checks if a function name or file path indicates a test function.
func isTestFunction(name, file string) bool {
	if strings.HasPrefix(name, "test_") || strings.HasPrefix(name, "Test") {
		return true
	}
	if strings.Contains(file, "/test/") || strings.Contains(file, "/tests/") {
		return true
	}
	return false
}

// collectStringArgs walks an argument_list and collects string literal values.
func collectStringArgs(node *sitter.Node, src []byte, out *[]string) {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "string_literal" {
			text := child.Content(src)
			text = strings.Trim(text, "\"")
			*out = append(*out, text)
		}
	}
}
