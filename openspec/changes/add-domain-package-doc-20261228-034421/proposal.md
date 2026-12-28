# Proposal: Add Domain Package Documentation

## Why

`internal/domain` 包含平台共享的核心模型，但缺少以包名开头的标准 Go 包文档。补充最小包注释可以改善 `go doc` 和 IDE 中的包说明，同时作为 GitHub OpenSpec PR 巡检到独立实现流程的真实代码变更。

## What Changes

- 新增 `internal/domain/doc.go`。
- 添加以 `Package domain` 开头的包级注释，说明该包承载 LoopForge 核心领域模型和约束。
- 不修改任何运行时行为、导出接口或现有文件。

## Capabilities

### New Capabilities

- `domain-package-documentation`: `internal/domain` 的 Go 包级文档说明。

### Modified Capabilities

无。

## Impact

仅新增一个 Go 文档文件和对应 OpenSpec 文档；验证命令为 `gofmt` 检查和 `go test ./internal/domain`。
