# Tasks

## 1. 审阅目标文件

- [x] 1.1 打开 `internal/repo/analytics_business_merge.go`，确认三个函数 `businessDeliveryMRs`、`completionForMR`、`businessCompletionToMerge` 的当前位置与现有英文注释，确保不会重复添加或误删。

## 2. 添加中文函数注释

- [x] 2.1 在 `businessDeliveryMRs` 函数签名前添加一行中文注释，概括其“从运行产物中提取交付 MR 信息”的职责。
- [x] 2.2 在 `completionForMR` 函数签名前添加一行中文注释，概括其“为 MR 选择合并前后最合适的成功完成时间”的职责。
- [x] 2.3 在 `businessCompletionToMerge` 函数签名前添加一行中文注释，概括其“计算每个 MR 从业务完成到合并的延迟样本”的职责。
- [x] 2.4 确认未修改函数体、函数签名、导入、类型定义及现有英文注释。

## 3. 验证

- [x] 3.1 运行 `gofmt -d internal/repo/analytics_business_merge.go`，确认无格式差异。
- [x] 3.2 运行 `go test ./internal/repo/...`，确认测试通过。
- [x] 3.3 运行 `go vet ./internal/repo/...`，确认无新增告警。

## Workflow follow-up

- 本节点仅生成规划文档；实际代码修改由后续 apply 节点执行。
