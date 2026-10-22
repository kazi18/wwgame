import type {
  Action,
  ActionResult,
  Derived,
  ExpectedFixture,
  ExpectedResult,
  GameConfig,
  GameState,
} from './types';

export type * from './types';
export { decayBreedM } from './news';
export { weeklyIntentChange } from './cards';
export { clampStat } from './stats';

/** 按 15.1 生成开局状态，phase = 'morning' */
export function createGame(seed: number, config: GameConfig): GameState {
  void seed;
  void config;
  throw new Error('not implemented');
}

/** 16.4：不允许的操作返回 { state, error }，不改状态、不抛异常 */
export function applyAction(state: GameState, action: Action, config: GameConfig): ActionResult {
  void state;
  void action;
  void config;
  throw new Error('not implemented');
}

/**
 * 按默认操作推进一步：
 * morning → 开店、营业、日结 → 下一天 morning 或 weekly；weekly → nextWeek；ended 原样返回。
 * 未处理的弹窗按 default 结算。
 */
export function advanceDay(state: GameState, config: GameConfig): GameState {
  void state;
  void config;
  throw new Error('not implemented');
}

/** 14.3 期望值模式：不掷骰子，按夹具排程计算 */
export function runExpected(config: GameConfig, fixture: ExpectedFixture): ExpectedResult {
  void config;
  void fixture;
  throw new Error('not implemented');
}

/** 14.1 派生数值，每次实时计算 */
export function getDerived(state: GameState, config: GameConfig): Derived {
  void state;
  void config;
  throw new Error('not implemented');
}
