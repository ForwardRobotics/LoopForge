# Tasks

## 1. 实现静态导航入口及其契约测试

- [x] 1.1 在 `web/index.html` 的“待我确认”之后、业务导航结束之前新增唯一原生“测试”按钮，复用 `.rail-btn.nav`、`.rail-label` 和声明式 Harness `flask`，显式使用 `type="button"`、中文 `data-tooltip` 与 `aria-label`，且不得添加 `data-view`、路由、事件处理器或徽标；在 `web/i18n-en.js` 增加精确项 `"测试":"Test"`。通过这两处文件 diff 确认只有指定按钮和字典项变化，未新增 CSS、产品 JavaScript 或依赖。
- [x] 1.2 更新 `web/rail_sidebar_toggle_test.go` 的导航标签清单、`web/syntax_test.go` 的 `TestCodexStyleLeftMiniRailLayout` 结构断言，以及 `webtest/tests/i18n-navigation.test.mjs` 的英文断言，覆盖按钮唯一性、位置、图标、可访问名称、无 `data-view`、英文文字/提示/名称及既有导航保持；通过逐文件 diff 确认每个新增断言均对应 `specs/platform-navigation/spec.md` 的可观察场景，未删除或弱化既有断言。
- [x] 1.3 在 `web/native-chat/` 缺失时执行并单独记录 `make build-chatbot`，在 `webtest/node_modules/jsdom` 缺失时执行并记录 `npm --prefix webtest ci --include=dev --no-audit --no-fund`；以命令成功、所需嵌入资源和测试依赖实际存在为完成标准，并通过 `git status --short` 确认忽略的生成资源与依赖目录未混入产品 diff。资源准备失败时不得执行或宣称后续 Go 测试通过。
- [x] 1.4 执行 `gofmt -d web/rail_sidebar_toggle_test.go web/syntax_test.go`、`TMPDIR=/tmp GOCACHE=/tmp/agentflow-gocache go test ./web -run 'TestRailSidebarToggleSitsAboveSettings|TestCodexStyleLeftMiniRailLayout' -count=1` 和 `node --test webtest/tests/i18n-navigation.test.mjs`；以格式检查无输出且三条命令退出码均为 0 作为完成标准，记录真实结果，不用全量 `make test` 替代这些窄范围检查。

## 2. 完成相关回归与实际交互验收

- [x] 2.1 在相同嵌入资源准备完成后执行 `TMPDIR=/tmp GOCACHE=/tmp/agentflow-gocache go test ./web -count=1` 并记录真实结果；以相关 `web` 包测试通过为完成标准，新增失败必须阻塞，疑似既有失败须在同一提交的干净基线上完成相同 `make build-chatbot` 资源准备后复现并列出差异，不修复无关失败。
- [x] 2.2 使用实际浏览器按 AC-02 至 AC-05 验收：展开/收起导航，对比浅色、深色及跟随系统主题下默认、悬停、按下和焦点状态，切换中英文，使用 Tab、Enter、空格和鼠标激活新按钮，并检查既有入口、当前项高亮和审批徽标；以文字、提示和可访问名称语言正确、无布局跳动、当前视图/URL/业务数据不变、无测试请求或额外弹窗为完成标准，记录实际覆盖项及环境无法支持的未验证项，不得将未执行项目记为通过。
- [x] 2.3 执行 `git diff --check` 并审查最终 `git status --short` 与 `git diff`；以空白检查退出码为 0、除本 Change 文档外仅包含本需求所需源码和测试、无生成物或无关修改为完成标准。本任务不要求全量 `make test`，也不得删除或降低前述相关测试与浏览器验收。
