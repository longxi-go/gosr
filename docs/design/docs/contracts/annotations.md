# Source annotations

Source annotations describe compile-time intent through Go comments and named Go
struct schemas. `pkg/annotation` owns portable identities, typed values and source
provenance. The separate `gosr/tools/pkg/annotation` package loads schemas from
source and validates applications. Domain processors decide what validated
metadata means for construction, property binding or generated output.

```mermaid
flowchart TB
    D["Named Go struct + meta annotations"] --> S["Source Schema compiler"]
    B["Framework builtin catalogs"] --> R["Resolve namespace/name or explicit reference"]
    U["File-local aliases + application comments"] --> R
    R --> S
    S --> V["Canonical Usage<br/>typed values + presence + origin"]
    V --> C["Consumer domain validation"]
    C --> G["Consumer generation and runtime contracts"]
    S --> I["Consulted-source snapshots + dependency input"]
```

Compiling annotations does not execute application initialization, construct Beans
or read an Environment. Root contracts use only the standard library; source
loading and Go type checking belong to the separately versioned tools module.

## References and file scope

Every application MUST use `+at:<namespace>:<reference>`. Framework definitions
use a registered namespace; developer-defined annotations MUST use `custom` with
a current-package name, file-local package alias or full package/type reference.
Namespaces cannot be omitted, including on explicit references. `+annotation:import` is an import
directive, not an application, and retains its separate syntax.

Write each application on its own `//` line in the declaration's doc comment:

```go
// +at:ioc:Component
// +at:props:ConfigurationProperties:prefix="service"
type Configuration struct{}
```

Framework-provided annotations may use `+at:<namespace>:<Name>` when the
generator registers that definition as a builtin. The source compiler includes
these standard catalogs:

| Namespace | Definition owner |
| --- | --- |
| `annotation` | `github.com/longxi-go/gosr/pkg/annotation/meta` |
| `ioc` | `github.com/longxi-go/gosr/pkg/annotation/ioc` |
| `props` | `github.com/longxi-go/gosr/pkg/annotation/props` |
| `http` | `github.com/longxi-go/gosr/pkg/annotation/http` |
| `aop` | `github.com/longxi-go/gosr/pkg/annotation/aop` |

The [AOP contract](aop.md) defines Aspect, Pointcut, Around, Observe and Proxy schemas.

A namespace can contain definitions from several packages or modules. Each
`annotation.Builtin` binds its canonical name and explicit `Aliases` in a namespace
to one package-path/type identity. `SourceOptions.Builtins` adds framework catalogs to an invocation. Standard schema
packages expose `Builtins()` to supply their bindings. A repeated identical binding
is accepted; conflicting identities for one namespace/name are rejected before
source analysis. Unknown short names never trigger dependency searches.

Explicit aliases and full references retain their namespace. For custom
schemas, `+at:custom:Audited` resolves only within the source file's Go package.
Cross-package references use `+at:custom:audit.Audited` or
`+at:custom:example.com/project/audit.Audited`; no builtin registration is required.
The compiler obtains the current package import path from Go package loading;
package names and directory names do not determine canonical identity. A missing
local definition is an error, without fallback to aliases, catalogs or dependencies.
The `custom` namespace does not accept builtin catalog bindings. Framework references must resolve to an identity registered in their
namespace, even when written through an alias or full path. Generators processing the same source must use the same additional
catalogs when that source contains framework shorthand. Registering a catalog
neither loads unused definitions nor activates domain behavior.

Explicit annotation imports bind aliases in one source file:

```go
package application

type Service struct{}

// +annotation:import:alias=defs,path="github.com/longxi-go/gosr/pkg/annotation/ioc"
// +at:ioc:defs.Bean
func NewService() *Service {
    return &Service{}
}
```

`+at:ioc:Bean`, `+at:ioc:defs.Bean` and
`+at:ioc:github.com/longxi-go/gosr/pkg/annotation/ioc.Bean` resolve to the same
package-path/type identity with this binding. Aliases never change property or
duplicate validation. An explicit unresolved alias is an error; tools do not scan
packages by short name or substitute a builtin after alias resolution fails.

