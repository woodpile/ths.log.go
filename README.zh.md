# ths-log-go

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.23-blue?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/woodpile/ths.log.go.svg)](https://pkg.go.dev/github.com/woodpile/ths.log.go)

一个高性能, 零分配的 Go 结构化日志库, 提供 fluent builder 风格的链式 API.

ths-log-go 属于 **WGS** (Woodpile Game Studio) 旗下的 **THS** 项目集. 专为低延迟 Go 服务设计, 在单个轻量 package 中集成了独立 Logger 句柄, 可组合的输出 Target, 以及运行时模块级 Switch 控制.

## 特性

- **句柄式 Logger 实例** -- 可创建多个 Logger 对象, 各自拥有独立的 level, target, formatter, prefix, switch 配置
- **Fluent builder 链式 API** -- 通过 `Pre()`, 类型安全 KV 字段 (`S`/`I`/`U`/`D`), `Msg()`, `Err()` 链式组装日志条目, 以 `Z()` 完成并分发
- **零分配** -- Context 对象池 + 预分配 buffer, 热路径 0 allocs/op, 即使在长日志场景下也无分配
- **多种 Formatter** -- 内置分隔符格式 (默认) 和 JSON 格式, 可实现 `IFormatter` 接口扩展自定义格式
- **多种 Target** -- stdout 和 file 输出目标, 各自独立按级别过滤; file target 支持按大小和按时间 rotate
- **模块级 Switch** -- bitset 模型的全局开关, 支持最多 256 个用户自定义模块, 每个模块 64 位掩码, 实现运行时动态日志控制
- **自动 CodeLine** -- 可选注入每条日志的调用源文件名和行号
- **Global 便捷函数** -- `logger.INF()`, `logger.ERR()` 等包级快捷函数, 基于共享的 DefaultLogger

## 快速开始

```go
package main

import (
    logger "github.com/woodpile/ths.log.go"
)

func main() {
    // 创建 Logger, 自定义时间格式
    l, err := logger.NewLogger(&logger.LoggerConfig{
        TimeFormat: "%Y-%m-%d %H:%M:%S.%f",
    })
    if err != nil {
        panic(err)
    }

    // 最简单的日志
    l.INF().Msg("hello").Z()

    // 带类型化键值字段的日志
    l.INF().
        S("user", "alice").
        I("age", 30).
        D("score", 99.5).
        Msg("player joined").
        Z()

    // 带错误的日志
    l.ERR().Msg("something went wrong").Err(someErr).Z()

    // (可选) 添加带 rotate 的文件输出目标
    fileTarget, _ := logger.NewTargetFile(&logger.TargetFileConfig{
        Filename:            "app",
        RotatePerSizeKB:     10240,   // 10 MB 时 rotate
        RotatePerTimeMinute: 1440,    // 每天 rotate
    })
    l.AddTarget(fileTarget)
}
```

输出 (默认 separator 格式):

```
2026-06-22 14:05:01.123|INF|hello
2026-06-22 14:05:01.124|INF|user=alice|age=30|score=99.5|player joined
2026-06-22 14:05:01.125|ERR|something went wrong|error: <error text>
```

## 安装

```bash
go get github.com/woodpile/ths.log.go@latest
```

需要 **Go 1.23+**.

## 使用指南

### Logger

Logger 是独立的日志句柄. 可按需创建多个, 各自维护独立的配置:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{})
```

最简单的使用方式是通过包级默认 Logger:

```go
logger.INF().Msg("hello").Z()
```

### Level

定义了八级: `LevelNone`, `LevelTrace`, `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`, `LevelIgnore`.

设置 Logger 的最低级别 -- 低于该级别的消息会被静默丢弃:

```go
l.Level = logger.LevelInfo
l.DBG().Msg("won't appear").Z()   // 被丢弃
l.INF().Msg("will appear").Z()    // 输出
```

每个级别对应一个便捷方法:

```go
l.TRC().Msg("trace").Z()
l.DBG().Msg("debug").Z()
l.INF().Msg("info").Z()
l.WRN().Msg("warn").Z()
l.ERR().Msg("error").Z()
l.FAT().Msg("fatal").Z()
```

### 结构化字段

使用类型化方法添加键值对, 零分配. 简短的方法名保持日志代码可读性:

| 方法 | Go 类型    |
|------|------------|
| `S(k, v)` | `string`   |
| `I(k, v)` | `int64`    |
| `U(k, v)` | `uint64`   |
| `D(k, v)` | `float64`  |

```go
l.INF().
    S("user", "alice").
    I("count", 42).
    U("id", 1001).
    D("score", 87.3).
    Msg("processed").
    Z()
