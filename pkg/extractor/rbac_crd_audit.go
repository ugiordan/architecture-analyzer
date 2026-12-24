package extractor

import (
	"bytes"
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
	PluralInferred       bool
}

type rbacCRDInventory struct {
	groups                      map[string]struct{}
	resources                   map[string]map[string]struct{}
	subresources                map[string]map[string]map[string]struct{}
	crds                        map[string]auditedCRD
	ownDomains                  map[string]struct{}
	ownedGroups                 map[string]struct{}
	inferredPluralKinds         map[string]map[string]map[string]bool
	kustomizePatchFiles         map[string]bool
	kustomizeResourceFiles      map[string]bool
	kustomizeExplicitPatchFiles map[string]bool
	kustomizeBodyPatchFiles     map[string]bool
	crdCoverageIncomplete       bool
	rbacCoverageIncomplete      bool
	incompleteFiles             []incompleteAuditFile
}

type incompleteAuditFile struct {
	Source                string
	CRDDefinitions        bool
	RBACArtifacts         bool
	Reason                string
	SuppressAbsenceChecks bool
}

type auditedRBACRule struct {
	APIGroups        []string
	APIGroupsLine    []int
	DynamicAPIGroups []bool
	Resources        []string
	DynamicResources []bool
	Verbs            []string
	DynamicVerbs     []bool
	ResourceNames    []string
	TemplateBranch   bool
	Line             int
}

type auditedRBACArtifact struct {
	Name                string
	Kind                string
	Source              string
	Line                int
	Rules               []auditedRBACRule
	CSV                 bool
	RuntimeCandidate    bool
	RuntimeTemplate     bool
	EndUserFacing       bool
	ConditionalTemplate bool
	GoMarker            bool
}

type staleCRDPatchReference struct {
	Name     string
	Source   string
	Line     int
	Selector bool
}

type kustomizeCRDReferences struct {
	patchFiles             map[string]bool
	resourceFiles          map[string]bool
	directoryResourceFiles map[string]bool
	explicitPatchFiles     map[string]bool
	bodyPatchFiles         map[string]bool
	patchReferences        []staleCRDPatchReference
	incompleteFiles        []incompleteAuditFile
}

type kustomizePatchEntry struct {
	path   string
	target *yaml.Node
	inline *yaml.Node
	line   int
}

type yamlAuditTraversal struct {
	active               map[*yaml.Node]bool
	templateMarkers      map[string]struct{}
	templateBranchRanges []yamlLineRange
	documentLineRange    yamlLineRange
	nodes                int
	incomplete           bool
}

type yamlLineRange struct {
	start int
	end   int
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
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		inventory := &rbacCRDInventory{incompleteFiles: []incompleteAuditFile{{
			Source:                filepath.ToSlash(repoPath),
			CRDDefinitions:        true,
			RBACArtifacts:         true,
			Reason:                "the repository root could not be resolved: " + err.Error(),
			SuppressAbsenceChecks: true,
		}}}
		return evalIncompleteRBACCRDAudit(inventory), nil
	}
	repoPath = root
	inventory, artifacts, patchRefs := collectRBACCRDAuditData(repoPath)
	var annotations []SecurityAnnotation
	annotations = append(annotations, evalDeadRBACAPIGroups(repoPath, inventory, artifacts)...)
	annotations = append(annotations, evalStaleCRDPatchReferences(inventory, patchRefs)...)
	annotations = append(annotations, evalMissingEndUserRoles(root, inventory, artifacts)...)
	annotations = append(annotations, evalIncompleteRBACCRDAudit(inventory)...)
	return annotations, inventory.apiResources(artifacts, annotations)
}

func collectRBACCRDAuditData(repoPath string) (*rbacCRDInventory, []auditedRBACArtifact, []staleCRDPatchReference) {
<<<<<<< HEAD
	if absolute, err := filepath.Abs(repoPath); err == nil {
		repoPath = absolute
		if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
			repoPath = resolved
		}
	}
=======
	cachedEmbedMu.Lock()
	cachedEmbedData = make(map[string][]cachedEmbedEntry)
	cachedEmbedMu.Unlock()
>>>>>>> feat/rbac-crd-audit-hardening
	inventory := &rbacCRDInventory{
		groups:                      make(map[string]struct{}),
		resources:                   make(map[string]map[string]struct{}),
		subresources:                make(map[string]map[string]map[string]struct{}),
		crds:                        make(map[string]auditedCRD),
		ownDomains:                  make(map[string]struct{}),
		ownedGroups:                 make(map[string]struct{}),
		inferredPluralKinds:         make(map[string]map[string]map[string]bool),
		kustomizePatchFiles:         make(map[string]bool),
		kustomizeResourceFiles:      make(map[string]bool),
		kustomizeExplicitPatchFiles: make(map[string]bool),
		kustomizeBodyPatchFiles:     make(map[string]bool),
	}
	var artifacts []auditedRBACArtifact
	var patchRefs []staleCRDPatchReference

	files, walkFailures := findRBACAuditYAMLFiles(repoPath)
	for _, incomplete := range walkFailures {
		inventory.crdCoverageIncomplete = true
		inventory.rbacCoverageIncomplete = true
		inventory.incompleteFiles = append(inventory.incompleteFiles, incomplete)
	}
	kustomizeReferences := collectKustomizeCRDFileReferences(repoPath, files)
	inventory.kustomizePatchFiles = kustomizeReferences.patchFiles
	inventory.kustomizeResourceFiles = kustomizeReferences.resourceFiles
	inventory.kustomizeExplicitPatchFiles = kustomizeReferences.explicitPatchFiles
	inventory.kustomizeBodyPatchFiles = kustomizeReferences.bodyPatchFiles
	patchRefs = append(patchRefs, kustomizeReferences.patchReferences...)
	for _, incomplete := range kustomizeReferences.incompleteFiles {
		inventory.crdCoverageIncomplete = true
		inventory.incompleteFiles = append(inventory.incompleteFiles, incomplete)
	}
	for _, path := range files {
		rel := filepath.ToSlash(relativePath(repoPath, path))
		docs, content, complete, templateMarkers, templateBranchRanges := parseRBACAuditYAML(path)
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
		traversal := &yamlAuditTraversal{
			active:               make(map[*yaml.Node]bool),
			templateMarkers:      templateMarkers,
			templateBranchRanges: templateBranchRanges,
		}
		for _, doc := range docs {
			traversal.documentLineRange = yamlNodeLineRange(doc)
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
			inventory.ownDomains[apiGroupDomainSuffix(group)] = struct{}{}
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
	crdDefinitions := isKustomizationAuditFile(source) ||
		strings.Contains("/"+source, "/crd/") || strings.Contains("/"+source, "/crds/") ||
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
	Source      string
	Variable    string
	SingleValue bool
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
	}
	for _, path := range goFiles {
		readPathForEmbed := path
		if !filepath.IsAbs(readPathForEmbed) {
			if joined, ok := safeRepoJoin(root, readPathForEmbed); ok {
				readPathForEmbed = joined
			}
		}
		content, ok := contents[readPathForEmbed]
		if !ok {
			continue
		}
		packageDir := filepath.Dir(readPathForEmbed)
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
			singleValue := goEmbedVariableIsStringOrBytes(
				path, filesByPackage[packageDir], contents, variable)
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
								Source:      readPathForEmbed,
								Variable:    variable,
								SingleValue: singleValue,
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
			constants := embeddedResourceConstants(filesByPackage[packageDir], contents, relativeResource)
			for _, source := range filesByPackage[packageDir] {
				for _, constant := range constants {
					if goFileUsesEmbeddedResource(
						source, contents[source], reference.Variable, constant, relativeResource, reference.SingleValue) {
						used[resourcePath] = true
						break
					}
				}
				if used[resourcePath] {
					break
				}
				if goFileUsesEmbeddedResource(
					source, contents[source], reference.Variable, "", relativeResource, reference.SingleValue) {
					used[resourcePath] = true
					break
				}
			}
		}
	}
	return used
}

