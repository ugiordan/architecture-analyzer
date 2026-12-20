package builder

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/ugiordan/architecture-analyzer/pkg/graph"
	"github.com/ugiordan/architecture-analyzer/pkg/parser"
)

// Builder constructs a code property graph from source files in a directory.
type Builder struct {
	parsers []parser.Parser
	// includeEdges maps a C source file to the files it unconditionally
	// includes (quoted #include), aggregated across parsed files so
	// translation-unit reasoning can follow chains through headers with
	// no function nodes.
	includeEdges map[string]map[string]bool
	// condIncludeEdges maps a C source file to the files it
	// conditionally includes (#if/#ifdef guarded): possible membership.
	condIncludeEdges map[string]map[string]bool
}

// NewBuilder creates a Builder with the default set of language parsers.
func NewBuilder() *Builder {
	return &Builder{
		parsers: []parser.Parser{
			parser.NewGoParser(),
			parser.NewPythonParser(),
			parser.NewTypeScriptParser(),
			parser.NewRustParser(),
			parser.NewCParser(),
		},
	}
}

// fileEntry holds a discovered source file path and its matched parser index.
type fileEntry struct {
	path     string
	relPath  string
	parserID int
}

// BuildFromDir walks a directory tree, parses supported source files,
// and returns a code property graph with resolved call edges.
func (b *Builder) BuildFromDir(dir string) (*graph.CPG, error) {
	cpg := graph.NewCPG()
	// Reset per-build: stale include edges from a previous build must
	// not leak into this one's linkage decisions.
	b.includeEdges = nil
	b.condIncludeEdges = nil

	extMap := make(map[string]int)
	for i, p := range b.parsers {
		for _, ext := range p.Extensions() {
			extMap[ext] = i
		}
	}

	// Phase 1: collect file paths (fast, single-threaded walk)
	var files []fileEntry
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("WARN: walk error at %s: %v", path, err)
			return nil
		}
		if d.IsDir() {
			base := filepath.Base(path)
			switch base {
			case "vendor", ".git", "node_modules",
				"test", "tests", "e2e",
				"examples", "samples", "hack",
				"third_party", "_output", "dist",
				"fixtures", "mocks", ".github",
				".gomod-cache", ".gobuild-cache", ".gopath-loader":
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		pid, ok := extMap[ext]
		if !ok {
			return nil
		}

		relPath, _ := filepath.Rel(dir, path)
		if relPath == "" {
			relPath = path
		}

		files = append(files, fileEntry{path: path, relPath: relPath, parserID: pid})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking directory: %w", err)
	}

	// Phase 2: parse files in parallel (tree-sitter requires one parser per goroutine)
	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers < 1 {
		workers = 1
	}

	type parseJob struct {
		entry  fileEntry
		result *parser.ParseResult
	}

	results := make([]parseJob, len(files))
	var wg sync.WaitGroup
	ch := make(chan int, len(files))

	for i := range files {
		ch <- i
	}
	close(ch)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Each goroutine gets its own parser instance (tree-sitter is not thread-safe)
			localParsers := make([]parser.Parser, len(b.parsers))
			for i := range b.parsers {
				localParsers[i] = b.parsers[i].Clone()
			}

			for idx := range ch {
				entry := files[idx]
				info, err := os.Lstat(entry.path)
				if err == nil && info.Mode()&os.ModeSymlink != 0 {
					continue
				}
				if err != nil {
					log.Printf("WARN: failed to stat %s: %v", entry.path, err)
					continue
				}
				if info.Size() > int64(parser.MaxFileSize) {
					log.Printf("WARN: skipping %s: file too large (%d bytes, max %d)", entry.relPath, info.Size(), parser.MaxFileSize)
					continue
				}
				content, err := os.ReadFile(entry.path)
				if err != nil {
					log.Printf("WARN: failed to read %s: %v", entry.path, err)
					continue
				}

				result, err := localParsers[entry.parserID].ParseFile(entry.relPath, content)
				if err != nil {
					log.Printf("WARN: failed to parse %s: %v", entry.relPath, err)
					continue
				}

				results[idx] = parseJob{entry: entry, result: result}
			}
		}()
	}
	wg.Wait()

	// Phase 3: merge results (single-threaded, fast)
	for _, r := range results {
		if r.result != nil {
			if err := b.mergeResult(cpg, r.result); err != nil {
				return nil, fmt.Errorf("merging parse results: %w", err)
			}
		}
	}

	b.reconcileInheritedLinkage(cpg)
	b.resolveCallEdges(cpg)

	return cpg, nil
}

