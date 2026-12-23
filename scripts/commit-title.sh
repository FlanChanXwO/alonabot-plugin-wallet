#!/bin/sh
# 检查提交标题是否为 type(scope): 摘要，参数是提交信息文件。
set -eu
title=$(head -n 1 "$1")
case $title in "Merge "* | "Revert "*) exit 0 ;; esac
if ! printf '%s\n' "$title" | grep -Eq '^(feat|fix|refactor|perf|docs|test|build|ci|chore)\([a-z0-9]+(-[a-z0-9]+)*\)!?: .+$'; then
  echo "提交标题须为 type(scope): 摘要，例如 feat(shop): 新增补签卡"
  exit 1
fi
