package extractor

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"sync"

	"github.com/gobuffalo/flect"
	"golang.org/x/net/publicsuffix"
	"gopkg.in/yaml.v3"
)

const (
	securityAnnotationRBACDeadAPIGroup       = "RBAC_DEAD_API_GROUP"
	securityAnnotationCRDStalePatchReference = "CRD_STALE_PATCH_REFERENCE"
	securityAnnotationRBACCRDAuditIncomplete = "RBAC_CRD_AUDIT_INCOMPLETE"
	maxRBACAuditYAMLNodes                    = 100000
	maxRBACAuditYAMLMergeNodes               = 10000
	maxRBACAuditYAMLMergeDepth               = 32
)

var (
	apiGroupMarkerRE       = regexp.MustCompile(`\+groupName\s*=\s*([A-Za-z0-9.-]+)`)
	apiGroupValueRE        = regexp.MustCompile(`Group\s*:\s*"([A-Za-z0-9.-]+)"`)
	groupNameValueRE       = regexp.MustCompile(`GroupName\s*=\s*"([A-Za-z0-9.-]+)"`)
	kubebuilderAuditRBACRE = regexp.MustCompile(`^//\s*\+kubebuilder:rbac:(.+)`)
)

type auditedCRD struct {
	Group                string
	Plural               string
	Kind                 string
	Scope                string
	Subresources         []string
	SubresourcesKnown    bool
	Source               string
	Line                 int
	Rank                 int
	OwnedByRepo          bool
	RepositoryDefinition bool
}

type rbacCRDInventory struct {
	groups                 map[string]struct{}
	resources              map[string]map[string]struct{}
	subresources           map[string]map[string]map[string]struct{}
	crds                   map[string]auditedCRD
	ownDomains             map[string]struct{}
	ownedGroups            map[string]struct{}
	crdCoverageIncomplete  bool
	rbacCoverageIncomplete bool
	incompleteFiles        []incompleteAuditFile
}

type incompleteAuditFile struct {
	Source                string
	CRDDefinitions        bool
	RBACArtifacts         bool
	Reason                string
	SuppressAbsenceChecks bool
}

type auditedRBACRule struct {
	APIGroups     []string
	APIGroupsLine []int
	Resources     []string
	ResourceNames []string
	Line          int
}

type auditedRBACArtifact struct {
	Name             string
	Kind             string
	Source           string
	Line             int
	Rules            []auditedRBACRule
	CSV              bool
	RuntimeCandidate bool
	RuntimeTemplate  bool
	EndUserFacing    bool
	GoMarker         bool
}

type staleCRDPatchReference struct {
	Name   string
	Source string
	Line   int
}

type yamlAuditTraversal struct {
	active     map[*yaml.Node]bool
	nodes      int
	incomplete bool
}

type yamlMergeLookupKey struct {
	node *yaml.Node
	key  string
}

type yamlMergeLookupResult struct {
	node     *yaml.Node
	complete bool
}

type yamlMergeLookup struct {
	active  map[*yaml.Node]bool
	memo    map[yamlMergeLookupKey]yamlMergeLookupResult
	visits  int
	maxWork int
}

func evalRepositoryRBACCRDConsistency(repoPath string) []SecurityAnnotation {
	annotations, _ := evalRepositoryRBACCRDContext(repoPath)
	return annotations
}

func evalRepositoryRBACCRDContext(repoPath string) ([]SecurityAnnotation, []RBACAPIResource) {
	if repoPath == "" {
		return nil, nil
	}
	root, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, nil
	}
	repoPath = root
	inventory, artifacts, patchRefs := collectRBACCRDAuditData(repoPath)
	var annotations []SecurityAnnotation
	annotations = append(annotations, evalDeadRBACAPIGroups(repoPath, inventory, artifacts)...)
	annotations = append(annotations, evalStaleCRDPatchReferences(inventory, patchRefs)...)
	annotations = append(annotations, evalIncompleteRBACCRDAudit(inventory)...)
	return annotations, inventory.apiResources(artifacts, annotations)
}

func collectRBACCRDAuditData(repoPath string) (*rbacCRDInventory, []auditedRBACArtifact, []staleCRDPatchReference) {
	cachedEmbedMu.Lock()
	cachedEmbedData = make(map[string][]cachedEmbedEntry)
	cachedEmbedMu.Unlock()
	inventory := &rbacCRDInventory{
		groups:       make(map[string]struct{}),
		resources:    make(map[string]map[string]struct{}),
		subresources: make(map[string]map[string]map[string]struct{}),
		crds:         make(map[string]auditedCRD),
		ownDomains:   make(map[string]struct{}),
		ownedGroups:  make(map[string]struct{}),
	}
	var artifacts []auditedRBACArtifact
	var patchRefs []staleCRDPatchReference

	files, walkFailures := findRBACAuditYAMLFiles(repoPath)
	for _, incomplete := range walkFailures {
		inventory.crdCoverageIncomplete = true
		inventory.rbacCoverageIncomplete = true
		inventory.incompleteFiles = append(inventory.incompleteFiles, incomplete)
	}
	for _, path := range files {
		rel := filepath.ToSlash(relativePath(repoPath, path))
		docs, content, complete := parseRBACAuditYAML(path)
		if !complete {
			crdDefinitions, rbacArtifacts := incompleteAuditCoverage(rel, content)
			if crdDefinitions || rbacArtifacts {
				inventory.crdCoverageIncomplete = inventory.crdCoverageIncomplete || crdDefinitions
				inventory.rbacCoverageIncomplete = inventory.rbacCoverageIncomplete || rbacArtifacts
				inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
					Source:                rel,
					CRDDefinitions:        crdDefinitions,
					RBACArtifacts:         rbacArtifacts,
					Reason:                "YAML could not be fully read or parsed",
					SuppressAbsenceChecks: true,
				})
			}
		}
		traversal := &yamlAuditTraversal{active: make(map[*yaml.Node]bool)}
		for _, doc := range docs {
			collectRBACAuditDocument(doc, rel, inventory, &artifacts, &patchRefs, traversal)
		}
		if traversal.incomplete {
			crdIncomplete := strings.Contains(content, "kind: CustomResourceDefinition") || strings.Contains(content, "customresourcedefinition")
			rbacIncomplete := !crdIncomplete || strings.Contains(content, "kind: Role") || strings.Contains(content, "kind: ClusterRole") || strings.Contains(content, "rules:")
			if crdIncomplete {
				inventory.crdCoverageIncomplete = true
			}
			if rbacIncomplete {
				inventory.rbacCoverageIncomplete = true
			}
			inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
				Source:                rel,
				CRDDefinitions:        crdIncomplete,
				RBACArtifacts:         rbacIncomplete,
				Reason:                "recursive YAML aliases, merge lookups, or List nesting exceeded the audit traversal bound",
				SuppressAbsenceChecks: true,
			})
		}
	}

	collectGoAPIsForRBACAudit(repoPath, inventory)
	if m, inc := collectGoRBACMarkerArtifacts(repoPath); len(m) > 0 || len(inc) > 0 {
		artifacts = append(artifacts, m...)
		for _, f := range inc {
			inventory.rbacCoverageIncomplete = true
			incomplete := f
			incomplete.CRDDefinitions = false
			inventory.incompleteFiles = append(inventory.incompleteFiles, incomplete)
		}
	}
	var runtimeCandidates []string
	for _, artifact := range artifacts {
		if artifact.RuntimeCandidate {
			runtimeCandidates = append(runtimeCandidates, artifact.Source)
		}
	}
	embeddedRuntimeResources := collectGoEmbeddedRuntimeRBACPaths(repoPath, runtimeCandidates)
	for i := range artifacts {
		if artifacts[i].RuntimeCandidate {
			artifacts[i].RuntimeTemplate = embeddedRuntimeResources[artifacts[i].Source]
		}
	}
	for group := range inventory.ownedGroups {
		if !isPlatformAPIGroup(group) {
			inventory.ownDomains[apiGroupRegistrableDomain(group)] = struct{}{}
		}
	}
	sort.Slice(artifacts, func(i, j int) bool {
		if artifacts[i].Source != artifacts[j].Source {
			return artifacts[i].Source < artifacts[j].Source
		}
		if artifacts[i].Line != artifacts[j].Line {
			return artifacts[i].Line < artifacts[j].Line
		}
		return artifacts[i].Name < artifacts[j].Name
	})
	sort.Slice(patchRefs, func(i, j int) bool {
		if patchRefs[i].Source != patchRefs[j].Source {
			return patchRefs[i].Source < patchRefs[j].Source
		}
		return patchRefs[i].Line < patchRefs[j].Line
	})
	return inventory, artifacts, patchRefs
}

func incompleteAuditCoverage(source, content string) (bool, bool) {
	source = strings.ToLower(filepath.ToSlash(source))
	content = strings.ToLower(content)
	if strings.TrimSpace(content) == "" {
		return true, true
	}
	crdDefinitions := strings.Contains("/"+source, "/crd/") || strings.Contains("/"+source, "/crds/") ||
		strings.Contains(filepath.Base(source), "crd") ||
		strings.Contains(content, "customresourcedefinition") ||
		strings.Contains(content, "customresourcedefinitions:")
	rbacArtifacts := strings.Contains("/"+source, "/rbac/") ||
		strings.Contains(filepath.Base(source), "role") ||
		strings.Contains(filepath.Base(source), "permission") ||
		strings.Contains(filepath.Base(source), "clusterserviceversion") ||
		strings.Contains(content, "kind: role") || strings.Contains(content, "kind: clusterrole") ||
		strings.Contains(content, "kind: clusterserviceversion") ||
		strings.Contains(content, "apigroups:") || strings.Contains(content, "clusterpermissions:")
	return crdDefinitions, rbacArtifacts
}

func collectGoRBACMarkerArtifacts(repoPath string) ([]auditedRBACArtifact, []incompleteAuditFile) {
	var artifacts []auditedRBACArtifact
	var incomplete []incompleteAuditFile
	for _, path := range findGoFiles(repoPath) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		readPath := path
		if !filepath.IsAbs(readPath) {
			var ok bool
			readPath, ok = safeRepoJoin(repoPath, readPath)
			if !ok {
				continue
			}
		}
		data, err := os.ReadFile(readPath)
		if err != nil {
			incomplete = append(incomplete, incompleteAuditFile{
				Source: filepath.ToSlash(relativePath(repoPath, path)),
				CRDDefinitions: true,
				RBACArtifacts: true,
				Reason: "Go RBAC marker source could not be read: " + err.Error(),
				SuppressAbsenceChecks: true,
			})
			continue
		}
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, readPath, data, parser.ParseComments)
		if err != nil {
			incomplete = append(incomplete, incompleteAuditFile{
				Source: filepath.ToSlash(relativePath(repoPath, path)),
				CRDDefinitions: true,
				RBACArtifacts: true,
				Reason: "Go RBAC marker source could not be parsed: " + err.Error(),
				SuppressAbsenceChecks: true,
			})
			continue
		}
		for _, cg := range parsed.Comments {
			for _, c := range cg.List {
				match := kubebuilderAuditRBACRE.FindStringSubmatch(c.Text)
				if len(match) < 2 {
					continue
				}
				lineNo := fset.Position(c.Pos()).Line
				fields := parseKubebuilderMarker(match[1])
				groups := normalizeMarkerValues(fields["groups"])
				resources := normalizeMarkerValues(fields["resources"])
				if len(groups) == 0 {
					continue
				}
				artifacts = append(artifacts, auditedRBACArtifact{
					Name:   "kubebuilder RBAC marker",
					Kind:   "Kubebuilder RBAC marker",
					Source: filepath.ToSlash(relativePath(repoPath, path)),
					Line:   lineNo,
					Rules: []auditedRBACRule{{
						APIGroups:     groups,
						APIGroupsLine: repeatedLine(lineNo, len(groups)),
						Resources:     resources,
						Line:          lineNo,
					}},
					GoMarker: true,
				})
			}
		}
	}
	return artifacts, incomplete
}

type goEmbedReference struct {
	Source   string
	Variable string
}

type goEmbedPattern struct {
	Path          string
	IncludeHidden bool
}

