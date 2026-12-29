# Proposal

## Why

维护人员在阅读 `internal/procwatch/procwatch.go` 时需要结合函数实现才能理解每个函数的用途。通过在函数声明前添加准确的中文含义注释，可以降低阅读与维护成本，使函数职责一目了然。

## What Changes

- 在 `internal/procwatch/procwatch.go` 的每个函数声明前添加一行简洁的中文 Go 注释，描述该函数的含义。
- 注释内容依据函数真实实现概括其职责，不机械复述函数名。
- 保留文件内现有英文注释（如 `Run`、`DurationEnv` 的原有注释）的基础上，在其前补充中文含义注释，不删除、改写或重复添加。
- 不修改函数实现、函数签名、导入、声明顺序或其他任何代码。
- 不引入新依赖、API、配置或运行时行为变化。

## Capabilities

### New Capabilities

无。本次变更仅补充源码注释，不引入新的系统能力或行为要求。

### Modified Capabilities

无。本次变更不修改任何现有 spec 中定义的行为要求。

## Impact

- 受影响代码：仅 `internal/procwatch/procwatch.go` 新增函数含义注释。
- API 与系统行为：无影响，不改变导出符号、函数签名、接口契约或运行时行为。
- 依赖与构建：不新增或升级依赖。
- 验证方式：执行 `/usr/local/go/bin/go test ./internal/procwatch`，测试仍须通过；执行 `/usr/local/go/bin/gofmt -d internal/procwatch/procwatch.go` 确认无格式差异。
