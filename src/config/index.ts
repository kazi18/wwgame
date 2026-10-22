import type {
  BalanceConfig,
  BreedDef,
  DrinkDef,
  EventDef,
  GameConfig,
  NewsDef,
  TraitDef,
} from '../core/types';
import balance from './balance.json';
import breeds from './breeds.json';
import traits from './traits.json';
import drinks from './drinks.json';
import news from './news.json';
import events from './events.json';
import names from './names.json';

export const defaultConfig: GameConfig = {
  balance: balance as BalanceConfig,
  breeds: breeds as BreedDef[],
  traits: traits as TraitDef[],
  drinks: drinks as DrinkDef[],
  news: news as NewsDef[],
  events: events as EventDef[],
  names: names as string[],
};

/** 返回一份可随意修改的配置副本（测试里做局部覆盖用） */
export function cloneConfig(config: GameConfig = defaultConfig): GameConfig {
  return JSON.parse(JSON.stringify(config)) as GameConfig;
}