func collectGoEmbeddedRuntimeRBACPaths(repoPath string, candidates []string) map[string]bool {
	if len(candidates) == 0 {
		return nil
	}
	root, err := filepath.Abs(repoPath)
	if err != nil {
		return nil
	}
	candidateSet := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidateSet[filepath.ToSlash(candidate)] = true
	}
	var goFiles []string
	for _, path := range findGoFiles(root) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		goFiles = append(goFiles, path)
	}
	sort.Strings(goFiles)

	contents := make(map[string]string, len(goFiles))
	filesByPackage := make(map[string][]string)
	embedFiles := make(map[string][]goEmbedReference)
	for _, path := range goFiles {
		readPath := path
		if !filepath.IsAbs(readPath) {
			var ok bool
			readPath, ok = safeRepoJoin(root, readPath)
			if !ok {
				continue
			}
		}
		data, err := os.ReadFile(readPath)
		if err != nil {
			continue
		}
		content := string(data)
		contents[readPath] = content
		packageDir := filepath.Dir(readPath)
		filesByPackage[packageDir] = append(filesByPackage[packageDir], readPath)
		lines := strings.Split(content, "\n")
		for lineIndex, line := range lines {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "//go:embed ") {
				continue
			}
			variable := goEmbedVariableName(lines, lineIndex)
			if variable == "" {
				continue
			}
			for _, pattern := range parseGoEmbedPatterns(strings.TrimSpace(strings.TrimPrefix(line, "//go:embed"))) {
				if filepath.IsAbs(pattern.Path) || strings.Contains(pattern.Path, "..") {
					continue
				}
				matches, err := filepath.Glob(filepath.Join(packageDir, filepath.FromSlash(pattern.Path)))
				if err != nil {
					continue
				}
				for _, match := range matches {
					for _, embedded := range goEmbedFiles(match, pattern.IncludeHidden) {
						relative := filepath.ToSlash(relativePath(root, embedded))
						if candidateSet[relative] {
							embedFiles[relative] = append(embedFiles[relative], goEmbedReference{
								Source:   readPath,
								Variable: variable,
							})
						}
					}
				}
			}
		}
	}

	used := make(map[string]bool)
	for resourcePath, references := range embedFiles {
		resourceAbsolute := filepath.Join(root, filepath.FromSlash(resourcePath))
		for _, reference := range references {
			packageDir := filepath.Dir(reference.Source)
			relativeResource, err := filepath.Rel(packageDir, resourceAbsolute)
			if err != nil {
				continue
			}
			relativeResource = filepath.ToSlash(relativeResource)
			var constants []string
			for _, pkgFile := range filesByPackage[packageDir] {
				for _, c := range embeddedResourceConstants(contents[pkgFile], relativeResource) {
					constants = append(constants, c)
				}
			}
			if len(constants) > 0 {
				// multiple constants handled via loop
			}
			directiveIsString := isEmbedStringVariableSource(contents[reference.Source], reference.Variable)
			for _, source := range filesByPackage[packageDir] {
				file, err := parser.ParseFile(token.NewFileSet(), source, contents[source], 0)
				if err != nil {
					continue
				}
				fallbackAllowed := directiveIsString
				matched := false
				for _, c := range constants {
					if goFileUsesEmbeddedResourceWithDirectiveType(file, reference.Variable, c, relativeResource, fallbackAllowed) {
						matched = true
						break
					}
				}
				if !matched && len(constants) == 0 {
					matched = goFileUsesEmbeddedResourceWithDirectiveType(file, reference.Variable, "", relativeResource, fallbackAllowed)
				}
				if matched {
					used[resourcePath] = true
					break
				}
			}
		}
	}
	return used
}

func goEmbedVariableName(lines []string, directiveLine int) string {
	inGroup := false
	depth := 0
	for i := 0; i < directiveLine; i++ {
		trim := strings.TrimSpace(lines[i])
		if idx := strings.Index(trim, "//"); idx >= 0 {
			trim = strings.TrimSpace(trim[:idx])
		}
		if trim == "var (" || strings.HasPrefix(trim, "var (") || trim == "var(" || strings.HasPrefix(trim, "var(") {
			depth++
		} else if trim == ")" && depth > 0 {
			depth--
		}
	}
	inGroup = depth > 0
	for i := directiveLine + 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if !inGroup && (line == "var (" || strings.HasPrefix(line, "var (") || line == "var(" || strings.HasPrefix(line, "var(")) {
			inGroup = true
			continue
		}
		if inGroup {
			if line == ")" {
				return ""
			}
			fields := strings.Fields(line)
			if len(fields) > 0 {
				return fields[0]
			}
			continue
		}
		if !strings.HasPrefix(line, "var ") {
			return ""
		}
		fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(line, "var ")))
		if len(fields) > 0 {
			return fields[0]
		}
		return ""
	}
	return ""
}

func parseGoEmbedPatterns(value string) []goEmbedPattern {
	var patterns []goEmbedPattern
	for i := 0; i < len(value); {
		for i < len(value) && (value[i] == ' ' || value[i] == '\t' || value[i] == '\n') {
			i++
		}
		if i >= len(value) {
			break
		}
		includeHidden := false
		if strings.HasPrefix(value[i:], "all:") {
			includeHidden = true
			i += len("all:")
		}
		if i >= len(value) {
			break
		}
		start := i
		if value[i] == '"' || value[i] == '`' {
			quote := value[i]
			i++
			for i < len(value) {
				if quote == '"' && value[i] == '\\' && i+1 < len(value) {
					i += 2
					continue
				}
				if value[i] == quote {
					i++
					break
				}
				i++
			}
		} else {
			for i < len(value) && value[i] != ' ' && value[i] != '\t' && value[i] != '\n' {
				i++
			}
		}
		field := value[start:i]
		if unquoted, err := strconv.Unquote(field); err == nil {
			field = unquoted
		} else {
			field = strings.Trim(field, `"'`)
		}
		if strings.HasPrefix(field, "all:") {
			includeHidden = true
			field = strings.TrimPrefix(field, "all:")
		}
		if field != "" {
			patterns = append(patterns, goEmbedPattern{Path: field, IncludeHidden: includeHidden})
		}
	}
	return patterns
}

func goEmbedFiles(path string, includeHidden bool) []string {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		return []string{path}
	}
	var files []string
	_ = filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.IsDir() {
			if current != path && !includeHidden &&
				(strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_")) {
				return fs.SkipDir
			}
			return nil
		}
		if !includeHidden && (strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_")) {
			return nil
		}
		if entry.Type()&fs.ModeSymlink == 0 {
			files = append(files, current)
		}
		return nil
	})
	return files
}

func embeddedResourceConstant(source, resourcePath string) string {
	consts := embeddedResourceConstants(source, resourcePath)
	if len(consts) > 0 {
		return consts[0]
	}
	return ""
}

func embeddedResourceConstants(source, resourcePath string) []string {
	var result []string
	if file, err := parser.ParseFile(token.NewFileSet(), "", source, 0); err == nil {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || (gen.Tok != token.CONST && gen.Tok != token.VAR) {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for idx, val := range vs.Values {
					if lit, ok := val.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if unquoted, err := strconv.Unquote(lit.Value); err == nil && unquoted == resourcePath {
							var name string
							if idx < len(vs.Names) {
								name = vs.Names[idx].Name
							} else if len(vs.Names) > 0 {
								name = vs.Names[0].Name
							}
							if name != "" {
								result = append(result, name)
							}
						}
					}
				}
			}
		}
		if len(result) > 0 {
			return result
		}
	}

	for _, line := range strings.Split(source, "\n") {
		if strings.Contains(strings.TrimSpace(line), "//go:embed ") {
			continue
		}
		equals := strings.IndexByte(line, '=')
		if equals < 0 {
			continue
		}
		value := strings.TrimSpace(line[equals+1:])
		if !strings.Contains(value, strconv.Quote(resourcePath)) &&
			!strings.Contains(value, "`"+resourcePath+"`") {
			continue
		}
		fields := strings.Fields(line[:equals])
		if len(fields) > 0 {
			result = append(result, fields[len(fields)-1])
		}
	}
	return result
}

func goFileUsesEmbeddedResource(path, source, embedVariable, resourceConstant, resourcePath string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return false
	}
	// Direct-value detection enabled when directive is string/[]byte, even if path constant exists.
	fallbackAllowed := isEmbedStringVariable(file, embedVariable)
	return goFileUsesEmbeddedResourceWithDirectiveType(file, embedVariable, resourceConstant, resourcePath, fallbackAllowed)
}

func goFileUsesEmbeddedResourceWithDirectiveType(file *ast.File, embedVariable, resourceConstant, resourcePath string, fallbackAllowed bool) bool {
	if file == nil {
		return false
	}
	found := false
	var walk func(ast.Node, bool) bool
	walk = func(n ast.Node, inDiagnostic bool) bool {
		if n == nil || found {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			if isRBACTemplateDiagnosticCall(goCallName(call)) {
				inDiagnostic = true
			}
			if goCallReadsEmbeddedFS(file, call, embedVariable, resourceConstant, resourcePath) {
				found = true
				return false
			}
			if fallbackAllowed && !inDiagnostic {
				if goCallConsumesEmbeddedValue(file, call, embedVariable) {
					found = true
					return false
				}
			} else if false && fallbackAllowed && inDiagnostic {
				if goCallConsumesEmbeddedValue(file, call, embedVariable) {
					found = true
					return false
				}
			}
			if found {
				return false
			}
		}
		if !inDiagnostic {
			if lit, ok := n.(*ast.CompositeLit); ok {
				if goCompositeRegistersEmbeddedTemplate(file, lit, embedVariable, resourceConstant, resourcePath) {
					found = true
					return false
				}
			}
			if ret, ok := n.(*ast.ReturnStmt); ok {
				for _, expr := range ret.Results {
					if goNodeReferencesIdentifier(file, expr, embedVariable) {
						found = true
						return false
					}
				}
			}
		}
		// Recurse with correct diagnostic context.
		nextDiagnostic := inDiagnostic
		if call, ok := n.(*ast.CallExpr); ok && isRBACTemplateDiagnosticCall(goCallName(call)) {
			nextDiagnostic = true
		}
		children := collectChildNodes(n)
		for _, child := range children {
			if !walk(child, nextDiagnostic) && found {
				return false
			}
		}
		return !found
	}
	for _, decl := range file.Decls {
		walk(decl, false)
		if found {
			return true
		}
	}
	return found
}

func collectChildNodes(n ast.Node) []ast.Node {
	var children []ast.Node
	switch node := n.(type) {
	case *ast.File:
		for _, d := range node.Decls {
			children = append(children, d)
		}
	case *ast.FuncDecl:
		if node.Recv != nil {
			children = append(children, node.Recv)
		}
		if node.Type != nil {
			children = append(children, node.Type)
		}
		if node.Body != nil {
			children = append(children, node.Body)
		}
	case *ast.FuncType:
		if node.Params != nil {
			children = append(children, node.Params)
		}
		if node.Results != nil {
			children = append(children, node.Results)
		}
	case *ast.BlockStmt:
		for _, s := range node.List {
			children = append(children, s)
		}
	case *ast.ExprStmt:
		children = append(children, node.X)
	case *ast.AssignStmt:
		for _, e := range node.Lhs {
			children = append(children, e)
		}
		for _, e := range node.Rhs {
			children = append(children, e)
		}
	case *ast.ReturnStmt:
		for _, e := range node.Results {
			children = append(children, e)
		}
	case *ast.IfStmt:
		if node.Init != nil {
			children = append(children, node.Init)
		}
		children = append(children, node.Cond)
		children = append(children, node.Body)
		if node.Else != nil {
			children = append(children, node.Else)
		}
	case *ast.ForStmt:
		if node.Init != nil {
			children = append(children, node.Init)
		}
		if node.Cond != nil {
			children = append(children, node.Cond)
		}
		if node.Post != nil {
			children = append(children, node.Post)
		}
		children = append(children, node.Body)
	case *ast.RangeStmt:
		if node.Key != nil {
			children = append(children, node.Key)
		}
		if node.Value != nil {
			children = append(children, node.Value)
		}
		children = append(children, node.X)
		children = append(children, node.Body)
	case *ast.DeclStmt:
		children = append(children, node.Decl)
	case *ast.GenDecl:
		for _, s := range node.Specs {
			children = append(children, s)
		}
	case *ast.ValueSpec:
		for _, v := range node.Values {
			children = append(children, v)
		}
		if node.Type != nil {
			children = append(children, node.Type)
		}
	case *ast.CallExpr:
		children = append(children, node.Fun)
		for _, a := range node.Args {
			children = append(children, a)
		}
	case *ast.CompositeLit:
		if node.Type != nil {
			children = append(children, node.Type)
		}
		for _, e := range node.Elts {
			children = append(children, e)
		}
	case *ast.KeyValueExpr:
		children = append(children, node.Key)
		children = append(children, node.Value)
	case *ast.BinaryExpr:
		children = append(children, node.X)
		children = append(children, node.Y)
	case *ast.UnaryExpr:
		children = append(children, node.X)
	case *ast.ParenExpr:
		children = append(children, node.X)
	case *ast.SelectorExpr:
		children = append(children, node.X)
		children = append(children, node.Sel)
	case *ast.IndexExpr:
		children = append(children, node.X)
		children = append(children, node.Index)
	case *ast.SliceExpr:
		children = append(children, node.X)
		if node.Low != nil {
			children = append(children, node.Low)
		}
		if node.High != nil {
			children = append(children, node.High)
		}
		if node.Max != nil {
			children = append(children, node.Max)
		}
	case *ast.StarExpr:
		children = append(children, node.X)
	case *ast.ArrayType:
		if node.Len != nil {
			children = append(children, node.Len)
		}
		children = append(children, node.Elt)
	case *ast.MapType:
		children = append(children, node.Key)
		children = append(children, node.Value)
	case *ast.ChanType:
		children = append(children, node.Value)
	case *ast.StructType:
		if node.Fields != nil {
			children = append(children, node.Fields)
		}
	case *ast.FieldList:
		for _, f := range node.List {
			children = append(children, f)
		}
	case *ast.Field:
		if node.Type != nil {
			children = append(children, node.Type)
		}
		if node.Tag != nil {
			children = append(children, node.Tag)
		}
	case *ast.CaseClause:
		for _, e := range node.List {
			children = append(children, e)
		}
		for _, s := range node.Body {
			children = append(children, s)
		}
	case *ast.SwitchStmt:
		if node.Init != nil {
			children = append(children, node.Init)
		}
		if node.Tag != nil {
			children = append(children, node.Tag)
		}
		children = append(children, node.Body)
	case *ast.TypeSwitchStmt:
		if node.Init != nil {
			children = append(children, node.Init)
		}
		children = append(children, node.Assign)
		children = append(children, node.Body)
	case *ast.DeferStmt:
		children = append(children, node.Call)
	case *ast.GoStmt:
		children = append(children, node.Call)
	default:
		// Fallback: use ast.Inspect to collect immediate children.
		ast.Inspect(n, func(child ast.Node) bool {
			if child == n {
				return true
			}
			children = append(children, child)
			return false
		})
	}
	return children
}