`self` and `this` are ordinary aliases, not reserved names. A developer may write
`+annotation:import:alias=self,path="example.com/project/audit"` and use
`+at:custom:self.Audited`, including when that package is the current package.
Without that import, `self.Audited` is unresolved; use `+at:custom:Audited` for an
import-free local reference. All forms share canonical identity and duplicate checks.

`+annotation:import:alias=...,path="..."` applies only to its file, regardless of
its position within that file. Paths must be quoted. Omitting `alias` uses the referenced package’s declared name, not the last path segment. Duplicate aliases and
conflicts with ordinary Go imports are errors. Comment imports do not replace Go
imports needed for compiled field types, and ordinary Go imports alone do not
bind an annotation-schema alias. Unknown schemas, attributes and builtin shorthand
produce diagnostics rather than being silently ignored. Unknown namespaces and references placed in the wrong namespace are errors.
Namespace and alias spellings do not change canonical schema identity.

## Define a schema

A schema is a named, nongeneric struct marked with `Definition` and an explicit
`Target`. Each field must be a single exported field with its own `Attribute`.
Embedding does not inherit attributes or applications.

```go
package audit

// +at:annotation:Definition
// +at:annotation:Target={function,struct,method}
// +at:annotation:Repeatable
type Audited struct {
    // +at:annotation:Attribute:name=value
    Value string

    // +at:annotation:Attribute:name=enabled,default=false
    Enabled bool

    // +at:annotation:Attribute:name=tags,optional=true
    Tags []string
}
```

The Go field determines its type. The meta annotation declares its external
attribute name and omission policy; it does not repeat the field's type as text.
For a schema package `example.com/project/audit`, applications can use:

```go
// +annotation:import:alias=audit,path="example.com/project/audit"
// +at:custom:audit.Audited="payment"
// +at:custom:audit.Audited:value="delivery",enabled=true,tags={"orders","outbound"}
type Service struct{}
```

### Value shorthand and implicit metadata

Every schema supports an attribute named `value`.
`+at:custom:security.RequiresRole="admin"` and
`+at:custom:security.RequiresRole:value="admin"` are equivalent.

If no field declares `name=value`, the source compiler appends an optional string
attribute with no default. Its value, supplied state and source position are
retained in `Usage.Attributes` and runtime `MetadataContext.Usages()`. Omitting it
retains absence; an explicit empty string remains supplied. It does not add a Go
field or become the value of another declared attribute.

```go
package security

// +at:annotation:Definition
// +at:annotation:Target={method}
type RequiresRole struct{}
```

An explicit `name=value` declaration replaces the implicit attribute and keeps
its Go type, requiredness and default. For example, `Order.Value` is an integer,
so `+at:ioc:Order=100` is validated as an integer. A schema requiring direct typed
access through `.Value` must declare that field with `Attribute:name=value`.

Marker annotations such as `Primary` and `Lazy` retain presence-based semantics.
Their implicit string metadata does not disable them or become a Bean selector.
`Bean="service"` likewise supplies metadata; Bean naming uses `Bean:name="service"`.

### Core meta definitions

| Meta annotation | Target | Contract |
| --- | --- | --- |
| `Definition` | Struct | Opt a named nongeneric struct into schema compilation |
| `Target` | Struct | Required `value` list of semantic declaration sites |
| `Repeatable` | Struct | Permit repeated applications of one canonical schema on one declaration |
| `Attribute` | Field | Required `name`; `optional` defaults to false; optional `default` holds static literal syntax |

Targets are `struct`, `interface`, `function`, `method` and `field`. Receiver
methods and interface-declared methods both use `method`; an AST `Field` is not a
semantic target category. Consumers select targets from declaration meaning and
apply additional domain placement rules. A missing `Repeatable` means repeated
applications are invalid, including applications written through different
aliases. Repetition does not relax domain uniqueness rules.

### Supported field types and literals

Schema fields support strings, booleans, integers, floating-point types, named
versions of those scalar types, `annotation.TypeRef`, and one-dimensional slices
of supported scalar or type-reference values. Maps, arbitrary structs,
interfaces, pointers and nested slices are not schema attribute types.