func (b *Builder) mergeResult(cpg *graph.CPG, result *parser.ParseResult) error {
	if len(result.IncludeEdges) > 0 {
		if b.includeEdges == nil {
			b.includeEdges = make(map[string]map[string]bool)
		}
		for file, includes := range result.IncludeEdges {
			if b.includeEdges[file] == nil {
				b.includeEdges[file] = make(map[string]bool)
			}
			for _, inc := range includes {
				b.includeEdges[file][inc] = true
			}
		}
	}
	if len(result.CondIncludeEdges) > 0 {
		if b.condIncludeEdges == nil {
			b.condIncludeEdges = make(map[string]map[string]bool)
		}
		for file, includes := range result.CondIncludeEdges {
			if b.condIncludeEdges[file] == nil {
				b.condIncludeEdges[file] = make(map[string]bool)
			}
			for _, inc := range includes {
				b.condIncludeEdges[file][inc] = true
			}
		}
	}
	for _, n := range result.Functions {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging function node: %w", err)
		}
	}
	for _, n := range result.CallSites {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging call site node: %w", err)
		}
	}
	for _, n := range result.HTTPHandlers {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging HTTP handler node: %w", err)
		}
	}
	for _, n := range result.DBOperations {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging DB operation node: %w", err)
		}
	}
	for _, n := range result.StructLiterals {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging struct literal node: %w", err)
		}
	}
	for _, n := range result.Variables {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging variable node: %w", err)
		}
	}
	for _, n := range result.Parameters {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging parameter node: %w", err)
		}
	}
	for _, n := range result.BasicBlocks {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging basic block node: %w", err)
		}
	}
	for _, n := range result.Classes {
		if err := cpg.AddNode(n); err != nil {
			return fmt.Errorf("merging class node: %w", err)
		}
	}
	for _, e := range result.Edges {
		cpg.AddEdge(e)
	}

	// Create EdgeContains from Class nodes to their methods
	for _, cls := range result.Classes {
		for _, fn := range result.Functions {
			if fn.TypeName == cls.Name && fn.File == cls.File {
				cpg.AddEdge(&graph.Edge{
					From: cls.ID,
					To:   fn.ID,
					Kind: graph.EdgeContains,
				})
			}
		}
	}
	return nil
}

// linkageCtx carries the per-build translation-unit indexes used by
// call-target ranking: forwardClosure maps a file to every file it
// transitively includes (from the builder's include graph), and
// includers maps an included file to the files that (transitively)
// include it, so calls residing in headers resolve against the units
// that pull them in.
type linkageCtx struct {
	forwardClosure    map[string]map[string]bool
	possibleClosure   map[string]map[string]bool
	includers         map[string]map[string]bool
	possibleIncluders map[string]map[string]bool
}

// unitIncludes reports whether the caller's translation unit provably
// contains the given file: a direct include recorded on the node, or a
// transitive include from the file-level graph.
func (lc *linkageCtx) unitIncludes(cs *graph.Node, file string) bool {
	if tuIncludes(cs, file) {
		return true
	}
	return lc.forwardClosure[cs.File] != nil && lc.forwardClosure[cs.File][file]
}

