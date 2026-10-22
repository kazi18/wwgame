import { describe, expect, it } from 'vitest';
import { getDerived } from '../../src/core';
import { defaultConfig, makeDog, stateWithDogs } from './helpers';

describe('派生数值（spec 14.1、4.3、4.4）', () => {
  it('#01 泰迪劳模期望工资：m=1，全 1★，在职 0 周 → 151.79', () => {
    const dog = makeDog({ id: 'd1', breed: 'teddy', trait: 'workhorse', star: 1, hiredWeek: 1 });
    const state = { ...stateWithDogs([dog], { breedM: { teddy: 1 } }), week: 1, day: 1 };
    const d = getDerived(state, defaultConfig).dogs['d1'];
    expect(d.weeksEmployed).toBe(0);
    expect(d.expectedWage).toBeCloseTo(151.79, 2);
  });

  it('#02 柴犬高情商期望工资：m=1.5，全 1★ → 167.57', () => {
    const dog = makeDog({ id: 'd1', breed: 'shiba', trait: 'eq_high', star: 1, hiredWeek: 1 });
    const state = { ...stateWithDogs([dog], { breedM: { shiba: 1.5 } }), week: 1, day: 1 };
    const d = getDerived(state, defaultConfig).dogs['d1'];
    expect(d.expectedWage).toBeCloseTo(167.57, 2);
  });

  it('#03 短毛腊肠阴险期望工资：m=1，全 1★，在职 4 周 → 148.50', () => {
    const dog = makeDog({ id: 'd1', breed: 'dachs_short', trait: 'sly', shownTrait: 'shrewd', star: 1, hiredWeek: 1 });
    const state = { ...stateWithDogs([dog], { breedM: { dachs_short: 1 } }), week: 5, day: 29 };
    const d = getDerived(state, defaultConfig).dogs['d1'];
    expect(d.weeksEmployed).toBe(4);
    expect(d.expectedWage).toBeCloseTo(148.5, 2);
  });

  it('#04 泰迪劳模全部升到 3★ 后期望工资 → 197.33', () => {
    const dog = makeDog({ id: 'd1', breed: 'teddy', trait: 'workhorse', star: 3, hiredWeek: 1 });
    const state = { ...stateWithDogs([dog], { breedM: { teddy: 1 } }), week: 1, day: 1 };
    const d = getDerived(state, defaultConfig).dogs['d1'];
    expect(d.avgStar).toBeCloseTo(3, 2);
    expect(d.expectedWage).toBeCloseTo(197.33, 2);
  });

  it('#05 当班 ΣA = 334.5、baseTraffic 7.2、trafficMul 1 → 期望日客流 8.30', () => {
    // 17.1 第 3 周阵容：泰迪劳模 80 + 田园佛系 63 + 柴犬高情商(m=1.5) 136.5 + 短毛腊肠阴险 55 = 334.5
    const dogs = [
      makeDog({ id: 'a', breed: 'teddy', trait: 'workhorse' }),
      makeDog({ id: 'b', breed: 'tianyuan', trait: 'chill' }),
      makeDog({ id: 'c', breed: 'shiba', trait: 'eq_high' }),
      makeDog({ id: 'e', breed: 'dachs_short', trait: 'sly', shownTrait: 'shrewd' }),
    ];
    const state = stateWithDogs(dogs, { breedM: { teddy: 1, tianyuan: 1, shiba: 1.5, dachs_short: 1 } });
    const derived = getDerived(state, defaultConfig);
    expect(derived.shiftAttrSum).toBeCloseTo(334.5, 2);
    expect(derived.expectedTraffic).toBeCloseTo(8.3, 2);
  });
});
