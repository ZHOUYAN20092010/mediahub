#!/usr/bin/env bash
# 把项目打成可以直接丢进 HA /addons 的干净目录。
# 用法：bash scripts/pack-addon.sh（Git Bash / WSL / macOS 都行）
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/.build/addon"

rm -rf "$OUT"
mkdir -p "$OUT"
cp "$ROOT/config.yaml" "$ROOT/Dockerfile" "$ROOT/.dockerignore" "$OUT/"

mkdir -p "$OUT/backend"
(cd "$ROOT/backend" && tar cf - \
  --exclude=data --exclude=bin --exclude=mediahub --exclude='*.exe' --exclude=.vscode .) \
  | (cd "$OUT/backend" && tar xf -)

mkdir -p "$OUT/frontend"
(cd "$ROOT/frontend" && tar cf - \
  --exclude=node_modules --exclude=dist --exclude=.vscode --exclude=.env --exclude='.env.*' .) \
  | (cd "$OUT/frontend" && tar xf -)

echo "打包完成：$OUT"
echo "下一步：把 $OUT 里的所有内容拷到 HA 的 /addons/mediahub/（不是拷这个文件夹本身）"
