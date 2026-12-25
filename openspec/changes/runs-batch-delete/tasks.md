# Tasks

## 1. 后端批量删除接口

- [ ] 1.1 在 `internal/httpapi/server.go` 注册 `POST /api/runs/batch-delete` 路由，指向 `api.runs.batchDelete`，并确认 `runWriteGuard` 对该路径生效。
- [ ] 1.2 在 `internal/httpapi/runs.go` 新增 `batchDelete(c *gin.Context)` 方法：解析 `{ids: [...]}` 请求体，先按单条运行记录调用 `requireProjectWriter` 做全量权限预检，任一失败即返回 403。
- [ ] 1.3 在 `batchDelete` 中循环调用 `h.engine.DeleteRun(id)`，捕获「不存在」「状态不允许删除」等错误并计入 `skipped`，其余成功计入 `deleted`，最终返回 `{deleted, skipped}`。
- [ ] 1.4 运行 `go test ./internal/httpapi/...` 与 `go test ./internal/engine/...`，确认现有测试未因新增路由或方法签名变化而失败。

## 2. 前端多选模式与批量操作

- [ ] 2.1 在 `web/app.js` 的 `state` 中新增 `runSelectionMode`、`runSelection`、`runBulkDeleting`、`runBulkDeleteProgress`、`runBulkDeleteResult`。
- [ ] 2.2 在 `web/app/runs.js` 新增 `setRunSelectionMode(enabled)`、`runSelectionCheckbox(r)`、`runSelectAllCheckbox(label, showLabel)`、`renderRunBulkActions(visibleRuns)`、`bindRunSelection(visibleRuns)`、`deleteSelectedRuns()`，行为参考 `web/app/issue-bulk-delete.js`。
- [ ] 2.3 修改 `web/app/runs.js:runRowHTML`，在多选模式下于行首渲染复选框，并基于现有 `isDeletable` 逻辑禁用不可删除记录。
- [ ] 2.4 修改 `web/app/runs.js:renderRuns`，在渲染列表后调用 `bindRunSelection(pagedRuns.items)`，并在退出多选模式时清空选择。
- [ ] 2.5 修改 `web/index.html`，在 `.run-panel-head` 中加入「批量管理」入口按钮与 `#runBulkActions` 工具栏容器。

## 3. 样式调整

- [ ] 3.1 在 `web/product-v4.css` 中调整 `#runsView .run-row` 的 `grid-template-columns`，为首列复选框留出 28px 宽度，并保证主内容区仍可自适应收缩。
- [ ] 3.2 新增复选框列、批量工具栏、已选行高亮等样式，保持与需求列表批量删除风格一致。
- [ ] 3.3 在常见视口（≥1180px、860px–1180px、≤860px）下检查运行记录列表布局无错位。

## 4. 集成验证

- [ ] 4.1 编写后端单元测试：调用 `POST /api/runs/batch-delete`，验证正常批量删除、无权限整体 403、不存在/不可删除 ID 被跳过三种场景。
- [ ] 4.2 运行 `go test ./internal/httpapi/... ./internal/engine/... ./internal/repo/...`，确认新增与既有测试通过。
- [ ] 4.3 在浏览器中手动验证：进入运行记录页 → 点击「批量管理」→ 勾选可删除记录 → 全选当前页 → 点击批量删除 → 确认弹窗 → 删除成功并刷新列表。

## Workflow follow-up

- 在人工门禁与代码评审通过后，使用 `openspec archive` 归档本 Change。