// includedByCaller reports whether the call site's file is (transitively)
// included by the given file, so the call executes in that file's unit.
func (lc *linkageCtx) includedByCaller(cs *graph.Node, file string) bool {
	return lc.includers[cs.File] != nil && lc.includers[cs.File][file]
}

// possiblyIncludedBy reports whether the call site's file is possibly
// (including conditionally) included by the given file: the call may
// execute in that file's translation unit.
func (lc *linkageCtx) possiblyIncludedBy(cs *graph.Node, file string) bool {
	return lc.possibleIncluders[cs.File] != nil && lc.possibleIncluders[cs.File][file]
}

// preferCallTargets narrows call-resolution candidates using C linkage
// semantics. Tier 1 (sameUnit): same-file definitions, same-file static
// prototypes (which fix internal linkage for the whole translation
// unit), and header statics the caller provably includes — all only when
// not inside unevaluated preprocessor conditionals. Tier 2 (external):
// non-static definitions, same-file conditional definitions, and header
// statics without inclusion evidence (uncertainty beats a wrong pick).
// Tier 3 (rest): prototypes and other-file statics. Within tier 1 a
// definition outranks same-symbol prototypes. A lower tier is kept only
// when no better tier has candidates.
func preferCallTargets(cs *graph.Node, matched []*graph.Node, lc *linkageCtx) []*graph.Node {
	var sameUnit, external, rest, possibleInternal []*graph.Node
	for _, t := range matched {
		isPrototype := t.Properties["is_prototype"] == "true"
		isStatic := t.Properties["is_static"] == "true"
		isConditional := t.Properties["preproc_conditional"] == "true"
		isHeader := strings.HasSuffix(t.File, ".h") || strings.HasSuffix(t.File, ".hpp")
		switch {
		case t.File == cs.File && !isConditional && (!isPrototype || isStatic):
			sameUnit = append(sameUnit, t)
		case isPrototype && isStatic && !isConditional && lc.unitIncludes(cs, t.File):
			// A static declaration in a header the caller provably includes
			// establishes internal linkage for the caller's unit, exactly
			// like a same-file static declaration.
			sameUnit = append(sameUnit, t)
		case isPrototype:
			// Other-file prototypes, and same-file prototypes that cannot
			// establish linkage (non-static, or conditional), are a
			// fallback only.
			rest = append(rest, t)
		case !isStatic && !isConditional && lc.unitIncludes(cs, t.File) && hasStaticDeclaration(cs, matched, lc):
			// An included unconditional definition (any suffix: textual
			// inclusion applies to .c files too) inherits internal
			// linkage from a visible static declaration in the caller
			// (C11 6.2.2), so it belongs to the caller's unit.
			sameUnit = append(sameUnit, t)
		case isStatic && !isConditional && lc.unitIncludes(cs, t.File):
			// The caller's translation unit provably includes this file
			// (header or otherwise: #include "x.c" is textual too), so
			// its statics belong to the caller's unit.
			sameUnit = append(sameUnit, t)
		case isStatic && !isConditional && lc.condIncludes(cs, t.File):
			// A conditional inclusion may be active: the static belongs
			// to the caller's unit whenever it is, so keep it as an
			// uncertain alternative rather than a fallback-tier candidate.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		case isStatic && !isConditional && !isHeader && t.File != cs.File && !lc.includedByCaller(cs, t.File) && !lc.possiblyIncludedBy(cs, t.File):
			// Statics in another source file are invisible to this call
			// site; keep them only as a last resort beside prototypes.
			// Conditional ones fall through so the conditional-inclusion
			// cases below can keep them as uncertain alternatives. A
			// static in a file that includes this call site's header is
			// visible wherever the header is included, so it stays a
			// possible target (below).
			rest = append(rest, t)
		case isStatic && !isConditional && (lc.includedByCaller(cs, t.File) || lc.possiblyIncludedBy(cs, t.File)):
			// The call site lives in a file (typically a header) that
			// this definition's file includes, so the call executes in
			// the definition's translation unit: a possible, but not
			// provably selected, target.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		case isConditional && !isHeader && lc.unitIncludes(cs, t.File):
			// A conditional definition in a provably included file (any
			// suffix: #include "x.c" is textual) is a possible internal
			// implementation of a same-unit static declaration.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		case isConditional && (lc.condIncludes(cs, t.File) || lc.includedByCaller(cs, t.File) || lc.possiblyIncludedBy(cs, t.File)):
			// Conditional definitions with possible translation-unit
			// membership: conditional inclusion may be active, or the
			// call site's file is included by the definition's unit.
			// Both can be true at once; keep them as uncertain targets.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		case isConditional && !isHeader && t.File != cs.File:
			// A conditional definition in another source file may not be
			// compiled at all; keep it beside prototypes as an uncertain
			// fallback rather than displacing them.
			rest = append(rest, t)
		case (t.File == cs.File && isConditional) || (isHeader && (isConditional || (isStatic && !lc.unitIncludes(cs, t.File)))):
			// Possible internal implementations with unknown availability:
			// conditional same-file or header definitions, and header
			// statics without proven inclusion. A conditional header
			// definition counts regardless of staticness: an earlier
			// static declaration in the caller fixes internal linkage
			// for the definition when its branch is active.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		case isHeader && !isStatic && !isConditional && !lc.unitIncludes(cs, t.File) && hasStaticDeclaration(cs, matched, lc):
			// A definition in an indirectly included header inherits
			// internal linkage from a visible static declaration, but
			// the inclusion chain is unproven: keep it as an uncertain
			// alternative rather than discarding it.
			possibleInternal = append(possibleInternal, t)
			external = append(external, t)
		default:
			external = append(external, t)
		}
	}
	// A same-unit tier of only prototypes means a static declaration
	// without a confirmed definition: keep possible internal definitions
	// as uncertain alternatives rather than discarding them.
	if len(sameUnit) > 0 && allPrototypes(sameUnit) && len(possibleInternal) > 0 {
		sameUnit = append(sameUnit, possibleInternal...)
	}
	// Unproven header statics must not silently outrank visible
	// prototypes: when both exist, they resolve together (uncertain).
	if len(possibleInternal) > 0 && len(rest) > 0 {
		external = append(external, rest...)
		rest = nil
	}
	tiers := [][]*graph.Node{sameUnit, external, rest}
	for i, tier := range tiers {
		if len(tier) == 0 {
			continue
		}
		if i == 0 {
			// Within the caller's translation unit, a confirmed
			// (unconditional, provably same-unit) definition outranks
			// prototypes of the same symbol; everything else stays
			// together as uncertain alternatives.
			var confirmed []*graph.Node
			for _, t := range tier {
				if t.Properties["is_prototype"] == "true" || t.Properties["preproc_conditional"] == "true" {
					continue
				}
				// Proven same-unit membership: the caller's own file, or
				// a header the caller provably includes.
				if t.File != cs.File && !lc.unitIncludes(cs, t.File) {
					continue
				}
				confirmed = append(confirmed, t)
			}
			if len(confirmed) > 0 {
				return confirmed
			}
		}
		return tier
	}
	return nil
}

