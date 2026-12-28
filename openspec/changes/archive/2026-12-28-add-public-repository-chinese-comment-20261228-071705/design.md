# Design: Add a Chinese Function Comment to Public Repository Parsing

## Context

`ParseRepositoryURL` 负责解析 GitHub 公开仓库地址，并在需要时回退到现有内部仓库地址解析逻辑。中文注释必须直接位于函数声明之前，以函数名开头，与 Go 文档注释习惯保持一致；已有英文注释必须保留。

## Goals / Non-Goals

### Goals

- 为 `ParseRepositoryURL` 增加一行准确的中文函数注释。
- 保持公开仓库地址解析行为、函数签名和现有英文注释不变。

### Non-Goals

- 不增加、删除或重命名函数。
- 不修改其他 Go 文件。
- 不改变任何 URL 解析或回退行为。

## Decision

在 `ParseRepositoryURL` 声明前加入：`// ParseRepositoryURL 解析公开仓库地址，并在必要时沿用现有内部仓库解析逻辑。`

该中文注释成为现有函数文档块的最后一行，直接紧邻函数声明。
