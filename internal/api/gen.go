package api

import (
	"context"
	"fmt"

	"go.yorun.ai/skel/diagnostic"
	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding/golang"
	"go.yorun.ai/skel/internal/codegen/binding/skeleton"
	"go.yorun.ai/skel/internal/codegen/binding/typescript"
	"go.yorun.ai/skel/schema"
)

// MinimumGolangVineVersion is the minimum Vine module version supported by
// generated Go code.
const MinimumGolangVineVersion = golang.MinimumVineVersion

// DefaultGolangVineVersion is the Vine module version used for generated Go
// modules when GolangOption.VineVersion is empty.
const DefaultGolangVineVersion = golang.DefaultVineVersion

// CompileResult contains structured non-fatal diagnostics produced while loading and parsing Skel sources.
type CompileResult struct {
	// Diagnostics contains non-fatal diagnostics produced while parsing.
	Diagnostics []diagnostic.Diagnostic
}

// ApiFilter selects API services and optional local type roots for pruning.
type ApiFilter = codegen.ApiFilter

// GolangOption configures Go generation.
type GolangOption = golang.Option

// TypeScriptOption configures TypeScript generation. AsModule enables module output
// and requires a Module or ModuleScope to name the package.
type TypeScriptOption = typescript.RequestOption

// SkeletonOption configures Skel source generation.
type SkeletonOption = skeleton.Option

// GenerateGolang generates Go source or a standalone Go module from a parsed
// domain. Stale files carrying the skelc generated marker may be removed.
func GenerateGolang(domain *schema.Domain, option GolangOption) error {
	if domain == nil {
		return fmt.Errorf("parsed domain is required")
	}
	codegenOption, err := golang.NormalizeOption(option)
	if err != nil {
		return err
	}
	return golang.Generate(domain, codegenOption)
}

// CompileGolang parses input and generates Go source or a standalone Go module.
// Parsing completes before any generated output is committed.
func CompileGolang(input Input, option GolangOption) (CompileResult, error) {
	compilerOption, err := normalizeInput(input)
	if err != nil {
		return CompileResult{}, err
	}
	codegenOption, err := golang.NormalizeOption(option)
	if err != nil {
		return CompileResult{}, err
	}
	parsed, err := compileInput(context.Background(), input, compilerOption, false)
	if err != nil {
		return CompileResult{}, err
	}
	if err := golang.Generate(parsed.Domain, codegenOption); err != nil {
		return CompileResult{}, err
	}
	return CompileResult{Diagnostics: parsed.Diagnostics}, nil
}

// GenerateTypeScript generates TypeScript source or, with AsModule, a self-contained
// JavaScript package and its declarations. Stale generated files may be removed.
func GenerateTypeScript(domain *schema.Domain, option TypeScriptOption) error {
	if domain == nil {
		return fmt.Errorf("parsed domain is required")
	}
	codegenOption, err := typescript.NormalizeOption(option)
	if err != nil {
		return err
	}
	return typescript.Generate(domain, codegenOption)
}

// CompileTypeScript parses input and generates the requested TypeScript client
// output. Parsing completes before generated output is committed.
func CompileTypeScript(input Input, option TypeScriptOption) (CompileResult, error) {
	compilerOption, err := normalizeInput(input)
	if err != nil {
		return CompileResult{}, err
	}
	codegenOption, err := typescript.NormalizeOption(option)
	if err != nil {
		return CompileResult{}, err
	}
	parsed, err := compileInput(context.Background(), input, compilerOption, false)
	if err != nil {
		return CompileResult{}, err
	}
	if err := typescript.Generate(parsed.Domain, codegenOption); err != nil {
		return CompileResult{}, err
	}
	return CompileResult{Diagnostics: parsed.Diagnostics}, nil
}

// GenerateSkeleton generates a Skel contract from a parsed domain. Stale files
// carrying the skelc generated marker may be removed.
func GenerateSkeleton(domain *schema.Domain, option SkeletonOption) error {
	if domain == nil {
		return fmt.Errorf("parsed domain is required")
	}
	codegenOption, err := skeleton.NormalizeOption(option)
	if err != nil {
		return err
	}
	return skeleton.Generate(domain, codegenOption)
}

// CompileSkeleton parses input and generates a Skel contract. Parsing completes
// before generated output is committed.
func CompileSkeleton(input Input, option SkeletonOption) (CompileResult, error) {
	compilerOption, err := normalizeInput(input)
	if err != nil {
		return CompileResult{}, err
	}
	codegenOption, err := skeleton.NormalizeOption(option)
	if err != nil {
		return CompileResult{}, err
	}
	parsed, err := compileInput(context.Background(), input, compilerOption, false)
	if err != nil {
		return CompileResult{}, err
	}
	if err := skeleton.Generate(parsed.Domain, codegenOption); err != nil {
		return CompileResult{}, err
	}
	return CompileResult{Diagnostics: parsed.Diagnostics}, nil
}
