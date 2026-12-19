package extractor

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	yamlv3 "gopkg.in/yaml.v3"
	"sigs.k8s.io/kustomize/api/krusty"
	kustomizetypes "sigs.k8s.io/kustomize/api/types"
	"sigs.k8s.io/kustomize/kyaml/filesys"
	"sigs.k8s.io/yaml"
)

var recognizedKustomizationFileNames = []string{"kustomization.yaml", "kustomization.yml", "Kustomization"}

// KustomizeBuildResult holds the rendered resources from a kustomize overlay.
type KustomizeBuildResult struct {
	Overlay   string                   `json:"overlay"`
	Resources []map[string]interface{} `json:"resources,omitempty"`
}

// DefaultPreferredOverlays lists overlay directory names in priority order.
// The first match wins. Includes both generic Kubernetes operator overlays
// and common platform-specific names. Configurable via ExtractOptions.OverlayPreference.
var DefaultPreferredOverlays = []string{
	"default",
	"production",
	"prod",
	"staging",
	"odh",
	"rhoai",
	"make-deploy",
}

// kustomizeBuildOverlays discovers and renders kustomize overlays in the repo.
// Returns rendered Kubernetes resources as parsed YAML documents.
// Falls back gracefully if no overlays are found or kustomize build fails.
func kustomizeBuildOverlays(repoPath string, overlayPrefs []string) []KustomizeBuildResult {
	overlayDirs := discoverOverlays(repoPath)
	if len(overlayDirs) == 0 {
		return nil
	}

	// Pick the best overlay to build
	overlayDir := pickOverlay(overlayDirs, overlayPrefs)
	if overlayDir == "" {
		return nil
	}

	result, err := buildOverlay(repoPath, overlayDir)
	if err != nil {
		log.Printf("warning: kustomize build failed for %s: %v", overlayDir, err)
		return nil
	}

	return []KustomizeBuildResult{*result}
}

// discoverOverlays finds directories containing kustomization.yaml under config/overlays/.
func discoverOverlays(repoPath string) []string {
	overlaysRoot := filepath.Join(repoPath, "config", "overlays")
	if _, err := os.Stat(overlaysRoot); err != nil {
		return nil
	}

	var dirs []string
	entries, err := os.ReadDir(overlaysRoot)
	if err != nil {
		return nil
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(overlaysRoot, entry.Name())
		// Skip symlinked directories to prevent path traversal
		if info, err := os.Lstat(dir); err != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		for _, name := range []string{"kustomization.yaml", "kustomization.yml", "Kustomization"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				dirs = append(dirs, dir)
				break
			}
		}
	}

	sort.Strings(dirs)
	return dirs
}

// pickOverlay selects the best overlay directory based on the preference list.
// Falls back to DefaultPreferredOverlays if prefs is nil/empty.
func pickOverlay(overlayDirs []string, prefs []string) string {
	if len(prefs) == 0 {
		prefs = DefaultPreferredOverlays
	}
	for _, pref := range prefs {
		for _, dir := range overlayDirs {
			if filepath.Base(dir) == pref {
				return dir
			}
		}
	}
	// Fallback: use the first one
	if len(overlayDirs) > 0 {
		return overlayDirs[0]
	}
	return ""
}

// buildOverlay runs kustomize build on the given overlay directory and returns
// parsed resources.
func buildOverlay(repoPath, overlayDir string) (*KustomizeBuildResult, error) {
	result, _, err := buildOverlayInternal(repoPath, overlayDir, false)
	return result, err
}

func buildOverlayInternal(repoPath, overlayDir string, captureOriginPaths bool) (*KustomizeBuildResult, []string, error) {
	absRepo, absErr := filepath.Abs(repoPath)
	if absErr != nil {
		return nil, nil, fmt.Errorf("kustomize build: cannot resolve repo path: %w", absErr)
	}
	resolvedRepo, resolveErr := filepath.EvalSymlinks(absRepo)
	if resolveErr != nil {
		resolvedRepo = absRepo
	}

	// Use boundedFS on all paths to prevent access outside the repo.
	boundedFS := &boundedFileSystem{
		inner:              filesys.MakeFsOnDisk(),
		root:               resolvedRepo,
		captureOriginPaths: captureOriginPaths,
	}
	opts := krusty.MakeDefaultOptions()
	k := krusty.MakeKustomizer(opts)
	resMap, err := k.Run(boundedFS, overlayDir)
	if err != nil {
		absOverlay, absErr := filepath.Abs(overlayDir)
		if absErr != nil {
			return nil, nil, fmt.Errorf("kustomize build: cannot resolve overlay path: %w", absErr)
		}
		resolvedOverlay, resolveErr := filepath.EvalSymlinks(absOverlay)
		if resolveErr != nil {
			resolvedOverlay = absOverlay
		}
		if resolvedOverlay != resolvedRepo && !strings.HasPrefix(resolvedOverlay, resolvedRepo+string(filepath.Separator)) {
			return nil, nil, fmt.Errorf("kustomize overlay %s is outside repo boundary", overlayDir)
		}
		opts.LoadRestrictions = 0
		k = krusty.MakeKustomizer(opts)
		resMap, err = k.Run(boundedFS, overlayDir)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("kustomize build: %w", err)
	}

	relOverlay, _ := filepath.Rel(repoPath, overlayDir)
	if relOverlay == "" {
		relOverlay = overlayDir
	}

	result := &KustomizeBuildResult{
		Overlay: relOverlay,
	}
	var resourceOriginPaths []string

	for _, res := range resMap.Resources() {
		originPath := ""
		if captureOriginPaths {
			origin, err := res.GetOrigin()
			if err != nil {
				return nil, nil, fmt.Errorf("kustomize build: cannot read resource origin: %w", err)
			}
			if origin != nil {
				originPath = origin.Path
			}
			if err := res.SetOrigin(nil); err != nil {
				return nil, nil, fmt.Errorf("kustomize build: cannot remove temporary resource origin: %w", err)
			}
		}
		yamlBytes, err := res.AsYAML()
		if err != nil {
			continue
		}
		var doc map[string]interface{}
		if err := yaml.Unmarshal(yamlBytes, &doc); err != nil {
			continue
		}
		result.Resources = append(result.Resources, doc)
		if captureOriginPaths {
			resourceOriginPaths = append(resourceOriginPaths, originPath)
		}
	}

	return result, resourceOriginPaths, nil
}

