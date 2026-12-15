# AOP 与 HTTP 调用契约

```mermaid
flowchart LR
    S[源码注解] --> C[静态选择与类型校验]
    C --> P[生成的业务代理]
    P --> J[FunctionInvocation]
    J --> A[FunctionInterceptor 调用链]
    A --> T[目标方法]
    H[HTTP 适配器] --> E[绑定到 Context 的 Exchange]
    E --> A
```

`pkg/aop` 规定方法元数据、续体能力、观测和链装配扩展契约，不负责 Bean 发现或业务
方法调用。实现方提供生成式桥接，并执行调用准入、续体有效期和资源所有权规则。
`pkg/web` 提供可独立于 AOP 与容器使用的 HTTP Exchange。

## 方法元数据

`Signature` 是方法元数据接口。`FunctionSignature` 使用经过校验的方法声明数据实现该
接口。`NewFunctionSignature` 会复制参数、结果和接口序列。逻辑方法由
`MethodIdentity{BeanID, Name}` 标识；`Interfaces()` 保留其全部显式暴露的接口归属。

`Parameters()` 提供索引、声明名称、静态 `TypeDescriptor` 和可变参数标记。
`Arguments()` 提供当前节点的参数槽及对应类型描述。参数槽被复制，指针、slice 和 map
仍遵循 Go 的共享语义。框架不通过反射推断类型，也不提供可变的全链参数表。

只有首位标准 `context.Context` 与末位标准 `error` 是框架通道，其余位置的
Context 参数和 error 结果均为业务数据。`aop.Lookup[T](signature)` 委托 Annotation
查询并返回 `option.Option[T]`；`aop.LookupAll[T](signature)` 保留出现顺序。查询采用包级
函数，因为 Go 接口不能声明泛型方法。合并后的注解可以通过 `Usage.Sources` 保留多个
来源声明。

## 拦截契约

`FunctionInterceptor.Invoke(FunctionInvocation) InvocationResult` 是方法拦截的统一扩展
接口。每个节点接收同一套调用局部契约，并决定是否继续。`FunctionInvocation` 内嵌
`JoinPoint`，提供当前 `Signature`、参数浅快照 `Arguments()`、生效的 `Context`、
`Proceed()` 和 `ProceedWith(ctx, arguments)`。`Proceed` 使用当前值向下推进一次；
`ProceedWith` 为下游调用段传入替换值。两者都不会修改外层拦截器已接收的参数。

`InvocationResult` 使用 `Values []Value` 携带非 error 返回值，并用末尾的 `Err error`
表示方法的 error 返回位。非 nil error 且 `Values` 为空表示短路；生成的方法桥接会为
声明的非 error 返回值补零值。其他情况下，`Values` 必须包含完整的非 error 返回元组。
IoC 在分发时校验此结构，并在生成的方法边界执行静态类型赋值。

`Value` 不公开被擦除类型的存储。`ValueOf[T]` 记录源类型，包括有类型的 nil；
`ValueAs[T]` 只提取完全相同的源类型。随后生成的桥接代码通过普通 Go 赋值把值传给
声明类型。零值 `Value` 无效。该设计保留 Go 的静态赋值规则，不在运行时检查类型或
使用反射。

`ReplayFunctionInvocation` 是同一调用帧上的可选能力，可显式重新执行下游，而不改变
`Proceed` 的单次调用语义。`Observer` 适配到 `FunctionInterceptor`；它接收只读观测，
由框架在入口回调之后推进调用链。

普通续体不得重复、并发或在所属 Advice 返回后调用。续体协议误用通过
`InvocationResult.Err` 返回带有 `aop:protocol_misuse` 分类的类型化错误，不以 panic
作为协议错误信号。目标方法或 Advice 主动触发的 panic 仍按 Go 的传播语义处理。
替换 Context 必须保留调用身份，不能移除必需的取消、deadline 和所有者校验。IoC
生成的业务代理要求方法的最后一个返回值为标准 `error` 类型；其余公开业务签名保持不变。

Replay 仅适用于具有首位 Context 和末位 error 通道的方法。每次尝试显式接收参数
快照，并重建下游执行状态；框架不复制或回滚业务数据。前次尝试的资源清理完成后
才能继续。清理失败会禁止当前调用及受影响的活动祖先继续重放。重试策略与尝试执行
机制由实现方分别承担。

