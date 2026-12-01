package typescript

import (
	"encoding/json"
	"fmt"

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

func generateModule(renderer *binding.Renderer, name string) error {
	if err := validatePackageName(name); err != nil {
		return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModule, optionvalidation.RuleInvalid, err.Error())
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