func isEmbedStringVariable(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, ident := range valueSpec.Names {
				if ident.Name != name {
					continue
				}
				// //go:embed string or []byte
				if identVal, ok := valueSpec.Type.(*ast.Ident); ok && (identVal.Name == "string" || isStringAlias(file, identVal.Name)) {
					return true
				}
				if arr, ok := valueSpec.Type.(*ast.ArrayType); ok {
					if elt, ok := arr.Elt.(*ast.Ident); ok && (elt.Name == "byte" || isStringAlias(file, elt.Name)) {
						return true
					}
				}
				if identVal, ok := valueSpec.Type.(*ast.Ident); ok && isByteSliceAlias(file, identVal.Name) {
					return true
				}
				// Check type from source if Type is nil (e.g., var x = "foo" without explicit type)
				// Fall back to inspecting values for string literal.
				return false
			}
		}
	}
	return false
}

func isStringAlias(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			if ident, ok := ts.Type.(*ast.Ident); ok && ident.Name == "string" {
				return true
			}
		}
	}
	return false
}

func isByteSliceAlias(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			if arr, ok := ts.Type.(*ast.ArrayType); ok {
				if ident, ok := arr.Elt.(*ast.Ident); ok && ident.Name == "byte" {
					return true
				}
			}
		}
	}
	return false
}

func isEmbedStringVariableSource(source, name string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "", source, 0)
	if err != nil {
		return false
	}
	return isEmbedStringVariable(file, name)
}

func goCompositeRegistersEmbeddedTemplate(file *ast.File, literal *ast.CompositeLit, embedVariable, resourceConstant, resourcePath string) bool {
	if isTemplateInfoType(literal.Type) {
		return goCompositeHasEmbeddedFSPath(file, literal, embedVariable, resourceConstant, resourcePath)
	}
	arrayType, ok := literal.Type.(*ast.ArrayType)
	if !ok || !isTemplateInfoType(arrayType.Elt) {
		return false
	}
	for _, element := range literal.Elts {
		if nested, ok := element.(*ast.CompositeLit); ok &&
			goCompositeHasEmbeddedFSPath(file, nested, embedVariable, resourceConstant, resourcePath) {
			return true
		}
	}
	return false
}

func isTemplateInfoType(expression ast.Expr) bool {
	switch value := expression.(type) {
	case *ast.Ident:
		return value.Name == "TemplateInfo"
	case *ast.SelectorExpr:
		return value.Sel.Name == "TemplateInfo"
	default:
		return false
	}
}

func goCompositeHasEmbeddedFSPath(file *ast.File, literal *ast.CompositeLit, embedVariable, resourceConstant, resourcePath string) bool {
	hasFileSystem := false
	hasPath := false
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "FS":
			hasFileSystem = goNodeReferencesPackageVar(file, field.Value, embedVariable)
		case "Path":
			hasPath = goNodeReferencesEmbeddedPath(file, field.Value, resourceConstant, resourcePath)
		}
	}
	return hasFileSystem && hasPath
}

func goCallReadsEmbeddedFS(file *ast.File, call *ast.CallExpr, embedVariable, resourceConstant, resourcePath string) bool {
	name := goCallName(call)
	usesGlob := name == "ParseFS" || name == "ParseGlob" || name == "Glob"
	var hasPath bool
	if usesGlob {
		hasPath = goNodeReferencesEmbeddedPathGlob(file, call, resourceConstant, resourcePath)
	} else {
		hasPath = goNodeReferencesEmbeddedPath(file, call, resourceConstant, resourcePath)
	}
	if !hasPath {
		return false
	}
	switch function := call.Fun.(type) {
	case *ast.SelectorExpr:
		if receiver, ok := function.X.(*ast.Ident); ok &&
			receiver.Name == embedVariable && isEmbeddedFSReadMethod(name) {
			if goIdentResolvesToPackageVar(file, receiver, embedVariable) {
				return true
			}
		}
	}
	return isEmbeddedFSReadFunction(name) && goCallArgumentsReferenceIdentifier(file, call, embedVariable)
}

func goCallConsumesEmbeddedValue(file *ast.File, call *ast.CallExpr, embedVariable string) bool {
	name := goCallName(call)
	if isRBACTemplateDiagnosticCall(name) || name == "len" || name == "cap" {
		return false
	}
	return goNodeReferencesIdentifier(file, call, embedVariable)
}

func isRBACTemplateDiagnosticCall(name string) bool {
	switch name {
	case "Print", "Printf", "Println", "Debug", "Debugf", "Info", "Infof",
		"Warn", "Warnf", "Error", "Errorf", "Trace", "Tracef", "Fatal", "Fatalf":
		return true
	default:
		return false
	}
}

func goCallName(call *ast.CallExpr) string {
	switch function := call.Fun.(type) {
	case *ast.Ident:
		return function.Name
	case *ast.SelectorExpr:
		return function.Sel.Name
	default:
		return ""
	}
}

func isEmbeddedFSReadMethod(name string) bool {
	switch name {
	case "Open", "ReadFile", "ReadDir", "Glob", "Stat":
		return true
	default:
		return false
	}
}

func isEmbeddedFSReadFunction(name string) bool {
	switch name {
	case "ReadFile", "ReadDir", "Glob", "Stat", "ParseFS":
		return true
	default:
		return false
	}
}

func goCallArgumentsReferenceIdentifier(file *ast.File, call *ast.CallExpr, name string) bool {
	for _, argument := range call.Args {
		if goNodeReferencesIdentifier(file, argument, name) {
			return true
		}
	}
	return false
}

func goNodeReferencesIdentifier(file *ast.File, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found {
			return false
		}
		if sel, ok := child.(*ast.SelectorExpr); ok {
			if sel.X != nil {
				ast.Inspect(sel.X, func(n ast.Node) bool {
					if ident, ok := n.(*ast.Ident); ok && ident.Name == name {
						if goIdentResolvesToPackageVar(file, ident, name) {
							found = true
							return false
						}
					}
					return !found
				})
			}
			return false
		}
		if call, ok := child.(*ast.CallExpr); ok {
			cname := goCallName(call)
			if cname == "len" || cname == "cap" || isRBACTemplateDiagnosticCall(cname) {
				return false
			}
		}
		if _, ok := child.(*ast.FuncLit); ok {
			return false
		}
		ident, ok := child.(*ast.Ident)
		if ok && ident.Name == name {
			if goIdentResolvesToPackageVar(file, ident, name) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}


func goIdentResolvesToPackageVar(file *ast.File, ident *ast.Ident, name string) bool {
	if ident == nil || ident.Name != name {
		return false
	}
	if ident.Obj == nil {
		return true
	}
	if file == nil {
		return false
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, n := range vs.Names {
				if n.Obj == ident.Obj {
					return true
				}
			}
		}
	}
	return false
}

func goNodeReferencesPackageVar(file *ast.File, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found {
			return false
		}
		if call, ok := child.(*ast.CallExpr); ok {
			cname := goCallName(call)
			if cname == "len" || cname == "cap" || isRBACTemplateDiagnosticCall(cname) {
				return false
			}
		}
		if _, ok := child.(*ast.FuncLit); ok {
			return false
		}
		ident, ok := child.(*ast.Ident)
		if ok && ident.Name == name && goIdentResolvesToPackageVar(file, ident, name) {
			found = true
			return false
		}
		return true
	})
	return found
}

func goNodeReferencesEmbeddedPath(file *ast.File, node ast.Node, resourceConstant, resourcePath string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		switch value := child.(type) {
		case *ast.Ident:
			if resourceConstant != "" && value.Name == resourceConstant {
				if !goIdentResolvesToPackageVar(file, value, resourceConstant) {
					return !found
				}
				found = true
			}
		case *ast.BasicLit:
			if value.Kind == token.STRING {
				unquoted, err := strconv.Unquote(value.Value)
				if err == nil && unquoted == resourcePath {
					found = true
				}
			}
		}
		return !found
	})
	return found
}



func goNodeReferencesEmbeddedPathGlob(file *ast.File, node ast.Node, resourceConstant, resourcePath string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		switch value := child.(type) {
		case *ast.Ident:
			if resourceConstant != "" && value.Name == resourceConstant {
				if !goIdentResolvesToPackageVar(file, value, resourceConstant) {
					return !found
				}
				found = true
			} else if cv := constantStringValue(file, value.Name); cv != "" {
				if !goIdentResolvesToPackageVar(file, value, value.Name) {
					return !found
				}
				if cv == resourcePath {
					found = true
				} else if matched, err := filepath.Match(cv, resourcePath); err == nil && matched {
					found = true
				} else if matched, err := path.Match(cv, resourcePath); err == nil && matched {
					found = true
				}
			} else if cv := packageConstantStringValue(file, value.Name); cv != "" {
				if !goIdentResolvesToPackageVar(file, value, value.Name) {
					return !found
				}
				if cv == resourcePath {
					found = true
				} else if matched, err := filepath.Match(cv, resourcePath); err == nil && matched {
					found = true
				} else if matched, err := path.Match(cv, resourcePath); err == nil && matched {
					found = true
				}
			}
		case *ast.BasicLit:
			if value.Kind == token.STRING {
				unquoted, err := strconv.Unquote(value.Value)
				if err == nil {
					if unquoted == resourcePath {
						found = true
					} else if matched, err := filepath.Match(unquoted, resourcePath); err == nil && matched {
						found = true
					} else if matched, err := path.Match(unquoted, resourcePath); err == nil && matched {
						found = true
					}
				}
			}
		}
		return !found
	})
	return found
}

func constantStringValue(file *ast.File, name string) string {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for idx, ident := range vs.Names {
				if ident.Name != name {
					continue
				}
				if idx < len(vs.Values) {
					if lit, ok := vs.Values[idx].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if unquoted, err := strconv.Unquote(lit.Value); err == nil {
							return unquoted
						}
					}
				} else if len(vs.Values) > 0 {
					if lit, ok := vs.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if unquoted, err := strconv.Unquote(lit.Value); err == nil {
							return unquoted
						}
					}
				}
			}
		}
	}
	return ""
}

func packageConstantStringValue(file *ast.File, name string) string {
	if file == nil {
		return ""
	}
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.CONST {
			for _, spec := range gen.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for idx, ident := range vs.Names {
						if ident.Name == name {
							if idx < len(vs.Values) {
								if lit, ok := vs.Values[idx].(*ast.BasicLit); ok && lit.Kind == token.STRING {
									if unquoted, err := strconv.Unquote(lit.Value); err == nil {
										return unquoted
									}
								}
							}
						}
					}
				}
			}
		}
	}
	// Search sibling files in same package via global cache - use findGoFiles approximation
	// Fallback: use embeddedResourceConstants logic which already scans package
	return ""
}

