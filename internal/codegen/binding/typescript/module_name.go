package typescript

import (
	"fmt"
	"strings"
)

// validatePackageName checks the npm package names supported by skelc.
// Dependency version specifiers are not package names.
func validatePackageName(name string) error {
	invalid := func() error { return fmt.Errorf("invalid npm package name %q", name) }
	if name == "" || len(name) > 214 || name != strings.ToLower(name) || name == "node_modules" || name == "favicon.ico" {
		return invalid()
	}
	pkg := name
	if strings.HasPrefix(name, "@") {
		scope, rest, ok := strings.Cut(name[1:], "/")
		if !ok || scope == "" || !npmNameCharacters(scope) {
			return invalid()
		}
		pkg = rest
	} else if strings.HasPrefix(name, "_") || strings.HasPrefix(name, "-") {
		return invalid()
	}
	if pkg == "" || strings.HasPrefix(pkg, ".") || !npmNameCharacters(pkg) {
		return invalid()
	}
	return nil
}

func npmNameCharacters(part string) bool {
	for _, ch := range part {
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_' || ch == '.' {
			continue
		}
		return false
	}
	return true
}
