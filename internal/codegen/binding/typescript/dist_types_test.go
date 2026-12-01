package typescript

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/codegen/codegentest"
	"go.yorun.ai/skel/schema"
)

func TestDistDeclarationsFollowSelectedTypesAcrossDomains(t *testing.T) {
	param := codegentest.TypeParam("TItem")
	status := &schema.Enum{
		Name: "Status", Domain: "core.model",
		UnspecifiedItem: &schema.EnumItem{Name: "UNSPECIFIED"},
		Items:           []*schema.EnumItem{{Name: "READY"}},
	}
	foreign := &schema.Data{
		Name: "Record", Domain: "core.model",
		TypeParameters: []*schema.TypeParameter{param},
	}
	foreign.Members = []*schema.DataMember{
		{Name: "value", Type: codegentest.TypeParamType(param)},
		{Name: "status", Type: codegentest.EnumType(status)},
		{Name: "next", Type: codegentest.NullableType(codegentest.DataType(foreign, codegentest.TypeParamType(param)))},
	}
	// These references model the binding metadata supplied by the Skel compiler.
	foreignType := func() *schema.Type {
		t := codegentest.DataType(foreign, codegentest.BinaryType())
		t.ExternalDomain, t.ExternalAlias, t.ExternalAliasExplicit = "core.model", "Record", true
		return t
	}
	local := &schema.Data{Name: "Record", Domain: "sales", Members: []*schema.DataMember{
		{Name: "records", Type: codegentest.MapType(codegentest.IntType(), foreignType())},
	}}
	service := &schema.Service{Name: "ListApiService", SkelName: "sales.ListApiService", Methods: []*schema.Method{
		{Name: "fetch", Arguments: []*schema.Argument{{Name: "input", Type: codegentest.DataType(local)}}, ResultType: codegentest.DataType(local)},
		{Name: "ping"},
		{Name: "direct", ResultType: foreignType()},
	}}
	view := &codegen.PublicView{Data: []*schema.Data{local}, Services: []*schema.Service{service}}
	var content string
	gen := &_Gen{apiView: view, tsImports: map[string]string{"core.model": "@ex'ample/model@^1.0.0"}, renderer: binding.NewRendererWithSink("", func(path, body string) error {
		if path != "dist/index.d.ts" {
			t.Fatalf("unexpected output: %s", path)
		}
		content = body
		return nil
	})}
	gen.resolveExternalTypeImports(true)
	gen.genDistDeclarations()
	if err := gen.renderer.Err(); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		`import type * as coreModel from '@ex\'ample/model';`,
		"Record<number, coreModel.Record<Uint8Array>>",
		"export type { $type$sales$Record as Record };",
		"readonly serviceName: 'sales.ListApiService';",
		"readonly fetch: 'fetch';", "readonly ping: 'ping';",
		"readonly arguments: { readonly kind: 'object'; readonly fields: () =>",
		"readonly result: $Skel.$wire$sales$Record;",
		"readonly key: 'int'; readonly value: $Skel.$wire$core$model$Record<{ readonly kind: 'binary' }>",
		"readonly next: $Skel.$wire$core$model$Record<$param$TItem> & { readonly nullable: true }",
		"createListApiService<Options extends object>", "options?: Options): Promise<$type$sales$Record>;",
		"ping(params: null, options?: Options): Promise<void>;",
		"direct(params: null, options?: Options): Promise<coreModel.Record<Uint8Array>>;",
		"readonly result: $Skel.$wire$core$model$Record<{ readonly kind: 'binary' }>;",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q in declarations:\n%s", want, content)
		}
	}
	if strings.Contains(content, "$type$core") || strings.Contains(content, "\"READY\"") {
		t.Fatalf("the peer owns its data and enums:\n%s", content)
	}
}

func TestDistDeclarationsKeepOnlyPrunedRootExports(t *testing.T) {
	dir := t.TempDir()
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders", Data: []*schema.Data{
		{Name: "Used", Pub: true}, {Name: "Unused", Pub: true},
	}})
	option := Option{Out: dir, AsModule: true, Module: "@demo/orders",
		ApiFilter: codegen.ApiFilter{Prune: true, Types: []string{"orders.Used"}}}
	if err := Generate(domain, option); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "dist/index.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "Unused") || !strings.Contains(text, "as Used") {
		t.Fatalf("unexpected pruned declarations:\n%s", text)
	}
	if strings.Contains(text, "$Client") {
		t.Fatalf("type-only domain has no client contract:\n%s", text)
	}
}

func TestDistDeclarationsMergeServiceValueWithPublicType(t *testing.T) {
	data := &schema.Data{
		Domain: "orders", Name: "FetchApiServiceSpec", Pub: true,
		TypeParameters: []*schema.TypeParameter{codegentest.TypeParam("TFirst"), codegentest.TypeParam("TSecond")},
	}
	enum := &schema.Enum{
		Domain: "orders", Name: "EnumApiServiceSpec", Pub: true,
		UnspecifiedItem: &schema.EnumItem{Name: "UNSPECIFIED"},
	}
	view := &codegen.PublicView{
		Data:  []*schema.Data{data, {Domain: "orders", Name: "Promise", Pub: true}},
		Enums: []*schema.Enum{enum},
		Services: []*schema.Service{
			{Name: "FetchApiService", SkelName: "orders.FetchApiService"},
			{Name: "EnumApiService", SkelName: "orders.EnumApiService"},
		},
	}
	var content string
	gen := &_Gen{apiView: view, renderer: binding.NewRendererWithSink("", func(_ string, body string) error {
		content = body
		return nil
	})}
	gen.genDistDeclarations()
	if err := gen.renderer.Err(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"export type FetchApiServiceSpec<$param$TFirst, $param$TSecond> = $type$orders$FetchApiServiceSpec<$param$TFirst, $param$TSecond>;",
		"export type EnumApiServiceSpec = $type$orders$EnumApiServiceSpec;",
		"export declare const FetchApiServiceSpec:",
		"export declare const EnumApiServiceSpec:",
		"export type { $type$orders$Promise as Promise };",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q in declarations:\n%s", want, content)
		}
	}
}

func TestDistEscapesCommentTerminatorsWhileSourcePreservesText(t *testing.T) {
	const note = "Matches images/*/logo.png"
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders", Data: []*schema.Data{
		{Name: "Asset", Pub: true, Description: note},
	}, Services: []*schema.Service{
		{Name: "AssetsApiService", SkelName: "orders.AssetsApiService", Api: true, AuthMode: schema.AuthModeRequired,
			Audiences: []*schema.ActorAudience{{Actor: "ClientActor"}}, Description: note},
	}})
	for _, tc := range []struct {
		module bool
		files  []string
		want   string
	}{
		{false, []string{"data.ts", "service.ts"}, note},
		{true, []string{"dist/index.d.ts"}, "Matches images/*&#47;logo.png"},
	} {
		dir := t.TempDir()
		option := Option{Out: dir, AsModule: tc.module}
		if tc.module {
			option.Module = "@demo/orders"
		}
		if err := Generate(domain, option); err != nil {
			t.Fatal(err)
		}
		for _, file := range tc.files {
			content, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(content), tc.want) || tc.module && strings.Contains(string(content), note) {
				t.Errorf("unexpected comment text in %s:\n%s", file, content)
			}
		}
	}
}
