# Proposal

## Why

为了验证 LoopForge 前端设置区域侧边导航的扩展能力，需要在现有"开放与平台"分类下新增一个占位导航项"测试导航"，并为其提供对应的占位页面，以便后续在该视图下迭代功能而不影响现有导航结构。

## What Changes

- 在 `web/index.html` 的 `#platformNavGroup` 内，"平台管理"导航按钮之后新增"测试导航"按钮，使用与现有导航一致的 `nav` 样式与 Harness 图标风格。
- 在 `web/index.html` 主内容区新增 `testNavView` 视图容器，复用 `page-view` 与 `page-heading` 样式，仅展示标题与描述占位内容。
- 在 `web/app.js` 中：
  - 将 `'testNav'` 追加到 `settingsManagementViews` 白名单；
  - 在 `viewTitles()` 中补充 `testNav:'测试导航'` 标题映射；
  - 在 `switchView()` 中新增 `testNav` 视图的渲染触发；
  - 在 `renderAll()` 中新增 `renderTestNav()` 调用；
  - 新增 `renderTestNav()` 函数，负责渲染占位内容。
- 不修改后端 API、路由权限或平台管理员显隐逻辑；`#platformNavGroup` 仍由现有 `renderPlatformNav()` 统一控制。

## Capabilities

### New Capabilities

- `web-settings-navigation`: 约束 LoopForge 前端设置侧边栏在"开放与平台"分类下新增占位导航项及其对应视图的行为，包括导航按钮样式、视图容器结构、视图注册与占位渲染。

### Modified Capabilities

无。

## Impact

- 受影响代码：仅 `web/index.html` 与 `web/app.js` 两个前端文件。
- API 与系统：无影响，不新增后端接口或权限规则。
- 依赖与构建：不新增依赖、不修改构建配置；复用现有 `page-view` 与 `page-heading` 样式。