func buildOverlayLocalOnly(repoPath, overlayDir string) (*KustomizeBuildResult, error) {
	result, _, err := buildOverlayLocalOnlyWithOriginPaths(repoPath, overlayDir)
	return result, err
}

func buildOverlayLocalOnlyWithOriginPaths(repoPath, overlayDir string) (*KustomizeBuildResult, []string, error) {
	if err := validateLocalKustomizeTree(repoPath, overlayDir); err != nil {
		return nil, nil, err
	}
	return buildOverlayInternal(repoPath, overlayDir, true)
}

func validateLocalKustomizeTree(repoPath, overlayDir string) error {
	repoAbs, err := filepath.Abs(repoPath)
	if err != nil {
		return fmt.Errorf("cannot resolve kustomize repository path: %w", err)
	}
	repoRoot, err := filepath.EvalSymlinks(repoAbs)
	if err != nil {
		repoRoot = repoAbs
	}
	rootAbs, err := filepath.Abs(overlayDir)
	if err != nil {
		return fmt.Errorf("cannot resolve kustomize root: %w", err)
	}
	root, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return fmt.Errorf("cannot resolve kustomize root %q: %w", overlayDir, err)
	}
	if !pathWithinRoot(repoRoot, root) {
		return fmt.Errorf("kustomize root %q is outside the repository", overlayDir)
	}

	type localKustomizeVisit struct {
		directory     string
		pluginTree    bool
		referenceRoot string
	}
	visited := make(map[localKustomizeVisit]bool)
	var visit func(string, bool, string) error
	visit = func(directory string, pluginTree bool, pluginReferenceRoot string) error {
		resolvedDirectory, err := filepath.EvalSymlinks(directory)
		if err != nil {
			return fmt.Errorf("cannot resolve local kustomize directory %q: %w", directory, err)
		}
		if !pathWithinRoot(repoRoot, resolvedDirectory) {
			return fmt.Errorf("kustomize directory %q is outside the repository", directory)
		}
		referenceRoot := resolvedDirectory
		if pluginTree {
			referenceRoot = pluginReferenceRoot
		}
		visitKey := localKustomizeVisit{
			directory:     resolvedDirectory,
			pluginTree:    pluginTree,
			referenceRoot: referenceRoot,
		}
		if visited[visitKey] {
			return nil
		}
		visited[visitKey] = true

		kustomizationPath := kustomizationFile(resolvedDirectory)
		if kustomizationPath == "" {
			return fmt.Errorf("no kustomization file found in %q", resolvedDirectory)
		}
		resolvedKustomization, err := filepath.EvalSymlinks(kustomizationPath)
		if err != nil || !pathWithinRoot(repoRoot, resolvedKustomization) {
			return fmt.Errorf("kustomization file %q is not a local repository file", kustomizationPath)
		}
		info, err := os.Stat(resolvedKustomization)
		if err != nil || info.Size() > maxFileSize {
			return fmt.Errorf("kustomization file %q cannot be read within the audit size limit", kustomizationPath)
		}
		data, err := os.ReadFile(resolvedKustomization)
		if err != nil {
			return fmt.Errorf("cannot read kustomization file %q: %w", kustomizationPath, err)
		}
		var kustomization map[string]interface{}
		if err := yaml.Unmarshal(data, &kustomization); err != nil {
			return fmt.Errorf("cannot parse kustomization file %q: %w", kustomizationPath, err)
		}
		if hasKustomizeValues(kustomization["helmCharts"]) || hasKustomizeValues(kustomization["helmChartInflationGenerator"]) {
			return fmt.Errorf("helm chart inflation is not evaluated by the local-only RBAC audit")
		}

		bases, files := kustomizationPathReferences(kustomization)
		pluginReferences := make(map[string]bool)
		for _, field := range []string{"generators", "transformers", "validators"} {
			for _, reference := range kustomizeStringList(kustomization[field]) {
				if isInlineKustomizePluginReference(reference) {
					if err := validateLocalKustomizePluginConfig([]byte(reference), repoRoot, resolvedDirectory); err != nil {
						return fmt.Errorf("cannot inspect inline Kustomize plugin: %w", err)
					}
					continue
				}
				pluginReferences[reference] = true
			}
		}
		for _, reference := range bases {
			path, err := resolveLocalKustomizeReference(repoRoot, resolvedDirectory, reference)
			if err != nil {
				return err
			}
			info, err := os.Stat(path)
			if err != nil {
				return fmt.Errorf("kustomize resource %q cannot be read locally: %w", reference, err)
			}
			if info.IsDir() && kustomizationFile(path) != "" {
				childReferenceRoot := ""
				if pluginTree {
					childReferenceRoot = referenceRoot
				}
				if err := visit(path, pluginTree, childReferenceRoot); err != nil {
					return err
				}
			} else if pluginTree {
				if err := validateLocalKustomizePluginFile(path, repoRoot, referenceRoot); err != nil {
					return fmt.Errorf("cannot inspect local Kustomize plugin resource %q: %w", reference, err)
				}
			}
		}
		for _, reference := range files {
			path, err := resolveLocalKustomizeReference(repoRoot, resolvedDirectory, reference)
			if err != nil {
				return err
			}
			if pluginReferences[reference] {
				info, err := os.Stat(path)
				if err != nil {
					return fmt.Errorf("kustomize plugin %q cannot be read locally: %w", reference, err)
				}
				if info.IsDir() {
					if err := visit(path, true, resolvedDirectory); err != nil {
						return err
					}
					continue
				}
				if err := validateLocalKustomizePluginFile(path, repoRoot, resolvedDirectory); err != nil {
					return fmt.Errorf("cannot inspect local Kustomize plugin %q: %w", reference, err)
				}
			}
		}
		return nil
	}
	return visit(root, false, "")
}

