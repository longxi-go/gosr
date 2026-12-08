# 注释注解

注释注解通过 Go 注释和具名 Go 结构体 Schema 表达编译期意图。
`pkg/annotation` 定义注解标识、类型化值和源码位置；独立的
`gosr/tools/pkg/annotation` 从源码加载 Schema 并校验注解用法。
构造、属性绑定和代码输出等领域含义由使用方的处理器决定。

```mermaid
flowchart TB
    D["具名 Go 结构体 + 元注解"] --> S["Schema 源码编译器"]
    B["框架内置目录"] --> R["命名空间／名称简写<br/>或显式引用"]
    U["文件内别名 + 注解用法"] --> R
    R --> S
    S --> V["Usage<br/>注解标识 + 类型化值<br/>填写状态 + 来源"]
    V --> C["使用方领域校验"]
    C --> G["使用方生成逻辑<br/>运行时契约"]
    S --> I["已读取源码快照 + 依赖输入"]
```

编译注解不会执行应用初始化、构造 Bean 或读取 Environment。
根模块契约仅依赖标准库；源码加载和 Go 类型检查位于独立版本的 tools 模块。

## 引用与文件作用域

每条注解在声明的文档注释中独占一行 `//`：

所有注解用法必须采用 `+at:命名空间:注解引用`。框架注解使用已注册的命名空间；
开发者自定义注解必须使用 `custom`，可通过当前包类型名、文件内包别名或完整包路径引用定义。
显式引用也不能省略命名空间。`+annotation:import` 属于导入指令，保留独立语法。

```go
// +at:ioc:Component
// +at:props:ConfigurationProperties:prefix="service"
type Configuration struct{}
```

框架提供的注解注册到生成器的内置目录后，可以使用 `+at:<namespace>:<Name>` 简写。
源码编译器包含以下标准目录：

| 命名空间 | 定义所属包 |
| --- | --- |
| `annotation` | `github.com/longxi-go/gosr/pkg/annotation/meta` |
| `ioc` | `github.com/longxi-go/gosr/pkg/annotation/ioc` |
| `props` | `github.com/longxi-go/gosr/pkg/annotation/props` |
| `http` | `github.com/longxi-go/gosr/pkg/annotation/http` |
| `aop` | `github.com/longxi-go/gosr/pkg/annotation/aop` |

[AOP 契约](aop.zh.md) 定义 Aspect、Pointcut、Around、Observe 和 Proxy Schema。

同一命名空间可以包含来自多个包或模块的定义。每个 `annotation.Builtin` 将一组
命名空间和名称绑定到唯一的包路径／类型身份；生成器通过 `SourceOptions.Builtins`
添加框架目录。`Builtin.Aliases` 将显式简写绑定到同一包路径／类型身份。
标准 Schema 包通过 `Builtins()` 提供绑定列表。重复的相同绑定可以接受；
同一命名空间和名称指向不同定义时，在源码分析前报错。未知简写不会触发依赖包搜索。

内置注解与自定义注解都支持显式别名和全限定引用。显式引用自定义定义时，无须注册到内置目录。
多个生成器处理同一份含有框架简写的源码时，必须配置相同的附加目录。
注册目录本身不加载未使用的定义，也不启用对应的领域行为。

`+at:custom:Audited` 只查当前文件所属 Go 包中的 `Audited`。编译器通过 Go 包加载
获得规范包路径，不从包名或目录名称推断。当前包找不到定义即报错，不回退到导入别名、
内置目录或其他依赖包。跨包可使用 `+at:custom:audit.Audited` 或完整包路径引用。

`self`、`this` 均不是保留名称。开发者可以显式声明
`+annotation:import:alias=self,path="example.com/project/audit"` 并使用
`+at:custom:self.Audited`，目标也可以是当前包。不声明导入时，`self.Audited` 无法解析；
同包免导入写法为 `+at:custom:Audited`。这些写法共用规范身份和重复检查。

显式注解导入在一个源文件内绑定别名：

```go
package application

type Service struct{}

// +annotation:import:alias=defs,path="github.com/longxi-go/gosr/pkg/annotation/ioc"
// +at:ioc:defs.Bean
func NewService() *Service {
    return &Service{}
}
```

