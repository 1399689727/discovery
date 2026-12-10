# 介绍 SDD

本文提供 Discovery 项目的专属阅读入口。通用学习顺序见[用户级新项目学习规范](/Users/wecash/.codex/standards/code%20learning.md)；SDD 工作流、文档职责和评审规则见[SDD README](SDD/README.md)。

## Discovery 阅读入口

建议按以下顺序阅读：

1. [SDD 流程说明](SDD/README.md) 和 [项目原则](SDD/constitution.md)。
2. [系统基线](SDD/specs/system-baseline.md)：项目背景、四种命令的行为、资源边界和验收标准。
3. [SDD 架构约定](SDD/architecture.md)与[技术设计](SDD/design.md)：包边界、依赖方向、运行时组装和数据流。
4. [构建说明](build.md)：运行准备、中间件账号、本地检查与 Linux 构建方式。
5. 从 `cmd/discovery` 跟进到 `internal/app`、`internal/discovery`、`internal/domain` 和后端实现。
