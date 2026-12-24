# Tasks

## 1. 盘点目标文件函数

- [ ] 1.1 阅读 `internal/apperr/apperr.go`，列出所有 `func` 声明，区分普通函数与接收者方法，并记录已有文档注释；验证仅 `New` 和 `Newf` 为无注释普通函数。

## 2. 添加函数文档注释

- [ ] 2.1 在 `New` 函数声明前添加一行 Go 文档注释，说明其使用给定 Kind 和消息构造 `*Error`。
- [ ] 2.2 在 `Newf` 函数声明前添加一行 Go 文档注释，说明其使用给定 Kind 和格式化消息构造 `*Error`。
- [ ] 2.3 检查 `git diff -- internal/apperr/apperr.go`，确认产品代码差异仅为新增 2 行注释，无删除、改写或重排。

## 3. 验证

- [ ] 3.1 在具备 Go 工具链的环境中执行 `gofmt -d internal/apperr/apperr.go`，确认本次改动未引入格式差异。
- [ ] 3.2 执行 `git diff --check`，确认无空白错误。
- [ ] 3.3 执行 `go test ./internal/apperr/...`，确认包级测试通过且无编译错误。
