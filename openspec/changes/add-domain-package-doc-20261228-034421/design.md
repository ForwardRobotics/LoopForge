# Design: Add Domain Package Documentation

## Context

Go 包文档应以包名开头，并简洁说明包的职责。此次修改只补充文档，不改变领域模型或业务逻辑。

## Goals / Non-Goals

### Goals

- 新增 `internal/domain/doc.go`。
- 使用 `// Package domain ...` 形式的包注释。
- 保持包名为 `domain`，并通过格式化和包测试。

### Non-Goals

- 不修改现有 Go 文件。
- 不添加或修改导出符号。
- 不改变任何运行时行为。

## Decision

包注释固定为 `Package domain defines the core domain models and invariants shared by LoopForge services.`，文件只包含该注释和 `package domain` 声明。
