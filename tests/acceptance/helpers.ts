/**
 * 验收测试辅助函数。只负责"搭场景"，不含任何规则计算。
 */
import { advanceDay, createGame } from '../../src/core';
import type { BreedId, Dog, DrinkId, GameConfig, GameState, ShownTrait, Star, TraitId } from '../../src/core/types';
import { cloneConfig, defaultConfig } from '../../src/config';

export { cloneConfig, defaultConfig };

export const ALL_DRINKS: DrinkId[] = ['espresso', 'americano', 'latte', 'cappuccino', 'mocha', 'coldbrew'];
export const START_DRINKS: DrinkId[] = ['espresso', 'americano', 'latte'];
export const SEED = 20261021;

export interface DogSpec {
  id?: string;
  name?: string;
  breed: BreedId;
  trait: TraitId;
  shownTrait?: ShownTrait;
  drinks?: DrinkId[];
  star?: Star;
  hiredWeek?: number;
  mood?: number;
  loyalty?: number;
  onShift?: boolean;
}

export function makeDog(spec: DogSpec): Dog {
  const star: Star = spec.star ?? 1;
  const stars = {} as Record<DrinkId, Star>;
  const cups = {} as Record<DrinkId, number>;
  for (const d of ALL_DRINKS) {
    stars[d] = star;
    cups[d] = 0;
  }
  return {
    id: spec.id ?? `t_${spec.breed}_${spec.trait}`,
    name: spec.name ?? `${spec.breed}-${spec.trait}`,
    breed: spec.breed,
    trait: spec.trait,
    shownTrait: spec.shownTrait ?? spec.trait,
    drinks: spec.drinks ?? [...START_DRINKS],
    stars,
    cups,
    mood: spec.mood ?? 70,
    loyalty: spec.loyalty ?? 60,
    contractWage: 0,
    hiredWeek: spec.hiredWeek ?? 1,
    onShift: spec.onShift ?? true,
    onLeave: false,
    complaintsLog: [],
    week: { served: 0, revenue: 0, boardRevenue: 0, shiftDays: 0 },
    attrMods: [],
    speedMods: [],
  };
}

/** 用 createGame 开局后替换员工、清掉临时效果，并按需设置品种 m */
export function stateWithDogs(
  dogs: Dog[],
  opts: { config?: GameConfig; seed?: number; breedM?: Partial<Record<BreedId, number>> } = {},
): GameState {
  const config = opts.config ?? defaultConfig;
  const base = createGame(opts.seed ?? SEED, config);
  const breedM = { ...base.breedM };
  for (const [breed, m] of Object.entries(opts.breedM ?? {}) as [BreedId, number][]) {
    breedM[breed] = { m, holdDaysLeft: 0 };
  }
  return { ...base, dogs, activeEffects: [], breedM };
}

export function deepClone<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T;
}

/** 连续调用 advanceDay n 次 */
export function runSteps(state: GameState, n: number, config: GameConfig = defaultConfig): GameState {
  let s = state;
  for (let i = 0; i < n; i++) s = advanceDay(s, config);
  return s;
}

/** 一直按默认操作推进到 ended（带步数上限防死循环） */
export function runToEnd(state: GameState, config: GameConfig = defaultConfig, maxSteps = 500): GameState {
  let s = state;
  for (let i = 0; i < maxSteps && s.phase !== 'ended'; i++) s = advanceDay(s, config);
  return s;
}
