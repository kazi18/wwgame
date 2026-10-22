import { describe, expect, it } from 'vitest';
import { createGame } from '../../src/core';
import type { GameState } from '../../src/core/types';
import { SEED, deepClone, defaultConfig, runSteps, runToEnd } from './helpers';

describe('确定性与存档（spec 13、16.1；操作序列见 ASSUMPTIONS A07）', () => {
  it('#09 同一 seed、同一操作序列跑 8 周两次 → 两次 GameState 完全相同', () => {
    const a = runToEnd(createGame(SEED, defaultConfig), defaultConfig);
    const b = runToEnd(createGame(SEED, defaultConfig), defaultConfig);
    expect(a.phase).toBe('ended');
    expect(a).toEqual(b);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  it('#14 任意时刻 JSON 序列化后继续跑 7 天 → 与不经过序列化的结果完全相同', () => {
    const start = createGame(SEED, defaultConfig);
    const savePoints: { label: string; state: GameState }[] = [];
    savePoints.push({ label: '第 1 天 morning', state: start });
    const midWeek = runSteps(start, 3, defaultConfig);
    savePoints.push({ label: '周中 morning', state: midWeek });
    const weekly = runSteps(start, 7, defaultConfig);
    savePoints.push({ label: 'weekly', state: weekly });

    expect(midWeek.phase).toBe('morning');
    expect(weekly.phase).toBe('weekly');

    for (const { label, state } of savePoints) {
      const saved = JSON.stringify(state);
      const loaded = JSON.parse(saved) as GameState;
      const direct = runSteps(state, 7, defaultConfig);
      const viaSave = runSteps(loaded, 7, defaultConfig);
      expect(viaSave, label).toEqual(direct);
      expect(JSON.stringify(viaSave), label).toBe(JSON.stringify(direct));
      expect(JSON.stringify(state), `${label}：入参不被修改`).toBe(saved);
      expect(deepClone(direct), `${label}：结果可 JSON 往返`).toEqual(direct);
    }
  });
});
