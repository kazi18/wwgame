#!/usr/bin/env bash
# xlsx/ → resource/*.xml → config/names.json 的一键入口（Linux / macOS，bash）
#
# 用法：
#   ./tools/xlsx2xml.sh                  # 转换 xlsx/ 下全部表
#   ./tools/xlsx2xml.sh --only name      # 只转 name.xlsx
#   ./tools/xlsx2xml.sh --in xlsx --out resource
# 其余参数原样传给 tools/xlsx2xml.py（--in / --out / --only）。
#
# 步骤：① 找 python（python3 → python）② 检查 openpyxl
#      ③ 导出 resource/*.xml  ④ go generate ./... 刷新 config/names.json 等生成物
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

PY=""
for candidate in python3 python; do
  if command -v "$candidate" >/dev/null 2>&1; then
    PY="$candidate"
    break
  fi
done
if [ -z "$PY" ]; then
  echo "[xlsx2xml] 找不到 python3 / python，请先安装 Python 3" >&2
  exit 1
fi

if ! "$PY" -c "import openpyxl" >/dev/null 2>&1; then
  echo "[xlsx2xml] 缺少 openpyxl，请先执行：$PY -m pip install openpyxl" >&2
  exit 1
fi

export PYTHONIOENCODING=utf-8
"$PY" tools/xlsx2xml.py "$@"

if command -v go >/dev/null 2>&1; then
  go generate ./...
else
  echo "[xlsx2xml] 未找到 go，跳过配置刷新，请手动执行：go generate ./..." >&2
fi