func normalizeMarkerValues(value interface{}) []string {
	var items []string
	switch values := value.(type) {
	case []string:
		items = values
	case []interface{}:
		for _, item := range values {
			if text, ok := item.(string); ok {
				items = append(items, text)
			}
		}
	case string:
		items = strings.Split(values, ";")
	}
	var values []string
	for _, item := range items {
		item = strings.Trim(strings.TrimSpace(item), `"'`)
		if item != "" {
			values = append(values, item)
		}
	}
	return values
}

func repeatedLine(line, count int) []int {
	lines := make([]int, count)
	for i := range lines {
		lines[i] = line
	}
	return lines
}

func findRBACAuditYAMLFiles(repoPath string) ([]string, []incompleteAuditFile) {
	root, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, []incompleteAuditFile{{
			Source:                filepath.ToSlash(repoPath),
			CRDDefinitions:        true,
			RBACArtifacts:         true,
			Reason:                "YAML directory traversal could not resolve the repository root",
			SuppressAbsenceChecks: true,
		}}
	}
	var files []string
	var incomplete []incompleteAuditFile
	excludedOverrides := map[string]bool{"examples": false}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			source := filepath.ToSlash(relativePath(root, path))
			incomplete = append(incomplete, incompleteAuditFile{
				Source:                source,
				CRDDefinitions:        true,
				RBACArtifacts:         true,
				Reason:                "YAML directory traversal failed: " + walkErr.Error(),
				SuppressAbsenceChecks: true,
			})
			return nil
		}
		if entry.IsDir() {
			if path == root {
				return nil
			}
			name := entry.Name()
			if isExcludedDir(name, excludedOverrides) {
				return fs.SkipDir
			}
			if strings.HasPrefix(name, ".") {
				// Hidden directories may still contain embed-selected YAML (e.g., all: pattern).
				// Defer filtering to file level; allow walk but files will be filtered unless embed-selected.
				return nil
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		nameLower := strings.ToLower(entry.Name())
		isYAML := strings.HasSuffix(nameLower, ".yaml") || strings.HasSuffix(nameLower, ".yml") ||
			strings.HasSuffix(nameLower, ".yaml.tmpl") || strings.HasSuffix(nameLower, ".yml.tmpl")
		if isYAML {
			// Hidden files/dirs normally excluded, but include if selected by go:embed all: pattern
			rel := filepath.ToSlash(relativePath(root, path))
			if strings.HasPrefix(rel, ".") || strings.HasPrefix(entry.Name(), ".") || strings.Contains(rel, "/.") {
				if !isHiddenPathEmbedSelected(root, path) {
					return nil
				}
			}
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		incomplete = append(incomplete, incompleteAuditFile{
			Source:                ".",
			CRDDefinitions:        true,
			RBACArtifacts:         true,
			Reason:                "YAML directory traversal failed: " + err.Error(),
			SuppressAbsenceChecks: true,
		})
	}
	sort.Strings(files)
	return files, incomplete
}


var cachedEmbedData = make(map[string][]cachedEmbedEntry)
var cachedEmbedMu sync.Mutex

type cachedEmbedEntry struct {
	Pattern      string
	IncludeHidden bool
	PackageDir   string
}

func isHiddenPathEmbedSelected(root, filePath string) bool {
	rel, err := filepath.Rel(root, filePath)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	// Populate cache on first miss
	if _, ok := func() (bool, bool) { cachedEmbedMu.Lock(); defer cachedEmbedMu.Unlock(); _, ok := cachedEmbedData[root]; return ok, ok }(); !ok {
		_ = getCachedEmbedEntries(root)
	}
	cachedEmbedMu.Lock()
	_, cached := cachedEmbedData[root]
	cachedEmbedMu.Unlock()
	if cached {
		entries := getCachedEmbedEntries(root)
		for _, e := range entries {
			resolvedPat := e.Pattern
			if e.PackageDir != "" && !path.IsAbs(resolvedPat) {
				resolvedPat = path.Join(e.PackageDir, resolvedPat)
			}
			if ok, _ := path.Match(resolvedPat, rel); ok {
				return true
			}
			if matched, _ := filepath.Match(resolvedPat, rel); matched {
				return true
			}
			checkPrefix := func(prefix string) bool {
				if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
					if !e.IncludeHidden {
						rest := strings.TrimPrefix(rel, prefix)
						rest = strings.TrimPrefix(rest, "/")
						for _, seg := range strings.Split(rest, "/") {
							if seg == "" {
								continue
							}
							if strings.HasPrefix(seg, ".") || strings.HasPrefix(seg, "_") {
								return false
							}
						}
					}
					return true
				}
				return false
			}
			if checkPrefix(resolvedPat) || checkPrefix(strings.TrimSuffix(resolvedPat, "/*")) {
				return true
			}
			if strings.ContainsAny(resolvedPat, "*?[") {
				globPat := filepath.Join(root, filepath.FromSlash(resolvedPat))
				if matches, _ := filepath.Glob(globPat); len(matches) > 0 {
					for _, m := range matches {
						if info, err := os.Stat(m); err != nil || !info.IsDir() {
							continue
						}
						relMatch, _ := filepath.Rel(root, m)
						relMatch = filepath.ToSlash(relMatch)
						if checkPrefix(relMatch) {
							return true
						}
					}
				}
			}
		}
		return false
	}
	goFiles := findGoFiles(root)
	for _, gf := range goFiles {
		gfAbs := gf
		if !filepath.IsAbs(gfAbs) {
			if joined, ok := safeRepoJoin(root, gfAbs); ok {
				gfAbs = joined
			}
		}
		data, err := os.ReadFile(gfAbs)
		if err != nil {
			continue
		}
		gfRel, _ := filepath.Rel(root, gfAbs)
		gfRel = filepath.ToSlash(gfRel)
		packageDir := path.Dir(gfRel)
		if packageDir == "." {
			packageDir = ""
		}
		for _, line := range strings.Split(string(data), "\n") {
			trim := strings.TrimSpace(line)
			if !strings.HasPrefix(trim, "//go:embed ") {
				continue
			}
			for _, pat := range parseGoEmbedPatterns(strings.TrimSpace(strings.TrimPrefix(trim, "//go:embed"))) {
				// Resolve pattern relative to package dir and check full path before hidden filtering
				resolvedPat := pat.Path
				if packageDir != "" && !path.IsAbs(resolvedPat) {
					resolvedPat = path.Join(packageDir, resolvedPat)
				}
				if ok, _ := path.Match(resolvedPat, rel); ok {
					return true
				}
				if matched, _ := filepath.Match(resolvedPat, rel); matched {
					return true
				}
				// Directory prefix match must respect hidden-file filtering like goEmbedFiles.
				// Only accept prefix if it is a path segment boundary and hidden segments are allowed.
				checkPrefix := func(prefix string) bool {
					if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
						if !pat.IncludeHidden {
							rest := strings.TrimPrefix(rel, prefix)
							rest = strings.TrimPrefix(rest, "/")
							for _, seg := range strings.Split(rest, "/") {
								if seg == "" {
									continue
								}
								if strings.HasPrefix(seg, ".") || strings.HasPrefix(seg, "_") {
									return false
								}
							}
						}
						return true
					}
					return false
				}
				if checkPrefix(resolvedPat) || checkPrefix(strings.TrimSuffix(resolvedPat, "/*")) {
					return true
				}
				// Expand directory globs before checking hidden descendants (e.g., all:resources/*/roles).
				if strings.ContainsAny(resolvedPat, "*?[") {
					globPat := filepath.Join(root, filepath.FromSlash(resolvedPat))
					if matches, _ := filepath.Glob(globPat); len(matches) > 0 {
						for _, m := range matches {
							if info, err := os.Stat(m); err != nil || !info.IsDir() {
								continue
							}
							relMatch, _ := filepath.Rel(root, m)
							relMatch = filepath.ToSlash(relMatch)
							if checkPrefix(relMatch) {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

func getCachedEmbedEntries(root string) []cachedEmbedEntry {
	cachedEmbedMu.Lock()
	defer cachedEmbedMu.Unlock()
	if v, ok := cachedEmbedData[root]; ok {
		if v == nil {
			return []cachedEmbedEntry{}
		}
		return v
	}
	goFiles := findGoFiles(root)
	var entries []cachedEmbedEntry
	for _, gf := range goFiles {
		gfAbs := gf
		if !filepath.IsAbs(gfAbs) {
			if joined, ok := safeRepoJoin(root, gfAbs); ok {
				gfAbs = joined
			}
		}
		data, err := os.ReadFile(gfAbs)
		if err != nil {
			continue
		}
		gfRel, _ := filepath.Rel(root, gfAbs)
		gfRel = filepath.ToSlash(gfRel)
		packageDir := path.Dir(gfRel)
		if packageDir == "." {
			packageDir = ""
		}
		for _, line := range strings.Split(string(data), "\n") {
			trim := strings.TrimSpace(line)
			if !strings.HasPrefix(trim, "//go:embed ") {
				continue
			}
			for _, pat := range parseGoEmbedPatterns(strings.TrimSpace(strings.TrimPrefix(trim, "//go:embed"))) {
				entries = append(entries, cachedEmbedEntry{Pattern: pat.Path, IncludeHidden: pat.IncludeHidden, PackageDir: packageDir})
			}
		}
	}
	cachedEmbedData[root] = entries
	return entries
}

func getCachedEmbedPatterns(root string) []string {
	entries := getCachedEmbedEntries(root)
	var out []string
	for _, e := range entries {
		out = append(out, e.Pattern)
	}
	return out
}

func parseRBACAuditYAML(path string) ([]*yaml.Node, string, bool) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", false
	}
	info, err := file.Stat()
	if err != nil || info.Size() > maxFileSize {
		_ = file.Close()
		return nil, "", false
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxFileSize)+1))
	closeErr := file.Close()
	if err != nil || closeErr != nil || len(data) > maxFileSize {
		return nil, "", false
	}
	content := string(data)
	if isGoTemplateYAMLPath(path) || strings.Contains(content, "{{") {
		content = stripGoTemplateDirectives(content)
	}
	decoder := yaml.NewDecoder(bytes.NewBufferString(content))
	var docs []*yaml.Node
	for {
		var document yaml.Node
		err := decoder.Decode(&document)
		if err == io.EOF {
			return docs, content, true
		}
		if err != nil {
			return docs, content, false
		}
		if len(document.Content) > 0 {
			docs = append(docs, document.Content[0])
		}
	}
}

func isGoTemplateYAMLPath(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return strings.Contains(base, ".tmpl.") || strings.HasSuffix(base, ".yaml.tmpl") || strings.HasSuffix(base, ".yml.tmpl")
}

func collectRBACAuditDocument(doc *yaml.Node, source string, inventory *rbacCRDInventory, artifacts *[]auditedRBACArtifact, patchRefs *[]staleCRDPatchReference, traversal *yamlAuditTraversal) {
	value := func(node *yaml.Node, key string) *yaml.Node {
		return yamlNodeValue(node, key, traversal)
	}
	doc = resolveYAMLNode(doc)
	if doc == nil || traversal.nodes >= maxRBACAuditYAMLNodes || traversal.active[doc] {
		traversal.incomplete = true
		return
	}
	traversal.nodes++
	traversal.active[doc] = true
	defer delete(traversal.active, doc)
	kindPre := yamlNodeString(value(doc, "kind"))
	listItemKind := ""
	if strings.HasSuffix(kindPre, "List") && kindPre != "List" {
		switch kindPre {
		case "CustomResourceDefinitionList":
			listItemKind = "CustomResourceDefinition"
		case "RoleList":
			listItemKind = "Role"
		case "ClusterRoleList":
			listItemKind = "ClusterRole"
		case "ClusterServiceVersionList":
			listItemKind = "ClusterServiceVersion"
		}
	}
	if kindPre == "List" || listItemKind != "" {
		for _, item := range yamlNodeSequence(value(doc, "items")) {
			resolved, _ := resolveYAMLNodeForAudit(item)
			if resolved == nil {
				continue
			}
			if listItemKind != "" && yamlNodeString(yamlNodeValue(resolved, "kind", traversal)) == "" {
				if resolved.Content != nil {
					resolved = &yaml.Node{Kind: yaml.MappingNode, Content: append([]*yaml.Node{{Kind: yaml.ScalarNode, Value: "kind"}, {Kind: yaml.ScalarNode, Value: listItemKind}}, resolved.Content...)}
				}
			}
			collectRBACAuditDocument(resolved, source, inventory, artifacts, patchRefs, traversal)
		}
		return
	}

	kind := kindPre
	switch kind {
	case "CustomResourceDefinition":
		spec := value(doc, "spec")
		group := yamlNodeString(value(spec, "group"))
		names := value(spec, "names")
		plural := yamlNodeString(value(names, "plural"))
		crdKind := yamlNodeString(value(names, "kind"))
		scope := yamlNodeString(value(spec, "scope"))
		line := yamlNodeLine(value(names, "plural"), yamlNodeLine(doc))
		if isCRDPatchPath(source) && !isPrefetchedManifestPath(source) {
			metadata := value(doc, "metadata")
			nameNode := value(metadata, "name")
			if name := yamlNodeString(nameNode); name != "" {
				if isDynamicRBACTemplateValue(name) {
					inventory.crdCoverageIncomplete = true
					inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{Source: source, CRDDefinitions: true, Reason: "CRD patch name contains unresolved template", SuppressAbsenceChecks: true})
					return
				}
				*patchRefs = append(*patchRefs, staleCRDPatchReference{
					Name:   name,
					Source: source,
					Line:   yamlNodeLine(nameNode, yamlNodeLine(doc)),
				})
			}
			return
		}
		if group != "" && plural != "" {
			if isDynamicRBACTemplateValue(group) || isDynamicRBACTemplateValue(plural) {
				inventory.crdCoverageIncomplete = true
				inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
					Source:                source,
					CRDDefinitions:        true,
					Reason:                "CRD group or plural contains unresolved template placeholder",
					SuppressAbsenceChecks: true,
				})
				return
			}
			inventory.addCRD(auditedCRD{
				Group:                group,
				Plural:               plural,
				Kind:                 crdKind,
				Scope:                scope,
				Subresources:         yamlCRDSubresources(spec, traversal),
				SubresourcesKnown:    true,
				Source:               source,
				Line:                 line,
				Rank:                 3,
				OwnedByRepo:          !isPrefetchedManifestPath(source) && !strings.HasPrefix(source, "examples/"),
				RepositoryDefinition: !isPrefetchedManifestPath(source) && !strings.HasPrefix(source, "examples/"),
			})
			return
		}
	case "ClusterServiceVersion":
		prefetched := isPrefetchedManifestPath(source)
		collectCSVOwnedCRDs(doc, source, inventory, !prefetched && !strings.HasPrefix(source, "examples/"), traversal)
		if !prefetched {
			*artifacts = append(*artifacts, collectCSVPermissionArtifacts(doc, source, traversal)...)
		}
	case "Role", "ClusterRole":
		if isPrefetchedManifestPath(source) {
			return
		}
		metadata := value(doc, "metadata")
		name := yamlNodeString(value(metadata, "name"))
		*artifacts = append(*artifacts, auditedRBACArtifact{
			Name:             name,
			Kind:             kind,
			Source:           source,
			Line:             yamlNodeLine(doc),
			Rules:            parseAuditedRBACRules(doc, traversal),
			RuntimeCandidate: isRuntimeRBACPath(source),
			EndUserFacing:    isEndUserFacingRole(name, metadata, traversal),
		})
	}
}