// reconcileInheritedLinkage applies C11 6.2.2 across files: a later
// declaration or definition inherits internal linkage from an earlier
// static declaration or definition visible in its translation unit. The
// builder's file-level include graph (which covers files with no
// function nodes) provides transitive visibility, so chains like
// main.c -> wrapper.h -> base.h work without intermediate declarations.
// Processing iterates to a fixpoint because a newly classified
// declaration itself becomes visible evidence for further files.
func (b *Builder) reconcileInheritedLinkage(cpg *graph.CPG) {
	functions := cpg.NodesByKind(graph.NodeFunction)
	visible := func(n *graph.Node, predFile string) bool {
		if predFile == n.File || tuIncludes(n, predFile) {
			return true
		}
		if b.includeEdges == nil {
			return false
		}
		// BFS over the include graph from n.File.
		seen := map[string]bool{n.File: true}
		queue := []string{n.File}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for inc := range b.includeEdges[cur] {
				if seen[inc] {
					continue
				}
				seen[inc] = true
				if inc == predFile {
					return true
				}
				queue = append(queue, inc)
			}
		}
		// Reverse direction: the predecessor's translation unit contains
		// n's file (n is a header definition, the predecessor is in an
		// includer). The includer's declarations precede the definition
		// textually, so the linkage applies — but only when n's file
		// belongs to a single translation unit ROOT. Intermediate headers
		// are not roots: a.c -> wrapper.h -> impl.h is one unit. A
		// shared header serves multiple units; writing one unit's linkage
		// onto it would contaminate the others (C11 6.2.2 is per unit).
		// Conditional consumers count too: a header another unit CAN
		// include is shared even when the guard is inactive.
		mergedEdges := make(map[string]map[string]bool)
		for f, edges := range b.includeEdges {
			if mergedEdges[f] == nil {
				mergedEdges[f] = make(map[string]bool)
			}
			for t := range edges {
				mergedEdges[f][t] = true
			}
		}
		for f, edges := range b.condIncludeEdges {
			if mergedEdges[f] == nil {
				mergedEdges[f] = make(map[string]bool)
			}
			for t := range edges {
				mergedEdges[f][t] = true
			}
		}
		isTU := func(file string) bool {
			return !strings.HasSuffix(file, ".h") && !strings.HasSuffix(file, ".hpp")
		}
		tuRoots := make(map[string]bool)
		for file := range mergedEdges {
			if file == n.File || !isTU(file) {
				continue
			}
			seenR := map[string]bool{file: true}
			queueR := []string{file}
			for len(queueR) > 0 {
				cur := queueR[0]
				queueR = queueR[1:]
				for inc := range mergedEdges[cur] {
					if seenR[inc] {
						continue
					}
					seenR[inc] = true
					if inc == n.File {
						tuRoots[file] = true
					}
					queueR = append(queueR, inc)
				}
			}
		}
		if len(tuRoots) != 1 {
			return false
		}
		_, single := tuRoots[predFile]
		return single
	}
	staticPreds := make(map[string][]*graph.Node)
	addStatic := func(n *graph.Node) {
		staticPreds[n.Name] = append(staticPreds[n.Name], n)
	}
	for _, n := range functions {
		if n.Language != "c" || n.Properties["is_static"] != "true" ||
			n.Properties["preproc_conditional"] == "true" {
			continue
		}
		addStatic(n)
	}
	for changed := true; changed; {
		changed = false
		for _, n := range functions {
			if n.Language != "c" || n.Properties["is_static"] == "true" {
				continue
			}
			for _, pred := range staticPreds[n.Name] {
				if visible(n, pred.File) {
					// Established linkage applies to conditional targets
					// too (the linkage holds whenever the branch is
					// active); only unconditional nodes become evidence.
					n.Properties["is_static"] = "true"
					n.IsExported = false
					if n.Properties["preproc_conditional"] != "true" {
						addStatic(n)
					}
					changed = true
					break
				}
			}
		}
	}
}

