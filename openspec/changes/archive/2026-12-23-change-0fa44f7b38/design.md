# Design

## Context

需求动机与范围见 `proposal.md`，行为契约见 `specs/platform-navigation/spec.md`。当前全局业务导航定义在 `web/index.html` 的 `#platformRail .rail-nav`，四个业务按钮复用 `.rail-btn.nav`、`.rail-label`、`data-tooltip` 和 `aria-label`。`web/product-v4.css` 已统一控制 44px 图标按钮、展开后的 240px 导航及“图标 + 文字”布局，明暗主题沿用现有变量，无需为新入口建立样式分支。

现有事件绑定提供了实现静态入口的安全边界：`web/app.js` 的 `bind()` 只为 `.nav[data-view]` 安装导航处理器，当前项高亮同样只遍历 `.nav[data-view]`。`web/app/harness-motion.js` 已定义 `flask`，其初始化会替换带 `data-view` 的导航图标，但随后 `hydrate(document)` 会填充所有仍为空的 `svg.agent-icon[data-icon]`。因此新按钮只要不携带 `data-view`，就能保留 `flask`，且不会获得路由处理器或选中态。

英文界面由 `web/i18n.js` 使用 `web/i18n-en.js` 的中文到英文字典改写文本及 `aria-label`、`data-tooltip` 等属性；当前字典没有精确项 `"测试":"Test"`。原始输入没有可读取截图，按已定型需求将目标解释为 `#platformRail`，并将点击后的业务动作明确排除，而不是虚构一个页面或提示。

`web/embed.go` 包含 `all:native-chat`。当 `web/native-chat/` 缺失时，任何 `go test ./web` 前都必须先执行仓库现有 `make build-chatbot`，基线对照也必须进行相同资源准备。

## Goals / Non-Goals

**Goals:**

- 以现有模板、样式、图标、折叠和国际化机制完成最小增量，不增加产品 JavaScript 分支或 CSS 特化规则。
- 通过 HTML 属性和现有选择器边界保证按钮可访问、可翻译且激活无业务副作用。
- 用结构测试、国际化测试、相关包测试和实际浏览器检查共同覆盖需求，不把全量回归扩大为必要门槛。

**Non-Goals:**

- 不为静态按钮设计目标页面、路由参数、命令、API 或测试执行状态机。
- 不新增按钮 ID、独立样式类、图标素材、事件监听器或依赖来完成本需求。
- 不顺带调整既有导航的视觉缺陷、键盘顺序以外的交互、React 会话侧栏或无关测试。

## Decisions

### 复用现有业务按钮模板并放在业务导航末尾

在“待我确认”按钮结束后、`</nav>` 前插入一个原生 `<button type="button" class="rail-btn nav">`。按钮使用 `data-tooltip="测试"`、`aria-label="测试"`、空的 `svg.agent-icon.harness-icon[data-icon="flask"]` 和 `<span class="rail-label">测试</span>`；SVG 沿用相邻按钮的尺寸、`data-icon-motion="idle"`、`aria-hidden="true"` 与 `focusable="false"`。

`type="button"` 明确排除表单提交语义；空 SVG 由现有 `hydrate(document)` 填充官方 `flask` 图形。`.rail-btn` 与 `.rail-label` 使默认、悬停、按下、主题和展开/收起表现自然继承，故不修改 `product-v4.css` 或 Harness 样式。相比复制内联 SVG，声明式图标避免重复图形定义；相比新增专用类或行内样式，复用模板可消除尺寸和状态不一致的风险。

### 通过省略 `data-view` 保持静态且无选中态

新按钮 MUST NOT 携带 `data-view`、`data-nav-match`、路由链接、`onclick` 或测试业务数据属性，也不新增事件处理器。现有 `bind()` 和当前项高亮选择器因此不会处理它，鼠标及键盘原生激活均没有业务回调。保留 `.nav` 类只为继承既有导航外观，不代表可路由能力。

不采用空 `data-view`、指向不存在视图、禁用按钮或点击后显示“尚未实现”：空路由可能触发无效视图，禁用会破坏需求的 Tab 与激活语义，额外提示会扩大产品行为。静态可聚焦按钮是本次明确但有限的交互取舍，后续若补充真实动作，应先变更能力规格。

### 只增加精确国际化字典项

在 `web/i18n-en.js` 增加 `"测试":"Test"`，不为按钮另写语言切换代码。现有翻译层会同时处理 `.rail-label` 文本、`aria-label` 和 `data-tooltip`，中文模式保持模板原文。采用精确字典项可让现有无中文残留测试自动覆盖新入口，也避免在三处属性分别维护英文导致不一致。

### 在现有测试中增加窄范围契约断言