func collectCSVOwnedCRDs(doc *yaml.Node, source string, inventory *rbacCRDInventory, ownedByRepo bool, traversal *yamlAuditTraversal) {
	owned := yamlNodePathForAudit(doc, traversal, "spec", "customresourcedefinitions", "owned")
	for _, item := range yamlNodeSequence(owned) {
		nameNode := yamlNodeValue(item, "name", traversal)
		plural, group := splitCRDName(yamlNodeString(nameNode))
		if group == "" || plural == "" {
			continue
		}
		if isDynamicRBACTemplateValue(group) || isDynamicRBACTemplateValue(plural) {
			inventory.crdCoverageIncomplete = true
			inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
				Source:                source,
				CRDDefinitions:        true,
				Reason:                "CSV-owned CRD name contains unresolved template placeholder",
				SuppressAbsenceChecks: true,
			})
			continue
		}
		inventory.addCRD(auditedCRD{
			Group:             group,
			Plural:            plural,
			Kind:              yamlNodeString(yamlNodeValue(item, "kind", traversal)),
			Source:            source,
			Line:              yamlNodeLine(nameNode, yamlNodeLine(item)),
			Rank:              1,
			SubresourcesKnown: false,
			OwnedByRepo:       ownedByRepo,
		})
	}
}

func collectCSVPermissionArtifacts(doc *yaml.Node, source string, traversal *yamlAuditTraversal) []auditedRBACArtifact {
	installSpec := yamlNodePathForAudit(doc, traversal, "spec", "install", "spec")
	var artifacts []auditedRBACArtifact
	for _, field := range []string{"permissions", "clusterPermissions"} {
		for _, permission := range yamlNodeSequence(yamlNodeValue(installSpec, field, traversal)) {
			rules := parseAuditedRBACRules(permission, traversal)
			if len(rules) == 0 {
				continue
			}
			artifacts = append(artifacts, auditedRBACArtifact{
				Name:   yamlNodeString(yamlNodeValue(permission, "serviceAccountName", traversal)),
				Kind:   "CSV " + field,
				Source: source,
				Line:   yamlNodeLine(permission),
				Rules:  rules,
				CSV:    true,
			})
		}
	}
	return artifacts
}

func parseAuditedRBACRules(roleOrPermission *yaml.Node, traversal ...*yamlAuditTraversal) []auditedRBACRule {
	rulesNode := yamlNodeValue(roleOrPermission, "rules", traversal...)
	if rulesNode != nil && isDynamicRBACTemplateValue(yamlNodeString(rulesNode)) {
		if len(traversal) > 0 && traversal[0] != nil {
			traversal[0].incomplete = true
		}
		return nil
	}
	var rules []auditedRBACRule
	var t *yamlAuditTraversal
	if len(traversal) > 0 {
		t = traversal[0]
	}
	for _, ruleNode := range yamlNodeSequence(rulesNode) {
		if t != nil {
			t.nodes++
			if t.nodes > maxRBACAuditYAMLNodes {
				markYAMLTraversalIncomplete(traversal)
				break
			}
		}
		apiGroupsNode := yamlNodeValue(ruleNode, "apiGroups", traversal...)
		apiGroups, apiGroupsLines := yamlNodeStringsWithLines(apiGroupsNode)
		line := yamlNodeLineFromAlias(rulesNode, ruleNode)
		if len(apiGroupsLines) > 0 {
			line = apiGroupsLines[0]
		}
		// For whole-rule alias, preserve use-site line for all inherited group lines
		if ruleNode.Kind == yaml.AliasNode && ruleNode.Line > 0 {
			for i := range apiGroupsLines {
				apiGroupsLines[i] = ruleNode.Line
			}
			line = ruleNode.Line
		}
		if rulesNode != nil && rulesNode.Kind == yaml.AliasNode && rulesNode.Line > 0 {
			for i := range apiGroupsLines {
				apiGroupsLines[i] = rulesNode.Line
			}
			line = rulesNode.Line
		}
		rules = append(rules, auditedRBACRule{
			APIGroups:     apiGroups,
			APIGroupsLine: apiGroupsLines,
			Resources:     yamlNodeStrings(yamlNodeValue(ruleNode, "resources", traversal...)),
			ResourceNames: yamlNodeStrings(yamlNodeValue(ruleNode, "resourceNames", traversal...)),
			Line:          line,
		})
	}
	return rules
}

func collectGoAPIsForRBACAudit(repoPath string, inventory *rbacCRDInventory) {
	collectGoAPIsForRBACAuditWith(repoPath, inventory, filepath.WalkDir, os.ReadFile)
}

func collectGoAPIsForRBACAuditWith(
	repoPath string,
	inventory *rbacCRDInventory,
	walkDir func(string, fs.WalkDirFunc) error,
	readFile func(string) ([]byte, error),
) {
	apiRoots := []string{
		filepath.Join(repoPath, "api"),
		filepath.Join(repoPath, "apis"),
		filepath.Join(repoPath, "pkg", "apis"),
	}
	var files []string
	walkFailed := false
	foundRoot := false
	for _, apiRoot := range apiRoots {
		rootInfo, err := os.Stat(apiRoot)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API directory could not be inspected: "+err.Error())
			}
			continue
		}
		if !rootInfo.IsDir() {
			markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API path is not a directory")
			continue
		}
		foundRoot = true
		walkErr := walkDir(apiRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			walkFailed = true
			markGoAPICoverageIncomplete(
				inventory, repoPath, path, "Go API directory walk failed: "+walkErr.Error(),
			)
			return nil
		}
		if entry == nil {
			walkFailed = true
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API directory walk returned no entry")
			return nil
		}
		if entry.IsDir() {
			if path != apiRoot && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})
		if walkErr != nil && !walkFailed {
			markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API directory walk failed: "+walkErr.Error())
		}
	}
	if !foundRoot {
		return
	}
	sort.Strings(files)

	groupByDir := make(map[string]string)
	sourceByPath := make(map[string][]byte, len(files))
	for _, path := range files {
		content, err := readFile(path)
		if err != nil {
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API source could not be read: "+err.Error())
			continue
		}
		sourceByPath[path] = content
		text := string(content)
		group := ""
		if match := apiGroupMarkerRE.FindStringSubmatch(text); len(match) > 1 {
			group = match[1]
		} else if strings.HasSuffix(filepath.Base(path), "groupversion_info.go") {
			if match := apiGroupValueRE.FindStringSubmatch(text); len(match) > 1 {
				group = match[1]
			} else if match := groupNameValueRE.FindStringSubmatch(text); len(match) > 1 {
				group = match[1]
			}
		}
		if group != "" {
			dir := filepath.Dir(path)
			if groupByDir[dir] == "" {
				groupByDir[dir] = group
			}
			inventory.addGroup(group)
			inventory.ownedGroups[group] = struct{}{}
		}
	}

	for _, path := range files {
		content, exists := sourceByPath[path]
		if !exists {
			continue
		}
		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, content, parser.ParseComments)
		if err != nil {
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API source could not be parsed: "+err.Error())
			continue
		}
		group := apiGroupForDirectory(filepath.Dir(path), groupByDir)
		for _, declaration := range file.Decls {
			typeDeclaration, ok := declaration.(*ast.GenDecl)
			if !ok || typeDeclaration.Tok != token.TYPE {
				continue
			}
			declarationComments := rawCommentGroup(typeDeclaration.Doc)
			for _, spec := range typeDeclaration.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Name == nil || typeSpec.Type == nil {
					continue
				}
				if _, ok := typeSpec.Type.(*ast.StructType); !ok {
					continue
				}
				markerText := declarationComments
				if typeSpec.Doc != nil {
					markerText += rawCommentGroup(typeSpec.Doc)
				}
				if typeSpec.Comment != nil {
					markerText += "\n" + rawCommentGroup(typeSpec.Comment)
				}
				markerText += "\n" + rawCommentsBeforeType(file, typeDeclaration, typeSpec)
				// Honor explicit resource markers before excluding list wrappers.
				if strings.HasSuffix(typeSpec.Name.Name, "List") && isListWrapperType(typeSpec) {
					if plural, _ := parseGoResourceMarker(markerText); plural == "" {
						continue
					}
				}
				if !strings.Contains(markerText, "+kubebuilder:object:root=true") &&
					!strings.Contains(markerText, "+kubebuilder:resource:") {
					continue
				}
				if group == "" {
					markGoAPICoverageIncomplete(
						inventory, repoPath, path, "Go API resource group could not be resolved",
					)
					continue
				}
				plural, scope := parseGoResourceMarker(markerText)
				if plural == "" {
					plural = pluralizeKind(typeSpec.Name.Name)
				}
				if scope == "" {
					scope = "Namespaced"
				}
				position := fileSet.Position(typeSpec.Pos())
				subresources := goCRDSubresources(markerText)
				if isGoTypeUnservedVersion(markerText) {
					subresources = nil
				}
				inventory.addCRD(auditedCRD{
					Group:                group,
					Plural:               plural,
					Kind:                 typeSpec.Name.Name,
					Scope:                scope,
					Subresources:         subresources,
					Source:               filepath.ToSlash(relativePath(repoPath, path)),
					Line:                 position.Line,
					Rank:                 2,
					OwnedByRepo:          true,
					RepositoryDefinition: true,
				})
			}
		}
	}
}

func isGoTypeUnservedVersion(markerText string) bool {
	lower := strings.ToLower(markerText)
	return strings.Contains(lower, "+kubebuilder:unservedversion") || strings.Contains(lower, "+kubebuilder:skipversion")
}