// forwardClosure computes the transitive include closure per file from
// the builder's include graph: file -> every file it reaches through
// unconditional #include chains.
func (b *Builder) forwardClosure() map[string]map[string]bool {
	closure := make(map[string]map[string]bool)
	if b.includeEdges == nil {
		return closure
	}
	for file := range b.includeEdges {
		seen := map[string]bool{file: true}
		queue := []string{file}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for inc := range b.includeEdges[cur] {
				if seen[inc] {
					continue
				}
				seen[inc] = true
				if closure[file] == nil {
					closure[file] = make(map[string]bool)
				}
				closure[file][inc] = true
				queue = append(queue, inc)
			}
		}
	}
	return closure
}

// possibleClosure computes the transitive closure over BOTH
// unconditional and conditional include edges: every file a source file
// may possibly reach when preprocessor conditions are active.
func (b *Builder) possibleClosure() map[string]map[string]bool {
	closure := make(map[string]map[string]bool)
	merged := make(map[string]map[string]bool)
	for f, edges := range b.includeEdges {
		if merged[f] == nil {
			merged[f] = make(map[string]bool)
		}
		for t := range edges {
			merged[f][t] = true
		}
	}
	for f, edges := range b.condIncludeEdges {
		if merged[f] == nil {
			merged[f] = make(map[string]bool)
		}
		for t := range edges {
			merged[f][t] = true
		}
	}
	for file := range merged {
		seen := map[string]bool{file: true}
		queue := []string{file}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for inc := range merged[cur] {
				if seen[inc] {
					continue
				}
				seen[inc] = true
				if closure[file] == nil {
					closure[file] = make(map[string]bool)
				}
				closure[file][inc] = true
				queue = append(queue, inc)
			}
		}
	}
	return closure
}

