# AOP and HTTP invocation contracts

```mermaid
flowchart LR
    S[Source annotations] --> C[Static selection and type checking]
    C --> P[Generated business proxy]
    P --> J[JoinPoint / Signature]
    P --> A[Advice chain]
    A --> T[Target method]
    H[HTTP adapter] --> E[Context-bound Exchange]
    E --> A
```

`pkg/aop` defines method metadata, continuation capabilities, observation and
assembly extension contracts. It does not discover Beans or invoke business
methods. Implementations supply generated bridges and enforce admission,
continuation lifetime and resource ownership. `pkg/web` supplies a portable HTTP
Exchange independently of AOP and containers.

## Method metadata

`FunctionSignature` is declaration data. `NewSignature` validates its shape and
copies the parameter, result and interface sequences. A logical method is
identified by `MethodIdentity{BeanID, Name}`; all exposed interface memberships
remain available through `Interfaces()`.

`Parameters()` provides index, declared name, static `TypeDescriptor` and
variadicness. `Args()` provides node-local argument slots with the same static
descriptors. Slots are copied; referenced pointers, slices and maps retain normal
Go sharing. There is no reflection-based type inference or mutable argument table.

Only a leading standard `context.Context` and a trailing standard `error` are
framework channels. Other Context parameters and error results remain business
data. `Signature.Lookup[T]()` delegates to the Annotation query contract and
returns `option.Option[T]`; `LookupAll[T]()` preserves occurrence order. Effective
annotation provenance can retain several declarations through `Usage.Sources`.

## Continuation capabilities

| Contract | Responsibility |
| --- | --- |
| `JoinPoint` | Read the current Signature and shallow argument snapshot |
| `ProceedingJoinPoint` | Advance a compatible common Context/error chain once |
| `TypedJoinPoint[F]` | Obtain `Next() F` with the exact business signature |
| `ReplayJoinPoint[F]` | Obtain an explicit replay function with the exact managed signature |
| `Observer` | Receive an `Observation` and return an optional `ObservationExitFunc`; the framework advances the chain |

Ordinary continuations cannot be reused, called concurrently or retained after
their Advice returns. Protocol misuse is a recognizable `aop:protocol_misuse`
panic. Replacements passed to typed Next affect only the downstream invocation;
they do not rewrite outer value parameters. Context replacement must retain the
call identity and cannot remove required cancellation, deadlines or owner checks.

Replay is a separate capability for methods with the leading Context and trailing
error channels. Every attempt receives explicit typed inputs and rebuilds
downstream execution state. It does not clone or roll back business data. Attempt
resources must finish cleanup before another attempt; cleanup failure prevents
further replay along the affected active invocation ancestry. Retry policy and
execution mechanics remain separate implementation responsibilities.

## Observation

Observation is optional. Each entered Observer receives the method signature and
a shallow snapshot of that node's arguments. It has no continuation capability and
cannot veto the invocation or replace its result. The framework advances downstream
and, if Observe returned a non-nil callback, calls that callback once on exit. A nil
callback means entry-only observation.

An Observer inside a replayed segment runs for each entered attempt; an Observer
outside it observes the aggregate call. A short-circuiting outer Advice can prevent
an inner Observer from being entered. Removing observation must not remove the
continuation that invokes the target.

## Completion and diagnostics

```mermaid
stateDiagram-v2
    [*] --> Entered
    Entered --> Returned: method tuple returned
    Entered --> Panicked: unrecovered panic
    Entered --> Aborted: Goexit
    Returned --> ExitCallback
    Panicked --> ExitCallback
    Aborted --> ExitCallback
    ExitCallback --> Cleanup
    Cleanup --> [*]
```

`Outcome` is a stable read-only snapshot of a node's exit. `Error()` exposes its
propagated error; `Panic()` distinguishes an unrecovered panic. Returned includes
ordinary business errors. Aborted does not fabricate a result or recover Goexit.
Retaining a snapshot does not extend Bean, Scope or HTTP object lifetimes.

Without explicit Advice mapping, business values, partial results, errors and
panic identities are preserved. Observation callbacks that panic after a normal
return propagate their panic. When a downstream panic is already unwinding, it
wins; a second observation panic is reported independently. Explicit framework
cleanup callbacks are isolated and all are attempted. Cleanup failure cannot
replace an existing business panic. Diagnostics bypass the business Advice chain;
failure of a reporting sink must not change the result.

Error codes use the `aop:` prefix. The error's method and binding fields carry
known attribution; causes remain discoverable through `errors.Is` and
`errors.As`. Diagnostic callbacks, Advice and cleanup callbacks do not support
Goexit or process termination as a recoverable control protocol.

## Assembly extensions

Bindings are ordered by PriorityOrdered group, ascending Order and stable binding
identity. Earlier bindings are outermost. Completion follows actual nested exit
order. This does not order Bean initialization.

`BeforeAssemblyProcessor` receives selected unsorted bindings;
`AfterAssemblyProcessor` receives the final frozen order. Both receive detached
`Assembly` metadata, run in the same processor order and may reject publication.
They cannot install an invoker or change static Pointcut selection. Absence of a
processor does not prevent normal assembly.

## HTTP Exchange

`Exchange.Request()` and `Exchange.Response()` expose the native
`*http.Request` and `http.ResponseWriter`. An adapter must explicitly call
`web.Bind` and revoke the binding after request processing. `web.Lookup(ctx)`
returns no value outside an active binding; it never constructs a mock.

The adapter owns response commitment, failure mapping and framework-specific
abort behavior. A committed response must not be rewritten. Revoking Context
lookup does not make a saved native writer safe after request completion.
`pkg/web/webtest.NewRequest` and `NewResponse` create explicit `MockRequest` and
`MockResponse` test values; they grant no authentication or container ownership.
