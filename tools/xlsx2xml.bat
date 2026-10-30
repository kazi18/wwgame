@echo off
rem xlsx/ → resource/*.xml → config/names.json 的一键入口（Windows，双击即可运行）
rem
rem 用法（在仓库根目录或任意位置都可以）：
rem   tools\xlsx2xml.bat                 转换 xlsx/ 下全部表
rem   tools\xlsx2xml.bat --only name     只转 name.xlsx
rem 其余参数原样传给 tools\xlsx2xml.py（--in / --out / --only）。
rem
rem 步骤：① 找 python（py → python → python3）② 检查 openpyxl
rem      ③ 导出 resource/*.xml  ④ go generate ./... 刷新 config/names.json 等生成物

setlocal
chcp 65001 >nul
set "PYTHONIOENCODING=utf-8"

pushd "%~dp0.."

set "PY="
for %%P in (py python python3) do (
    if not defined PY (
        where %%P >nul 2>nul
        if not errorlevel 1 set "PY=%%P"
    )
)
if not defined PY (
    echo [xlsx2xml] 找不到 py / python，请先安装 Python 3
    popd
    exit /b 1
)

"%PY%" -c "import openpyxl" >nul 2>nul
if errorlevel 1 (
    echo [xlsx2xml] 缺少 openpyxl，请先执行：%PY% -m pip install openpyxl
    popd
    exit /b 1
)

"%PY%" tools\xlsx2xml.py %*
if errorlevel 1 (
    popd
    exit /b 1
)

where go >nul 2>nul
if errorlevel 1 (
    echo [xlsx2xml] 未找到 go，跳过配置刷新，请手动执行：go generate ./...
) else (
    go generate ./...
    if errorlevel 1 (
        popd
        exit /b 1
    )
)

popd
endlocal
