package typescript

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/codegen/codegentest"
	"go.yorun.ai/skel/schema"
)

func TestDistJavaScriptInvokesServicesWithRecursiveWire(t *testing.T) {
	profile := &schema.Data{Name: "Profile", Domain: "customer", SkelName: "customer.Profile", Kind: schema.DataKindData}
	profile.Members = []*schema.DataMember{
		{Name: "attachment", Type: codegentest.BinaryType()},
		{Name: "next", Type: codegentest.NullableType(codegentest.DataType(profile))},
	}
	// The public service constructor has the same name as a TypeScript wire
	// helper. Both must still work when published in one JavaScript module.
	service := &schema.Service{
		Name: "ProfileWireSchema", SkelName: "orders.ProfileWireSchema",
		Api: true, AuthMode: schema.AuthModeRequired, Audiences: []*schema.ActorAudience{{Actor: "ClientActor"}},
		Methods: []*schema.Method{
			{Name: "ping"},
			{Name: "save", Arguments: []*schema.Argument{{Name: "buyer", Type: codegentest.DataType(profile)}}, ResultType: codegentest.DataType(profile)},
		},
	}
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders", Services: []*schema.Service{service}})
	dir := t.TempDir()
	g := newTestGen(domain, dir, Option{AsModule: true})
	if g.err != nil {
		t.Fatal(g.err)
	}
	g.genDistJavaScript()
	if err := g.renderer.Err(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "dist", "index.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"import ", "@yorun-ai/vrpc", "VrpcWireSchema", "satisfies ", " as const"} {
		if strings.Contains(string(content), invalid) {
			t.Fatalf("unexpected JavaScript dependency or type %q:\n%s", invalid, content)
		}
	}
	runDistJavaScriptTest(t, dir, `
import assert from 'node:assert/strict';
import * as sdk from './dist/index.js';
assert.deepEqual(Object.keys(sdk).sort(), ['ProfileWireSchemaSpec', 'createProfileWireSchema']);
const spec = sdk.ProfileWireSchemaSpec;
const client = sdk.createProfileWireSchema({ invoke: request => request });
const params = { buyer: { attachment: new Uint8Array([1]), next: null } };
const options = { timeoutMs: 37, wire: 'caller-supplied' };
const plain = client.ping(null, options);
assert.equal(plain.methodName, 'ping');
assert.equal(plain.options, options);
const call = client.save(params, options);
assert.equal(call.serviceName, 'orders.ProfileWireSchema');
assert.equal(call.methodName, 'save');
assert.equal(call.params, params);
assert.equal(call.options.timeoutMs, 37);
assert.equal(call.options.wire, spec.wire.save);
assert.equal(call.options.wire.arguments.fields().buyer.fields().attachment.kind, 'binary');
assert.equal(call.options.wire.result.fields().next.nullable, true);
assert.equal(call.options.wire.result.fields().next.fields().next.fields().attachment.kind, 'binary');
`)
}

