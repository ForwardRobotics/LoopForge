# Tasks

## 1. 盘点目标文件函数并准备注释内容

- [ ] 1.1 阅读 `internal/config/endpoints_test.go` 全部 7 个函数声明及函数体，确认每个函数的实际职责与已有注释；以列出完整函数清单、每条注释草稿与函数体对应作为完成标准。
- [ ] 1.2 确认 `/usr/local/go/bin/go test ./internal/config` 在当前基线通过；以测试命令输出 `ok` 作为完成标准（环境 PATH 未包含 Go 时使用绝对路径）。

## 2. 添加函数作用注释

- [ ] 2.1 为 `clearEndpointEnv` 添加注释，说明其清空端点相关环境变量以保证测试隔离；以函数声明前存在准确注释作为完成标准。
- [ ] 2.2 为 `TestLoopbackURL` 添加注释，说明其验证 `LoopbackURL` 对各类监听地址的转换行为；以函数声明前存在准确注释作为完成标准。
- [ ] 2.3 为 `TestLoadEndpointsAPIFollowsListenAddr` 添加注释，说明其验证 `api` 角色下 `-addr` 端口覆盖时相关基地址同步跟随；以函数声明前存在准确注释作为完成标准。
- [ ] 2.4 为 `TestLoadEndpointsWorker` 添加注释，说明其验证 `worker` 角色默认端点及环境变量覆盖；以函数声明前存在准确注释作为完成标准。
- [ ] 2.5 为 `TestLoadEndpointsAPIURLFallback` 添加注释，说明其验证 `AGENTFLOW_API_URL` 作为 `PlatformBase` 和 `APIBase` 的回落值；以函数声明前存在准确注释作为完成标准。
- [ ] 2.6 为 `TestCurrentDefaultsAndOverride` 添加注释，说明其验证包级 `Current()` 默认值及 `SetCurrent` 覆盖行为；以函数声明前存在准确注释作为完成标准。
- [ ] 2.7 为 `TestPrivateAgentToolGatewayUnlessOverridden` 添加注释，说明其验证私有工具网关默认行为及环境变量显式覆盖优先；以函数声明前存在准确注释作为完成标准。

## 3. 验证最小差异与测试行为

- [ ] 3.1 执行 `git diff -- internal/config/endpoints_test.go` 和 `git status --short`；以差异仅包含目标文件新增注释行、无其他产品代码改动作为完成标准。
- [ ] 3.2 执行 `gofmt -d internal/config/endpoints_test.go` 和 `git diff --check`；以未引入格式差异或空白错误作为完成标准。
- [ ] 3.3 执行 `/usr/local/go/bin/go test ./internal/config`；以相关包测试通过作为完成标准。