## 观测通知

观测通知是可选的。每次进入 Observer 时，框架传入方法签名和当前节点的参数浅快照。
Observer 不持有续体，不能拒绝调用或替换结果。下游由框架推进；Observe 返回非 nil
回调时，框架在退出该节点时调用一次。返回 nil 表示只观测入口。

位于重放区段内的 Observer 随每次实际进入的尝试执行；位于区段外时观测整次调用。
外层 Advice 短路可能使内层 Observer 不被进入。移除观测通知不能移除目标方法的
下游调用。

## 结束状态与诊断

```mermaid
stateDiagram-v2
    [*] --> Entered
    Entered --> Returned: 返回方法元组
    Entered --> Panicked: 未恢复的 panic
    Entered --> Aborted: Goexit
    Returned --> ExitCallback
    Panicked --> ExitCallback
    Aborted --> ExitCallback
    ExitCallback --> Cleanup
    Cleanup --> [*]
```

`Outcome` 是当前节点退出时的稳定只读快照。`Error()` 读取传播的错误，`Panic()`
区分未恢复的 panic。Returned 包括正常返回业务 error 的情况；Aborted 不伪造结果，
也不恢复 Goexit。保留快照不会延长 Bean、Scope 或 HTTP 对象的有效期。

没有显式 Advice 映射时，业务值、部分结果、error 与 panic 身份保持不变。下游正常
返回后，观测结束回调自身的 panic 向外传播；下游已经在展开 panic 时，保留原
panic，独立报告观测回调产生的附加 panic。框架显式管理的清理回调逐个隔离并全部
执行，清理失败不能覆盖已有业务 panic。诊断不经过业务 Advice 链，报告器失败也
不能改变业务结果。

错误码统一使用 `aop:` 前缀。错误中的方法和绑定字段携带已知的归属信息，原因可
通过 `errors.Is` 与 `errors.As` 查询。Advice、诊断和清理回调不得将 Goexit 或进程
终止作为可恢复的控制协议。

## 链装配扩展

绑定依次按 PriorityOrdered 分组、Order 升序和稳定绑定身份排序。排在前面的绑定
位于外层；结束处理按实际嵌套逆序退出。该顺序不代表 Bean 初始化顺序。

`BeforeAssemblyProcessor` 接收已选择但未排序的绑定；`AfterAssemblyProcessor`
接收最终固定顺序。两阶段均提供隔离的 `Assembly` 元数据，采用相同的处理器顺序，
并允许拒绝发布。处理器不能安装调用器或修改静态 Pointcut 的选择结果。未注册
处理器时按常规流程装配。

## HTTP Exchange

`Exchange` 组合可移植的 `Request` 与 `Response` 接口。Request 提供收到的 HTTP 方法、
URL 值、一次性请求体读取器、可用时的对端地址，以及只读 `Header`。Header 名称
按大小写不敏感方式访问；`Values` 返回独立切片，`Names` 返回去重后的排序名称。
写入 Request Header 会返回 `web.ErrReadOnlyHeader`。

Response 表示实时响应输出。新响应的状态码为 200；`SetStatusCode` 设置尚未提交的
最终状态。响应提交前可以修改 Header。`Commit` 只发送状态与 Header；首次调用
`Write` 或支持的 `Flush` 会自动提交。提交后修改状态或 Header 会失败。该契约支持
200 至 599 的最终状态码；信息响应与连接劫持仍属于传输层操作。

适配器显式调用 `web.Bind`，并在请求处理结束时撤销绑定。没有有效绑定时，
`web.Lookup(ctx)` 返回空值，不会自动创建 Mock。Gosr 不暴露原生请求对象或 writer；
撤销绑定也不会延长传输对象的有效期。

Around Advice 可以通过 `Exchange.Response()` 写入认证拒绝响应；当声明的返回类型
允许短路时，不调用续体。写入或提交响应会将该决定传递给适配器。AOP 调用链展开后，
Gin 适配器会中止后续原生 handler。提交前发生的错误交由配置的错误策略映射；提交后
发生错误时只报告，不替换已有响应。

`pkg/web/webtest.NewRequest` 和 `NewResponse` 返回基于私有实现的接口测试对象。它们
不赋予认证身份或容器所有权；测试通过与适配器相同的 `web.NewExchange` 和 `web.Bind`
契约进行绑定。
