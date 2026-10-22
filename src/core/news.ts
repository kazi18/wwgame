import type { BreedNewsState, GameConfig } from './types';

/** 6.3 周结算回落：持续期结束后 m ← 1 + (m − 1) × decayKeep，|m − 1| < snapEpsilon 归 1 */
export function decayBreedM(entry: BreedNewsState, config: GameConfig): BreedNewsState {
  void entry;
  void config;
  throw new Error('not implemented');
}
