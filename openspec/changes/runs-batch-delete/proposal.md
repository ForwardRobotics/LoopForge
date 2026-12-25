# Proposal

## Why

运行记录列表目前仅支持逐条删除。当用户需要清理大量已完成、已取消或失败的运行记录时，必须逐一点击删除并确认，操作繁琐且效率低下。本变更在「运行记录」页面引入批量多选删除能力，使用户能够一次勾选多条非活跃记录并统一清理，降低重复操作成本。

## What Changes

- 后端新增 `POST /api/runs/batch-delete` 接口，接收运行 ID 列表并按条调用现有删除逻辑。
- 前端运行记录列表新增「批量管理」入口，点击后进入多选模式。
- 每行运行记录左侧新增复选框；不可删除的运行（进行中、排队中、未暂停的待确认）其复选框禁用。
- 列表顶部新增批量操作工具栏，支持全选当前页、取消全选、清空选择、批量删除、退出多选模式。
- 调整运行记录行 grid 列宽与样式，为复选框列留出空间。
- 复用现有 `afConfirm` 确认弹窗与 `toast` 反馈；删除成功后自动刷新列表并清空选择。

## Capabilities

### New Capabilities

- `runs`: 运行记录管理，包括运行记录的查询、单条删除与批量删除。本次新增批量删除行为。

### Modified Capabilities

- 无现有 spec 需要修改。

## Impact

- 后端：`internal/httpapi/runs.go` 新增批量删除 handler 分支；`internal/httpapi/server.go` 新增路由。
- 前端：`web/app/runs.js` 新增多选状态与批量删除逻辑；`web/index.html` 新增批量管理入口与工具栏容器；`web/product-v4.css` 调整行布局与工具栏样式。
- 权限：复用现有 `runWriteGuard` / `requireProjectWriter`，按单条运行记录所属项目进行写权限校验。
