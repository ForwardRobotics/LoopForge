# Design: Add Chinese Function Comments to Clone URL Helpers

## Context

目标文件只包含 `StripURLCredentials` 和 `URLHasCredentials` 两个函数。中文注释必须直接位于对应函数声明之前，并以函数名开头，与 Go 文档注释习惯保持一致。已有英文注释必须保留。

## Goals / Non-Goals

### Goals

- 为两个现有函数分别增加一行中文注释。
- 注释准确描述清理 URL 凭据和检测凭据的职责。
- 不改变任何代码逻辑、签名、测试或现有英文注释。

### Non-Goals

- 不增加、删除或重命名函数。
- 不修改其他 Go 文件。
- 不改变 URL 处理行为。

## Decision

在 `StripURLCredentials` 声明前加入：`// StripURLCredentials 移除仓库 URL 中嵌入的凭据，降低敏感信息泄露风险。`

在 `URLHasCredentials` 声明前加入：`// URLHasCredentials 判断仓库 URL 是否包含需要清理的凭据信息。`

两行中文注释分别成为对应函数文档块的最后一行，直接紧邻函数声明。
