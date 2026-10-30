#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把 Excel 源表导出成 TRes 风格 XML（格式参考 LGame/main/resource/kdaFixNewbie.xml）。

配置链（spec 16.5）：
    xlsx/<表名>.xlsx ──▶ resource/<表名>.xml ──▶ src/config/*.json
                    （本脚本）              （scripts/*.ts，npm run names）

用法：
    python3 scripts/xlsx2xml.py                       # 默认 xlsx/ → resource/
    python3 scripts/xlsx2xml.py --in docs             # 迁移期：从老目录读
    python3 scripts/xlsx2xml.py --only name           # 只转指定的表（不含扩展名）
    python3 scripts/xlsx2xml.py --in xlsx --out resource

规则：
    · 一个工作表导出一个 XML：只有 1 个工作表时叫 <表名>.xml，否则叫 <表名>_<工作表名>.xml
    · 表头行 = 自上而下第一个「非空单元格 ≥ 2 个」的行（模拟表前面常有标题 / 说明行）
    · 表头单元格超过 24 个字符视为说明文字，列名退化为 col<列号>
    · 整行全空的行跳过；数值按最短往返表示输出，整数不带小数点
    · 输出 UTF-8、无时间戳，同样输入必然得到同样文件（可进版本库 diff）

依赖：openpyxl（pip install openpyxl）
"""

import argparse
import hashlib
import re
import sys
from datetime import date, datetime, time
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

try:
    from openpyxl import load_workbook
except ImportError:  # pragma: no cover
    sys.exit("缺少依赖 openpyxl，请先执行：pip install openpyxl")

# ── TRes 头常量（与 kdaFixNewbie.xml 保持一致）────────────────────────────
MAGIC = "1397052237"
VERSION = "7"
UNIT = "12"
DATA_OFFSET = "140"
RES_VERSION = "0"
BUFF = "0"
CREATE_TIME = "   0-00-00 00:00:00"
ENCODING = "UTF-8"

MAX_HEADER_TEXT = 24  # 表头单元格超过这个长度就当说明文字
MAX_HEADER_SCAN = 30  # 最多向下找多少行表头


# ── 工具 ──────────────────────────────────────────────────────────────────
def is_blank(value: Any) -> bool:
    return value is None or (isinstance(value, str) and value.strip() == "")


def fmt_value(value: Any) -> str:
    """单元格 → 文本。数值用最短往返表示，整数不带小数点。"""
    if value is None:
        return ""
    if isinstance(value, bool):
        return "1" if value else "0"
    if isinstance(value, int):
        return str(value)
    if isinstance(value, float):
        if value.is_integer() and abs(value) < 1e15:
            return str(int(value))
        return repr(value)
    if isinstance(value, datetime):
        return value.strftime("%Y-%m-%d %H:%M:%S")
    if isinstance(value, date):
        return value.strftime("%Y-%m-%d")
    if isinstance(value, time):
        return value.strftime("%H:%M:%S")
    return str(value)


def escape(text: str) -> str:
    return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def to_xml_name(text: str) -> str:
    """把任意表头转成合法的 XML 元素名（中文是合法的 XML 名，保留）。"""
    text = text.strip()
    if not text:
        return ""
    chars: List[str] = []
    for ch in text:
        chars.append(ch if (ch.isalnum() or ch in "_-.") else "_")
    name = "".join(chars)
    if not (name[0].isalpha() or name[0] == "_"):
        name = "_" + name
    return name


def pascal(text: str) -> str:
    """trait_weights → TraitWeights；中文原样保留。"""
    name = to_xml_name(text)
    parts = [p for p in re.split(r"[_\s]+", name) if p]
    if not parts:
        return "Sheet"
    out = ""
    for part in parts:
        head = part[0]
        out += head.upper() + part[1:] if head.isascii() and head.isalpha() else part
    return out


def safe_file_part(text: str) -> str:
    return re.sub(r'[\\/:*?"<>|\s]+', "_", text.strip()) or "Sheet"


def md5(text: str) -> str:
    return hashlib.md5(text.encode("utf-8")).hexdigest()


# ── 工作表 → 行列 ─────────────────────────────────────────────────────────
def find_header_row(rows: List[Tuple[Any, ...]]) -> int:
    """表头行 = 第一个非空单元格 ≥ 2 个的行；找不到就用第 1 行。"""
    limit = min(len(rows), MAX_HEADER_SCAN)
    for i in range(limit):
        if sum(0 if is_blank(c) else 1 for c in rows[i]) >= 2:
            return i
    return 0


def build_fields(header: Tuple[Any, ...]) -> List[str]:
    fields: List[str] = []
    seen: Dict[str, int] = {}
    for j, cell in enumerate(header):
        raw = "" if cell is None else str(cell)
        name = ""
        if raw.strip() and len(raw.strip()) <= MAX_HEADER_TEXT:
            name = to_xml_name(raw)
        if not name:
            name = "col%d" % (j + 1)
        if name in seen:
            seen[name] += 1
            name = "%s_%d" % (name, seen[name])
        else:
            seen[name] = 0
        fields.append(name)
    return fields


def sheet_to_records(ws) -> Tuple[List[str], List[Dict[str, str]]]:
    rows = [tuple(row) for row in ws.iter_rows(values_only=True)]
    if not rows:
        return [], []
    header_idx = find_header_row(rows)
    fields = build_fields(rows[header_idx])
    records: List[Dict[str, str]] = []
    for row in rows[header_idx + 1 :]:
        if all(is_blank(c) for c in row):
            continue
        records.append(
            {name: fmt_value(row[j]) if j < len(row) else "" for j, name in enumerate(fields)}
        )
    return fields, records


# ── 行列 → XML ────────────────────────────────────────────────────────────
def build_xml(tab_name: str, row_name: str, fields: List[str], records: List[Dict[str, str]]) -> str:
    blocks: List[str] = []
    for record in records:
        lines = "\n".join(
            "    <%s>%s </%s>" % (f, escape(record.get(f, "")), f) for f in fields
        )
        blocks.append('<%s version="1">\n%s\n</%s>' % (row_name, lines, row_name))
    content = "\n".join(blocks)

    head = "\n".join(
        [
            '<TResHeadAll version="%s">' % VERSION,
            '    <resHead type="TResHead">',
            "        <Magic>%s </Magic>" % MAGIC,
            "        <Version>%s </Version>" % VERSION,
            "        <Unit>%s </Unit>" % UNIT,
            "        <Count>%d </Count>" % len(records),
            "        <MetalibHash>%s</MetalibHash>" % md5("|".join(fields)),
            "        <ResVersion>%s </ResVersion>" % RES_VERSION,
            "        <CreateTime>%s</CreateTime>" % CREATE_TIME,
            "        <ResEncording>%s</ResEncording>" % ENCODING,
            "        <ContentHash>%s</ContentHash>" % md5(content),
            "    </resHead>",
            '    <resHeadExt type="TResHeadExt">',
            "        <DataOffset>%s </DataOffset>" % DATA_OFFSET,
            "        <Buff>%s </Buff>" % BUFF,
            "    </resHeadExt>",
            "</TResHeadAll>",
        ]
    )

    parts = [
        '<?xml version="1.0" encoding="%s" standalone="yes" ?>' % ENCODING,
        "<%s>" % tab_name,
        head,
    ]
    if content:
        parts.append(content)
    parts.append("</%s>" % tab_name)
    return "\n".join(parts) + "\n"


def convert_workbook(xlsx: Path, out_dir: Path) -> List[Path]:
    wb = load_workbook(xlsx, data_only=True, read_only=False)
    stem = safe_file_part(xlsx.stem)
    single = len(wb.worksheets) == 1
    written: List[Path] = []
    for ws in wb.worksheets:
        fields, records = sheet_to_records(ws)
        sheet_part = "" if single else "_" + safe_file_part(str(ws.title))
        base = stem + sheet_part
        tab_name = "Res%s_Tab" % pascal(base)
        row_name = "Res%s" % pascal(base)
        out_path = out_dir / (base + ".xml")
        out_path.write_text(
            build_xml(tab_name, row_name, fields, records), encoding="utf-8"
        )
        written.append(out_path)
        print(
            "[xlsx2xml] %s [%s] %d 行 × %d 列 → %s"
            % (xlsx.name, ws.title, len(records), len(fields), out_path.as_posix())
        )
    wb.close()
    return written


def pick_default_in(root: Path) -> Path:
    """默认输入目录：xlsx/ 里有表就用 xlsx/，否则退回 docs/（迁移期）。"""
    xlsx_dir = root / "xlsx"
    if xlsx_dir.is_dir() and list(xlsx_dir.glob("*.xlsx")):
        return xlsx_dir
    return root / "docs"


def main(argv: Optional[List[str]] = None) -> int:
    root = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(description="xlsx → TRes 风格 XML（resource/）")
    parser.add_argument("--in", dest="in_dir", default=None, help="输入目录，默认 xlsx/（为空则 docs/）")
    parser.add_argument("--out", dest="out_dir", default=None, help="输出目录，默认 resource/")
    parser.add_argument("--only", nargs="*", default=None, help="只转这些表（不含扩展名）")
    args = parser.parse_args(argv)

    in_dir = Path(args.in_dir) if args.in_dir else pick_default_in(root)
    out_dir = Path(args.out_dir) if args.out_dir else root / "resource"
    if not in_dir.is_dir():
        print("[xlsx2xml] 输入目录不存在：%s" % in_dir)
        return 1
    out_dir.mkdir(parents=True, exist_ok=True)

    files = sorted(p for p in in_dir.glob("*.xlsx") if not p.name.startswith("~$"))
    if args.only:
        wanted = set(args.only)
        files = [p for p in files if p.stem in wanted]
    if not files:
        print("[xlsx2xml] %s 下没有 xlsx 文件" % in_dir)
        return 1

    for path in files:
        convert_workbook(path, out_dir)
    print("[xlsx2xml] 完成，共 %d 个表 → %s" % (len(files), out_dir.as_posix()))
    return 0


if __name__ == "__main__":
    sys.exit(main())