Strings can be quoted or unquoted where the syntax permits; quote punctuation
and empty strings. Brackets and parentheses must nest correctly outside quoted
text. Booleans are `true` or `false`. Numeric values preserve their
source spelling and precision; the source compiler checks representation bounds
against the field's Go type. Lists use `{item,item}` and `{}` is an explicit empty
list. A `default` uses the same static literal grammar as its described field.
Defaults do not call functions or expand Environment placeholders. Generic string
parsing preserves placeholder text; a domain processor may define interpretation
for a specific attribute.

## Presence, defaults and values

| Declaration policy | Omitted application value | Present | Origin |
| --- | --- | --- | --- |
| No `optional` or `default` | Error: required attribute | — | — |
| `optional=true` without default | No effective value | `false` | `AbsentOrigin` |
| Explicit `default` | Use the checked schema literal | `false` | `DefaultOrigin` |
| Supplied input, including a zero or empty form | Keep the supplied value | `true` | `SuppliedOrigin` |

A default alone permits omission; `optional=true` is not required alongside it.
Defaults fill only omissions. Explicit `false`, `0`, `""` and `{}` never become
missing values. Required presence does not imply nonempty content: for example,
`ConfigurationProperties` requires `prefix` but accepts `prefix=""` for root
binding. Domain rules may separately reject an empty Bean name or qualifier.

`Usage` retains canonical `Definition`, semantic `Target`, application `Position`
and an ordered `Attributes` slice. Each `AttributeValue` retains `Present`,
`Origin`, its typed `Value` and source `Position`. An absent optional attribute has
`InvalidKind`; a supplied attribute points to its application comment and a
default points to the schema field that declares it.

`Value` offers `Kind`, `Scalar`, `Reference` and `Items`; constructors are `String`,
`Bool`, `Integer`, `Float`, `Reference` and `List`. Numeric constructors return an
error for invalid literals. List construction and access detach slice storage.
Definition and usage slices remain caller-owned; consumers must not mutate
shared metadata. `Definition.Validate` checks portable invariants; Go
assignability and domain interpretation require the source compiler and consumer.

## Type references

A schema uses `annotation.TypeRef` when an attribute denotes a Go type rather
than ordinary text:

```go
package contracts

import "github.com/longxi-go/gosr/pkg/annotation"

// +at:annotation:Definition
// +at:annotation:Target={function,struct}
type Contract struct {
    // +at:annotation:Attribute:name=value
    Value annotation.TypeRef
}
```

`TypeRef.Expression` represents pointers, composites and generic instantiations,
such as `*api.Service`, `map[string]*api.Service` or `api.Repository[string]`.
Supplied expressions retain their source spelling. Default references resolve in
the schema declaration's scope and use canonical package paths, including inside
composites, for example `[]*example.com/project/api.Service`. This portable spelling
is understood by `ResolveType`; it must not be pasted verbatim into generated Go.
Constant expressions within default type references, such as array lengths, are
resolved as part of the Go type. A usage file cannot change a default by binding
different aliases or constants.

Optional `PackagePath` and `Name` identify a resolved named type; they do not
replace a composite expression. `TypeRef.Validate` validates the portable
representation, not accessibility or Go assignability.

`SourceFile.Parse` checks semantic Go type validity, including references on
schemas from other domains, without requiring a complete application build. Consumers call
`SourceFile.ResolveType` with `TypeContext{Package, Position, Expression}` from
their checked Go package when they need types for domain checks. This independent
resolution reuses caller type identities and adds file-local ordinary and
annotation aliases in a detached scope; it also understands canonical default
expressions. Consumers then check assignability or interface implementation using
`go/types`. A string attribute with type-looking text remains a string.

## Standard definitions and domain boundaries

All IoC definitions below live in `pkg/annotation/ioc`. `function` means a
package-level constructor; `struct` means a named nongeneric component where the
domain contract requires one. Supplements require Bean registration; `Order` on a
`Listen` method is the exception. IoC consumers enforce signatures, construction,
selection, ownership, conditions, lifecycle and subscription behavior under the
[IoC](ioc-contracts.md), [event](events-ordering.md) and
[Environment](environment.md) contracts.

