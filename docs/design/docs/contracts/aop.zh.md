# AOP 与 HTTP 调用契约

```mermaid
flowchart LR
    S[源码注解] --> C[静态选择与类型校验]
    C --> P[生成的业务代理]
    P --> J[JoinPoint / Signature]
    P --> A[Advice 调用链]
    A --> T[目标方法]
    H[HTTP 适配器] --> E[绑定到 Context 的 Exchange]
    E --> A
```

`pkg/aop` 规定方法元数据、续体能力、观测和链装配扩展契约，不负责 Bean 发现或业务
方法调用。实现方提供生成式桥接，并执行调用准入、续体有效期和资源所有权规则。
`pkg/web` 提供可独立于 AOP 与容器使用的 HTTP Exchange。

## 方法元数据

`FunctionSignature` 描述方法声明。`NewSignature` 校验其结构并复制参数、结果和接口
序列。逻辑方法由 `MethodIdentity{BeanID, Name}` 标识；`Interfaces()` 保留其全部
显式暴露的接口归属。

`Parameters()` 提供索引、声明名称、静态 `TypeDescriptor` 和可变参数标记。
`Args()` 提供当前节点的参数槽及对应类型描述。参数槽被复制，指针、slice 和 map
仍遵循 Go 的共享语义。框架不通过反射推断类型，也不提供可变的全链参数表。

只有首位标准 `context.Context` 与末位标准 `error` 是框架通道，其余位置的
Context 参数和 error 结果均为业务数据。`Signature.Lookup[T]()` 委托 Annotation
查询并返回 `option.Option[T]`；`LookupAll[T]()` 保留出现顺序。合并后的注解可以
通过 `Usage.Sources` 保留多个来源声明。

## 续体能力

| 契约 | 职责 |
| --- | --- |
| `JoinPoint` | 读取当前 Signature 和参数浅快照 |
| `ProceedingJoinPoint` | 对兼容的 Context/error 调用链推进一次 |
| `TypedJoinPoint[F]` | 获取与业务签名一致的 `Next() F` |
| `ReplayJoinPoint[F]` | 获取签名一致的显式托管重放函数 |
| `Observer` | 接收 `Observation` 并返回可选的 `ObservationExitFunc`，由框架推进下游 |

普通续体不得重复、并发或在所属 Advice 返回后调用。协议误用触发可识别的
`aop:protocol_misuse` panic。类型化 Next 的替换参数仅传递给下游，不回写外层的值
参数。替换 Context 必须保留调用身份，不能移除必需的取消、deadline 和所有者校验。

Replay 是独立能力，仅适用于具有首位 Context 和末位 error 通道的方法。每次尝试
显式传入类型化参数，并重建下游执行状态；框架不复制或回滚业务数据。前次尝试的
资源清理完成后才能继续。清理失败会禁止当前调用及受影响的活动祖先继续重放。
重试策略与尝试执行机制由实现方分别承担。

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

`Exchange.Request()` 和 `Exchange.Response()` 分别暴露原生 `*http.Request`
与 `http.ResponseWriter`。适配器必须显式调用 `web.Bind`，并在请求处理结束后撤销
绑定。`web.Lookup(ctx)` 在没有有效绑定时返回空值，不自动创建 Mock。

响应提交、错误映射与框架的 abort 行为由适配器负责。响应已经提交时不得重新
写入。撤销 Context 查询不会让调用方保存的原生 writer 在请求结束后仍可安全使用。
`pkg/web/webtest.NewRequest` 与 `NewResponse` 显式创建 `MockRequest`、
`MockResponse` 测试值，不赋予认证身份或容器资源所有权。
