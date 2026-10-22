import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const CORE_DIR = fileURLToPath(new URL('../../src/core', import.meta.url));

function listTsFiles(dir: string): string[] {
  const out: string[] = [];
  for (const name of readdirSync(dir)) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) out.push(...listTsFiles(full));
    else if (/\.(ts|tsx|mts|cts)$/.test(name)) out.push(full);
  }
  return out;
}

/** 去掉注释，避免注释里提到禁用 API 时误报 */
function stripComments(src: string): string {
  return src.replace(/\/\*[\s\S]*?\*\//g, '').replace(/(^|[^:])\/\/.*$/gm, '$1');
}

const FORBIDDEN: { label: string; pattern: RegExp }[] = [
  { label: 'Math.random', pattern: /\bMath\s*\.\s*random\b/ },
  { label: 'Date.now', pattern: /\bDate\s*\.\s*now\b/ },
  { label: 'new Date', pattern: /\bnew\s+Date\b/ },
  { label: 'import react', pattern: /\bfrom\s+['"](react|react-dom)(\/[^'"]*)?['"]|\bimport\s*\(\s*['"](react|react-dom)/ },
  { label: 'require react', pattern: /\brequire\s*\(\s*['"](react|react-dom)/ },
  { label: 'import src/ui', pattern: /\bfrom\s+['"][^'"]*\/ui(\/[^'"]*)?['"]/ },
  { label: 'window', pattern: /\bwindow\s*\./ },
  { label: 'document', pattern: /\bdocument\s*\./ },
  { label: 'localStorage', pattern: /\blocalStorage\b/ },
  { label: 'sessionStorage', pattern: /\bsessionStorage\b/ },
  { label: 'navigator', pattern: /\bnavigator\s*\./ },
  { label: 'requestAnimationFrame', pattern: /\brequestAnimationFrame\b/ },
  { label: 'performance.now', pattern: /\bperformance\s*\.\s*now\b/ },
  { label: 'crypto.getRandomValues', pattern: /\bcrypto\s*\.\s*getRandomValues\b/ },
  { label: 'HTMLElement', pattern: /\bHTML\w*Element\b/ },
];

describe('内核静态检查（spec 17 #15、铁律 2）', () => {
  it('#15 静态检查 src/core/：不出现 Math.random、Date.now、new Date，不 import react 或任何 DOM API', () => {
    const files = listTsFiles(CORE_DIR);
    expect(files.length).toBeGreaterThan(0);
    const violations: string[] = [];
    for (const file of files) {
      const code = stripComments(readFileSync(file, 'utf8'));
      for (const { label, pattern } of FORBIDDEN) {
        if (pattern.test(code)) violations.push(`${relative(CORE_DIR, file)}: ${label}`);
      }
    }
    expect(violations).toEqual([]);
  });
});