在此绑定下，`+at:ioc:Bean`、`+at:ioc:defs.Bean` 和
`+at:ioc:github.com/longxi-go/gosr/pkg/annotation/ioc.Bean` 都解析为同一个包路径／类型身份。
别名不改变属性校验或重复检查。显式别名解析失败即报错；工具不按短名称扫描包，
别名解析失败后也不会改用内置定义。

`+annotation:import:alias=...,path="..."` 仅对其所在文件生效，与在文件中的位置无关。
路径必须加引号。省略 `alias` 时采用目标包实际声明的包名，与路径最后一段无关；
重复别名或与普通 Go 导入冲突会报错。
注释导入不能替代编译字段类型所需的 Go 导入；普通 Go 导入本身也不会绑定注解 Schema 别名。
未知 Schema、属性、命名空间或内置简写均产生诊断。框架注解的显式引用也必须
属于对应命名空间的注册目录；不能通过更换前缀改变归属。`custom` 专用于自定义定义的
引用，不允许注册内置目录绑定。命名空间和别名均不改变 Schema 的规范身份。

## 定义 Schema

Schema 是带有 `Definition` 和显式 `Target` 的具名非泛型结构体。
每个字段必须是单独声明的导出字段，并带有自己的 `Attribute`。
嵌入不会继承属性或附加在嵌入类型上的注解。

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

Go 字段确定值类型。元注解声明对外属性名和省略策略，不以文本重复字段类型。
Schema 包为 `example.com/project/audit` 时，用法如下：

```go
// +annotation:import:alias=audit,path="example.com/project/audit"
// +at:custom:audit.Audited="payment"
// +at:custom:audit.Audited:value="delivery",enabled=true,tags={"orders","outbound"}
type Service struct{}
```

### value 简写与隐式元数据

每个 Schema 均支持名为 `value` 的属性。
`+at:custom:security.RequiresRole="admin"` 与
`+at:custom:security.RequiresRole:value="admin"` 等价。

未通过字段声明 `name=value` 时，源码编译器补充一个可选的字符串属性，无默认值。
属性值、填写状态和源码位置保存在 `Usage.Attributes` 及运行时
`MetadataContext.Usages()` 中。省略时保持缺失，显式空字符串仍属于已填写值。
隐式属性不增加 Go 字段，也不会赋给其他已声明属性。

```go
package security

// +at:annotation:Definition
// +at:annotation:Target={method}
type RequiresRole struct{}
```

显式的 `name=value` 声明替代隐式属性，并保留字段类型、必填约束和默认值。
例如，`Order.Value` 为整数，`+at:ioc:Order=100` 按整数校验。
需要通过 `.Value` 直接访问具体注解值时，必须声明字段并标记 `Attribute:name=value`。

`Primary`、`Lazy` 等标记注解仍以是否存在决定行为；隐式字符串元数据不会禁用标记，
也不会成为 Bean 选择条件。`Bean="service"` 同样只提供元数据；Bean 名称仍通过
`Bean:name="service"` 指定。

### 核心元注解

| 元注解 | 目标 | 契约 |
| --- | --- | --- |
| `Definition` | 结构体 | 将具名非泛型结构体声明为 Schema |
| `Target` | 结构体 | 必填 `value` 列表，指定声明的语义位置 |
| `Repeatable` | 结构体 | 允许在同一声明上重复使用同一注解；以包路径和类型名判断是否相同 |
| `Attribute` | 字段 | 必填 `name`；`optional` 默认 false；可选 `default` 保存静态字面量语法 |

目标为 `struct`、`interface`、`function`、`method` 和 `field`。
接收者方法与接口声明的方法都属于 `method`；AST `Field` 不是语义目标分类。
使用方按声明含义选择目标，并执行额外的领域位置限制。
缺少 `Repeatable` 时不允许重复使用同一注解，即使用了不同的别名。
允许重复不意味着放宽领域唯一性要求。

### 支持的字段类型与字面量

Schema 字段支持字符串、布尔值、整数、浮点数、这些标量的具名类型、
`annotation.TypeRef`，以及由所支持标量或类型引用组成的一维切片。
映射、任意结构体、接口、指针和嵌套切片不是 Schema 属性类型。

语法允许时字符串可加引号或不加引号；包含标点或为空的字符串应加引号。
引号外的各类括号必须正确嵌套。布尔值为 `true` 或 `false`。
数值保留源码拼写和精度，源码编译器按字段的 Go 类型
检查可表示范围。列表使用 `{item,item}`，`{}` 是显式空列表。
`default` 与其描述字段使用相同的静态字面量语法。
默认值不调用函数或展开 Environment 占位符。通用字符串解析保留占位符文本，
具体领域处理器可以为特定属性定义解释规则。

