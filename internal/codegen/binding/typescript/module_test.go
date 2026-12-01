package typescript

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go.yorun.ai/skel/internal/codegen/binding"
)

func TestGenerateModuleExportsCompiledEntry(t *testing.T) {
	out := t.TempDir()
	if err := generateModule(binding.NewRenderer(out), "@example/client", nil); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(out, packageJSONFilename))
	if err != nil {
		t.Fatal(err)
	}
	var pkg _PackageJSON
	if err := json.Unmarshal(content, &pkg); err != nil {
		t.Fatal(err)
	}
	if !pkg.Private || pkg.Name != "@example/client" || pkg.Type != "module" || pkg.Exports["."] != (_PackageExport{Types: "./dist/index.d.ts", Default: "./dist/index.js"}) {
		t.Fatalf("unexpected generated package metadata: %s", content)
	}
}
