package typescript

import (
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/codegen/codegentest"
	"go.yorun.ai/skel/schema"
)

func TestBuildSpecTsPayloadRendersSparseWireForBinaryMethods(t *testing.T) {
	chunk := &schema.Data{
		Name: "Chunk",
		Members: []*schema.DataMember{{
			Name: "contentURL",
			Type: codegentest.BinaryType(),
		}},
	}
	fileResult := &schema.Data{
		Name: "FileResult",
		Members: []*schema.DataMember{
			{
				Name: "content",
				Type: codegentest.NullableType(codegentest.BinaryType()),
			},
			{
				Name: "chunks",
				Type: codegentest.MapType(codegentest.IntType(), codegentest.DataType(chunk)),
			},
			{
				Name: "chunksById",
				Type: codegentest.MapType(codegentest.UUIDType(), codegentest.DataType(chunk)),
			},
		},
	}
	pkg := buildSchemaDomainForTest(t, schema.DomainSpec{
		Name: "demo.file",
		Data: []*schema.Data{chunk, fileResult},
		Services: []*schema.Service{{
			Name: "FileApiService", Api: true, AuthMode: schema.AuthModeRequired,
			Audiences: []*schema.ActorAudience{{Actor: "ClientActor"}},
			Methods: []*schema.Method{
				{Name: "ping"},
				{
					Name: "upload",
					Arguments: []*schema.Argument{
						{Name: "itemID", Type: codegentest.StringType()},
						{Name: "itemId", Type: codegentest.BinaryType()},
					},
				},
				{
					Name:       "download",
					ResultType: codegentest.DataType(fileResult),
				},
			},
		}},
	})

	gen := newTestGen(pkg, ".")
	service := renderTemplate(t, serviceTsTemplate, gen.buildServiceTsPayload())
	if !strings.Contains(service, "itemID: string;") || !strings.Contains(service, "itemId: Uint8Array;") {
		t.Errorf("service parameters must preserve their declared names:\n%s", service)
	}
	output := renderTemplate(t, specTsTemplate, gen.buildSpecTsPayload())
	for _, check := range []string{
		"import type { VrpcWireSchema } from '@yorun-ai/vrpc';",
		"createChunkWireSchema(): VrpcWireSchema",
		"createFileResultWireSchema(): VrpcWireSchema",
		"ping: 'ping'",
		"upload: {\n      arguments:",
		"itemID: { kind: 'value' }",
		"itemId: { kind: 'binary' }",
		"contentURL: { kind: 'binary' }",
		"download: {\n      result:",
		"kind: 'binary'",
		"nullable: true",
		"key: 'int'",
		"key: 'string'",
	} {
		if !strings.Contains(output, check) {
			t.Fatalf("expected rendered spec to contain %q, got:\n%s", check, output)
		}
	}
	if strings.Contains(output, "wire: {\n    ping:") {
		t.Fatalf("unexpected wire schema for a method without binary values:\n%s", output)
	}
}

func TestWireSchemaSupportsGenericAndRecursiveData(t *testing.T) {
	tItem := codegentest.TypeParam("TItem")
	wrapper := &schema.Data{
		Name:           "Wrapper",
		SkelName:       "demo.file.Wrapper",
		TypeParameters: []*schema.TypeParameter{tItem},
		Members: []*schema.DataMember{{
			Name: "value",
			Type: codegentest.TypeParamType(tItem),
		}},
	}
	node := &schema.Data{
		Name:     "Node",
		SkelName: "demo.file.Node",
	}
	node.Members = []*schema.DataMember{
		{Name: "content", Type: codegentest.BinaryType()},
		{Name: "next", Type: codegentest.NullableType(codegentest.DataType(node))},
	}

	method := &schema.Method{
		Name: "store",
		Arguments: []*schema.Argument{
			{Name: "wrapped", Type: codegentest.DataType(wrapper, codegentest.BinaryType())},
			{Name: "node", Type: codegentest.DataType(node)},
		},
	}
	if !methodArgumentsContainBinary(method) {
		t.Fatal("expected generic Binary argument to select wire")
	}

	builder := newWireSchemaBuilder()
	builder.collectMethod(method)
	builder.prepareFactoryNames()
	factories := builder.renderFactories()
	var rendered strings.Builder
	for _, factory := range factories {
		rendered.WriteString(factory.Code)
		rendered.WriteString("\n")
	}
	code := rendered.String()
	for _, check := range []string{
		"function createWrapperWireSchema(\n  tItemWireSchema: VrpcWireSchema,",
		"value: tItemWireSchema",
		"createWrapperWireSchema({ kind: 'binary' })",
		"next: { ...createNodeWireSchema(), nullable: true }",
	} {
		if check == "createWrapperWireSchema({ kind: 'binary' })" {
			methodWire := builder.renderMethod(method)
			if !strings.Contains(methodWire.ArgumentsSchema, check) {
				t.Fatalf("expected method wire to contain %q, got:\n%s", check, methodWire.ArgumentsSchema)
			}
			continue
		}
		if !strings.Contains(code, check) {
			t.Fatalf("expected wire factories to contain %q, got:\n%s", check, code)
		}
	}
}

func TestWireSchemaPreservesNullableTypeParameter(t *testing.T) {
	parameter := codegentest.TypeParam("TValue")
	wrapper := &schema.Data{Name: "Wrapper", TypeParameters: []*schema.TypeParameter{parameter}, Members: []*schema.DataMember{
		{Name: "required", Type: codegentest.TypeParamType(parameter)},
		{Name: "optional", Type: codegentest.NullableType(codegentest.TypeParamType(parameter))},
		{Name: "items", Type: codegentest.ListType(codegentest.NullableType(codegentest.TypeParamType(parameter)))},
	}}
	method := &schema.Method{Name: "read", ResultType: codegentest.DataType(wrapper, codegentest.BinaryType())}
	builder := newWireSchemaBuilder()
	builder.collectMethod(method)
	builder.prepareFactoryNames()
	factories := builder.renderFactories()
	if len(factories) != 1 {
		t.Fatalf("factories: %+v", factories)
	}
	code := factories[0].Code
	for _, check := range []string{"required: tValueWireSchema", "optional: { ...tValueWireSchema, nullable: true }", "value: { ...tValueWireSchema, nullable: true }"} {
		if !strings.Contains(code, check) {
			t.Fatalf("missing %q in:\n%s", check, code)
		}
	}
	nullableArgument := &schema.Method{Name: "read", ResultType: codegentest.DataType(wrapper, codegentest.NullableType(codegentest.BinaryType()))}
	if rendered := builder.renderMethod(nullableArgument).ResultSchema; !strings.Contains(rendered, "kind: 'binary', nullable: true") {
		t.Fatalf("nullable argument lost: %s", rendered)
	}
}
