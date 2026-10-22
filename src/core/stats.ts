import type { GameConfig } from './types';

/** 12：心情 / 忠诚为整数，越界截断到 [stats.min, stats.max] */
export function clampStat(value: number, config: GameConfig): number {
  void value;
  void config;
  throw new Error('not implemented');
}