## 属性填写状态与默认值

| 声明策略 | 使用注解时省略该属性 | Present | Origin |
| --- | --- | --- | --- |
| 无 `optional` 或 `default` | 报错：缺少必填属性 | — | — |
| `optional=true` 且无默认值 | 无有效值 | `false` | `AbsentOrigin` |
| 显式 `default` | 使用经校验的 Schema 字面量 | `false` | `DefaultOrigin` |
| 显式输入，包括零值或空值 | 保留输入值 | `true` | `SuppliedOrigin` |

单独声明默认值即可允许省略，无需同时声明 `optional=true`。
默认值只补充省略项，不会把显式 `false`、`0`、`""` 或 `{}` 当作缺失。
必填属性必须显式填写，但内容可以为空。例如，`ConfigurationProperties` 要求 `prefix`，
但允许 `prefix=""` 表示根绑定。领域规则可以另外拒绝空 Bean 名或限定符。

`Usage` 保存注解的 `Definition`、目标位置 `Target`、使用位置 `Position` 和有序 `Attributes`。
每个 `AttributeValue` 保留 `Present`、`Origin`、类型化 `Value` 和源码 `Position`。
缺失的可选属性为 `InvalidKind`；显式属性的位置指向注解注释，默认值的位置指向声明它的 Schema 字段。

`Value` 提供 `Kind`、`Scalar`、`Reference` 和 `Items`；构造函数为 `String`、`Bool`、
`Integer`、`Float`、`Reference` 和 `List`。数值构造函数遇到非法字面量返回错误。
构造和读取列表时都会复制切片存储。定义与注解用法中的切片由调用方持有，使用方不得修改共享元数据。
`Definition.Validate` 检查可移植不变量；Go 可赋值性和领域解释仍需源码编译器及使用方处理。

## 类型引用

属性表达 Go 类型而非普通文本时，Schema 使用 `annotation.TypeRef`：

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

`TypeRef.Expression` 表达指针、复合类型和泛型实例化，例如 `*api.Service`、
`map[string]*api.Service` 或 `api.Repository[string]`。显式表达式保留源码拼写。
默认类型引用在 Schema 声明作用域中解析，并使用规范包路径表示，包括复合类型内部的引用，
例如 `[]*example.com/project/api.Service`。该可移植拼写由 `ResolveType` 识别，
不能直接粘贴到生成的 Go 代码中。默认类型引用中的常量表达式（例如数组长度）随 Go 类型解析化简，
因此使用注解的文件不能通过别名或常量重新定义默认值。

可选 `PackagePath` 和 `Name` 标识解析后的具名类型，不替代复合表达式。
`TypeRef.Validate` 检查可移植表示，不检查可访问性或 Go 可赋值性。

`SourceFile.Parse` 在无需完整构建应用的情况下检查 Go 类型语义有效性，
包括其他领域 Schema 上的引用。使用方需要类型执行领域检查时，从自己检查过的 Go 包构造
`TypeContext{Package, Position, Expression}`，调用 `SourceFile.ResolveType`。
该独立解析复用调用方的类型身份，在独立作用域中加入文件内的普通导入及注解别名，
也支持规范化的默认表达式。随后由使用方通过 `go/types` 检查可赋值性或接口实现关系。
字符串属性不参与类型解析。

## 标准定义与领域边界

以下 IoC 定义位于 `pkg/annotation/ioc`。
领域契约要求时，`function` 指包级构造函数，`struct` 指具名非泛型组件。
补充注解要求 Bean 注册，`Listen` 方法上的 `Order` 除外。
IoC 使用方依据 [IoC](ioc-contracts.zh.md)、[事件](events-ordering.zh.md)和
[Environment](environment.zh.md) 契约，执行签名、构造、选择、所有权、条件、生命周期及订阅行为。

