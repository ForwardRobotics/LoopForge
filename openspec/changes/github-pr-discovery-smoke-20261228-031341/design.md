# Design: GitHub PR Discovery Smoke Test

## Context

巡检 Loop 必须从远端 GitHub PR 获取规格，而不是依赖开发者本地分支。测试 PR 固定基于远端 `main`，并包含完整且可通过官方严格校验的 Change 文档。

## Goals / Non-Goals

### Goals

- 让巡检器按标题前缀发现本 PR。
- 让巡检器读取 proposal、design、tasks 和 specs Delta。
- 验证官方 `openspec validate --strict` 能正常处理本 Change。

### Non-Goals

- 不实现业务功能。
- 不修改主规格。
- 不验证自动归档或代码 PR 创建。

## Decision

使用独立、明确标记为 smoke test 的规格 PR。巡检流程只读取和校验，不启动实现；测试完成后由人工决定是否关闭该 PR。
