// Package golang coordinates Go generation and owns target options, imports and
// module metadata. Source rendering and Vine schema adaptation are subpackages.
package golang

import (
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
	"go.yorun.ai/skel/internal/codegen/binding/golang/descriptor"
	"go.yorun.ai/skel/internal/codegen/binding/golang/source"
	"go.yorun.ai/skel/internal/codegen/binding/golang/view"
	"go.yorun.ai/skel/internal/optionvalidation"
	"go.yorun.ai/skel/schema"
)

type _Gen struct {
	domain   *schema.Domain
	view     *view.Domain
	bindings binding.TypeBindings

	mode              view.Mode
	modName           string
	pkgName           string
	asModule          bool
	compilerVersion   string
	vineVersion       string
	vrpcVersion       string
	modulePrefix      string
	goImports         map[string]string
	pubImport         source.Import
	extraDependencies []string
	out               string
	sink              binding.FileSink
}

func render(validated codegen.Input, resolved ResolvedOption, files *binding.FileCollector) error {
	option := resolved.option
	domainName := validated.Schema().Name()
	primary := _GenOption{
		Input:           validated,
		Sink:            files.Sink(""),
		Mode:            view.ModeFull,
		CompilerVersion: option.CompilerVersion,
		ModulePrefix:    option.ModulePrefix,
		Module:          option.Module,
		VineVersion:     option.VineVersion,
		VrpcVersion:     option.VrpcVersion,
		ApiFilter:       option.ApiFilter,
		Imports:         option.Imports,
		Out:             option.Out,
		AsModule:        option.AsModule,
	}
	switch {
	case option.ApiOnly:
		primary.Mode = view.ModeApi
	case option.PubOnly:
		primary.Mode = view.ModePub
	case option.PubOut != "":
		public := primary
		public.Mode = view.ModePub
		public.Out = option.PubOut
		public.Sink = files.Sink("pub")
		public.Module = option.PubModule
		if public.Module == "" {
			public.Module = DefaultPubModuleName(option.ModulePrefix, option.Module, domainName)
		}
		if err := renderPackage(public); err != nil {
			return err
		}
		primary.Mode = view.ModeRegular
		primary.PubImport.Path = public.Module
		primary.ExtraDependencies = []string{public.Module}
	case option.PubImport != "":
		path, err := ImportPath(option.PubImport)
		if err != nil {
			return err
		}
		primary.Mode = view.ModeRegular
		primary.PubImport = source.Import{Path: path, Alias: importPackageName(domainName, true)}
		primary.ExtraDependencies = []string{option.PubImport}
	}
	return renderPackage(primary)
}

func renderPackage(option _GenOption) error {
	gen, err := newGen(option)
	if err != nil {
		return err
	}
	return gen.gen(option.Input)
}

func newGen(option _GenOption) (*_Gen, error) {
	// Backend modes historically validate all mappings. API mode validates
	// only its selected dependencies when generating the module below.
	if option.AsModule && option.Mode != view.ModeApi {
		if _, err := moduleDependencies(_ModuleOption{
			Imports: option.Imports, VineVersion: option.VineVersion,
			CompilerVersion: option.CompilerVersion,
			Api:             option.Mode == view.ModeApi, VrpcVersion: option.VrpcVersion,
			ExtraDependencies: option.ExtraDependencies,
		}); err != nil {
			return nil, err
		}
	}
	g := &_Gen{
		domain:            option.Input.Schema(),
		sink:              option.Sink,
		mode:              option.Mode,
		asModule:          option.AsModule,
		compilerVersion:   option.CompilerVersion,
		vineVersion:       option.VineVersion,
		vrpcVersion:       option.VrpcVersion,
		modulePrefix:      option.ModulePrefix,
		goImports:         option.Imports,
		pubImport:         option.PubImport,
		extraDependencies: option.ExtraDependencies,
		out:               option.Out,
	}
	var err error
	g.view, err = view.FromInput(option.Mode, option.Input, option.ApiFilter)
	if err != nil {
		return nil, err
	}
	domainParts := strings.Split(g.domain.Name(), ".")
	if option.AsModule {
		g.modName = option.Module
		if g.modName == "" {
			g.modName = buildModuleName(g.modulePrefix, domainParts, option.Mode == view.ModePub)
			if option.Mode == view.ModeApi {
				g.modName += "api"
			}
		}
		if g.modName == g.pubImport.Path {
			return nil, optionvalidation.NewValidationError(optionvalidation.FieldGoPublicImport, optionvalidation.RuleInvalid,
				"the public Go package import path must differ from the generated module path")
		}
	}
	fallback := packageNameFallback(domainParts, option.Mode == view.ModePub)
	if option.Mode == view.ModeApi {
		fallback += "api"
	}
	g.pkgName, err = inferPackageName(option.Out, fallback, option.AsModule)
	if err != nil {
		return nil, err
	}
	if err := g.resolveExternalTypeImports(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *_Gen) gen(validated codegen.Input) error {
	if g.asModule {
		imports, err := g.usedModuleImports()
		if err != nil {
			return err
		}
		if err := generateModule(_ModuleOption{
			Out:               g.out,
			Sink:              g.sink,
			Module:            g.modName,
			VineVersion:       g.vineVersion,
			Api:               g.mode == view.ModeApi,
			VrpcVersion:       g.vrpcVersion,
			CompilerVersion:   g.compilerVersion,
			Imports:           imports,
			ExtraDependencies: g.extraDependencies,
		}); err != nil {
			return err
		}
	}
	if err := source.GenerateValidated(validated, source.Option{
		Domain:      g.domain,
		Bindings:    g.bindings,
		View:        g.view,
		Mode:        g.mode,
		PackageName: g.pkgName,
		PubImport:   g.pubImport,
		Out:         g.out,
		Sink:        g.sink,
	}); err != nil {
		return err
	}
	if g.mode == view.ModeApi {
		return nil
	}
	return descriptor.GenerateValidated(validated, descriptor.Option{
		Domain:          g.domain,
		View:            g.view,
		Mode:            g.mode,
		PackageName:     g.pkgName,
		CompilerVersion: g.compilerVersion,
		Out:             g.out,
		Sink:            g.sink,
	})
}
