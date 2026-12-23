#!/bin/sh
# 在仓库根目录运行 alonabot，优先使用 .tools/ 中与 SDK 同版本的程序。
set -eu
cd "$(dirname "$0")/.."

if [ -x .tools/alonabot ]; then
  exec .tools/alonabot "$@"
fi
exec alonabot "$@"
