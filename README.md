# gosr

[English](README.md) | [简体中文](README.zh_CN.md) | [Online manual](https://longxi-go.github.io/gosr/)

gosr specifies Go interfaces, data contracts and observable behavior for libraries
and frameworks. Its role is comparable to PHP PSR: independent implementations
expose shared contracts while choosing their own construction, storage, scheduling
and integration mechanisms.

The root module requires **Go 1.27.0 or later** and uses only the standard library.

```mermaid
flowchart TB
    A["Application components"] --> C["gosr contracts"]
    I["Container implementations"] --> C
    E["Event publishers"] --> C
    P["Configuration providers"] --> C
    G["Code generators"] --> H["Optional pipeline / codegen helpers"]
    G --> T["gosr/tools adapters<br/>Separate module and version"]
```

## Contracts

| Area | Public package | Specification |
| --- | --- | --- |
| Source annotations | `pkg/annotation`, `pkg/annotation/{meta,ioc,props,http,aop}` | [Schemas, canonical usages, presence and source compilation](docs/design/docs/contracts/annotations.md) |
| IoC | `pkg/ioc` | [Definitions, lookup, registration, scopes and errors](docs/design/docs/contracts/ioc-contracts.md) |
| Lifecycle | `pkg/lifecycle` | [Independent Init, Start, Stop and Destroy capabilities](docs/design/docs/contracts/ioc-contracts.md) |
| Ordering | `pkg/ordered` | [Precedence groups and ordering rules](docs/design/docs/contracts/events-ordering.md) |
| Events | `pkg/event` | [Typed events, synchronous publication and listeners](docs/design/docs/contracts/events-ordering.md) |
| Environment | `pkg/environment` | [Values, property resolution, profiles, snapshots and typed binding](docs/design/docs/contracts/environment.md) |
| AOP and HTTP invocation | `pkg/aop`, `pkg/web`, `pkg/web/webtest` | [FunctionInterceptor, FunctionInvocation, typed values, observation, assembly and Exchange](docs/design/docs/contracts/aop.md) |

Optional [pipeline](docs/design/docs/contracts/pipeline.md) and
[code-generation helpers](docs/design/docs/contracts/codegen.md) provide executable
support for tools. The separately versioned [tools module](tools/README.md) adapts
package loading and source-schema compilation. Adopting a runtime contract does
not require these helpers.

## Use a contract

Implement the capability your consumer expects. For example, an extension can
supply its own ordering value:

```go
package application

import "github.com/longxi-go/gosr/pkg/ordered"

type Audit struct{}

func (Audit) Order() int {
    return 100
}

var _ ordered.Ordered = Audit{}
```

The consumer samples and sorts extensions according to the
[ordering contract](docs/design/docs/contracts/events-ordering.md). No container
is required for this interface.

The [quick start](docs/design/docs/quick-start.md) demonstrates ordering and typed
event publication through the public interfaces.
[Architecture and compatibility](docs/design/docs/architecture.md) describe
implementation responsibilities, helper guarantees and generated-ABI boundaries.

## Source-defined annotations

Portable annotation schemas are Go structs with explicit meta annotations. The
source compiler resolves comments such as `+at:ioc:Component` and
`+at:props:ConfigurationProperties:prefix="service"` into canonical typed usages.
It preserves supplied, defaulted and absent values independently of Go zero values.
Framework builtins support namespace/name shorthand, file-local aliases and full
package/type references with the same identity. Every application uses `+at:<namespace>:<reference>`, including explicit
references. Developer-defined annotations use `custom`, for example
`+at:custom:Audited="payment"` for the current Go package. Cross-package
references use file-local imports or full package paths. Every schema supports a `value` attribute: without an
explicit declaration it is optional string metadata with no Go struct field.
`Reference="payment"` abbreviates `Reference:value="payment"`. `pkg/annotation/http` declares
portable Controller and request-mapping schemas in the `http` namespace.
`+at:http:Request` and `+at:http:Get` abbreviate `RequestMapping` and `GetMapping`;
full names remain valid. HTTP processing and backend integration belong to
consumers. See the
[source annotation guide](docs/design/docs/contracts/annotations.md) for schema
definitions, target rules, type references and generator integration.


Runtime queries use `annotation.Annotation`, `MetadataContext`, `Find[T]` and
`FindAll[T]`. `atctl` generates identity methods in Schema owner packages; shared
tooling emits concrete readers without reflection. `pkg/option` distinguishes an
absent annotation from a present zero value. See [runtime annotation values](docs/design/docs/contracts/annotations.md#runtime-annotation-values).

## Documentation and contribution

- [English manual](https://longxi-go.github.io/gosr/) · [Simplified Chinese manual](https://longxi-go.github.io/gosr/zh/)
- [Contract roadmap](docs/roadmap.md)
- [Contributing](docs/design/docs/development.md)
- [Documentation maintenance](docs/design/README.md)
- [Maintainer release guide](docs/maintainers/releases.md)
- [Release history](https://github.com/longxi-go/gosr/releases)
