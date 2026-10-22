import { describe, expect, it } from 'vitest';
import { advanceDay } from '../../src/core';
import { cloneConfig, makeDog, stateWithDogs } from './helpers';

describe('阴险狗抢功（spec 15.3；抢功 = 转移，见 ASSUMPTIONS）', () => {
  it('#11 阴险狗抢功后 → 店里总营收不变，排行榜数字变化', () => {
    const config = cloneConfig();
    config.balance.baseTraffic = 30; // 保证同事本周有出品营收
    const sly = makeDog({ id: 'sly', breed: 'dachs_short', trait: 'sly', shownTrait: 'shrewd' });
    const mate = makeDog({ id: 'mate', breed: 'tianyuan', trait: 'chill' });
    let state = stateWithDogs([sly, mate], { config });

    let shopRevenue = 0;
    for (let i = 0; i < config.balance.time.daysPerWeek; i++) {
      state = advanceDay(state, config);
      shopRevenue += state.today.revenue;
    }
    expect(state.phase).toBe('weekly');

    const report = state.history[state.history.length - 1];
    expect(report).toBeDefined();
    const slyRow = report.board.find((b) => b.dogId === 'sly');
    const mateRow = report.board.find((b) => b.dogId === 'mate');
    expect(slyRow).toBeDefined();
    expect(mateRow).toBeDefined();
    if (!slyRow || !mateRow) return;

    const ratio = config.balance.sly.stealRatio;
    expect(mateRow.revenue).toBeGreaterThan(0);

    // 店里总营收不变
    expect(report.revenue).toBeCloseTo(shopRevenue, 2);
    expect(slyRow.revenue + mateRow.revenue).toBeCloseTo(report.revenue, 2);
    expect(slyRow.boardRevenue + mateRow.boardRevenue).toBeCloseTo(report.revenue, 2);

    // 排行榜数字变化：同事的 10% 记到阴险狗名下
    expect(slyRow.boardRevenue).toBeCloseTo(slyRow.revenue + mateRow.revenue * ratio, 2);
    expect(mateRow.boardRevenue).toBeCloseTo(mateRow.revenue * (1 - ratio), 2);
    expect(slyRow.boardRevenue).toBeGreaterThan(slyRow.revenue);
  });
});
