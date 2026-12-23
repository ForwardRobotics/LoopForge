# Tasks

## 1. 确认目标文件与函数清单

- [ ] 1.1 在仓库根目录执行 `test -f scripts/install-address.py` 和 `git diff --exit-code main -- scripts/install-address.py`，并用 Python AST 只读盘点全部函数；以文件存在、目标文件与基线一致，且清单恰含 `container_host`、`global_ipv4`、`metadata_public_ipv4`、`detect_public_ipv4`、`url_for`、`access_addresses`、`prepare_address` 及嵌套 `probe` 共 8 项作为完成标准。若目标已有其他改动，停止并审查，不覆盖现有工作。

## 2. 添加函数前置注释

- [ ] 2.1 仅在 `scripts/install-address.py` 的上述 8 个 `def` 紧邻前一行各新增一条准确、简洁的 Python 行注释，内容对照 `design.md` 的真实用途清单，`probe` 注释与其声明保持四个空格缩进；以逐函数源码审查确认 8 处用途、位置和缩进正确，且既有代码、注释、空行及 `access_addresses` 文档字符串均未改动作为完成标准。不得执行整文件格式化或修改其他文件。

## 3. 验证最小差异与脚本行为

- [ ] 3.1 执行并审查 `git diff --unified=0 -- scripts/install-address.py`、`git diff --check` 和 `git status --short --untracked-files=all`；以目标文件 diff 恰为 8 行新增注释、0 行删除，Git 空白检查无错误，且除本 Change 文档外没有其他产品文件变化作为完成标准。
- [ ] 3.2 执行 `python3 -m py_compile scripts/install-address.py` 并记录真实结果；以命令退出码为 0 作为完成标准，使用临时字节码缓存位置或仅清理本次生成的缓存，并再次检查仓库状态确认无 `__pycache__` 或 `.pyc` 验证残留。
- [ ] 3.3 执行现有定向测试 `python3 scripts/test-install.py AddressTests` 并记录真实结果；以该测试类全部通过作为完成标准。若失败，保留原始输出，在同一提交的干净基线上复现并列出差异，不修复无关问题，也不得以全量 `make test` 替代或扩大本次验收。
