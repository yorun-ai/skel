package typescript

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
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
	Embedded    string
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
	types := _Types{dist: true, distEmbedded: make(map[string]bool)}
	var result _DistDeclarations
	result.Types.Private = true
	values := map[string]bool{}
	for _, service := range g.apiView.Services {
		names := buildServiceNames(service.Name)
		values[names.FactoryName] = true
		values[names.SpecName] = true
	}
	data := map[string]*schema.Data{}
	enums := map[string]*schema.Enum{}
	dataName := func(d *schema.Data) string { return types.declaredName(d.Domain, transDataName(d)) }
	enumName := func(e *schema.Enum) string { return types.declaredName(e.Domain, transEnumName(e)) }
	for _, d := range g.apiView.Data {
		data[dataName(d)] = d
		name := transDataName(d)
		export := _DistTypeExport{Name: dataName(d), Public: name, Merged: values[name]}
		if export.Merged {
			for _, p := range d.TypeParameters {
				export.Parameters = append(export.Parameters, types.parameterName(p))
			}
		}
		result.Exports = append(result.Exports, export)
	}
	for _, e := range g.apiView.Enums {
		enums[enumName(e)] = e
		name := transEnumName(e)
		result.Exports = append(result.Exports, _DistTypeExport{Name: enumName(e), Public: name, Merged: values[name]})
	}
	// The public view determines the exports. Follow its field and method
	// types through imported declarations without exporting their domains.
	public := map[string]bool{}
	for _, entry := range result.Exports {
		public[entry.Name] = true
	}
	roots := append(codegen.ApiTypeRoots(g.apiView.Data, nil), serviceTypeRoots(g.apiView.Services)...)
	codegen.VisitTypeGraphs(roots, func(t *schema.Type) {
		switch t.Kind {
		case schema.TypeKindData:
			name := dataName(t.Data)
			data[name] = t.Data
			types.distEmbedded[name] = !public[name]
		case schema.TypeKindEnum:
			name := enumName(t.Enum)
			enums[name] = t.Enum
			types.distEmbedded[name] = !public[name]
		}
	})
	embedded := _DataTsPayload{InNamespace: true}
	typeGroup := func(name string) *_DataTsPayload {
		if types.distEmbedded[name] {
			return &embedded
		}
		return &result.Types
	}
	for _, key := range slices.Sorted(maps.Keys(data)) {
		group := typeGroup(key)
		group.Data = append(group.Data, types.castData(data[key]))
	}
	for _, key := range slices.Sorted(maps.Keys(enums)) {
		item := castEnum(enums[key])
		item.Name = key
		group := typeGroup(key)
		group.Enums = append(group.Enums, item)
	}
	if len(embedded.Enums)+len(embedded.Data) > 0 {
		body, err := binding.RenderTemplate(dataTsTemplate, &embedded)
		if err != nil {
			g.renderer.Fail(err)
			return
		}
		result.Embedded = "  " + strings.ReplaceAll(strings.TrimSpace(body), "\n", "\n  ")
	}
	result.Services = types.castServices(g.apiView.Services)
	wire := newWireSchemaBuilder()
	for i, service := range g.apiView.Services {
		for _, method := range service.Methods {
			wire.collectMethod(method)
			entry := &_WireMethod{Name: nameutil.ToLowerCamel(method.Name)}
			if methodArgumentsContainBinary(method) {
				var fields []string
				for _, arg := range method.Arguments {
					fields = append(fields, distWireField(nameutil.ToLowerCamel(arg.Name), arg.Type))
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
	for _, d := range wire.sortedData() {
		var fields, parameters []string
		// When several contract fields have the same wire key, the JavaScript
		// object exposes its last value. Declare that effective shape once.
		fieldIndex := make(map[string]int, len(d.Members))
		for _, m := range d.Members {
			key := nameutil.ToLowerCamel(m.Name)
			field := distWireField(key, m.Type)
			if index, ok := fieldIndex[key]; ok {
				fields[index] = field
			} else {
				fieldIndex[key] = len(fields)
				fields = append(fields, field)
			}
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
