# Design

## Context

目标文件 `internal/procwatch/procwatch.go` 已存在于当前工作分支，包含 14 个函数/方法声明。其中 `WithObserver`、`Run`、`DurationEnv` 已有英文注释，其余函数/方法目前没有紧邻声明前的注释。该包负责封装长时间外部命令（git clone、docker build 等）的执行、进度上报、卡死检测与输出尾部保留，是 AgentFlow 平台 workspace 准备阶段的关键基础设施。实现细节与动机见 `proposal.md`。

## Goals / Non-Goals

**Goals:**

- 为 `internal/procwatch/procwatch.go` 中每个函数/方法声明添加紧邻其前的单行中文含义注释。
- 注释内容准确概括函数实际职责，不机械复述函数名。
- 保留现有英文注释（`WithObserver`、`Run`、`DurationEnv` 的原注释），在其前一行补充中文含义注释，不重复添加等效说明。
- 不修改任何代码、导入、声明顺序或函数签名。
- 保持 `/usr/local/go/bin/go test ./internal/procwatch` 通过。

**Non-Goals:**

- 不修改 `internal/procwatch/` 下其他产品实现或测试文件（`group_unix.go`、`group_windows.go`、`procwatch_test.go`）。
- 不调整函数行为、断言、参数或返回值。
- 不引入格式化重写、依赖变更或无关问题治理。
- 不做全仓库回归测试。

## Decisions

### 为每个函数/方法添加单行声明前注释

在目标文件每个 `func` 声明的上一行插入一条 Go 行注释，直接描述该函数/方法的含义。例如：

```go
// Run 启动并等待外部命令执行，实时收集输出，按配置检测超时与卡死并返回尾部输出。
func Run(ctx context.Context, build func(context.Context) *exec.Cmd, opts Options) (string, error) { ... }
```

依据真实函数体确定注释内容：

- `WithObserver`：将 observer 绑定到 context，供后续 `Run` 上报事件。
- `observerFrom`：从 context 中解包 observer。
- `Run`：启动并等待命令，实时收集输出，处理超时/卡死，返回尾部输出与错误。
- `watchStall`：后台周期检查命令是否长时间无输出，无输出则触发取消。
- `settingHint`：返回可调整环境变量的提示字符串。
- `DurationEnv`：从环境变量读取 Go duration，缺失或错误保留默认值。
- `roundDuration`：将 duration 按毫秒或秒取整并字符串化。
- `lastLines`：取文本最后 n 行。
- `sameCounter`：判断两行是否属于同一个 git 进度百分比计数器重绘。
- `lineWriter.Write`：拆分输出中的换行/回车，逐行处理并记录最后活动时间。
- `lineWriter.endLine`：完成当前 pending 行，脱敏、去重计数器、保留到尾部缓冲区并触发回调。
- `lineWriter.flush`：将 pending 缓冲区中剩余内容作为一行结束处理。
- `lineWriter.tail`：返回已保留的输出尾部行拼接结果。
- `lineWriter.lastActivity`：返回最后一次输出活动时间，用于卡死检测。

### 保留现有注释

文件内已有解释性英文注释，描述 `WithObserver`、`Run`、`DurationEnv` 的整体行为。本次补充中文含义注释，不删除或改写现有英文注释，避免重复。

### 最小化差异

仅插入注释行，不执行 `gofmt -w` 或整文件重写。目标文件当前格式良好，新增注释行不会引入格式问题。

## Risks / Trade-offs

- [注释遗漏] → 实施前盘点目标文件全部 14 个函数/方法，逐一对照检查。
- [注释与真实作用不符] → 每条注释依据函数体实际逻辑编写，不凭函数名猜测。
- [意外改动代码] → 仅做最小插入，通过 `git diff` 确认产品代码差异仅为新增注释。
- [测试基线失败] → 实施前后执行 `/usr/local/go/bin/go test ./internal/procwatch`，仅当基线已通过时才认定本次变更无回归；若基线失败则如实记录，不借本任务修复。

## Validation

1. 检查 `internal/procwatch/procwatch.go` 每个函数/方法声明前均已存在中文含义注释。
2. 执行 `git diff -- internal/procwatch/procwatch.go`，确认差异仅包含新增注释行。
3. 执行 `/usr/local/go/bin/gofmt -d internal/procwatch/procwatch.go` 和 `git diff --check`，确认未引入格式差异或空白错误。
4. 执行 `/usr/local/go/bin/go test ./internal/procwatch`（环境 PATH 未包含 Go 二进制时使用绝对路径），确认测试通过。
