package extractor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const securityAnnotationRBACMissingEndUserRole = "RBAC_MISSING_END_USER_ROLE"

const (
	endUserRBACInstallRootODH   = "config/default"
	endUserRBACInstallRootRHOAI = "config/rhoai/default"
	endUserRBACInstallRootRHAII = "config/rhaii/default"
)

type installedEndUserRBACRoot struct {
	Path         string
	CRDs         map[string]installedEndUserRBACCRD
	CRDsBySource map[string]installedEndUserRBACCRD
	Roles        []auditedRBACArtifact
}

type installedEndUserRBACCRD struct {
	Group  string
	Plural string
	Scope  string
}

func evalMissingEndUserRoles(repoPath string, inventory *rbacCRDInventory, artifacts []auditedRBACArtifact) []SecurityAnnotation {
	if inventory.rbacCoverageIncomplete {
		return nil
	}
	var crds []auditedCRD
	keys := make([]string, 0, len(inventory.crds))
	for key := range inventory.crds {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		crd := inventory.crds[key]
		if crd.OwnedByRepo {
			crds = append(crds, crd)
		}
	}
	if len(crds) == 0 {
		return nil
	}
	installedRoots, incompleteInstalls := collectInstalledEndUserRBACRoles(repoPath)
	if len(incompleteInstalls) > 0 {
		inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteInstalls...)
	}
	directlyShipped := directlyShippedEndUserRBACArtifacts(artifacts)
	for _, artifact := range directlyShipped {
		if artifact.ConditionalTemplate {
			inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
				Source:        artifact.Source,
				RBACArtifacts: true,
				Reason:        "a directly shipped end-user RBAC artifact is inside a conditional template branch",
			})
		}
	}
	genericBundleScopeKnown := true
	if source := ambiguousGenericBundleScope(directlyShipped, installedRoots, incompleteInstalls); source != "" {
		genericBundleScopeKnown = false
		inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
			Source:        source,
			RBACArtifacts: true,
			Reason:        "a generic bundle artifact could not be associated with one supported customer install root",
		})
	}
	runtimeTemplateScopeKnown := len(installedRoots) == 1 && len(incompleteInstalls) == 0
	if !runtimeTemplateScopeKnown {
		for _, artifact := range directlyShipped {
			if artifact.RuntimeTemplate && !artifact.ConditionalTemplate {
				inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
					Source:        artifact.Source,
					RBACArtifacts: true,
					Reason:        "a runtime RBAC template could not be associated with one supported customer install root",
				})
			}
		}
	}
	var annotations []SecurityAnnotation
	for _, crd := range crds {
		missingRoots := make([]string, 0, len(installedRoots))
		renderedIdentityByRoot := make(map[string]string, len(installedRoots))
		for _, root := range installedRoots {
			crdKey := crd.Group + "/" + crd.Plural
			renderedCRD, shipped := root.CRDsBySource[filepath.ToSlash(crd.Source)]
			if !shipped {
				renderedCRD, shipped = root.CRDs[crdKey]
			}
			if !shipped {
				continue
			}
			if renderedCRD.Group == "" || renderedCRD.Plural == "" {
				inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
					Source:        filepath.ToSlash(filepath.Join(root.Path, "kustomization.yaml")),
					RBACArtifacts: true,
					Reason:        "a rendered CRD has an unresolved API group or plural",
				})
				continue
			}
			renderedIdentityByRoot[root.Path] = renderedCRD.Plural + "." + renderedCRD.Group
			if !strings.EqualFold(renderedCRD.Scope, "Namespaced") {
				if !strings.EqualFold(renderedCRD.Scope, "Cluster") {
					inventory.incompleteFiles = append(inventory.incompleteFiles, incompleteAuditFile{
						Source:        filepath.ToSlash(filepath.Join(root.Path, "kustomization.yaml")),
						RBACArtifacts: true,
						Reason:        "rendered CRD " + renderedCRD.Group + "/" + renderedCRD.Plural + " has an unresolved scope",
					})
				}
				continue
			}
			coverageCRD := crd
			coverageCRD.Group = renderedCRD.Group
			coverageCRD.Plural = renderedCRD.Plural
			coverageCRD.Scope = renderedCRD.Scope
			granted := false
			for _, artifact := range root.Roles {
				for _, rule := range artifact.Rules {
					if ruleGrantsCRD(rule, coverageCRD) {
						granted = true
						break
					}
				}
				if granted {
					break
				}
			}
			if !granted {
				for _, artifact := range directlyShipped {
					if !endUserRBACArtifactShipsInRoot(
						artifact, root.Path, genericBundleScopeKnown, runtimeTemplateScopeKnown,
					) {
						continue
					}
					for _, rule := range artifact.Rules {
						if ruleGrantsCRD(rule, coverageCRD) {
							granted = true
							break
						}
					}
					if granted {
						break
					}
				}
			}
			if !granted {
				missingRoots = append(missingRoots, root.Path)
			}
		}
		if len(missingRoots) == 0 {
			continue
		}
		location := crd.Source
		if crd.Line > 0 {
			location += ":" + strconv.Itoa(crd.Line)
		}
		description := "Namespaced CRD has no verified shipped end-user Role or ClusterRole granting access in customer install roots: "
		description += strings.Join(missingRoots, ", ") + ". "
		description += "CRD: " + crd.Plural + "." + crd.Group + "; declaration: " + location + ". "
		var renderedIdentities []string
		for _, rootPath := range missingRoots {
			rendered := renderedIdentityByRoot[rootPath]
			if rendered != "" && rendered != crd.Plural+"."+crd.Group {
				renderedIdentities = append(renderedIdentities, rootPath+"="+rendered)
			}
		}
		if len(renderedIdentities) > 0 {
			description += "Rendered API identities: " + strings.Join(renderedIdentities, ", ") + ". "
		}
		description += "CWE-269. Namespace tenants may currently receive access only through OLMv0 role aggregation. OpenShift is disabling that aggregation, so user access to this CRD can silently disappear after the platform change."
		annotations = append(annotations, SecurityAnnotation{
			Type:        securityAnnotationRBACMissingEndUserRole,
			Severity:    "medium",
			Resource:    crd.Plural,
			APIGroups:   []string{crd.Group},
			Source:      crd.Source,
			Line:        crd.Line,
			Description: description,
		})
	}
	return annotations
}

