# Proposal

## Why

维护人员目前需要结合 `internal/apperr/apperr.go` 的函数实现才能理解 `New`、`Newf` 等工厂函数的用途，缺少函数级导读增加了维护成本。本次变更通过准确、简洁的 Go 文档注释说明无注释普通函数的作用，同时严格保持包既有行为。

## What Changes

- 在 `internal/apperr/apperr.go` 中为当前无文档注释的普通函数 `New`、`Newf` 分别添加紧邻声明之前的 Go 文档注释。
- 注释依据当前真实实现概括用途；已有文档注释的 `With`、`As` 以及接收者方法保持不变。
- 仅新增注释，不修改代码、函数签名、声明顺序、导入或其他内容，不包含破坏性变更。
- 使用目标文件差异审查、Git 空白检查与包级 `go test ./internal/apperr/...` 验证，当前环境未安装 Go 工具链，验证需在具备 Go 的环境执行。

## Capabilities

### New Capabilities

- `apperr-go-maintenance`: 约束 `internal/apperr/apperr.go` 中普通函数文档注释的覆盖、准确性，以及纯注释维护不得改变既有代码和运行行为的约束。

### Modified Capabilities

无。

## Impact

- 受影响代码：预期仅 `internal/apperr/apperr.go` 新增 2 行函数前置文档注释；当前目标文件已存在且与基线一致。
- API 与系统：无影响，不改变导出符号、函数签名、返回值、错误映射或运行时行为。
- 依赖与构建：不新增或升级依赖；包级 Go 测试不需要前端构建或其他生成资源。
