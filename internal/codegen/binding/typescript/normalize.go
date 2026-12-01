package typescript

import (
	"fmt"
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/optionvalidation"
	"go.yorun.ai/skel/schema"
)

// RequestOption describes TypeScript generation before normalization.
type RequestOption struct {
	// ApiOnly is required for TypeScript client generation.
	ApiOnly bool
	// ApiFilter selects API services/types and optionally prunes unused public types. Requires ApiOnly.
	ApiFilter codegen.ApiFilter
	// AsModule emits package metadata for a standalone npm package.
	AsModule bool
	// Out is the output directory for generated TypeScript files.
	Out string
	// Module is the npm package name used when AsModule is true.
	Module string
	// Imports maps imported Skel domain names to npm package specifiers.
	Imports map[string]string
	// ModuleScope derives npm package names for the current and imported domains.
	ModuleScope string
	// PackageScope is the npm scope for derived names, such as @acme.
	PackageScope string
	// PackagePrefix is prepended verbatim to the domain-derived name, after the scope.
	PackagePrefix string
}

// NormalizeOption validates and normalizes generation options before source compilation.
func NormalizeOption(option RequestOption) (Option, error) {
	if err := codegen.ValidateApiFilterMode(option.ApiFilter, option.ApiOnly); err != nil {
		return Option{}, err
	}
	apiFilter, err := codegen.NormalizeApiFilter(option.ApiFilter)
	if err != nil {
		return Option{}, err
	}
	if !option.ApiOnly {
		return Option{}, fmt.Errorf("TypeScript generation requires api")
	}
	if strings.TrimSpace(option.Out) == "" {
		return Option{}, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptOutput, optionvalidation.RuleRequired, "TypeScript output is required")
	}
	namePrefix, err := derivedNamePrefix(option)
	if err != nil {
		return Option{}, err
	}
	if option.AsModule {
		if option.Module == "" && namePrefix == "" {
			return Option{}, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModuleIdentity, optionvalidation.RuleRequired, "TypeScript package name, scope or prefix is required")
		}
		if option.Module != "" {
			if err := validatePackageName(option.Module); err != nil {
				return Option{}, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModule, optionvalidation.RuleInvalid, err.Error())
			}
		}
	} else {
		if option.Module != "" {
			return Option{}, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModule, optionvalidation.RuleRequiresModule, "TypeScript module requires module generation")
		}
		if namePrefix != "" {
			return Option{}, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModuleScope, optionvalidation.RuleRequiresModule, "TypeScript package scope or prefix requires module generation")
		}
	}
	out, err := binding.AbsolutePath(option.Out)
	if err != nil {
		return Option{}, err
	}
	imports, err := normalizeTypeScriptImportMap(option.Imports, option.AsModule)
	if err != nil {
		return Option{}, err
	}

	return Option{
		ApiFilter:  apiFilter,
		AsModule:   option.AsModule,
		Out:        out,
		Module:     option.Module,
		Imports:    imports,
		NamePrefix: namePrefix,
	}, nil
}

func validateTypeScriptImports(domain *schema.Domain, option Option) error {
	apiDomains, err := codegen.ApiImportDomains(domain, option.ApiFilter)
	if err != nil {
		return err
	}
	for _, domainImport := range domain.Imports() {
		if domainImport == nil {
			return fmt.Errorf("generated schema contains nil import")
		}
		if !apiDomains[domainImport.Name] {
			continue
		}
		if option.Imports[domainImport.Name] == "" && option.NamePrefix == "" {
			return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleRequired,
				fmt.Sprintf("missing TypeScript import for domain %s; set Imports[%q], PackageScope or PackagePrefix", domainImport.Name, domainImport.Name))
		}
	}
	return nil
}

func normalizeTypeScriptImportMap(values map[string]string, asModule bool) (map[string]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	normalized := make(map[string]string, len(values))
	for _, key := range binding.SortedMapKeys(values) {
		normalizedKey := strings.TrimSpace(key)
		if normalizedKey == "" {
			return nil, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleInvalid, "TypeScript import domain is required")
		}
		value := values[key]
		if !asModule {
			value = strings.TrimRight(strings.TrimSpace(value), "/")
		}
		if value == "" {
			return nil, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleRequired,
				fmt.Sprintf("TypeScript import path for domain %s is required", normalizedKey))
		}
		if _, exists := normalized[normalizedKey]; exists {
			return nil, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleInvalid,
				fmt.Sprintf("duplicate TypeScript import domain %s", normalizedKey))
		}
		if err := validateImportSpecifier(value, asModule); err != nil {
			return nil, optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleInvalid, err.Error())
		}
		normalized[normalizedKey] = value
	}
	return normalized, nil
}

func validateImportSpecifier(value string, asModule bool) error {
	path, err := importPath(value)
	if err != nil {
		return err
	}
	if asModule {
		return validatePackageName(path)
	}
	// Source imports may point to a file or a package subpath.
	if strings.ContainsRune(path, '\'') {
		return fmt.Errorf("invalid TypeScript import %q: single quotes are not supported", path)
	}
	if scope, rest, ok := strings.Cut(path, "/"); ok && strings.HasPrefix(scope, "@") && len(scope) > 1 {
		pkg, _, _ := strings.Cut(rest, "/")
		return validatePackageName(scope + "/" + pkg)
	}
	return nil
}
