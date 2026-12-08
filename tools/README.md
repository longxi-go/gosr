# Generator tooling

[English](README.md) | [简体中文](README.zh_CN.md)

The module `github.com/longxi-go/gosr/tools` provides optional package loading and
source-annotation compilation for Go generators. Its own module path and version
keep compiler dependencies separate from the root module's standard-library-only
contracts and helpers. Declare both modules when a generator uses both; selecting
the root module in a workspace does not select this nested module.

| Package | Provides | Caller controls |
| --- | --- | --- |
| `pkg/packageload` | go/packages loading with copied configuration and overlays; deterministic diagnostics | Roots, loading mode, flags, environment, module policy and isolation |
| `pkg/annotation` | Source-defined Go schemas; canonical typed usages with presence, defaults and source positions | Source selection, additional builtin catalogs, AST traversal, semantic targets, domain checks and output ownership |

`packageload.Load` accepts explicit roots. Nil config uses go/packages defaults.
`MetadataMode` discovers package identities and files without type checking.
`RootSyntaxMode` checks syntax and types for explicitly requested roots, resolving
ordinary imports through Go export data. Dependencies without usable exports may
require source loading. Discovery may accept incomplete types; call `Errors` when
correctness requires validated packages. A context or overlay does not isolate filesystem access or
module downloads. For root type loads on Unix, overlays of readable, single-link
regular files with canonical absolute paths use a private native Go `-overlay`
manifest. The root parser reads the same replacement bytes. File aliases, new or
unreadable files, other platforms, external package drivers, `file=` queries and
existing overlay flags retain the standard go/packages overlay path.
Temporary overlay files are removed when loading returns.

## Source annotation compiler

Create one compiler per generator invocation with
`annotation.NewSourceCompiler(ctx, options)`; do not use it concurrently.
Use `compiler.Scope()` for each generated package to keep dependency imports and
source fingerprints independent while sharing package and Schema analysis.
`SourceOptions.Packages` can borrow an already checked graph from the same build
selection, including syntax, types, type information and sizes. Partial nodes
supply import names only. Neither cached packages nor ordinary imports alone
become annotation dependencies.

`SourceOptions` accepts `Dir`, `Env`, `BuildFlags`, `Overlay`, additional `Builtins`
and explicitly rejected prefixes. Standard catalogs register Gosr's `annotation`,
`ioc`, `props`, `http` and `aop` definitions. Explicit builtin aliases such as `Request`
and `Get` resolve to `RequestMapping` and `GetMapping`; both spellings share
attribute, target and duplicate validation. Frameworks add namespace/name bindings through
`Builtins`; several definition packages may share a namespace. Conflicting bindings
are rejected. File-local
`+annotation:import:alias=audit,path="example.com/project/audit"` adds an explicit
schema package reference; `+at:custom:audit.Audited` applies its named struct schema.
Builtin shorthand, explicit aliases and full references share canonical identity
and duplicate validation. All applications require `+at:<namespace>:<reference>`.
Custom references use `custom` without builtin registration. A bare name resolves
only within the current Go package; explicit aliases, including `self`, remain
ordinary file-local bindings. The name `self` has no implicit meaning. Explicit
framework references must match their registered namespace. Unknown short names do not
trigger package searches. Schemas without a declared `value` attribute receive
optional string metadata, not a generated Go field.

Call `File(fset, astFile)` once for a source file, then `Parse(docGroup, target)`
for its declarations. Targets are semantic sites: struct, interface, function,
method or field. `TypeComments` selects a type's own doc comment before its
outer declaration's comment. The consumer owns traversal, orphan-comment checks
and domain-specific placement rules.

The compiler validates schemas, attributes, targets, canonical duplicate uses,
static defaults and numeric representation bounds. Supplied false, zero and
empty values remain distinct from omitted and defaulted values. Known schemas
from other domains receive the same shared validation. `Parse` checks the semantic
validity of type references, including those on schemas from other domains. `ResolveType`
independently resolves them using the consumer's checked Go package identities
for assignability and interface checks. Supplied expressions keep their source
spelling; defaults resolve in the schema declaration's scope and use canonical
package paths, including inside composites. String attributes do not participate
in type resolution.