| 定义 | 目标 | 可重复 | 属性与含义 |
| --- | --- | --- | --- |
| `Bean` | function | 否 | 可选 `name`、`aliases`；通过构造函数注册 |
| `Component` | struct | 否 | 可选 `name`、`aliases`；分配并注入字段 |
| `Inject` | field | 否 | 可选 `name`、`qualifiers`；省略时按字段类型选择 |
| `Param` | function | 是 | 必填 `parameter`，可选 `name`、`qualifiers`；每个现有具名构造参数最多一个选择器 |
| `Scope` | function、struct | 否 | 必填 `value`；省略注解时为 singleton；作用域 ID 可扩展 |
| `Qualifier` | function、struct | 是 | 必填 `value`；不重复的非空候选限定符 |
| `Expose` | function、struct | 是 | 必填 `value: TypeRef`；添加可赋值的契约 |
| `Primary` | function、struct | 否 | 标志；消除单值／可选依赖选择歧义 |
| `Lazy` | function、struct | 否 | 标志；在生命周期限制内延迟单例构造 |
| `DependsOn` | function、struct | 是 | 必填 `value`；按名称或别名指定构造和 Init 前置依赖 |
| `Order` | function、struct、method | 否 | 必填整数 `value`；控制集合／事件顺序；方法省略时继承所属 Bean 的事件顺序 |
| `Profile` | function、struct | 否 | 必填 `value` 列表；经校验的 Profile 谓词按 OR 组合 |
| `ConditionalOnBean` | function、struct | 是 | 可选 `type: TypeRef`、`name`；每个显式谓词都必须存在；都省略时推断结果类型 |
| `ConditionalOnMissingBean` | function、struct | 是 | 相同选择器；每个谓词都必须不存在 |
| `ConditionalOnProperty` | function、struct | 是 | 必填 `name` 列表；可选 `prefix`、`havingValue`；`matchIfMissing` 默认 false；名称按 AND 组合 |
| `Listener` | function、struct | 否 | 标志；订阅实现事件签名的已注册 Bean |
| `Listen` | method | 否 | 标志；订阅受管理具体对象上的接收者方法 |

重复条件按 AND 组合。省略 `havingValue` 时，由使用方判断属性是否存在且非 false；
显式空值要求精确匹配空标量。`DependsOn` 不规定 Start 或就绪顺序。
这些 Schema 声明不实现容器或事件分发器。

`pkg/annotation/props.ConfigurationProperties` 面向结构体，不可重复，仅有一个必填字符串
`prefix`，表达生成绑定的意图；加载配置、选择编解码器／提供者和注册 Bean 仍由使用方负责。

### HTTP 声明

`pkg/annotation/http` 定义以下 HTTP Schema，均不可重复应用。标准源码编译器在
`http` 命名空间中注册完整名称和显式简写。

| 内置名称 | Schema 类型 | 目标 | 属性 |
| --- | --- | --- | --- |
| `Controller` | `Controller` | struct | 可选 `name`、`aliases` |
| `Request` | `RequestMapping` | struct、function、method | 必填 `path`；Schema 层的 `method` 可选 |
| `Get` | `GetMapping` | function、method | 必填 `value`，表示端点路径 |
| `Post` | `PostMapping` | function、method | 必填 `value`，表示端点路径 |
| `Put` | `PutMapping` | function、method | 必填 `value`，表示端点路径 |
| `Patch` | `PatchMapping` | function、method | 必填 `value`，表示端点路径 |
| `Delete` | `DeleteMapping` | function、method | 必填 `value`，表示端点路径 |
| `Head` | `HeadMapping` | function、method | 必填 `value`，表示端点路径 |
| `Options` | `OptionsMapping` | function、method | 必填 `value`，表示端点路径 |

`+at:http:Request:path="/api/v1/orders"` 与
`+at:http:RequestMapping:path="/api/v1/orders"` 等价。
`+at:http:Get="/:id"` 与 `+at:http:GetMapping="/:id"` 同样指向一个 `GetMapping` 定义；
同一声明同时使用两种写法属于重复注解。简写由目录显式声明，编译器不根据名称后缀推导。
通过文件内包别名或全限定路径引用时使用声明的类型名，例如 `routes.GetMapping` 或
`github.com/longxi-go/gosr/pkg/annotation/http.GetMapping`。

Controller 上的映射提供路径前缀，省略 `method`。端点使用 `Request`/`RequestMapping`
时必须指定方法；`Get` 等专用映射固定对应方法。使用方编译器校验这些位置规则、拼接路径
并处理 Controller 的受管组件语义；后端校验原生 Handler 签名与路由语法。
Gosr 提供声明，不实现路由器、容器运行时或 AOP 处理器。

## 生成器接入与依赖保留