func kustomizationPathReferences(kustomization map[string]interface{}) ([]string, []string) {
	bases := append([]string{}, kustomizeStringList(kustomization["resources"])...)
	bases = append(bases, kustomizeStringList(kustomization["bases"])...)
	bases = append(bases, kustomizeStringList(kustomization["components"])...)

	files := append([]string{}, kustomizeStringList(kustomization["crds"])...)
	files = append(files, kustomizeStringList(kustomization["configurations"])...)
	for _, field := range []string{"generators", "transformers", "validators"} {
		for _, reference := range kustomizeStringList(kustomization[field]) {
			if !isInlineKustomizePluginReference(reference) {
				files = append(files, reference)
			}
		}
	}
	if openAPI := kustomizeMap(kustomization["openapi"]); openAPI != nil {
		files = append(files, kustomizeString(openAPI["path"]))
	}
	for _, patch := range kustomizeStringList(kustomization["patchesStrategicMerge"]) {
		if !isInlineStrategicMergePatch(patch) {
			files = append(files, patch)
		}
	}
	for _, patch := range kustomizeObjectList(kustomization["patchesJson6902"]) {
		files = append(files, kustomizeString(patch["path"]))
	}
	for _, patch := range kustomizeObjectList(kustomization["patches"]) {
		files = append(files, kustomizeString(patch["path"]))
	}
	for _, replacement := range kustomizeObjectList(kustomization["replacements"]) {
		files = append(files, kustomizeString(replacement["path"]))
	}
	for _, generator := range kustomizeObjectList(kustomization["configMapGenerator"]) {
		files = append(files, kustomizeString(generator["env"]))
		files = append(files, kustomizeStringList(generator["envs"])...)
		for _, source := range kustomizeStringList(generator["files"]) {
			files = append(files, kustomizeFileSourcePath(source))
		}
	}
	for _, generator := range kustomizeObjectList(kustomization["secretGenerator"]) {
		files = append(files, kustomizeString(generator["env"]))
		files = append(files, kustomizeStringList(generator["envs"])...)
		for _, source := range kustomizeStringList(generator["files"]) {
			files = append(files, kustomizeFileSourcePath(source))
		}
	}
	return nonEmptyKustomizePaths(bases), nonEmptyKustomizePaths(files)
}

func isInlineStrategicMergePatch(patch string) bool {
	var document map[string]interface{}
	if err := yaml.Unmarshal([]byte(patch), &document); err != nil {
		return false
	}
	if _, ok := document["kind"].(string); !ok {
		return false
	}
	metadata := kustomizeMap(document["metadata"])
	if metadata == nil {
		return false
	}
	name, ok := metadata["name"].(string)
	return ok && name != ""
}

func kustomizeString(value interface{}) string {
	text, _ := value.(string)
	return text
}

func kustomizeStringList(value interface{}) []string {
	switch values := value.(type) {
	case string:
		if values != "" {
			return []string{values}
		}
	case []string:
		return values
	case []interface{}:
		var paths []string
		for _, value := range values {
			if path, ok := value.(string); ok && path != "" {
				paths = append(paths, path)
			}
		}
		return paths
	}
	return nil
}

func kustomizeMap(value interface{}) map[string]interface{} {
	object, _ := value.(map[string]interface{})
	return object
}

func kustomizeObjectList(value interface{}) []map[string]interface{} {
	values, _ := value.([]interface{})
	var objects []map[string]interface{}
	for _, value := range values {
		if object := kustomizeMap(value); object != nil {
			objects = append(objects, object)
		}
	}
	return objects
}

func hasKustomizeValues(value interface{}) bool {
	switch values := value.(type) {
	case nil:
		return false
	case []interface{}:
		return len(values) > 0
	case []string:
		return len(values) > 0
	default:
		return true
	}
}

func kustomizeFileSourcePath(source string) string {
	if separator := strings.IndexByte(source, '='); separator >= 0 {
		return source[separator+1:]
	}
	return source
}

func validateLocalKustomizePluginFile(path, repoRoot, overlayRoot string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("cannot read plugin configuration: %w", err)
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxFileSize)+1))
	closeErr := file.Close()
	if err != nil {
		return fmt.Errorf("cannot read plugin configuration: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("cannot close plugin configuration: %w", closeErr)
	}
	return validateLocalKustomizePluginConfig(data, repoRoot, overlayRoot)
}

func validateLocalKustomizePluginConfig(data []byte, repoRoot, overlayRoot string) error {
	if len(data) > maxFileSize {
		return errors.New("plugin configuration cannot be read within the audit size limit")
	}
	decoder := yamlv3.NewDecoder(strings.NewReader(string(data)))
	for {
		var document map[string]interface{}
		if err := decoder.Decode(&document); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("cannot parse plugin configuration: %w", err)
		}
		if document == nil {
			continue
		}
		if kind, _ := document["kind"].(string); kind == "HelmChartInflationGenerator" {
			return errors.New("helm chart inflation is not evaluated by the local-only RBAC audit")
		}
		if kustomizePluginHasRemoteFileReference(document) {
			return errors.New("plugin configuration has remote or uninspectable Kustomize file references")
		}
		if err := validateLocalKustomizePluginPathReferences(document, repoRoot, overlayRoot); err != nil {
			return err
		}
	}
}

func isInlineKustomizePluginReference(reference string) bool {
	var document map[string]interface{}
	if err := yamlv3.Unmarshal([]byte(reference), &document); err != nil {
		return false
	}
	apiVersion, hasAPIVersion := document["apiVersion"].(string)
	kind, hasKind := document["kind"].(string)
	return hasAPIVersion && apiVersion != "" && hasKind && kind != ""
}

func validateLocalKustomizePluginPathReferences(value interface{}, repoRoot, overlayRoot string) error {
	remaining := maxRBACAuditYAMLNodes
	return validateLocalKustomizePluginPathReferencesWithinBounds(value, repoRoot, overlayRoot, 0, &remaining)
}

