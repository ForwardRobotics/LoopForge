# Design

## Context

LoopForge 前端采用单页应用结构：设置侧边栏通过 `web/index.html` 声明导航按钮，主内容区声明视图容器；`web/app.js` 负责视图注册、切换与渲染。现有"开放与平台"分类下的"平台管理"按钮被包裹在 `#platformNavGroup` 内，其显隐由 `renderPlatformNav()` 根据平台管理员身份统一控制。本次需求是在该分组内新增一个占位导航项"测试导航"及其对应占位视图，以验证导航扩展能力。动机与范围见 `proposal.md`。

## Goals / Non-Goals

**Goals:**

- 在"开放与平台"分类下新增"测试导航"入口，样式与现有导航完全一致。
- 提供对应的占位视图 `testNavView`，使用现有 `page-view` 与 `page-heading` 样式。
- 完成 `testNav` 在设置管理视图中的注册与渲染集成。
- 保持改动最小，仅修改 `web/index.html` 与 `web/app.js` 两个文件。

**Non-Goals:**

- 不修改后端 API、路由处理或权限判断逻辑。
- 不新增 CSS 文件或自定义样式类。
- 不为占位视图添加数据加载、表单或交互元素。
- 不调整现有导航分组、入口顺序（除在"平台管理"后追加一项外）或现有视图的渲染行为。

## Decisions

### 在 `#platformNavGroup` 内追加导航按钮

将"测试导航"按钮直接放在"平台管理"按钮之后、仍在 `#platformNavGroup` 容器内。这样可复用现有平台管理员显隐控制，无需新增权限分支或独立分组。

- **替代方案**：在 `#platformNavGroup` 外新增独立按钮并自行控制显隐。该方案会引入与平台管理员判断重复的显隐逻辑，增加维护成本，因此不采用。

### 使用 `compass` 图标并保持 Harness 风格

新按钮使用与现有按钮一致的 Harness SVG 图标风格，选用 `compass` 图标作为占位标识。该图标语义与"导航/探索"相近，且与现有 `gate`、`key` 等图标同属线性描边风格。

- **风险**：仓库中 `agent-icon` 的图标集合是否包含 `compass` 未在分析阶段逐一校验。若预置集合不存在该图标，实施时应替换为现有可用图标（如 `map`、`layout` 等），或按 `design.md` 设计参考补充 SVG；图标选择不改变需求行为。

### 复用 `platformView` 的视图结构

`testNavView` 采用与 `platformView` 相同的 `view page-view` 类和 `page-heading` 内部结构，仅替换 eyebrow、标题与描述文字。这样可确保视觉与现有设置页面完全一致，且无需新增样式。

### 视图注册集中在现有约定位置

`settingsManagementViews`、`viewTitles()`、`switchView()` 与 `renderAll()` 均按现有模式追加 `testNav` 分支。这种集中式注册与相邻视图保持一致，便于后续在 `testNav` 下迭代真实功能。

## Risks / Trade-offs

- [图标预置缺失] → 实施时若 `compass` 图标不可用，替换为仓库已有同类图标；该替换不改变页面结构与行为。
- [误改现有视图注册顺序] → 实施时仅做追加操作，不调整已有数组元素顺序；通过 `git diff` 复核差异范围。
- [占位视图被当作正式功能上线] → 在 `page-heading` 描述中明确标注占位性质，并在 `renderTestNav()` 中保持无状态、无请求。
- [前端测试覆盖率下降] → 由于本次为纯占位页面且无交互，当前阶段不新增测试；后续功能迭代时再补充对应 `webtest` 用例。

## Migration Plan

无数据迁移或部署步骤。回滚时移除 `web/index.html` 与 `web/app.js` 中新增的"测试导航"相关代码即可。

## Validation

1. 浏览器访问设置页面，确认"开放与平台"分类下"平台管理"后出现"测试导航"。
2. 点击"测试导航"，确认切换到占位页面并显示"测试导航"标题。
3. 检查页面样式与"平台管理"一致，浏览器控制台无报错。
4. 确认非平台管理员账户仍不显示"测试导航"入口。
