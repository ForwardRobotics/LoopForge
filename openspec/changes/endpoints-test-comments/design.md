# Design

## Context

目标文件 `internal/config/endpoints_test.go` 已存在于当前工作分支，包含 7 个函数声明：1 个测试辅助函数 `clearEndpointEnv` 和 6 个测试函数（`TestLoopbackURL`、`TestLoadEndpointsAPIFollowsListenAddr`、`TestLoadEndpointsWorker`、`TestLoadEndpointsAPIURLFallback`、`TestCurrentDefaultsAndOverride`、`TestPrivateAgentToolGatewayUnlessOverridden`）。这些函数当前均无紧邻声明前的作用注释。实现细节与动机见 `proposal.md`。

## Goals / Non-Goals

**Goals:**

- 为 `internal/config/endpoints_test.go` 中每个函数声明添加紧邻其前的单行作用注释。
- 注释内容准确概括函数实际职责，不机械复述函数名。
- 保留现有内联注释，不修改任何代码、导入、声明顺序或测试逻辑。
- 保持 `go test ./internal/config` 通过。

**Non-Goals:**

- 不修改 `internal/config/endpoints.go` 产品实现。
- 不调整测试断言、不新增或删除测试函数。
- 不引入格式化重写、依赖变更或无关问题治理。
- 不做全仓库回归测试。

## Decisions

### 为每个函数添加单行声明前注释

在目标文件每个 `func` 声明的上一行插入一条 Go 行注释，直接描述该函数的作用。例如：

```go
// TestLoopbackURL 验证 LoopbackURL 将各类监听地址转换为同主机 http URL 的行为。
func TestLoopbackURL(t *testing.T) { ... }
```

依据真实函数体确定注释内容：测试函数注释概括其验证目标；辅助函数 `clearEndpointEnv` 概括其清理环境变量的职责。

### 保留现有注释与代码

文件第 26 行和第 90–91 行已有解释性内联注释，描述特定断言的意图。这些注释与函数级作用注释不冲突，实施时全部保留，不重复添加等效说明。

### 最小化差异

仅插入注释行，不执行 `gofmt -w` 或整文件重写。目标文件当前格式良好，新增注释行不会引入格式问题。

## Risks / Trade-offs

- [注释遗漏] → 实施前盘点目标文件全部 7 个函数，逐一对照检查。
- [注释与真实作用不符] → 每条注释依据函数体实际准备、执行、断言或辅助职责编写，不凭函数名猜测。
- [意外改动代码] → 仅做最小插入，通过 `git diff` 确认产品代码差异仅为新增注释。
- [测试基线失败] → 实施前后执行 `go test ./internal/config`，仅当基线已通过时才认定本次变更无回归；若基线失败则如实记录，不借本任务修复。

## Validation

1. 检查 `internal/config/endpoints_test.go` 每个函数声明前均已存在作用注释。
2. 执行 `git diff -- internal/config/endpoints_test.go`，确认差异仅包含新增注释行。
3. 执行 `gofmt -d internal/config/endpoints_test.go` 和 `git diff --check`，确认未引入格式差异或空白错误。
4. 执行 `/usr/local/go/bin/go test ./internal/config`（环境 PATH 未包含 Go 二进制时使用绝对路径），确认测试通过。
