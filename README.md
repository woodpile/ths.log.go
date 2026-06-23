# ths-log-go

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.23-blue?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/woodpile/ths.log.go.svg)](https://pkg.go.dev/github.com/woodpile/ths.log.go)

A high-performance, zero-allocation structured logging library for Go with a fluent builder API.

ths-log-go is part of the **THS** project suite under **WGS** (Woodpile Game Studio). Designed for low-latency Go services, it combines independent logger handles, composable output targets, and runtime module-level switches in a single lightweight package.

## Features

- **Handle-based Logger instances** — multiple Logger objects, each with independent level, target, formatter, prefix, and switch configuration
- **Fluent builder API** — chain `Pre()`, type-safe KV fields (`S`/`I`/`U`/`D`), `Msg()`, and `Err()` to compose a log entry; call `Z()` to finalize and dispatch
- **Zero allocation** — object pool for Context buffers and pre-allocated byte slices; the hot path produces 0 allocs/op even on long log lines
- **Multiple formatters** — built-in separator-delimited (default) and JSON formatters; implement `IFormatter` to add your own
- **Multiple targets** — stdout and file targets with independent level filters; file target supports size- and time-based rotation
- **Module-level switch** — bitset-based global switch supporting up to 256 user-defined modules, each with a 64-bit mask, for runtime dynamic log control
- **Automatic CodeLine** — optionally inject the caller's source file and line number into each log entry
- **Global convenience functions** — `logger.INF()`, `logger.ERR()`, and friends on a shared default Logger for quick ad-hoc logging

## Quick Start

```go
package main

import (
    logger "github.com/woodpile/ths.log.go"
)

func main() {
    // Create a Logger with custom time format
    l, err := logger.NewLogger(&logger.LoggerConfig{
        TimeFormat: "%Y-%m-%d %H:%M:%S.%f",
    })
    if err != nil {
        panic(err)
    }

    // Simplest possible log
    l.INF().Msg("hello").Z()

    // Log with typed key-value fields
    l.INF().
        S("user", "alice").
        I("age", 30).
        D("score", 99.5).
        Msg("player joined").
        Z()

    // Log with an error
    l.ERR().Msg("something went wrong").Err(someErr).Z()

    // (Optional) Add a file target with rotation
    fileTarget, _ := logger.NewTargetFile(&logger.TargetFileConfig{
        Filename:            "app",
        RotatePerSizeKB:     10240,   // rotate at 10 MB
        RotatePerTimeMinute: 1440,    // rotate daily
    })
    l.AddTarget(fileTarget)
}
```

Output (separator formatter, default):

```
2026-06-22 14:05:01.123|INF|hello
2026-06-22 14:05:01.124|INF|user=alice|age=30|score=99.5|player joined
2026-06-22 14:05:01.125|ERR|something went wrong|error: <error text>
```

## Installation

```bash
go get github.com/woodpile/ths.log.go@latest
```

Requires **Go 1.23+**.

## Usage Guide

### Logger

A Logger is an independent log handle. Create as many as you need — each holds its own configuration:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{})
```

The simplest way to get started is the package-level default:

```go
logger.INF().Msg("hello").Z()
```

### Levels

Eight levels are defined: `LevelNone`, `LevelTrace`, `LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError`, `LevelFatal`, `LevelIgnore`.

Set the Logger's minimum level — messages below it are silently dropped:

```go
l.Level = logger.LevelInfo
l.DBG().Msg("won't appear").Z()   // dropped
l.INF().Msg("will appear").Z()    // printed
```

Each level has a corresponding convenience method:

```go
l.TRC().Msg("trace").Z()
l.DBG().Msg("debug").Z()
l.INF().Msg("info").Z()
l.WRN().Msg("warn").Z()
l.ERR().Msg("error").Z()
l.FAT().Msg("fatal").Z()
```

### Structured Fields

Use typed methods to add key-value pairs without allocations. The short method names keep log lines readable:

| Method | Go Type    |
|--------|------------|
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

Attach a label to the Logger itself (shared by all messages) or to a single Context:

```go
// Logger-level prefix — appears on every message
l.AppendPrefix("mymodule")

// Context-level prefix — per-message
l.INF().Pre("request").Msg("incoming").Z()

