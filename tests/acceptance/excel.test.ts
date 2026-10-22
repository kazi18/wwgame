import { describe, expect, it } from 'vitest';
import { runExpected } from '../../src/core';
import type { ExpectedFixture } from '../../src/core/types';
import fixtureJson from '../fixtures/excel_8w.json';
import { defaultConfig } from './helpers';

const fixture = fixtureJson as ExpectedFixture;

/** 相对误差 < tolerance（spec 14.3 / 17 #10：< 0.5%） */
function expectRel(actual: number, expected: number, label: string): void {
  const rel = Math.abs(actual - expected) / Math.abs(expected);
  expect(rel, `${label}: actual=${actual} expected=${expected}`).toBeLessThan(fixture.tolerance);
}

describe('期望值模式与 Excel 对账（spec 14.3、17.1）', () => {
  it('#10 runExpected(config, excel_8w) → 每周营收、工资、净利与 17.1 一致；净利率 23.9%、工资占比 45.5%', () => {
    const result = runExpected(defaultConfig, fixture);

    expect(result.weeks).toHaveLength(fixture.expected.weeks.length);
    for (const exp of fixture.expected.weeks) {
      const got = result.weeks.find((w) => w.week === exp.week);
      expect(got, `第 ${exp.week} 周`).toBeDefined();
      if (!got) continue;
      expectRel(got.revenue, exp.revenue, `第 ${exp.week} 周营收`);
      expectRel(got.drinkCost, exp.drinkCost, `第 ${exp.week} 周饮品成本`);
      expectRel(got.wages, exp.wages, `第 ${exp.week} 周工资`);
      expectRel(got.profit, exp.profit, `第 ${exp.week} 周净利`);
      expectRel(got.goldEnd, exp.goldEnd, `第 ${exp.week} 周期末资金`);
    }

    const t = fixture.expected.total;
    expectRel(result.total.revenue, t.revenue, '合计营收');
    expectRel(result.total.drinkCost, t.drinkCost, '合计饮品成本');
    expectRel(result.total.wages, t.wages, '合计工资');
    expectRel(result.total.profit, t.profit, '合计净利');

    expect(result.profitMargin * 100).toBeCloseTo(fixture.expected.profitMarginPct, 1);
    expect(result.wageRatio * 100).toBeCloseTo(fixture.expected.wageRatioPct, 1);
  });
});
