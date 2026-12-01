package typescript

import (
	"encoding/json"
	"fmt"
	"slices"

	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/optionvalidation"
)

const packageJSONFilename = "package.json"

type _PackageJSON struct {
	Name             string                    `json:"name"`
	Private          bool                      `json:"private"`
	Type             string                    `json:"type"`
	Exports          map[string]_PackageExport `json:"exports"`
	PeerDependencies map[string]string         `json:"peerDependencies,omitempty"`
}

type _PackageExport struct {
	Types   string `json:"types"`
	Default string `json:"default"`
}

func generateModule(renderer *binding.Renderer, name string, imports []string) error {
	if err := validatePackageName(name); err != nil {
		return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptModule, optionvalidation.RuleInvalid, err.Error())
	}
	peers, err := modulePeerDependencies(imports)
	if err != nil {
		return optionvalidation.NewValidationError(optionvalidation.FieldTypeScriptImport, optionvalidation.RuleInvalid, err.Error())
	}
	pkg := _PackageJSON{Name: name, Private: true, Type: "module", PeerDependencies: peers, Exports: map[string]_PackageExport{
		".": {Types: "./dist/index.d.ts", Default: "./dist/index.js"},
	}}
	content, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return fmt.Errorf("render %s: %w", packageJSONFilename, err)
	}
	renderer.Write(packageJSONFilename, string(content))
	return renderer.Err()
}

// modulePeerDependencies keeps explicit versions when several domains map to the
// same npm package. Unversioned mappings fall back to "*" after merging.
func modulePeerDependencies(imports []string) (map[string]string, error) {
	slices.Sort(imports)
	versions := make(map[string]string, len(imports))
	for _, spec := range imports {
		name, version, err := splitImport(spec)
		if err != nil {
			return nil, err
		}
		if err := validatePackageName(name); err != nil {
			return nil, err
		}
		previous := versions[name]
		if previous != "" && version != "" && previous != version {
			return nil, fmt.Errorf("conflicting TypeScript dependency versions for %s: %s and %s", name, previous, version)
		}
		if previous == "" {
			versions[name] = version
		}
	}
	for name, version := range versions {
		if version == "" {
			versions[name] = "*"
		}
	}
	return versions, nil
}
