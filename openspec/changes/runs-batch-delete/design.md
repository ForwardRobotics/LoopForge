# Design

## Context

运行记录页面当前仅支持逐条删除。单条删除由 `web/app/runs.js:deleteRun` 调用 `DELETE /api/runs/:id`，后端在 `internal/httpapi/runs.go:run` 中分派给 `Engine.DeleteRun`，最终由 `internal/repo/runs.go:DeleteRun` 在事务内加行锁并级联清理子资源。删除条件在前后端各有一处校验：前端 `web/app/runs.js:runRowHTML` 中 `isDeletable = r.status !== 'queued' && (!['running','waiting'].includes(r.status) || isPaused)`；后端 `internal/engine/workspace_cleanup.go:DeleteRun` 与 `internal/repo/runs.go:DeleteRun` 拒绝 `running` / `waiting` / `queued`。

权限校验由 `internal/httpapi/project_write_access.go:runWriteGuard` 统一对 `DELETE /api/runs/:id` 等运行写操作生效，按单条运行记录所属项目校验 `requireProjectWriter`。

需求列表已实现类似的批量删除能力（`web/app/issue-bulk-delete.js`），其模式（多选状态、工具栏、循环调用单删接口、部分成功反馈）可直接复用。

## Goals / Non-Goals

**Goals:**
- 在运行记录页面提供与现有需求批量删除一致的多选删除体验。
- 后端新增批量删除端点，复用现有 `Engine.DeleteRun` 的权限、状态校验与级联清理。
- 批量删除允许部分成功，对不存在或不可删除 ID 静默跳过，对无权限 ID 整体拒绝。

**Non-Goals:**
- 不修改 `RunsRepo.DeleteRun` 的单条实现。
- 不新增数据库表、字段或迁移脚本。
- 不引入运行状态的批量变更（如批量暂停/恢复）。
- 不改动运行详情页的单条删除路径。

## Decisions

### 1. 批量删除后端循环调用 `Engine.DeleteRun`
- **Rationale**: 现有 `Engine.DeleteRun` 已包含运行状态检查、workspace/sandbox/preview 清理、任务终态 settlement、Repo 级联删除。循环调用可 100% 复用这些行为，避免在批量路径中重写清理逻辑。
- **Alternative**: 在 Repo 层写一条批量 SQL 删除。Rejected：会绕过引擎层的 workspace 清理与任务 settlement，导致资源泄漏。

### 2. 权限校验采用「全有或全无」策略
- **Rationale**: 批量操作如果部分无权限，用户体验较差且难以在 UI 中提前标识哪一条无权限。后端在循环删除前先遍历所有 ID 校验写权限，只要有一条无权限即返回 403，不执行任何删除。
- **Alternative**: 逐条校验并跳过无权限项，返回部分成功。Rejected：与现有 `runWriteGuard` 的 403 行为一致，且前端难以处理混合权限场景。

### 3. 不存在/不可删除 ID 静默跳过
- **Rationale**: 列表在删除过程中可能被其他会话刷新（例如某条记录已被删除或状态变化）。静默跳过可避免 transient 状态导致整个批量请求失败，同时返回 `skipped` 计数让用户知情。
- **Alternative**: 任意一条不存在或不可删除即返回 400。Rejected：会降低批量操作的鲁棒性，用户需要反复重试。

### 4. 前端复用 `issue-bulk-delete.js` 的交互模式
- **Rationale**: 保持产品内批量操作体验一致，减少设计与实现成本。模式包括：顶部「批量管理」入口、工具栏全选/清空/删除、行内复选框禁用不可删除项、`afConfirm` 确认、`toast` 反馈。
- **Alternative**: 在每条记录的操作菜单中加入批量选择入口。Rejected：不如顶部入口直观，且与需求列表模式不一致。

### 5. CSS grid 首列由图标改为复选框，图标列后移
- **Rationale**: `.run-row` 当前 `grid-template-columns: 28px minmax(0,1fr) 104px 148px 64px 64px`，首列 28px 为 `run-glyph`。新增复选框需要同等宽度占位，因此将首列改为复选框，原图标列并入主内容区左侧或后移一列。
- **Alternative**: 将复选框叠加在图标上。Rejected：会遮挡视觉标识并降低可点击区域。

## Risks / Trade-offs

- **[Risk] 批量删除大量记录时请求耗时较长** → 前端按钮显示加载态；后端为同步接口，若单次删除数量过大可能导致超时。Mitigation：先支持当前页（最多 20 条）全选，避免单次请求过大。
- **[Risk] 删除过程中状态变化导致跳过计数不准确** → `Engine.DeleteRun` 在事务内再次加锁检查状态，跳过 transient 状态变化是预期行为。
- **[Risk] 跨页选择逻辑与需求列表不一致** → 当前运行记录分页使用 `paginateList`，批量选择仅作用于当前页，与需求列表「可跨页选择」不同。本设计明确仅支持当前页全选，避免状态同步复杂性。
- **[Risk] 复用 `issue-bulk-delete.js` 模式引入差异** → 运行记录的可删除条件与需求不同，需在 `runRowHTML` 中单独计算 `isDeletable` 作为复选框禁用依据，避免直接复用需求判断函数。

## Migration Plan

无需数据迁移或部署脚本。本变更为纯 API 与前端交互增强，向后兼容：
- 现有 `DELETE /api/runs/:id` 保持不变。
- 新增 `POST /api/runs/batch-delete` 端点。
- 前端仅在进入多选模式时才展示复选框与工具栏，不影响默认视图。

## Open Questions

无。
