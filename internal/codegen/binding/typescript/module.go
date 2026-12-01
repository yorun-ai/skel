package typescript

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/optionvalidation"
)

const packageJSONFilename = "package.json"

type _PackageJSON struct {
	Name    string                    `json:"name"`
	Private bool                      `json:"private"`
	Type    string                    `json:"type"`
	Exports map[string]_PackageExport `json:"exports"`
}

type _PackageExport struct {
	Types   string `json:"types"`
	Default string `json:"default"`
}

func generateModule(renderer *binding.Renderer, name string, imports []string) error {
	if err := validatePackageName(name); err != nil {
		return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModule, optionvalidation.RuleInvalid, err.Error())
	}
	if err := validateModuleImports(imports); err != nil {
		return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleInvalid, err.Error())
	}
	pkg := _PackageJSON{Name: name, Private: true, Type: "module", Exports: map[string]_PackageExport{
		".": {Types: "./dist/index.d.ts", Default: "./dist/index.js"},
	}}
	content, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return fmt.Errorf("render %s: %w", packageJSONFilename, err)
	}
	renderer.Write(packageJSONFilename, string(content))
	return renderer.Err()
}

// A module embeds its imported types; callers can still supply npm mappings.
// Keep validating the mappings used by the selected API in deterministic order.
func validateModuleImports(imports []string) error {
	slices.Sort(imports)
	versions := make(map[string]string)
	for _, spec := range imports {
		name, err := importPath(spec)
		if err != nil {
			return err
		}
		if err := validatePackageName(name); err != nil {
			return err
		}
		if version, explicit := strings.CutPrefix(spec, name+"@"); explicit {
			if previous, ok := versions[name]; ok && previous != version {
				return fmt.Errorf("conflicting TypeScript dependency versions for %s: %s and %s", name, previous, version)
			}
			versions[name] = version
		}
	}
	return nil
}
