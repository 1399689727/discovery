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

每个阶段的产物先供评审，规格中的未决项不默认为已获决定。需求变化时，先更新对应规格，再同步计划和任务，最后实现。完成后检查代码、规格、计划和验证结果是否一致。

## 文档布局

- `constitution.md`：适用于整个项目的正式原则。原则应稳定、可检查；拟议修订应在评审通过前明确标注为提议，不得当作已生效约束。
- `architecture.md`：包职责、依赖方向和架构评审要求；描述项目应遵守的边界。
- `design.md`：当前组件组装、数据流和外部交互设计；描述已实现的现状，不把目标结构当作现状。
- `specs/<feature>/spec.md`：一个功能或行为变更的用户需求、行为要求、验收标准和待澄清问题。
- `specs/<feature>/plan.md`：规格确认后的目标设计、架构边界、接口、数据和迁移策略。
- `specs/<feature>/tasks.md`：从计划拆分出的可执行、可验证工作项。
- `specs/<feature>/analysis.md`：实现前后对规格、计划、任务的一致性检查记录；若暂不需要独立文件，可在计划或评审记录中保留结果。
- Go 编码、测试、依赖和交付规范见[Go 项目通用开发规范](../go/go-project-standard.md)。
- 本地检查与构建命令见[构建说明](../build.md)。

## 当前项目文档

- [Discovery 系统行为规格](specs/discovery-operations/spec.md)：现有命令行为和验收基线。
- [项目架构约定](architecture.md)：包职责、依赖方向及架构评审要求。
- [技术设计](design.md)：当前运行时依赖组装、数据流和外部交互。

Go 项目质量门槛以 `go.mod` 版本为准：提交前格式化 Go 代码，并记录 `go vet ./...`、`go test -count=1 ./...`、`go build ./...` 及目标平台构建的结果。真实 Linux/systemd 或外部服务演练与本地检查分开记录。

## 评审规则

1. `spec.md` 说明要解决的问题和可观察行为，不用技术实现细节代替需求。
2. `plan.md` 解释如何满足规格，并记录关键技术选择与影响。
3. `tasks.md` 中每项任务都能对应到规格或计划，并有完成判据。
4. 不明确、存在冲突或依赖业务决定的内容列入“待澄清问题”，实现前取得明确结论。
5. 验收标准优先描述可观察结果；测试方法放在计划、任务或验证记录中。

## 参考

- [GitHub Spec Kit 文档](https://github.github.com/spec-kit/)
- [Spec Kit 的 SDD 工作流说明](https://github.com/github/spec-kit/blob/main/docs/reference/agentic-sdd.md)