func validateLocalKustomizePluginPathReferencesWithinBounds(
	value interface{}, repoRoot, overlayRoot string, depth int, remaining *int,
) error {
	if depth > 32 || *remaining <= 0 {
		return errors.New("plugin path references exceed the local audit traversal bound")
	}
	*remaining = *remaining - 1
	switch current := value.(type) {
	case map[string]interface{}:
		for key, nested := range current {
			if isKustomizePluginPathField(key) {
				if err := validateLocalKustomizePluginPathValue(key, nested, repoRoot, overlayRoot); err != nil {
					return err
				}
			}
			if err := validateLocalKustomizePluginPathReferencesWithinBounds(
				nested, repoRoot, overlayRoot, depth+1, remaining,
			); err != nil {
				return err
			}
		}
	case map[interface{}]interface{}:
		for key, nested := range current {
			name, ok := key.(string)
			if ok && isKustomizePluginPathField(name) {
				if err := validateLocalKustomizePluginPathValue(name, nested, repoRoot, overlayRoot); err != nil {
					return err
				}
			}
			if err := validateLocalKustomizePluginPathReferencesWithinBounds(
				nested, repoRoot, overlayRoot, depth+1, remaining,
			); err != nil {
				return err
			}
		}
	case []interface{}:
		for _, nested := range current {
			if err := validateLocalKustomizePluginPathReferencesWithinBounds(
				nested, repoRoot, overlayRoot, depth+1, remaining,
			); err != nil {
				return err
			}
		}
	case []string:
		if *remaining < len(current) {
			return errors.New("plugin path references exceed the local audit traversal bound")
		}
		*remaining = *remaining - len(current)
	}
	return nil
}

func validateLocalKustomizePluginPathValue(field string, value interface{}, repoRoot, overlayRoot string) error {
	switch current := value.(type) {
	case string:
		path := strings.TrimSpace(current)
		if strings.EqualFold(field, "files") {
			path = kustomizeFileSourcePath(path)
		}
		if path == "" {
			return nil
		}
		if isRemoteKustomizeReference(path) {
			return errors.New("plugin configuration has remote Kustomize file references")
		}
		if _, err := resolveLocalKustomizeReference(repoRoot, overlayRoot, path); err != nil {
			return fmt.Errorf("plugin file reference %q: %w", path, err)
		}
	case []string:
		for _, entry := range current {
			if err := validateLocalKustomizePluginPathValue(field, entry, repoRoot, overlayRoot); err != nil {
				return err
			}
		}
	case []interface{}:
		for _, entry := range current {
			if err := validateLocalKustomizePluginPathValue(field, entry, repoRoot, overlayRoot); err != nil {
				return err
			}
		}
	case nil:
		return nil
	default:
		return errors.New("plugin path reference cannot be inspected")
	}
	return nil
}

func kustomizePluginHasRemoteFileReference(value interface{}) bool {
	remaining := maxRBACAuditYAMLNodes
	return kustomizePluginHasRemoteFileReferenceWithinBounds(value, 0, &remaining)
}

func kustomizePluginHasRemoteFileReferenceWithinBounds(value interface{}, depth int, remaining *int) bool {
	if depth > 32 || *remaining <= 0 {
		return true
	}
	*remaining = *remaining - 1
	switch current := value.(type) {
	case map[string]interface{}:
		for key, nested := range current {
			if isKustomizePluginPathField(key) && kustomizePluginPathValueIsRemote(key, nested) {
				return true
			}
			if kustomizePluginHasRemoteFileReferenceWithinBounds(nested, depth+1, remaining) {
				return true
			}
		}
	case map[interface{}]interface{}:
		for key, nested := range current {
			name, ok := key.(string)
			if ok && isKustomizePluginPathField(name) && kustomizePluginPathValueIsRemote(name, nested) {
				return true
			}
			if kustomizePluginHasRemoteFileReferenceWithinBounds(nested, depth+1, remaining) {
				return true
			}
		}
	case []interface{}:
		for _, nested := range current {
			if kustomizePluginHasRemoteFileReferenceWithinBounds(nested, depth+1, remaining) {
				return true
			}
		}
	case []string:
		if *remaining < len(current) {
			return true
		}
		*remaining = *remaining - len(current)
	}
	return false
}

func isKustomizePluginPathField(field string) bool {
	switch strings.ToLower(field) {
	case "path", "paths", "targetfilepath", "valuesfile", "additionalvaluesfiles", "files", "env", "envs":
		return true
	default:
		return false
	}
}

func kustomizePluginPathValueIsRemote(field string, value interface{}) bool {
	switch current := value.(type) {
	case string:
		if strings.EqualFold(field, "files") {
			current = kustomizeFileSourcePath(current)
		}
		return isRemoteKustomizeReference(strings.TrimSpace(current))
	case []string:
		for _, entry := range current {
			if kustomizePluginPathValueIsRemote(field, entry) {
				return true
			}
		}
	case []interface{}:
		for _, entry := range current {
			if kustomizePluginPathValueIsRemote(field, entry) {
				return true
			}
		}
	}
	return false
}

func nonEmptyKustomizePaths(paths []string) []string {
	filtered := paths[:0]
	for _, path := range paths {
		if path != "" {
			filtered = append(filtered, path)
		}
	}
	return filtered
}

func resolveLocalKustomizeReference(repoRoot, directory, reference string) (string, error) {
	if isRemoteKustomizeReference(reference) {
		return "", errors.New("remote Kustomize references are not evaluated by the local-only RBAC audit")
	}
	path := filepath.FromSlash(reference)
	if !filepath.IsAbs(path) {
		path = filepath.Join(directory, path)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("cannot resolve kustomize reference %q: %w", reference, err)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("kustomize reference %q is not available locally: %w", reference, err)
	}
	if !pathWithinRoot(repoRoot, resolved) {
		return "", fmt.Errorf("kustomize reference %q is outside the repository", reference)
	}
	return resolved, nil
}

func isRemoteKustomizeReference(reference string) bool {
	if reference == "" || filepath.IsAbs(reference) {
		return false
	}
	normalized := strings.ToLower(reference)
	parsed, err := url.Parse(reference)
	if err == nil && parsed.Scheme != "" {
		return true
	}
	if (strings.Contains(reference, "@") && strings.Contains(reference, ":") &&
		strings.IndexByte(reference, '@') < strings.IndexByte(reference, ':')) ||
		strings.Contains(normalized, "?ref=") ||
		strings.Contains(normalized, "?version=") {
		return true
	}
	if strings.HasPrefix(reference, "./") || strings.HasPrefix(reference, "../") {
		return false
	}
	first := strings.SplitN(normalized, "/", 2)[0]
	switch first {
	case "github.com", "gitlab.com", "bitbucket.org":
		return true
	}
	for _, segment := range strings.Split(normalized, "/") {
		if strings.HasSuffix(segment, ".git") {
			return true
		}
	}
	return false
}

func pathWithinRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// mergeKustomizeResources takes rendered kustomize resources and merges them
// into the architecture extraction. For each resource type we support
// (Service, Deployment, NetworkPolicy, Webhook configs), rendered versions
// replace or supplement raw-scanned versions.
//
// After merging, raw-scanned resources that are clearly patches (multiple entries
// with the same name from different files) are deduplicated: if a kustomize-rendered
// version exists, all raw versions with matching names are removed.
func mergeKustomizeResources(arch *ComponentArchitecture, results []KustomizeBuildResult) {
	if len(results) == 0 {
		return
	}

	var renderedServiceNames []string
	var renderedDeploymentNames []string
	var renderedNPNames []string
	var renderedWebhookNames []string

	for _, result := range results {
		source := fmt.Sprintf("kustomize:%s", result.Overlay)

		for _, doc := range result.Resources {
			kind, _ := doc["kind"].(string)
			switch kind {
			case "Service":
				if svc := parseRenderedService(doc, source); svc != nil {
					arch.Services = mergeService(arch.Services, *svc)
					renderedServiceNames = append(renderedServiceNames, svc.Name)
				}
			case "Deployment", "StatefulSet":
				if dep := parseRenderedDeployment(doc, source); dep != nil {
					arch.Deployments = mergeDeployment(arch.Deployments, *dep)
					renderedDeploymentNames = append(renderedDeploymentNames, dep.Name)
				}
			case "NetworkPolicy":
				if np := parseRenderedNetworkPolicy(doc, source); np != nil {
					arch.NetworkPolicies = mergeNetworkPolicy(arch.NetworkPolicies, *np)
					renderedNPNames = append(renderedNPNames, np.Name)
				}
			case "ValidatingWebhookConfiguration":
				mergeRenderedWebhooks(arch, doc, "validating", source)
				renderedWebhookNames = append(renderedWebhookNames, collectWebhookNames(doc)...)
			case "MutatingWebhookConfiguration":
				mergeRenderedWebhooks(arch, doc, "mutating", source)
				renderedWebhookNames = append(renderedWebhookNames, collectWebhookNames(doc)...)
			case "PodDisruptionBudget":
				if pdb := parseRenderedPDB(doc, source); pdb != nil {
					arch.PodDisruptionBudgets = mergePDB(arch.PodDisruptionBudgets, *pdb)
				}
			case "HorizontalPodAutoscaler":
				if hpa := parseRenderedHPA(doc, source); hpa != nil {
					arch.HorizontalPodAutoscalers = mergeHPA(arch.HorizontalPodAutoscalers, *hpa)
				}
			}
		}
	}

	// Remove raw-scanned duplicates that are superseded by kustomize-rendered versions
	arch.Services = deduplicateByRendered(arch.Services, renderedServiceNames,
		func(s Service) string { return s.Name },
		func(s Service) bool { return isKustomizeSource(s.Source) })
	arch.Deployments = deduplicateByRendered(arch.Deployments, renderedDeploymentNames,
		func(d Deployment) string { return d.Name },
		func(d Deployment) bool { return isKustomizeSource(d.Source) })
	arch.NetworkPolicies = deduplicateByRendered(arch.NetworkPolicies, renderedNPNames,
		func(np NetworkPolicy) string { return np.Name },
		func(np NetworkPolicy) bool { return isKustomizeSource(np.Source) })

	// Deduplicate webhooks: kustomize-rendered versions (with full rules) supersede
	// Go-source-scanned versions (which lack rules/operations).
	if len(renderedWebhookNames) > 0 {
		arch.Webhooks = deduplicateByRendered(arch.Webhooks, renderedWebhookNames,
			func(wh WebhookConfig) string { return wh.Name },
			func(wh WebhookConfig) bool {
				for _, s := range wh.Sources {
					if s.Type == "kustomize_overlay" {
						return true
					}
				}
				return false
			})
	}
}

// isKustomizeSource checks if a source string indicates a kustomize-rendered resource.
func isKustomizeSource(source string) bool {
	return len(source) >= 10 && source[:10] == "kustomize:"
}

// deduplicateByRendered removes raw-scanned items whose names match (via namesMatch)
// any kustomize-rendered name. Keeps all kustomize-rendered items and any raw items
// that have no rendered equivalent.
func deduplicateByRendered[T any](items []T, renderedNames []string, getName func(T) string, isRendered func(T) bool) []T {
	if len(renderedNames) == 0 {
		return items
	}
	var result []T
	for _, item := range items {
		if isRendered(item) {
			result = append(result, item)
			continue
		}
		// Check if this raw item is superseded by a rendered one
		name := getName(item)
		superseded := false
		for _, rn := range renderedNames {
			if namesMatch(name, rn) {
				superseded = true
				break
			}
		}
		if !superseded {
			result = append(result, item)
		}
	}
	return result
}

// parseRenderedService converts a rendered Kubernetes Service document into our Service type.
func parseRenderedService(doc map[string]interface{}, source string) *Service {
	metadata, _ := doc["metadata"].(map[string]interface{})
	if metadata == nil {
		return nil
	}
	name, _ := metadata["name"].(string)
	if name == "" {
		return nil
	}

	spec, _ := doc["spec"].(map[string]interface{})
	if spec == nil {
		spec = map[string]interface{}{}
	}

	rawPorts, _ := spec["ports"].([]interface{})
	var ports []ServicePort
	for _, p := range rawPorts {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		portName, _ := pm["name"].(string)
		protocol, _ := pm["protocol"].(string)
		if protocol == "" {
			protocol = "TCP"
		}
		portVal := pm["port"]
		if portVal == nil {
			portVal = 0
		}
		targetPortVal := pm["targetPort"]
		if targetPortVal == nil {
			targetPortVal = 0
		}
		ports = append(ports, ServicePort{
			Name:       portName,
			Port:       portVal,
			TargetPort: targetPortVal,
			Protocol:   protocol,
		})
	}
	if ports == nil {
		ports = []ServicePort{}
	}

	selector, _ := spec["selector"].(map[string]interface{})
	if selector == nil {
		selector = map[string]interface{}{}
	}

	svcType, _ := spec["type"].(string)
	if svcType == "" {
		svcType = "ClusterIP"
	}

	return &Service{
		Name:     name,
		Source:   source,
		Type:     svcType,
		Ports:    ports,
		Selector: selector,
	}
}

