package typescript

import (
	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/schema"
)

type _Gen struct {
	types    _Types
	domain   *schema.Domain
	bindings binding.TypeBindings

	moduleScope string
	tsImports   map[string]string
	err         error
	apiView     *codegen.PublicView

	renderer *binding.Renderer
}

func newGen(input codegen.Input, outputDir string, option Option, sink binding.FileSink) *_Gen {
	domain := input.Schema()
	g := &_Gen{
		domain:      domain,
		moduleScope: option.ModuleScope,
		tsImports:   option.Imports,
		renderer:    binding.NewRendererWithSink(outputDir, sink),
	}
	decls := input.Declarations()
	g.apiView = &codegen.PublicView{Enums: decls.Enums, Data: decls.Data, Services: decls.Services}
	if !option.AsModule {
		g.resolveExternalTypeImports()
	}
	g.types = _Types{bindings: g.bindings}
	return g
}

func (g *_Gen) generate() {
	if g.hasApiDeclarations() {
		g.genDataTs()
		g.genSpecTs()
		g.genServiceTs()
	}
	g.genIndex()
}

func (g *_Gen) hasApiDeclarations() bool {
	return len(g.apiView.Enums) > 0 || len(g.apiView.Data) > 0 || len(g.apiView.Services) > 0
}
