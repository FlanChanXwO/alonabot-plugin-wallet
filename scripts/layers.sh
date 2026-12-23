#!/bin/sh
# 检查内部包的依赖方向，规则见 scripts/layers.txt。
set -eu
cd "$(dirname "$0")/.."

module=$(go list -m)
imports=$(go list -f '{{.ImportPath}} {{join .Imports " "}}' ./...)
printf '%s\n' "$imports" | awk -v module="$module/" '
  NR == FNR {
    if ($0 ~ /^#/ || NF == 0) next
    name = $1; sub(/:$/, "", name)
    limited[name] = 1
    for (i = 2; i <= NF; i++) allowed[name, $i] = 1
    next
  }
  {
    name = $1; sub(module, "", name)
    seen[name] = 1
    if (!(name in limited)) next
    for (i = 2; i <= NF; i++) {
      if (index($i, module) != 1) continue
      dependency = substr($i, length(module) + 1)
      if (!((name, dependency) in allowed)) {
        printf "%s 不能引用 %s，规则见 scripts/layers.txt\n", name, dependency
        failed = 1
      }
    }
  }
  END {
    for (name in limited) if (!(name in seen)) {
      printf "scripts/layers.txt 中的 %s 不存在\n", name
      failed = 1
    }
    exit failed
  }
' scripts/layers.txt -
