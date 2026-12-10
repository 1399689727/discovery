# Discovery 的规格驱动开发（SDD）

## 目的

本目录保存 Discovery 采用规格驱动开发（Spec-Driven Development，SDD）时的决策和交付文档。需求规格是功能行为的主要依据；技术方案和任务清单从已确认的规格推导，代码实现与验证结果再回写到这些文档。

本项目正式采用文档化的 SDD 流程，不要求安装或绑定某个命令行工具。流程参考 GitHub Spec Kit 的 SDD 工作流，并按项目实际需要裁剪。`constitution.md` 是项目级约束；具体规格可细化要求，例外须按其中规定记录并经评审确认。

## 工作流

```text
项目原则（constitution）
        ↓
需求规格（spec）→ 澄清问题（clarify）
        ↓
技术方案（plan）
        ↓
可验证任务（tasks）
        ↓
一致性检查（analyze）
        ↓
实现与验证（implement / converge）
```

基线中的未决项不默认为已获决定。行为变化时，先更新并评审系统基线，再同步技术设计和任务，最后实现。完成后检查代码、基线、计划和验证结果是否一致。

## 文档布局

- `constitution.md`：适用于整个项目的正式原则。原则应稳定、可检查；拟议修订应在评审通过前明确标注为提议，不得当作已生效约束。
- `architecture.md`：包职责、依赖方向和架构评审要求；描述项目应遵守的边界。
- `design.md`：当前组件组装、数据流和外部交互设计；描述已实现的现状，不把目标结构当作现状。
- `specs/system-baseline.md`：集中记录当前系统行为与兼容基线；新增或调整系统行为时更新此文件。
- `tasks.md`：唯一的项目任务清单，先按“已完成 / 待处理”分类，再按 package 分组，记录优先级、实施步骤、验收标准和状态。
- Go 编码、测试、依赖和交付规范见[Go 项目通用开发规范](/Users/wecash/.codex/standards/Go%20project%20standard.md)。
- 本地检查与构建命令见[构建说明](../build.md)。
- SDD 通用流程、文档职责和原则见[用户级 SDD 通用规范](/Users/wecash/.codex/standards/SDD%20standard.md)；本目录保留 Discovery 专属规格、原则、架构、设计和任务。
- 通用新项目学习顺序见[用户级新项目学习规范](/Users/wecash/.codex/standards/code%20learning.md)；Discovery 专属阅读入口见[项目接手说明](../sdd-onboarding.md)。

## 当前项目文档

- [Discovery 系统基线](specs/system-baseline.md)：现有命令行为和验收基线。
- [项目任务清单](tasks.md)：按状态和 package 分类的实施任务、优先级、验收标准和状态。
- [项目架构约定](architecture.md)：包职责、依赖方向及架构评审要求。
- [技术设计](design.md)：当前运行时依赖组装、数据流和外部交互。

Go 项目质量门槛以 `go.mod` 版本为准：提交前格式化 Go 代码，并记录 `go vet ./...`、`go test -count=1 ./...`、`go build ./...` 及目标平台构建的结果。真实 Linux/systemd 或外部服务演练与本地检查分开记录。

## 评审规则

1. `specs/system-baseline.md` 描述当前可观察行为和兼容基线；不把未评审的目标设计写成现状。
2. `tasks.md` 集中维护“已完成 / 待处理”分类及任务的实施步骤、优先级、验收标准和状态；避免拆成重复的任务索引与细目文件。
3. 不明确、存在冲突或依赖业务决定的内容列入基线的“待澄清问题”，确认后再实现。
4. 验收标准优先描述可观察结果；测试方法记录在对应任务中。

## 参考

- [GitHub Spec Kit 文档](https://github.github.com/spec-kit/)
- [Spec Kit 的 SDD 工作流说明](https://github.com/github/spec-kit/blob/main/docs/reference/agentic-sdd.md)
