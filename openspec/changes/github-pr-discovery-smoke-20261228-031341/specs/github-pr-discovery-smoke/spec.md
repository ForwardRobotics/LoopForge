# Spec Delta

## Purpose

定义 GitHub OpenSpec PR 只读巡检的烟雾测试行为，验证规格发现和文档校验链路，不要求任何业务代码实现。

## ADDED Requirements

### Requirement: 巡检器识别符合规则的规格 PR

巡检器 SHALL 从目标仓库的开放 PR 中识别标题以配置前缀 `op` 开头、目标分支为 `main` 且不是 Draft 的同仓库 PR，并记录准确的 PR HEAD SHA。

#### Scenario: 发现烟雾测试 PR

- **WHEN** 巡检器读取到符合上述规则的烟雾测试 PR
- **THEN** 巡检结果包含该 PR 的编号、URL、Change ID 和完整 HEAD SHA
- **AND** 巡检器不依赖任何开发者本地分支

### Requirement: 巡检器读取并严格校验 OpenSpec 文档

巡检器 SHALL 按 PR HEAD 读取 Change 的 proposal、design、tasks 和至少一个 specs Delta，并使用官方 OpenSpec CLI 执行严格校验。

#### Scenario: 完整文档通过严格校验

- **WHEN** 测试 PR 包含完整的 Change 文档和合法的 specs Delta
- **THEN** 官方 `openspec validate --strict --no-interactive` 校验成功
- **AND** 巡检报告将该 PR 标记为严格校验通过

### Requirement: 烟雾测试不触发代码交付

巡检器 MUST NOT 因为发现或校验通过本测试 PR 而启动代码实现、推送业务代码、更新主规格或创建代码实现 PR。

#### Scenario: 巡检流程结束

- **WHEN** 测试 PR 的严格校验完成
- **THEN** 流程仅生成机器可读结果和人工可读报告
- **AND** GitHub 写操作数量保持为零