func goEmbedVariableIsStringOrBytes(
	path string, packagePaths []string, contents map[string]string, variable string,
) bool {
	sourceFile, err := parser.ParseFile(token.NewFileSet(), path, contents[path], 0)
	if err != nil {
		return false
	}
	var packageFiles []*ast.File
	var variableType ast.Expr
	for _, packagePath := range packagePaths {
		content, ok := contents[packagePath]
		if !ok {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), packagePath, content, 0)
		if err != nil || file.Name.Name != sourceFile.Name.Name {
			continue
		}
		packageFiles = append(packageFiles, file)
		for _, declaration := range file.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok || general.Tok != token.VAR {
				continue
			}
			for _, specification := range general.Specs {
				value, ok := specification.(*ast.ValueSpec)
				if !ok || value.Type == nil {
					continue
				}
				for _, name := range value.Names {
					if name.Name == variable {
						variableType = value.Type
						break
					}
				}
				if variableType != nil {
					break
				}
			}
			if variableType != nil {
				break
			}
		}
	}
	if variableType == nil {
		return false
	}
	typeExpressions := goPackageTypeExpressions(packageFiles)
	resolved := resolveGoTypeExpression(variableType, typeExpressions, make(map[string]bool))
	switch value := resolved.(type) {
	case *ast.Ident:
		return value.Name == "string"
	case *ast.ArrayType:
		if value.Len != nil {
			return false
		}
		element, ok := resolveGoTypeExpression(
			value.Elt, typeExpressions, make(map[string]bool),
		).(*ast.Ident)
		return ok && (element.Name == "byte" || element.Name == "uint8")
	default:
		return false
	}
}

func goEmbedVariableName(lines []string, directiveLine int) string {
	inGroup := false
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
		includeHidden := strings.HasPrefix(field, "all:")
		field = strings.TrimPrefix(field, "all:")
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
	constants := embeddedResourceConstantsInSource(source, resourcePath)
	if len(constants) == 0 {
		return ""
	}
	return constants[0]
}

func embeddedResourceConstantsInSource(source, resourcePath string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), "", source, 0)
	if err != nil {
		return nil
	}
	var constants []string
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.CONST {
			continue
		}
		for _, specification := range general.Specs {
			value, ok := specification.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for index, name := range value.Names {
				if index >= len(value.Values) {
					continue
				}
				literal, ok := value.Values[index].(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}
				constantValue, err := strconv.Unquote(literal.Value)
				if err == nil && constantValue == resourcePath {
					constants = append(constants, name.Name)
				}
			}
		}
	}
	return constants
}

func embeddedResourceConstants(paths []string, contents map[string]string, resourcePath string) []string {
	seen := make(map[string]bool)
	var constants []string
	for _, path := range paths {
		for _, constant := range embeddedResourceConstantsInSource(contents[path], resourcePath) {
			if seen[constant] {
				continue
			}
			seen[constant] = true
			constants = append(constants, constant)
		}
	}
	sort.Strings(constants)
	return constants
}

func goFileUsesEmbeddedResource(path, source, embedVariable, resourceConstant, resourcePath string, singleValue bool) bool {
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return false
	}
	found := false
	for _, declaration := range file.Decls {
		diagnosticDepth := 0
		var diagnosticCalls []bool
		ast.Inspect(declaration, func(node ast.Node) bool {
			if node == nil {
				if len(diagnosticCalls) > 0 {
					if diagnosticCalls[len(diagnosticCalls)-1] {
						diagnosticDepth--
					}
					diagnosticCalls = diagnosticCalls[:len(diagnosticCalls)-1]
				}
				return true
			}
			call, isCall := node.(*ast.CallExpr)
			diagnosticCall := isCall && isRBACTemplateDiagnosticCall(goCallName(call))
			diagnosticCalls = append(diagnosticCalls, diagnosticCall)
			if diagnosticCall {
				diagnosticDepth++
			}
			if found {
				return false
			}
			if diagnosticDepth > 0 &&
				(!isCall || diagnosticCall || isRBACTemplateDiagnosticValueConversion(call)) {
				return true
			}
<<<<<<< HEAD
			switch expression := node.(type) {
			case *ast.CallExpr:
				found = goCallReadsEmbeddedFS(file, expression, embedVariable, resourceConstant, resourcePath) ||
					(singleValue && goCallConsumesEmbeddedValue(file, expression, embedVariable))
			case *ast.CompositeLit:
				found = goCompositeRegistersEmbeddedTemplate(file, expression, embedVariable, resourceConstant, resourcePath)
=======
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
>>>>>>> feat/rbac-crd-audit-hardening
			}
			return !found
		})
		if found {
			return true
		}
	}
	return found
}

func isRBACTemplateDiagnosticValueConversion(call *ast.CallExpr) bool {
	switch function := call.Fun.(type) {
	case *ast.Ident:
		return function.Name == "string"
	case *ast.ArrayType:
		return true
	case *ast.SelectorExpr:
		receiver, ok := function.X.(*ast.Ident)
		return ok && receiver.Name == "fmt" &&
			(function.Sel.Name == "Sprint" || function.Sel.Name == "Sprintf" ||
				function.Sel.Name == "Sprintln")
	default:
<<<<<<< HEAD
=======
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
>>>>>>> feat/rbac-crd-audit-hardening
		return false
	}
}

func goCompositeRegistersEmbeddedTemplate(
	file *ast.File, literal *ast.CompositeLit, embedVariable, resourceConstant, resourcePath string,
) bool {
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

func goCompositeHasEmbeddedFSPath(
	file *ast.File, literal *ast.CompositeLit, embedVariable, resourceConstant, resourcePath string,
) bool {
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
			hasFileSystem = goNodeReferencesPackageIdentifier(file, field.Value, embedVariable)
		case "Path":
			hasPath = goNodeReferencesEmbeddedPath(file, field.Value, resourceConstant, resourcePath)
		}
	}
	return hasFileSystem && hasPath
}

func goCallReadsEmbeddedFS(
	file *ast.File, call *ast.CallExpr, embedVariable, resourceConstant, resourcePath string,
) bool {
	name := goCallName(call)
	usesGlob := name == "ParseFS" || name == "ParseGlob"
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
			goIdentifierResolvesPackageName(file, receiver, embedVariable) && isEmbeddedFSReadMethod(name) {
			return true
		}
	}
	return isEmbeddedFSReadFunction(name) && goCallArgumentsReferenceIdentifier(file, call, embedVariable)
}

func goCallConsumesEmbeddedValue(file *ast.File, call *ast.CallExpr, embedVariable string) bool {
	if isRBACTemplateDiagnosticCall(goCallName(call)) {
		return false
	}
	return goNodeReferencesPackageIdentifier(file, call, embedVariable)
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
		if goNodeReferencesPackageIdentifier(file, argument, name) {
			return true
		}
	}
	return false
}

