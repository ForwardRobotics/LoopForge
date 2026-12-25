# Design

## Context

需求动机见 `proposal.md`。目标文件 `internal/apperr/apperr.go` 已存在于当前工作分支，共包含 4 个函数声明：

- 普通函数 `New`（无文档注释）
- 普通函数 `Newf`（无文档注释）
- 接收者方法 `(*Error) Error()`（无文档注释）
- 接收者方法 `(*Error) With`（已有文档注释）
- 普通函数 `As`（已有文档注释）

`New` 与 `Newf` 是构造 `*Error` 的工厂函数，被 `internal/knowledge/service.go`、`internal/httpapi/gin_helpers_test.go` 等位置直接调用；`As` 被 `internal/httpapi/gin_helpers.go` 与测试用于从错误链提取 `*Error`。本次仅对两个无注释的普通函数补充文档注释。

## Goals / Non-Goals

**Goals:**

- 以最小、可审阅的注释差异覆盖 `internal/apperr/apperr.go` 中全部无注释普通函数。
- 保留既有代码和注释，不使用批量格式化或重写制造额外差异。
- 在具备 Go 工具链的环境中通过包级测试验证无回归。

**Non-Goals:**

- 不修改接收者方法、已有文档注释或任何代码实现。
- 不引入新模块、接口、依赖、测试辅助函数或运行时分支。
- 不通过全量测试、无关构建或基线问题修复扩大本次交付范围。

## Decisions

### 只补充必要且准确的紧邻文档注释

对 `New` 与 `Newf` 在声明前各添加一行 Go 文档注释，内容依据函数实际职责概括：

- `New`：使用给定 Kind 与消息构造 `*Error`。
- `Newf`：使用给定 Kind 与格式化消息构造 `*Error`。

注释遵循现有代码的英文行注释风格，格式为 `// FuncName ...`，不机械复述函数名，不编造无法由实现确认的细节。

### 不执行格式化写回

编辑时仅插入必要注释行，不执行 `gofmt -w` 或整文件重写。通过 `gofmt -d`（只读）和目标文件 diff 确认改动范围，避免意外调整既有格式。

### 包级测试验证

在具备 Go 工具链的环境中执行 `go test ./internal/apperr/...`。当前运行环境未安装 `go`，因此本节点不直接执行该命令，但需在实施节点或具备工具链的环境中执行并记录结果。

## Risks / Trade-offs

- [注释遗漏或与真实作用不符] → 先盘点全部函数声明，确认仅 `New`、`Newf` 为无注释普通函数；逐一对照函数体审查注释。
- [意外修改代码或既有注释] → 只做最小插入，不执行格式化写回；通过目标文件 diff 和仓库状态确认产品代码差异仅为新增注释。
- [当前环境缺少 Go 工具链] → 本节点不执行编译与测试，由后续实施节点在具备 Go 的环境中执行 `go test ./internal/apperr/...`。
- [已有格式问题或相关测试基线失败] → 保留真实输出，不借本任务修复；需要归因时，在完成相同资源准备的同一提交干净基线上复现并列出差异。

## Migration Plan

无部署或数据迁移。实施顺序为“盘点函数—新增注释—文件与包级测试验证”；回滚仅移除新增注释。

## Validation

1. 对照实施前函数清单检查注释覆盖，确认 `New`、`Newf` 均有新增文档注释，接收者方法及已有注释函数保持原样。
2. 检查 `git diff -- internal/apperr/apperr.go` 与 `git status --short`：除本 Change 文档外，产品代码变更只能来自目标文件新增注释。
3. 在具备 Go 工具链的环境中执行 `gofmt -d internal/apperr/apperr.go` 和 `git diff --check`：本次改动不得引入格式差异或空白错误。
4. 执行 `go test ./internal/apperr/...`：包级测试必须通过；失败时保留错误并按基线策略归因，不擅自扩大修复范围。
