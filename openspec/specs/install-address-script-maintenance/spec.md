# install-address-script-maintenance Specification

## Purpose

该能力约束安装地址脚本的函数作用注释，使维护人员无需逐行阅读实现即可理解各函数职责，并确保此类文档性维护不会改动安装地址检测、校验、输出或配置写入行为。

## Requirements

### Requirement: 全部函数具有前置作用注释

`scripts/install-address.py` 的 7 个顶层函数及 `detect_public_ipv4` 内的嵌套函数 `probe` SHALL 分别在各自 `def` 前具有紧邻的 Python 行注释；嵌套函数注释 MUST 与其 `def` 保持相同缩进。

#### Scenario: 检查八个函数的注释覆盖

- **WHEN** 维护人员检查 `container_host`、`global_ipv4`、`metadata_public_ipv4`、`detect_public_ipv4`、`url_for`、`access_addresses`、`prepare_address` 和嵌套函数 `probe`
- **THEN** 每个 `def` 前均有说明该函数用途的新增行注释
- **AND** 注释紧邻对应声明且缩进正确，没有遗漏嵌套函数或将注释放到其他函数之前

#### Scenario: 保留已有函数内文档字符串

- **WHEN** 维护人员为 `access_addresses` 添加声明前注释
- **THEN** 其函数体内既有文档字符串逐字保留
- **AND** 新增注释位于 `def` 之前而不是替代或移动既有文档字符串

### Requirement: 注释准确反映函数真实用途

每个新增注释 SHALL 依据对应函数当前实现简洁概括用途，MUST NOT 只机械复述函数名，也 MUST NOT 描述实现中不存在的输入、输出、副作用或异常行为。

#### Scenario: 逐函数对照实现审查注释

- **WHEN** 维护人员将任一新增注释与其函数体进行对照
- **THEN** 注释准确概括该函数实际承担的检测、解析、请求、格式化、地址生成或配置准备职责
- **AND** 注释不含无法由当前实现确认的细节或与其他函数职责错配的描述

### Requirement: 既有代码与运行行为保持不变

本次维护 MUST 仅在目标文件新增 8 行函数前置注释，MUST NOT 修改、删除或重排任何既有代码、注释、文档字符串或其他产品文件，也 MUST NOT 改变函数接口和命令行行为。

#### Scenario: 审查最终产品代码差异

- **WHEN** 维护人员比较修改前后的目标文件并检查仓库状态
- **THEN** 目标文件差异恰为 8 行新增 Python 注释且没有删除行
- **AND** 所有函数名称、签名、缩进、函数体、声明顺序和既有内容保持不变，其他产品文件没有改动

#### Scenario: 执行语法与相关行为验证

- **WHEN** 维护人员执行 Python 语法检查、`AddressTests` 定向测试和 Git 空白检查
- **THEN** 语法检查及相关测试通过，差异检查无空白错误
- **AND** 验证产生的缓存已清理，未留下目标注释之外的运行时或产品文件变化
