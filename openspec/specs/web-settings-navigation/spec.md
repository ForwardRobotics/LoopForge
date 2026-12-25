# web-settings-navigation Specification

## Purpose

约束 LoopForge 前端设置侧边栏在"开放与平台"分类下新增占位导航项"测试导航"及其对应视图的行为，确保导航扩展遵循现有样式、视图注册与渲染约定。

## Requirements

### Requirement: 平台管理员导航分组中出现"测试导航"入口

`web/index.html` 中 `#platformNavGroup` 内的"平台管理"导航按钮之后 SHALL 新增一个 `data-view="testNav"` 的"测试导航"按钮。该按钮 MUST 使用与现有导航按钮一致的 `.nav` 类、图标尺寸和 Harness 图标风格，且其显隐仍由现有平台管理员判断逻辑通过 `#platformNavGroup` 统一控制。

#### Scenario: 平台管理员查看设置侧边栏

- **WHEN** 平台管理员展开设置侧边栏的"开放与平台"分类
- **THEN** "平台管理"按钮之后出现"测试导航"按钮
- **AND** "测试导航"按钮的样式、结构与相邻导航项一致

#### Scenario: 非平台管理员不看到导航入口

- **WHEN** 非平台管理员查看设置侧边栏
- **THEN** `#platformNavGroup` 保持隐藏，"测试导航"入口不可见
- **AND** 现有平台管理员显隐逻辑不被修改

### Requirement: "测试导航"拥有对应的占位视图容器

`web/index.html` 主内容区 SHALL 新增 `id="testNavView"` 的 `<section>` 视图容器，使用与 `platformView` 相同的 `view page-view` 类与 `page-heading` 结构，仅展示"测试导航"标题与占位描述文字，不包含交互元素。

#### Scenario: 切换到测试导航视图

- **WHEN** 用户点击"测试导航"导航按钮或直接进入 `#/testNav`
- **THEN** `testNavView` 获得 `active` 类并显示占位页面
- **AND** 页面标题显示"测试导航"
- **AND** 视图内容包含与现有设置页面一致的 `page-heading` 标题区

### Requirement: 测试导航视图完成应用级注册

`web/app.js` SHALL 将 `testNav` 注册为设置管理视图：在 `settingsManagementViews` 白名单中追加 `'testNav'`，在 `viewTitles()` 中补充 `testNav:'测试导航'` 映射，在 `switchView()` 中处理 `testNav` 视图的渲染触发，并在 `renderAll()` 中调用 `renderTestNav()`。

#### Scenario: 检查视图注册完整性

- **WHEN** 维护人员检查 `web/app.js` 的视图注册位置
- **THEN** `settingsManagementViews` 包含 `'testNav'`
- **AND** `viewTitles()` 返回 `testNav:'测试导航'`
- **AND** `switchView()` 在 `name==='testNav'` 时调用渲染函数
- **AND** `renderAll()` 调用 `renderTestNav()`

### Requirement: 测试导航占位渲染不引入交互与副作用

新增的 `renderTestNav()` 函数 SHALL 仅向 `testNavView` 的内容区注入静态占位标题和描述，MUST NOT 发起网络请求、修改全局状态或引入表单、按钮等交互元素。

#### Scenario: 审查占位渲染实现

- **WHEN** 维护人员查看 `renderTestNav()` 实现
- **THEN** 函数仅操作 `testNavView` 内容区 DOM
- **AND** 渲染内容仅为标题和描述文字
- **AND** 函数不调用 API、不修改 `state` 对象

### Requirement: 改动保持最小且不影响既有功能

本次变更 MUST 仅新增占位导航项与视图相关的代码，MUST NOT 删除、修改或重排现有导航按钮、现有视图容器、现有视图注册列表、现有渲染函数或权限判断逻辑，也 MUST NOT 改变除新增内容外的任何既有运行时行为。

#### Scenario: 对比修改前后的关键文件

- **WHEN** 维护人员比较 `web/index.html` 与 `web/app.js` 的修改前后差异
- **THEN** 差异仅包含新增的"测试导航"按钮、视图容器、视图注册与渲染函数
- **AND** 现有"平台管理"按钮及其视图保持原样
- **AND** `switchView()` 中现有视图分支的顺序与逻辑未被改动