func goNodeReferencesPackageIdentifier(file *ast.File, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found {
			return false
		}
		if sel, ok := child.(*ast.SelectorExpr); ok {
			if sel.X != nil {
				ast.Inspect(sel.X, func(n ast.Node) bool {
					if ident, ok := n.(*ast.Ident); ok && ident.Name == name {
						if goIdentifierResolvesPackageName(file, ident, name) {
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
			if goIdentifierResolvesPackageName(file, ident, name) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func goIdentifierResolvesPackageName(file *ast.File, identifier *ast.Ident, name string) bool {
	if identifier == nil || identifier.Name != name {
		return false
	}
	if identifier.Obj == nil {
		return true
	}
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || (general.Tok != token.VAR && general.Tok != token.CONST) {
			continue
		}
		for _, specification := range general.Specs {
			value, ok := specification.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, declared := range value.Names {
				if declared.Name == name && declared.Obj == identifier.Obj {
					return true
				}
			}
		}
	}
	return false
}

func goNodeReferencesEmbeddedPath(
	file *ast.File, node ast.Node, resourceConstant, resourcePath string,
) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found {
			return false
		}
		switch value := child.(type) {
		case *ast.Ident:
			found = resourceConstant != "" &&
				goIdentifierResolvesPackageName(file, value, resourceConstant)
		case *ast.BasicLit:
			if value.Kind == token.STRING {
				unquoted, err := strconv.Unquote(value.Value)
				found = err == nil && unquoted == resourcePath
			}
		}
		return !found
	})
	return found
}


func goNodeReferencesEmbeddedPathGlob(file *ast.File, node ast.Node, resourceConstant, resourcePath string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if found {
			return false
		}
		switch value := child.(type) {
		case *ast.Ident:
<<<<<<< HEAD
			found = resourceConstant != "" && goIdentifierResolvesPackageName(file, value, resourceConstant)
=======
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
>>>>>>> feat/rbac-crd-audit-hardening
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

<<<<<<< HEAD
=======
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

>>>>>>> feat/rbac-crd-audit-hardening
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
			if strings.HasPrefix(name, ".") || isExcludedDir(name, excludedOverrides) {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
<<<<<<< HEAD
		name := strings.ToLower(entry.Name())
		if name == "kustomization" || strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") ||
			strings.HasSuffix(name, ".yaml.tmpl") || strings.HasSuffix(name, ".yml.tmpl") {
=======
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
>>>>>>> feat/rbac-crd-audit-hardening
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

func collectKustomizeCRDFileReferences(repoPath string, files []string) kustomizeCRDReferences {
	references := kustomizeCRDReferences{
		patchFiles:             make(map[string]bool),
		resourceFiles:          make(map[string]bool),
		directoryResourceFiles: make(map[string]bool),
		explicitPatchFiles:     make(map[string]bool),
		bodyPatchFiles:         make(map[string]bool),
	}
	root, err := filepath.EvalSymlinks(repoPath)
	if err != nil {
		return references
	}
	filesInRepo := make(map[string]bool, len(files))
	for _, path := range files {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil || !auditPathWithinRoot(root, resolved) {
			continue
		}
		filesInRepo[filepath.ToSlash(relativePath(root, resolved))] = true
	}
	for _, path := range files {
		if !isKustomizationAuditFile(path) {
			continue
		}
		docs, content, complete, templateMarkers, templateBranchRanges := parseRBACAuditYAML(path)
		if !complete {
			source := filepath.ToSlash(relativePath(root, path))
			crdDefinitions, rbacArtifacts := incompleteAuditCoverage(source, content)
			if !crdDefinitions && !rbacArtifacts {
				references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
					Source:                source,
					CRDDefinitions:        true,
					Reason:                "Kustomize file references could not be inspected",
					SuppressAbsenceChecks: true,
				})
			}
			continue
		}
		for _, doc := range docs {
			traversal := &yamlAuditTraversal{
				active:               make(map[*yaml.Node]bool),
				templateMarkers:      templateMarkers,
				templateBranchRanges: templateBranchRanges,
			}
			for _, field := range []string{"resources", "crds"} {
				for _, reference := range kustomizeAuditReferencePaths(yamlNodeValue(doc, field, traversal), traversal) {
					if auditValueHasTemplateMarker(reference, templateMarkers) {
						references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
							Source:                filepath.ToSlash(relativePath(root, path)),
							CRDDefinitions:        true,
							Reason:                "a Kustomize resource reference contains an unresolved template expression",
							SuppressAbsenceChecks: true,
						})
						continue
					}
					if source := resolveKustomizeAuditReference(root, path, reference, filesInRepo); source != "" {
						references.resourceFiles[source] = true
						continue
					}
					if directory, exists := resolveKustomizeAuditDirectory(root, path, reference); exists {
						addKustomizeResourceDirectoryFiles(references.directoryResourceFiles, directory, filesInRepo)
						continue
					}
					_, _, exists := resolveKustomizeAuditPath(root, path, reference)
					if exists || kustomizeResourceReferenceIsExternal(root, path, reference) {
						references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
							Source:                filepath.ToSlash(relativePath(root, path)),
							CRDDefinitions:        true,
							Reason:                "a Kustomize resource reference could not be inspected offline",
							SuppressAbsenceChecks: true,
						})
					}
				}
			}
			for _, field := range []string{"patchesStrategicMerge", "patchesJson6902", "patches"} {
				for _, patch := range kustomizePatchEntries(yamlNodeValue(doc, field, traversal), traversal) {
					if auditValueHasTemplateMarker(patch.path, templateMarkers) {
						references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
							Source:                filepath.ToSlash(relativePath(root, path)),
							CRDDefinitions:        true,
							Reason:                "a Kustomize patch path contains an unresolved template expression",
							SuppressAbsenceChecks: true,
						})
						continue
					}
					patchSource, patchPathExists := resolveKustomizeAuditFile(root, path, patch.path)
					if patchPathExists && filesInRepo[patchSource] {
						references.patchFiles[patchSource] = true
					}
					if patch.target != nil {
						if patchPathExists && filesInRepo[patchSource] {
							references.explicitPatchFiles[patchSource] = true
						}
						isCRDTarget, targetName, targetComplete := kustomizeCRDTarget(patch.target, traversal)
						if isCRDTarget {
							if targetComplete {
								nameNode := yamlNodeValue(patch.target, "name", traversal)
								references.patchReferences = append(references.patchReferences, staleCRDPatchReference{
									Name:     targetName,
									Source:   filepath.ToSlash(relativePath(root, path)),
									Line:     yamlNodeLine(nameNode, yamlNodeLine(patch.target)),
									Selector: true,
								})
							} else {
								reason := "a Kustomize CRD patch target could not be resolved"
								for _, key := range []string{"kind", "group", "name"} {
									if yamlNodeHasTemplateMarker(yamlNodeValue(patch.target, key, traversal), traversal) {
										reason = "a Kustomize CRD patch target contains an unresolved template expression"
										break
									}
								}
								references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
									Source:                filepath.ToSlash(relativePath(root, path)),
									CRDDefinitions:        true,
									Reason:                reason,
									SuppressAbsenceChecks: true,
								})
							}
						} else if !targetComplete &&
							isCRDKustomizePatchContext(path, patch.path, patch.target, traversal) {
							references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
								Source:                filepath.ToSlash(relativePath(root, path)),
								CRDDefinitions:        true,
								Reason:                "a Kustomize CRD patch target omits kind and could not be resolved from patch context",
								SuppressAbsenceChecks: true,
							})
						}
						continue
					}
					if patchPathExists && filesInRepo[patchSource] {
						references.bodyPatchFiles[patchSource] = true
					} else if patch.path != "" && isCRDPatchPath(patch.path) {
						references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
							Source:                filepath.ToSlash(relativePath(root, path)),
							CRDDefinitions:        true,
							Reason:                "a referenced CRD patch file could not be inspected",
							SuppressAbsenceChecks: true,
						})
					}
					if patch.inline != nil {
						name, unresolved := kustomizeInlineCRDPatchName(patch.inline, traversal)
						if unresolved {
							references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
								Source:                filepath.ToSlash(relativePath(root, path)),
								CRDDefinitions:        true,
								Reason:                "an inline Kustomize CRD patch identity contains an unresolved template expression",
								SuppressAbsenceChecks: true,
							})
						} else if name != "" {
							references.patchReferences = append(references.patchReferences, staleCRDPatchReference{
								Name:   name,
								Source: filepath.ToSlash(relativePath(root, path)),
								Line:   yamlNodeLine(patch.inline, patch.line),
							})
						}
					}
				}
			}
			if traversal.incomplete || len(templateBranchRanges) > 0 {
				references.incompleteFiles = append(references.incompleteFiles, incompleteAuditFile{
					Source:                filepath.ToSlash(relativePath(root, path)),
					CRDDefinitions:        true,
					Reason:                "Kustomize file references could not be fully resolved",
					SuppressAbsenceChecks: true,
				})
			}
		}
	}
	for source := range references.directoryResourceFiles {
		if references.patchFiles[source] || isCRDPatchPath(source) {
			continue
		}
		references.resourceFiles[source] = true
	}
	return references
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

<<<<<<< HEAD
<<<<<<< HEAD
func isKustomizationAuditFile(path string) bool {
	switch strings.ToLower(filepath.Base(path)) {
	case "kustomization", "kustomization.yaml", "kustomization.yml":
		return true
	default:
		return false
	}
}

func kustomizeAuditReferencePaths(node *yaml.Node, traversal *yamlAuditTraversal) []string {
	var references []string
	for _, item := range yamlNodeSequence(node) {
		item = resolveYAMLNode(item)
		if item == nil {
			continue
		}
		if item.Kind == yaml.ScalarNode && item.Value != "" {
			references = append(references, item.Value)
		}
	}
	return references
}

func kustomizePatchEntries(node *yaml.Node, traversal *yamlAuditTraversal) []kustomizePatchEntry {
	var entries []kustomizePatchEntry
	for _, item := range yamlNodeSequence(node) {
		item = resolveYAMLNode(item)
		if item == nil {
			continue
		}
		entry := kustomizePatchEntry{line: yamlNodeLine(item)}
		switch item.Kind {
		case yaml.ScalarNode:
			if isKustomizeInlinePatch(item.Value) {
				entry.inline = item
			} else {
				entry.path = item.Value
			}
		case yaml.MappingNode:
			entry.path = yamlNodeString(yamlNodeValue(item, "path", traversal))
			entry.target = yamlNodeValue(item, "target", traversal)
			entry.inline = yamlNodeValue(item, "patch", traversal)
			entry.line = yamlNodeLine(entry.inline, entry.line)
		}
		if entry.path != "" || entry.inline != nil {
			entries = append(entries, entry)
		}
	}
	return entries
}

func isKustomizeInlinePatch(content string) bool {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(content), &document); err != nil || len(document.Content) == 0 {
		return false
	}
	return document.Content[0].Kind == yaml.MappingNode
}

