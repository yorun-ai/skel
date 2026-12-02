# Changelog

All notable changes to skelc are documented in this file.

The project follows [Semantic Versioning](https://semver.org/). The public version history starts at `v0.9.0`; versions from the former private repository are not part of the public release history.

## [Unreleased]

## [0.39.0] - 2026-12-02

### Added

- Use `--go-pub-import PACKAGE[@version]` with `gen go` and `gen go-module`
  to generate backend code against a public Go package from the same Skel
  domain. The backend reuses public types while generating server interfaces.
  Standalone backend modules record the public dependency in `go.mod`.
  Go callers can set `api.GolangOption.PubImport`.

### Fixed

- Split Go packages share public event payload types through aliases. Event
  emitters and listeners can use the same payload type across the package
  boundary.
- Unversioned Go module dependencies use a zero pseudo-version that matches
  the major version in the module path, such as `/v2`.
- Incompatible Go generation flags, such as `--api --pub`, now return
  `INVALID_ARGUMENT`.

### Upgrade Notes

- For `gen go-module --pub`, rename `--go-out` to `--go-pub-out` and
  `--go-module-path` to `--go-pub-module-path`. Use `--go-module-prefix`
  to derive the public module path when needed.
- Regenerate public and backend Go packages together to apply the shared
  event payload aliases.

## [0.38.0] - 2026-12-02

### Changed

- Generate an npm source package with `skelc gen ts-package --api`. Its
  `package.json` exports `./index.ts` and declares `@yorun-ai/vrpc` and
  cross-domain npm packages as peer dependencies. `skelc gen ts --api`
  continues to generate standalone TypeScript sources.
- Set a full npm name with `--ts-package-name`, or derive names for the SDK
  and its imported domains with `--ts-package-scope`, `--ts-package-prefix`,
  or both. The prefix is literal. Scope and name components accept lowercase
  letters, digits, dots, underscores and hyphens. Invalid package names and
  mappings fail before the generator replaces existing files.
- Restore the compiler's Go dependencies `golang.org/x/mod` to v0.42.0 and
  `golang.org/x/sys` to v0.49.0.

### Upgrade Notes

- Replace `gen ts --api --ts-as-module` with `gen ts-package --api` and
  `--ts-module` with `--ts-package-name`. For a scope such as `@acme`, use
  `--ts-package-scope @acme`. To migrate `--ts-module-scope @acme/skeled`,
  use `--ts-package-scope @acme --ts-package-prefix skeled-`.
- In `gen go-module` scripts, rename `--go-module` to `--go-module-path`
  and `--go-pub-module` to `--go-pub-module-path`. The old CLI flags were
  removed in this release.
- Regenerate v0.36 or v0.37 TypeScript SDKs, install their peer dependencies,
  and import each SDK by package name. Update consumers of `dist/index.js`
  or `dist/index.d.ts` to compile the exported TypeScript source in their
  build. This output change also applies to Go callers using
  `api.TypeScriptOption{AsModule: true}`.
- When upgrading from v0.35.0, use the exact Skel spelling of RPC parameters.
  For example, pass `itemID` for a parameter declared as `itemID`. Generated
  binary wire schemas also preserve declared field names.

## [0.37.0] - 2026-12-01

### Changed

- TypeScript modules import external Skel types by npm package name in
  `dist/index.d.ts`. The generated `package.json` lists the packages directly
  referenced by the selected API in `peerDependencies`. Explicit version
  ranges and `workspace:*` are preserved. An unversioned mapping uses `*`.
  The SDK still generates its own binary wire schemas and takes the
  application's vRPC client.

### Upgrade Notes

- If a v0.36.0 module used types from another domain, keep its
  `--skel-import domain=PATH` and add an npm package mapping, for example
  `--ts-import 'identity.user=@example/identity@workspace:*'`. Alternatively,
  use `--ts-module-scope` to derive package names. Explicit mappings take
  precedence. Regenerate the SDK, install its peer packages in the consuming
  project and update the lockfile.
- For projects using TypeScript's `NodeNext` resolution, regenerate any
  v0.35.0 source peers whose relative exports omit file extensions. The
  generated `dist` packages support both `NodeNext` and `bundler` resolution.

## [0.36.0] - 2026-12-01

### Changed

- `skelc gen ts --api --ts-as-module` now writes a ready-to-import ES module
  with `package.json`, `dist/index.js` and `dist/index.d.ts`. The package
  includes the cross-domain types and wire schemas used by the selected API.
  Applications supply their own vRPC client to the generated service factory.
- TypeScript source and module clients now use the argument names declared in
  Skel for method signatures and requests. Binary wire schemas also preserve
  the declared field names.
- Update the Go dependencies `golang.org/x/mod` to v0.43.0 and
  `golang.org/x/sys` to v0.50.0.

### Upgrade Notes

- Regenerate TypeScript clients and update any call sites that used normalized
  argument names. For example, a Skel argument declared as `itemID` now takes
  `{ itemID: value }` where v0.35.0 expected `{ itemId: value }`.
- Import generated modules by package name. If a consumer reads the root
  `.ts` files directly, use `skelc gen ts --api` without `--ts-as-module`
  to generate source. Include the generated `dist/` when checking an SDK
  into version control.
- Supply imported Skel contracts with `--skel-import domain=PATH`. Source
  generation uses `--ts-import` to map cross-domain TypeScript imports.
  Generated modules no longer declare vRPC or cross-domain npm peer
  dependencies. Reinstall workspace dependencies and update the lockfile.

## [0.35.0] - 2026-11-11

### Added

- Declare supported impersonators in actor auth blocks with
  `impersonator OpsActor, AdminActor`, including imported public actors and the
  current actor. Generate typed operator-info fields and explicit descriptor
  mappings; preserve them in public contracts, schema queries, dependency
  reports, compatibility comparisons, formatting and language tooling.
- Provide `go.yorun.ai/skel/types/codec` as the shared JSON/CBOR payload codec.
  Native UUIDs encode as strings, nil collections encode as empty collections,
  duplicate keys are rejected, and CBOR decoding honors JSON scalar validation.

### Changed

- All generated actor auth methods now return `<ActorName>AuthResult` with a
  required `info` field instead of returning `<ActorName>Info` directly. Actors
  declaring impersonators also receive nullable `impersonatorInfo` containing
  nullable fields such as `opsActorInfo`; a non-null operator selection must
  contain exactly one non-null candidate.
- Generate native Go `uuid.UUID` values for UUID fields and map keys. Retain
  `types.UUID` and `types.NewUUID` as deprecated compatibility APIs.
- Require and default generated backend Go modules to Vine v0.33.0 and generated
  Go API clients to vRPC Go v0.17.0.
- Include impersonator mappings and authentication-result types in compatibility
  hashes. Normalize actor, web and service hash metadata, including full
  permission field names.
- Upgrade the decimal dependency to v1.6.0. Decoding now applies its default
  limit of 10000 to the exponent magnitude after accounting for fractional
  digits.

### Fixed

- Reject empty actor `auth.info {}` declarations in source compilation and
  generator SDK validation. Info must declare at least one field; `@identifier`
  remains optional and nullable fields remain supported.
- Normalize declaration spacing, decorators, multiline argument lists, actor
  audiences and file headers while preserving comments and token contents.

### Upgrade Notes

- Regenerate backend packages and update authentication implementations to return
  the generated auth-result structure and populate its `Info` field. This also
  applies to actors that do not declare impersonators. Add a field to any empty
  auth info declaration; there is no new requirement to mark an identifier.
- Adopt regenerated output together with the matching Vine v0.33.0 or vRPC Go
  v0.17.0 runtime release. Upgrade portal before enabling authentication services
  returning the new envelope, and upgrade receiving Vine runtimes before sending
  impersonated identities. Skel declarations do not implement session switching
  or authorize impersonation; these decisions remain in the business auth service.
- Migrate Go UUID assignments and helper calls to native `uuid.UUID`, and use
  the shared payload codec for JSON/CBOR integration. Existing string UUID wire
  representations remain unchanged when using that codec.
- Regenerate related descriptors and registrations together. Actor, web and
  extension-service compatibility hashes can change even when their source
  declarations have not changed.
- Align custom decimal validators with the decoder's exponent limit. For
  example, `1e10000` and `0.1e10001` are accepted, while `1e10001` and
  `0.1e-10000` are rejected.

## [0.34.0] - 2026-10-21

### Changed

- Resolve imports by default in `schema get`, using repeatable
  `--skel-import domain=PATH` mappings to load the dependency graph and return
  inherited abstract configuration fields.
- Add `schema get --shallow` for inspection without resolving imports.
- Default generated backend Go modules to Vine v0.32.1; the minimum supported
  Vine version remains v0.32.0.

### Fixed

- Preserve the fully qualified source name of imported abstract configs in
  shallow schema queries, including imports declared with aliases.

### Upgrade Notes

- Existing `schema get` calls for domains with imports must provide all required
  `--skel-import domain=PATH` mappings. Missing dependencies now fail instead of
  returning an incomplete declaration. Add `--shallow` when only local
  declarations and opaque imported references are needed; this flag cannot be
  combined with `--skel-import`.
- Default `schema list` and the Go `QuerySchema` API remain shallow. Go callers
  can continue to opt into resolution with `SchemaQueryOption.ResolveImports`.
- Generated runtime contracts are unchanged. This release does not require a
  coordinated vRPC Go or Vine dependency upgrade. Newly generated backend
  modules default to Vine v0.32.1; existing module requirements are not rewritten
  by this release alone.

## [0.33.0] - 2026-10-21

### Added

- Define reusable configuration contracts with `abs config NameAbsConfig eternal`
  or `instant`. Abstract configs are implicitly public and can be imported by
  other domains.
- Adopt an abstract contract with `config NameConfig = BaseAbsConfig` or
  `pub config NameConfig = imported.BaseAbsConfig`. Concrete configs inherit
  fields, lifecycle and sensitivity while retaining independent Go type identity.
- Generate `As...AbsConfig()` pointer conversions for abstract configs and their
  concrete adopters, allowing generic Go consumers to share a config contract.
- Expose abstractness and source relationships in schema, descriptor and CLI
  metadata; include them in compatibility hashing and comparison. Formatting,
  public skeleton output and language tooling support the new declarations.

### Changed

- Require and default generated backend Go modules to Vine v0.32.0.
- Reserve the `AbsConfig` suffix for abstract configs and `ApiService` for API
  services, including declarations with version suffixes.

### Maintenance

- Remove redundant field-copy, constant-mirroring, formatting-only and duplicate
  tests, along with unused test helpers. Retain protocol, generation,
  compatibility, concurrency, fuzz and benchmark coverage.

### Upgrade Notes

- Regenerate backend Go packages and use Vine v0.32.0 or later. This Skel release
  is part of a coordinated runtime upgrade; backend consumers need the matching
  Vine release before adopting its generated output.
- Rename existing ordinary configs ending in `AbsConfig` and ordinary services
  ending in `ApiService`, or declare them with the corresponding modifier when
  appropriate.
- The right side of `=` must be an abstract config defined with a body. Concrete
  config sources and chained adoption are rejected. Do not combine `abs` with
  `pub`, or specify a separate lifecycle or body on an adopting declaration.

## [0.32.1] - 2026-10-11

### Fixed

- Default generated Go API clients to vRPC Go v0.15.0 and require that version
  or newer, aligning the runtime dependency with Skel v0.32.0. Explicit older
  versions are rejected before generated output is modified.

### Upgrade Notes

- This out-of-cycle patch aligns generated API dependencies with the vRPC Go
  release that depends on Skel v0.32.0. Upgrade existing Go API modules to
  `go.yorun.ai/vrpc v0.15.0` or newer and update any older
  `--go-vrpc-version` overrides.
- Generated backend Go modules still default to and require Vine v0.29.0.

## [0.32.0] - 2026-10-11

### Added

- Support an optional `Vn` suffix on service, API service, event, config, task,
  actor and web names, including `V1`, `V2`, `V10` and larger positive versions.
  References and generated contracts retain the complete declaration name;
  versioned declarations remain independent contracts.
- Accept comma-separated actor audiences such as `for AActor, BActor` in API
  services and webs, including line breaks around commas. Repeated `for`
  clauses and empty audience blocks emit migration warnings; duplicate actors
  and nonempty audience blocks remain errors.

### Changed

- Generate event helpers such as `EmitOrderPlacedV2` and `OnOrderPlacedV2`
  for `OrderPlacedEventV2`, preserving the existing event naming convention.
- Ignore legacy `via` clauses and their values with warnings. They no longer
  affect generated code, actor audiences or compatibility hashes; legacy
  transport-specific entries for the same actor collapse to one audience.
- Require and default generated backend Go modules to Vine v0.29.0.
- Default generated Go API clients to vRPC v0.14.0 while retaining support for
  v0.13.0 or later.

### Removed

- Remove public `Via`/`Vias` fields and related types from schema, descriptor
  and CLI output contracts. Descriptor `Service.HasAudience` and
  `Web.HasAudience` now accept only the actor name.

### Fixed

- Reject event and config names with no name body, such as `Event`, `Config`,
  `EventV2` and `ConfigV2`, consistently with other declaration kinds.

### Upgrade Notes

- Install with `go install go.yorun.ai/skel/cmd/skelc@v0.32.0` and regenerate
  dependent Go packages. Backend output requires Vine v0.29.0 or later;
  selecting an older runtime is rejected.
- Update direct Go API consumers and CLI JSON readers for the removed via
  metadata and changed `HasAudience` signatures. Remove `via` clauses and
  combine repeated audience clauses into a comma-separated `for` list.
- Keep existing declaration names when adding versioned contracts; introducing
  a new version does not rename or replace existing contracts automatically.

## [0.31.1] - 2026-10-09

### Fixed

- Generate valid Go service and task parameters when contract names match Go
  keywords, and avoid collisions with generated receivers, results and type
  references. Preserve contract and JSON names and valid exported fields such
  as `Type`.
- Restore static analysis compatibility with current Go 1.27 patch releases
  through an isolated, pinned analyzer dependency graph. CI continues to use
  the latest `1.27.x` toolchain.

## [0.31.0] - 2026-10-07

### Added

- Expose a Go generator SDK through `codegen`, including declaration selection,
  dependency traversal, custom generators and managed multi-target output.
- Provide portable Go scalar types and JSON/CBOR encodings in `types`, and
  semantic struct-tag helpers in `tag`, for generators and runtime consumers.
- Expose runtime metadata through `descriptor`, with named type references,
  actor and resource callback services, effective authentication and permission
  policies, and helpers to compute and validate those derived policies.

### Changed

- Rename the Go module to `go.yorun.ai/skel`; the executable remains `skelc`.
  Move programmatic entrypoints to `api` and CLI output contracts to
  `cmd/skelc/output`, without compatibility forwarding from the root package.
- Replace the former `model` package with the semantic `schema` package.
  Schema queries return semantic domains, and `schema/diff` compares those
  domains directly while preserving source locations for diagnostics.
- Generate `descriptor.go` with `skel.RegisterDomainDescriptor` and use
  `skeltype` imports from `go.yorun.ai/skel/types` throughout Go output.
  Backend generation now requires and defaults to Vine v0.28.0.
- Use full `Permission` names in Go contracts and CLI JSON. Actor query output
  represents authentication and permission declarations as `auth` and
  `permission` objects; method output includes effective policy fields.
- Preserve the explicit `pub` modifier in query output, descriptors and service
  hashes. Public generation views continue to select extension contracts.
- Enforce current language rules in every mode: services need `pub`, `ext` or
  `api`; client admission declarations belong to API services; API services
  and webs require explicit authentication modes. `--strict` remains available
  for future migration checks and currently matches the default mode.
- Reject import aliases that collide with the current domain, another imported
  domain's original name, or another domain's effective qualifier.
- Keep Skel CI independent of Vine publication: example generation and backend
  generator tests no longer compile generated modules against Vine.

### Removed

- Remove `schema snapshot` and the former schema snapshot/projection APIs.
  Source-based schema inspection and diff remain available.
- Stop generating empty actor marker structs and their `ActorBase` embedding.
  Authentication data and actor callback services continue to be generated.
- Remove obsolete language spellings and their editor replacement suggestions.

### Fixed

- Avoid treating imported type resolution state as a contract change or
  rewriting already-resolved type names through import aliases.
- Retain useful source locations for actor capability changes and preserve
  permission-check short-circuit order when composing effective policies.
- Check sensitive-field/generated-method collisions only in the Go binding,
  rather than reserving the field name throughout the language.

### Upgrade Notes

- Install the compiler with `go install go.yorun.ai/skel/cmd/skelc@v0.31.0`.
  Update Go imports to the new module and package layout; replace `model`
  consumers with `schema`, snapshot comparisons with `schema/diff`, and CLI
  result consumers with `cmd/skelc/output`.
- Regenerate dependent Go packages together. Backend output needs the matching
  Vine descriptor registration API in v0.28.0; upgrade that runtime when it is
  published before compiling the new backend output. Go API clients remain
  independent of Vine and continue to support vRPC v0.13.0 or later.
- Update services and webs to the explicit current syntax before running
  checks, formatting, generation or source diffs. `--strict=false` no longer
  enables retired syntax. Review scripts consuming schema JSON and service
  hashes, whose contracts changed in this release.

## [0.30.0] - 2026-10-06

### Added

- Expose Go APIs for checking sources, scanning imports, read-only formatting
  plans, schema queries and source diffs, plus schema projection, lookup and
  comparison helpers. Source APIs support context cancellation.
- Accept complete in-memory source snapshots for parsing, generation and source
  tooling without falling back to disk.

### Changed

- Classify schema compatibility by existing interactions. Resolve inherited
  authentication and combined service/method permission requirements, recognize
  restrictive policy changes, and account for input/output data roles when
  comparing added fields and nullable types.
- Keep added extension methods and resource checks compatible. Treat field
  reordering as compatible while retaining conservative checks for positional
  arguments, independently public types and generic uses.
- Rename the public CLI result/error package from `command` to `cli`, and expose
  diagnostic types and codes only through the dedicated `diagnostic` package.

### Fixed

- Reject conflicting file/directory paths in source snapshots instead of silently
  dropping declarations.
- Use the same loaded source revisions for strict validation and formatting,
  preserve source discovery warnings, and avoid returning partial format plans.
- Keep cancellation and deadlines separate from compilation failures in format
  and source diff APIs, and preserve source diff option-error classification.

### Upgrade Notes

- Replace imports of `go.yorun.ai/skelc/command` with `go.yorun.ai/skelc/cli`.
  Use `go.yorun.ai/skelc/diagnostic` for former root diagnostic aliases and codes.
- Schema diff can now report breaking changes for authentication or permission
  tightening previously classified as dangerous. Review CI policies consuming
  its compatibility results; completed diff commands still exit successfully.

## [0.29.0] - 2026-10-06

### Added

- `schema dep` supports complete-domain and `--pub` dependency views alongside
  the existing `--api` view, reporting selected local declarations and direct
  external references, including actors and permission resources.
- Expose `QuerySchemaDependencies` for programmatic queries of these views.

### Changed

- Replace `schema import` with `scan imports` for scanning direct source import
  declarations without loading dependencies. Update existing scripts to the new
  command; its JSON output is unchanged.
- Expose `command.ScanImport`; retain `command.SchemaImport` as a deprecated alias.
- Share dependency item types between API and schema queries without changing
  their JSON output, and strengthen traversal regression coverage.

## [0.28.0] - 2026-10-06

### Added

- `schema list --pub` and `schema list --api` query the corresponding generation
  views, including local type dependencies, using the generators' selection rules.
- API declaration lists support actor selection, pruning, repeatable `--name`
  roots, and transitive `--skel-import` mappings. The positional `TYPE` filter
  applies after selection, and empty results are returned as `[]`.

### Changed

- Rename API data/enum root selection from `--type` to `--name` across Go,
  Go module and TypeScript generation and `schema dep`. The previous spelling
  is no longer accepted.
- Version tags now trigger binary builds and automatic GitHub Release creation.
  Releases are published only after all four platform archives and their
  downloaded checksums have been verified.

### Upgrade Notes

- Replace `--type domain.Type` with `--name domain.Type` in generation and
  dependency-query commands. Selection rules and generated output are unchanged.
- Default `schema list` keeps its shallow inspection and existing JSON format.
  Generation-view queries require complete import mappings and validate the
  selected view. Entries retain their original `pub` attributes; referenced
  private types can appear with `pub: false`.
- Release maintainers should merge release preparation and push the version tag;
  manually publishing a Release no longer triggers builds. Retry failed builds
  using the same tag without moving it or replacing published attachments.

## [0.27.0] - 2026-10-05

### Added

- Opt-in `--api --prune` generation for Go and TypeScript, retaining selected
  actor services, explicit type roots, and their local type dependencies.
- Repeatable `--type domain.Type` roots for data and enums, including type-only
  exports and unions with actor selections.
- `schema dep --api` and the public `QueryApiDependencies` API, reporting
  selected local declarations and external type references with the same
  selection rules as generation.

### Upgrade Notes

- Existing API generation retains its behavior unless `--prune` is supplied.
  Pruning requires at least one `--actor` or `--type`; `--type` requires pruning.
  Unreferenced public data and enums are omitted in prune mode.
- Dependency queries follow local types and report foreign type boundaries.
  Callers exporting multiple domains must combine those type roots and query
  the referenced domains before generation.

## [0.26.0] - 2026-10-05

### Changed

- Require and default generated Go modules to Vine v0.27.0.
- Replace `auth guest` and `AuthModeGuest` with `auth anonymous` and
  `AuthModeAnonymous` throughout the compiler, schemas, generation, and LSP.
  The previous guest spelling is no longer accepted.
- Emit only canonical authentication schema values. Legacy bare `auth`/`noauth`
  remain accepted with warnings but generate `required`/`optional` for Rpc and
  `required`/`off` for web. Omitted method modes generate `inherit`; omitted
  service and web modes generate `required`.
- Warn when web declarations omit auth, and reject the omission under `--strict`,
  matching API services. Non-API service omissions remain warning-free.

### Fixed

- Treat legacy method `unset` to `inherit` and service `unset` to `required` as
  compatible schema migrations. Changes from legacy web defaults remain risky.

## [0.25.0] - 2026-10-05

### Added

- Explicit `auth required`, `auth optional`, and `auth guest` declarations on
  services and methods, plus web-only `auth off`.
- Web authentication modes in canonical schemas, compatibility hashes, schema
  diffs, and generated Go runtime metadata.
- Source-accurate migration diagnostics and LSP quick fixes for legacy auth
  markers, with context-aware completion of supported modes.

### Changed

- API services without a service-level auth declaration warn and generate
  required authentication; strict mode rejects the omission. Methods may omit
  auth and inherit their service's mode.
- Bare auth/noauth remain accepted and preserve their legacy schema values,
  but emit migration warnings and are rejected by strict mode. Existing
  non-API service compatibility remains supported.
- Raise the minimum and default Vine dependency to v0.26.0 and use its named
  authentication constants in generated Go code.
- Refresh examples and normalize component-name casing in comments, CLI help,
  diagnostics, and generated client comments.

### Fixed

- Classify required/guest transitions as authentication-mode changes rather
  than tightened or relaxed authentication. Equivalent legacy spellings are
  compatible changes; inherited modes are not assumed to have a fixed policy.

### Upgrade Notes

- Upgrade Vine to v0.26.0 or later before using regenerated backend Go code.
  Explicitly selecting older Vine versions is rejected.
- For strict compilation, replace bare auth with `auth required`, and Rpc
  noauth with `auth optional`. Give each API service an explicit service-level
  mode even when its methods already declare their own modes.
- Rpc services and methods cannot use `auth off`; it is reserved for web
  handlers that own authentication. Actor `auth { credential / info }` blocks
  retain their existing syntax.

## [0.24.2] - 2026-10-04

### Fixed

- Format each generated Go API `MethodSpec` on one line.
- Separate service registration and method initialization groups with one
  blank line, and remove the trailing blank line inside `init()`.

### Upgrade Notes

- Regenerate Go API clients to obtain the formatting changes. Contract
  semantics, initialization order, generated client APIs and runtime dependency
  requirements are unchanged; existing generated clients remain usable.

## [0.24.1] - 2026-10-04

### Changed

- Simplify generated Go API client initialization with
  `vrpc.MustGetMethodInfo`, replacing repeated lookup and panic blocks with
  one assignment per method.
- Raise the default and minimum Go API client runtime to
  `go.yorun.ai/vrpc` v0.13.0. Reject older explicitly selected versions before
  modifying generated output.

### Upgrade Notes

- Regenerate Go API clients to obtain the simplified initialization. Update
  their vRPC dependency to v0.13.0 or later; generated standalone modules
  select it automatically. Existing generated clients can continue to be used.
- Skel contracts, generated client method signatures and wire behavior are
  unchanged. Backend Vine requirements are unchanged.

## [0.24.0] - 2026-10-04

### Added

- Add repeatable `--actor <domain.Actor>` filters to Go and TypeScript API
  client generation. Multiple actors select the union of their API services;
  omitting the flag continues to generate all API services.
- Add `ext service` for contracts implemented by other domains: public Go
  output exports servers, while the defining domain's regular output provides
  clients.
- Add `ext event` for events emitted by other domains: public Go output exports
  emitters, while the defining domain's regular output provides listeners.
  Both outputs share the public payload type, including imported generic data.
- Preserve extension markers in public Skel contracts and normalized and Vine
  runtime schemas. Formatting and language-server features recognize `ext`;
  compatibility hashes and schema diffs account for extension direction changes.

### Changed

- Replace `open service` with `ext service` and remove the `open` modifier.
- Require every `api service` to declare at least one actor audience with `for`.
- Raise both the default and minimum supported Vine version for generated Go
  modules to v0.25.1.

### Upgrade Notes

- Replace `open service` with `ext service` and regenerate public and regular
  packages together. Extension clients now belong to the defining domain's
  regular package; external implementations use the public server contract.
- Add `for Actor` to API services that lack an audience. Anonymous API services
  still declare an actor and use `noauth` to allow anonymous calls.
- Use fully qualified actor names with `--actor`; the flag requires `--api`.
- Upgrade Vine to v0.25.1 or later before using regenerated Go packages.
  Normalized service schemas now use `ext` in place of `open`.

## [0.23.3] - 2026-10-04

### Added

- Add `skelc schema import --skel-in <file-or-directory>` to query direct
  domain imports without loading dependency contracts or supplying import
  mappings. JSON results include domain names, explicit aliases and source
  locations, preserve declarations across files, and use stable ordering.
- Expose the import-query response type through the public `command` package.

### Upgrade Notes

- Existing commands and generated output remain unchanged. No migration or
  regeneration is required.

## [0.23.2] - 2026-10-04

### Fixed

- Derive Go module domain dependencies from each generation view instead of
  including every supplied import mapping. Public, regular, full, and API
  outputs retain the packages they reference and the specified versions,
  including dependencies inferred from a module prefix.
- Keep transitive contract-resolution mappings separate from direct generated
  package dependencies, using shared external-domain analysis for Go and
  TypeScript. Preserve backend and API dependency-conflict validation behavior.

### Upgrade Notes

- Regenerate Go modules to obtain the filtered dependency metadata. No Skel,
  CLI, or generated API migration is required. Continue using `go mod tidy`
  to maintain indirect dependencies and checksums.

## [0.23.1] - 2026-10-02

### Fixed

- Prevent language-server crashes while editing incomplete declarations and
  permission expressions. Syntax recovery keeps inline decorators attached to
  their declarations and continues analyzing later valid declarations.
- Reject malformed programmatic models and schema permission expressions before
  generation or encoding, including missing generic arguments, invalid generic
  arity, and cyclic structural types. Valid recursive data remains supported.
- Detect previously missed hard-reference cycles and apply directory domain
  validation consistently in editor analysis.
- Keep navigation, references, and rename within the correct source input and
  resolved symbol scope. Reject invalid names and generic-parameter conflicts,
  and use document versions when the editor supports them.
- Prevent stale diagnostics from replacing newer results, preserve remote
  document URI identities, and keep document updates responsive with slow
  clients or canceled analysis.
- Preserve path token boundaries during formatting so repeated formatting
  produces stable output.
- Keep target-specific generation state out of shared semantic models so one
  parsed domain can safely be reused across generators.
- Read Git schema baselines from one pinned commit and handle filenames
  containing whitespace correctly.

### Changed

- Reuse incremental analysis results, workspace snapshots, and source indexes
  to reduce editor latency and allocation overhead.
- Preserve generated files and their timestamps when their contents are
  unchanged.
- Strengthen static analysis and regression coverage for malformed input,
  compatibility behavior, and generated Go and TypeScript code.

### Upgrade Notes

- Valid contracts, public Go APIs, CLI options, and generated APIs remain
  compatible with v0.23.0. No migration or mandatory regeneration is required;
  Go and runtime dependency requirements are unchanged.
- Previously missed invalid hard-reference cycles and directory domain
  violations now produce diagnostics. Malformed programmatic models return
  validation errors instead of crashing or recursing indefinitely.
- Upgrade the skelc executable used by the editor as well as the CLI to receive
  the language-server fixes.

## [0.23.0] - 2026-10-02

### Added

- Config fields support nested ordinary data, generic data instantiations,
  binary values, nullable values, and list/map combinations. Public config
  generation includes its reachable local data declarations.

### Changed

- Config and event declarations are final and cannot be referenced as value
  types, including through containers or generic arguments.
- Removed the `@noTrim` config decorator and its generated tag, canonical schema,
  compatibility diff and LSP metadata. Vine v0.25.0 preserves config whitespace
  without an opt-in decorator.
- Updated CLI and Go tooling dependencies: urfave/cli v3.13.0, x/mod v0.41.0
  and x/sys v0.48.0.

### Fixed

- Nullable generic parameter references such as `TValue?` preserve nullability
  in generated Go pointer fields, TypeScript unions and vRPC wire schemas.

### Upgrade Notes

- Remove `@noTrim` annotations before compiling existing contracts.
- Replace config/event value references with ordinary data declarations.
- Regenerate affected Go/TypeScript contracts. Go fields previously emitted as
  `TValue` for `TValue?` now use `*TValue`; update assignments and nil handling.
  Plain generic parameters and nullable collection wrappers retain their types.

## [0.22.1] - 2026-09-23

### Fixed

- TypeScript API generation emits a minimal usable package for contracts with
  no API declarations, including an empty module entry point instead of exports
  referencing files that were not generated.
- Generated Go enum JSON marshalers append formatted bytes directly with
  `fmt.Appendf`, eliminating the intermediate string conversion and its editor
  diagnostic without changing serialized output.

## [0.22.0] - 2026-09-21

### Changed

- Unaliased imports now require the full domain name in references. For example,
  `import ws.sandbox` uses `ws.sandbox.SandboxActor`; add `as sandbox` to keep
  using `sandbox.SandboxActor`. This applies to data and enum types, Actor
  audiences and permission resources. LSP completion, navigation and rename
  support full-domain references. Canonical schema identities and compatibility
  hashes remain independent of the chosen import spelling.
- Go and TypeScript generators allocate deterministic aliases for colliding
  import names, using lowercase Go package aliases and camelCase TypeScript
  namespace aliases. Available explicit aliases retain priority, and generated
  aliases avoid reserved names. Update implicit short references or add explicit
  aliases, then regenerate affected Go/TypeScript packages and public Skel
  contracts. Upgrade the compiler used by editors as well as the CLI.
- Release preparation requires coordinated documentation edits and validation in
  the owning workspace, without requiring documentation-site commits or merges;
  those Git operations still require separate explicit authorization.

### Fixed

- Public Skel exports no longer retain unrelated dependencies when an import
  alias matches another domain name. Actor and type dependencies are selected
  using their resolved domain identity.
- Update the commerce example's imported type and permission references to use
  the full domain name.

## [0.21.0] - 2026-09-17

### Removed

- Generated Go code no longer declares clone methods. Data types drop `Clone()`
  and `CloneBy(...)`, and Rpc method specs drop `CloneArguments` and
  `CloneResult`; the Vine runtime clones in-process arguments and results from
  their declared Go types since Vine v0.20.2. Regenerate every generated Go
  package with this compiler and require Vine v0.20.2 or later, and drop calls
  to `Clone()` or `CloneBy(...)` in application code or clone with
  `vine/util/vbean.DeepClone`. A data member may now be named `clone` or
  `cloneBy`, because no generated method collides with it.

### Changed

- Raise the default and minimum Vine dependency for generated Go code from
  v0.19.0 to v0.20.2.
- Render generated Vine schemas one declaration per line: an enum, data, config,
  web, event, actor, resource, service, task or method keeps its own fields on one
  line, and members, arguments and nested declarations stay one per line. The
  runtime values are unchanged, but generated schema files no longer re-align
  when a single field changes, and hub's admin schema drops from 6170 to 825 lines
  and from 160 KB to 118 KB. Keyed fields inside a generated schema literal may
  appear in a different order than in earlier releases.
- Inline single-line descriptions in generated TypeScript data and service files
  as `/** ... */` instead of a three-line comment block.

## [0.20.0] - 2026-09-16

### Changed

- Raise the default and minimum Vine dependency for generated Go code to v0.19.0.

### Added

- Support optional `mount /path` declarations inside Web objects, including
  path validation, formatting, LSP completion, schema snapshots and compatibility
  diffs. Generated Web specs and runtime schemas both carry `MountPath`.
  Use it when a frontend build needs a stable, immutable public URL prefix for
  its entry point and static assets. Omitting `mount` leaves the Web unrestricted;
  `mount /` explicitly limits it to the root path.
  Mounted Go output requires Vine source with these fields; the generated Go
  dependency now targets Vine v0.19.0.

## [0.19.3] - 2026-09-14

### Removed

- Remove `MinimumGolangApiServiceVineVersion` and the
  `minimumApiServiceVineVersion` field from `skelc version`. All backend Go
  output now uses the same minimum and default Vine versions; integrations
  should use `MinimumGolangVineVersion` and `minimumVineVersion` instead.

### Changed

- Raise the default and minimum Vine dependency for generated Go code to v0.15.7.
- Backend Go generation through the programmatic API now requires an explicit,
  valid `CompilerVersion` of v0.17.1 or later (or the explicit development
  version `v0.0.0-dev`); the CLI continues to populate it automatically.

### Fixed

- Validate generated Go module identities, including public modules and paths
  derived from module prefixes, before committing output.
- Encode TypeScript package metadata with a JSON encoder and reject malformed
  npm package names instead of writing invalid package.json files.
- Report invalid Go and TypeScript import mappings in deterministic domain order.
- Reject non-standard runtime and imported Go dependency versions, including
  versions incompatible with their Go module paths, before committing output.
- Resolve only the selected Go runtime version once per generation request
  and pass validated options through a single typed generation entry point.
- Classify invalid runtime versions, compiler versions, and dependency mappings
  consistently as invalid arguments.
- Reject conflicting Go dependency versions deterministically, including imports
  that would override the selected runtime dependency.
- Reject conflicting explicit TypeScript dependency constraints deterministically
  and preserve explicit constraints when other imports infer wildcard versions.
- Verify imported `Clone` and `CloneBy` compatibility against an unchanged
  fixture generated by skelc v0.17.1 and linked with Vine v0.15.7.

## [0.19.2] - 2026-09-13

### Removed

- Remove `skelc version --features`, the optional `features` response field, and
  the Go `VersionFeaturesResult` type. Integrations should use compiler version
  requirements instead; the removed flag now returns `INVALID_ARGUMENT`.

### Changed

- Stop generating YAML tags on Go config fields. Vine loads config objects as
  JSON; Hub seed YAML handling does not depend on these tags.

### Fixed

- Allow enum values in config maps, including nullable enum values, consistently
  with enum fields and list elements.
- Release archives embed the exact tagged module version and clean source
  revision, and release builds refuse to overwrite existing binary assets.

## [0.19.1] - 2026-09-12

### Fixed

- Generate YAML tags for config object fields so their YAML names match the
  corresponding JSON tags, preserving camelCase field names during decoding.

## [0.19.0] - 2026-09-09

### Added

- Add `open service` for public client and server contracts. Go public packages include server interfaces and default implementations; split regular packages reuse them. `open`, `pub`, and `api` are mutually exclusive.

### Changed

- Raise the default and minimum Vine dependency for generated Go code to v0.15.5.

## [0.18.1] - 2026-09-09

### Changed

- Require explicit `api service` names to end with `ApiService`. Rename existing API contracts and regenerate server/client code together because service wire names change.

## [0.18.0] - 2026-09-09

### Added

- Add global `--strict`, `Input.Strict`, and LSP strict settings to reject migration warnings while preserving ordinary warnings.
- Add explicit `api service` contracts, mutually exclusive with `pub`, Portal-only invocation metadata, and migration warnings for unmodified services and legacy client rules.
- Add `--api` Go clients using `go.yorun.ai/vrpc` v0.12.0 and its shared Skel types. Prefix-derived modules use an `api` suffix; cross-domain client types reference API packages.
- Require `--api` for TypeScript generation and reject `--pub`. Both client targets include API dependencies and standalone public types.
- Collect public contract data dependencies without requiring local `pub` data/enum markers, preserving explicit cross-domain Skel visibility.

### Changed

- Raise both the default and minimum supported Vine versions for generated Go
  code to v0.15.4. Explicit `--go-vine-version` values below v0.15.4 are rejected.
- Generate typed Vine client calls with `InvokeAs`, removing intermediate result and error assertions.

### Fixed

- Detect nested generic binary payloads consistently in Go and TypeScript clients.
- Avoid local-name collisions with declared arguments in generated Go API and Vine clients.
- LSP refreshes sibling Skel files when opening a document or receiving file
  change notifications, recovering missing type definitions after partial
  generation notifications. Delayed deletion events retain files already
  recreated on disk, and unsaved editor contents remain authoritative.

## [0.17.1] - 2026-09-07

### Added

- Actor credential fields accept `string?` as well as `string`. Generated Go
  and public Skel preserve optionality. Credential blocks still
  require at least one non-nullable `string` field; definitions containing only
  `string?` fields and other field types are rejected. Portal
  credential parsing must be updated separately before optional fields can
  be omitted from gateway requests.

### Fixed

- LSP semantic diagnostics now analyze standalone Skel files independently when
  their directory has no `domain.skel`, avoiding false duplicate declarations
  between files with the same domain. Directories containing `domain.skel`
  continue to combine same-domain files. Schema compatibility checks use the
  matching standalone file at Git `HEAD` and resolve relative baseline paths
  from its containing directory.

## [0.17.0] - 2026-09-07

### Upgrade notes

- Generated Go code now requires Vine v0.15.1 or later; upgrade the runtime
  before regenerating contracts. Existing Skel declarations remain valid.
- Regenerate actor Info types and schemas to use `@identifier`. The marker is
  optional and supports one non-nullable string, uuid, or int field per actor.
- Schema consumers using strict decoding must be updated before reading the new
  `identifierField` or `noTrim` metadata emitted when those markers are used.

### Added

- Add optional `@identifier` on actor info string/uuid/int fields, schema and hash metadata, public Skel preservation, generated Go Info field tags, and LSP completion. Generated Go now requires Vine v0.15.1.

- Generated permission-check invocations now explicitly set `CodeArgumentName`.
  Business arguments may be named `code`; the injected string argument uses
  the first available name among `code`, `code1`, `code2`, and so on. Public
  contracts continue to omit the injected argument. Requires Vine v0.15.0.

- Config fields accept the argument-free `@noTrim` decorator to preserve string
  whitespace, including nullable strings, list elements, and map values.
  Generated Go uses `skel:"noTrim"` or `skel:"sensitive,noTrim"`. Public Skel,
  schema snapshots, hashes, and config-field completion preserve the marker;
  changing it is reported as `DANGEROUS` by schema diff. Runtime support requires
  Vine v0.15.0 or later.

### Changed

- Omit unused nil validation hooks from generated Go method registrations.

- Raised the minimum and default Vine dependency for generated Go modules to
  v0.15.1 for actor identity metadata, `index(n)`, and `noTrim` support.

- Generated Go service and resource-check argument fields use `skel:"index(n)"`
  instead of `arg:"n"`. Sensitive arguments combine attributes as
  `skel:"index(n),sensitive"`. This requires Vine v0.15.0 or later.

## [0.16.0] - 2026-09-07

### Changed

- Generated permission constants and resource-check code parameters now use Go
  `string`; generated runtime schemas describe permission-code values as strings.
  Permission codes use ordinary string types throughout generation.
- Added `model.Argument.Source` to distinguish runtime-injected permission codes
  from caller-supplied check arguments without relying on their type.

### Removed

- Removed the built-in `PermissionCode` contract type, its model/schema type kinds,
  and editor completion. Use `string` in contract fields; resource-check `code`
  parameters remain implicit.
- Removed generated resource `XxxPermissionCodes()` helpers, including public
  facade forwarding functions. Individual permission constants remain available.

### Upgrade Notes

- Regenerate affected packages together and update resource-check implementations
  to accept `string` instead of `skel.PermissionCode`. Remove calls to generated
  permission-list helpers; use schema metadata for permission discovery. Vine's
  existing `PermissionCode` type remains available for older generated packages.

## [0.15.0] - 2026-09-04

### Changed

- Raised the minimum Go version for skelc and generated Go modules to 1.27.0,
  configured CI checks to follow the latest Go 1.27 patch, and pinned release
  binaries to Go 1.27.1
- Generated nullable Go lists and maps as pointers so null remains distinct
  from an empty collection, and raised the minimum and default Vine version for
  generated Go modules to v0.14.0

### Removed

- Removed rolling compatibility with Go packages generated by skelc v0.11.x;
  imported generated data must now provide `Clone()` or `CloneBy(...)`
- Removed migration support for the legacy `.skelc-manifest.json` sidecar;
  generated output ownership is now determined only by in-file markers
- Removed generated data `Validate` methods and Rpc argument and result
  validation functions; collection nullability is now expressed by Go types

### Upgrade Notes

- Upgrade Go to 1.27.0 or later and Vine to v0.14.0 or later before consuming
  newly generated Go code. Existing modules must update their own dependencies;
  generated standalone modules default to Vine v0.14.0.
- Regenerate Go packages and coordinate updates to imported generated packages.
  Nullable `list<T>?` and `map<K, V>?` now map to `*[]T` and `*map[K]V`.
  Update assignments, collection access, and service implementations, and remove
  calls to generated `Validate` methods while retaining business validation.
- With the v0.15 encoding contract, nil collection pointers encode as `null`,
  while nil slices and maps encode as empty collections in JSON and CBOR.
  Non-nullable collection input `null` is no longer rejected by generated
  validation and encodes back as an empty collection. Skel declarations and
  TypeScript collection types do not need to change.
- For output still tracked only by `.skelc-manifest.json`, regenerate with
  skelc v0.14.x first so generated files carry in-file ownership markers.
  Review generated diffs and run consumer tests before deploying the upgrade.

## [0.14.1] - 2026-09-03

### Fixed

- Removed an unintended blank line before the `Hash` field in generated Vine
  runtime schema literals
- Release builds now validate the JSON-formatted `skelc version` result before
  uploading archives

## [0.14.0] - 2026-08-17

### Changed

- All non-LSP commands now emit one pretty-printed JSON result on stdout; text
  result modes and `--output-format` have been removed. `check` embeds all
  diagnostics in its result, generation reports completion while writing
  non-fatal diagnostics to stderr, and `schema get` returns JSON `null` when absent.
  Exit codes distinguish success (`0`), a completed unsatisfied check (`1`),
  and command failure (`2`); failures emit a stable `{code,message}` JSON object
  while stderr remains reserved for logs and diagnostics. stderr logs now
  default to JSONL; `--log-format text` selects human-readable text
- Added the public `go.yorun.ai/skelc/command` facade for command results, error
  codes, and exit-code constants

### Removed

- Removed the deprecated `symbol list/get` commands. Use `schema list/get` for
  declaration inspection

## [0.13.0] - 2026-08-17

### Added

- Added a unified `schema` command group for listing and inspecting declarations,
  producing deterministic versioned JSON schema snapshots, and diffing two Skel
  source inputs with `COMPATIBLE`, `DANGEROUS`, and `BREAKING` change classes.
  Diff items independently identify `ADDED`, `REMOVED`, and `MODIFIED`
  operations. Every schema subcommand emits pretty-printed JSON, and diff always
  returns the complete report without applying a failure threshold. When an
  explicit baseline is omitted, diff reads the candidate path from Git `HEAD`.
  The public `go.yorun.ai/skelc/schema` facade exposes strict snapshot
  `Encode`, `Decode`, and `Validate` functions plus typed constants for all
  normalized wire enums over the implementation in `internal/schema`. The root
  Go facade remains focused on parsing and generation.
  The existing `symbol list/get` commands remain available as deprecated
  compatibility entry points.
- Added schema compatibility support to `skelc lsp`: clients can enable live
  impact diagnostics against Git `HEAD` or an explicit source baseline, request
  CodeLens actions, and execute `skel.schema.diff` to retrieve the complete
  structured report for the current in-memory domain.

### Changed

- Extended rolling compatibility with Go packages generated by skelc v0.11.x
  through the v0.14.x release line. Regenerate imported packages before
  upgrading to v0.15.0, when imported generated data must provide `Clone()` or
  `CloneBy(...)`.
- Generated Vine runtime schema now adapts the same normalized projection used
  by schema inspection and compatibility diffing. Resolved local type
  references distinguish data, config, and event declarations, while Vine-only
  hashes and generated-service metadata remain runtime extensions.

## [0.12.0] - 2026-08-16

### Changed

- Generated non-generic Go data types now expose `Clone()`, while generic data
  types expose `CloneBy(...)` with one typed clone callback per type parameter.
  Rpc service specs compose these methods into typed request and result clone
  hooks that provide value isolation for Vine's in-process transport without
  promising JSON/CBOR or custom marshaling equivalence. Soft-recursive data is
  cloned structurally. During the v0.12.0 rolling upgrade, imported data uses
  its generated clone method when available; older non-generic packages fall
  back to serialization, while older generic packages use a typed structural
  clone so type-parameter callbacks still define isolation. Data fields named
  `clone` and `cloneBy` are now reserved for the stable generated methods
- skelc and generated Go modules now require Go 1.26.6; generated code now
  requires and defaults to `go.yorun.ai/vine v0.13.1`
- Updated `golang.org/x/mod` to v0.40.0
- Generated Go package documentation now declares the package fully managed by
  skelc and warns that unmanaged Go files are outside skelc and Vine's
  compilation, runtime, and compatibility guarantees

## [0.11.1] - 2026-08-03

### Changed

- Generated files now carry an in-file `Code generated by skelc. DO NOT EDIT.`
  ownership marker; stale output cleanup no longer creates or depends on a
  `.skelc-manifest.json` sidecar, and the first generation automatically
  migrates and removes a manifest created by v0.9.3 through v0.11.0

## [0.11.0] - 2026-08-02

### Added

- Public diagnostic types and stable code constants through
  `go.yorun.ai/skelc/diagnostic` and the root API
- `format --check` and machine-readable format results through
  `--output-format json`
- A comprehensive commerce example covering imports, generic data,
  configuration, events, resources and permissions, Web capabilities, and tasks

### Changed

- Compiler validation and compatibility-hash failures now propagate explicit
  errors instead of relying on panic-based checks
- Formatter lexer failures now propagate explicitly to CLI, LSP, and generated
  Skel callers

### Fixed

- Semantic diagnostic codes and naming suggestions are now assigned from
  structured analyzer metadata instead of parsed from human-readable messages
- `format` stages all changed files before committing them and restores files
  already replaced if a later write fails
- Formatter transactions preserve ownership, modes, supported extended
  metadata, and synchronize parent directories before reporting success
- Multiline block comments retain their relative indentation when rebased
- Multi-target generation stages every output before committing and restores
  all affected targets when a commit fails
- `@deprecated` completion inserts its required reason and uses a snippet
  placeholder when the language client supports snippets
- `skelc lsp` now uses normal CLI dispatch so global flags, help output,
  injected standard streams, and server failures behave consistently

## [0.10.3] - 2026-07-30

### Fixed

- Language-server semantic analysis now matches `check`: it merges same-domain
  files only within one source directory, leaves imports unresolved, and keeps
  same-named domain instances in separate directories independent
- Decorator completion now filters and replaces prefixes after `@` correctly
  and only suggests decorators accepted for the following declaration, block,
  field, or argument; decorators already present on the same target are omitted

## [0.10.2] - 2026-07-30

### Added

- Context-aware completion for actor transports and config lifecycle values
- Remote workspace URI preservation and dynamic workspace-folder indexing in the language server

## [0.10.1] - 2026-07-29

### Added

- `@deprecated("reason")` metadata for declarations and their deprecatable
  elements, including generated Vine schemas, Go docs, TypeScript JSDoc,
  public Skel output, and LSP presentation
- UUID map keys in contracts, generated Go maps, TypeScript records, and public Skel output

### Changed

- Generated Go code now requires at least `go.yorun.ai/vine v0.10.1`, which is
  also the default dependency version for generated Go modules
- Documentation links now target the public Skel site and editor-support repository

## [0.10.0] - 2026-07-26

### Added

- `@sensitive` metadata across Skel contracts, generated schemas and code, and
  public contract projection

### Fixed

- Release binaries are built from the checked-out release tag

## [0.9.5] - 2026-07-23

### Added

- Complete transitive Skel import-graph analysis

### Fixed

- Normalize imported enum, data, generic, and named-type references before code generation

## [0.9.4] - 2026-07-22

### Fixed

- Harden formatter and diagnostic edge cases
- Suggest corrected names for invalid identifiers

## [0.9.3] - 2026-07-22

### Added

- LSP document formatting, keyword and type completion, and declaration hover details
- Hierarchical document symbols, workspace symbol search, and top-level declaration rename
- Best-effort domain, import, and top-level declaration indexing while a document has syntax errors
- Debounced workspace-wide semantic diagnostics over unsaved documents, including same-domain file merging and cross-domain validation
- Collection of multiple compiler diagnostics in a single run

### Changed

- Compiler validation aborts now carry structured error codes, source positions, and wrapped causes through centralized API and CLI recovery boundaries
- Analyzer validation now reports errors explicitly instead of using panic/recover control flow; `check` and LSP collect up to 50 independent diagnostics per domain while suppressing errors that only depend on invalid declarations

### Fixed

- Prevent analyzer panics when syntax recovery produces an incomplete nested permission expression
- Preserve formatter idempotence and relative indentation for multiline comments and triple-quoted strings
- Calculate parser diagnostic and LSP ranges correctly when non-ASCII characters precede a token on the same line

## [0.9.2] - 2026-07-22

### Added

- Automated publication of release binaries

### Changed

- Documentation now links to the independent editor-support repository

## [0.9.1] - 2026-07-21

### Added

- Language Server Protocol support for syntax diagnostics, document symbols,
  definitions, and references

## [0.9.0] - 2026-07-21

Initial public release.

### Included

- Skel parsing, validation, formatting, and symbol inspection
- Go source and standalone Go module generation
- TypeScript type, package, and vRPC service client generation
- Public Skel contract extraction for cross-domain sharing
- Binary-aware sparse vRPC wire-schema generation for TypeScript clients

[Unreleased]: https://github.com/yorun-ai/skel/compare/v0.39.0...HEAD
[0.39.0]: https://github.com/yorun-ai/skel/compare/v0.38.0...v0.39.0
[0.38.0]: https://github.com/yorun-ai/skel/compare/v0.37.0...v0.38.0
[0.37.0]: https://github.com/yorun-ai/skel/compare/v0.36.0...v0.37.0
[0.36.0]: https://github.com/yorun-ai/skel/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/yorun-ai/skel/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/yorun-ai/skel/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/yorun-ai/skel/compare/v0.32.1...v0.33.0
[0.32.1]: https://github.com/yorun-ai/skel/compare/v0.32.0...v0.32.1
[0.32.0]: https://github.com/yorun-ai/skel/compare/v0.31.1...v0.32.0
[0.31.1]: https://github.com/yorun-ai/skel/compare/v0.31.0...v0.31.1
[0.31.0]: https://github.com/yorun-ai/skel/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/yorun-ai/skelc/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/yorun-ai/skelc/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/yorun-ai/skelc/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/yorun-ai/skelc/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/yorun-ai/skelc/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/yorun-ai/skelc/compare/v0.24.2...v0.25.0
[0.24.2]: https://github.com/yorun-ai/skelc/compare/v0.24.1...v0.24.2
[0.24.1]: https://github.com/yorun-ai/skelc/compare/v0.24.0...v0.24.1
[0.24.0]: https://github.com/yorun-ai/skelc/compare/v0.23.3...v0.24.0
[0.23.3]: https://github.com/yorun-ai/skelc/compare/v0.23.2...v0.23.3
[0.23.2]: https://github.com/yorun-ai/skelc/compare/v0.23.1...v0.23.2
[0.23.1]: https://github.com/yorun-ai/skelc/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/yorun-ai/skelc/compare/v0.22.1...v0.23.0
[0.22.1]: https://github.com/yorun-ai/skelc/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/yorun-ai/skelc/compare/v0.21.0...v0.22.0