```

### Prefix

将标签附加到 Logger 本身 (所有消息共享) 或单条 Context:

```go
// Logger 级 prefix -- 出现在每条消息中
l.AppendPrefix("mymodule")

// Context 级 prefix -- 单条消息
l.INF().Pre("request").Msg("incoming").Z()

// 独占 prefix -- 按 key 替换, 避免重复
l.AppendPrefixExclusive("new_value", "my_key")
```

### Message 与 Error

每条日志最多包含一个 message 和一个 error:

```go
l.INF().Msg("operation complete").Z()
l.ERR().Msg("operation failed").Err(err).Z()
```

### Formatter

#### Separator (默认)

人类可读的分隔符格式. 可自定义分隔符:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    Formatter: &logger.FormatterSeparator{
        Separator:   " | ",
        KVSeparator: ": ",
    },
})
```

输出:

```
2026-06-22 14:05:01.123 | INF | user: alice | count: 42 | processed
```

#### JSON

结构化 JSON 输出:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    Formatter: &logger.FormatterJson{
        PrefixLikeMap: true,  // 可选: prefix 渲染为 map 而非 array
    },
})
```

输出:

```json
{"time":"2026-06-22 14:05:01.123","level":"INF","prefix":{"0":"mymodule"},"field":{"user":"alice","count":42}}
```

### Target

Target 是输出目标. 每个 Target 可独立按 Level 过滤:

```go
// Stdout (默认启用, 可通过 IgnoreStdout 禁用)
l, _ := logger.NewLogger(&logger.LoggerConfig{
    IgnoreStdout: true,
})

// 带 rotate 的文件
fileTarget, _ := logger.NewTargetFile(&logger.TargetFileConfig{
    Filename:            "app",
    Ext:                 ".log",
    RotatePerSizeKB:     10240,
    RotatePerTimeMinute: 1440,
})
l.AddTarget(fileTarget)
```

向同一 Logger 添加多个 Target 可将日志分发到不同目标.

### Module Switch

运行时控制日志开关, 无需重启进程. 定义模块号 (最多 256 个), 每个有 64 位子掩码:

```go
const MyModule int32 = 3
const SubFeatureA uint64 = 1 << 0
const SubFeatureB uint64 = 1 << 1

// 全局启用
logger.GlobalSwitch.Set(MyModule, SubFeatureA | SubFeatureB)

// 将 Logger 绑定到特定模块掩码
l, _ := logger.NewLogger(&logger.LoggerConfig{
    SwitchChecker: logger.NewSwitchChecker(MyModule, SubFeatureA),
})

// 后续运行时...
logger.GlobalSwitch.Unset(MyModule, SubFeatureA)  // 此 Logger 静默
logger.GlobalSwitch.Set(MyModule, SubFeatureB)    // 仍然静默 (掩码不重叠)
logger.GlobalSwitch.Set(MyModule, SubFeatureA)    // 恢复输出
```

### CodeLine

将调用者的源码位置注入每条日志:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    CodeLine:     true,
    CodeLineLong: false,  // false = 仅文件名; true = 完整路径
})
```

输出 (separator):

```
2026-06-22 14:05:01.123|INF|main.go:42|hello
```

### Global 函数

包级默认 Logger 和便捷函数:

```go
logger.INF().Msg("quick log").Z()
logger.ERR().Msg("problem").Err(err).Z()

// 替换默认 Logger
customLogger, _ := logger.NewLogger(&logger.LoggerConfig{})
logger.ResetDefaultLogger(customLogger)
```

### Clone

创建 Logger 副本, 配置相同但运行时状态独立:

```go
l2 := l.Clone()
l2.Level = logger.LevelWarn   // 不影响 l
```

## Benchmark

在 Intel i7-13700H (Linux, amd64) 上使用 separator formatter 测得:

| 场景                       | ops/sec       | time/op   | allocs/op |
|----------------------------|---------------|-----------|-----------|
| Short log (1 字段)         | 11,206,432    | 110.4 ns  | 0         |
| Medium log (6 字段)        | 5,323,515     | 222.6 ns  | 0         |
| Long log (16 字段)         | 2,010,760     | 606.5 ns  | 0         |
| 按 Level 忽略 (short)      | 357,584,919   | 3.33 ns   | 0         |
| 按 Level 忽略 (long)       | 48,129,516    | 26.53 ns  | 0         |

> 完整 benchmark 数据 (含 JSON formatter) 见 [outer/benchmark/record.md](outer/benchmark/record.md).

## 许可证

[MIT](LICENSE) -- 详见 [LICENSE](LICENSE) 文件.
