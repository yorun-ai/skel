package typescript

import (
	"fmt"
	"strings"

	"go.yorun.ai/skel/internal/optionvalidation"
)

func derivedNamePrefix(option RequestOption) (string, error) {
	scope, prefix := option.PackageScope, option.PackagePrefix
	// ModuleScope predates the separate CLI scope and prefix options in the Go API.
	if oldScope := strings.TrimRight(strings.TrimSpace(option.ModuleScope), "/"); oldScope != "" {
		if scope != "" || prefix != "" {
			return "", optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModuleIdentity, optionvalidation.RuleInvalid, "use ModuleScope alone or set PackageScope and PackagePrefix")
		}
		scope = oldScope
		if legacyScope, legacyPrefix, ok := strings.Cut(oldScope, "/"); ok {
			scope, prefix = legacyScope, legacyPrefix+"-"
		}
	}
	if !npmNameCharacters(prefix) {
		return "", optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModuleIdentity, optionvalidation.RuleInvalid, fmt.Sprintf("invalid npm package prefix %q: use lowercase letters, digits, dots, underscores or hyphens", prefix))
	}
	if scope == "" {
		return prefix, nil
	}
	part, ok := strings.CutPrefix(scope, "@")
	if !ok || part == "" || !npmNameCharacters(part) {
		return "", optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModuleScope, optionvalidation.RuleInvalid, fmt.Sprintf("invalid npm scope %q: expected @scope", scope))
	}
	return scope + "/" + prefix, nil
}

func buildPackageName(namePrefix, domainName string) string {
	return namePrefix + strings.ReplaceAll(domainName, ".", "-") + "api"
}

func importPackageAlias(domainName string) string {
	parts := strings.Split(domainName, ".")
	return parts[len(parts)-1] + "api"
}