func directlyShippedEndUserRBACArtifacts(artifacts []auditedRBACArtifact) []auditedRBACArtifact {
	var shipped []auditedRBACArtifact
	for _, artifact := range artifacts {
		if artifact.CSV || !artifact.EndUserFacing {
			continue
		}
		if artifact.RuntimeTemplate {
			shipped = append(shipped, artifact)
			continue
		}
		source := filepath.ToSlash(artifact.Source)
		if strings.HasPrefix(source, "bundle/") || strings.HasPrefix(source, "odh-bundle/") ||
			strings.HasPrefix(source, "rhoai-bundle/") {
			shipped = append(shipped, artifact)
		}
	}
	return shipped
}

func ambiguousGenericBundleScope(
	artifacts []auditedRBACArtifact,
	installedRoots []installedEndUserRBACRoot,
	incompleteInstalls []incompleteAuditFile,
) string {
	for _, artifact := range artifacts {
		if artifact.ConditionalTemplate {
			continue
		}
		source := filepath.ToSlash(artifact.Source)
		if strings.HasPrefix(source, "bundle/") &&
			(len(installedRoots) != 1 || len(incompleteInstalls) > 0) {
			return source
		}
	}
	return ""
}

func endUserRBACArtifactShipsInRoot(
	artifact auditedRBACArtifact, root string, genericBundleScopeKnown, runtimeTemplateScopeKnown bool,
) bool {
	if artifact.ConditionalTemplate {
		return false
	}
	if artifact.RuntimeTemplate {
		return runtimeTemplateScopeKnown
	}
	source := filepath.ToSlash(artifact.Source)
	switch {
	case strings.HasPrefix(source, "odh-bundle/"):
		return root == endUserRBACInstallRootODH
	case strings.HasPrefix(source, "rhoai-bundle/"):
		return root == endUserRBACInstallRootRHOAI
	case strings.HasPrefix(source, "bundle/"):
		return genericBundleScopeKnown
	default:
		return false
	}
}

