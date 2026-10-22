import type { GameConfig } from './types';

/** 5.2 名片意向度每周变化：−15；该品种 m ≥ 1.3 再 −10；截断到 [0, 100] */
export function weeklyIntentChange(intent: number, breedM: number, config: GameConfig): number {
  void intent;
  void breedM;
  void config;
  throw new Error('not implemented');
}