func kustomizeCRDTarget(target *yaml.Node, traversal *yamlAuditTraversal) (bool, string, bool) {
	kindNode := yamlNodeValue(target, "kind", traversal)
	if yamlNodeHasTemplateMarker(kindNode, traversal) {
		return true, "", false
	}
	kind := yamlNodeString(kindNode)
	if kindNode == nil || kind == "" {
		return false, "", false
	}
	kindMatchesCRD, kindPatternValid := kustomizeSelectorMatches(kind, "CustomResourceDefinition")
	if !kindPatternValid {
		return true, "", false
	}
	if !kindMatchesCRD {
		return false, "", true
	}
	groupNode := yamlNodeValue(target, "group", traversal)
	if yamlNodeHasTemplateMarker(groupNode, traversal) {
		return true, "", false
	}
	group := yamlNodeString(groupNode)
	if group != "" {
		groupMatchesCRD, groupPatternValid := kustomizeSelectorMatches(group, "apiextensions.k8s.io")
		if !groupPatternValid {
			return true, "", false
		}
		if !groupMatchesCRD {
			return false, "", true
		}
	}
	if kind != "CustomResourceDefinition" || (group != "" && group != "apiextensions.k8s.io") {
		return true, "", false
	}
	nameNode := yamlNodeValue(target, "name", traversal)
	if yamlNodeHasTemplateMarker(nameNode, traversal) {
		return true, "", false
	}
	name := yamlNodeString(nameNode)
	if name == "" {
		return true, "", true
	}
	if hasKustomizeNamePattern(name) {
		if _, err := regexp.Compile("^(" + name + ")$"); err != nil {
			return true, "", false
		}
		return true, name, true
	}
	plural, apiGroup := splitCRDName(name)
	if plural == "" || apiGroup == "" {
		return true, "", false
	}
	return true, name, true
}

func kustomizeSelectorMatches(pattern, value string) (bool, bool) {
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return false, false
	}
	return compiled.MatchString(value), true
}

func isCRDKustomizePatchContext(
	kustomizationPath, patchPath string, target *yaml.Node, traversal *yamlAuditTraversal,
) bool {
	group := yamlNodeValue(target, "group", traversal)
	if yamlNodeString(group) == "apiextensions.k8s.io" || yamlNodeHasTemplateMarker(group, traversal) {
		return true
	}
	if patchPath != "" &&
		isCRDPatchPath(filepath.ToSlash(filepath.Join(filepath.Dir(kustomizationPath), patchPath))) {
		return true
	}
	return strings.Contains("/"+filepath.ToSlash(kustomizationPath)+"/", "/crd/")
}

func hasKustomizeNamePattern(name string) bool {
	return strings.ContainsAny(name, "*?[]()|^$+{}\\")
}

func kustomizeInlineCRDPatchName(node *yaml.Node, traversal *yamlAuditTraversal) (string, bool) {
	content := yamlNodeString(node)
	if content == "" {
		return "", false
	}
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(content), &document); err != nil || len(document.Content) == 0 {
		return "", false
	}
	doc := document.Content[0]
	kindNode := yamlNodeValue(doc, "kind")
	if auditValueHasTemplateMarker(yamlNodeString(kindNode), traversal.templateMarkers) {
		return "", true
	}
	if yamlNodeString(kindNode) != "CustomResourceDefinition" {
		return "", false
	}
	nameNode := yamlNodeValue(yamlNodeValue(doc, "metadata"), "name")
	if auditValueHasTemplateMarker(yamlNodeString(nameNode), traversal.templateMarkers) {
		return "", true
	}
	return yamlNodeString(nameNode), false
}

func resolveKustomizeAuditReference(root, kustomizationPath, reference string, filesInRepo map[string]bool) string {
	source, exists := resolveKustomizeAuditFile(root, kustomizationPath, reference)
	if !exists {
		return ""
	}
	if !filesInRepo[source] {
		return ""
	}
	return source
}

func resolveKustomizeAuditDirectory(root, kustomizationPath, reference string) (string, bool) {
	resolved, info, exists := resolveKustomizeAuditPath(root, kustomizationPath, reference)
	if !exists || !info.IsDir() {
		return "", false
	}
	return filepath.ToSlash(relativePath(root, resolved)), true
}

