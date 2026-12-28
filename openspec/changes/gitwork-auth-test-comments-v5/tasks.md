# Tasks

## 1. 盘点目标文件函数并准备注释内容

- [ ] 1.1 阅读 `internal/gitwork/auth_test.go` 全部 10 个函数声明及函数体，确认每个函数的实际职责与已有注释；以列出完整函数清单、每条注释草稿与函数体对应作为完成标准。
- [ ] 1.2 确认 `/usr/local/go/bin/go test ./internal/gitwork` 在当前基线通过；以测试命令输出 `ok` 作为完成标准（环境 PATH 未包含 Go 时使用绝对路径）。

## 2. 添加函数作用注释

- [ ] 2.1 为 `TestGitCommandDirPrefersExistingWorkspace` 添加注释，说明其验证 `CommandDir` 在目录存在与缺失时的路径选择行为；以函数声明前存在准确注释作为完成标准。
- [ ] 2.2 为 `TestWithEnvValueReplacesPWD` 添加注释，说明其验证 `WithEnvValue` 替换环境变量切片中指定 key 的值；以函数声明前存在准确注释作为完成标准。
- [ ] 2.3 为 `TestRewriteRemoteForGitToken` 添加注释，说明其验证 `RewriteRemoteForToken` 对 SSH、HTTPS、OAuth、已含 `private` 用户、本地路径及空 token 的处理；以函数声明前存在准确注释作为完成标准。
- [ ] 2.4 为 `TestRedactGitOutput` 添加注释，说明其验证 `Redact` 遮蔽 token 与 URL 凭据；以函数声明前存在准确注释作为完成标准。
- [ ] 2.5 为 `TestGitEnvAddsInsteadOfWhenTokenSet` 添加注释，说明其验证 `Env` 注入 `GIT_CONFIG_COUNT`、insteadOf 规则与 HTTP 凭据环境变量；以函数声明前存在准确注释作为完成标准。
- [ ] 2.6 为 `TestGitTokenFromContextOverridesEnv` 添加注释，说明其验证上下文 token 优先级高于 `TokenEnv` 环境变量；以函数声明前存在准确注释作为完成标准。
- [ ] 2.7 为 `TestGitAuthConfigArgs` 添加注释，说明其验证 `AuthConfigArgs` 生成 `-c` 参数且不将 token 拼接到 credential helper 脚本；以函数声明前存在准确注释作为完成标准。
- [ ] 2.8 为 `TestCredentialHelperLeavesTokenOutOfShell` 添加注释，说明其验证恶意 token 不进入 credential helper 脚本但可通过环境变量传递；以函数声明前存在准确注释作为完成标准。
- [ ] 2.9 为 `TestCIncludesOutputOnFailure` 添加注释，说明其验证 `C` 执行失败时错误包含退出状态与 stderr 输出；以函数声明前存在准确注释作为完成标准。
- [ ] 2.10 为 `TestGitDiscoveryStopsBeforeParentRepository` 添加注释，说明其验证 `C` 不会向上发现父级 git 仓库；以函数声明前存在准确注释作为完成标准。

## 3. 验证最小差异与测试行为

- [ ] 3.1 执行 `git diff -- internal/gitwork/auth_test.go` 和 `git status --short`；以差异仅包含目标文件新增注释行、无其他产品代码改动作为完成标准。
- [ ] 3.2 执行 `gofmt -d internal/gitwork/auth_test.go` 和 `git diff --check`；以未引入格式差异或空白错误作为完成标准。
- [ ] 3.3 执行 `/usr/local/go/bin/go test ./internal/gitwork`；以相关包测试通过作为完成标准。
