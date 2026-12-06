# Gosr roadmap

[English](roadmap.md) | [简体中文](roadmap.zh.md)

This roadmap describes available contract areas, supporting libraries and planned
capabilities.

| Stage | Capability and usable outcome | State |
| --- | --- | --- |
| G1 | Portable IoC metadata and independent lifecycle contracts | Implemented; [IoC specification](design/docs/contracts/ioc-contracts.md) defines metadata, lookup, ownership and lifecycle behavior |
| G2 | Independent ordering, typed synchronous events and optional container notifications | Implemented; [Ordering and event specifications](design/docs/contracts/events-ordering.md) define ordering and event-delivery behavior |
| G3 | Environment values, source/resolver/profile/snapshot and typed binding contracts | Implemented; [Environment specification](design/docs/contracts/environment.md) defines data and runtime semantics |
| G4 | Optional ordered-step runner and cohesive code-generation helpers | Implemented; [pipeline](design/docs/contracts/pipeline.md) and [codegen](design/docs/contracts/codegen.md) define executable behavior and ownership |
| G5 | Reproducible source/dependency checks, bilingual specifications and independent root/tools release workflows | Workflows provided; source checks are described in [contributing](design/docs/development.md#quality-gates) |
| G6 | Source-defined annotation contracts and a shared source compiler | Implemented; [source annotations](design/docs/contracts/annotations.md) specify canonical identity, typed values, meta schemas, portable IoC/configuration definitions and generator integration |
| G6a | Runtime Annotation queries, independent Option values and owner-method generation | Implemented; [runtime annotation values](design/docs/contracts/annotations.md#runtime-annotation-values) define concrete queries, isolation and atctl ownership |
| G6b | Portable AOP signatures, continuations, observation, assembly and explicit HTTP Exchange | Implemented; [AOP and HTTP invocation](design/docs/contracts/aop.md) defines ownership and failure constraints |
| G7 | Versioned behavioral catalog with adapters for independent implementations | Planned |

## Scope and dependencies

G1–G3 define portable semantics that implementations can adopt independently.
G4 supplies optional mechanisms with separate responsibilities; it does not define
domain behavior or a universal compiler framework.

G5 provides source and dependency checks and separate root/tools release workflows.
The [contribution guide](design/docs/development.md#quality-gates) documents source
and dependency checks.

G6 builds on G1–G4: root metadata and standard schemas remain independent of
source loading, while tools supplies source selection, validation, type references
and dependency inputs. Consumers retain domain semantics and output ownership.
Portable HTTP declarations share the same source metadata and explicit builtin
aliases. Runtime engines, backend adapters and AOP schemas are outside this
capability band.

G7 is planned to associate specification requirements with executable adapters for
independent implementations. The specifications define the required behavior;
adapters do not impose a reference runtime. Coverage is domain-specific: a container
adapter does not cover all event and environment behavior.

Additional domains require demonstrated shared needs and a separately scoped
contract design. Runtime and tool implementation roadmaps remain with their
respective projects.