每次生成创建一个源码编译器实例，不得并发使用。
通过 `NewSourceCompiler(ctx, SourceOptions{...})` 创建实例，调用 `File(fset, astFile)`
得到 `SourceFile`，再为相关声明调用
`Parse(docGroup, target)`。`TypeComments` 优先采用类型自身的文档注释，否则采用外层声明
的文档注释。声明遍历、游离注释检查和领域位置限制由生成器负责。

对每个生成包调用 `compiler.Scope()`，共享已检查的包与 Schema 分析，分别记录依赖导入和源码指纹。
`SourceOptions.Packages` 可复用同一源码选择下包图中的语法树、类型、类型信息和类型大小；
信息不完整的节点仅提供导入包名。缓存中的包不会自动成为注解依赖，各作用域只记录自身使用注解时读取的输入。

```mermaid
flowchart LR
    R[选中的入口包] --> T[入口语法与类型]
    E[依赖导出数据] --> T
    U[显式注解引用] --> S[Schema 源码]
    S --> D[所读取的声明]
    T --> C[单次调用缓存]
    D --> C
    C --> P[逐包输入记录]
```

Schema 包及所读取的类型、别名和常量声明按需加载；普通导入不要求完整源码图。
构造编译器时复制配置切片和 overlay 字节，各作用域仅在同一源码选择下复用。

源码选择遵循调用的 `Dir`、`Env`、`BuildFlags` 和 `Overlay`，包括模块、工作区和显式 vendor 选择。
引用的 Schema 包独立于完整应用构建加载，因此首次发现时可以尚无生成方法。
直接引用的 Schema 包中，函数体和包级 `var` 声明的类型错误交由使用方最终的 Go 检查器处理；
导入、类型声明（包括别名和约束）及常量仍须通过检查，语法错误会导致失败。
使用方在接受生成输出前必须验证完整应用 overlay，包括函数体和变量声明。
加载源码不执行包初始化。只读模块加载不等于文件系统或网络隔离，
普通 Go 加载可能填充下载缓存和构建缓存。

`Dependencies()` 按确定的路径顺序返回已读取源码的独立副本。
`SourceSnapshots()` 按规范包路径和文件名组织文件摘要；`VerifySources()` 根据当前源码选择校验快照。
输入包括仅在注释中引用的 Schema，以及解析 Schema 和类型引用时实际读取的生成文件声明。
无关生成产物不参与指纹计算，避免产物依赖自身内容。

`DependencySourceFor(DependencyOptions{PackageName, PackagePath})` 生成共享的
`zz_annotations.import.gen.go`，文件名由 `DependencyFileName` 定义。
该文件使用 `//go:build annotation_dependencies`，包含空白导入和源码摘要，并排除自导入。
`DependencyImports(packagePath)` 返回排序后的导入集合；无需排除所属包时可使用
`DependencySource(packageName)`。

每个包只保留一份共享导入文件。各领域生成器必须先解析该包的完整注解集合；
相同的源码选择应生成相同内容。`DependencyGenerator` 定义该文件首行的生成所有权标记。
其他 Go 产物通过 `pkg/codegen/generated` 在首行使用简短工程名：`ioc`、`nemo` 或 `gosr`。
使用方负责输出验证与写入；领域生成器的过期文件清理不得删除未选中包的共享文件。
源码编译本身不写文件，也不修改 `go.mod`。将生成输入保存在所属模块内后，
`go mod tidy` 的全标签分析会保留仅在注释中使用的 Schema 依赖。
普通构建排除此文件，生成器不为执行应用启用该标签。该标签用于依赖保留；
如果 Schema 包导入应用包，显式带标签构建可能产生导入环。
不得将生成输入写入依赖目录、模块缓存或 vendor 目录。

## 运行时注解值 {#runtime-annotation-values}

```mermaid
flowchart TB
    D["Schema 所属包源码"] --> A["atctl generate"]
    A --> I["Identity 方法"]
    U["已校验的 Usage"] --> M["SourceCompiler.Materialize"]
    I --> M
    M --> R["类型化 reader 与 Usage reader"]
    R --> C["NewRecord → NewMetadata"]
    C --> Q["Find / FindAll"]
```

仅进行源码 Schema 分析时不要求运行时接口。参与运行时查询的 Schema 须实现
`annotation.Annotation`：

```go
type Annotation interface {
    Identity() Identity
}
```

