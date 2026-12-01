package typescript

import (
	"fmt"
	"strings"

	"go.yorun.ai/skel/internal/util/nameutil"
	"go.yorun.ai/skel/schema"
)

func (b *_WireSchemaBuilder) renderFactories(annotation string) []*_WireFactory {
	factories := make([]*_WireFactory, 0, len(b.data))
	for _, dataType := range b.sortedData() {
		parameters := make([]string, 0, len(dataType.TypeParameters))
		for _, parameter := range dataType.TypeParameters {
			parameters = append(parameters, b.wireTypeParameterName(parameter)+annotation)
		}

		var signature string
		if len(parameters) == 0 {
			signature = "()"
		} else {
			signature = "(\n  " + strings.Join(parameters, ",\n  ") + ",\n)"
		}

		code := fmt.Sprintf(
			"function %s%s%s {\n  return %s;\n}",
			b.factoryNames[dataType],
			signature,
			annotation,
			b.renderObjectSchema(dataType.Members, 1),
		)
		factories = append(factories, &_WireFactory{Code: code})
	}
	return factories
}

func (b *_WireSchemaBuilder) renderMethod(method *schema.Method) *_WireMethod {
	wireMethod := &_WireMethod{Name: nameutil.ToLowerCamel(method.Name)}
	if methodArgumentsContainBinary(method) {
		members := make([]*schema.DataMember, 0, len(method.Arguments))
		for _, argument := range method.Arguments {
			members = append(members, &schema.DataMember{Name: nameutil.ToLowerCamel(argument.Name), Type: argument.Type})
		}
		wireMethod.ArgumentsSchema = b.renderObjectSchema(members, 3)
	}
	if methodResultContainsBinary(method) {
		wireMethod.ResultSchema = b.renderType(method.ResultType, 3)
	}
	return wireMethod
}

func (b *_WireSchemaBuilder) renderObjectSchema(members []*schema.DataMember, depth int) string {
	var rendered strings.Builder
	rendered.WriteString("{\n")
	rendered.WriteString(indentWire(depth + 1))
	rendered.WriteString("kind: 'object',\n")
	rendered.WriteString(indentWire(depth + 1))
	rendered.WriteString("fields: () => ({")
	if len(members) > 0 {
		rendered.WriteString("\n")
		for _, member := range members {
			rendered.WriteString(indentWire(depth + 2))
			rendered.WriteString(nameutil.ToLowerCamel(member.Name))
			rendered.WriteString(": ")
			rendered.WriteString(b.renderType(member.Type, depth+2))
			rendered.WriteString(",\n")
		}
		rendered.WriteString(indentWire(depth + 1))
	}
	rendered.WriteString("}),\n")
	rendered.WriteString(indentWire(depth))
	rendered.WriteString("}")
	return rendered.String()
}

func (b *_WireSchemaBuilder) renderType(type_ *schema.Type, depth int) string {
	if type_ == nil {
		b.fail("cannot render nil TypeScript wire schema")
		return ""
	}

	var rendered string
	switch type_.Kind {
	case schema.TypeKindScalar:
		kind := "value"
		if type_.Scalar == schema.ScalarBinary {
			kind = "binary"
		}
		rendered = renderSimpleWireSchema(kind, type_.Nullable)
	case schema.TypeKindEnum:
		rendered = renderSimpleWireSchema("value", type_.Nullable)
	case schema.TypeKindTypeParameter:
		rendered = b.wireTypeParameterName(type_.TypeParameter)
		if type_.Nullable {
			rendered = "{ ..." + rendered + ", nullable: true }"
		}
	case schema.TypeKindList:
		rendered = b.renderContainerSchema(
			"list",
			[]string{"value: " + b.renderType(type_.List.Element, depth+1)},
			type_.Nullable,
			depth,
		)
	case schema.TypeKindMap:
		key := "string"
		if type_.Map.Key.Kind == schema.TypeKindScalar && type_.Map.Key.Scalar == schema.ScalarInt {
			key = "int"
		}
		rendered = b.renderContainerSchema(
			"map",
			[]string{
				fmt.Sprintf("key: '%s'", key),
				"value: " + b.renderType(type_.Map.Value, depth+1),
			},
			type_.Nullable,
			depth,
		)
	case schema.TypeKindData:
		arguments := make([]string, 0, len(type_.TypeArguments))
		for _, argument := range type_.TypeArguments {
			arguments = append(arguments, b.renderType(argument, depth))
		}
		name := b.factoryNames[type_.Data]
		if name == "" {
			b.fail("missing TypeScript wire schema factory for %s", type_.Data.Name)
			return ""
		}
		rendered = fmt.Sprintf("%s(%s)", name, strings.Join(arguments, ", "))
		if type_.Nullable {
			rendered = "{ ..." + rendered + ", nullable: true }"
		}
	default:
		b.fail("unsupported TypeScript wire schema type %+v", type_)
	}
	return rendered
}

func (b *_WireSchemaBuilder) renderContainerSchema(
	kind string,
	fields []string,
	nullable bool,
	depth int,
) string {
	var rendered strings.Builder
	rendered.WriteString("{\n")
	rendered.WriteString(indentWire(depth + 1))
	fmt.Fprintf(&rendered, "kind: '%s',\n", kind)
	for _, field := range fields {
		rendered.WriteString(indentWire(depth + 1))
		rendered.WriteString(field)
		rendered.WriteString(",\n")
	}
	if nullable {
		rendered.WriteString(indentWire(depth + 1))
		rendered.WriteString("nullable: true,\n")
	}
	rendered.WriteString(indentWire(depth))
	rendered.WriteString("}")
	return rendered.String()
}

func renderSimpleWireSchema(kind string, nullable bool) string {
	if nullable {
		return fmt.Sprintf("{ kind: '%s', nullable: true }", kind)
	}
	return fmt.Sprintf("{ kind: '%s' }", kind)
}

func (b *_WireSchemaBuilder) wireTypeParameterName(parameter *schema.TypeParameter) string {
	if alias := b.parameterAliases[parameter]; alias != "" {
		return alias
	}
	return nameutil.ToLowerCamel(parameter.Name) + "WireSchema"
}

func indentWire(depth int) string {
	return strings.Repeat("  ", depth)
}
