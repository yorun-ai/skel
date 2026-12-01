package typescript

import (
	_ "embed"
	"strconv"

	"go.yorun.ai/skel/schema"
)

const specTsFilename = "spec.ts"

//go:embed tpl/spec.ts.tpl
var specTsTemplate string

type _SpecTsPayload struct {
	JavaScript    bool
	HasWire       bool
	WireFactories []*_WireFactory
	Services      []*_Service
}

func (g *_Gen) genSpecTs() {
	payload := g.buildSpecPayload(false)
	g.renderTs(specTsFilename, specTsTemplate, payload)
}

func (g *_Gen) buildSpecPayload(javaScript bool) *_SpecTsPayload {
	serviceTokens := g.apiView.Services
	services := g.types.castServices(serviceTokens)
	builder := newWireSchemaBuilder()
	for _, service := range serviceTokens {
		for _, method := range service.Methods {
			builder.collectMethod(method)
		}
	}
	builder.prepareFactoryNames()
	annotation := ": VrpcWireSchema"
	if javaScript {
		annotation = ""
		// The ESM shares one scope with the service constructors. A qualified
		// helper for left.model.Payload can also match a local LeftModelPayload.
		// Reserve '$' for private names and number ties in Skel-name order.
		counts := make(map[string]int)
		builder.parameterAliases = make(map[*schema.TypeParameter]string)
		for _, data := range builder.sortedData() {
			name := "$" + builder.factoryNames[data]
			counts[name]++
			if n := counts[name]; n > 1 {
				name += "$" + strconv.Itoa(n)
			}
			builder.factoryNames[data] = name
			// Only a private ESM helper needs a fresh identifier when two
			// generic parameters normalize to the same JavaScript name.
			seen := make(map[string]bool)
			for _, p := range data.TypeParameters {
				local := builder.wireTypeParameterName(p)
				if seen[local] {
					builder.parameterAliases[p] = "$" + p.Name
				}
				seen[local] = true
			}
		}
	}

	hasWire := false
	for serviceIndex, service := range serviceTokens {
		for _, method := range service.Methods {
			if !methodArgumentsContainBinary(method) && !methodResultContainsBinary(method) {
				continue
			}
			hasWire = true
			services[serviceIndex].WireMethods = append(
				services[serviceIndex].WireMethods,
				builder.renderMethod(method),
			)
		}
	}
	if builder.err != nil && g.err == nil {
		g.err = builder.err
	}

	return &_SpecTsPayload{
		JavaScript:    javaScript,
		HasWire:       hasWire,
		WireFactories: builder.renderFactories(annotation),
		Services:      services,
	}
}
