# Design

## Context

`web/brand_test.go` 是 `package web` 的 Go 测试文件，当前第 59 行以 `TestUserFacingFrontendSaysLoopForge` 函数的 `}` 结束。需求只要求追加测试标记，具体行为契约见 `specs/web-test-maintenance/spec.md`，动机见 `proposal.md` 的 Why。

`web/embed.go` 的 `go:embed` 指令包含 `all:native-chat`，而当前工作区没有 `web/native-chat/`。因此执行 `go test ./web` 前必须先用仓库现有 `make build-chatbot` 准备嵌入资源，不能把缺少生成资源导致的编译失败误判为本变更回归。

## Goals / Non-Goals

**Goals:**

- 以最小、可审阅的两行追加实现指定注释：一个 `gofmt` 要求的空行和一行指定注释，不改变原文件任何既有字节。
- 保持 Go 语法和格式有效，并用相关包测试确认没有测试行为回归。
- 将生成资源准备、代码差异和测试结果分别记录，避免验证证据混淆。

**Non-Goals:**

- 不通过整文件重写、批量格式化或自动修复工具实现本变更。
- 不引入新模块、接口、依赖、测试辅助函数或运行时分支。
- 不将生成的前端资源或依赖目录加入产品代码差异。

## Decisions

### 按 gofmt 要求追加一个空行和单行注释

在原文件最后的 `}` 后追加一个空行，再追加 `// 这是测试注释`，并确保注释后有一个正常换行。最终末尾结构严格为：

```go
}

// 这是测试注释
```

原函数结束 `}` 与注释之间允许且仅允许这一个空行；采用追加而非重写，可将产品 diff 严格限制为新增一个空行和指定注释行。省略该空行会与 `gofmt` 对文件末尾独立注释的格式要求冲突；增加多个空行、使用块注释、改变中文措辞或把注释放到函数内部均不符合约定，因此不采用。

### 不使用格式化工具写回文件

仅使用 `gofmt -d web/brand_test.go` 做只读格式检查，不执行 `gofmt -w`。新增的空行使文件末尾独立注释符合格式要求，无需承担整文件格式化产生额外差异的风险。

### 按仓库现有构建链准备测试资源

当 `web/native-chat/` 缺失时，先执行 `make build-chatbot`。该目标调用 `scripts/build-chatbot.sh`，要求 Node.js 22 或更高版本，执行 `npm --prefix chatbot ci`，并行运行 chatbot 测试和 Vite 构建，最终生成 `web/native-chat/`。构建结果单独记录；`.gitignore` 已忽略 `web/native-chat/` 和 `node_modules/`，不得为交付而强制添加这些生成物。

## Module and Interface Impact

- 仅影响 `web` 包的测试源码文件 `web/brand_test.go`，不修改 `web/embed.go` 或任何产品实现。
- 不改变导出或非导出符号、函数签名、HTTP/API 契约、前端资源内容、数据库结构、配置及依赖版本。
- 新增注释不会进入测试执行逻辑；除源码文本外，预期编译与运行行为与基线一致。

## Compatibility

本次改动完全向后兼容，不涉及数据迁移、协议迁移或客户端适配。回滚只需删除新增的一个空行和一行注释；不得借回滚调整其他代码。

## Risks / Trade-offs

- [空行约束与格式检查冲突] → 在原 `}` 与文件末尾独立注释之间保留且仅保留一个空行，同时以精确 diff 和 `gofmt -d` 共同验收，不再要求“无空行”。
- [意外改动既有测试] → 通过逐文件 diff 确认仅新增一个空行和指定注释行，不使用整文件重写或格式化写回。
- [缺少 `all:native-chat` 资源导致 Go 编译失败] → 测试前执行并记录 `make build-chatbot`；若做基线对照，基线也执行同样资源准备。
- [Node.js 版本、依赖安装或 chatbot 测试导致资源构建失败] → 保留真实错误并阻塞相关测试结论，不跳过嵌入要求、不伪造通过结果，也不扩大本次修复范围。
- [相关包存在与注释无关的既有失败] → 记录失败；需要归因时在同一提交的干净基线上复现并列出差异，不修复无关失败。
- [Unix socket 临时路径过长] → Go 测试使用 `TMPDIR=/tmp`；本变更不需要高并发全量测试，不预设降并发复核。

## Validation

按以下顺序验证实现结果，并分别记录真实输出：

1. 检查 `git diff -- web/brand_test.go`：只能新增一个空行和一行 `+// 这是测试注释`；原函数结束 `}` 与注释之间有且仅有一个空行，文件最后一个非空行与指定注释完全一致。
2. 执行 `gofmt -d web/brand_test.go`：必须无格式差异输出。
3. 执行 `git diff --check`：必须无空白错误输出。
4. 在 `web/native-chat/` 缺失时执行 `make build-chatbot`：单独记录构建及其中 chatbot 测试结果，生成物不进入产品 diff。
5. 执行 `TMPDIR=/tmp go test ./web`：相关包测试必须通过；如失败，记录真实结果，并按上述风险策略做同条件基线对照。

本次不执行也不要求全量 `make test`，因为变更仅为单个测试文件末尾新增一个空行和一行注释，不涉及共享构建、核心调度或公共依赖。