func markGoAPICoverageIncomplete(inventory *rbacCRDInventory, repoPath, path, reason string) {
	source, err := filepath.Rel(repoPath, path)
	if err != nil || source == "." {
		source = "api"
	}
	inventory.crdCoverageIncomplete = true
	inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
		Source:                filepath.ToSlash(source),
		CRDDefinitions:        true,
		Reason:                reason,
		SuppressAbsenceChecks: true,
	})
}

func rawCommentsBeforeType(file *ast.File, declaration *ast.GenDecl, typeSpec *ast.TypeSpec) string {
	if len(declaration.Specs) != 1 {
		return ""
	}
	typePosition := typeSpec.Pos()
	var previousDeclarationEnd token.Pos
	for _, candidate := range file.Decls {
		if candidate == declaration || candidate.End() >= typePosition {
			continue
		}
		if candidate.End() > previousDeclarationEnd {
			previousDeclarationEnd = candidate.End()
		}
	}
	var text strings.Builder
	for _, group := range file.Comments {
		if group.Pos() <= previousDeclarationEnd || group.End() >= typePosition {
			continue
		}
		raw := rawCommentGroup(group)
		if strings.Contains(raw, "+kubebuilder:") {
			text.WriteString(raw)
		}
	}
	return text.String()
}

func rawCommentGroup(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	var text strings.Builder
	for _, comment := range group.List {
		text.WriteString(comment.Text)
		text.WriteByte('\n')
	}
	return text.String()
}

func apiGroupForDirectory(dir string, groups map[string]string) string {
	for current := dir; current != "." && current != "/"; current = filepath.Dir(current) {
		if group := groups[current]; group != "" {
			return group
		}
		if current == filepath.Dir(current) {
			break
		}
	}
	return ""
}

func parseGoResourceMarker(text string) (string, string) {
	var plural, scope string
	for _, line := range strings.Split(text, "\n") {
		idx := strings.Index(line, "+kubebuilder:resource:")
		if idx < 0 {
			continue
		}
		for _, field := range strings.Split(line[idx+len("+kubebuilder:resource:"):], ",") {
			key, value, found := strings.Cut(strings.TrimSpace(field), "=")
			if !found {
				continue
			}
			switch strings.TrimSpace(key) {
			case "path":
				plural = unquoteMarkerValue(value)
				if fields := strings.Fields(plural); len(fields) > 0 {
					plural = fields[0]
				}
			case "scope":
				scope = unquoteMarkerValue(value)
			}
		}
	}
	return plural, scope
}

func unquoteMarkerValue(value string) string {
	value = strings.TrimSpace(value)
	if len(value) < 2 || (value[0] != '"' && value[0] != '`') {
		return value
	}
	if unquoted, err := strconv.Unquote(value); err == nil {
		return unquoted
	}
	return value[1 : len(value)-1]
}

func goCRDSubresources(text string) []string {
	var subresources []string
	for _, subresource := range []string{"status", "scale"} {
		if strings.Contains(text, "+kubebuilder:subresource:"+subresource) {
			subresources = append(subresources, subresource)
		}
	}
	return subresources
}

func yamlCRDSubresources(spec *yaml.Node, traversal ...*yamlAuditTraversal) []string {
	if len(yamlNodeSequence(yamlNodeValue(spec, "versions", traversal...))) == 0 {
		// v1beta1 top-level subresources
		if sr := yamlNodeValue(spec, "subresources", traversal...); sr != nil {
			if keys := yamlNodeMappingKeysWithMerges(sr, traversal...); len(keys) > 0 {
				return keys
			}
		}
	}
	var subresources []string
	for _, version := range yamlNodeSequence(yamlNodeValue(spec, "versions", traversal...)) {
		if !strings.EqualFold(yamlNodeString(yamlNodeValue(version, "served", traversal...)), "true") {
			continue
		}
		definitions, complete := resolveYAMLNodeForAudit(yamlNodeValue(version, "subresources", traversal...))
		if !complete {
			markYAMLTraversalIncomplete(traversal)
			continue
		}
		if definitions == nil || definitions.Kind != yaml.MappingNode {
			continue
		}
		subresources = append(subresources, yamlNodeMappingKeysWithMerges(definitions, traversal...)...)
	}
	return subresources
}

func yamlNodeMappingKeysWithMerges(node *yaml.Node, traversal ...*yamlAuditTraversal) []string {
	// Collect candidate keys from explicit and merged sources, then resolve effective value
	// via merge-precedence lookup before filtering null. This ensures explicit keys
	// override merged keys regardless of position and inherited null cannot suppress explicit.
	candidates := make(map[string]struct{})
	active := make(map[*yaml.Node]bool)
	visited := make(map[*yaml.Node]bool)
	visits := 0
	var collect func(*yaml.Node, int) bool
	collect = func(n *yaml.Node, depth int) bool {
		if depth > maxRBACAuditYAMLMergeDepth {
			return false
		}
		resolved, complete := resolveYAMLNodeForAudit(n)
		if !complete {
			return false
		}
		if resolved == nil {
			return true
		}
		if resolved.Kind == yaml.DocumentNode {
			if len(resolved.Content) == 0 {
				return true
			}
			return collect(resolved.Content[0], depth)
		}
		if resolved.Kind != yaml.MappingNode {
			return false
		}
		if active[resolved] {
			return false
		}
		if visited[resolved] {
			return true
		}
		if visits >= maxRBACAuditYAMLMergeNodes {
			return false
		}
		visits++
		active[resolved] = true
		defer delete(active, resolved)
		for i := 0; i+1 < len(resolved.Content); i += 2 {
			key := resolved.Content[i]
			if key.Kind != yaml.ScalarNode {
				return false
			}
			if key.Value == "<<" {
				merged, complete := resolveYAMLNodeForAudit(resolved.Content[i+1])
				if !complete || merged == nil {
					return false
				}
				switch merged.Kind {
				case yaml.MappingNode:
					if !collect(merged, depth+1) {
						return false
					}
				case yaml.SequenceNode:
					for _, source := range merged.Content {
						if !collect(source, depth+1) {
							return false
						}
					}
				default:
					return false
				}
				continue
			}
			if key.Value != "" {
				candidates[key.Value] = struct{}{}
			}
		}
		visited[resolved] = true
		return true
	}
	if !collect(node, 0) {
		markYAMLTraversalIncomplete(traversal)
		return nil
	}
	var keys []string
	for candidate := range candidates {
		effective, complete := yamlNodeValueWithMerges(node, candidate, maxRBACAuditYAMLMergeNodes)
		if !complete {
			markYAMLTraversalIncomplete(traversal)
			return nil
		}
		if effective == nil {
			continue
		}
		resolvedEff, ok := resolveYAMLNodeForAudit(effective)
		if !ok {
			markYAMLTraversalIncomplete(traversal)
			return nil
		}
		if resolvedEff != nil && (resolvedEff.Tag == "!!null" || (resolvedEff.Kind == yaml.ScalarNode && strings.EqualFold(resolvedEff.Value, "null"))) {
			continue
		}
		keys = append(keys, candidate)
	}
	sort.Strings(keys)
	return keys
}

func markYAMLTraversalIncomplete(traversal []*yamlAuditTraversal) {
	if len(traversal) > 0 && traversal[0] != nil {
		traversal[0].incomplete = true
	}
}

func pluralizeKind(kind string) string {
	// Preserve original casing to inflect final word like flect does (e.g., BusinessPerson -> BusinessPeople)
	if kind == "" {
		return ""
	}
	lower := strings.ToLower(kind)
	// Uncountables preserved by flect / controller-gen v0.17.3.
	if _, ok := map[string]struct{}{
		"fish": {}, "sheep": {}, "deer": {}, "moose": {}, "bison": {}, "trout": {}, "salmon": {}, "tuna": {}, "species": {}, "series": {}, "aircraft": {}, "equipment": {}, "information": {},
	}[lower]; ok {
		return lower
	}
	// Compound uncountables: leave final word unchanged like flect (e.g., PolicySeries -> policyseries)
	for _, uncountable := range []string{"fish", "sheep", "deer", "moose", "bison", "trout", "salmon", "tuna", "species", "series", "aircraft", "equipment", "information"} {
		if strings.HasSuffix(lower, uncountable) && len(lower) > len(uncountable) {
			return lower
		}
	}
	// Irregular plurals matching github.com/gobuffalo/flect / controller-gen.
	// Keep in sync with controller-gen v0.17.3 expectations. Must run before lowercasing
	// specific checks to respect explicit resource:path overrides handled by caller.
	if irregular, ok := map[string]string{
		"person": "people",
		"man":    "men",
		"woman":  "women",
		"child":  "children",
		"tooth":  "teeth",
		"foot":   "feet",
		"mouse":  "mice",
		"goose":  "geese",
		"ox":     "oxen",
		"index":  "indices",
		"matrix": "matrices",
		"vertex": "vertices",
	}[lower]; ok {
		return irregular
	}
	// Compound irregulars: inflect final word (e.g., BusinessPerson -> businesspeople)
	for singular, plural := range map[string]string{
		"person": "people", "man": "men", "woman": "women", "child": "children", "tooth": "teeth", "foot": "feet", "mouse": "mice", "goose": "geese",
	} {
		if lower == "human" {
			return "humans"
		}
		if singular == "man" && strings.HasSuffix(lower, "human") {
			continue
		}
		if lower == "searchindex" {
			return "searchindices"
		}
		if strings.HasSuffix(lower, singular) && len(lower) > len(singular) {
			return lower[:len(lower)-len(singular)] + plural
		}
	}
	// -us -> -i plurals (flect v1.0.3) e.g., focus->foci, cactus->cacti, radius->radii
	if _, ok := map[string]string{
		"focus":   "foci",
		"cactus":  "cacti",
		"radius":  "radii",
		"nucleus": "nuclei",
	}[lower]; ok {
		return map[string]string{
			"focus":   "foci",
			"cactus":  "cacti",
			"radius":  "radii",
			"nucleus": "nuclei",
		}[lower]
	}
	return strings.ToLower(flect.Pluralize(kind))
}

func isListWrapperType(typeSpec *ast.TypeSpec) bool {
	st, ok := typeSpec.Type.(*ast.StructType)
	if !ok || st.Fields == nil {
		return false
	}
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			typeName := ""
			switch ft := field.Type.(type) {
			case *ast.Ident:
				typeName = ft.Name
			case *ast.SelectorExpr:
				if ft.Sel != nil {
					typeName = ft.Sel.Name
				}
			}
			if typeName == "ObjectMeta" {
				return false
			}
		}
	}
	for _, field := range st.Fields.List {
		for _, name := range field.Names {
			if name.Name == "Items" {
				if _, ok := field.Type.(*ast.ArrayType); ok {
					return true
				}
			}
		}
	}
	return false
}

func (inventory *rbacCRDInventory) addGroup(group string) {
	if group == "" {
		return
	}
	inventory.groups[group] = struct{}{}
	if inventory.resources[group] == nil {
		inventory.resources[group] = make(map[string]struct{})
	}
	if inventory.subresources[group] == nil {
		inventory.subresources[group] = make(map[string]map[string]struct{})
	}
}

func (inventory *rbacCRDInventory) addCRD(crd auditedCRD) {
	if crd.Group == "" || crd.Plural == "" {
		return
	}
	inventory.addGroup(crd.Group)
	if crd.OwnedByRepo {
		inventory.ownedGroups[crd.Group] = struct{}{}
	}
	inventory.resources[crd.Group][crd.Plural] = struct{}{}
	key := crd.Group + "/" + crd.Plural
	previous, exists := inventory.crds[key]
	if !exists {
		inventory.crds[key] = crd
		inventory.setCRDSubresources(crd)
		return
	}
	ownedByRepo := previous.OwnedByRepo || crd.OwnedByRepo
	if previous.RepositoryDefinition != crd.RepositoryDefinition {
		if crd.RepositoryDefinition {
			crd.OwnedByRepo = ownedByRepo
			crd.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
			inventory.crds[key] = crd
			inventory.setCRDSubresources(crd)
		} else {
			previous.OwnedByRepo = ownedByRepo
			previous.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
			inventory.crds[key] = previous
			inventory.setCRDSubresources(previous)
		}
		return
	}
	switch {
	case previous.Rank > crd.Rank:
		if previous.Scope == "" {
			previous.Scope = crd.Scope
		}
		previous.OwnedByRepo = ownedByRepo
		previous.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
		inventory.crds[key] = previous
		inventory.setCRDSubresources(previous)
	case previous.Rank == crd.Rank:
		merged := mergeUniqueStrings(previous.Subresources, crd.Subresources)
		if previous.Source <= crd.Source {
			previous.Subresources = merged
			previous.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
			if previous.Scope == "" {
				previous.Scope = crd.Scope
			}
			previous.OwnedByRepo = ownedByRepo
			inventory.crds[key] = previous
			inventory.setCRDSubresources(previous)
		} else {
			crd.Subresources = merged
			crd.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
			if crd.Scope == "" {
				crd.Scope = previous.Scope
			}
			crd.OwnedByRepo = ownedByRepo
			inventory.crds[key] = crd
			inventory.setCRDSubresources(crd)
		}
	default:
		crd.OwnedByRepo = ownedByRepo
		crd.SubresourcesKnown = previous.SubresourcesKnown || crd.SubresourcesKnown
		if crd.Scope == "" {
			crd.Scope = previous.Scope
		}
		inventory.crds[key] = crd
		inventory.setCRDSubresources(crd)
	}
}

