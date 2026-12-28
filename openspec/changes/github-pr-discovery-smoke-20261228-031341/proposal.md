# Proposal: GitHub PR Discovery Smoke Test

## Why

验证独立 GitHub PR 巡检 Loop 能发现 `op` 开头的规格 PR、读取 OpenSpec 文档并执行严格校验。

## What Changes

- 新增一个仅用于流程验证的 OpenSpec Change。
- 验证巡检结果准确记录 PR HEAD、Change ID 和校验状态。
- 本 Change 不要求业务代码实现，不应被自动实现或合并。

## Capabilities

### New Capabilities

- `github-pr-discovery-smoke`: 验证 GitHub OpenSpec PR 只读巡检行为。

### Modified Capabilities

无。

## Impact

仅包含本测试 Change 的规格文档，不修改业务代码、测试代码或主规格。
