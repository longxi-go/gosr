# AOP and HTTP invocation contracts

```mermaid
flowchart LR
    S[Source annotations] --> C[Static selection and type checking]
    C --> P[Generated business proxy]
    P --> J[FunctionInvocation]
    J --> A[FunctionInterceptor chain]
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

`Signature` is the method-metadata interface. `FunctionSignature` implements it
with validated declaration data. `NewFunctionSignature` copies the parameter,
result and interface sequences. A logical method is
identified by `MethodIdentity{BeanID, Name}`; all exposed interface memberships
remain available through `Interfaces()`.

`Parameters()` provides index, declared name, static `TypeDescriptor` and
variadicness. `Arguments()` provides node-local argument slots with the same static
descriptors. Slots are copied; referenced pointers, slices and maps retain normal
Go sharing. There is no reflection-based type inference or mutable argument table.

Only a leading standard `context.Context` and a trailing standard `error` are
framework channels. Other Context parameters and error results remain business
data. `aop.Lookup[T](signature)` delegates to the Annotation query contract and
returns `option.Option[T]`; `aop.LookupAll[T](signature)` preserves occurrence
order. The queries are package functions because Go interfaces cannot declare
generic methods. Effective annotation provenance can retain several declarations
through `Usage.Sources`.

## Interception contract

`FunctionInterceptor.Invoke(FunctionInvocation) InvocationResult` is the common
extension point for method interception. Every node receives the same call-local
contract and controls whether to continue. `FunctionInvocation` embeds `JoinPoint`
and exposes the current `Signature`, a shallow `Arguments()` snapshot, the
effective `Context`, `Proceed()` and `ProceedWith(ctx, arguments)`. `Proceed`
advances once with the current values; `ProceedWith` supplies values for the
downstream segment. Neither operation changes arguments already received by an
outer interceptor.

`InvocationResult` carries non-error results in `Values []Value` and the method's
trailing `Err error`. A non-nil error with no result values is a short circuit;
the generated method bridge supplies zero values for the declared non-error
results. Otherwise `Values` must contain the complete non-error result tuple.
IoC validates this shape during dispatch and emits statically typed assignments
at each generated method boundary.

`Value` keeps its erased storage private. `ValueOf[T]` records the source type,
including a typed nil; `ValueAs[T]` extracts only that exact source type. The
generated bridge then uses ordinary Go assignment to pass a value to a declared
parameter type. A zero `Value` is invalid. This preserves compile-time
assignability rules without runtime type inspection or reflection.

`ReplayFunctionInvocation` is an optional capability on the same invocation frame.
It provides explicit downstream replay without changing the single-use semantics
of `Proceed`. `Observer` is adapted to `FunctionInterceptor`; it receives a
read-only observation and the framework advances the chain after entry.

Ordinary continuations cannot be reused, called concurrently or retained after
their Advice returns. Invalid continuation use returns a typed
`aop:protocol_misuse` error through `InvocationResult.Err`; it does not use panic
as a protocol signal. Panics raised by the target or Advice retain their normal
Go propagation semantics. Context replacement must retain the call identity and
cannot remove required cancellation, deadlines or owner checks. IoC-generated
business proxies require the method's final result to be the standard `error`
type; the public business signature otherwise remains unchanged.

Replay is available only for methods whose signature supplies the leading
Context and trailing error channels. Each attempt receives an explicit argument
snapshot and rebuilds downstream execution state. Replay does not clone or roll
back business data. Attempt resources must finish cleanup before another attempt;
cleanup failure prevents further replay along the affected active invocation
ancestry. Retry policy and execution mechanics remain separate responsibilities.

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

`Exchange` pairs portable `Request` and `Response` interfaces. A Request exposes
the incoming method, a URL value, a one-shot body reader, the peer address when
available, and a read-only `Header`. Header field names are case-insensitive;
`Values` returns an independent slice and `Names` is unique and sorted. Request
header writes return `web.ErrReadOnlyHeader`.

Response models the live output stream. A new response selects status 200;
`SetStatusCode` changes the provisional final status. Header changes remain
available until commitment. `Commit` sends status and headers without a body;
the first body `Write` or supported `Flush` commits automatically. Committed
responses reject later status and header changes. This contract covers final
status codes from 200 through 599; informational responses and connection
hijacking remain transport-level operations.

An adapter explicitly calls `web.Bind` and revokes the binding when request
processing ends. `web.Lookup(ctx)` returns no value outside an active binding;
it never constructs a mock. Gosr does not expose a native request or writer, and
revocation does not extend either transport object's lifetime.

An Around Advice may write an authentication rejection through
`Exchange.Response()` and omit its continuation when its declared result permits
a short circuit. Writing or committing the response makes that choice visible
to the adapter. The Gin adapter aborts later native handlers after the AOP chain
unwinds. If an error occurs before commitment, the configured error policy maps
it; after commitment, the adapter reports the error without replacing the
response.

`pkg/web/webtest.NewRequest` and `NewResponse` return interface-based test
fixtures backed by private implementations. They grant no authentication or
container ownership; tests bind them with the same `web.NewExchange` and
`web.Bind` contracts used by adapters.