func (inventory *rbacCRDInventory) setCRDSubresources(crd auditedCRD) {
	inventory.subresources[crd.Group][crd.Plural] = make(map[string]struct{})
	for _, subresource := range crd.Subresources {
		inventory.addSubresource(crd.Group, crd.Plural, subresource)
	}
}

func mergeUniqueStrings(first, second []string) []string {
	set := make(map[string]struct{}, len(first)+len(second))
	for _, value := range first {
		set[value] = struct{}{}
	}
	for _, value := range second {
		set[value] = struct{}{}
	}
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

func (inventory *rbacCRDInventory) hasGroup(group string) bool {
	_, ok := inventory.groups[group]
	return ok
}

func (inventory *rbacCRDInventory) hasResource(group, resource string) bool {
	_, ok := inventory.resources[group][resource]
	return ok
}

func (inventory *rbacCRDInventory) addSubresource(group, resource, subresource string) {
	if inventory.subresources[group] == nil {
		inventory.subresources[group] = make(map[string]map[string]struct{})
	}
	if inventory.subresources[group][resource] == nil {
		inventory.subresources[group][resource] = make(map[string]struct{})
	}
	inventory.subresources[group][resource][subresource] = struct{}{}
}

func (inventory *rbacCRDInventory) hasSubresource(group, resource, subresource string) bool {
	key := group + "/" + resource
	if crd, ok := inventory.crds[key]; ok && !crd.SubresourcesKnown && crd.Rank == 1 {
		return true
	}
	_, ok := inventory.subresources[group][resource][subresource]
	return ok
}

func (inventory *rbacCRDInventory) apiResources(artifacts []auditedRBACArtifact, annotations []SecurityAnnotation) []RBACAPIResource {
	selected := make(map[string]bool)
	referencedGroups := make(map[string]bool)
	addKnownRBACResources := func(group, resource string) {
		base := strings.SplitN(resource, "/", 2)[0]
		if base == "*" {
			for knownResource := range inventory.resources[group] {
				if rbacResourceMatchesKnownResource(inventory, group, resource, knownResource) {
					selected[group+"/"+knownResource] = true
				}
			}
			return
		}
		if inventory.hasResource(group, base) {
			selected[group+"/"+base] = true
		}
	}
	addResource := func(group, resource string) {
		if group == "" || resource == "" ||
			isDynamicRBACTemplateValue(group) || isDynamicRBACTemplateValue(resource) {
			return
		}
		if group == "*" {
			for knownGroup := range inventory.groups {
				addKnownRBACResources(knownGroup, resource)
			}
			return
		}
		referencedGroups[group] = true
		base := strings.SplitN(resource, "/", 2)[0]
		if base == "*" {
			addKnownRBACResources(group, resource)
			return
		}
		if inventory.hasResource(group, base) {
			selected[group+"/"+base] = true
			return
		}
		if !inventory.isOwnDomainGroup(group) {
			return
		}
		if suggestion := inventory.closestGroup(group, []string{base}); suggestion != "" &&
			inventory.hasResource(suggestion, base) {
			selected[suggestion+"/"+base] = true
		}
	}
	for _, artifact := range artifacts {
		for _, rule := range artifact.Rules {
			for _, group := range rule.APIGroups {
				if group == "*" {
					for _, resource := range rule.Resources {
						addResource(group, resource)
					}
					continue
				}
				referencedGroups[group] = true
				for _, resource := range rule.Resources {
					addResource(group, resource)
				}
			}
		}
	}
	for _, annotation := range annotations {
		for _, group := range annotation.APIGroups {
			referencedGroups[group] = true
			for _, resource := range strings.Split(annotation.Resource, ",") {
				addResource(group, strings.TrimSpace(resource))
			}
		}
	}

	keys := make([]string, 0, len(selected))
	for key := range selected {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	resources := make([]RBACAPIResource, 0, len(keys)+len(referencedGroups))
	groupsWithResources := make(map[string]bool)
	for _, key := range keys {
		crd := inventory.crds[key]
		subresources := make([]string, 0, len(inventory.subresources[crd.Group][crd.Plural]))
		for subresource := range inventory.subresources[crd.Group][crd.Plural] {
			subresources = append(subresources, subresource)
		}
		sort.Strings(subresources)
		resources = append(resources, RBACAPIResource{
			Group:        crd.Group,
			Plural:       crd.Plural,
			Kind:         crd.Kind,
			Scope:        crd.Scope,
			Subresources: subresources,
			Source:       crd.Source,
			Line:         crd.Line,
			OwnedByRepo:  crd.OwnedByRepo,
		})
		groupsWithResources[crd.Group] = true
	}
	var groups []string
	for group := range referencedGroups {
		if group != "" && group != "*" && !groupsWithResources[group] && inventory.hasGroup(group) {
			groups = append(groups, group)
		}
	}
	sort.Strings(groups)
	for _, group := range groups {
		_, owned := inventory.ownedGroups[group]
		resources = append(resources, RBACAPIResource{Group: group, OwnedByRepo: owned})
	}
	return resources
}

func (inventory *rbacCRDInventory) isOwnDomainGroup(group string) bool {
	if group == "" || group == "*" {
		return false
	}
	if _, owned := inventory.ownedGroups[group]; owned {
		return true
	}
	if isPlatformAPIGroup(group) {
		return false
	}
	_, ok := inventory.ownDomains[apiGroupRegistrableDomain(group)]
	return ok
}

func isPlatformAPIGroup(group string) bool {
	if group == "" || group == "*" || group == "apps" || group == "batch" || group == "core" ||
		group == "monitoring.coreos.com" || group == "opendatahub.io" ||
		group == "dashboard.opendatahub.io" || group == "nim.opendatahub.io" {
		return true
	}
	for _, suffix := range []string{".k8s.io", ".x-k8s.io", ".openshift.io", ".kubeflow.org", ".kserve.io"} {
		if strings.HasSuffix(group, suffix) {
			return true
		}
	}
	return group == "k8s.io" || group == "openshift.io" || group == "kubeflow.org" || group == "kserve.io"
}

func apiGroupRegistrableDomain(group string) string {
	domain, err := publicsuffix.EffectiveTLDPlusOne(group)
	if err != nil {
		return group
	}
	return domain
}

func evalDeadRBACAPIGroups(repoPath string, inventory *rbacCRDInventory, artifacts []auditedRBACArtifact) []SecurityAnnotation {
	var annotations []SecurityAnnotation
	for _, artifact := range artifacts {
		for _, rule := range artifact.Rules {
			dynamicRule := containsDynamicRBACTemplateValue(rule.Resources)
			for _, group := range rule.APIGroups {
				dynamicRule = dynamicRule || isDynamicRBACTemplateValue(group)
			}
			if dynamicRule {
				annotations = append(annotations, unresolvedRBACTemplateAnnotation(artifact, rule.Line))
			}
			for groupIndex, group := range rule.APIGroups {
				if isDynamicRBACTemplateValue(group) {
					continue
				}
				if !inventory.isOwnDomainGroup(group) {
					continue
				}
				line := rule.Line
				if groupIndex < len(rule.APIGroupsLine) && rule.APIGroupsLine[groupIndex] > 0 {
					line = rule.APIGroupsLine[groupIndex]
				}
				missingResources := missingRBACResources(inventory, group, rule.Resources)
				if inventory.crdCoverageIncomplete && (!inventory.hasGroup(group) || len(missingResources) > 0) {
					continue
				}
				if inventory.hasGroup(group) && len(missingResources) == 0 {
					continue
				}
				suggestionResources := rule.Resources
				if inventory.hasGroup(group) {
					suggestionResources = missingResources
				}
				suggestion := inventory.closestGroup(group, suggestionResources)
				if (inventory.hasGroup(group) && suggestion == group) ||
					(len(suggestionResources) > 0 && !inventory.groupHasRBACResource(suggestion, suggestionResources)) {
					suggestion = ""
				}
				title := "RBAC rule references an API group that this repository does not define."
				detail := "The API group is in this repository's API domain but is absent from its CRD and API-type definitions. CWE-269."
				if inventory.hasGroup(group) {
					title = "RBAC rule references a resource that this repository does not define for the API group."
					detail = "The declared API group exists, but the listed resource is not a known CRD plural for that group. CWE-269."
				}
				description := title + " " + detail + " "
				description += "Rule location: " + artifact.Source + ":" + strconv.Itoa(line) + ". "
				description += "Declared apiGroup: " + group + "; resources: " + formatAuditList(rule.Resources) + ". "
				if suggestion != "" {
					description += "Closest valid API group: " + suggestion + ". "
				}
				description += "Customer delivery: " + artifactDeliveryDescription(artifact) + "."
				if len(missingResources) > 0 {
					description += " Unknown resource(s): " + formatAuditList(missingResources) + "."
				}
				severity := "medium"
				if artifact.RuntimeTemplate {
					severity = "high"
				}
				annotations = append(annotations, SecurityAnnotation{
					Type:        securityAnnotationRBACDeadAPIGroup,
					Severity:    severity,
					Resource:    strings.Join(rule.Resources, ", "),
					APIGroups:   []string{group},
					Source:      artifact.Source,
					Line:        line,
					Description: description,
				})
			}
		}
	}
	return annotations
}

func missingRBACResources(inventory *rbacCRDInventory, group string, resources []string) []string {
	var missing []string
	for _, resource := range resources {
		if resource == "" || resource == "*" || isDynamicRBACTemplateValue(resource) ||
			hasRBACResource(inventory, group, resource) {
			continue
		}
		missing = append(missing, resource)
	}
	return missing
}

func (inventory *rbacCRDInventory) groupHasRBACResource(group string, resources []string) bool {
	for _, resource := range resources {
		if hasRBACResource(inventory, group, resource) {
			return true
		}
	}
	return false
}

func isDynamicRBACTemplateValue(value string) bool {
	return strings.Contains(value, "__template_value__")
}

func containsDynamicRBACTemplateValue(values []string) bool {
	for _, value := range values {
		if isDynamicRBACTemplateValue(value) {
			return true
		}
	}
	return false
}

func unresolvedRBACTemplateAnnotation(artifact auditedRBACArtifact, line int) SecurityAnnotation {
	return SecurityAnnotation{
		Type:        securityAnnotationRBACCRDAuditIncomplete,
		Severity:    "low",
		Source:      artifact.Source,
		Line:        line,
		Description: "RBAC rule contains a Go template expression in apiGroups or resources; repository cross-reference could not validate the rendered value.",
	}
}

func hasRBACResource(inventory *rbacCRDInventory, group, resource string) bool {
	parts := strings.SplitN(resource, "/", 2)
	if parts[0] == "*" && len(parts) == 1 {
		return true
	}
	for knownResource := range inventory.resources[group] {
		if rbacResourceMatchesKnownResource(inventory, group, resource, knownResource) {
			return true
		}
	}
	return false
}

func rbacResourceMatchesKnownResource(inventory *rbacCRDInventory, group, resource, knownResource string) bool {
	parts := strings.SplitN(resource, "/", 2)
	if parts[0] == "*" {
		return len(parts) == 1 || (len(parts) == 2 && (parts[1] == "finalizers" || inventory.hasSubresource(group, knownResource, parts[1])))
	}
	if parts[0] != knownResource {
		return false
	}
	if len(parts) == 1 {
		return true
	}
	return parts[1] == "finalizers" || inventory.hasSubresource(group, knownResource, parts[1])
}

func evalStaleCRDPatchReferences(inventory *rbacCRDInventory, refs []staleCRDPatchReference) []SecurityAnnotation {
	if inventory.crdCoverageIncomplete {
		return nil
	}
	var annotations []SecurityAnnotation
	for _, ref := range refs {
		plural, group := splitCRDName(ref.Name)
		if !inventory.isOwnDomainGroup(group) {
			continue
		}
		if inventory.hasRepositoryCRDDefinition(group, plural) {
			continue
		}
		suggestion := inventory.closestGroup(group, []string{plural})
		if suggestion == group || !inventory.hasRepositoryCRDDefinition(suggestion, plural) {
			suggestion = ""
		}
		description := "CustomResourceDefinition patch references a CRD this repository does not define. "
		description += "Patch location: " + ref.Source + ":" + strconv.Itoa(ref.Line) + ". "
		description += "Declared CRD name: " + ref.Name + ". "
		if suggestion != "" {
			description += "Closest valid API group: " + suggestion + ". "
			if inventory.hasResource(suggestion, plural) {
				description += "Suggested CRD name: " + plural + "." + suggestion + ". "
			}
		}
		description += "Customer delivery: static Kustomize configuration."
		annotations = append(annotations, SecurityAnnotation{
			Type:        securityAnnotationCRDStalePatchReference,
			Severity:    "medium",
			Resource:    plural,
			APIGroups:   []string{group},
			Source:      ref.Source,
			Line:        ref.Line,
			Description: description,
		})
	}
	return annotations
}

func (inventory *rbacCRDInventory) hasRepositoryCRDDefinition(group, plural string) bool {
	crd, ok := inventory.crds[group+"/"+plural]
	return ok && crd.RepositoryDefinition
}

func evalIncompleteRBACCRDAudit(inventory *rbacCRDInventory) []SecurityAnnotation {
	sort.Slice(inventory.incompleteFiles, func(i, j int) bool {
		return inventory.incompleteFiles[i].Source < inventory.incompleteFiles[j].Source
	})
	var annotations []SecurityAnnotation
	for _, incomplete := range inventory.incompleteFiles {
		var areas []string
		if incomplete.CRDDefinitions {
			areas = append(areas, "CRD definition inventory")
		}
		if incomplete.RBACArtifacts {
			areas = append(areas, "RBAC artifact inventory")
		}
		description := "RBAC-to-CRD audit coverage is incomplete because " + incomplete.Reason + "."
		if incomplete.SuppressAbsenceChecks {
			if incomplete.CRDDefinitions {
				description += " Absence-based findings were suppressed for: " + strings.Join(areas, ", ") + "."
			} else {
				description += " Roles from the affected file were possibly not audited."
			}
		} else {
			description += " Roles from the affected install roots were not counted as shipped."
		}
		annotations = append(annotations, SecurityAnnotation{
			Type:        securityAnnotationRBACCRDAuditIncomplete,
			Severity:    "low",
			Source:      incomplete.Source,
			Description: description,
		})
	}
	return annotations
}

func isEndUserFacingRole(name string, metadata *yaml.Node, traversal ...*yamlAuditTraversal) bool {
	if hasEndUserRoleName(name) {
		return true
	}
	for _, field := range []string{"labels", "annotations"} {
		values := yamlNodeValue(metadata, field, traversal...)
		if values == nil || values.Kind != yaml.MappingNode {
			continue
		}
		for i := 0; i+1 < len(values.Content); i += 2 {
			key := strings.ToLower(values.Content[i].Value)
			value := strings.ToLower(values.Content[i+1].Value)
			if (strings.Contains(key, "aggregate-to-") && value == "true") ||
				strings.Contains(key, "end-user") || strings.Contains(key, "tenant") ||
				hasEndUserRoleName(value) {
				return true
			}
		}
	}
	return false
}

func hasEndUserRoleName(name string) bool {
	tokens := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, token := range tokens {
		switch token {
		case "admin", "administrator", "user", "viewer", "view", "editor", "edit", "tenant", "developer", "enduser":
			return true
		}
	}
	return false
}

func artifactDeliveryDescription(artifact auditedRBACArtifact) string {
	if artifact.RuntimeTemplate {
		return "go:embed runtime template compiled into the operator image and referenced by Go code"
	}
	if artifact.RuntimeCandidate {
		return "internal resources YAML candidate; go:embed/runtime use was not verified"
	}
	if artifact.CSV {
		return "CSV-embedded OLM permissions shipped with the operator bundle"
	}
	if artifact.GoMarker {
		return "Go kubebuilder RBAC marker; generated-manifest inclusion not established"
	}
	if strings.HasPrefix(filepath.ToSlash(artifact.Source), "examples/") {
		return "example manifest, not ordinarily shipped to customers"
	}
	source := filepath.ToSlash(artifact.Source)
	if strings.HasPrefix(source, "bundle/") || strings.HasPrefix(source, "odh-bundle/") ||
		strings.HasPrefix(source, "rhoai-bundle/") {
		return "static bundle manifest shipped through OLM"
	}
	return "static configuration/RBAC manifest; customer install inclusion was not established"
}

func isRuntimeRBACPath(source string) bool {
	source = filepath.ToSlash(source)
	return strings.HasPrefix(source, "internal/") && strings.Contains(source, "/resources/")
}

func isCRDPatchPath(source string) bool {
	source = "/" + filepath.ToSlash(source) + "/"
	return strings.Contains(source, "/crd/patches/")
}

func isPrefetchedManifestPath(source string) bool {
	source = filepath.ToSlash(source)
	return strings.HasPrefix(source, "opt/") || strings.HasPrefix(source, "prefetched-manifests/") ||
		strings.Contains("/"+source+"/", "/crd/external/")
}

func splitCRDName(name string) (string, string) {
	index := strings.IndexByte(name, '.')
	if index <= 0 || index == len(name)-1 {
		return "", ""
	}
	return name[:index], name[index+1:]
}

func (inventory *rbacCRDInventory) closestGroup(group string, resources []string) string {
	type candidate struct {
		group      string
		resource   int
		distance   int
		prefix     int
		suffix     int
		sameDomain bool
	}
	var candidates []candidate
	for definedGroup := range inventory.groups {
		if isPlatformAPIGroup(definedGroup) {
			continue
		}
		matches := 0
		for _, resource := range resources {
			if hasRBACResource(inventory, definedGroup, resource) {
				matches++
			}
		}
		candidates = append(candidates, candidate{
			group:      definedGroup,
			resource:   matches,
			distance:   editDistance(group, definedGroup),
			prefix:     commonGroupLabels(group, definedGroup, true),
			suffix:     commonGroupLabels(group, definedGroup, false),
			sameDomain: apiGroupRegistrableDomain(group) == apiGroupRegistrableDomain(definedGroup),
		})
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.resource != b.resource {
			return a.resource > b.resource
		}
		if a.sameDomain != b.sameDomain {
			return a.sameDomain
		}
		if a.prefix != b.prefix {
			return a.prefix > b.prefix
		}
		if a.distance != b.distance {
			return a.distance < b.distance
		}
		if a.suffix != b.suffix {
			return a.suffix > b.suffix
		}
		return a.group < b.group
	})
	return candidates[0].group
}

func commonGroupLabels(a, b string, prefix bool) int {
	left := strings.Split(a, ".")
	right := strings.Split(b, ".")
	count := 0
	for i := 0; i < len(left) && i < len(right); i++ {
		leftIndex, rightIndex := i, i
		if !prefix {
			leftIndex = len(left) - 1 - i
			rightIndex = len(right) - 1 - i
		}
		if left[leftIndex] != right[rightIndex] {
			break
		}
		count++
	}
	return count
}

func editDistance(a, b string) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, left := range a {
		current := make([]int, len(b)+1)
		current[0] = i + 1
		for j, right := range b {
			cost := 0
			if left != right {
				cost = 1
			}
			current[j+1] = minInt(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(b)]
}

func minInt(values ...int) int {
	minimum := values[0]
	for _, value := range values[1:] {
		if value < minimum {
			minimum = value
		}
	}
	return minimum
}

func yamlNodePathForAudit(node *yaml.Node, traversal *yamlAuditTraversal, path ...string) *yaml.Node {
	for _, key := range path {
		node = yamlNodeValue(node, key, traversal)
		if node == nil {
			return nil
		}
	}
	return node
}

func yamlNodeValue(node *yaml.Node, key string, traversal ...*yamlAuditTraversal) *yaml.Node {
	value, complete := yamlNodeValueWithMerges(node, key, maxRBACAuditYAMLMergeNodes)
	if !complete {
		markYAMLTraversalIncomplete(traversal)
	}
	return value
}

func yamlNodeValueWithMerges(node *yaml.Node, key string, maxWork int) (*yaml.Node, bool) {
	lookup := &yamlMergeLookup{
		active:  make(map[*yaml.Node]bool),
		memo:    make(map[yamlMergeLookupKey]yamlMergeLookupResult),
		maxWork: maxWork,
	}
	return yamlNodeValueWithMergeLookup(node, key, lookup, 0)
}

func yamlNodeValueWithMergeLookup(node *yaml.Node, key string, lookup *yamlMergeLookup, depth int) (*yaml.Node, bool) {
	if node == nil {
		return nil, true
	}
	if depth > maxRBACAuditYAMLMergeDepth {
		return nil, false
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	var complete bool
	node, complete = resolveYAMLNodeForAudit(node)
	if !complete {
		return nil, false
	}
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, true
	}
	if lookup.active[node] {
		return nil, false
	}
	lookupKey := yamlMergeLookupKey{node: node, key: key}
	if result, ok := lookup.memo[lookupKey]; ok {
		return result.node, result.complete
	}
	if lookup.visits >= lookup.maxWork {
		return nil, false
	}
	lookup.visits++
	lookup.active[node] = true
	defer delete(lookup.active, node)
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			result := yamlMergeLookupResult{node: node.Content[i+1], complete: true}
			lookup.memo[lookupKey] = result
			return result.node, result.complete
		}
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value != "<<" {
			continue
		}
		merged := resolveYAMLNode(node.Content[i+1])
		var sources []*yaml.Node
		if merged != nil && merged.Kind == yaml.SequenceNode {
			sources = merged.Content
		} else if merged != nil {
			sources = []*yaml.Node{merged}
		}
		for _, source := range sources {
			inherited, complete := yamlNodeValueWithMergeLookup(source, key, lookup, depth+1)
			if !complete {
				return nil, false
			}
			if inherited != nil {
				result := yamlMergeLookupResult{
					node:     &yaml.Node{Kind: yaml.AliasNode, Alias: inherited, Line: node.Content[i].Line},
					complete: true,
				}
				lookup.memo[lookupKey] = result
				return result.node, result.complete
			}
		}
	}
	result := yamlMergeLookupResult{complete: true}
	lookup.memo[lookupKey] = result
	return nil, result.complete
}

