# 钱包插件开发入口

保存用户余额和流水，供其他 AlonaBot 插件发放和扣除虚拟货币。使用者说明见 [README](README.md)。

## 按任务查阅

| 任务 | 先读 | 修改位置 |
| --- | --- | --- |
| 了解代码如何分工 | [架构](docs/architecture.md) | |
| 新增聊天命令 | [扩展指南](docs/extending.md#新增命令) | `internal/command/` |
| 新增给其他插件用的接口 | [扩展指南](docs/extending.md#新增服务) | `wallet/`、`internal/service/` |
| 修改余额、流水或数据表 | [架构](docs/architecture.md#必须保持的约定) | `internal/ledger/` |
| 修改配置 | [扩展指南](docs/extending.md#新增配置) | `plugin_config_schema.json` |
| 准备环境、调试、发布 | [开发与验证](docs/development.md) | `scripts/` |
| 提交代码 | [参与开发](CONTRIBUTING.md) | |

编写插件时使用 `alonabot-plugin` 和 `alonabot-engineering` 技能，[安装方法](CONTRIBUTING.md#配合-ai-工具开发)。没有技能时按本仓库文档执行。

## 规则

1. SQL 只写在 `internal/ledger`，余额和流水必须在同一事务内更新。
2. `wallet` 包是其他插件引用的公开接口。已发布的字段、服务名和含义不能直接修改，需要变化时新增。
3. 命令和服务只读取参数、检查权限并回复，记账规则写在 `ledger`。
4. 每个包有包注释，导出的类型、函数和含义不明显的字段都要有注释，写清单位、零值和失败后的状态。
5. 注释、文档和回复用简体中文，日志和内部错误用英文。只提供中文，不添加 `i18n` 目录。
6. 接口、抽象和配置在真正出现第二种情况时再加。
7. 不写兜底分支、重试或上限来应对没有发生过的问题。错误用 `%w` 保留原因。

## 验证

改完运行 `sh scripts/check.sh`，它包含格式、依赖方向、静态检查、测试和插件检查。涉及并发或记账时再运行 `sh scripts/test.sh -race`。只改文档时检查链接即可。

提交、推送、开 PR 和发布需要仓库所有者明确同意。
