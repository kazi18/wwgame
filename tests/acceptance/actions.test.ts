import { describe, expect, it } from 'vitest';
import { applyAction, createGame } from '../../src/core';
import { SEED, deepClone, defaultConfig } from './helpers';

describe('操作校验（spec 13.1、16.4）', () => {
  it('#13 在 morning 阶段发 hire → 返回 error，state 与调用前深度相等', () => {
    const state = createGame(SEED, defaultConfig);
    expect(state.phase).toBe('morning');
    const before = deepClone(state);

    const applicantId = state.applicants[0]?.id ?? 'no-such-applicant';
    const result = applyAction(state, { type: 'hire', applicantId }, defaultConfig);

    expect(typeof result.error).toBe('string');
    expect(result.error).not.toBe('');
    expect(result.state).toEqual(before);
    expect(state).toEqual(before);
  });
});