func TestDistPassesParamsThroughWithContractFieldNames(t *testing.T) {
	first := codegentest.TypeParam("TUserID")
	second := codegentest.TypeParam("TUserId")
	pair := &schema.Data{
		Name: "Pair", Domain: "orders", SkelName: "orders.Pair", Kind: schema.DataKindData, Pub: true,
		TypeParameters: []*schema.TypeParameter{first, second},
		Members: []*schema.DataMember{
			{Name: "fileID", Type: codegentest.TypeParamType(first)},
			{Name: "imageURL", Type: codegentest.TypeParamType(first)},
			{Name: "imageUrl", Type: codegentest.TypeParamType(second)},
		},
	}
	pairType := codegentest.DataType(pair, codegentest.StringType(), codegentest.BinaryType())
	service := &schema.Service{
		Name: "OrdersApiService", SkelName: "orders.OrdersApiService", Api: true, AuthMode: schema.AuthModeRequired,
		Audiences: []*schema.ActorAudience{{Actor: "ClientActor"}},
		Methods:   []*schema.Method{{Name: "save", Arguments: []*schema.Argument{{Name: "itemID", Type: pairType}, {Name: "itemId", Type: codegentest.StringType()}}, ResultType: pairType}},
	}
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders", Data: []*schema.Data{pair}, Services: []*schema.Service{service}})
	dir := t.TempDir()
	g := newTestGen(domain, dir, Option{AsModule: true})
	if err := g.validateDistNames(); err != nil {
		t.Fatal(err)
	}
	g.genDistJavaScript()
	g.genDistDeclarations()
	if err := g.renderer.Err(); err != nil {
		t.Fatal(err)
	}
	declarations, err := os.ReadFile(filepath.Join(dir, "dist", "index.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"itemID: $type$orders$Pair<string, Uint8Array>", "itemId: string;", "readonly itemID:", "readonly itemId:", "readonly fileID: $param$TUserID;", "readonly imageURL: $param$TUserID;", "readonly imageUrl: $param$TUserId;"} {
		if !strings.Contains(string(declarations), want) {
			t.Fatalf("missing %q in declarations:\n%s", want, declarations)
		}
	}
	runDistJavaScriptTest(t, dir, `
import assert from 'node:assert/strict';
import { createOrdersApiService } from './dist/index.js';
const sdk = createOrdersApiService({ invoke: request => request });
const row = { fileID: "id", imageURL: "a", imageUrl: new Uint8Array([1]) };
const params = { itemID: row, itemId: "other", extra: true };
const request = sdk.save(params);
assert.strictEqual(request.params, params);
assert.deepEqual(Object.keys(request.params), ["itemID", "itemId", "extra"]);
const wire = request.options.wire;
assert.deepEqual(Object.keys(wire.arguments.fields()), ["itemID", "itemId"]);
assert.deepEqual(wire.arguments.fields().itemID.fields(), { fileID: { kind: "value" }, imageURL: { kind: "value" }, imageUrl: { kind: "binary" } });
assert.deepEqual(wire.result.fields(), wire.arguments.fields().itemID.fields());
`)
}

func TestDistWireHelpersDisambiguateLocalAndQualifiedNames(t *testing.T) {
	data := func(domain, name, field string) *schema.Data {
		return &schema.Data{
			Name: name, Domain: domain, SkelName: domain + "." + name, Kind: schema.DataKindData,
			Members: []*schema.DataMember{{Name: field, Type: codegentest.BinaryType()}},
		}
	}
	left := data("left.model", "Payload", "fromLeft")
	right := data("right.model", "Payload", "fromRight")
	local := data("orders", "LeftModelPayload", "fromLocal")
	service := &schema.Service{
		Name: "Orders", SkelName: "orders.Orders", Api: true, AuthMode: schema.AuthModeRequired,
		Audiences: []*schema.ActorAudience{{Actor: "ClientActor"}},
		Methods: []*schema.Method{{Name: "save", Arguments: []*schema.Argument{
			{Name: "a", Type: codegentest.DataType(left)},
			{Name: "b", Type: codegentest.DataType(right)},
			{Name: "c", Type: codegentest.DataType(local)},
		}}},
	}
	domain := buildSchemaDomainForTest(t, schema.DomainSpec{Name: "orders", Data: []*schema.Data{local}, Services: []*schema.Service{service}})
	dir := t.TempDir()
	g := newTestGen(domain, dir, Option{AsModule: true})
	if g.err != nil {
		t.Fatal(g.err)
	}
	g.genDistJavaScript()
	if err := g.renderer.Err(); err != nil {
		t.Fatal(err)
	}
	runDistJavaScriptTest(t, dir, `
import assert from 'node:assert/strict';
import { OrdersSpec } from './dist/index.js';
const fields = OrdersSpec.wire.save.arguments.fields();
assert.deepEqual(Object.keys(fields.a.fields()), ['fromLeft']);
assert.deepEqual(Object.keys(fields.b.fields()), ['fromRight']);
assert.deepEqual(Object.keys(fields.c.fields()), ['fromLocal']);
`)
}

func runDistJavaScriptTest(t *testing.T, dir, script string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node.js unavailable for ESM invocation")
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"type":"module"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--input-type=module", "--eval", script)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("invoke generated ESM: %v\n%s", err, output)
	}
}
