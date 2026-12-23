#!/bin/sh
# 为当前平台构建插件，产物在 bin/。
set -eu
exec sh "$(dirname "$0")/alonabot.sh" build . "$@"