// possibleIncludersMap builds the reverse possible-inclusion index from
// both unconditional and conditional edges: every file that may
// possibly include the key file, directly or through a chain.
func (b *Builder) possibleIncludersMap(cpg *graph.CPG) map[string]map[string]bool {
	includers := make(map[string]map[string]bool)
	merged := make(map[string]map[string]bool)
	for f, edges := range b.includeEdges {
		if merged[f] == nil {
			merged[f] = make(map[string]bool)
		}
		for t := range edges {
			merged[f][t] = true
		}
	}
	for f, edges := range b.condIncludeEdges {
		if merged[f] == nil {
			merged[f] = make(map[string]bool)
		}
		for t := range edges {
			merged[f][t] = true
		}
	}
	add := func(included, includer string) {
		if includers[included] == nil {
			includers[included] = make(map[string]bool)
		}
		includers[included][includer] = true
	}
	for file := range merged {
		seen := map[string]bool{file: true}
		queue := []string{file}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for inc := range merged[cur] {
				if seen[inc] {
					continue
				}
				seen[inc] = true
				add(inc, file)
				queue = append(queue, inc)
			}
		}
	}
	// Node-level conditional records supplement the graph.
	for _, n := range cpg.Nodes() {
		if n.Language != "c" {
			continue
		}
		for _, raw := range []string{n.Properties["tu_includes"], n.Properties["tu_cond_includes"]} {
			if raw == "" {
				continue
			}
			var includes []string
			if err := json.Unmarshal([]byte(raw), &includes); err != nil {
				continue
			}
			dir := path.Dir(n.File)
			for _, inc := range includes {
				if inc == "" {
					continue
				}
				add(path.Clean(path.Join(dir, inc)), n.File)
			}
		}
	}
	return includers
}

// includersMap builds a reverse-inclusion index from the builder's
// file-level include graph: included file -> set of including files,
// following transitive chains so intermediate files with no graph
// nodes (include-only wrappers) are preserved. Calls residing in
// headers resolve in the translation units of the files that pull
// those headers in.
func (b *Builder) includersMap(cpg *graph.CPG) map[string]map[string]bool {
	includers := make(map[string]map[string]bool)
	add := func(included, includer string) {
		if includers[included] == nil {
			includers[included] = make(map[string]bool)
		}
		includers[included][includer] = true
	}
	if b.includeEdges != nil {
		for file := range b.includeEdges {
			seen := map[string]bool{file: true}
			queue := []string{file}
			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				for inc := range b.includeEdges[cur] {
					if seen[inc] {
						continue
					}
					seen[inc] = true
					add(inc, file)
					queue = append(queue, inc)
				}
			}
		}
	}
	// Node-level records cover includes the file-level graph cannot know
	// (e.g. parses that predate the graph or foreign producers).
	for _, n := range cpg.Nodes() {
		if n.Language != "c" {
			continue
		}
		raw := n.Properties["tu_includes"]
		if raw == "" {
			continue
		}
		var includes []string
		if err := json.Unmarshal([]byte(raw), &includes); err != nil {
			continue
		}
		dir := path.Dir(n.File)
		for _, inc := range includes {
			if inc == "" {
				continue
			}
			add(path.Clean(path.Join(dir, inc)), n.File)
		}
	}
	return includers
}

