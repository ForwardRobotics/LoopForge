# Design

## Context

目标文件 `internal/gitwork/git.go` 已存在于当前工作分支，包含 5 个函数声明。其中 `Run`、`Watch` 已有英文注释，`command`、`C`、`RevParse` 目前没有紧邻声明前的注释。被封装能力主要面向 AgentFlow 平台执行 git 命令时的认证、环境隔离与输出安全。实现细节与动机见 `proposal.md`。

## Goals / Non-Goals

**Goals:**

- 为 `internal/gitwork/git.go` 中每个函数声明添加紧邻其前的单行中文含义注释。
- 注释内容准确概括函数实际职责，不机械复述函数名。
- 保留现有英文注释（`Run`、`Watch` 的原注释），在其同一行位置或前一行补充中文含义注释，不重复添加等效说明。
- 不修改任何代码、导入、声明顺序或函数签名。
- 保持 `go test ./internal/gitwork` 通过。

**Non-Goals:**

- 不修改 `internal/gitwork/` 下其他产品实现或测试文件。
- 不调整函数行为、断言、参数或返回值。
- 不引入格式化重写、依赖变更或无关问题治理。
- 不做全仓库回归测试。

## Decisions

### 为每个函数添加单行声明前注释

在目标文件每个 `func` 声明的上一行插入一条 Go 行注释，直接描述该函数的含义。例如：

```go
// Run 在指定工作目录执行 git 命令，应用上下文 token 与 SSH 环境，并对输出做裁剪和脱敏。
func Run(ctx context.Context, workspace string, args ...string) (string, error) { ... }
```

依据真实函数体确定注释内容：

- `Run`：执行 git 命令并处理输出脱敏。
- `Watch`：通过 procwatch 运行长时 git 命令并支持 hung 检测。
- `command`：构造带认证与环境隔离的 `exec.Cmd`。
- `C`：以 `-C workspace` 形式调用 `Run` 的便捷封装。
- `RevParse`：将 ref 解析为 commit SHA。

### 保留现有注释

文件内已有解释性英文注释，描述 `Run` 与 `Watch` 的整体行为。本次补充中文含义注释，不删除或改写现有英文注释，避免重复。

### 最小化差异

仅插入注释行，不执行 `gofmt -w` 或整文件重写。目标文件当前格式良好，新增注释行不会引入格式问题。

## Risks / Trade-offs

- [注释遗漏] → 实施前盘点目标文件全部 5 个函数，逐一对照检查。
- [注释与真实作用不符] → 每条注释依据函数体实际逻辑编写，不凭函数名猜测。
- [意外改动代码] → 仅做最小插入，通过 `git diff` 确认产品代码差异仅为新增注释。
- [测试基线失败] → 实施前后执行 `go test ./internal/gitwork`，仅当基线已通过时才认定本次变更无回归；若基线失败则如实记录，不借本任务修复。

## Validation

1. 检查 `internal/gitwork/git.go` 每个函数声明前均已存在中文含义注释。
2. 执行 `git diff -- internal/gitwork/git.go`，确认差异仅包含新增注释行。
3. 执行 `gofmt -d internal/gitwork/git.go` 和 `git diff --check`，确认未引入格式差异或空白错误。
4. 执行 `/usr/local/go/bin/go test ./internal/gitwork`（环境 PATH 未包含 Go 二进制时使用绝对路径），确认测试通过。