func resolveKustomizeAuditPath(root, kustomizationPath, reference string) (string, os.FileInfo, bool) {
	if reference == "" || filepath.IsAbs(reference) || strings.Contains(reference, "://") {
		return "", nil, false
	}
	candidate, err := filepath.Abs(filepath.Join(filepath.Dir(kustomizationPath), filepath.FromSlash(reference)))
	if err != nil || !auditPathWithinRoot(root, candidate) {
		return "", nil, false
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil || !auditPathWithinRoot(root, resolved) {
		return "", nil, false
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", nil, false
	}
	return resolved, info, true
}

func kustomizeResourceReferenceIsExternal(root, kustomizationPath, reference string) bool {
	normalized := strings.ToLower(strings.TrimSpace(reference))
	if strings.HasPrefix(normalized, "git::") || strings.Contains(normalized, "://") ||
		strings.HasPrefix(normalized, "git@") ||
		strings.HasPrefix(normalized, "github.com/") || strings.HasPrefix(normalized, "gitlab.com/") ||
		strings.HasPrefix(normalized, "bitbucket.org/") {
		return true
	}
	if queryIndex := strings.IndexByte(normalized, '?'); queryIndex >= 0 {
		for _, parameter := range strings.Split(normalized[queryIndex+1:], "&") {
			key, _, _ := strings.Cut(parameter, "=")
			if key == "ref" || key == "version" {
				return true
			}
		}
	}
	candidate := filepath.Clean(reference)
	if !filepath.IsAbs(reference) {
		var err error
		candidate, err = filepath.Abs(filepath.Join(filepath.Dir(kustomizationPath), filepath.FromSlash(reference)))
		if err != nil {
			return true
		}
	}
	if !auditPathWithinRoot(root, candidate) {
		return true
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	return err == nil && !auditPathWithinRoot(root, resolved)
}

func resolveKustomizeAuditFile(root, kustomizationPath, reference string) (string, bool) {
	resolved, info, exists := resolveKustomizeAuditPath(root, kustomizationPath, reference)
	if !exists || info.IsDir() {
		return "", false
	}
	return filepath.ToSlash(relativePath(root, resolved)), true
}

func addKustomizeResourceDirectoryFiles(resourceFiles map[string]bool, directory string, filesInRepo map[string]bool) {
	if directory == "." {
		for source := range filesInRepo {
			resourceFiles[source] = true
		}
		return
	}
	prefix := strings.TrimSuffix(directory, "/") + "/"
	for source := range filesInRepo {
		if strings.HasPrefix(source, prefix) {
			resourceFiles[source] = true
		}
	}
}

func auditPathWithinRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && !filepath.IsAbs(relative) && relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func parseRBACAuditYAML(path string) ([]*yaml.Node, string, bool, map[string]struct{}, []yamlLineRange) {
=======
=======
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

>>>>>>> feat/rbac-crd-audit-hardening
func getCachedEmbedPatterns(root string) []string {
	entries := getCachedEmbedEntries(root)
	var out []string
	for _, e := range entries {
		out = append(out, e.Pattern)
	}
	return out
}

func parseRBACAuditYAML(path string) ([]*yaml.Node, string, bool) {
>>>>>>> feat/rbac-crd-audit-hardening
	file, err := os.Open(path)
	if err != nil {
		return nil, "", false, nil, nil
	}
	info, err := file.Stat()
	if err != nil || info.Size() > maxFileSize {
		_ = file.Close()
		return nil, "", false, nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxFileSize)+1))
	closeErr := file.Close()
	if err != nil || closeErr != nil || len(data) > maxFileSize {
		return nil, "", false, nil, nil
	}
	rawContent := string(data)
	content := rawContent
	var templateMarkers map[string]struct{}
	if isGoTemplateYAMLPath(path) || strings.Contains(content, "{{") {
		content, templateMarkers = stripGoTemplateDirectivesForRBACAudit(content)
	}
	complete := !goTemplateHasInvocation(rawContent)
	templateBranchRanges := goTemplateBranchRanges(rawContent)
	decoder := yaml.NewDecoder(bytes.NewBufferString(content))
	var docs []*yaml.Node
	for {
		var document yaml.Node
		err := decoder.Decode(&document)
		if err == io.EOF {
			return docs, rawContent, complete, templateMarkers, templateBranchRanges
		}
		if err != nil {
			return docs, rawContent, false, templateMarkers, templateBranchRanges
		}
		if len(document.Content) > 0 {
			docs = append(docs, document.Content[0])
		}
	}
}

func goTemplateHasInvocation(content string) bool {
	for _, bounds := range goTemplateRE.FindAllStringIndex(content, -1) {
		match := content[bounds[0]:bounds[1]]
		if isGoTemplateControlDirective(match) || isGoTemplateNoOutputAction(match) {
			continue
		}
		if goTemplateActionUsesCommand(match, "template") ||
			goTemplateActionUsesCommand(match, "include") ||
			goTemplateActionUsesCommand(match, "toYaml") ||
			isGoTemplateActionOnOwnLine(content, bounds[0], bounds[1]) {
			return true
		}
	}
	return false
}

func goTemplateActionUsesCommand(match, command string) bool {
	for _, pipelineCommand := range strings.Split(goTemplateActionBody(match), "|") {
		if goTemplateDirectiveCommand(pipelineCommand) == command {
			return true
		}
	}
	return false
}

func stripGoTemplateDirectivesForRBACAudit(content string) (string, map[string]struct{}) {
	markers := make(map[string]struct{})
	nextMarker := 0
	cleaned := goTemplateRE.ReplaceAllStringFunc(content, func(match string) string {
		if isGoTemplateControlDirective(match) || isGoTemplateNoOutputAction(match) {
			return ""
		}
		var marker string
		for {
			marker = "__rbac_audit_template_value_" + strconv.Itoa(nextMarker) + "__"
			nextMarker++
			if !strings.Contains(content, marker) {
				break
			}
		}
		markers[marker] = struct{}{}
		return marker
	})
	if len(markers) == 0 {
		return cleaned, nil
	}
	return cleaned, markers
}

func isGoTemplateYAMLPath(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return strings.Contains(base, ".tmpl.") || strings.HasSuffix(base, ".yaml.tmpl") || strings.HasSuffix(base, ".yml.tmpl")
}

func goTemplateBranchRanges(content string) []yamlLineRange {
	type templateBlock struct {
		start       int
		conditional bool
	}
	var blocks []templateBlock
	var ranges []yamlLineRange
	line := 1
	previousEnd := 0
	for _, bounds := range goTemplateRE.FindAllStringIndex(content, -1) {
		line += strings.Count(content[previousEnd:bounds[0]], "\n")
		command := goTemplateDirectiveCommand(content[bounds[0]:bounds[1]])
		switch command {
		case "if", "range", "with":
			blocks = append(blocks, templateBlock{start: line, conditional: true})
		case "define", "block":
			blocks = append(blocks, templateBlock{start: line})
		case "end":
			if len(blocks) > 0 {
				block := blocks[len(blocks)-1]
				blocks = blocks[:len(blocks)-1]
				if block.conditional {
					ranges = append(ranges, yamlLineRange{start: block.start, end: line})
				}
			}
		}
		previousEnd = bounds[1]
	}
	if len(blocks) > 0 {
		lastLine := line + strings.Count(content[previousEnd:], "\n")
		for _, block := range blocks {
			if block.conditional {
				ranges = append(ranges, yamlLineRange{start: block.start, end: lastLine})
			}
		}
	}
	return ranges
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
	if yamlNodeString(value(doc, "kind")) == "List" {
		for _, item := range yamlNodeSequence(value(doc, "items")) {
<<<<<<< HEAD
			collectRBACAuditDocument(item, source, inventory, artifacts, patchRefs, traversal)
=======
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
>>>>>>> feat/rbac-crd-audit-hardening
		}
		return
	}

	kind := yamlNodeString(value(doc, "kind"))
	switch kind {
	case "CustomResourceDefinition":
		spec := value(doc, "spec")
		metadata := value(doc, "metadata")
		nameNode := value(metadata, "name")
		groupNode := value(spec, "group")
		group := yamlNodeString(groupNode)
		names := value(spec, "names")
		pluralNode := value(names, "plural")
		kindNode := value(names, "kind")
		scopeNode := value(spec, "scope")
		plural := yamlNodeString(pluralNode)
		crdKind := yamlNodeString(kindNode)
		scope := yamlNodeString(scopeNode)
		line := yamlNodeLine(pluralNode, yamlNodeLine(doc))
		if inventory.isCRDPatchSource(source) && !isPrefetchedManifestPath(source) {
			if inventory.kustomizeExplicitPatchFiles[source] &&
				!inventory.kustomizeBodyPatchFiles[source] {
				return
			}
			if yamlNodeHasTemplateMarker(nameNode, traversal) {
				markCRDDefinitionCoverageIncomplete(inventory, source,
					"CRD patch identity contains an unresolved template expression")
				return
			}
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
		if yamlNodeHasTemplateMarker(nameNode, traversal) ||
			yamlNodeHasTemplateMarker(groupNode, traversal) ||
			yamlNodeHasTemplateMarker(pluralNode, traversal) ||
			yamlNodeHasTemplateMarker(kindNode, traversal) ||
			yamlNodeHasTemplateMarker(scopeNode, traversal) {
			markCRDDefinitionCoverageIncomplete(inventory, source,
				"CRD identity or scope contains an unresolved template expression")
			return
		}
		if group != "" && plural != "" {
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
			Name:                name,
			Kind:                kind,
			Source:              source,
			Line:                yamlNodeLine(doc),
			Rules:               parseAuditedRBACRules(doc, traversal),
			RuntimeCandidate:    isRuntimeRBACPath(source),
			EndUserFacing:       isEndUserFacingRole(name, metadata, traversal),
			ConditionalTemplate: yamlDocumentInsideTemplateBranch(traversal),
		})
	}
}

func collectCSVOwnedCRDs(doc *yaml.Node, source string, inventory *rbacCRDInventory, ownedByRepo bool, traversal *yamlAuditTraversal) {
	owned := yamlNodePathForAudit(doc, traversal, "spec", "customresourcedefinitions", "owned")
	for _, item := range yamlNodeSequence(owned) {
		nameNode := yamlNodeValue(item, "name", traversal)
		kindNode := yamlNodeValue(item, "kind", traversal)
		if yamlNodeHasTemplateMarker(nameNode, traversal) || yamlNodeHasTemplateMarker(kindNode, traversal) {
			markCRDDefinitionCoverageIncomplete(inventory, source,
				"CSV-owned CRD identity contains an unresolved template expression")
			continue
		}
		plural, group := splitCRDName(yamlNodeString(nameNode))
		if group == "" || plural == "" {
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
				t.incomplete = true
				break
			}
		}
		apiGroupsNode := yamlNodeValue(ruleNode, "apiGroups", traversal...)
		apiGroups, apiGroupsLines, dynamicAPIGroups := yamlNodeStringsWithLines(apiGroupsNode, traversal...)
		resourcesNode := yamlNodeValue(ruleNode, "resources", traversal...)
		resources, _, dynamicResources := yamlNodeStringsWithLines(resourcesNode, traversal...)
		verbsNode := yamlNodeValue(ruleNode, "verbs", traversal...)
		verbs, _, dynamicVerbs := yamlNodeStringsWithLines(verbsNode, traversal...)
		apiGroupsInTemplateBranch := yamlNodeOverlapsTemplateBranch(apiGroupsNode, traversal...)
		resourcesInTemplateBranch := yamlNodeOverlapsTemplateBranch(resourcesNode, traversal...)
		templateBranch := apiGroupsInTemplateBranch || resourcesInTemplateBranch
		line := yamlNodeLineFromAlias(rulesNode, ruleNode)
		if len(apiGroupsLines) > 0 {
			line = apiGroupsLines[0]
		}
		if ruleNode != nil && ruleNode.Kind == yaml.AliasNode && ruleNode.Line > 0 {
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
			APIGroups:        apiGroups,
			APIGroupsLine:    apiGroupsLines,
			DynamicAPIGroups: dynamicAPIGroups,
			Resources:        resources,
			DynamicResources: dynamicResources,
			Verbs:            verbs,
			DynamicVerbs:     dynamicVerbs,
			ResourceNames:    yamlNodeStrings(yamlNodeValue(ruleNode, "resourceNames", traversal...)),
			TemplateBranch:   templateBranch,
			Line:             line,
		})
	}
	return rules
}