// allPrototypes reports whether every candidate is a C prototype.
func allPrototypes(nodes []*graph.Node) bool {
	for _, n := range nodes {
		if n.Properties["is_prototype"] != "true" {
			return false
		}
	}
	return true
}

// hasStaticDeclaration reports whether the candidate list contains a
// static declaration or definition visible in the caller's translation
// unit: the caller's own file, or a file it provably (and transitively)
// includes. Declarations in unrelated files are not visible and do not
// establish linkage.
func hasStaticDeclaration(cs *graph.Node, matched []*graph.Node, lc *linkageCtx) bool {
	for _, t := range matched {
		if t.Properties["is_static"] != "true" {
			continue
		}
		if t.Properties["preproc_conditional"] == "true" {
			continue
		}
		if t.File == cs.File || lc.unitIncludes(cs, t.File) {
			return true
		}
	}
	return false
}

// tuIncludes reports whether the call site's file includes the given
// header. The include is resolved against the caller's directory (the
// compiler's first lookup path); a bare basename match across unrelated
// directories is not evidence of inclusion. Includes are stored as a
// JSON string array to avoid delimiter collisions.
func tuIncludes(cs *graph.Node, headerFile string) bool {
	return includesResolve(cs.Properties["tu_includes"], cs.File, headerFile)
}

// condIncludes reports whether the call site's file conditionally
// includes the given file: the inclusion may be active, so membership
// is possible but not proven. Node-level records and the file-level
// possible closure are both consulted (wrappers may hold the guard).
func (lc *linkageCtx) condIncludes(cs *graph.Node, headerFile string) bool {
	if includesResolve(cs.Properties["tu_cond_includes"], cs.File, headerFile) {
		return true
	}
	return lc.possibleClosure[cs.File] != nil && lc.possibleClosure[cs.File][headerFile]
}

func includesResolve(raw, includerFile, headerFile string) bool {
	if raw == "" {
		return false
	}
	var includes []string
	if err := json.Unmarshal([]byte(raw), &includes); err != nil {
		return false
	}
	dir := path.Dir(includerFile)
	for _, inc := range includes {
		if inc == "" {
			continue
		}
		if path.Clean(path.Join(dir, inc)) == path.Clean(headerFile) {
			return true
		}
	}
	return false
}