// parseRenderedDeployment converts a rendered Deployment/StatefulSet into our Deployment type.
func parseRenderedDeployment(doc map[string]interface{}, source string) *Deployment {
	metadata, _ := doc["metadata"].(map[string]interface{})
	if metadata == nil {
		return nil
	}
	name, _ := metadata["name"].(string)
	kind, _ := doc["kind"].(string)
	if name == "" {
		return nil
	}

	spec, _ := doc["spec"].(map[string]interface{})
	if spec == nil {
		return nil
	}

	dep := &Deployment{
		Name:   name,
		Kind:   kind,
		Source: source,
	}

	if replicas, ok := spec["replicas"]; ok {
		dep.Replicas = replicas
	}

	// Extract pod template
	template, _ := spec["template"].(map[string]interface{})
	if template == nil {
		return dep
	}
	podSpec, _ := template["spec"].(map[string]interface{})
	if podSpec == nil {
		return dep
	}

	if sa, ok := podSpec["serviceAccountName"].(string); ok {
		dep.ServiceAccount = sa
	}
	if autoMount, ok := podSpec["automountServiceAccountToken"]; ok {
		dep.AutomountServiceAccountToken = autoMount
	}

	volumes := toSliceOfMaps(podSpec["volumes"])

	rawContainers, _ := podSpec["containers"].([]interface{})
	for _, c := range rawContainers {
		cm, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		container := parseContainerSpec(cm, volumes)
		dep.Containers = append(dep.Containers, container)
	}

	rawInitContainers, _ := podSpec["initContainers"].([]interface{})
	for _, c := range rawInitContainers {
		cm, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		container := parseContainerSpec(cm, volumes)
		dep.InitContainers = append(dep.InitContainers, container)
	}

	return dep
}

// parseContainerSpec extracts container details from a container map.
func parseContainerSpec(cm map[string]interface{}, volumes []map[string]interface{}) Container {
	container := Container{}
	container.Name, _ = cm["name"].(string)
	container.Image, _ = cm["image"].(string)

	// Ports
	if rawPorts, ok := cm["ports"].([]interface{}); ok {
		for _, p := range rawPorts {
			if pm, ok := p.(map[string]interface{}); ok {
				cp := ContainerPort{}
				cp.Name, _ = pm["name"].(string)
				if v, ok := pm["containerPort"].(float64); ok {
					cp.ContainerPort = int(v)
				} else if v, ok := pm["containerPort"].(int64); ok {
					cp.ContainerPort = int(v)
				}
				cp.Protocol, _ = pm["protocol"].(string)
				container.Ports = append(container.Ports, cp)
			}
		}
	}

	// Security context
	if sc, ok := cm["securityContext"].(map[string]interface{}); ok {
		container.SecurityContext = sc
	}

	// Resources (normalize to always have requests/limits keys)
	if res, ok := cm["resources"].(map[string]interface{}); ok {
		requests, _ := res["requests"].(map[string]interface{})
		if requests == nil {
			requests = map[string]interface{}{}
		}
		limits, _ := res["limits"].(map[string]interface{})
		if limits == nil {
			limits = map[string]interface{}{}
		}
		container.Resources = map[string]interface{}{
			"requests": requests,
			"limits":   limits,
		}
	} else {
		container.Resources = map[string]interface{}{
			"requests": map[string]interface{}{},
			"limits":   map[string]interface{}{},
		}
	}

	// Environment variables
	if envList, ok := cm["env"].([]interface{}); ok {
		envVars := make(map[string]string)
		for _, e := range envList {
			if em, ok := e.(map[string]interface{}); ok {
				name, _ := em["name"].(string)
				value, _ := em["value"].(string)
				if name != "" {
					if value != "" {
						envVars[name] = value
					}
					// Check secretKeyRef
					if vf, ok := em["valueFrom"].(map[string]interface{}); ok {
						if skr, ok := vf["secretKeyRef"].(map[string]interface{}); ok {
							secretName, _ := skr["name"].(string)
							container.EnvFromSecrets = appendUnique(container.EnvFromSecrets, secretName)
						}
						if cmr, ok := vf["configMapKeyRef"].(map[string]interface{}); ok {
							cmName, _ := cmr["name"].(string)
							container.EnvFromConfigmaps = appendUnique(container.EnvFromConfigmaps, cmName)
						}
					}
				}
			}
		}
		if len(envVars) > 0 {
			container.EnvVars = envVars
		}
	}

	// Volume mounts
	container.VolumeMounts = extractVolumeMounts(cm, volumes)

	// Probes
	container.LivenessProbe = parseProbe(cm, "livenessProbe")
	container.ReadinessProbe = parseProbe(cm, "readinessProbe")
	container.StartupProbe = parseProbe(cm, "startupProbe")

	container.Issues = assessContainerIssues(container)
	return container
}

// parseProbe extracts probe info from a container map.
func parseProbe(cm map[string]interface{}, key string) *ProbeInfo {
	probe, ok := cm[key].(map[string]interface{})
	if !ok {
		return nil
	}
	info := &ProbeInfo{}
	if hp, ok := probe["httpGet"].(map[string]interface{}); ok {
		info.Type = "httpGet"
		info.Path, _ = hp["path"].(string)
		info.Port = hp["port"]
	} else if tp, ok := probe["tcpSocket"].(map[string]interface{}); ok {
		info.Type = "tcpSocket"
		info.Port = tp["port"]
	} else if _, ok := probe["exec"].(map[string]interface{}); ok {
		info.Type = "exec"
	} else if gp, ok := probe["grpc"].(map[string]interface{}); ok {
		info.Type = "grpc"
		info.Port = gp["port"]
	}
	return info
}

// parseRenderedNetworkPolicy converts a rendered NetworkPolicy into our type.
func parseRenderedNetworkPolicy(doc map[string]interface{}, source string) *NetworkPolicy {
	np := parseNetworkPolicyDoc(doc, "", "")
	if np == nil {
		return nil
	}
	np.Source = source
	return np
}