func collectInstalledEndUserRBACRoles(repoPath string) ([]installedEndUserRBACRoot, []incompleteAuditFile) {
	roots := []string{endUserRBACInstallRootODH, endUserRBACInstallRootRHOAI, endUserRBACInstallRootRHAII}
	var installed []installedEndUserRBACRoot
	var incomplete []incompleteAuditFile
	foundRoot := false
	for _, root := range roots {
		rootPath, ok := safeRepoJoin(repoPath, filepath.FromSlash(root))
		if !ok {
			continue
		}
		if kustomizationFile(rootPath) == "" {
			continue
		}
		foundRoot = true
		result, resourceOriginPaths, err := buildOverlayLocalOnlyWithOriginPaths(repoPath, rootPath)
		if err != nil {
			incomplete = append(incomplete, incompleteAuditFile{
				Source:        filepath.ToSlash(filepath.Join(root, "kustomization.yaml")),
				RBACArtifacts: true,
				Reason:        "the local-only effective customer Kustomize output could not be built: " + err.Error(),
			})
			continue
		}
		rootRoles := installedEndUserRBACRoot{
			Path:         root,
			CRDs:         make(map[string]installedEndUserRBACCRD),
			CRDsBySource: make(map[string]installedEndUserRBACCRD),
		}
		for index, document := range result.Resources {
			kind, _ := document["kind"].(string)
			if kind == "CustomResourceDefinition" {
				spec, _ := document["spec"].(map[string]interface{})
				group, _ := spec["group"].(string)
				scope, _ := spec["scope"].(string)
				names, _ := spec["names"].(map[string]interface{})
				plural, _ := names["plural"].(string)
				if group == "" || plural == "" {
					metadata, _ := document["metadata"].(map[string]interface{})
					name, _ := metadata["name"].(string)
					plural, group = splitCRDName(name)
				}
				rendered := installedEndUserRBACCRD{Group: group, Plural: plural, Scope: scope}
				source := ""
				if index < len(resourceOriginPaths) {
					source = kustomizeResourceSourcePath(repoPath, rootPath, resourceOriginPaths[index])
				}
				if source != "" {
					rootRoles.CRDsBySource[source] = rendered
				} else {
					incomplete = append(incomplete, incompleteAuditFile{
						Source:        filepath.ToSlash(filepath.Join(root, "kustomization.yaml")),
						RBACArtifacts: true,
						Reason:        "a rendered CRD could not be associated with its local source",
					})
				}
				if group != "" && plural != "" {
					rootRoles.CRDs[group+"/"+plural] = rendered
				}
				if group == "" || plural == "" {
					incomplete = append(incomplete, incompleteAuditFile{
						Source:        filepath.ToSlash(filepath.Join(root, "kustomization.yaml")),
						RBACArtifacts: true,
						Reason:        "a rendered CRD has an unresolved API group or plural",
					})
				}
				continue
			}
			if kind != "Role" && kind != "ClusterRole" {
				continue
			}
			metadata, _ := document["metadata"].(map[string]interface{})
			name, _ := metadata["name"].(string)
			if !isEndUserFacingRBACMap(name, metadata) {
				continue
			}
			var rules []auditedRBACRule
			for _, rule := range extractRBACRules(document) {
				rules = append(rules, auditedRBACRule{
					APIGroups:     rule.APIGroups,
					Resources:     rule.Resources,
					Verbs:         rule.Verbs,
					ResourceNames: rule.ResourceNames,
				})
			}
			rootRoles.Roles = append(rootRoles.Roles, auditedRBACArtifact{
				Name:          name,
				Kind:          kind,
				Source:        filepath.ToSlash(filepath.Join(root, "kustomization.yaml")),
				Rules:         rules,
				EndUserFacing: true,
			})
		}
		installed = append(installed, rootRoles)
	}
	if !foundRoot {
		incomplete = append(incomplete, incompleteAuditFile{
			Source:        "config/default/kustomization.yaml",
			RBACArtifacts: true,
			Reason:        "no supported customer Kustomize install root was found",
		})
	}
	return installed, incomplete
}

func kustomizeResourceSourcePath(repoPath, overlayPath, originPath string) string {
	if originPath == "" {
		return ""
	}
	source := originPath
	if !filepath.IsAbs(source) {
		source = filepath.Join(overlayPath, source)
	}
	absolute, err := filepath.Abs(source)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = resolved
	}
	repository, err := filepath.Abs(repoPath)
	if err != nil || !pathWithinRoot(repository, absolute) {
		return ""
	}
	relative, err := filepath.Rel(repository, absolute)
	if err != nil || filepath.IsAbs(relative) {
		return ""
	}
	return filepath.ToSlash(relative)
}

func kustomizationFile(directory string) string {
	for _, name := range recognizedKustomizationFileNames {
		path := filepath.Join(directory, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func isEndUserFacingRBACMap(name string, metadata map[string]interface{}) bool {
	if hasEndUserRoleName(name) {
		return true
	}
	for _, field := range []string{"labels", "annotations"} {
		values, _ := metadata[field].(map[string]interface{})
		for key, value := range values {
			lowerKey := strings.ToLower(key)
			lowerValue := strings.ToLower(fmt.Sprint(value))
			if (strings.Contains(lowerKey, "aggregate-to-") && lowerValue == "true") ||
				strings.Contains(lowerKey, "end-user") || strings.Contains(lowerKey, "tenant") ||
				hasEndUserRoleName(lowerValue) {
				return true
			}
		}
	}
	return false
}

func ruleGrantsCRD(rule auditedRBACRule, crd auditedCRD) bool {
	if rule.TemplateBranch || len(rule.ResourceNames) > 0 || !ruleHasEndUserAccessVerb(rule) {
		return false
	}
	groupMatches := false
	for index, group := range rule.APIGroups {
		if isDynamicRBACRuleValue(rule.DynamicAPIGroups, index) {
			continue
		}
		if group == "*" || group == crd.Group {
			groupMatches = true
			break
		}
	}
	if !groupMatches {
		return false
	}
	for index, resource := range rule.Resources {
		if isDynamicRBACRuleValue(rule.DynamicResources, index) {
			continue
		}
		if resource == "*" || resource == crd.Plural {
			return true
		}
	}
	return false
}

func ruleHasEndUserAccessVerb(rule auditedRBACRule) bool {
	for index, verb := range rule.Verbs {
		if isDynamicRBACRuleValue(rule.DynamicVerbs, index) {
			continue
		}
		switch verb {
		case "*", "get", "list", "watch", "create", "update", "patch", "delete", "deletecollection":
			return true
		}
	}
	return false
}
