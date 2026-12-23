#!/bin/sh
# 运行全部测试，参数会传给 go test，例如 sh scripts/test.sh -race
set -eu
cd "$(dirname "$0")/.."
exec go test "$@" ./...
