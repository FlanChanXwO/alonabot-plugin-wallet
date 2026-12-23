# 开发与验证

## 准备环境

需要 Go（版本见 `go.mod`）。脚本使用 `sh`，Windows 上可以在 Git Bash 中运行。

```sh
sh scripts/setup.sh
```

它会下载依赖，并把与 SDK 同版本的 `alonabot` 放到 `.tools/`。加上 `--hooks` 还会启用提交前检查，需要先安装 [pre-commit](https://pre-commit.com)。

## 常用命令

| 命令 | 用途 |
| --- | --- |
| `sh scripts/dev.sh` | 在终端里和插件对话，改动代码后自动重新加载 |
| `sh scripts/check.sh` | 提交前的全部检查，与 CI 相同 |
| `sh scripts/test.sh -race` | 运行测试并检查并发问题 |
| `sh scripts/build.sh` | 构建当前平台的插件，放在 `bin/` |
| `sh scripts/package.sh` | 打包当前平台的安装包 |
| `sh scripts/alonabot.sh test .` | 离线加载插件，列出登记的命令和服务 |

`dev.sh` 后面可以加上其他插件的目录，一起调试扣款，例如 `sh scripts/dev.sh ../alonabot-plugin-pixiv`。

## 测试

`internal/ledger/ledger_test.go` 覆盖并发扣款、重启后重放、交易号冲突、溢出和余额不足。修改记账规则时更新它。只在本机使用的测试以 `_local_test.go` 结尾，Git 会忽略。

## 发布

1. 更新 `plugin.yaml` 的 `version`。
2. 把 `CHANGELOG.md` 顶部的 `## Unreleased` 改为 `## v版本号`。
3. 合并到 `main` 后，推送同名标签，例如 `v0.1.0`。

发布工作流会重新运行检查，核对标签与版本，打包五个平台并创建 GitHub Release。
