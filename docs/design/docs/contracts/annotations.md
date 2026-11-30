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

A namespace can contain definitions from several packages or modules. Each
`annotation.Builtin` binds its canonical name and explicit `Aliases` in a namespace
to one package-path/type identity. `SourceOptions.Builtins` adds framework catalogs to an invocation. Standard schema
packages expose `Builtins()` to supply their bindings. A repeated identical binding
is accepted; conflicting identities for one namespace/name are rejected before
source analysis. Unknown short names never trigger dependency searches.

Explicit aliases and full references remain available for builtins and custom
schemas. A custom definition needs no builtin registration when referenced
explicitly. Generators processing the same source must use the same additional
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

`+at:ioc:Bean`, `+at:ioc:defs.Bean`, `+at:defs.Bean`,
`+at:ioc:github.com/longxi-go/gosr/pkg/annotation/ioc.Bean` and
`+at:github.com/longxi-go/gosr/pkg/annotation/ioc.Bean` resolve to the same
package-path/type identity with this binding. Aliases never change property or
duplicate validation. An explicit unresolved alias is an error; tools do not scan
packages by short name or substitute a builtin after alias resolution fails.

`+annotation:import:alias=...,path="..."` applies only to its file, regardless of
its position within that file. Paths must be quoted. Duplicate aliases and
conflicts with ordinary Go imports are errors. Comment imports do not replace Go
imports needed for compiled field types, and ordinary Go imports alone do not
bind an annotation-schema alias. Unknown schemas, attributes and builtin shorthand
produce diagnostics rather than being silently ignored. Explicit references may
carry an unregistered namespace; its spelling must be a nonblank Go identifier
and does not change the referenced schema identity.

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
// +at:audit.Audited="payment"
// +at:audit.Audited:value="delivery",enabled=true,tags={"orders","outbound"}
type Service struct{}
```

Only an attribute explicitly named `value` permits whole-value shorthand.
`+at:ioc:Scope=singleton` and `+at:ioc:Scope:value=singleton` are equivalent.
Neither a single field nor a Go field named `Value` enables shorthand by itself.
Flags such as `Primary` have no attributes and reject `=false`.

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
