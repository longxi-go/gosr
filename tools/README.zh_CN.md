# 生成工具

[English](README.md) | [简体中文](README.zh_CN.md)

`github.com/longxi-go/gosr/tools` 为 Go 生成器提供可选的包加载与注释注解编译。
独立的模块路径和版本将编译器依赖与根模块中仅依赖标准库的契约及辅助功能分开。
生成器同时使用两个模块时须分别声明依赖；在工作区选择根模块不会自动选择该嵌套模块。

| 包 | 提供的能力 | 调用方控制 |
| --- | --- | --- |
| `pkg/packageload` | 基于 go/packages 加载包，复制配置与 overlay，提供顺序确定的诊断 | 入口、加载模式、标志、环境、模块策略和隔离 |
| `pkg/annotation` | 从 Go 结构体读取 Schema；解析属性类型、填写状态、默认值及源码位置，以包路径和类型名标识注解 | 源码选择、附加内置目录、AST 遍历、目标位置、领域检查及输出所有权 |

`packageload.Load` 接收显式入口，nil 配置采用 go/packages 默认值。
`MetadataMode` 只发现包身份和文件，不执行类型检查。`RootSyntaxMode` 检查显式入口包的
语法和类型，通过 Go 导出数据解析普通导入；缺少可用导出数据时仍可能加载依赖源码。
发现阶段可以接受不完整类型；需要确认包是否存在错误时须调用 `Errors`。
传入 context 或 overlay 不会隔离文件系统访问或模块下载。在 Unix 上，若入口类型加载的 overlay
使用规范化的绝对路径，且仅替换可读、链接数为一的普通文件，原生 Go 驱动通过临时
`-overlay` 清单构建，入口解析器读取相同替换内容。文件别名、新增或不可读文件、其他平台、
外部包驱动、`file=` 查询或已有 overlay 标志仍采用 go/packages 原有路径。
临时 overlay 文件在加载返回时清理。

## 注释注解编译器

每次生成通过 `annotation.NewSourceCompiler(ctx, options)` 创建一个编译器实例，不得并发使用。
对每个生成包调用 `compiler.Scope()`，在共享包与 Schema 分析缓存的同时，分别记录依赖导入和源码指纹。
`SourceOptions.Packages` 可复用同一构建选择下已检查的包图，包含语法树、类型、类型信息和类型大小；
信息不完整的节点仅提供导入包名。缓存中的包及普通 Go 导入不会自动成为注解依赖。

`SourceOptions` 接收 `Dir`、`Env`、`BuildFlags`、`Overlay`、附加的 `Builtins` 及显式拒绝的前缀。
标准目录注册 Gosr 的 `annotation`、`ioc`、`props`、`http` 定义。`Request`、`Get`
等显式简写分别指向 `RequestMapping`、`GetMapping`，共用属性、目标和重复校验。
框架通过 `Builtins` 添加
命名空间／名称绑定。同一命名空间允许包含多个包的定义，冲突绑定会被拒绝。
文件内的 `+annotation:import:alias=audit,path="example.com/project/audit"` 增加显式 Schema
包引用，`+at:audit.Audited` 使用该包的 `Audited` 注解。
内置简写、显式别名和全限定引用按同一包路径／类型身份进行重复检查。
显式引用无须注册为内置定义；未知简写不会触发包搜索。

对每个源文件调用 `File(fset, astFile)`，再为其声明调用 `Parse(docGroup, target)`。
目标按语义区分结构体、接口、函数、方法或字段。
`TypeComments` 优先选择类型自身的文档注释，否则选择外层声明注释。
遍历、游离注释检查及领域位置限制由使用方负责。

编译器校验 Schema、属性、目标位置、重复注解、静态默认值及数值表示范围；
重复检查以包路径和类型名为依据。显式 false、零值和空值不会被视为省略项或默认值。
其他领域的已知 Schema 同样接受这些校验。
`Parse` 检查类型引用的 Go 语义有效性，包括其他领域 Schema 上的类型引用。
`ResolveType` 独立解析引用，复用使用方检查过的 Go 包类型身份，供可赋值性和接口检查使用。
显式表达式保留源码拼写；默认值在 Schema 声明作用域中解析，使用规范包路径表示，
包括复合类型内部的引用。字符串属性不参与类型解析。

定义源码按调用的模块、工作区、vendor 和 overlay 配置选择，不执行包初始化。
编译器检查引用的 Schema 包，按需加载所读取的类型、别名和常量声明，不请求完整依赖语法图。
构造编译器时复制配置切片和 overlay 字节；源码选择变化后须创建新实例。
为支持首次生成，直接引用的 Schema 包中函数体和包级 `var` 声明的类型错误交由使用方
最终的 Go 检查器处理。导入、类型声明（包括别名和约束）及常量仍须通过检查，语法错误会导致失败。
使用方在接受生成输出前必须验证完整应用 overlay，包括函数体和变量声明。
源码加载不提供文件系统或网络沙箱，普通 Go 加载可能填充下载缓存和构建缓存。

## 源码依赖与变更校验

`Dependencies()` 按确定的路径顺序返回已读取源码的独立副本。
`SourceSnapshots()` 记录可移植的文件摘要；`VerifySources()` 根据当前源码选择进行校验，
校验输入包括解析 Schema 和类型引用时实际读取的生成文件声明。

`DependencySourceFor(DependencyOptions{PackageName, PackagePath})` 生成
`zz_annotations.import.gen.go`，文件名由 `DependencyFileName` 定义。
该文件排除自导入，使用 `annotation_dependencies` 构建标签；
`DependencyGenerator` 定义首行的生成标记。各生成器解析选中包的完整注解集合，
不同领域共享一份导入文件。`DependencySource(packageName)` 不排除所属包。

这些方法返回字节，不写文件或修改 `go.mod`。生成器按自己的输出策略将输入保存在所属模块，
使 `go mod tidy` 保留仅在注释中使用的依赖。普通构建排除此标签文件。
该标签用于依赖保留；如果 Schema 包导入应用包，显式带标签构建可能产生导入环。
不得将生成输入写入模块缓存、vendor 树或依赖工程。

Schema、语法、属性填写状态和所有权见[注释注解指南](../docs/design/docs/contracts/annotations.zh.md)。
输出与验证边界见[代码生成机制](../docs/design/docs/contracts/codegen.zh.md)，
源码检查见[参与开发](../docs/design/docs/development.zh.md)，
模块发布流程见[维护指南](../docs/maintainers/releases.zh_CN.md)。各包包含可执行样例。
