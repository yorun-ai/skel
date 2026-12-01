package typescript

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/codegen/output"
	"go.yorun.ai/skel/schema"
)

func TestGenerateModule(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "ts")
	domain := schema.NewDomainFromSpec(schema.DomainSpec{
		Name: "demo.user",
		Data: []*schema.Data{{
			Name: "User",
			Pub:  true,
			Members: []*schema.DataMember{{
				Name: "id",
				Type: &schema.Type{Kind: schema.TypeKindScalar, Scalar: schema.ScalarString},
			}},
		}},
	})

	if err := Generate(domain, Option{Out: outDir, AsModule: true, Module: "@yorun-ai/skeled-demo-user"}); err != nil {
		t.Fatalf("generate typescript: %v", err)
	}

	packageJSON, err := os.ReadFile(filepath.Join(outDir, "package.json"))
	if err != nil {
		t.Fatalf("read package.json: %v", err)
	}
	if !strings.Contains(string(packageJSON), `"types": "./dist/index.d.ts"`) {
		t.Fatalf("unexpected package.json: %s", packageJSON)
	}
	if strings.Contains(string(packageJSON), `"peerDependencies"`) {
		t.Fatalf("unexpected peer dependencies: %s", packageJSON)
	}
	var packageData map[string]any
	if err := json.Unmarshal(packageJSON, &packageData); err != nil {
		t.Fatalf("generated package.json is invalid: %v", err)
	}
	if packageData["_generated"] != output.GeneratedFileMarker {
		t.Fatalf("missing generated marker in package.json: %s", packageJSON)
	}
	if _, err := os.Stat(filepath.Join(outDir, "tsconfig.json")); !os.IsNotExist(err) {
		t.Fatalf("expected tsconfig.json to be missing: %v", err)
	}
	for _, filename := range []string{"dist/index.js", "dist/index.d.ts"} {
		if _, err := os.Stat(filepath.Join(outDir, filename)); err != nil {
			t.Fatalf("expected %s: %v", filename, err)
		}
	}
}

func TestGenerateModuleSwitchesBetweenSourceAndDist(t *testing.T) {
	dir := t.TempDir()
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders"})
	option := Option{Out: dir}
	if err := Generate(domain, option); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "index.ts"))
	if err != nil {
		t.Fatal(err)
	}
	// The former source-module format exported a managed index.ts in its manifest.
	legacy := `{"_generated":"` + output.GeneratedFileMarker + `","name":"@shop/orders","exports":{".":"./index.ts"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(dir, "README.md")
	if err := os.WriteFile(note, []byte("consumer notes"), 0644); err != nil {
		t.Fatal(err)
	}
	option.AsModule = true
	option.Module = "@shop/orders"
	if err := Generate(domain, option); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "index.ts")); !os.IsNotExist(err) {
		t.Fatalf("stale source entry after switching to dist: %v", err)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg _PackageJSON
	if err := json.Unmarshal(manifest, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Name != option.Module || pkg.Type != "module" || bytes.Contains(manifest, []byte("peerDependencies")) {
		t.Fatalf("unexpected dist manifest: %s", manifest)
	}
	entry := pkg.Exports["."]
	if entry.Types != "./dist/index.d.ts" || entry.Default != "./dist/index.js" {
		t.Fatalf("unexpected entry: %+v", entry)
	}
	for _, path := range []string{entry.Types, entry.Default} {
		content, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || !output.HasGeneratedFileMarker(content) || !bytes.Contains(content, []byte("export")) {
			t.Fatalf("missing managed module %s: %v\n%s", path, err, content)
		}
	}
	option.AsModule = false
	option.Module = ""
	if err := Generate(domain, option); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "dist")); !os.IsNotExist(err) {
		t.Fatalf("stale dist directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "package.json")); !os.IsNotExist(err) {
		t.Fatalf("stale package metadata: %v", err)
	}
	restored, err := os.ReadFile(filepath.Join(dir, "index.ts"))
	if err != nil || !bytes.Equal(source, restored) {
		t.Fatalf("source entry changed: %v\n%s", err, restored)
	}
	if content, err := os.ReadFile(note); err != nil || string(content) != "consumer notes" {
		t.Fatalf("unmanaged file changed: %v", err)
	}
}
