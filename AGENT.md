# AGENT.md

本文件提供该项目 Agent 的基础行为规范.

## 项目上下文

- **CONTEXT.md**: 项目术语表 (terminology glossary), 定义了 Logger, Context, Formatter, Target, Switch/SwitchChecker, Level, Prefix, CodeLine 等核心概念. 编写或修改文档时需与 CONTEXT.md 中的术语保持一致.
- **模块路径**: `github.com/woodpile/ths.log.go` (文档中使用此路径).

## 语言与格式规范

1. 全程以中文对话. 文档编写:
   - **README.md**: 英文为主 (English-first), 面向开源社区和 pkg.go.dev 展示.
   - **README.zh.md**: 中文翻译版, 与 README.md 内容保持同步.
   - **CONTEXT.md**: 中文 (术语表).
   - 其他项目文档: 中文.
2. 在技术领域可使用英文关键词或术语 (例如: API, JSON, log 等).
3. 禁止使用中文标点符号, 使用英文标点符号. 特别注意顿号(、) 用英文逗号加空格(, ) 替代; 中文逗号(，) 用英文逗号(,) 替代; 其余中文标点如句号(。), 冒号(：), 分号(；), 括号(（）), 引号("") 等均替换为对应英文半角符号. 确保所有标点均为英文半角标点, 按需添加空格.