Definition source is selected through the invocation's module, workspace, vendor
and overlay configuration without running package initialization. The compiler
checks referenced schema packages and loads consulted type, alias and constant
declarations on demand. It does not request the full dependency syntax graph.
Configuration slices and overlay bytes are copied when the compiler is created;
create a new compiler when the source selection changes. For first
generation, type errors in function bodies and package-level `var` declarations
of directly referenced schema packages defer to the consumer's final Go checker.
Imports, type declarations (including aliases and constraints) and constants must
still check successfully; syntax errors are fatal. Consumers must validate the
complete application overlay, including its bodies and variables, before accepting
generated output. Loading is not a filesystem or network sandbox; ordinary Go
loading may populate download and build caches.

## Dependency inputs and freshness

`Dependencies()` returns detached consulted source in deterministic path order.
`SourceSnapshots()` records portable file digests; `VerifySources()` checks them
against the current source selection. Inputs include declarations read from
generated files while resolving schemas and type references.

`DependencySourceFor(DependencyOptions{PackageName, PackagePath})` emits
`zz_annotations.import.gen.go`, named by `DependencyFileName`, with self-imports
excluded and the `annotation_dependencies` build tag. `DependencyGenerator`
defines its canonical leading notice. Each generator parses the complete
annotation set for the selected package, producing one shared import file across
domains. `DependencySource(packageName)` is the form without owner exclusion.

These methods return bytes; they do not write files or edit `go.mod`. Persist the
input in the owning module through the generator's output policy so `go mod tidy`
retains comment-only dependencies. Normal builds exclude the tagged file. The tag
is for dependency retention; explicitly building with it can create import cycles
when schema packages import application packages. Do not write generated inputs
into module caches, vendor trees or dependency checkouts.

The [source annotation guide](../docs/design/docs/contracts/annotations.md)
defines schemas, syntax, presence and ownership. See
[code-generation mechanisms](../docs/design/docs/contracts/codegen.md) for output
and validation boundaries, [contributing](../docs/design/docs/development.md) for
source checks, and the [maintainer guide](../docs/maintainers/releases.md) for
module release procedures. Each package includes executable examples.

## Owner generation with atctl

```mermaid
flowchart TB
    S["Selected Schema packages"] --> D["Discover declarations"]
    D --> I["Plan missing Identity methods"]
    I --> F["Render, source notice and golayout"]
    F --> V["Validate combined overlay"]
    V --> C["Check or publish owned files"]
```

Install `github.com/longxi-go/gosr/tools/cmd/atctl` at a pinned tools version.
From a Schema module, run:

```sh
atctl generate --roots ./schema/...
atctl check --roots ./schema/...
```

`--dir` selects the working directory, `--roots` accepts comma-separated Go package
patterns, and `--tags` selects build tags. The default root is `.`.
`pkg/annotation/generate.Run(ctx, Options)` exposes the same fixed pipeline to
embedded tools. It never runs application initialization or changes module files.
The Options type also accepts Env, BuildFlags and Overlay.

`zz_annotations.gen.go` aggregates unconstrained owner methods. Constrained
schemas use deterministic per-condition files, preserving filename platform
selection, explicit build tags and cgo selection. Generated methods exclude
selections with a handwritten method. Generate all distributed variants explicitly.
The marker is `Code generated by atctl. DO NOT EDIT.`; the optional source notice
comes from the output owner's `codequality/HEADER`. Valid handwritten methods
remain; pointer-only or incompatible methods and `Identity` fields are errors.
The complete overlay must compile before output is published. Unselected packages
and dependency source remain read-only. `check` never writes.

## Typed annotation materialization

`SourceFile.Definitions(packagePath)` discovers explicit declarations before
methods exist. `SourceCompiler.Definition(identity)` validates a source Schema;
`ValidateRuntime(identity)` additionally checks its value-receiver identity method.

`Materialize(MaterializeOptions)` accepts checked Usages, PackagePath, ReaderPrefix
and the caller's `*imports.Set`. Reserve `ReaderPrefix` for the generated numbered
readers and their `Usage` companions. The call extends the shared import set;
imports accumulated before a later failure remain in that set. It returns
declaration fragments and ordered record expressions without writing files.
Concrete readers reconstruct supported
attributes with independent slice storage. Usage readers retain effective values,
presence, origins and positions. Assemble the declarations and records into the
owning generator's output, format it and type-check the complete overlay before
publication. This API does not build a global metadata registry or interpret
configuration, container or AOP semantics. Materialized locations use package-path/filename identities while
retaining line, column and byte offset; generated output does not depend on checkout paths.

The [runtime annotation contract](../docs/design/docs/contracts/annotations.md#runtime-annotation-values)
defines query cardinality, value/pointer behavior and generated-reader prerequisites.
