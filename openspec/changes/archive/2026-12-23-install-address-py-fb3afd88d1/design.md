# Design

## Context

需求动机见 `proposal.md` 的 Why，行为契约见 `specs/install-address-script-maintenance/spec.md`。当前分支中的 `scripts/install-address.py` 与 `main` 基线一致，抽象语法树盘点确认共有 7 个顶层函数和 1 个嵌套函数。除 `access_addresses` 已有函数内文档字符串外，各 `def` 前均没有函数作用注释；该文档字符串不属于声明前注释，仍需补充且必须原样保留。

已检查 `README.md`、`Makefile`、目标脚本、现有 `scripts/test-install.py` 及仓库 `go:embed` 声明。目标文件是纯 Python 脚本，`AddressTests` 直接导入该脚本并使用标准库 mock，不依赖 Go 编译、`web/native-chat` 或其他生成资源。因此本次只需 Python 与 Git 检查，不执行 `make build-chatbot`，也不以全量 `make test` 扩大验收范围。

## Goals / Non-Goals

**Goals:**

- 用最小、可审阅的 8 行注释差异覆盖全部函数，并准确反映当前实现。
- 保证嵌套函数 `probe` 的注释位置与缩进正确，保留所有既有内容。
- 通过文件级差异检查、语法检查和直接相关测试证明行为未变。

**Non-Goals:**

- 不引入 docstring 迁移、类型标注、格式化写回、重构或新测试文件。
- 不改变地址探测并发、网络请求、URL 校验、文件写入或命令行行为。
- 不处理无关测试、构建资源或基线问题。

## Decisions

### 按真实实现建立固定注释清单

实施时逐一核对以下用途，不根据函数名猜测或添加实现中不存在的细节：

- `container_host`：通过容器标记文件及 `/proc/1/cgroup` 判断脚本是否运行在容器内，读取失败时返回否。
- `global_ipv4`：解析输入文本，仅返回规范化后的全局 IPv4 地址，其余输入返回空字符串。
- `metadata_public_ipv4`：绕过代理请求云厂商元数据地址，按需获取 AWS 令牌，并校验响应中的全局 IPv4。
- `detect_public_ipv4`：并发探测配置的元数据服务，在总超时内返回首个有效公网 IPv4，否则返回空字符串。
- 嵌套 `probe`：探测单个元数据端点，将有效结果或空字符串写入队列，并捕获探测异常以避免调用方等待缺失结果。
- `url_for`：按主机和端口生成 HTTP URL，并为包含冒号的 IPv6 主机添加方括号。
- `access_addresses`：根据显式公网 URL、绑定地址、容器环境和本机地址生成可访问地址及提示，同时执行既有 URL 校验。
- `prepare_address`：复用地址校验，并在设置公网 URL 时更新 `.env` 中对应配置。

相比实施时自由发挥，固定清单能直接用于覆盖审查，降低遗漏 `probe`、职责错配和夸大行为的风险。

### 每个 `def` 前仅插入一行 Python 注释

在 8 个 `def` 的紧邻前一行添加以 `#` 开头的简洁注释，顶层函数不缩进，嵌套 `probe` 使用四个空格与其声明对齐。保留声明周围既有空行，不移动或改写任何已有注释；尤其保留 `detect_public_ipv4` 中关于守护线程的原有说明及 `access_addresses` 的函数内文档字符串。

不采用批量替换、整文件重写或自动格式化。相比多行注释或把函数内文档字符串移到声明前，单行最小插入同时满足用户的位置要求和“只能添加注释”的边界，并使 diff 可机械核验为 8 行新增、0 行删除。

### 采用定向验证而非全量回归

先审查目标文件 diff，再执行 `git diff --check` 和 `python3 -m py_compile scripts/install-address.py`。语法检查使用临时字节码缓存位置，或在检查后仅清理本次生成的缓存，最终仓库状态不得包含缓存产物。

随后执行现有 `python3 scripts/test-install.py AddressTests`。该测试类直接覆盖公网地址校验、URL 格式化、容器分支、元数据响应过滤和公网探测超时，比全量安装测试或全仓 Go 回归更贴合本次单文件注释修改。相关测试必须通过；若失败，保留真实输出，并在同一提交的干净基线上复现以区分基线或环境问题，不擅自修复无关问题。

## Module and Interface Impact

- 仅影响 `scripts/install-address.py` 的注释文本，不修改安装器其他脚本或测试。
- 不改变任何函数名称、参数、默认值、返回值、异常、导入、全局常量或嵌套函数闭包。
- 不改变 `LOOPFORGE_BIND`、`LOOPFORGE_PUBLIC_URL`、`.env` 处理、元数据请求或命令行输出。
- 不新增 Python 包、系统工具或生成资源依赖。

## Compatibility

本次改动完全向后兼容，Python 注释不参与运行，不涉及 API、数据、配置或部署迁移。回滚只需删除本次新增的 8 行注释，不得同时调整任何既有内容。

## Risks / Trade-offs

- [遗漏嵌套函数或注释缩进错误] → 以 8 个函数的固定清单逐项核对，并检查 `probe` 的注释与 `def` 同级缩进。
- [注释与真实行为不符] → 按上述实现清单逐条审查，不机械复述名称，不描述未实现的细节。
- [编辑工具意外改动代码或既有注释] → 仅做最小插入，不执行格式化写回；最终 diff 必须为 8 行新增、0 行删除。
- [语法检查遗留 `__pycache__`] → 使用临时缓存位置或清理本次生成物，并通过完整仓库状态确认无遗留。
- [相关测试受既有环境或基线问题影响] → 保存原始命令和输出，在同一提交的干净基线上复现并列出差异；相关测试未通过前不得宣称验收完成。
- [验收范围不成比例] → 仅执行目标文件检查与 `AddressTests`，不增加全量构建、全仓测试或无关修复。

## Migration Plan

无部署、配置或数据迁移。实施顺序为“确认基线与函数清单—插入 8 行注释—审查 diff—语法与定向测试—清理缓存”。任何差异超出新增注释时先撤回该超额改动，再继续验证。

## Validation

1. 使用 `test -f scripts/install-address.py`、`git diff --exit-code main -- scripts/install-address.py` 和只读 AST 盘点确认目标与基线前提；若目标已被其他改动修改，停止并审查，不覆盖现有工作。
2. 对照固定清单检查 8 处注释的内容、位置和缩进，确认既有文档字符串与注释未变。
3. 执行 `git diff --unified=0 -- scripts/install-address.py`、`git diff --check` 和 `git status --short --untracked-files=all`；目标 diff 必须只有 8 行新增注释，除本 Change 文档外不得有其他产品文件变化或验证残留。
4. 执行 `python3 -m py_compile scripts/install-address.py` 并记录真实结果，清理本次生成的缓存。
5. 执行 `python3 scripts/test-install.py AddressTests` 并记录真实结果；该定向测试必须通过，不以全量 `make test` 替代或扩大本次验收。