身份由声明包的 import path 和类型名组成，不包含别名、内置简写或模块版本。
生成方法采用值接收者，`Audited` 与 `*Audited` 均满足接口。查询不会执行
`Identity`、包初始化函数或构造函数。

在 Schema 所属模块生成方法：

```sh
go install github.com/longxi-go/gosr/tools/cmd/atctl@latest
atctl generate --roots ./schema/...
atctl check --roots ./schema/...
```

可复现构建须固定 CLI 版本。`--dir` 指定工作目录，`--roots` 接收逗号分隔的 Go 包模式，
默认为 `.`；`--tags` 指定构建标签。Go API 的 `generate.Options` 还可传入环境与源码 overlay。
运行前须解析模块依赖；工具采用只读模块加载，不修改 `go.mod` 或 `go.sum`。

无构建约束的定义汇总到 `zz_annotations.gen.go`，首行标记为
`Code generated by atctl. DO NOT EDIT.`。带约束的定义按有效构建条件分别生成文件，
文件名确定，保留平台文件名后缀及 cgo 隐含的条件，并排除已有手写方法的构建选择。
分发多种构建变体前，应分别为各选择运行生成。
合法的手写值接收者方法予以保留；仅指针接收者、签名不符或存在 `Identity` 字段时诊断失败。
依赖和 vendor 源码不作为生成目标；应用需要的本地 Schema 所属包须包含在 `--roots` 中。

`atctl` 先验证完整 overlay，再写入文件。因此，即使应用已经使用受 Annotation 约束的查询，
首次生成也不要求方法预先存在。无关源码错误仍会导致失败。删除定义会清理当前选择中的自有生成方法，
不处理未选中的变体。`check` 执行相同的验证及文件、父路径检查，但不写文件。工具不会覆盖不属于 atctl 的文件。
输出复用共享写入机制，在平台支持时逐文件原子替换，不提供整组文件的事务。

### 类型化生成与查询

生成器将已校验用法、输出包路径、reader 名称前缀及该文件的 `imports.Set` 传给
`SourceCompiler.Materialize`。返回的 `Declarations` 包含具体结构体 reader 和 Usage reader，
`Records` 包含按用法顺序排列的 `NewRecord` 表达式。调用方组装文件、应用源码许可头、格式化，
并在写入前验证完整 Go overlay。外部属性名通过 Schema 映射到实际 Go 字段名；支持的切片在每次读取时
分配独立存储。具名标量和数值表示范围保留源码检查的语义；生成语法必须引用不可访问类型名时返回错误。

`NewMetadata(records...)` 由这些记录准备不可变的用法序列。运行时按具体类型查询：

```go
found := annotation.Find[audit.Audited](metadata)
if found.IsSome() {
    audited := found.Unwrap()
    _ = audited.Enabled
}
all := annotation.FindAll[*audit.Audited](metadata)
```

值和指针查询对应同一条用法；指针结果非 nil，且为独立副本。没有匹配时返回 `None`，
仅含零值的注解仍返回 `Some`。`FindAll` 保留用法顺序。多条记录的单值 `Find` 以
`*annotation.Error` 和 `AmbiguousQuery` 产生 panic，不任意选择其中一条。
可赋值给其他接口并不产生新的查询身份。

`MetadataContext.Has` 只比较规范身份，不构造注解值；`Usages` 返回独立的元数据切片，
保留 `Present`、`Origin`、Target 和源码位置。生成 reader 满足隔离契约时，查询可并发执行。
`NewRecord` 的输入必须是经过编译器校验的具体结构体 reader：该工厂无法验证任意闭包的行为，
无法在不执行方法的前提下校验其返回身份，也不会复制任意应用对象。Schema、reader 类型与 Usage 身份
必须在输出前一致。

`pkg/option` 提供 `Some`、`None`、`IsSome` 和 `Unwrap`。零值表示缺失；false、零、空字符串
和 typed nil 均可作为存在的值。对缺失值调用 `Unwrap` 会以 `option.AbsentError`
（`option:absent`）产生 panic。Option 遵循 Go 引用语义，与 IoC 的可选依赖包装类型相互独立。

`zz_annotations.gen.go` 提供运行时身份方法，`zz_annotations.import.gen.go` 则在专用标签下
保留生成期依赖。两者的所有权和构建用途不同，不能合并；它们均不创建全局注解注册表或启用领域行为。