// Exclusive prefix — replace by key to avoid duplicates
l.AppendPrefixExclusive("new_value", "my_key")
```

### Message and Error

Each log entry has at most one message and one error:

```go
l.INF().Msg("operation complete").Z()
l.ERR().Msg("operation failed").Err(err).Z()
```

### Formatter

#### Separator (default)

Human-readable, field-separated format. Customize the delimiters:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    Formatter: &logger.FormatterSeparator{
        Separator:   " | ",
        KVSeparator: ": ",
    },
})
```

Output:

```
2026-06-22 14:05:01.123 | INF | user: alice | count: 42 | processed
```

#### JSON

Structured JSON output:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    Formatter: &logger.FormatterJson{
        PrefixLikeMap: true,  // optional: render prefix as a map instead of array
    },
})
```

Output:

```json
{"time":"2026-06-22 14:05:01.123","level":"INF","prefix":{"0":"mymodule"},"field":{"user":"alice","count":42}}
```

### Target

Targets are output destinations. Each Target can independently filter by level:

```go
// Stdout (enabled by default; disable with IgnoreStdout)
l, _ := logger.NewLogger(&logger.LoggerConfig{
    IgnoreStdout: true,
})

// File with rotation
fileTarget, _ := logger.NewTargetFile(&logger.TargetFileConfig{
    Filename:            "app",
    Ext:                 ".log",
    RotatePerSizeKB:     10240,
    RotatePerTimeMinute: 1440,
})
l.AddTarget(fileTarget)
```

Add multiple targets to the same Logger to fan out to different destinations.

### Module Switch

Control logging at runtime without restarting the process. Define modules (up to 256) with 64-bit sub-masks:

```go
const MyModule int32 = 3
const SubFeatureA uint64 = 1 << 0
const SubFeatureB uint64 = 1 << 1

// Enable globally
logger.GlobalSwitch.Set(MyModule, SubFeatureA | SubFeatureB)

// Bind a Logger to a specific module mask
l, _ := logger.NewLogger(&logger.LoggerConfig{
    SwitchChecker: logger.NewSwitchChecker(MyModule, SubFeatureA),
})

// Later, at runtime...
logger.GlobalSwitch.Unset(MyModule, SubFeatureA)  // this Logger goes silent
logger.GlobalSwitch.Set(MyModule, SubFeatureB)    // still silent (mask doesn't overlap)
logger.GlobalSwitch.Set(MyModule, SubFeatureA)    // resumes
```

### CodeLine

Inject the caller's source location into every log entry:

```go
l, _ := logger.NewLogger(&logger.LoggerConfig{
    CodeLine:     true,
    CodeLineLong: false,  // false = base filename only; true = full path
})
```

Output (separator):

```
2026-06-22 14:05:01.123|INF|main.go:42|hello
```

### Global Functions

The package provides a default Logger and package-level convenience functions:

```go
logger.INF().Msg("quick log").Z()
logger.ERR().Msg("problem").Err(err).Z()

// Replace the default Logger
customLogger, _ := logger.NewLogger(&logger.LoggerConfig{})
logger.ResetDefaultLogger(customLogger)
```

### Clone

Create a copy of a Logger with the same configuration but independent runtime state:

```go
l2 := l.Clone()
l2.Level = logger.LevelWarn   // does not affect l
```

## Benchmark

Run on an Intel i7-13700H (Linux, amd64) with the separator formatter:

| Scenario                     | ops/sec       | time/op   | allocs/op |
|------------------------------|---------------|-----------|-----------|
| Short log (1 field)          | 11,206,432    | 110.4 ns  | 0         |
| Medium log (6 fields)        | 5,323,515     | 222.6 ns  | 0         |
| Long log (16 fields)         | 2,010,760     | 606.5 ns  | 0         |
| Ignored by level (short)     | 357,584,919   | 3.33 ns   | 0         |
| Ignored by level (long)      | 48,129,516    | 26.53 ns  | 0         |

> Full benchmark data (including JSON formatter) is available in [outer/benchmark/record.md](outer/benchmark/record.md).

## License

[MIT](LICENSE) — see the [LICENSE](LICENSE) file for details.
