// Package typescript generates TypeScript source or a self-contained JavaScript
// package from a validated schema.
package typescript

import (
	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
)

func render(input codegen.Input, option Option, sink binding.FileSink) error {
	selected, err := input.Select(codegen.Selection{Surface: codegen.SurfaceAPI, API: option.ApiFilter})
	if err != nil {
		return err
	}
	gen := newGen(selected, option.Out, option, sink)
	if gen.err != nil {
		return gen.err
	}
	if option.AsModule {
		if err := gen.validateDistNames(); err != nil {
			return err
		}
		gen.genDistJavaScript()
		gen.genDistDeclarations()
	} else {
		gen.generate()
	}
	if gen.err != nil {
		return gen.err
	}
	if err := gen.renderer.Err(); err != nil || !option.AsModule {
		return err
	}
	packageName := option.Module
	if packageName == "" {
		packageName = buildPackageName(option.ModuleScope, gen.domain.Name())
	}
	var imports []string
	for _, domain := range codegen.ExternalDomains(codegen.ApiTypeRoots(gen.apiView.Data, gen.apiView.Services)) {
		if spec := option.Imports[domain]; spec != "" {
			imports = append(imports, spec)
		} else if option.ModuleScope != "" {
			imports = append(imports, buildPackageName(option.ModuleScope, domain))
		}
	}
	return generateModule(gen.renderer, packageName, imports)
}
