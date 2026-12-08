# 架构 {#_1}

## 依赖方向 {#_3}

```mermaid
flowchart TB
    A["应用组件"] --> C["可移植契约<br/>ioc · lifecycle · ordered · event · environment"]
    I["独立运行时实现"] --> C
    G["代码生成器及其他工具"] --> M["可选可执行辅助功能<br/>pipeline · codegen"]
    C --> L["Go 标准库"]
    M --> L
```

运行时契约描述实现边界上的可观察行为，各包还提供元数据、值、校验及错误等具体辅助功能。
应用可以依赖所需的最小能力，而无需采用特定容器、事件分发器或配置引擎。

可选的 pipeline 和 codegen 包是可复用的可执行机制。流水线按声明顺序执行具名步骤，
失败立即停止。codegen 各包分别处理导入、不可变产物、诊断、严格模板和分阶段输出。
注释注解契约与标准 Schema 位于 `pkg/annotation`，共享源码编译器位于 `gosr/tools`。
各工具自行定义阶段、领域 Schema 及其解释、语义模型、依赖图算法和输出策略。

## 契约与机制 {#_2}

`pkg/ioc` 定义可移植元数据和错误语义。`DefinitionRegistry` 规定元数据的原子注册，
`BeanFactory` 规定查询；`ApplicationContext` 和 `ScopeManager` 是独立的可选能力。
`Provider`、`Optional` 和 `Lease` 分别表达延迟访问、值的缺失及资源生命周期。
定义不包含构造器、可执行配方或反射类型令牌。`pkg/lifecycle` 提供独立的初始化、激活和清理接口。

事件实现 `event.Event`，可通过嵌入 `BaseEvent` 实现。`Publisher` 规定同步投递语义，
`Listener` 约束事件类型。匹配、排序和分发引擎由具体实现提供。支持生命周期通知的容器还须满足
[可选集成契约](contracts/events-ordering.zh.md#optional-ioc-integration)。

环境契约区分不可变原始属性源、占位符解析器、Profile 环境、固定修订版本的快照及类型化
`Bindable` 对象。解码、文件与网络资源、刷新和监听由具体实现负责，
同时须保持快照和绑定操作的原子性。

## 源码元数据与领域所有权

`pkg/annotation` 分别描述 Schema 定义和经过校验的注解用法。
包路径与类型名标识一个注解，短引用和全限定引用都解析为同一标识。
类型化字面量保留源码精度，每个属性独立记录是否显式填写，以及输入／默认／缺失来源。
`meta`、`ioc`、`props`、`http`、`aop` 定义包仅包含源码声明，
不包含运行时发现或容器引擎。

源码编译器加载显式选择的定义包，不执行初始化。使用方根据声明种类确定注解的目标位置，
执行领域位置限制并处理注解；其他领域的已知 Schema 同样接受通用校验。
Gosr 声明可移植的 HTTP 注解；Controller 管理、路由分析和后端集成由使用方负责。
Gosr 不提供 HTTP 服务端或路由实现。可移植的 AOP Schema 与调用契约见 [AOP 与 HTTP 调用](contracts/aop.zh.md)。
注解语法、类型引用边界和生成依赖输入见[注释注解](contracts/annotations.zh.md)。

## 独立工具模块 {#_4}

```mermaid
flowchart TB
    G["代码生成器"] --> T["gosr/tools 加载与源编译"]
    G --> F["格式化集成"]
    T --> R["gosr 根模块辅助功能"]
    T --> X["x/tools"]
    F --> U["生成器选择的格式化工具"]
```

`gosr/tools` 具有独立的模块路径、go.mod 和版本，提供包加载与源码 Schema 编译，运行时契约不导入它。
同时使用两个模块的工程分别声明并解析两个模块路径。工作区选中 gosr 不会自动选中嵌套的 tools 模块。

## 兼容性

按所需能力导入包。各模块 go.mod 声明最低语言版本和依赖要求；使用方的构建可能按照
Go 模块版本选择规则选中更高的依赖版本。工具适配器的部分行为来自底层库，升级 tools
模块时须检查相关依赖。

IoC 契约标识符是不透明的精确字符串。生成器可以用它编码 Go 类型，但 gosr 不规定共享编码、
可执行配方或跨生成器 ABI。生成器与运行时须明确约定这些细节。
