# Code-generation mechanisms

These optional packages provide executable helpers for independent code generators.
Portable annotation contracts and standard schemas live in `pkg/annotation`.
Each generator defines its domain extensions and interpretation, semantic models,
graph algorithms, target-module policy, manifests and emission rules.

Generators select their stages and order; gosr supplies no fixed compiler pipeline.

```mermaid
flowchart TB
    L["Optional tools/pkg/packageload"] --> A["Optional tools/pkg/annotation"]
    A --> M["Consumer-owned analysis and domain model"]
    M --> R["codegen/imports + codegen/render"]
    R --> H["Optional source notice"]
    H --> F["Caller-selected formatting"]
    F --> V["Consumer-owned validation"]
    V --> S["codegen/artifact"]
    S --> O["codegen/output.Commit"]
```

| Package | Guarantee | Caller responsibility |
| --- | --- | --- |
| `pkg/codegen/generated` | Canonical leading notices and first-line ownership checks | Use a short project or tool name as identity |
| `pkg/codegen/imports` | Deterministic imports, collision diagnostics, go/types spelling | Select aliases and check `List` errors before output |
| `pkg/codegen/artifact` | Detached bytes, normalized sorted paths, duplicate rejection | Use one path base, choose output kinds and language versions |
| `pkg/codegen/diagnostic` | Phase, position, message and wrapped cause | Avoid secret data in diagnostics |
| `pkg/codegen/render` | Immutable templates with dot-key missing-key errors and contextual execution errors | Provide named models and template functions |
| `pkg/codegen/output` | Ownership preflight, staging, no-op skips and per-file replacement | Select stale paths, serialize writers, decide publication policy |
| `tools/pkg/packageload` | Copied input config/overlays and sorted diagnostics | Select roots, mode, environment, flags and isolation policy |
| `tools/pkg/annotation` | Source-defined schemas, canonical typed usages, presence/default provenance and dependency snapshots | Select source inputs, traverse semantic targets, check domain rules and persist owned dependency inputs |

Root packages depend only on the standard library. The nested `gosr/tools`
module has its own module path and version. Runtime contracts never import it.
Generated notices use `pkg/codegen/generated` and occupy the first line. Optional
license notices and formatting are applied before validation and output. The
generated ABI must match the chosen runtime's expectations.

## Imports and artifacts

An empty preferred alias uses the package's declared name. `_` can register an
explicit side-effect import but cannot qualify a type. An explicit side-effect
import may be promoted when the generator later references its types. Import
errors are retained until `List`; callers must inspect that error before using
output. Alias callbacks run only when a package first needs an alias.

Artifact paths are cleaned without converting them to absolute paths. Use the
same base for artifacts and stale paths. Files and overlays return detached byte
slices. The library does not infer Go language versions or target ownership.

## Output ownership

`Commit` checks every destination and explicit stale path before publication. It
rejects nonregular files and symlink parents, then stages changed bytes beside
the destination. A desired file cannot also be a parent directory of another
desired file. Missing stale files are omitted during preflight. Ownership
callbacks receive detached content snapshots; mutations do not affect no-op
detection. Ownership and cancellation are rechecked before replacement/removal.
Unchanged files retain their identity. Changed files retain existing permission bits;
new files use `0644`. Other metadata, including owner, ACLs and extended
attributes, is not preserved. Consumers requiring that metadata need a different
publication policy.

Replacement follows os.Rename platform guarantees and is atomic per file on
Unix. A late failure or cancellation can leave earlier files committed. There is
no multi-file transaction or rollback. Staging cleanup errors join the returned
error. Callers serialize writers; these checks do not
protect against an adversarial concurrent filesystem actor. Read-only generation
modes must not call `Commit`.

## Tool adapters

`packageload.Load(nil, ...)` uses go/packages defaults. Config and Load copy
mutable slices, maps and overlay bytes. Discovery may intentionally return
incomplete types; call `Errors` when correctness is required. Passing a context
or overlay does not itself establish filesystem or module-download isolation.

`annotation.NewSourceCompiler` loads named Go struct schemas through builtin
catalogs, file-local aliases or fully qualified references. `File` resolves bindings;
`SourceFile.Parse` validates schema targets, repetition, property types and
omission/default rules, returning portable canonical usages. It validates known
foreign-domain annotations as well as those interpreted by the caller.

`TypeComments` prefers a type's doc group and otherwise uses its enclosing
declaration doc. In grouped declarations this fallback applies to each selected
type. The caller supplies semantic targets, distinguishing functions, receiver or
interface methods and fields. The source compiler does not discover application
Beans or generate domain code.

`SourceSnapshots` and `VerifySources` provide portable consulted-source freshness
checks. `DependencySourceFor` emits the shared `zz_annotations.import.gen.go` input
for `go mod tidy`, excluding self-imports. Callers persist it through their own
artifact/output pipeline after parsing the selected package's complete annotation
set. Domain-specific cleanup cannot remove this file from unselected packages. Loading schemas
does not execute package initialization or require a complete application build.
See [source annotations](annotations.md) for the source language, exact public
API boundaries, type references and retention rules.
