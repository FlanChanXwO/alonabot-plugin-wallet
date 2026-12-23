#!/bin/sh
# 运行本插件，改动代码后自动重新加载，数据保存在 data/。
# 可以在后面加上其他插件的目录一起运行，例如 sh scripts/dev.sh ../alonabot-plugin-wallet
set -eu
exec sh "$(dirname "$0")/alonabot.sh" run . "$@" --data-dir ./data