| Definition | Targets | Repeatable | Attributes and meaning |
| --- | --- | --- | --- |
| `Bean` | function | No | Optional `name`, `aliases`; register through a constructor |
| `Component` | struct | No | Optional `name`, `aliases`; allocate and inject fields |
| `Inject` | field | No | Optional `name`, `qualifiers`; select by field type when absent |
| `Param` | function | Yes | Required `parameter`, optional `name`, `qualifiers`; one selector per existing named constructor parameter |
| `Scope` | function, struct | No | Required `value`; omitted annotation means singleton; scope IDs remain extensible |
| `Qualifier` | function, struct | Yes | Required `value`; distinct nonblank candidate qualifiers |
| `Expose` | function, struct | Yes | Required `value: TypeRef`; add an assignable contract |
| `Primary` | function, struct | No | Flag; resolve single/optional selection ambiguity |
| `Lazy` | function, struct | No | Flag; defer singleton creation subject to lifecycle constraints |
| `DependsOn` | function, struct | Yes | Required `value`; construction and Init prerequisite by name or alias |
| `Order` | function, struct, method | No | Required integer `value`; collection/event order; a method override inherits its owner when omitted |
| `Profile` | function, struct | No | Required `value` list; validated profile predicates combined with OR |
| `ConditionalOnBean` | function, struct | Yes | Optional `type: TypeRef`, `name`; every supplied predicate must exist; neither supplied infers result type |
| `ConditionalOnMissingBean` | function, struct | Yes | Same selectors; every predicate must be absent |
| `ConditionalOnProperty` | function, struct | Yes | Required `name` list; optional `prefix`, `havingValue`; `matchIfMissing` defaults to false; names combine with AND |
| `Listener` | function, struct | No | Flag; subscribe a registered Bean implementing the event signature |
| `Listen` | method | No | Flag; subscribe a receiver method on a managed concrete owner |

Repeated conditions combine conjunctively. An omitted `havingValue` uses the
consumer's presence/non-false predicate; an explicitly empty value requires an
exact empty scalar. `DependsOn` does not define Start/readiness order. These
schema declarations do not implement a container or event dispatcher.

`pkg/annotation/props.ConfigurationProperties` targets structs, is nonrepeatable
and has one required string `prefix`. It requests generated binding intent;
loading configuration, choosing codecs/providers and registering Beans remain
consumer responsibilities.

### HTTP declarations

`pkg/annotation/http` defines the HTTP schemas below. All are non-repeatable.
The standard source compiler registers their canonical names and explicit aliases
in the `http` namespace.

| Builtin name | Schema type | Targets | Attributes |
| --- | --- | --- | --- |
| `Controller` | `Controller` | struct | Optional `name`, `aliases` |
| `Request` | `RequestMapping` | struct, function, method | Required `path`; optional `method` at the Schema level |
| `Get` | `GetMapping` | function, method | Required `value`: endpoint path |
| `Post` | `PostMapping` | function, method | Required `value`: endpoint path |
| `Put` | `PutMapping` | function, method | Required `value`: endpoint path |
| `Patch` | `PatchMapping` | function, method | Required `value`: endpoint path |
| `Delete` | `DeleteMapping` | function, method | Required `value`: endpoint path |
| `Head` | `HeadMapping` | function, method | Required `value`: endpoint path |
| `Options` | `OptionsMapping` | function, method | Required `value`: endpoint path |

`+at:http:Request:path="/api/v1/orders"` and
`+at:http:RequestMapping:path="/api/v1/orders"` are equivalent. Likewise,
`+at:http:Get="/:id"` and `+at:http:GetMapping="/:id"` resolve to the same
`GetMapping` definition. Applying both spellings on one declaration is a duplicate.
Aliases are explicit catalog entries; the compiler does not derive them by
trimming name suffixes. File-local package aliases and full references use the
schema's declared type name, such as `routes.GetMapping` or
`github.com/longxi-go/gosr/pkg/annotation/http.GetMapping`.

A Controller mapping supplies a base path and omits `method`. An endpoint's
`Request`/`RequestMapping` must supply a method; verb-specific mappings fix it.
The consuming compiler enforces those placement rules, path composition and
managed Controller semantics. A backend validates native handler signatures and
route syntax. Gosr defines the declarations, not a router, container runtime or
AOP processor.

