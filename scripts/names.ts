/**
 * npm run names：docs/name.xlsx → src/config/names.json（spec 15.4）
 * 规则：第 1 个工作表，A 列表头 `name`，每行一个名字；去掉首尾空格和空行；重复只保留 1 个并打印警告。
 */
import { readFile, writeFile } from 'node:fs/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';
import ExcelJS from 'exceljs';

export const NAME_XLSX = fileURLToPath(new URL('../docs/name.xlsx', import.meta.url));
export const NAMES_JSON = fileURLToPath(new URL('../src/config/names.json', import.meta.url));
const MIN_POOL_CONFIG = fileURLToPath(new URL('../src/config/balance.json', import.meta.url));

export interface CleanResult {
  names: string[];
  duplicates: string[];
}

/** 读取第 1 个工作表 A 列（含表头）的原始文本 */
export async function readNameColumn(path: string = NAME_XLSX): Promise<string[]> {
  const workbook = new ExcelJS.Workbook();
  await workbook.xlsx.readFile(path);
  const sheet = workbook.worksheets[0];
  if (!sheet) throw new Error(`${path} 没有工作表`);
  const values: string[] = [];
  sheet.getColumn(1).eachCell({ includeEmpty: true }, (cell) => {
    values.push(cell.text ?? '');
  });
  return values;
}

/** 校验表头并清洗：trim、去空行、去重（保留首次出现） */
export function cleanNames(column: string[]): CleanResult {
  const [header, ...rows] = column;
  if ((header ?? '').trim() !== 'name') {
    throw new Error(`name.xlsx A1 表头应为 "name"，实际为 "${header ?? ''}"`);
  }
  const seen = new Set<string>();
  const names: string[] = [];
  const duplicates: string[] = [];
  for (const raw of rows) {
    const name = raw.trim();
    if (name === '') continue;
    if (seen.has(name)) {
      duplicates.push(name);
      continue;
    }
    seen.add(name);
    names.push(name);
  }
  return { names, duplicates };
}

export async function loadNamesFromXlsx(path: string = NAME_XLSX): Promise<CleanResult> {
  return cleanNames(await readNameColumn(path));
}

async function main(): Promise<void> {
  const { names, duplicates } = await loadNamesFromXlsx();
  for (const d of duplicates) console.warn(`[names] 警告：重复的名字 "${d}" 只保留 1 个`);
  const balance = JSON.parse(await readFile(MIN_POOL_CONFIG, 'utf8')) as { names: { minPool: number } };
  if (names.length < balance.names.minPool) {
    console.warn(`[names] 警告：名字池只有 ${names.length} 个，少于 ${balance.names.minPool} 个`);
  }
  await writeFile(NAMES_JSON, `${JSON.stringify(names, null, 2)}\n`, 'utf8');
  console.log(`[names] 已写入 ${names.length} 个名字 → src/config/names.json`);
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err: unknown) => {
    console.error(err);
    process.exit(1);
  });
}
