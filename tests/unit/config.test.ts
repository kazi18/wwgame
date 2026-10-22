import { describe, expect, it } from 'vitest';
import { defaultConfig } from '../../src/config';
import type { BreedId, DrinkId, TraitId } from '../../src/core/types';
import { loadNamesFromXlsx } from '../../scripts/names';

const { balance, breeds, traits, drinks, news, events, names } = defaultConfig;

const byId = <T extends { id: string }>(list: T[], id: string): T => {
  const found = list.find((x) => x.id === id);
  if (!found) throw new Error(`缺少 id = ${id}`);
  return found;
};

describe('配置表与文档一致', () => {
  describe('品种 breeds.json（spec 3.2、6.3、12）', () => {
    const table: [BreedId, number, number, 'small' | 'other'][] = [
      ['teddy', 80, 120, 'small'],
      ['tianyuan', 70, 80, 'other'],
      ['bichon', 70, 110, 'small'],
      ['golden', 70, 120, 'other'],
      ['corgi', 70, 110, 'other'],
      ['shiba', 65, 100, 'other'],
      ['dachs_long', 50, 100, 'small'],
      ['dachs_short', 50, 90, 'small'],
    ];

    it('共 8 个品种，id 与 12 节约定一致且不重复', () => {
      expect(breeds).toHaveLength(8);
      expect(breeds.map((b) => b.id)).toEqual(table.map((r) => r[0]));
    });

    it.each(table)('%s：p0=%d，baseWage=%d，size=%s', (id, p0, baseWage, size) => {
      const b = byId(breeds, id);
      expect(b.p0).toBe(p0);
      expect(b.baseWage).toBe(baseWage);
      expect(b.size).toBe(size);
      expect(b.name.length).toBeGreaterThan(0);
      expect(b.perk.desc.length).toBeGreaterThan(0);
    });

    it('品种特点数值', () => {
      expect(byId(breeds, 'teddy').perk.starBonus).toEqual({ drinks: ['latte', 'cappuccino'], value: 1 });
      expect(byId(breeds, 'tianyuan').perk.moodLossMul).toBe(0.7);
      expect(byId(breeds, 'bichon').perk.festivalBoostMul).toBe(2);
      expect(byId(breeds, 'golden').perk.forceTrait).toEqual({ trait: 'eq_high', chance: 0.5 });
      expect(byId(breeds, 'corgi').perk.attrMul).toBe(1.15);
      expect(byId(breeds, 'corgi').perk.speedMul).toBe(0.9);
      expect(byId(breeds, 'shiba').perk.viralWeightMul).toBe(2);
      expect(byId(breeds, 'dachs_long').perk.priceMul).toEqual({ drinks: ['mocha', 'coldbrew'], value: 1.1 });
      expect(byId(breeds, 'dachs_short').perk.drinkSpeedMul).toEqual({ espresso: 1.15, americano: 1.15, coldbrew: 0.8 });
    });
  });

  describe('性格 traits.json（spec 3.3）', () => {
    const table: [TraitId, number, number, string | null][] = [
      ['eq_high', 1.4, 1.2, null],
      ['workhorse', 1.0, 1.0, null],
      ['chill', 0.9, 0.85, null],
      ['fragile', 1.1, 0.9, 'refined'],
      ['sly', 1.1, 1.5, 'shrewd'],
    ];

    it('共 5 种性格，id 与 12 节约定一致', () => {
      expect(traits).toHaveLength(5);
      expect(traits.map((t) => t.id)).toEqual(table.map((r) => r[0]));
    });

    it.each(table)('%s：c=%d，s=%d，伪装=%s', (id, c, s, disguise) => {
      const t = byId(traits, id);
      expect(t.c).toBe(c);
      expect(t.s).toBe(s);
      expect(t.disguiseAs).toBe(disguise);
    });

    it('性格效果数值与伪装名', () => {
      expect(byId(traits, 'eq_high').effects.shiftMatesMoodPerDay).toBe(2);
      expect(byId(traits, 'workhorse').effects.speedMul).toBe(1.2);
      expect(byId(traits, 'workhorse').effects.moodLossMul).toBe(1.5);
      expect(byId(traits, 'fragile').effects.complaintMood).toBe(-30);
      expect(byId(traits, 'fragile').effects.leaveChance).toBe(0.3);
      expect(byId(traits, 'fragile').disguiseName).toBe('细腻');
      expect(byId(traits, 'sly').disguiseName).toBe('精明');
    });
  });

  describe('饮品 drinks.json（spec 4.1、14.1）', () => {
    const table: [DrinkId, number, number, number, number, number | null, string[]][] = [
      ['espresso', 4, 15, 4, 15, 1, ['hot']],
      ['americano', 5, 18, 4, 25, 1, ['hot']],
      ['latte', 8, 25, 6, 30, 1, ['hot', 'milk']],
      ['cappuccino', 8, 25, 6, 20, 2, ['hot', 'milk']],
      ['mocha', 10, 30, 6, 10, 4, ['hot', 'milk']],
      ['coldbrew', 12, 38, 8, 10, null, []],
    ];

    it('共 6 款饮品，id 与 12 节约定一致', () => {
      expect(drinks).toHaveLength(6);
      expect(drinks.map((d) => d.id)).toEqual(table.map((r) => r[0]));
    });

    it.each(table)('%s：成本 %d，售价 %d，时长 %d，权重 %d，解锁周 %s', (id, cost, price, time, weight, unlock, tags) => {
      const d = byId(drinks, id);
      expect(d.cost).toBe(cost);
      expect(d.price).toBe(price);
      expect(d.baseTime).toBe(time);
      expect(d.orderWeight).toBe(weight);
      expect(d.unlockWeek).toBe(unlock);
      expect(d.tags).toEqual(tags);
    });
  });

  describe('新闻 news.json（spec 6.3、14.4）', () => {
    const table: [string, BreedId[] | string, number, number, number, string][] = [
      ['royal_pet', ['corgi'], 1.5, 21, 8, 'random'],
      ['meme_viral', ['shiba'], 1.5, 14, 10, 'random'],
      ['warm_news', ['golden'], 1.3, 14, 10, 'random'],
      ['iq_rank', ['teddy'], 1.3, 14, 10, 'random'],
      ['dachs_race', ['dachs_long', 'dachs_short'], 1.6, 14, 8, 'random'],
      ['festival_valentine', ['bichon'], 1.5, 7, 0, 'calendar'],
      ['festival_spring', ['tianyuan'], 1.4, 7, 0, 'calendar'],
      ['large_dog_limit', ['golden'], 0.7, 21, 6, 'random'],
      ['small_dog_parade', 'small', 0.6, 21, 5, 'random'],
      ['turf_war', 'random2', 0.4, 7, 4, 'random'],
      ['fad_fade', 'lastHot', 0.7, 14, 0, 'fade'],
    ];

    it('共 11 条新闻', () => {
      expect(news).toHaveLength(11);
      expect(news.map((n) => n.id)).toEqual(table.map((r) => r[0]));
    });

    it.each(table)('%s', (id, target, m, holdDays, weight, trigger) => {
      const n = byId(news, id);
      expect(n.breeds).toEqual(target);
      expect(n.m).toBe(m);
      expect(n.holdDays).toBe(holdDays);
      expect(n.weight).toBe(weight);
      expect(n.trigger).toBe(trigger);
    });

    it('日历新闻：第 4 周比熊、第 8 周田园犬；柴犬走红标记 viral', () => {
      expect(byId(news, 'festival_valentine').calendarWeek).toBe(4);
      expect(byId(news, 'festival_spring').calendarWeek).toBe(8);
      expect(byId(news, 'festival_valentine').festival).toBe(true);
      expect(byId(news, 'meme_viral').viral).toBe(true);
    });

    it('m 都在 [mMin, mMax] 内', () => {
      for (const n of news) {
        expect(n.m).toBeGreaterThanOrEqual(balance.news.mMin);
        expect(n.m).toBeLessThanOrEqual(balance.news.mMax);
      }
    });
  });

  describe('全局参数 balance.json', () => {
    it('16.2 列出的顶层键（4.3、4.4、15.1）', () => {
      expect(balance.baseTraffic).toBe(7.2);
      expect(balance.refAttr).toBe(280);
      expect(balance.trafficElasticity).toBe(0.8);
      expect(balance.nominateRatio).toBe(0.4);
      expect(balance.capRatio).toBe(0.4);
      expect(balance.wageStarStep).toBe(0.15);
      expect(balance.slyRaise).toBe(0.1);
      expect(balance.slyRaiseEvery).toBe(4);
      expect(balance.startGold).toBe(1000);
    });

    it('时间与开局（13、15.1）', () => {
      expect(balance.time).toEqual({ minutesPerDay: 480, daysPerWeek: 7, totalWeeks: 8, firstDay: 1 });
      expect(balance.start.dogCount).toBe(1);
      expect(balance.start.dogDrinks).toEqual(['espresso', 'americano', 'latte']);
      expect(balance.start.dogStar).toBe(1);
      expect(balance.start.mood).toBe(70);
      expect(balance.start.loyalty).toBe(60);
      expect(balance.start.tension).toBe(50);
      expect(balance.start.unionRage).toBe(0);
    });

    it('技能与工资（4.2、4.4、14.1）', () => {
      expect(balance.skill.attrStarStep).toBe(0.1);
      expect(balance.skill.serveTimeStarStep).toBe(0.15);
      expect(balance.skill.starUpCups).toEqual([60, 120]);
      expect(balance.skill.maxStar).toBe(3);
      expect(balance.wage.popularityRef).toBe(50);
      expect(balance.wage.raiseRequestThreshold).toBe(0.05);
    });

    it('名片意向度（5.2、15.5）', () => {
      expect(balance.cards.initIntent).toBe(100);
      expect(balance.cards.weeklyDecay).toBe(-15);
      expect(balance.cards.hotBreedExtraDecay).toBe(-10);
      expect(balance.cards.shockDecay).toBe(-20);
      expect(balance.news.hotThreshold).toBe(1.3);
    });

    it('紧张度与广播（6.2、14.5）', () => {
      expect(balance.tension).toEqual({ min: 0, max: 100, ref: 50, daily: 3, badEvent: -25, goodEvent: 5 });
      expect(balance.broadcast.opportunityBase).toBe(0.4);
      expect(balance.broadcast.warningBase).toBe(0.3);
      expect(balance.broadcast.warningsPerWeek).toBe(2);
      expect(balance.broadcast.warningsPerDay).toBe(1);
      expect(balance.news.dailyNewsChance).toBe(0.12);
    });

    it('新闻回落（6.3）', () => {
      expect(balance.news.mMin).toBe(0.4);
      expect(balance.news.mMax).toBe(2.0);
      expect(balance.news.decayKeep).toBe(0.7);
      expect(balance.news.snapEpsilon).toBe(0.02);
      expect(balance.news.fadeThreshold).toBe(0.5);
      expect(balance.news.fadeChance).toBe(0.5);
    });

    it('心情、忠诚、请假（15.2）', () => {
      expect(balance.stats.min).toBe(0);
      expect(balance.stats.max).toBe(100);
      expect(balance.stats.lowMoodThreshold).toBe(30);
      expect(balance.stats.lowMoodSpeedMul).toBe(0.7);
      expect(balance.stats.lowLoyaltyThreshold).toBe(40);
      expect(balance.mood).toEqual({ workDay: -5, restDay: 15, complaint: -20, leaveChance: 0.2, complaintChancePerCup: 0.02 });
      expect(balance.loyalty).toEqual({ wageMet: 5, underpaidRatio: 0.8, underpaid: -10, underpaidUnionRage: 10, refuseRaise: -15 });
    });

    it('阴险狗（3.3、14.1、15.3）', () => {
      expect(balance.sly.stealRatio).toBe(0.1);
      expect(balance.sly.provokeChance).toBe(0.3);
      expect(balance.sly.provokeMood).toBe(-20);
      expect(balance.sly.soloAttrMul).toBe(0.8);
      expect(balance.sly.omenComplaintWindowDays).toBe(7);
      expect(balance.sly.omenComplaintCount).toBe(2);
      expect(balance.sly.omenMoodDropDays).toBe(3);
      expect(balance.sly.omenBoardGap).toBe(0.05);
      expect(balance.fragile.revealComplaints).toBe(2);
    });

    it('编制、扩店、面试者、越狱狗（5.1、15.4、15.6）', () => {
      expect(balance.shop.levels).toEqual([
        { level: 1, staffMax: 4, cardMax: 3 },
        { level: 2, staffMax: 6, cardMax: 5 },
      ]);
      expect(balance.shop.expandCost).toBe(3000);
      expect(balance.shop.expandUnlocks).toEqual(['coldbrew']);
      expect(balance.applicants.countMin).toBe(2);
      expect(balance.applicants.countMax).toBe(4);
      expect(balance.applicants.drinksMin).toBe(2);
      expect(balance.applicants.drinksMax).toBe(4);
      expect(balance.applicants.starWeights).toEqual([
        { star: 1, weight: 70 },
        { star: 2, weight: 25 },
        { star: 3, weight: 5 },
      ]);
      expect(balance.jailbreak).toEqual({
        weekGte: 3, weekLte: 6, chance: 0.25, trait: 'workhorse', star: 3, wageMul: 0.4,
        alertAfterWeeksMin: 2, alertAfterWeeksMax: 4,
      });
    });

    it('人事、工会、危机（15.5、15.7）', () => {
      expect(balance.hr).toEqual({
        severanceWeeks: 2, unpaidFireUnionRage: 40, unpaidFireIntent: -20, poachDelayDays: 3,
        poachRetainRaise: 0.1, poachRetainLoyalty: 20, topSellerM: 1.3, topSellerRaise: 0.2,
      });
      expect(balance.union).toEqual({ rageMin: 0, rageMax: 100, negotiateTrafficMul: 1.1, strikeDays: 3, strikeRageAfter: 50 });
      expect(balance.crisis).toEqual({ weeks: 2, hoursMul: 0.75, wageMul: 0.85, loyalty: -10, endAfterNegativeWeeks: 2 });
      expect(balance.board.lowEfficiency).toBe(2.0);
    });
  });

  describe('事件 events.json（spec 16.3）', () => {
    it('S0 阶段为数组（内容在 S4 填充）', () => {
      expect(Array.isArray(events)).toBe(true);
    });
  });

  describe('名字池 names.json（spec 15.4）', () => {
    it(`至少 ${balance.names.minPool} 个，无空白、无首尾空格、无重复`, () => {
      expect(names.length).toBeGreaterThanOrEqual(balance.names.minPool);
      for (const n of names) {
        expect(n.trim()).toBe(n);
        expect(n.length).toBeGreaterThan(0);
      }
      expect(new Set(names).size).toBe(names.length);
    });

    it('与 docs/name.xlsx 同步（npm run names 生成，不手改）', async () => {
      const { names: fromXlsx } = await loadNamesFromXlsx();
      expect(names).toEqual(fromXlsx);
    });
  });
});