## Generator integration and dependency retention

Create one source compiler per generator invocation; do not use it concurrently.
Construct it with
`NewSourceCompiler(ctx, SourceOptions{...})`, create a `SourceFile` with
`File(fset, astFile)`, and call `Parse(docGroup, target)` for each relevant
declaration. `TypeComments` prefers a type's own doc group, otherwise its enclosing
declaration's doc group. Generators own declaration traversal, orphan-comment
checks and domain-specific placement checks.

Use `compiler.Scope()` per generated package to share checked package and Schema
analysis while keeping dependency imports and source fingerprints independent.
`SourceOptions.Packages` may borrow syntax, types, type information and sizes
from a graph loaded with the same source selection. Partial nodes provide import
names only. Cache membership does not itself retain an annotation dependency;
each scope records the inputs consulted by its own usages.

```mermaid
flowchart LR
    R[Selected roots] --> T[Root syntax and types]
    E[Dependency export data] --> T
    U[Explicit annotation references] --> S[Schema source]
    S --> D[Consulted declarations]
    T --> C[Invocation cache]
    D --> C
    C --> P[Per-package input inventories]
```

Schema packages and consulted type, alias and constant declarations load on demand;
ordinary imports do not require a full source graph. The compiler copies configuration
slices and overlay bytes on construction. Reuse scopes only within that source selection.

Source selection follows the invocation's `Dir`, `Env`, `BuildFlags` and
`Overlay`, including module, workspace and explicit vendor selection. Referenced
schema packages are loaded independently of a complete application build, so
missing generated methods need not prevent initial discovery. Type errors in
function bodies and package-level `var` declarations of directly referenced schema
packages defer to the consumer's final Go checker. Imports, type declarations
(including aliases and constraints) and constants must still check successfully;
syntax errors are fatal. Consumers must validate the complete application overlay,
including bodies and variables, before accepting generated output. Loading source
never runs package initialization. Read-only module loading does not provide
filesystem or network isolation; ordinary Go loading may populate download and
build caches.

`Dependencies()` returns detached consulted source in deterministic path order.
`SourceSnapshots()` groups file digests by canonical package path and basename;
`VerifySources()` checks these snapshots against the current source selection.
The inputs include comment-only schema references and declarations read from
generated files while resolving schemas and type references. Incidental generated outputs are
excluded to avoid making an artifact depend on its own bytes.

`DependencySourceFor(DependencyOptions{PackageName, PackagePath})` emits the shared
`zz_annotations.import.gen.go` artifact, named by `DependencyFileName`. It contains
blank imports and a source digest, guarded by `//go:build annotation_dependencies`;
self-imports are excluded. `DependencyImports(packagePath)` returns the sorted
import set. `DependencySource(packageName)` is available when no owner package
needs exclusion.

A package has one shared artifact. Each domain generator must parse the complete
annotation set for that package before producing it; equivalent source selections
produce identical output. `DependencyGenerator` owns its canonical leading notice.
Other generated Go uses `pkg/codegen/generated` for first-line notices with short
project names: `ioc`, `nemo` or `gosr`. Consumers validate and persist outputs;
domain-specific stale-file sweeps must not remove the shared artifact from
unselected packages. Source compilation does not write files or change `go.mod`.
Keeping the generated input in the owning module allows
`go mod tidy` to retain comment-only schema dependencies through its all-tags
analysis. Normal builds exclude that file; generators do not enable its build tag
for application execution. The tag serves dependency retention: an explicit tagged
build can create import cycles when schemas import application packages. Never
persist generated inputs into dependency, module-cache or vendor directories.

## Runtime annotation values

```mermaid
flowchart TB
    D["Schema owner source"] --> A["atctl generate"]
    A --> I["Owner Identity methods"]
    U["Validated Usage"] --> M["SourceCompiler.Materialize"]
    I --> M
    M --> R["Typed reader + Usage reader"]
    R --> C["NewRecord → NewMetadata"]
    C --> Q["Find / FindAll"]
```

Source-only Schema analysis does not require a runtime interface. A Schema used in
runtime queries implements `annotation.Annotation`:

