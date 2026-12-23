# Proposal

## Why

维护人员目前需要逐段阅读 `scripts/install-address.py` 的函数实现才能理解安装地址检测、校验和输出流程，缺少函数级导读增加了维护成本。本次变更通过准确、简洁的前置注释说明各函数用途，同时严格保持安装脚本既有行为。

## What Changes

- 在 `scripts/install-address.py` 中为 7 个顶层函数 `container_host`、`global_ipv4`、`metadata_public_ipv4`、`detect_public_ipv4`、`url_for`、`access_addresses`、`prepare_address` 分别添加紧邻 `def` 的 Python 行注释。
- 为 `detect_public_ipv4` 内部的嵌套函数 `probe` 添加同级缩进的前置注释，合计覆盖 8 个函数。
- 注释依据当前真实实现概括用途；`access_addresses` 既有函数内文档字符串及其他既有内容全部原样保留。
- 仅新增注释，不修改代码、函数签名、声明顺序、异常处理、输出或命令行行为，不包含破坏性变更。
- 使用目标文件差异审查、Git 空白检查、Python 语法检查及现有 `AddressTests` 定向测试验证，不要求全量回归。

## Goals

- 8 个函数的 `def` 前均有准确、简洁且位置正确的作用注释，嵌套函数不遗漏。
- 产品代码差异仅为目标文件新增的 8 行注释，所有原有代码、注释和文档字符串逐字不变。
- 脚本保持语法有效，相关地址检测与访问地址测试通过，且不产生遗留缓存或其他产品文件改动。

## Scope

- 实施阶段唯一允许修改的产品文件为 `scripts/install-address.py`。
- 覆盖当前文件中全部 7 个顶层函数和嵌套函数 `probe`，不扩展到其他安装脚本。
- 验证范围为目标文件 diff、`git diff --check`、`python3 -m py_compile scripts/install-address.py` 和 `python3 scripts/test-install.py AddressTests`。

## Non-goals

- 不重构或修复地址探测逻辑，不修改既有注释、文档字符串、导入、函数签名或命令行接口。
- 不修改其他产品代码或测试，不新增依赖、测试文件、版本号或替代目标文件。
- 不处理无关问题或既有失败，不将全量 `make test`、Go 测试或前端构建作为本次必要验收。
- 本方案设计节点不实施上述产品代码变更，只编写本 Change 文档。

## Capabilities

### New Capabilities

- `install-address-script-maintenance`: 约定安装地址脚本的函数作用注释覆盖、注释准确性，以及纯注释维护不得改变既有代码和运行行为的约束。

### Modified Capabilities

无；现有 `web-test-maintenance` 仅约束 `web/brand_test.go`，与本目标文件无关。

## Impact

- 受影响代码：预期仅 `scripts/install-address.py` 新增 8 行函数前置注释；当前目标文件已存在且与 `main` 基线一致。
- API 与系统：无影响，不改变函数签名、返回值、异常、环境变量、文件写入或命令行行为。
- 依赖与构建：不新增或升级依赖；定向 Python 检查不需要 `web/native-chat` 或其他 Go 嵌入资源，无需执行 `make build-chatbot`。
