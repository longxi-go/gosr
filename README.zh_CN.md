# gosr

[English](README.md) | [简体中文](README.zh_CN.md) | [在线手册](https://longxi-go.github.io/gosr/zh/)

gosr 为 Go 库和框架规定接口、数据契约及可观察行为，作用类似于 PHP PSR。
独立实现遵循共享契约，自行选择构造、存储、调度和集成机制。

根模块要求 **Go 1.27.0 或更高版本**，仅依赖标准库。

```mermaid
flowchart TB
    A["应用组件"] --> C["gosr 契约"]
    I["容器实现"] --> C
    E["事件发布器"] --> C
    P["配置提供者"] --> C
    G["代码生成器"] --> H["可选 pipeline / codegen 辅助功能"]
    G --> T["gosr/tools 适配器<br/>独立模块和版本"]
```

## 契约

| 领域 | 公开包 | 规范 |
| --- | --- | --- |
| 注释注解 | `pkg/annotation`、`pkg/annotation/{meta,ioc,props,http,aop}` | [Schema、注解用法、属性填写状态与源码编译](docs/design/docs/contracts/annotations.zh.md) |
| IoC | `pkg/ioc` | [定义、查询、注册、作用域和错误](docs/design/docs/contracts/ioc-contracts.zh.md) |
| 生命周期 | `pkg/lifecycle` | [独立的 Init、Start、Stop 和 Destroy 能力](docs/design/docs/contracts/ioc-contracts.zh.md) |
| 排序 | `pkg/ordered` | [优先级分组和排序规则](docs/design/docs/contracts/events-ordering.zh.md) |
| 事件 | `pkg/event` | [类型化事件、同步发布和监听器](docs/design/docs/contracts/events-ordering.zh.md) |
| 环境 | `pkg/environment` | [值、属性解析、Profile、快照和类型化绑定](docs/design/docs/contracts/environment.zh.md) |
| AOP 与 HTTP 调用 | `pkg/aop`、`pkg/web`、`pkg/web/webtest` | [FunctionInterceptor、FunctionInvocation、类型化值、观测、链装配与 Exchange](docs/design/docs/contracts/aop.zh.md) |

可选的[流水线](docs/design/docs/contracts/pipeline.zh.md)和
[代码生成辅助功能](docs/design/docs/contracts/codegen.zh.md)为工具提供可执行支持。
独立版本的 [tools 模块](tools/README.zh_CN.md)提供包加载与源码 Schema 编译。
采用运行时契约无需使用这些辅助功能。

## 使用契约

实现使用方需要的能力。例如，扩展对象可以提供自己的排序值：

```go
package application

import "github.com/longxi-go/gosr/pkg/ordered"

type Audit struct{}

func (Audit) Order() int {
    return 100
}

var _ ordered.Ordered = Audit{}
```

使用方按[排序契约](docs/design/docs/contracts/events-ordering.zh.md)采样并排序扩展对象。
使用此接口不需要容器。

[快速开始](docs/design/docs/quick-start.zh.md)演示如何通过公开接口声明排序能力和发布类型化事件。
[架构与兼容性](docs/design/docs/architecture.zh.md)说明实现方职责、辅助功能保证及生成 ABI 边界。

## 源码定义的注解

可移植注解 Schema 是带有显式元注解的 Go 结构体。源码编译器将
`+at:ioc:Component` 和 `+at:props:ConfigurationProperties:prefix="service"`
等注释解析为注解用法，以包路径和类型名标识定义，并保留类型化属性值。
显式输入、默认值和缺失状态独立于 Go 零值保存。
框架内置注解支持命名空间／名称简写、文件内别名和全限定引用，三者采用相同的定义身份。
所有注解用法必须采用 `+at:命名空间:注解引用`，显式引用也必须保留命名空间。
开发者自定义注解统一使用 `custom`。`+at:custom:Audited="payment"` 引用当前 Go 包中的定义，
跨包引用通过文件内导入别名或完整包路径定位。每个 Schema 均支持 `value` 属性；
未显式声明时，它是可选的字符串元数据，不对应 Go 结构体字段。
`注解引用="payment"` 是 `注解引用:value="payment"` 的简写。
`pkg/annotation/http` 声明 `http` 命名空间下的 Controller 与请求映射注解；
`+at:http:Request`、`+at:http:Get` 分别简写 `RequestMapping`、`GetMapping`，也支持完整名称。
HTTP 处理和后端集成由使用方实现。
Schema 定义、目标规则、类型引用和生成器接入见[注释注解指南](docs/design/docs/contracts/annotations.zh.md)。


运行时查询使用 `annotation.Annotation`、`MetadataContext`、`Find[T]` 与 `FindAll[T]`。
`atctl` 在 Schema 所属包生成身份方法，共享工具生成具体类型 reader，无需反射。
`pkg/option` 区分注解缺失与存在的零值，详见[运行时注解值](docs/design/docs/contracts/annotations.zh.md#runtime-annotation-values)。

## 文档与贡献

- [English manual](https://longxi-go.github.io/gosr/) · [简体中文手册](https://longxi-go.github.io/gosr/zh/)
- [契约路线图](docs/roadmap.zh.md)
- [参与开发](docs/design/docs/development.zh.md)
- [文档维护](docs/design/README.zh.md)
- [维护者发布指南](docs/maintainers/releases.zh_CN.md)
- [版本历史](https://github.com/longxi-go/gosr/releases)
