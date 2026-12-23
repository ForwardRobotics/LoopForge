# Tasks

## 1. 追加并验证测试标记

- [x] 1.1 仅在 `web/brand_test.go` 原有末尾 `}` 后追加一个 `gofmt` 要求的空行，再追加 `// 这是测试注释` 并保留末尾换行；通过 `git diff -- web/brand_test.go` 和文件末尾内容确认最终结构为 `}`、一个空行、指定注释，产品 diff 仅新增这一个空行和指定注释行，且既有内容逐字不变。
- [x] 1.2 在当前缺失 `web/native-chat/` 的情况下执行 `make build-chatbot`，单独记录真实构建结果；以命令成功且嵌入资源目录生成作为完成标准，并通过 `git status --short` 确认忽略的生成资源和依赖目录未混入产品 diff。
- [x] 1.3 执行 `gofmt -d web/brand_test.go` 与 `git diff --check`；以两条命令均无输出、退出码为 0 作为完成标准，且不执行 `gofmt -w` 或引入其他格式改动。
- [x] 1.4 执行 `TMPDIR=/tmp go test ./web` 并记录真实结果；以相关包测试通过作为完成标准，如失败则保留错误并在完成相同 `make build-chatbot` 资源准备的同提交干净基线上复现、列出差异，不修复无关失败，也不以全量 `make test` 替代本项验收。