func (b *Builder) resolveCallEdges(cpg *graph.CPG) {
	callSites := cpg.NodesByKind(graph.NodeCallSite)
	functions := cpg.NodesByKind(graph.NodeFunction)

	// Build function name index keyed by short name
	fnByName := make(map[string][]*graph.Node)
	for _, n := range functions {
		fnByName[n.Name] = append(fnByName[n.Name], n)
	}

	// Build package-qualified index: dir -> funcName -> []*Node
	pkgIndex := make(map[string]map[string][]*graph.Node)
	for _, fn := range functions {
		dir := filepath.Dir(fn.File)
		if pkgIndex[dir] == nil {
			pkgIndex[dir] = make(map[string][]*graph.Node)
		}
		pkgIndex[dir][fn.Name] = append(pkgIndex[dir][fn.Name], fn)
	}

	// Build file-based function index for containment checks
	type fnRange struct {
		node    *graph.Node
		line    int
		endLine int
	}
	fileFns := make(map[string][]fnRange)
	for _, fn := range functions {
		fileFns[fn.File] = append(fileFns[fn.File], fnRange{node: fn, line: fn.Line, endLine: fn.EndLine})
	}

	lc := &linkageCtx{
		forwardClosure:    b.forwardClosure(),
		possibleClosure:   b.possibleClosure(),
		includers:         b.includersMap(cpg),
		possibleIncluders: b.possibleIncludersMap(cpg),
	}

	for _, cs := range callSites {
		callName := cs.Name
		parts := strings.Split(callName, ".")
		shortName := parts[len(parts)-1]
		isQualified := len(parts) > 1

		csDir := filepath.Dir(cs.File)

		var matched []*graph.Node

		if !isQualified {
			// Unqualified call (e.g., "doStuff"): only match within same package
			if pkgFns, ok := pkgIndex[csDir]; ok {
				matched = pkgFns[shortName]
			}
		} else {
			// Qualified call (e.g., "pkg.Func" or "obj.Method"):
			// prefer same-package matches, fall back to cross-package only if none found
			if pkgFns, ok := pkgIndex[csDir]; ok {
				matched = pkgFns[shortName]
			}
			if len(matched) == 0 {
				matched = fnByName[shortName]
			}
		}

		// Restrict to language-compatible candidates first: a same-name
		// function in another language must not displace a compatible
		// C prototype below.
		var compatible []*graph.Node
		for _, target := range matched {
			if cs.Language != "" && target.Language != "" && cs.Language != target.Language {
				continue
			}
			compatible = append(compatible, target)
		}
		if len(compatible) > 0 {
			matched = compatible
		}

		// Prefer definitions over C prototype nodes, honoring C linkage,
		// but only for C call sites: same-file definitions win (file-scope
		// statics), then non-static definitions, then anything else
		// (prototypes, other-file statics). Other languages keep the
		// multi-candidate uncertainty, since same-name methods in
		// different files must not be resolved by file proximity.
		if cs.Language == "c" {
			if preferred := preferCallTargets(cs, matched, lc); len(preferred) > 0 {
				matched = preferred
			}
		}

		for _, target := range matched {
			// Skip cross-language matches to avoid false positive edges.
			if cs.Language != "" && target.Language != "" && cs.Language != target.Language {
				continue
			}

			confidence := graph.ConfidenceCertain
			targetDir := filepath.Dir(target.File)

			if isQualified && targetDir != csDir {
				// Cross-package match via short name fallback
				confidence = graph.ConfidenceInferred
			}
			if len(matched) > 1 {
				// Multiple candidates: ambiguous resolution
				confidence = graph.ConfidenceUncertain
			}

			cpg.AddEdge(&graph.Edge{
				From:       cs.ID,
				To:         target.ID,
				Kind:       graph.EdgeCalls,
				Label:      callName,
				Confidence: confidence,
			})
		}

		// Find innermost containing function (smallest range that contains the call site)
		var bestFn *fnRange
		for i := range fileFns[cs.File] {
			fr := &fileFns[cs.File][i]
			if cs.Line >= fr.line && cs.Line <= fr.endLine {
				if bestFn == nil || (fr.endLine-fr.line) < (bestFn.endLine-bestFn.line) {
					bestFn = fr
				}
			}
		}
		if bestFn != nil {
			cpg.AddEdge(&graph.Edge{
				From:  bestFn.node.ID,
				To:    cs.ID,
				Kind:  graph.EdgeDataFlow,
				Label: "contains_call",
			})
		}
	}

	// Link struct literals to containing functions
	structLiterals := cpg.NodesByKind(graph.NodeStructLiteral)
	for _, sl := range structLiterals {
		var bestFn2 *fnRange
		for i := range fileFns[sl.File] {
			fr := &fileFns[sl.File][i]
			if sl.Line >= fr.line && sl.Line <= fr.endLine {
				if bestFn2 == nil || (fr.endLine-fr.line) < (bestFn2.endLine-bestFn2.line) {
					bestFn2 = fr
				}
			}
		}
		if bestFn2 != nil {
			cpg.AddEdge(&graph.Edge{
				From:  bestFn2.node.ID,
				To:    sl.ID,
				Kind:  graph.EdgeDataFlow,
				Label: "contains_struct",
			})
		}
	}
}
