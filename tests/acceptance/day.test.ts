import { describe, expect, it } from 'vitest';
import { applyAction } from '../../src/core';
import type { DrinkId } from '../../src/core/types';
import { cloneConfig, makeDog, stateWithDogs } from './helpers';

describe('单日营业（spec 14.2）', () => {
  it('#08 当班没有狗会做拿铁，来了 1 位点拿铁的客人 → lost.noSkill +1，营收不变', () => {
    // 场景：只有拿铁有点单权重；唯一当班狗（田园犬·劳模，attr = 70）只会做浓缩；
    // refAttr = 70、baseTraffic = 1 → 期望客流正好 1 人；关掉品种新闻，避免 m 变化
    const config = cloneConfig();
    for (const d of config.drinks) d.orderWeight = d.id === 'latte' ? 30 : 0;
    config.balance.baseTraffic = 1;
    config.balance.refAttr = 70;
    config.balance.news.dailyNewsChance = 0;
    config.events = [];

    const onlyEspresso: DrinkId[] = ['espresso'];
    const dog = makeDog({ id: 'd1', breed: 'tianyuan', trait: 'workhorse', drinks: onlyEspresso });
    const start = stateWithDogs([dog], { config, breedM: { tianyuan: 1 } });
    const goldBefore = start.gold;

    const opened = applyAction(start, { type: 'openShop' }, config);
    expect(opened.error).toBeUndefined();
    const done = applyAction(opened.state, { type: 'finishDay' }, config);
    expect(done.error).toBeUndefined();

    const today = done.state.today;
    expect(today.customers).toBe(1);
    expect(today.lost.noSkill).toBe(1);
    expect(today.lost.busy).toBe(0);
    expect(today.revenue).toBeCloseTo(0, 2);
    expect(today.cost).toBeCloseTo(0, 2);
    expect(done.state.gold).toBeCloseTo(goldBefore, 2);
    expect(done.state.dogs[0].week.served).toBe(0);
  });
});