func collectGoAPIsForRBACAudit(repoPath string, inventory *rbacCRDInventory) {
	apiRoot := filepath.Join(repoPath, "api")
	info, err := os.Stat(apiRoot)
	if err != nil {
		if !os.IsNotExist(err) {
			markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API directory could not be inspected: "+err.Error())
		}
		return
	}
	if !info.IsDir() {
		markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API path is not a directory")
		return
	}
	var files []string
	walkFailureRecorded := false
	walkErr := filepath.WalkDir(apiRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API directory traversal failed: "+walkErr.Error())
			walkFailureRecorded = true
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
	if walkErr != nil && !walkFailureRecorded {
		markGoAPICoverageIncomplete(inventory, repoPath, apiRoot, "Go API directory traversal failed: "+walkErr.Error())
	}
	sort.Strings(files)

	groupByDir := make(map[string]string)
	fileByPath := make(map[string]*ast.File, len(files))
	fileSetByPath := make(map[string]*token.FileSet, len(files))
	packageFiles := make(map[string][]*ast.File)
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API source could not be read: "+err.Error())
			continue
		}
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
		}
		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, content, parser.ParseComments)
		if err != nil {
			markGoAPICoverageIncomplete(inventory, repoPath, path, "Go API source could not be parsed: "+err.Error())
			continue
		}
		dir := filepath.Dir(path)
		fileByPath[path] = file
		fileSetByPath[path] = fileSet
		packageFiles[dir] = append(packageFiles[dir], file)
	}
	directories := make([]string, 0, len(packageFiles))
	for dir := range packageFiles {
		directories = append(directories, dir)
	}
	sort.Strings(directories)
	for _, dir := range directories {
		if groupByDir[dir] == "" {
			groupByDir[dir] = resolveGoAPIGroupFromSyntax(packageFiles[dir])
		}
		if groupByDir[dir] != "" {
			inventory.addGroup(groupByDir[dir])
			inventory.ownedGroups[groupByDir[dir]] = struct{}{}
		}
	}

	for _, path := range files {
		file, ok := fileByPath[path]
		if !ok {
			continue
		}
		fileSet := fileSetByPath[path]
		group := apiGroupForDirectory(filepath.Dir(path), apiRoot, groupByDir)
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
				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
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
				hasRootMarker := strings.Contains(markerText, "+kubebuilder:object:root=true")
				hasResourceMarker := strings.Contains(markerText, "+kubebuilder:resource:")
				if !hasRootMarker && !hasResourceMarker {
					continue
				}
				isListWrapper, classificationComplete := goTypeIsListWrapper(
					typeSpec.Name.Name, structType, hasResourceMarker, packageFiles[filepath.Dir(path)],
				)
				if isListWrapper {
					if !classificationComplete {
						markGoAPICoverageIncomplete(
							inventory, repoPath, path, "Go API List type has an unresolved Items field type",
						)
					}
					continue
				}
				if group == "" {
					continue
				}
				plural, scope := parseGoResourceMarker(markerText)
				pluralInferred := plural == ""
				if plural == "" {
					plural = pluralizeKind(typeSpec.Name.Name)
				}
				if scope == "" {
					scope = "Namespaced"
				}
				position := fileSet.Position(typeSpec.Pos())
				subresources := goCRDSubresources(markerText)
				subresourcesKnown := true
				if isGoTypeUnservedVersion(markerText) {
					subresources = nil
					subresourcesKnown = false
				}
				inventory.addCRD(auditedCRD{
					Group:                group,
					Plural:               plural,
					Kind:                 typeSpec.Name.Name,
					Scope:                scope,
					Subresources:         subresources,
					SubresourcesKnown:    subresourcesKnown,
					Source:               filepath.ToSlash(relativePath(repoPath, path)),
					Line:                 position.Line,
					Rank:                 2,
					OwnedByRepo:          true,
					RepositoryDefinition: true,
					PluralInferred:       pluralInferred,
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
	inventory.crdCoverageIncomplete = true
	inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
		Source:                filepath.ToSlash(relativePath(repoPath, path)),
		CRDDefinitions:        true,
		Reason:                reason,
		SuppressAbsenceChecks: true,
	})
}

