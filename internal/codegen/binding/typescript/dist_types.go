package typescript

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/util/nameutil"
	"go.yorun.ai/skel/schema"
)

//go:embed tpl/dist.d.ts.tpl
var distDeclarationsTemplate string

type _DistDeclarations struct {
	Types       _DataTsPayload
	Exports     []_DistTypeExport
	Services    []*_Service
	WireAliases []_DistWireAlias
}

type _DistTypeExport struct {
	Name, Public string
	// Direct aliases can share a name with a declared value. A re-export
	// would conflict with that value even though it forwards only a type.
	Merged     bool
	Parameters []string
}

type _DistWireAlias struct{ Name, Body string }

func (g *_Gen) genDistDeclarations() {
	types := _Types{dist: true, bindings: g.bindings}
	var result _DistDeclarations
	result.Types.Private = true
	result.Types.TypeImports = types.buildExternalTypeImports(codegen.ApiTypeRoots(g.apiView.Data, g.apiView.Services))
	// A validated npm scope can contain an apostrophe inside the import literal.
	for _, imp := range result.Types.TypeImports {
		imp.Path = strings.ReplaceAll(imp.Path, "'", `\'`)
	}
	values := map[string]bool{}
	for _, service := range g.apiView.Services {
		names := buildServiceNames(service.Name)
		values[names.FactoryName] = true
		values[names.SpecName] = true
	}
	for _, d := range g.apiView.Data {
		item := types.castData(d)
		result.Types.Data = append(result.Types.Data, item)
		name := transDataName(d)
		export := _DistTypeExport{Name: item.Name, Public: name, Merged: values[name]}
		if export.Merged {
			for _, p := range d.TypeParameters {
				export.Parameters = append(export.Parameters, types.parameterName(p))
			}
		}
		result.Exports = append(result.Exports, export)
	}
	for _, e := range g.apiView.Enums {
		item := castEnum(e)
		name := item.Name
		item.Name = types.declaredName(e.Domain, name)
		result.Types.Enums = append(result.Types.Enums, item)
		result.Exports = append(result.Exports, _DistTypeExport{Name: item.Name, Public: name, Merged: values[name]})
	}
	sort.Slice(result.Types.Data, func(i, j int) bool { return result.Types.Data[i].Name < result.Types.Data[j].Name })
	sort.Slice(result.Types.Enums, func(i, j int) bool { return result.Types.Enums[i].Name < result.Types.Enums[j].Name })
	result.Services = types.castServices(g.apiView.Services)
	wire := newWireSchemaBuilder()
	for i, service := range g.apiView.Services {
		for _, method := range service.Methods {
			wire.collectMethod(method)
			entry := &_WireMethod{Name: nameutil.ToLowerCamel(method.Name)}
			if methodArgumentsContainBinary(method) {
				var fields []string
				for _, arg := range method.Arguments {
					fields = append(fields, distWireField(arg.Name, arg.Type))
				}
				entry.ArgumentsSchema = distWireObject(fields)
			}
			if methodResultContainsBinary(method) {
				entry.ResultSchema = distWireType(method.ResultType)
			}
			if entry.ArgumentsSchema != "" || entry.ResultSchema != "" {
				result.Services[i].WireMethods = append(result.Services[i].WireMethods, entry)
			}
		}
	}
	wire.prepareFactoryNames()
	wireNames := _DistSymbols{}
	for _, d := range wire.sortedData() {
		if err := wireNames.add(d.Domain+"."+transDataName(d), "data "+d.Domain+"."+d.Name, d.Pos); err != nil {
			g.renderer.Fail(err)
			return
		}
		var fields, parameters []string
		for _, m := range d.Members {
			fields = append(fields, distWireField(m.Name, m.Type))
		}
		for _, p := range d.TypeParameters {
			parameters = append(parameters, types.parameterName(p))
		}
		result.WireAliases = append(result.WireAliases, _DistWireAlias{
			Name: distGeneric(distWireName(d), parameters), Body: distWireObject(fields),
		})
	}
	g.renderTs("dist/index.d.ts", "{{define \"data\"}}"+dataTsTemplate+"{{end}}"+distDeclarationsTemplate, &result)
}

// A private type alias models each lazy data wire factory. Referencing these
// aliases keeps recursive fields and generic substitutions finite.
func distWireName(d *schema.Data) string {
	return "$wire$" + strings.ReplaceAll(d.Domain, ".", "$") + "$" + transDataName(d)
}

func distGeneric(name string, arguments []string) string {
	if len(arguments) == 0 {
		return name
	}
	return name + "<" + strings.Join(arguments, ", ") + ">"
}

func distWireField(name string, t *schema.Type) string {
	return "readonly " + name + ": " + distWireType(t) + ";"
}

func distWireObject(fields []string) string {
	return "{ readonly kind: 'object'; readonly fields: () => { " + strings.Join(fields, " ") + " }; }"
}

func distWireType(t *schema.Type) string {
	var body string
	switch t.Kind {
	case schema.TypeKindData:
		args := make([]string, 0, len(t.TypeArguments))
		for _, arg := range t.TypeArguments {
			args = append(args, distWireType(arg))
		}
		body = distGeneric("$Skel."+distWireName(t.Data), args)
	case schema.TypeKindTypeParameter:
		body = (_Types{dist: true}).parameterName(t.TypeParameter)
	case schema.TypeKindList:
		body = "{ readonly kind: 'list'; readonly value: " + distWireType(t.List.Element) + " }"
	case schema.TypeKindMap:
		key := "string"
		if t.Map.Key.Kind == schema.TypeKindScalar && t.Map.Key.Scalar == schema.ScalarInt {
			key = "int"
		}
		body = fmt.Sprintf("{ readonly kind: 'map'; readonly key: '%s'; readonly value: %s }", key, distWireType(t.Map.Value))
	default:
		kind := "value"
		if t.Kind == schema.TypeKindScalar && t.Scalar == schema.ScalarBinary {
			kind = "binary"
		}
		body = "{ readonly kind: '" + kind + "' }"
	}
	if t.Nullable {
		return body + " & { readonly nullable: true }"
	}
	return body
}