// mergeRenderedWebhooks extracts webhook configurations from rendered webhook docs.
func mergeRenderedWebhooks(arch *ComponentArchitecture, doc map[string]interface{}, whType, source string) {
	metadata, _ := doc["metadata"].(map[string]interface{})
	if metadata == nil {
		return
	}
	configName, _ := metadata["name"].(string)

	webhooks, _ := doc["webhooks"].([]interface{})
	for _, wh := range webhooks {
		whMap, ok := wh.(map[string]interface{})
		if !ok {
			continue
		}

		name, _ := whMap["name"].(string)
		failurePolicy, _ := whMap["failurePolicy"].(string)

		var serviceRef, path string
		if cs, ok := whMap["clientConfig"].(map[string]interface{}); ok {
			if svc, ok := cs["service"].(map[string]interface{}); ok {
				svcName, _ := svc["name"].(string)
				svcNs, _ := svc["namespace"].(string)
				if svcNs != "" {
					serviceRef = svcNs + "/" + svcName
				} else {
					serviceRef = svcName
				}
				path, _ = svc["path"].(string)
			}
		}

		var rules []WebhookRule
		if rawRules, ok := whMap["rules"].([]interface{}); ok {
			for _, r := range rawRules {
				rm, ok := r.(map[string]interface{})
				if !ok {
					continue
				}
				rules = append(rules, WebhookRule{
					APIGroups:   toStringSlice(rm["apiGroups"]),
					APIVersions: toStringSlice(rm["apiVersions"]),
					Resources:   toStringSlice(rm["resources"]),
					Operations:  toStringSlice(rm["operations"]),
				})
			}
		}

		overlayName := ""
		if strings.HasPrefix(source, "kustomize:") {
			overlayName = strings.TrimPrefix(source, "kustomize:")
		}

		wc := WebhookConfig{
			Name:          name,
			Type:          whType,
			ServiceRef:    serviceRef,
			Path:          path,
			FailurePolicy: failurePolicy,
			Rules:         rules,
			Sources:       []SourceRef{{Type: "kustomize_overlay", File: fmt.Sprintf("%s (%s)", source, configName)}},
		}
		if overlayName != "" {
			wc.Overlays = []string{overlayName}
		}

		arch.Webhooks = mergeWebhook(arch.Webhooks, wc)
	}
}

// mergeService adds or replaces a service by name. Kustomize-rendered versions
// take precedence over raw-scanned ones. Also handles kustomize namePrefix by
// checking if the rendered name contains the raw name as a suffix.
func mergeService(existing []Service, rendered Service) []Service {
	for i, s := range existing {
		if namesMatch(s.Name, rendered.Name) {
			existing[i] = rendered
			return existing
		}
	}
	return append(existing, rendered)
}

// mergeDeployment adds or replaces a deployment by name.
func mergeDeployment(existing []Deployment, rendered Deployment) []Deployment {
	for i, d := range existing {
		if namesMatch(d.Name, rendered.Name) {
			existing[i] = rendered
			return existing
		}
	}
	return append(existing, rendered)
}

// mergeNetworkPolicy adds or replaces a network policy by name.
func mergeNetworkPolicy(existing []NetworkPolicy, rendered NetworkPolicy) []NetworkPolicy {
	for i, np := range existing {
		if namesMatch(np.Name, rendered.Name) {
			existing[i] = rendered
			return existing
		}
	}
	return append(existing, rendered)
}

// mergeWebhook adds or replaces a webhook config by name.
// Preserves sources from both raw and rendered versions.
func mergeWebhook(existing []WebhookConfig, rendered WebhookConfig) []WebhookConfig {
	for i, wh := range existing {
		if wh.Name == rendered.Name {
			// Merge sources with dedup
			merged := make([]SourceRef, 0, len(wh.Sources)+len(rendered.Sources))
			merged = append(merged, wh.Sources...)
			for _, s := range rendered.Sources {
				dup := false
				for _, existing := range merged {
					if existing.Type == s.Type && existing.File == s.File {
						dup = true
						break
					}
				}
				if !dup {
					merged = append(merged, s)
				}
			}
			rendered.Sources = merged
			if len(rendered.Overlays) == 0 {
				rendered.Overlays = wh.Overlays
			} else if len(wh.Overlays) > 0 {
				rendered.Overlays = append(wh.Overlays, rendered.Overlays...)
			}
			existing[i] = rendered
			return existing
		}
	}
	return append(existing, rendered)
}

// namesMatch checks if two resource names refer to the same resource,
// accounting for kustomize namePrefix and nameSuffix transforms.
// e.g. "webhook-service" matches "model-registry-operator-webhook-service" (prefix)
// e.g. "controller-manager" matches "controller-manager-metrics" (suffix)
func namesMatch(rawName, kustomizeName string) bool {
	if rawName == kustomizeName {
		return true
	}
	// Check if kustomize name is a prefixed version of the raw name
	if hasSeparatedAffix(kustomizeName, rawName) {
		return true
	}
	// Check if kustomize name is a suffixed version of the raw name
	if hasSeparatedAffix(rawName, kustomizeName) {
		return true
	}
	return false
}

// hasSeparatedAffix checks if longer contains shorter as a prefix or suffix
// separated by '-'.
func hasSeparatedAffix(longer, shorter string) bool {
	if len(longer) <= len(shorter) {
		return false
	}
	// Check suffix: longer ends with shorter, preceded by '-'
	if strings.HasSuffix(longer, shorter) {
		prefix := longer[:len(longer)-len(shorter)]
		if len(prefix) > 0 && prefix[len(prefix)-1] == '-' {
			return true
		}
	}
	// Check prefix: longer starts with shorter, followed by '-'
	if strings.HasPrefix(longer, shorter) {
		suffix := longer[len(shorter):]
		if len(suffix) > 0 && suffix[0] == '-' {
			return true
		}
	}
	return false
}

