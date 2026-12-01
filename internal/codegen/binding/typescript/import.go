package typescript

import (
	"fmt"
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/util/nameutil"
	"go.yorun.ai/skel/schema"
)

func (g *_Gen) resolveExternalTypeImports(asModule bool) {
	types := []*binding.ImportBinding{}
	g.bindings = binding.TypeBindings{}
	codegen.VisitTypes(codegen.ApiTypeRoots(g.apiView.Data, g.apiView.Services), func(type_ *schema.Type) {
		if type_ == nil || type_.ExternalDomain == "" {
			return
		}
		binding := new(binding.ImportBinding{Domain: type_.ExternalDomain, Alias: type_.ExternalAlias, Explicit: type_.ExternalAliasExplicit})
		g.bindings[type_] = binding
		types = append(types, binding)
		importPath := g.tsImportPath(type_.ExternalDomain)
		binding.Path = importPath
		if !type_.ExternalAliasExplicit {
			binding.Alias = importPackageAlias(type_.ExternalDomain)
		}
	})
	reserved := []string{"VrpcClient", "VrpcRequestOptions", "VrpcWireSchema", "await", "class", "const", "default", "enum", "export", "extends", "function", "import", "interface", "let", "new", "return", "super", "this", "typeof", "var", "void", "yield", "break", "case", "catch", "continue", "debugger", "delete", "do", "else", "false", "finally", "for", "if", "in", "instanceof", "null", "switch", "throw", "true", "try", "while", "with", "implements", "package", "private", "protected", "public", "static"}
	if asModule {
		// The declaration file uses these types in the same scope as peer imports.
		reserved = append(reserved, "Array", "Promise", "Record", "Uint8Array", "Options", "Wire", "Result")
	}
	for _, data := range g.apiView.Data {
		reserved = append(reserved, data.Name)
	}
	for _, enum := range g.apiView.Enums {
		reserved = append(reserved, enum.Name)
	}
	for _, service := range g.apiView.Services {
		names := buildServiceNames(service.Name)
		reserved = append(reserved, names.Name, names.SpecName, names.FactoryName)
	}
	binding.ResolveImportAliases(types, nameutil.ToLowerCamel, reserved)
}

func (g *_Gen) tsImportPath(domainName string) string {
	if g.err != nil {
		return ""
	}
	if path := g.tsImports[domainName]; path != "" {
		var resolved string
		resolved, _, g.err = splitImport(path)
		return resolved
	}
	if g.moduleScope != "" {
		return buildPackageName(g.moduleScope, domainName)
	}
	g.err = fmt.Errorf("missing TypeScript import for domain %s; pass --ts-import %s=PACKAGE or --ts-module-scope", domainName, domainName)
	return ""
}

// splitImport separates an npm package name from its optional peer version.
func splitImport(path string) (string, string, error) {
	if path == "" {
		return "", "", fmt.Errorf("invalid TypeScript import %q: missing package", path)
	}
	index := strings.LastIndex(path, "@")
	if index <= 0 {
		return path, "", nil
	}
	if index == len(path)-1 {
		return "", "", fmt.Errorf("invalid TypeScript import %q: missing version", path)
	}
	return path[:index], path[index+1:], nil
}