```go
type Annotation interface {
    Identity() Identity
}
```

The identity is the declaring package's import path and named type. Aliases,
builtin names and module versions are excluded. Generated methods use value
receivers, so both `Audited` and `*Audited` satisfy the interface. Queries do not
execute `Identity`, package initialization or constructors.

Generate methods in the Schema owner's module:

```sh
go install github.com/longxi-go/gosr/tools/cmd/atctl@latest
atctl generate --roots ./schema/...
atctl check --roots ./schema/...
```

Pin the CLI version in reproducible builds. `--dir` selects the working directory;
`--roots` accepts comma-separated Go package patterns and defaults to `.`.
`--tags` selects build tags. `generate.Options` additionally accepts the Go
environment and source overlay. Resolve module dependencies before running the
command; it uses readonly module loading and never edits `go.mod` or `go.sum`.

The unconstrained output is `zz_annotations.gen.go`, with the first-line notice
`Code generated by atctl. DO NOT EDIT.`. Definitions with build constraints use
separate, deterministically named files retaining their effective constraints,
including platform filename suffixes and the implicit cgo constraint. Generated
methods exclude build selections that already supply a handwritten method.
Generate each supported build selection
before distributing those variants. A valid handwritten value-receiver method
is preserved; pointer-only methods, incompatible signatures and an `Identity`
field are errors. Dependencies and vendor source are never generation targets.
Select every local owner package needed by the application in `--roots`.

`atctl` validates the combined overlay before writing. This permits first
generation when application code already uses an Annotation-constrained query.
Unrelated source errors remain fatal. Removing a definition removes its selected,
owned generated methods; unselected variants remain untouched. `check` performs
the same validation and regular-file/parent-path checks without writing. Files
without atctl ownership are not replaced.
Publication uses the shared output mechanism: each file is replaced atomically
where supported, but the complete file set is not a filesystem transaction.

### Typed materialization and queries

A generator passes checked usages, the output package path, a reader prefix and
its `imports.Set` to `SourceCompiler.Materialize`. The returned `Declarations`
contain concrete struct readers and Usage readers; `Records` contains ordered
`NewRecord` expressions. The caller assembles the file, applies its source notice,
formats it and checks the complete Go overlay before publication. External
attribute names are mapped to declared Go field names. Supported slices allocate
new storage on every read. Named scalar types and Go numeric bounds retain their
source-checked meaning. Inaccessible types are rejected when emitted syntax must
name them.

`NewMetadata(records...)` prepares an immutable occurrence sequence from these
records. Runtime consumers query by concrete type:

```go
found := annotation.Find[audit.Audited](metadata)
if found.IsSome() {
    audited := found.Unwrap()
    _ = audited.Enabled
}
all := annotation.FindAll[*audit.Audited](metadata)
```

The value and pointer forms read the same occurrence; pointer results are non-nil
independent copies. An absent type returns `None`, while an annotation containing
only zero values returns `Some`. `FindAll` preserves occurrence order. A single
`Find` with multiple occurrences panics with `*annotation.Error` and
`AmbiguousQuery`; it does not choose an arbitrary occurrence. Assignability to a
broader interface does not produce another query identity.

`MetadataContext.Has` compares canonical identities without reading values.
`Usages` returns detached metadata slices retaining `Present`, `Origin`, Target
and source positions. Queries may run concurrently when their generated readers
satisfy the isolation contract. `NewRecord` accepts compiler-verified concrete
struct readers; it cannot validate arbitrary closure behavior, verify a method's
returned identity without executing it, or clone arbitrary application objects.
Schema, reader type and Usage identity must agree before publication.

`pkg/option` provides `Some`, `None`, `IsSome` and `Unwrap`. Its zero value is absent;
present false, zero, empty string and typed nil remain present. Unwrapping absence
panics with `option.AbsentError` (`option:absent`). Option retains ordinary Go
reference semantics and is separate from an IoC optional-dependency wrapper.

`zz_annotations.gen.go` contains runtime identity methods. The separate
`zz_annotations.import.gen.go` retains generation-time dependencies under its
build tag. They have different owners and build purposes and must not be merged.
Neither artifact creates a global annotation registry or enables domain behavior.
