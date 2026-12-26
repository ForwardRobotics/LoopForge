# Proposal

## Why

维护人员在阅读 `internal/config/endpoints_test.go` 时需要结合函数实现才能理解每个测试函数的验证目标。为每个测试函数添加准确的作用注释，可以降低后续维护与审阅的认知成本。

## What Changes

- 在 `internal/config/endpoints_test.go` 中，为每个测试函数（`func Test...`）在紧邻声明之前添加一行描述其作用的 Go 行注释。
- 注释内容依据函数真实实现概括用途，不机械复述函数名，不描述实现中不存在的断言或步骤。
- 保留已有准确注释，不重复添加，不删除或改写既有代码、导入、声明顺序或测试逻辑。
- 不引入 API、配置、依赖、部署或运行时行为变化，不包含破坏性变更。

## Capabilities

### New Capabilities

- `config-test-maintenance`: 约束 `internal/config` 包 Go 测试源码中函数作用注释的覆盖、准确性，以及注释维护不得改变既有测试行为的约束。

### Modified Capabilities

无。

## Impact

- 受影响代码：仅 `internal/config/endpoints_test.go` 新增函数作用注释。
- API 与系统：无影响，不改变导出符号、函数签名、接口契约、测试逻辑或运行时行为。
- 依赖与构建：不新增或升级依赖。