更新 `web/rail_sidebar_toggle_test.go` 的展开标签清单，并在 `web/syntax_test.go` 的 `TestCodexStyleLeftMiniRailLayout` 中限定业务导航片段，断言以下结构：仅一个“测试”按钮；位于“待我确认”之后且仍在 `.rail-bottom` 之前；包含 `flask`、中文提示和可访问名称；不包含 `data-view`。同时保留既有入口、审批徽标和折叠行为断言。

更新 `webtest/tests/i18n-navigation.test.mjs`，直接定位不含 `data-view` 的“测试”按钮并断言英文文字、`aria-label` 和 `data-tooltip` 均为 `Test`；现有导航无中文残留断言继续作为回归保护。优先扩展现有测试而非创建宽泛的新测试套件，避免重复加载页面和扩大维护面。

### 将构建前提与测试结论分开

当 `web/native-chat/` 缺失时，单独执行并记录 `make build-chatbot`；若 `webtest` 的 `jsdom` 依赖缺失，按 `webtest/package.json` 锁定的依赖使用仓库现有 `npm --prefix webtest ci --include=dev --no-audit --no-fund` 方式准备。只有资源准备成功后才执行 Go 测试结论判定。`web/native-chat/`、`node_modules/` 等生成物遵循现有 Git 忽略规则，不强制加入产品 diff。

## Module and Interface Impact

- `web/index.html`：仅新增一个静态业务导航按钮，不新增视图、表单、路由节点或全局 ID。
- `web/i18n-en.js`：仅新增“测试”到 `Test` 的精确翻译项。
- `web/app.js`、`web/app/harness-motion.js`、`web/product-v4.css`：复用现有行为，不预期修改。
- `web/rail_sidebar_toggle_test.go`、`web/syntax_test.go`、`webtest/tests/i18n-navigation.test.mjs`：增加本次入口及国际化契约断言。
- HTTP API、数据库、权限、配置、公开 JavaScript 接口和依赖版本均不变。

## Compatibility

本变更是全局导航的纯增量 UI 变化，不涉及数据或协议迁移。既有路由和当前项状态保持不变；唯一预期的兼容性差异是 Tab 顺序在“待我确认”后增加一个可聚焦按钮。部署沿用现有前端资源构建与嵌入流程，回滚只需移除该按钮、字典项和对应测试断言，不需要回滚数据或适配客户端。

## Risks / Trade-offs

- [没有截图且未定义点击动作，入口位置或静态行为可能不同于用户未表达的预期] → 以已定型需求中的 `#platformRail`、指定位置和无副作用契约为唯一范围；人工重点审批这一解释，新增真实动作必须先更新需求与规格。
- [可聚焦但无业务动作的按钮可能造成可发现性困惑] → 本次明确接受静态入口的有限价值，不用虚构页面、禁用态或提示掩盖；在人工验收中确认该取舍。
- [误加 `data-view` 或通用事件监听导致无效路由、选中态或请求] → 省略路由属性并在结构测试和浏览器激活检查中验证当前视图、URL、网络与数据不变。
- [只翻译可见文字而遗漏提示或可访问名称] → 使用同一精确字典项，并在英文 jsdom 测试和浏览器检查中分别验证三处值。
- [复制图标或新增样式造成视觉漂移] → 使用声明式 `flask` 和既有类，不做 CSS 特化；浏览器对比相邻按钮的各交互状态和主题。
- [缺少 `all:native-chat` 资源导致 Go 编译失败] → 测试前执行并记录 `make build-chatbot`；若需基线归因，基线执行同样资源准备，不能把缺资源误判为代码回归。
- [Node.js、依赖安装或既有测试失败阻断验证] → 保留真实错误，相关新增失败必须阻塞；既有失败需在同一提交干净基线上复现并列出差异，不修复无关问题，不伪造通过结论。
- [Unix socket 临时路径过长] → Go 测试使用 `TMPDIR=/tmp`；本次不要求高并发全量回归，不预设降并发复核。

## Validation

1. 对修改的 Go 测试执行 `gofmt -d`，要求无格式差异；运行导航结构窄范围 Go 测试和 `node --test webtest/tests/i18n-navigation.test.mjs`，验证新增契约。
2. 在嵌入资源准备完成后执行 `TMPDIR=/tmp GOCACHE=/tmp/agentflow-gocache go test ./web -count=1`，相关测试必须通过；若出现失败，记录真实结果并按上述同条件基线策略归因。
3. 在实际浏览器中检查收起/展开、浅色/深色/跟随系统主题、中英文切换、Tab/Enter/空格和鼠标激活；对比相邻按钮各状态，记录当前视图、URL 与网络无变化，以及实际覆盖范围和未验证项。
4. 执行 `git diff --check` 并检查最终 diff，确认除本 Change 文档外只包含本需求所需源码与测试，不包含生成资源、依赖目录或无关改动。

本变更仅涉及一个静态导航入口、一个字典项和窄范围测试，不修改共享构建、核心调度或公共依赖，因此不要求全量 `make test`。