func yamlNodeSequence(node *yaml.Node) []*yaml.Node {
	node = resolveYAMLNode(node)
	if node == nil || node.Kind != yaml.SequenceNode {
		return nil
	}
	return node.Content
}

func yamlNodeString(node *yaml.Node) string {
	node = resolveYAMLNode(node)
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}

func yamlNodeStrings(node *yaml.Node) []string {
	var values []string
	for _, item := range yamlNodeSequence(node) {
		if value := yamlNodeString(item); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func yamlNodeStringsWithLines(node *yaml.Node) ([]string, []int) {
	var values []string
	var lines []int
	for _, item := range yamlNodeSequence(node) {
		value := yamlNodeString(item)
		if value == "" {
			continue
		}
		values = append(values, value)
		lines = append(lines, yamlNodeLineFromAlias(node, item))
	}
	return values, lines
}

func yamlNodeLineFromAlias(parent, child *yaml.Node) int {
	if parent != nil && parent.Kind == yaml.AliasNode && parent.Line > 0 {
		return parent.Line
	}
	return yamlNodeLine(child)
}

func resolveYAMLNode(node *yaml.Node) *yaml.Node {
	seen := make(map[*yaml.Node]struct{})
	for node != nil && node.Kind == yaml.AliasNode {
		if _, exists := seen[node]; exists {
			return nil
		}
		seen[node] = struct{}{}
		node = node.Alias
	}
	return node
}

func resolveYAMLNodeForAudit(node *yaml.Node) (*yaml.Node, bool) {
	seen := make(map[*yaml.Node]struct{})
	for node != nil && node.Kind == yaml.AliasNode {
		if _, exists := seen[node]; exists {
			return nil, false
		}
		seen[node] = struct{}{}
		if node.Alias == nil {
			return nil, false
		}
		node = node.Alias
	}
	return node, true
}

func yamlNodeLine(node *yaml.Node, fallback ...int) int {
	if node != nil && node.Line > 0 {
		return node.Line
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

func formatAuditList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	return "[" + strings.Join(values, ", ") + "]"
}
