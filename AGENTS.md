p w d# AGENTS.md

- **Version:** 1.7.0
- **Updated:** 2026-12-08 18:16 Asia/Shanghai

## 规则层级

本仓库遵循用户级 AGENTS.md 定义的三层规则；本文件保留 Discovery 项目的 Go 标准入口和项目专属要求。

## 通用协作规则

- 修改前阅读目标文件及相关上下文；保持改动聚焦，保护工作区中无关的已有修改。
- 沿用项目已有的技术栈、命名方式和代码风格；没有明确必要时不引入新框架、依赖或配置格式。
- 不把密钥、令牌、个人凭据或真实环境配置写入代码、样例配置或日志；使用安全的配置注入方式。
- 代码行为变化时，同步检查并更新受影响的文档和配置示例。
- 只读远程查询遇到临时故障时，等待 3 秒后重试一次；确定性错误直接返回。本地文件操作和非只读操作不自动重试。
- 验证结果如实报告；没有运行的测试或检查不得标为通过。

## Go 语言规则

- 开始 Go 代码修改或审查前，先阅读 [`/Users/wecash/.codex/standards/Go project standard.md`](/Users/wecash/.codex/standards/Go%20project%20standard.md)。
- 版本化标准的头部同时记录版本和带时区的更新时间，精确到分钟，格式为 `YYYY-MM-DD HH:mm`；修订标准时同步更新版本、时间及引用它的文档。
- Go 标准细化 package、依赖、错误、context、资源生命周期、格式、测试和架构边界；本文件的通用规则同样适用。

<!-- USER_STANDARDS_START -->
## 用户级规范基线
通用规范副本由 `~/.codex/standards/` 同步到 `standards/`；
用户级 standards 是来源，项目专属约束继续维护在本项目文档中。
- [SDD standard](standards/SDD%20standard.md)
- [Code comment](standards/Code%20comment.md)
- [Go project standard](standards/Go%20project%20standard.md)
<!-- USER_STANDARDS_END -->
