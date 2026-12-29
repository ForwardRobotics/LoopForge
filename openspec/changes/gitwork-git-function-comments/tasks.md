# Tasks

## 1. 盘点目标文件函数并准备注释内容

- [ ] 1.1 阅读 `internal/gitwork/git.go` 全部 5 个函数声明及函数体，确认每个函数的实际职责与已有注释；以列出完整函数清单、每条注释草稿与函数体对应作为完成标准。
- [ ] 1.2 确认 `/usr/local/go/bin/go test ./internal/gitwork` 在当前基线通过；以测试命令输出 `ok` 作为完成标准（环境 PATH 未包含 Go 时使用绝对路径）。

## 2. 添加函数含义注释

- [ ] 2.1 为 `Run` 添加中文注释，说明其“在指定工作目录执行 git 命令，应用上下文 token 与 SSH 环境，并对输出做裁剪和脱敏”；以函数声明前存在准确中文注释作为完成标准。
- [ ] 2.2 为 `Watch` 添加中文注释，说明其“通过 procwatch 运行长时 git 命令，支持输出流式上报与 hung 命令检测”；以函数声明前存在准确中文注释作为完成标准。
- [ ] 2.3 为 `command` 添加中文注释，说明其“构造带认证参数与环境隔离的 git exec.Cmd”；以函数声明前存在准确中文注释作为完成标准。
- [ ] 2.4 为 `C` 添加中文注释，说明其“以 `-C workspace` 形式调用 Run 的便捷封装”；以函数声明前存在准确中文注释作为完成标准。
- [ ] 2.5 为 `RevParse` 添加中文注释，说明其“将 ref 解析为 commit SHA”；以函数声明前存在准确中文注释作为完成标准。

## 3. 验证最小差异与测试行为

- [ ] 3.1 执行 `git diff -- internal/gitwork/git.go` 和 `git status --short`；以差异仅包含目标文件新增中文注释行、无其他产品代码改动作为完成标准。
- [ ] 3.2 执行 `gofmt -d internal/gitwork/git.go` 和 `git diff --check`；以未引入格式差异或空白错误作为完成标准。
- [ ] 3.3 执行 `/usr/local/go/bin/go test ./internal/gitwork`；以相关包测试通过作为完成标准。

## Workflow follow-up

- 在 apply 阶段完成且项目 review 要求满足后，归档本 Change。
- 验证归档结果。
