# Skel

[![License](https://img.shields.io/github/license/yorun-ai/skel)](LICENSE)
[![Version](https://img.shields.io/github/v/release/yorun-ai/skel?label=version&cacheSeconds=300)](https://github.com/yorun-ai/skel/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/yorun-ai/skel)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/go.yorun.ai/skel/api.svg)](https://pkg.go.dev/go.yorun.ai/skel/api)
[![CI](https://github.com/yorun-ai/skel/actions/workflows/ci.yml/badge.svg)](https://github.com/yorun-ai/skel/actions/workflows/ci.yml)

**English** | [简体中文](README.zh-CN.md)

Skel provides the contract language and Go APIs in `go.yorun.ai/skel`. The compiler executable is named `skelc`.

skelc is the compiler and command-line tool for the Skel contract language. Use `.skel` files to describe the domain data, services, events, and entry points of a Vine application, then generate Go server code, TypeScript clients, and public contracts for other domains.

When building a Vine application, skelc helps you:

- Keep server and client types and service contracts in one source of truth
- Catch syntax, naming, type, and cross-domain reference errors before generation
- Generate a Go module and TypeScript clients ready to add to a project
- Publish domain boundaries marked `pub`; use `ext service` for external implementations and `ext event` for external emitters
- Format and validate contracts
- Generate vRPC transport metadata for Binary parameters so applications can transfer binary data efficiently with CBOR

## Install

skelc and generated Go modules require Go 1.27.0 or later:

```bash
go install go.yorun.ai/skel/cmd/skelc@latest
skelc version
```

## Five-Minute Quick Start

Create `user.skel`:

```skel
domain demo.user

pub actor ClientActor {}

pub data User {
    id: int
    name: string
}

api service UserApiService {
    for ClientActor
    auth required

    method getUser {
        input {
            userId: int
        }
        output User?
    }
}
```

This defines an API service called through portal. `pub service` instead exposes a backend contract across domains; `pub` and `api` cannot be combined. API services must explicitly declare a service-level `auth required`, `auth optional`, or `auth anonymous`. Every API service must declare at least one `for Actor`, including anonymous APIs.

Validate and format the contract first:

```bash
skelc check --skel-in ./user.skel
skelc format --skel-in ./user.skel
```

Generate a standalone module for the Go server:

```bash
skelc gen go-module \
  --skel-in ./user.skel \
  --go-out ./generated/user-go \
  --go-module example.com/generated/user
```

Generate types and a service client for a TypeScript application:

```bash
skelc gen ts --api \
  --skel-in ./user.skel \
  --ts-out ./generated/user-ts
```

The TypeScript output contains:

```text
generated/user-ts/
├── data.ts       # data and enum types
├── spec.ts       # vRPC service descriptions
├── service.ts    # service client factories
└── index.ts      # public exports
```

After adding the generated directory to a TypeScript project, create the service with an already configured `VrpcClient`:

```ts
import { createUserApiService } from './generated/user-ts';

const userService = createUserApiService(client);
const user = await userService.getUser({ userId: 1001 });
```

Both source and module clients use the exact argument names declared in Skel. For an input named `itemID`, pass `{ itemID: value }`. When upgrading from v0.35.0, update callers that used `itemId` for that input. Binary wire schemas also use the declared field names.

Add `--ts-as-module` to generate a distributable ES module with TypeScript declarations.

```bash
skelc gen ts --api --ts-as-module \
  --ts-module @example/user-api --skel-in ./user.skel --ts-out ./generated/user-api
```

skelc writes `package.json`, `dist/index.js` and `dist/index.d.ts` directly. Applications import service factories from the package and supply their own vRPC client. The generated module has no automatic `@yorun-ai/vrpc` peer.

Supply each imported contract with `--skel-import domain=PATH`. When the API uses types from another domain, map it to its npm package with `--ts-import` or derive the name with `--ts-module-scope`. For example, `--ts-import 'identity.user=@example/identity@^2.0.0'` imports the types from `@example/identity` and records that package as a peer at `^2.0.0`. An unversioned mapping records `*`. If your v0.36.0 command supplied only the external contract, add the npm mapping or scope and install the peer in the consuming project.

In Go, set `ApiOnly: true, AsModule: true` on `api.TypeScriptOption` and provide `Module` or `ModuleScope`. When upgrading from v0.35.0 or earlier, import the package by name. Consumers that read a root `.ts` file directly can use source generation without `--ts-as-module`.

Filter API client generation by fully qualified actor name with repeatable `--actor demo.user.ClientActor` flags; omitting the flag generates all API services. Go integrations set `ApiFilter: api.ApiFilter{Actors: []string{"demo.user.ClientActor"}}` on `GolangOption` or `TypeScriptOption` with `ApiOnly` enabled.

Generation supports shared output directories. Every generated file carries a
`Code generated by skelc. DO NOT EDIT.` marker near its top. skelc preserves
files without this marker and removes marked files that are no longer part of
the current output. A file at a path generated by the current run is always
overwritten. Every target is staged before commit; if any target fails, files
already changed by that generation run are rolled back.

A runnable version of this walkthrough lives in [`examples/quickstart`](examples/quickstart). From a repository checkout, validate the contract and generate every supported target with:

```bash
./examples/quickstart/generate.sh
```

For broader language coverage, [`examples/commerce`](examples/commerce)
contains two domains and demonstrates imports, generic data, configuration,
events, resources and permissions, web capabilities, and tasks:

```bash
./examples/commerce/generate.sh
```

## Common Workflows

All language rules apply by default, including explicit service modifiers and API/web authentication modes. `--strict`, Go `Input.Strict`, and LSP strict settings remain available for future migration checks; they currently produce the same validation results as the default mode. See the [CLI reference](https://skel.yorun.ai/docs/cli#strict-mode).

### Give a web a stable frontend mount path

Use `mount /path` when a web serves a frontend build whose public URL prefix
must remain stable across builds and deployments:

```skel
web ConsoleWeb {
    for ClientActor
    auth required
    mount /console
}
```

The mount is a fixed, immutable path prefix for the frontend entry point and
its static assets. Keep it unchanged when clients, bookmarks, CDN rules, or
reverse-proxy configuration depend on that prefix. Omitting `mount` leaves the
web unrestricted by a declared mount path; `mount /` explicitly declares the
root path. Changing the value is a breaking web contract change.

### Organize a Domain as a Directory

As a contract grows, split the same domain across multiple files:

```text
skel/
├── domain.skel
├── actor.skel
├── data.skel
└── service.skel
```

`domain.skel` may contain only the domain declaration and an optional `@desc`. Every other file must also begin with the same domain declaration. Pass the whole directory to `--skel-in`:

```bash
skelc check --skel-in ./skel
```

### Generate a Public Contract

Extract declarations marked `pub` into shareable Skel:

```bash
skelc gen skel \
  --pub \
  --skel-in ./skel \
  --skel-out ./generated/public-skel
```

TypeScript generation requires `--api` and rejects `--pub`. By default, API clients include API services and their data dependencies, plus explicitly public data and enums for cross-domain imports. Add `--prune` with repeatable `--actor domain.Actor` and/or `--name domain.Type` roots to retain only their type closure. Type-only roots select no services; `--name` requires `--prune`, and pruning requires at least one root. `--name` replaces `--type`; update existing invocations to the new spelling. These options apply to Go, Go module and TypeScript API output.

### Reference Other Domains

After declaring an `import` in `.skel`, generation commands use repeatable `--skel-import domain=PATH` options to provide the complete transitive dependency graph. skelc analyzes every dependency but generates code only for the `--skel-in` target. Map direct Go package dependencies with `--go-import` or `--go-module-prefix`. TypeScript clients use `--ts-import`; module generation also supports `--ts-module-scope`. `schema dep --api` accepts the same `--prune`, `--actor`, `--name` and `--skel-import` selection options and reports selected local declarations and external type dependencies as JSON. Query and generation share the same selection rules. `schema list --pub` and `schema list --api` also accept dependency mappings and list declarations from the corresponding generation view. `schema get` resolves imports by default and requires all necessary dependency mappings. Use `schema get --shallow` to preserve opaque external references; it rejects dependency mappings. Default `schema list` remains shallow. See the [CLI reference](https://skel.yorun.ai/docs/cli) for complete examples.

### Inspect, Diff, and Format

Go callers can use `api.ScanImports(api.ScanOption{SkelIn: "./skel"})` to inspect direct imports without loading dependencies. The result includes imports, explicit aliases, source positions and non-fatal diagnostics. `ScanImportsContext` supports cancellation; callers collect transitive imports themselves.

```bash
skelc scan imports --skel-in ./skel
skelc schema list --skel-in ./skel
skelc schema list data --skel-in ./skel
skelc schema get data demo.user.User --skel-in ./skel
skelc schema diff --skel-in ./skel
skelc schema diff --baseline-skel-in ./previous/skel --skel-in ./skel
skelc format --skel-in ./skel
skelc format --check --skel-in ./skel
```

All non-LSP commands emit one pretty-printed JSON result on stdout; help remains
text, and LSP uses JSON-RPC. `schema list` returns a JSON array of declaration
summaries, while `schema get TYPE SKEL_NAME` returns one complete normalized
declaration object or JSON `null` when that declaration does not exist; both are
successful query results. Without view flags, `schema list` inspects the complete domain.
Use `--pub` or `--api` to list a generation view, with API selection via
`--actor`, `--prune` and `--name` using the same rules as generation. The optional
positional `TYPE` filters the result after selection. Each entry retains its original
`pub` marker, including private types pulled into a view by references. Empty lists
are `[]`; imported declarations are not included.

`schema diff` returns a structured JSON report, classifies changes as
`COMPATIBLE`, `DANGEROUS`, or `BREAKING`, and always includes every detected
change. Each item also carries an independent `change` value of `ADDED`,
`REMOVED`, or `MODIFIED`. A domain-name change represents replacement of the
schema identity: diff emits one `domain.name.changed` `BREAKING` / `MODIFIED`
item and does not expand declaration or member changes beneath it. A diff accepts
only Skel source files or directories; snapshots are not diff inputs. `--skel-in`
selects the candidate. When `--baseline-skel-in` is omitted, skelc finds the
candidate's Git repository and reads the same path from `HEAD`, so the default
diff compares the latest committed version against the working tree. If the
repository, commit history, or path at `HEAD` is unavailable, provide an explicit
`--baseline-skel-in`.

A satisfied result returns exit code `0`; `check` and `format --check` return `1`
after completing with an unsatisfied result, and a command failure returns `2`.
A completed diff returns exit code `0` regardless of its compatibility result.
Failures write a JSON object with stable `code` and human-readable `message`
fields to stdout; stderr is reserved for zero or more logs and diagnostics,
encoded as JSONL by default. Use `--log-format text` for human-readable stderr.
Public result and error types are available from `go.yorun.ai/skel/cmd/skelc/output`.

`format` modifies files in place after validating all inputs and returns
`{changed,files}`. Use `--check` to report unformatted files and exit `1`
without modifying them. Formatting stages every changed file before committing
the batch, preserves file ownership, mode, and supported extended metadata, and
restores files already replaced if a later write or durability sync fails. It
applies one canonical style: four-space indentation, compact type and permission
punctuation, one space after field and argument colons, compact empty blocks,
and one blank line between top-level declarations. Declaration order and
comment or string values are preserved.

`check` returns `{valid,diagnostics}`. It recovers at declaration, block-member,
closing-brace, and decorator boundaries and reports up to 50 independent syntax
and semantic diagnostics per domain in one run. Invalid declarations are
isolated so dependent errors do not cascade. Diagnostics include a stable code,
severity, exact range, related locations, and an optional fix suggestion.

`skelc lsp` runs the language server over stdio and provides:

- Recoverable syntax and workspace-wide semantic diagnostics, with quick fixes
- Editor formatting, keyword and type completion, and declaration hover details
- Hierarchical document and workspace symbols, and definition and reference navigation
- Safe rename of top-level declarations
- Schema compatibility diagnostics, a CodeLens entry point, and the `skel.schema.diff` execute command

Compatibility checks compare the current in-memory domain with the same source
file or directory at Git `HEAD`, or with an explicitly configured baseline.
`BREAKING`, `DANGEROUS`, and optionally `COMPATIBLE` changes map to warning,
information, and hint diagnostics, and the command always returns the complete
structured report. Duplicate declarations include the first declaration as
related information.

Semantic analysis uses the current in-memory contents of every document, and
merges same-domain files within a source directory only when it contains
`domain.skel`; otherwise each file is an independent input. Like `skelc check`,
it leaves imports unresolved, so full import-graph validation happens during
generation with explicit import path mappings. Parsed syntax trees are cached,
and superseded analysis is cancelled immediately.

## Programmatic API

`go.yorun.ai/skel/types/codec` provides shared `MarshalJSON`, `UnmarshalJSON`,
`MarshalCBOR`, and `UnmarshalCBOR` payload operations, including native UUID text
encoding. vRPC envelopes and Vine payloads reuse these rules.

`go.yorun.ai/skel/types` provides portable Go values such as `types.Decimal`,
`types.Timestamp`, their constructors, and JSON/CBOR encodings. UUIDs use native
`uuid.UUID`; `types.UUID` and `types.NewUUID` are deprecated.
Backend and API Go output share these types. Generated modules require the Skel
compiler version used for generation; development builds require a local workspace
or module replacement. See the [types example](types/example_test.go).

`go.yorun.ai/skel/tag` reads generated Go struct metadata through `IsSensitive`,
`IsIdentifier`, and `Index`. It accepts `reflect.StructTag`; runtime consumers
apply redaction, actor identity, and argument-index validation themselves.

Go programs can invoke generation through `go.yorun.ai/skel/api` without importing implementation packages:

Import `go.yorun.ai/skel/api` and use the `api` package for source inspection, compilation, and generation. Move existing root-package toolchain imports to `go.yorun.ai/skel/api` and replace `skel.` references with `api.`; The CLI wire contract moves to `go.yorun.ai/skel/cmd/skelc/output`; Semantic declarations now live in `go.yorun.ai/skel/schema`; runtime metadata lives in `go.yorun.ai/skel/descriptor`. The executable name and CLI commands remain `skelc`.

```go
result, err := api.CompileGolang(
	api.Input{
		SkelIn: "./skel",
		SkelImports: map[string]string{
			"shared.types": "../shared/skel",
		},
	},
	api.GolangOption{
		CompilerVersion: "v0.19.2",
		Out:             "./generated/user-go",
		AsModule:        true,
		Module:          "example.com/generated/user",
		VineVersion:     api.DefaultGolangVineVersion,
	},
)
if err != nil {
	return err
}
for _, diagnostic := range result.Diagnostics {
	log.Printf("%s [%s] %s", diagnostic.Severity, diagnostic.Code, diagnostic.Message)
}
```

`CompilerVersion` is required for backend Go output and must identify the actual skelc dependency version, at least `v0.17.1` (adjust the example to your pinned version). The CLI fills it automatically. Use `v0.0.0-dev` only when running a development build.

The API also provides `CompileTypeScript` and `CompileSkeleton`. Parser and loader warnings use the same structured diagnostic model instead of a separate string list. Diagnostic types and stable code constants are provided by `go.yorun.ai/skel/diagnostic`; use that package directly instead of root-package aliases. Built-in and custom generators share the `codegen` SDK for validated inputs, selection and managed output.

Generation marks ownership in every generated file, atomically replaces individual outputs, rolls back every affected target when a commit fails, removes stale marked files, and preserves unmarked files in a shared output directory.

Go integrations decode schema list/get JSON into the types exposed by
`go.yorun.ai/skel/cmd/skelc/output`, and diff JSON into
`go.yorun.ai/skel/schema/diff.Report`, using `encoding/json`.
For programmatic inspection, `go.yorun.ai/skel/api` returns semantic schemas
directly; no JSON conversion is needed.

Custom bindings written in Go use `go.yorun.ai/skel/codegen`. Call `api.Parse`,
then `codegen.Prepare(domain, selection)` to validate, refresh effective policies,
and select a generation view.
`schema` is the shared semantic graph; `codegen.Input` provides selected declarations,
fully qualified lookups, type roots and external dependencies without a second set
of declaration types. Keep the schema read-only after preparation and keep target
names and imports in your binding. `WalkTypeGraphs` handles recursive declarations;
`InstantiateMembers` substitutes generic arguments without expanding named types.

Implement `codegen.Generator.Generate(context.Context, codegen.Input) ([]codegen.File, error)`.
`codegen.Generate` returns a validated, deterministically ordered file set without
writing files. `codegen.Run` publishes it with stale-file cleanup and multi-target
rollback. Files use relative paths; map their `Target` names to output directories.
For another language's source files, set `File.CommentPrefix` (for example `#` for
Python) so the SDK can mark file ownership. Generated paths replace existing files;
unrelated unmarked files are preserved. Output directories must not overlap.

`api.NewGolangGenerator`, `NewTypeScriptGenerator` and `NewSkeletonGenerator` return
the built-in bindings using the same interface. They select the surface configured
in their options from the input's complete graph. Their `Out` options provide naming
context; `codegen.Run` supplies actual destinations. Go split output uses targets
`""` and `"pub"`; other output uses `""`. Existing `GenerateGolang`,
`GenerateTypeScript` and `GenerateSkeleton` use the same SDK runner and accept one
shared parsed domain. See the [custom binding example](codegen/example_test.go).


Source tools can call `Check` (unresolved imports allowed), `ScanImports`,
`FormatSource`, and `FormatFiles`. `Check` returns source errors in
`Diagnostics` with `Valid: false`; `Parse` and schema queries return an error
for invalid contracts. `FormatFiles` returns a validated, read-only replacement
plan; it never writes files. Callers own any write transaction.

`QuerySchema` returns a semantic `*schema.Domain` in `SchemaQueryResult.Domain`.
Its default view retains unresolved imports, including their names and aliases;
`Pub`, `Api`, or `ResolveImports` resolves the complete import graph. Unresolved
inspection rejects dependency mappings. Use `domain.Declarations()` and
`domain.Find(kind, skelName)` to inspect existing schemas, and
`diff.Compare(baseline, candidate)` from `go.yorun.ai/skel/schema/diff` to compare
them directly. Comparison uses named reference identities and ignores positions
and derived hashes when determining equality. `DiffSchemaSources` accepts an
explicit `Baseline` input or, when omitted, compares a filesystem candidate
against Git HEAD. Baselines and candidates must satisfy the same language rules.
Frozen candidates require an explicit baseline.

Parsed methods retain declared `AuthMode` and `Require` alongside `EffectiveAuthMode` and
`EffectiveRequire`. Effective authentication applies service inheritance; effective
requirements conjoin service and method policies. Within each group, permission
codes precede nested groups, which precede resource checks; relative order within
each category and argument bindings are preserved. This also works with unresolved
imports without resolving their check targets. For programmatically edited schemas, call
`schema.PopulateEffectivePolicies(domain)` before sharing the graph read-only.
`schema.ComputeEffectivePolicy(service, method)` computes without mutation.
`schema.ValidateEffectivePolicy(domain)` and
`descriptor.ValidateEffectivePolicy(domain)` only check stored derived values
against declarations; they do not repair them or authorize requests. Runtime
descriptors use `EffectiveAuthMode` and `EffectiveRequire` for these values.

Set `Input.Sources` (or the inspection option's `Sources`) to a complete
`map[string][]byte` snapshot for in-memory inputs. Paths are logical file paths;
relative paths resolve against the working directory, and directories follow
the same `domain.skel` layout as disk inputs. Nil uses disk; a non-nil snapshot
never falls back to disk, including for imported domains. `SkelImports` still
maps domain names to logical snapshot paths. Duplicate normalized paths are
rejected. Parsing, generation, inspection and dependency queries share this input
contract. Read APIs also have `Context` variants for cancellation.

## skelc, Vine, and vRPC

skelc reads contracts and generates code; it is not the application runtime:

- Generated Go code uses native `uuid.UUID` and other extended scalar values from `go.yorun.ai/skel/types`; backend services use `go.yorun.ai/vine` and API clients use `go.yorun.ai/vrpc`
- TypeScript source clients import types from `@yorun-ai/vrpc`. Distribution packages declare the vRPC client interface they use.
- Runtime capabilities such as a CBOR codec are configured by the application when it creates a vRPC client; skelc does not bundle them into generated code

After upgrading skelc, regenerate the code and run type checks and tests in its consumers. Skel syntax, CLI behavior, diagnostic formats, and generated APIs are compatibility boundaries.

## Command Overview

```text
check          validate Skel definitions
format         format Skel definitions in place
lsp            run the Skel language server over stdio
schema         list, inspect, or diff semantic schemas
gen skel       generate public Skel contracts
gen go         generate code inside an existing Go module
gen go-module  generate a standalone Go module
gen ts         generate TypeScript types and clients
version        show skelc and default Vine version information
```

Run `skelc --help` or `skelc <command> --help` for all options supported by the installed version.

## Documentation

- [Skel language reference](https://skel.yorun.ai/docs/syntax)
- [CLI reference](https://skel.yorun.ai/docs/cli)
- [TypeScript generation](https://skel.yorun.ai/docs/generation/typescript)
- [Changelog](CHANGELOG.md)
- [Skel site source](https://github.com/yorun-ai/skel-site)
- [Editor support and VS Code extension](https://github.com/yorun-ai/skel-editor-support)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and [AGENTS.md](AGENTS.md) for the repository layout and development conventions.

skelc follows [Semantic Versioning](https://semver.org/) and is open source under the [Apache License 2.0](LICENSE).
