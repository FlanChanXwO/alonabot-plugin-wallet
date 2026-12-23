# 参与开发

环境准备和常用命令见[开发与验证](docs/development.md)，新增功能的步骤见[扩展指南](docs/extending.md)。

## 修改代码

1. 从最新的 `main` 新建分支，例如 `feat/主题`、`fix/主题` 或 `docs/主题`，一个 PR 只解决一件事。
2. 按[架构](docs/architecture.md)放置代码。新功能新建自己的包，不要写进已有功能的文件。
3. 用户能感知的变化写进 `CHANGELOG.md` 顶部的 `## Unreleased`，指令和配置变化同步更新说明文档。
4. 运行 `sh scripts/check.sh`，通过后提交。

新增第三方依赖前，先在 PR 或 Issue 中说明为什么标准库和 SDK 不够用。

## 提交信息

标题使用 `type(scope): 摘要`，例如 `feat(command): 新增富豪榜`。

- `type` 可选 `feat`、`fix`、`refactor`、`perf`、`docs`、`test`、`build`、`ci`、`chore`。
- `scope` 是改动所在的模块，如 `command`、`ledger`、`service`，涉及整个仓库时用 `repo`。
- 不兼容的改动在冒号前加 `!`，并在正文另起一行写 `BREAKING CHANGE: 影响和升级方法`。

PR 标题使用同样的格式。运行 `sh scripts/setup.sh --hooks` 后，提交时会自动检查格式和标题。

## 配合 AI 工具开发

开发 AlonaBot 插件有两个公开技能，安装后 Claude Code、Codex 等工具会按同一套规范写代码。

| 技能 | 用途 |
| --- | --- |
| `alonabot-plugin` | SDK 用法、调试、打包和发布 |
| `alonabot-engineering` | 分包、解耦、注释、测试取舍和提交规范 |

Claude Code 中依次执行：

```text
/plugin marketplace add AlonaBot/skills
/plugin install alonabot-dev@alonabot-skills
```

Codex 和手动安装的步骤见 [AlonaBot/skills](https://github.com/AlonaBot/skills)。没有安装技能时，本仓库的文档也足够完成开发。
