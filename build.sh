#!/usr/bin/env bash
# 一键出 Windows 版（Linux / macOS / WSL / Git Bash 都能跑，不需要 Windows 机器）。
#
# 用法：
#   ./build.sh            # 清理 build/ → 刷新生成物 → 编译 build/wwgame.exe
#   ./build.sh --all      # 清理后跑全部门禁：Windows exe + 微信 wasm + B-1～B-7
#   ./build.sh --help     # 显示本说明
#
# 说明：
#   - Go 交叉编译，环境变量由 tools/build 固定（GOOS=windows / GOARCH=amd64 /
#     GOAMD64=v1 / CGO_ENABLED=0），本脚本不改动它们（AGENTS.md 铁律 9）。
#   - exe 是单文件：配置、字体、图标全部内嵌，拷到任何 Windows 机器双击即可，
#     不需要同目录放 dll 或资源文件（spec 2.4）。
#   - 每次编译清理 build/ 里的编译产物；build/shots/ 是 S6 布局确认用的截图，
#     不属于编译产物，默认保留。需要彻底清空整个 build/ 时先手动删除 build/shots/。
#   - 需要 Go >= 1.24。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

usage() {
  echo "用法: ./build.sh [--all] [--help]"
  echo "  (无参数)  清理 build/ 并编译 build/wwgame.exe"
  echo "  --all     清理后运行 go run ./tools/build all（Windows + 微信 + 全部门禁）"
}

MODE="win"
case "${1:-}" in
  "") ;;
  --all) MODE="all" ;;
  -h | --help)
    usage
    exit 0
    ;;
  *)
    echo "[build.sh] 未知参数: $1" >&2
    usage >&2
    exit 2
    ;;
esac
if [ "$#" -gt 1 ]; then
  echo "[build.sh] 只接受一个参数" >&2
  exit 2
fi

if ! command -v go >/dev/null 2>&1; then
  echo "[build.sh] 找不到 go，请安装 Go >= 1.24 并加入 PATH" >&2
  exit 1
fi

# 清理编译产物，保留 build/shots/（S6 人工确认材料）。
if [ -d build ]; then
  find build -mindepth 1 -maxdepth 1 ! -name 'shots' -exec rm -rf {} +
  echo "[build.sh] 已清理 build/（保留 build/shots/）"
fi
mkdir -p build

echo "[build.sh] 刷新生成物（names / font.bin / 图标资源）..."
go generate ./...

echo "[build.sh] 运行 go run ./tools/build $MODE ..."
go run ./tools/build "$MODE"

if [ -f build/wwgame.exe ]; then
  echo "[build.sh] 完成：Windows 版在 build/wwgame.exe"
  ls -lh build/wwgame.exe
else
  echo "[build.sh] 未找到 build/wwgame.exe，构建可能失败" >&2
  exit 1
fi
