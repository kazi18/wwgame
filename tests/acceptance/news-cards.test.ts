import { describe, expect, it } from 'vitest';
import { clampStat, decayBreedM, weeklyIntentChange } from '../../src/core';
import { defaultConfig } from './helpers';

describe('新闻回落、名片意向度、属性截断（spec 6.3、5.2、12）', () => {
  it('#06 新闻乘数回落：m=1.5 持续期已结束，经过 1 次 / 2 次周结算 → 1.35 / 1.245', () => {
    const once = decayBreedM({ m: 1.5, holdDaysLeft: 0 }, defaultConfig);
    expect(once.m).toBeCloseTo(1.35, 2);
    const twice = decayBreedM(once, defaultConfig);
    expect(twice.m).toBeCloseTo(1.245, 2);
  });

  it('#07 名片意向度：intent 100，该品种 m ≥ 1.3，经过 2 次周结算 → 50', () => {
    const m = 1.3;
    const after1 = weeklyIntentChange(100, m, defaultConfig);
    const after2 = weeklyIntentChange(after1, m, defaultConfig);
    expect(after2).toBeCloseTo(50, 2);
  });

  it('#12 越界截断：心情 −50 / 忠诚 +80 等操作结果在 [0, 100]', () => {
    expect(clampStat(30 - 50, defaultConfig)).toBe(0);
    expect(clampStat(60 + 80, defaultConfig)).toBe(100);
    expect(clampStat(70 - 50, defaultConfig)).toBe(20);
    expect(clampStat(0, defaultConfig)).toBe(0);
    expect(clampStat(100, defaultConfig)).toBe(100);
  });
});
