# Tasks

## 1. 新增"测试导航"入口与视图容器

- [ ] 1.1 在 `web/index.html` 的 `#platformNavGroup` 内，"平台管理"按钮之后新增 `data-view="testNav"` 的"测试导航"导航按钮，并使用与现有按钮一致的 `.nav` 类、Harness SVG 图标风格和图标尺寸；完成后检查该按钮与相邻"平台管理"按钮的 HTML 结构一致。
- [ ] 1.2 在 `web/index.html` 主内容区 `platformView` 附近新增 `id="testNavView"` 的 `<section>`，使用 `view page-view` 类与 `page-heading` 结构，仅包含"测试导航"标题和占位描述文字；完成后通过浏览器开发者工具确认该视图容器存在且与 `platformView` 结构一致。

## 2. 注册"测试导航"视图并添加渲染函数

- [ ] 2.1 在 `web/app.js` 的 `settingsManagementViews` 数组末尾追加 `'testNav'`，并在 `viewTitles()` 中补充 `testNav:'测试导航'`；完成后在控制台执行 `settingsManagementViews.includes('testNav')` 和 `viewTitles().testNav === '测试导航'` 验证注册成功。
- [ ] 2.2 在 `web/app.js` 的 `switchView()` 函数中新增 `if(name==='testNav')renderTestNav();` 分支，并在 `renderAll()` 函数末尾新增 `renderTestNav()` 调用；完成后确认直接访问 `#/testNav` 时占位页面可见。
- [ ] 2.3 在 `web/app.js` 中新增 `renderTestNav()` 函数，仅向 `testNavView` 的内容区注入静态标题和描述，不调用 API、不修改 `state`、不引入交互元素；完成后审查函数体确认无副作用。

## 3. 验证与清理

- [ ] 3.1 使用 `git diff -- web/index.html web/app.js` 检查产品代码差异，确认仅新增"测试导航"相关代码，未删除、修改或重排现有导航、视图或逻辑。
- [ ] 3.2 在浏览器中以平台管理员身份打开设置页面，确认"开放与平台"下出现"测试导航"，点击后显示占位页面且控制台无报错。
- [ ] 3.3 确认非平台管理员账户下 `#platformNavGroup` 仍隐藏，"测试导航"入口不可见。
