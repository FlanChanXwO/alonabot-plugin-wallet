#!/bin/sh
# 打包可以安装的压缩包，产物在 bin/，默认只打包当前平台。
# 指定平台：sh scripts/package.sh --target windows/amd64 --target linux/amd64
set -eu
exec sh "$(dirname "$0")/alonabot.sh" pack . "$@"