func markCRDDefinitionCoverageIncomplete(inventory *rbacCRDInventory, source, reason string) {
	inventory.crdCoverageIncomplete = true
	inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
		Source:                source,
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

func apiGroupForDirectory(dir, apiRoot string, groups map[string]string) string {
	for current := dir; current != "." && current != apiRoot; current = filepath.Dir(current) {
		if group := groups[current]; group != "" {
			return group
		}
	}
	return groups[apiRoot]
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
		definitions := yamlNodeValue(version, "subresources", traversal...)
		if definitions == nil {
			continue
		}
		for _, name := range []string{"status", "scale"} {
			node := yamlNodeValue(definitions, name, traversal...)
			if node == nil {
				continue
			}
			if node.Tag == "!!null" || (node.Kind == yaml.ScalarNode && node.Value == "null") {
				continue
			}
			if node.Alias != nil {
				alias := node.Alias
				if alias.Tag == "!!null" || (alias.Kind == yaml.ScalarNode && alias.Value == "null") {
					continue
				}
			}
			subresources = append(subresources, name)
		}
	}
	return subresources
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
	if lower == "chassis" {
		return lower
	}
	if strings.HasSuffix(lower, "chassis") {
		return lower
	}
	if lower == "dwarf" {
		return "dwarfs"
	}
	if strings.HasSuffix(lower, "dwarf") && len(lower) > len("dwarf") {
		return lower[:len(lower)-len("dwarf")] + "dwarfs"
	}
	// f/fe -> ves matching flect v1.0.3 (leaf->leaves, wolf->wolves, knife->knives)
	for _, rule := range []struct{ singular, plural string }{
		{"tive", "tives"},
		{"eaf", "eaves"},
		{"oaf", "oaves"},
		{"afe", "aves"},
		{"arf", "arves"},
		{"rfe", "rves"},
		{"rf", "rves"},
		{"lf", "lves"},
		{"fe", "ves"},
	} {
		if strings.HasSuffix(lower, rule.singular) {
			return lower[:len(lower)-len(rule.singular)] + rule.plural
		}
	}
	return strings.ToLower(flect.Pluralize(kind))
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
	if crd.RepositoryDefinition && crd.Kind != "" {
		if crd.PluralInferred {
			if inventory.mergeInferredPluralIntoAuthoritative(crd) {
				return
			}
			inventory.recordInferredPlural(crd)
		} else {
			inventory.removeInferredPluralForKind(crd.Group, crd.Kind, &crd)
		}
	}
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
		subresourcesKnown := previous.SubresourcesKnown || crd.SubresourcesKnown
		if previous.Source <= crd.Source {
			previous.Subresources = merged
			previous.SubresourcesKnown = subresourcesKnown
			if previous.Scope == "" {
				previous.Scope = crd.Scope
			}
			previous.OwnedByRepo = ownedByRepo
			inventory.crds[key] = previous
			inventory.setCRDSubresources(previous)
		} else {
			crd.Subresources = merged
			crd.SubresourcesKnown = subresourcesKnown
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

func (inventory *rbacCRDInventory) recordInferredPlural(crd auditedCRD) {
	if !crd.RepositoryDefinition || !crd.PluralInferred || crd.Kind == "" {
		return
	}
	if inventory.inferredPluralKinds == nil {
		inventory.inferredPluralKinds = make(map[string]map[string]map[string]bool)
	}
	if inventory.inferredPluralKinds[crd.Group] == nil {
		inventory.inferredPluralKinds[crd.Group] = make(map[string]map[string]bool)
	}
	if inventory.inferredPluralKinds[crd.Group][crd.Kind] == nil {
		inventory.inferredPluralKinds[crd.Group][crd.Kind] = make(map[string]bool)
	}
	inventory.inferredPluralKinds[crd.Group][crd.Kind][crd.Plural] = true
}

func (inventory *rbacCRDInventory) removeInferredPluralForKind(group, kind string, authoritative *auditedCRD) {
	plurals := inventory.inferredPluralKinds[group][kind]
	for plural := range plurals {
		key := group + "/" + plural
		crd, exists := inventory.crds[key]
		if !exists || !crd.RepositoryDefinition || !crd.PluralInferred || crd.Kind != kind {
			continue
		}
		if authoritative != nil && crd.Rank == authoritative.Rank {
			authoritative.Subresources = mergeUniqueStrings(authoritative.Subresources, crd.Subresources)
			authoritative.SubresourcesKnown = authoritative.SubresourcesKnown || crd.SubresourcesKnown
		}
		delete(inventory.crds, key)
		delete(inventory.resources[group], plural)
		delete(inventory.subresources[group], plural)
	}
	delete(inventory.inferredPluralKinds[group], kind)
	if len(inventory.inferredPluralKinds[group]) == 0 {
		delete(inventory.inferredPluralKinds, group)
	}
}

func (inventory *rbacCRDInventory) mergeInferredPluralIntoAuthoritative(inferred auditedCRD) bool {
	var authoritativeKeys []string
	highestRank := -1
	for _, crd := range inventory.crds {
		if crd.Group != inferred.Group || crd.Kind != inferred.Kind ||
			!crd.RepositoryDefinition || crd.PluralInferred {
			continue
		}
		key := crd.Group + "/" + crd.Plural
		if crd.Rank > highestRank {
			highestRank = crd.Rank
			authoritativeKeys = []string{key}
		} else if crd.Rank == highestRank {
			authoritativeKeys = append(authoritativeKeys, key)
		}
	}
	if len(authoritativeKeys) == 0 {
		return false
	}
	if highestRank == inferred.Rank && len(authoritativeKeys) == 1 {
		key := authoritativeKeys[0]
		authoritative := inventory.crds[key]
		authoritative.Subresources = mergeUniqueStrings(authoritative.Subresources, inferred.Subresources)
		authoritative.SubresourcesKnown = authoritative.SubresourcesKnown || inferred.SubresourcesKnown
		inventory.crds[key] = authoritative
		inventory.setCRDSubresources(authoritative)
	}
	return true
}

func (inventory *rbacCRDInventory) hasUncertainInferredPlural(group string) bool {
	return len(inventory.inferredPluralKinds[group]) > 0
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
		if inventory.hasResource(group, base) &&
			rbacResourceMatchesKnownResource(inventory, group, resource, base) {
			selected[group+"/"+base] = true
		}
	}
	addResource := func(group, resource string) {
		if group == "" || resource == "" {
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
		if inventory.hasResource(group, base) &&
			rbacResourceMatchesKnownResource(inventory, group, resource, base) {
			selected[group+"/"+base] = true
			return
		}
		if !inventory.isOwnDomainGroup(group) {
			return
		}
		if suggestion := inventory.closestGroup(group, []string{resource}); suggestion != "" &&
			hasRBACResource(inventory, suggestion, resource) {
			selected[suggestion+"/"+base] = true
		}
	}
	for _, artifact := range artifacts {
		for _, rule := range artifact.Rules {
			for groupIndex, group := range rule.APIGroups {
				if isDynamicRBACRuleValue(rule.DynamicAPIGroups, groupIndex) {
					continue
				}
				if group == "*" {
					for resourceIndex, resource := range rule.Resources {
						if isDynamicRBACRuleValue(rule.DynamicResources, resourceIndex) {
							continue
						}
						addResource(group, resource)
					}
					continue
				}
				referencedGroups[group] = true
				for resourceIndex, resource := range rule.Resources {
					if isDynamicRBACRuleValue(rule.DynamicResources, resourceIndex) {
						continue
					}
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
	_, ok := inventory.ownDomains[apiGroupDomainSuffix(group)]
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

func apiGroupDomainSuffix(group string) string {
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
			dynamicRule := rule.TemplateBranch || containsDynamicRBACRuleValue(rule.DynamicResources) ||
				containsDynamicRBACRuleValue(rule.DynamicAPIGroups)
			if dynamicRule {
				annotations = append(annotations, unresolvedRBACTemplateAnnotation(artifact, rule.Line))
			}
			for groupIndex, group := range rule.APIGroups {
				if isDynamicRBACRuleValue(rule.DynamicAPIGroups, groupIndex) {
					continue
				}
				if !inventory.isOwnDomainGroup(group) {
					continue
				}
				line := rule.Line
				if groupIndex < len(rule.APIGroupsLine) && rule.APIGroupsLine[groupIndex] > 0 {
					line = rule.APIGroupsLine[groupIndex]
				}
				missingResources, unknownSubresources := missingRBACResources(
					inventory, group, rule.Resources, rule.DynamicResources)
				if len(unknownSubresources) > 0 {
					annotations = append(annotations, unresolvedRBACSubresourceAnnotation(
						artifact, line, group, unknownSubresources))
				}
				if inventory.crdCoverageIncomplete && (!inventory.hasGroup(group) || len(missingResources) > 0) {
					continue
				}
				if inventory.hasGroup(group) && len(missingResources) > 0 &&
					inventory.hasUncertainInferredPlural(group) {
					var uncertainResources []string
					missingResources, uncertainResources = splitInferredPluralRBACResources(
						inventory, group, missingResources)
					if len(uncertainResources) > 0 {
						annotations = append(annotations, unresolvedRBACPluralAnnotation(
							artifact, line, group, uncertainResources))
					}
				}
				if inventory.hasGroup(group) && len(missingResources) == 0 {
					continue
				}
				staticResources := staticRBACRuleResources(rule)
				suggestionResources := staticResources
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
				description += "Declared apiGroup: " + group + "; resources: " + formatAuditList(staticResources) + ". "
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
					Resource:    strings.Join(staticResources, ", "),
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

func missingRBACResources(
	inventory *rbacCRDInventory, group string, resources []string, dynamicResources []bool,
) ([]string, []string) {
	var missing []string
	var unknownSubresources []string
	for index, resource := range resources {
		if resource == "" || resource == "*" || isDynamicRBACRuleValue(dynamicResources, index) ||
			hasRBACResource(inventory, group, resource) {
			continue
		}
		if inventory.hasUnknownSubresourceEvidence(group, resource) {
			unknownSubresources = append(unknownSubresources, resource)
			continue
		}
		missing = append(missing, resource)
	}
	return missing, unknownSubresources
}

func staticRBACRuleResources(rule auditedRBACRule) []string {
	var resources []string
	for index, resource := range rule.Resources {
		if !isDynamicRBACRuleValue(rule.DynamicResources, index) {
			resources = append(resources, resource)
		}
	}
	return resources
}

func splitInferredPluralRBACResources(
	inventory *rbacCRDInventory, group string, resources []string,
) ([]string, []string) {
	var definite []string
	var uncertain []string
	for _, resource := range resources {
		baseResource := strings.SplitN(resource, "/", 2)[0]
		if baseResource == "*" {
			definite = append(definite, resource)
			continue
		}
		// If resource is an inferred plural, treat as uncertain.
		if crd, ok := inventory.crds[group+"/"+baseResource]; ok && crd.PluralInferred {
			uncertain = append(uncertain, resource)
			continue
		}
		if inventory.hasResource(group, baseResource) {
			definite = append(definite, resource)
		} else {
			uncertain = append(uncertain, resource)
		}
	}
	return definite, uncertain
}

func (inventory *rbacCRDInventory) groupHasRBACResource(group string, resources []string) bool {
	for _, resource := range resources {
		if hasRBACResource(inventory, group, resource) {
			return true
		}
	}
	return false
}

func isDynamicRBACRuleValue(dynamicValues []bool, index int) bool {
	return index < len(dynamicValues) && dynamicValues[index]
}

func containsDynamicRBACRuleValue(dynamicValues []bool) bool {
	for _, dynamic := range dynamicValues {
		if dynamic {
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
		Description: "RBAC rule contains a Go template expression or conditional branch in apiGroups or resources; repository cross-reference could not validate the rendered value.",
	}
}

func unresolvedRBACPluralAnnotation(
	artifact auditedRBACArtifact, line int, group string, resources []string,
) SecurityAnnotation {
	return SecurityAnnotation{
		Type:     securityAnnotationRBACCRDAuditIncomplete,
		Severity: "low",
		Source:   artifact.Source,
		Line:     line,
		Description: "RBAC resource absence could not be confirmed for API group " + group +
			" because one or more Go API types have an inferred plural; unknown resource(s): " +
			formatAuditList(resources) + ".",
	}
}

func unresolvedRBACSubresourceAnnotation(
	artifact auditedRBACArtifact, line int, group string, resources []string,
) SecurityAnnotation {
	return SecurityAnnotation{
		Type:      securityAnnotationRBACCRDAuditIncomplete,
		Severity:  "low",
		Resource:  strings.Join(resources, ", "),
		APIGroups: []string{group},
		Source:    artifact.Source,
		Line:      line,
		Description: "RBAC subresource presence could not be confirmed for API group " + group +
			" because the inventory has no complete CRD subresource definition; unknown resource(s): " +
			formatAuditList(resources) + ".",
	}
}

func hasRBACResource(inventory *rbacCRDInventory, group, resource string) bool {
	parts := strings.SplitN(resource, "/", 2)
	if parts[0] == "*" && len(parts) == 1 {
		return true
	}
	for knownResource := range inventory.resources[group] {
		if rbacResourceMatchesKnownResource(inventory, group, resource, knownResource) {
			// Inferred plural resources are not considered definitively known.
			if crd, ok := inventory.crds[group+"/"+knownResource]; ok && crd.PluralInferred {
				continue
			}
			return true
		}
	}
	return false
}

func (inventory *rbacCRDInventory) hasUnknownSubresourceEvidence(group, resource string) bool {
	parts := strings.SplitN(resource, "/", 2)
	if len(parts) != 2 || (parts[1] != "status" && parts[1] != "scale") ||
		!inventory.hasResource(group, parts[0]) {
		return false
	}
	crd, ok := inventory.crds[group+"/"+parts[0]]
	return ok && !crd.SubresourcesKnown && !crd.RepositoryDefinition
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
		if ref.Selector {
			if inventory.hasRepositoryCRDMatchingNameSelector(ref.Name) || ref.Name == "" {
				continue
			}
			if hasKustomizeNamePattern(ref.Name) {
				annotations = append(annotations, unresolvedKustomizeCRDSelectorAnnotation(ref))
				continue
			}
		}
		plural, group := splitCRDName(ref.Name)
		if !inventory.isOwnDomainGroup(group) {
			continue
		}
		if inventory.hasRepositoryCRDDefinition(group, plural) {
			continue
		}
		if inventory.hasUncertainInferredPlural(group) {
			annotations = append(annotations, unresolvedStaleCRDPatchAnnotation(ref, group, plural))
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

func unresolvedStaleCRDPatchAnnotation(ref staleCRDPatchReference, group, plural string) SecurityAnnotation {
	return SecurityAnnotation{
		Type:      securityAnnotationRBACCRDAuditIncomplete,
		Severity:  "low",
		Resource:  plural,
		APIGroups: []string{group},
		Source:    ref.Source,
		Line:      ref.Line,
		Description: "CRD patch target absence could not be confirmed for API group " + group +
			" because one or more Go API types have an inferred plural; declared target: " + ref.Name + ".",
	}
}

func unresolvedKustomizeCRDSelectorAnnotation(ref staleCRDPatchReference) SecurityAnnotation {
	return SecurityAnnotation{
		Type:     securityAnnotationRBACCRDAuditIncomplete,
		Severity: "low",
		Resource: ref.Name,
		Source:   ref.Source,
		Line:     ref.Line,
		Description: "Kustomize CRD patch selector did not match an authoritative repository CRD; " +
			"the regular expression may also match definitions outside the static inventory.",
	}
}

func (inventory *rbacCRDInventory) hasRepositoryCRDDefinition(group, plural string) bool {
	crd, ok := inventory.crds[group+"/"+plural]
	return ok && crd.RepositoryDefinition && !crd.PluralInferred
}

func (inventory *rbacCRDInventory) hasRepositoryCRDMatchingNameSelector(selector string) bool {
	if selector == "" {
		for _, crd := range inventory.crds {
			if crd.RepositoryDefinition && !crd.PluralInferred {
				return true
			}
		}
		return false
	}
	pattern, err := regexp.Compile("^(" + selector + ")$")
	if err != nil {
		return false
	}
	for _, crd := range inventory.crds {
		if crd.RepositoryDefinition && !crd.PluralInferred &&
			pattern.MatchString(crd.Plural+"."+crd.Group) {
			return true
		}
	}
	return false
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
			description += " Absence-based findings were suppressed for: " + strings.Join(areas, ", ") + "."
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
	nameNode := yamlNodeValue(metadata, "name", traversal...)
	metadataIsConditional := metadata != nil && yamlLineOverlapsTemplateBranch(metadata.Line, traversal...)
	if hasEndUserRoleName(name) && !metadataIsConditional &&
		yamlNodeIsUnconditionalClassificationValue(nameNode, traversal...) {
		return true
	}
	if metadataIsConditional {
		return false
	}
	for _, field := range []string{"labels", "annotations"} {
		values := yamlNodeValue(metadata, field, traversal...)
		if values != nil && yamlLineOverlapsTemplateBranch(values.Line, traversal...) {
			continue
		}
		values = resolveYAMLNode(values)
		if values == nil || values.Kind != yaml.MappingNode {
			continue
		}
		for i := 0; i+1 < len(values.Content); i += 2 {
			keyNode := values.Content[i]
			valueNode := values.Content[i+1]
			if !yamlNodeIsUnconditionalClassificationValue(keyNode, traversal...) ||
				!yamlNodeIsUnconditionalClassificationValue(valueNode, traversal...) {
				continue
			}
			key := strings.ToLower(yamlNodeString(keyNode))
			value := strings.ToLower(yamlNodeString(valueNode))
			if (strings.Contains(key, "aggregate-to-") && value == "true") ||
				strings.Contains(key, "end-user") || strings.Contains(key, "tenant") ||
				hasEndUserRoleName(value) {
				return true
			}
		}
	}
	return false
}

func yamlNodeIsUnconditionalClassificationValue(node *yaml.Node, traversal ...*yamlAuditTraversal) bool {
	if len(traversal) == 0 || traversal[0] == nil {
		return true
	}
	if node == nil || yamlNodeHasTemplateMarker(node, traversal[0]) {
		return false
	}
	return !yamlNodeOverlapsTemplateBranch(node, traversal...)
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

func (inventory *rbacCRDInventory) isCRDPatchSource(source string) bool {
	source = filepath.ToSlash(source)
	if inventory.kustomizeResourceFiles[source] {
		return false
	}
	return inventory.kustomizePatchFiles[source] || isCRDPatchPath(source)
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
			sameDomain: apiGroupDomainSuffix(group) == apiGroupDomainSuffix(definedGroup),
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

func yamlNodeLineRange(node *yaml.Node) yamlLineRange {
	lineRange := yamlLineRange{}
	seen := make(map[*yaml.Node]bool)
	var visit func(*yaml.Node)
	visit = func(current *yaml.Node) {
		if current == nil || seen[current] {
			return
		}
		seen[current] = true
		if current.Line > 0 {
			if lineRange.start == 0 || current.Line < lineRange.start {
				lineRange.start = current.Line
			}
			if current.Line > lineRange.end {
				lineRange.end = current.Line
			}
		}
		for _, child := range current.Content {
			visit(child)
		}
		visit(current.Alias)
	}
	visit(node)
	return lineRange
}

func yamlNodeOverlapsLineRanges(node *yaml.Node, ranges []yamlLineRange) bool {
	if node == nil || len(ranges) == 0 {
		return false
	}
	seen := make(map[*yaml.Node]bool)
	var visit func(*yaml.Node) bool
	visit = func(current *yaml.Node) bool {
		if current == nil || seen[current] {
			return false
		}
		seen[current] = true
		if current.Line > 0 {
			for _, lineRange := range ranges {
				if current.Line >= lineRange.start && current.Line <= lineRange.end {
					return true
				}
			}
		}
		for _, child := range current.Content {
			if visit(child) {
				return true
			}
		}
		return visit(current.Alias)
	}
	return visit(node)
}

func yamlNodeOverlapsTemplateBranch(node *yaml.Node, traversal ...*yamlAuditTraversal) bool {
	if len(traversal) == 0 || traversal[0] == nil {
		return false
	}
	audit := traversal[0]
	for _, branchRange := range audit.templateBranchRanges {
		if !yamlNodeOverlapsLineRanges(node, []yamlLineRange{branchRange}) {
			continue
		}
		documentRange := audit.documentLineRange
		if documentRange.start > 0 && branchRange.start <= documentRange.start &&
			branchRange.end >= documentRange.end {
			continue
		}
		return true
	}
	return false
}

func yamlDocumentInsideTemplateBranch(traversal ...*yamlAuditTraversal) bool {
	if len(traversal) == 0 || traversal[0] == nil {
		return false
	}
	audit := traversal[0]
	documentRange := audit.documentLineRange
	if documentRange.start <= 0 || documentRange.end < documentRange.start {
		return false
	}
	for _, branchRange := range audit.templateBranchRanges {
		if branchRange.start <= documentRange.start && branchRange.end >= documentRange.end {
			return true
		}
	}
	return false
}

func yamlLineOverlapsTemplateBranch(line int, traversal ...*yamlAuditTraversal) bool {
	if line <= 0 {
		return false
	}
	return yamlNodeOverlapsTemplateBranch(&yaml.Node{Line: line}, traversal...)
}

func yamlNodeValue(node *yaml.Node, key string, traversal ...*yamlAuditTraversal) *yaml.Node {
	value, complete := yamlNodeValueWithMerges(node, key, maxRBACAuditYAMLMergeNodes)
	if !complete && len(traversal) > 0 && traversal[0] != nil {
		traversal[0].incomplete = true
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
	if depth > 32 {
		return nil, false
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	node = resolveYAMLNode(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, true
	}
	if lookup.active[node] {
		return nil, true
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
		if node.Content[i].Value != "<<" || node.Content[i].Tag != "!!merge" {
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

func yamlNodeHasTemplateMarker(node *yaml.Node, traversal *yamlAuditTraversal) bool {
	return traversal != nil && auditValueHasTemplateMarker(yamlNodeString(node), traversal.templateMarkers)
}

func auditValueHasTemplateMarker(value string, markers map[string]struct{}) bool {
	for marker := range markers {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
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

func yamlNodeStringsWithLines(node *yaml.Node, traversal ...*yamlAuditTraversal) ([]string, []int, []bool) {
	var values []string
	var lines []int
	var dynamic []bool
	for _, item := range yamlNodeSequence(node) {
		value := yamlNodeString(item)
		if value == "" {
			continue
		}
		values = append(values, value)
		useLine := yamlNodeLineFromAlias(node, item)
		lines = append(lines, useLine)
		isDynamic := false
		if len(traversal) > 0 && traversal[0] != nil {
			isDynamic = auditValueHasTemplateMarker(value, traversal[0].templateMarkers) ||
				yamlNodeOverlapsTemplateBranch(item, traversal...) ||
				yamlLineOverlapsTemplateBranch(useLine, traversal...)
		}
		dynamic = append(dynamic, isDynamic)
	}
	return values, lines, dynamic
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