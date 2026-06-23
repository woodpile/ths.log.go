# ths-log-go

一个高性能, 零分配的 Go 结构化日志库. 属于 **WGS** (Woodpile Game Studio) 旗下的 **THS** 项目集.

## Domain

**Logger**:
独立的日志句柄, 持有自身的 level, 输出 target, formatter, prefix 栈和 switch 配置. 同一进程内可存在多个 Logger 实例.
_Avoid_: Handle, log object, logger instance (在行文中优先使用 "Logger")

**Context**:
单条日志条目的构建缓冲区. 通过链式方法组装字段, prefix, message 和 error; `Z()` 完成格式化, 分发到所有 target, 并将 Context 归还对象池.
_Avoid_: Entry, record, line

**Formatter**:
将 Context 中的数据转换为特定输出格式. 内置实现包括分隔符格式 (默认) 和 JSON.
_Avoid_: Encoder, serializer, writer

**Target**:
日志输出目标. 每个 Target 可独立按 Level 过滤. 内置 target 包括 stdout 和 file (支持按大小和按时间 rotate).
_Avoid_: Sink, output, writer, appender

**Switch / SwitchChecker**:
基于 bitset 的模块级日志开关. 用户自行定义模块号 (最多 256 个), 每个模块有 64 位掩码. SwitchChecker 将一个 Logger 绑定到特定 module+mask 组合, 通过全局 Switch 实现运行时动态控制.
_Avoid_: Flag, filter, gate

**Level**:
日志严重程度. 共八个级别: NON, TRC (trace), DBG (debug), INF (info), WRN (warn), ERR (error), FAT (fatal), IGN (ignore). Logger 忽略低于其配置 Level 的消息; 各 Target 可追加过滤.
_Avoid_: Severity, priority, verbosity

**Prefix**:
行级标签文本, 由两个来源组合而成: Logger 级 prefix (通过 `AppendPrefix` / `AppendPrefixExclusive`, 该 Logger 的所有消息共享) 和 Context 级 prefix (通过 `Pre()`, 单条消息).
_Avoid_: Tag, label, category

**CodeLine**:
编译期注入调用者的源码位置 (文件名:行号) 到日志条目中, 由 Logger 的 `CodeLine` 配置控制.
_Avoid_: Caller info, stack trace