// collectWebhookNames extracts individual webhook names from a webhook configuration document.
func collectWebhookNames(doc map[string]interface{}) []string {
	webhooks, _ := doc["webhooks"].([]interface{})
	var names []string
	for _, wh := range webhooks {
		if whMap, ok := wh.(map[string]interface{}); ok {
			if name, ok := whMap["name"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names
}

// appendUnique appends a string to a slice only if not already present.
func appendUnique(slice []string, s string) []string {
	if s == "" {
		return slice
	}
	for _, existing := range slice {
		if existing == s {
			return slice
		}
	}
	return append(slice, s)
}

// boundedFileSystem wraps a filesys.FileSystem and rejects access outside root.
type boundedFileSystem struct {
	inner              filesys.FileSystem
	root               string
	captureOriginPaths bool
}

func (b *boundedFileSystem) checkBound(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("path traversal blocked: cannot resolve %s", path)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		if os.IsNotExist(err) {
			resolved = filepath.Clean(abs)
		} else {
			return fmt.Errorf("path traversal blocked: cannot resolve symlinks for %s: %w", path, err)
		}
	}
	rootWithSep := b.root + string(filepath.Separator)
	if resolved != b.root && !strings.HasPrefix(resolved, rootWithSep) {
		return fmt.Errorf("path traversal blocked: %s resolves to %s (outside %s)", path, resolved, b.root)
	}
	return nil
}

func (b *boundedFileSystem) Create(path string) (filesys.File, error) {
	return nil, fmt.Errorf("write operations blocked on bounded filesystem")
}

func (b *boundedFileSystem) Mkdir(path string) error {
	return fmt.Errorf("write operations blocked on bounded filesystem")
}

func (b *boundedFileSystem) MkdirAll(path string) error {
	return fmt.Errorf("write operations blocked on bounded filesystem")
}

func (b *boundedFileSystem) RemoveAll(path string) error {
	return fmt.Errorf("write operations blocked on bounded filesystem")
}

func (b *boundedFileSystem) Open(path string) (filesys.File, error) {
	if err := b.checkBound(path); err != nil {
		return nil, err
	}
	return b.inner.Open(path)
}

func (b *boundedFileSystem) IsDir(path string) bool {
	if err := b.checkBound(path); err != nil {
		return false
	}
	return b.inner.IsDir(path)
}

func (b *boundedFileSystem) ReadDir(path string) ([]string, error) {
	if err := b.checkBound(path); err != nil {
		return nil, err
	}
	return b.inner.ReadDir(path)
}

func (b *boundedFileSystem) CleanedAbs(path string) (filesys.ConfirmedDir, string, error) {
	dir, file, err := b.inner.CleanedAbs(path)
	if err != nil {
		return dir, file, err
	}
	dirStr := string(dir)
	if resolved, resolveErr := filepath.EvalSymlinks(dirStr); resolveErr == nil {
		dirStr = resolved
	}
	rootWithSep := b.root + string(filepath.Separator)
	if dirStr != b.root && !strings.HasPrefix(dirStr, rootWithSep) {
		return "", "", fmt.Errorf("path traversal blocked: %s resolves outside %s", path, b.root)
	}
	return dir, file, nil
}

func (b *boundedFileSystem) Exists(path string) bool {
	if err := b.checkBound(path); err != nil {
		return false
	}
	return b.inner.Exists(path)
}

func (b *boundedFileSystem) Glob(pattern string) ([]string, error) {
	if err := b.checkBound(filepath.Dir(pattern)); err != nil {
		return nil, nil
	}
	results, err := b.inner.Glob(pattern)
	if err != nil {
		return nil, err
	}
	var filtered []string
	for _, r := range results {
		if err := b.checkBound(r); err == nil {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

func (b *boundedFileSystem) ReadFile(path string) ([]byte, error) {
	if err := b.checkBound(path); err != nil {
		return nil, err
	}
	data, err := b.inner.ReadFile(path)
	if err != nil || !b.captureOriginPaths || !isKustomizationFileName(filepath.Base(path)) {
		return data, err
	}
	return addKustomizeOriginAnnotations(data)
}

func isKustomizationFileName(name string) bool {
	for _, recognized := range recognizedKustomizationFileNames {
		if name == recognized {
			return true
		}
	}
	return false
}

func addKustomizeOriginAnnotations(data []byte) ([]byte, error) {
	const buildMetadataField = "buildMetadata"
	var document yamlv3.Node
	if err := yamlv3.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("cannot parse Kustomize configuration for origin tracking: %w", err)
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yamlv3.MappingNode {
		return nil, errors.New("kustomize configuration for origin tracking must be a single mapping")
	}
	mapping := document.Content[0]
	metadataIndex := -1
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == buildMetadataField {
			metadataIndex = index + 1
			break
		}
	}
	metadata, complete := yamlNodeValueWithMerges(mapping, buildMetadataField, maxRBACAuditYAMLMergeNodes)
	if !complete {
		return nil, errors.New("kustomize buildMetadata could not be resolved")
	}
	metadata = resolveYAMLNode(metadata)
	if metadataIndex == -1 {
		if metadata == nil || (metadata.Kind == yamlv3.ScalarNode && metadata.Tag == "!!null") {
			metadata = &yamlv3.Node{Kind: yamlv3.SequenceNode, Tag: "!!seq"}
			mapping.Content = append(mapping.Content,
				&yamlv3.Node{Kind: yamlv3.ScalarNode, Tag: "!!str", Value: buildMetadataField},
				metadata,
			)
		}
	}
	if metadata != nil {
		if metadata.Kind == yamlv3.ScalarNode && metadata.Tag == "!!null" {
			metadata = &yamlv3.Node{Kind: yamlv3.SequenceNode, Tag: "!!seq"}
			mapping.Content[metadataIndex] = metadata
		}
		if metadata.Kind != yamlv3.SequenceNode {
			return nil, errors.New("kustomize buildMetadata must be a sequence")
		}
		for _, value := range metadata.Content {
			if value.Kind == yamlv3.ScalarNode && value.Value == kustomizetypes.OriginAnnotations {
				return data, nil
			}
		}
		metadata.Content = append(metadata.Content, &yamlv3.Node{
			Kind:  yamlv3.ScalarNode,
			Tag:   "!!str",
			Value: kustomizetypes.OriginAnnotations,
		})
	} else if metadataIndex != -1 {
		return nil, errors.New("kustomize buildMetadata could not be resolved")
	}

	var output bytes.Buffer
	encoder := yamlv3.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(&document); err != nil {
		return nil, fmt.Errorf("cannot encode Kustomize configuration for origin tracking: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("cannot finish Kustomize configuration for origin tracking: %w", err)
	}
	return output.Bytes(), nil
}

func (b *boundedFileSystem) WriteFile(path string, data []byte) error {
	return fmt.Errorf("write operations blocked on bounded filesystem")
}

func (b *boundedFileSystem) Walk(path string, walkFn filepath.WalkFunc) error {
	if err := b.checkBound(path); err != nil {
		return err
	}
	return b.inner.Walk(path, func(p string, info os.FileInfo, err error) error {
		if boundErr := b.checkBound(p); boundErr != nil {
			if info != nil && info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		return walkFn(p, info, err)
	})
}
