/**
 * 规则内核类型定义（spec 16.1、16.3、16.4）。
 * 所有类型都是纯数据：不含函数、类实例、Date，保证 GameState 可 JSON 序列化。
 */

// ───────────── 基础 ID（spec 12） ─────────────

export type BreedId =
  | 'teddy'
  | 'tianyuan'
  | 'bichon'
  | 'golden'
  | 'corgi'
  | 'shiba'
  | 'dachs_long'
  | 'dachs_short';
export type TraitId = 'eq_high' | 'workhorse' | 'chill' | 'fragile' | 'sly';
/** 伪装后的表面性格：玻璃心 → 细腻，阴险 → 精明 */
export type DisguiseId = 'refined' | 'shrewd';
export type ShownTrait = TraitId | DisguiseId;
export type DrinkId = 'espresso' | 'americano' | 'latte' | 'cappuccino' | 'mocha' | 'coldbrew';
export type Star = 1 | 2 | 3;
export type Phase = 'morning' | 'open' | 'dayEnd' | 'weekly' | 'ended';
export type ShopLevel = 1 | 2;

/** 饮品分组：热饮 = 冷萃以外；奶咖 = 拿铁、卡布奇诺、摩卡（spec 4.1） */
export type DrinkGroup = 'hot' | 'milk';
export type DrinkTarget = DrinkId | DrinkGroup;
export type BreedTarget = BreedId | 'small' | 'random2' | 'lastHot';

// ───────────── 效果与条件（spec 16.3） ─────────────

export type Effect =
  | { type: 'trafficMul'; value: number; days: number }
  | { type: 'demandMul'; drink: DrinkTarget; value: number; days: number }
  | { type: 'breedM'; breed: BreedTarget; value: number; holdDays: number }
  | { type: 'costMul'; value: number; days: number; drinks?: DrinkTarget[] }
  | {
      type: 'dogStat';
      target: 'all' | 'random' | 'selected' | 'top';
      stat: 'mood' | 'loyalty' | 'attr' | 'speed';
      delta?: number;
      mul?: number;
      days?: number;
    }
  | { type: 'gold'; value: number };

export type EffectType = Effect['type'];

/** condition 只允许这些键，全部为"与"关系 */
export interface Condition {
  weekGte?: number;
  weekLte?: number;
  anyDogLoyaltyLt?: number;
  hasDrink?: DrinkId;
  shopLevel?: ShopLevel;
  flag?: string;
  notFlag?: string;
}

export interface OptionCheck {
  stat: 'attr' | 'avgStar' | 'shiftAvgStar';
  gte: number;
}

export interface EventOption {
  label: string;
  cost?: number;
  needDog?: boolean;
  effects?: Effect[];
  check?: OptionCheck;
  pass?: Effect[];
  fail?: Effect[];
}

export type EventTag = 'news' | 'opportunity' | 'warning';

export interface EventDef {
  id: string;
  tag: EventTag;
  title: string;
  condition?: Condition;
  weight: number;
  cooldownDays: number;
  delayDays?: number;
  default: Effect[];
  options?: EventOption[];
  scripted?: boolean;
}

// ───────────── 运行时状态（spec 16.1） ─────────────

/** 带剩余天数的临时修正（吸引力 / 速度） */
export interface Mod {
  id: string;
  source: string;
  mul: number;
  daysLeft: number;
  drinks?: DrinkId[];
}

export interface DogWeek {
  served: number;
  revenue: number;
  boardRevenue: number;
  shiftDays: number;
}

export interface Dog {
  id: string;
  name: string;
  breed: BreedId;
  trait: TraitId;
  shownTrait: ShownTrait;
  drinks: DrinkId[];
  stars: Record<DrinkId, Star>;
  cups: Record<DrinkId, number>;
  mood: number;
  loyalty: number;
  contractWage: number;
  hiredWeek: number;
  onShift: boolean;
  onLeave: boolean;
  /** 每次被投诉的日序号 */
  complaintsLog: number[];
  week: DogWeek;
  attrMods: Mod[];
  speedMods: Mod[];
}

export interface Card {
  dog: Omit<Dog, 'mood' | 'loyalty' | 'contractWage'>;
  intent: number;
}

export type PendingKind = 'raise' | 'poach' | 'topSeller' | 'union' | 'crisis' | 'event';

/** 等玩家处理的弹窗决策 */
export interface Pending {
  id: string;
  kind: PendingKind;
  dogId?: string;
  eventId?: string;
  options: string[];
  defaultOption: string;
  expiresPhase: Phase;
}

export interface BreedNewsState {
  m: number;
  holdDaysLeft: number;
}

export interface ActiveEffect {
  id: string;
  /** 来源：事件 id / 新闻 id / 夹具排程等 */
  sourceId: string;
  effect: Effect;
  /** 距生效还有几天（0 = 已生效） */
  startsInDays: number;
  /** 生效后剩余天数 */
  daysLeft: number;
  dogId?: string;
}

export interface Broadcast {
  id: string;
  day: number;
  tag: EventTag;
  text: string;
  eventId?: string;
  newsId?: string;
  pendingId?: string;
}

export interface LostCount {
  noSkill: number;
  busy: number;
}

export interface TodayStats {
  customers: number;
  lost: LostCount;
  revenue: number;
  cost: number;
}

/** 个人看板一行（spec 4.5） */
export interface BoardEntry {
  dogId: string;
  name: string;
  served: number;
  /** 实际出品营收 */
  revenue: number;
  /** 排行榜营收（含阴险狗抢功） */
  boardRevenue: number;
  contractWage: number;
  /** 人效比 = 个人营收 ÷ 合同工资 */
  efficiency: number;
  complaints: number;
}

export interface WeekReport {
  week: number;
  customers: number;
  lost: LostCount;
  revenue: number;
  drinkCost: number;
  wages: number;
  otherIncome: number;
  otherCost: number;
  /** revenue − drinkCost − wages − otherCost + otherIncome */
  profit: number;
  goldEnd: number;
  /** profit ÷ revenue（小数） */
  profitMargin: number;
  /** wages ÷ revenue（小数） */
  wageRatio: number;
  board: BoardEntry[];
}

export interface GameState {
  seed: number;
  rngState: number;
  phase: Phase;
  day: number;
  week: number;
  gold: number;
  shopLevel: ShopLevel;
  dogs: Dog[];
  cards: Card[];
  applicants: Dog[];
  pending: Pending[];
  breedM: Record<BreedId, BreedNewsState>;
  lastHotBreed: BreedId | null;
  tension: number;
  unionRage: number;
  crisis: null | { weeksLeft: number };
  activeEffects: ActiveEffect[];
  cooldowns: Record<string, number>;
  today: TodayStats;
  broadcasts: Broadcast[];
  history: WeekReport[];
  flags: Record<string, boolean | number>;
  /** 给界面显示的事件流水，内核只追加 */
  log: string[];
}

// ───────────── 玩家操作（spec 16.4） ─────────────

export type Action =
  | { type: 'setShift'; dogId: string; on: boolean }
  | { type: 'answer'; pendingId: string; option: string; dogId?: string }
  | { type: 'investigate'; dogId: string }
  | { type: 'openShop' }
  | { type: 'finishDay' }
  | { type: 'hire'; applicantId: string }
  | { type: 'keepCard'; applicantId: string }
  | { type: 'rejectApplicant'; applicantId: string }
  | { type: 'inviteCard'; cardIndex: number }
  | { type: 'fire'; dogId: string; pay: boolean }
  | { type: 'expandShop' }
  | { type: 'nextWeek' };

export type ActionType = Action['type'];

export interface ActionResult {
  state: GameState;
  error?: string;
}

// ───────────── 配置表（spec 16.2） ─────────────

export interface BreedPerk {
  desc: string;
  starBonus?: { drinks: DrinkId[]; value: number };
  moodLossMul?: number;
  festivalBoostMul?: number;
  forceTrait?: { trait: TraitId; chance: number };
  attrMul?: number;
  speedMul?: number;
  viralWeightMul?: number;
  priceMul?: { drinks: DrinkId[]; value: number };
  drinkSpeedMul?: Partial<Record<DrinkId, number>>;
}

export interface BreedDef {
  id: BreedId;
  name: string;
  p0: number;
  baseWage: number;
  size: 'small' | 'other';
  perk: BreedPerk;
}

export interface TraitEffects {
  desc: string;
  shiftMatesMoodPerDay?: number;
  speedMul?: number;
  moodLossMul?: number;
  complaintMood?: number;
  leaveChance?: number;
}

export interface TraitDef {
  id: TraitId;
  name: string;
  c: number;
  s: number;
  disguiseAs: DisguiseId | null;
  disguiseName?: string;
  effects: TraitEffects;
}

export interface DrinkDef {
  id: DrinkId;
  name: string;
  cost: number;
  price: number;
  /** 出品基础时长（分钟） */
  baseTime: number;
  orderWeight: number;
  /** 第几周解锁；null = 扩店解锁 */
  unlockWeek: number | null;
  tags: DrinkGroup[];
}

export type NewsTrigger = 'random' | 'calendar' | 'fade';

export interface NewsDef {
  id: string;
  title: string;
  breeds: BreedId[] | 'small' | 'random2' | 'lastHot';
  m: number;
  holdDays: number;
  /** 随机池权重；不进随机池的为 0 */
  weight: number;
  trigger: NewsTrigger;
  /** 日历新闻在第几周触发 */
  calendarWeek?: number;
  /** 节日新闻（比熊加成翻倍） */
  festival?: boolean;
  /** "走红"类（柴犬权重 ×2） */
  viral?: boolean;
}

export interface ShopLevelDef {
  level: ShopLevel;
  staffMax: number;
  cardMax: number;
}

export interface BalanceConfig {
  baseTraffic: number;
  refAttr: number;
  trafficElasticity: number;
  nominateRatio: number;
  capRatio: number;
  wageStarStep: number;
  slyRaise: number;
  slyRaiseEvery: number;
  startGold: number;
  time: { minutesPerDay: number; daysPerWeek: number; totalWeeks: number; firstDay: number };
  start: {
    dogCount: number;
    dogDrinks: DrinkId[];
    dogStar: Star;
    mood: number;
    loyalty: number;
    hiredWeek: number;
    tension: number;
    unionRage: number;
    shopLevel: ShopLevel;
  };
  skill: {
    minStar: Star;
    maxStar: Star;
    attrStarStep: number;
    serveTimeStarStep: number;
    starUpCups: number[];
  };
  wage: { popularityRef: number; raiseRequestThreshold: number };
  stats: {
    min: number;
    max: number;
    lowMoodThreshold: number;
    lowMoodSpeedMul: number;
    lowLoyaltyThreshold: number;
  };
  mood: {
    workDay: number;
    restDay: number;
    complaint: number;
    leaveChance: number;
    complaintChancePerCup: number;
  };
  loyalty: {
    wageMet: number;
    underpaidRatio: number;
    underpaid: number;
    underpaidUnionRage: number;
    refuseRaise: number;
  };
  sly: {
    stealRatio: number;
    provokeChance: number;
    provokeComplaints: number;
    provokeMood: number;
    soloAttrMul: number;
    omenComplaintWindowDays: number;
    omenComplaintCount: number;
    omenMoodDropDays: number;
    omenBoardGap: number;
  };
  fragile: { revealComplaints: number };
  news: {
    mMin: number;
    mMax: number;
    mDefault: number;
    decayKeep: number;
    snapEpsilon: number;
    hotThreshold: number;
    fadeThreshold: number;
    fadeChance: number;
    dailyNewsChance: number;
  };
  cards: {
    initIntent: number;
    weeklyDecay: number;
    hotBreedExtraDecay: number;
    shockDecay: number;
    intentMin: number;
    intentMax: number;
  };
  tension: { min: number; max: number; ref: number; daily: number; badEvent: number; goodEvent: number };
  broadcast: {
    opportunityBase: number;
    warningBase: number;
    warningsPerWeek: number;
    warningsPerDay: number;
    crisisPopupsPerWeek: number;
  };
  shop: { levels: ShopLevelDef[]; expandCost: number; expandUnlocks: DrinkId[] };
  applicants: {
    countMin: number;
    countMax: number;
    drinksMin: number;
    drinksMax: number;
    starWeights: { star: Star; weight: number }[];
  };
  jailbreak: {
    weekGte: number;
    weekLte: number;
    chance: number;
    trait: TraitId;
    star: Star;
    wageMul: number;
    alertAfterWeeksMin: number;
    alertAfterWeeksMax: number;
  };
  hr: {
    severanceWeeks: number;
    unpaidFireUnionRage: number;
    unpaidFireIntent: number;
    poachDelayDays: number;
    poachRetainRaise: number;
    poachRetainLoyalty: number;
    topSellerM: number;
    topSellerRaise: number;
  };
  union: {
    rageMin: number;
    rageMax: number;
    negotiateTrafficMul: number;
    strikeDays: number;
    strikeRageAfter: number;
  };
  crisis: { weeks: number; hoursMul: number; wageMul: number; loyalty: number; endAfterNegativeWeeks: number };
  board: { lowEfficiency: number };
  names: { minPool: number };
}

export interface GameConfig {
  balance: BalanceConfig;
  breeds: BreedDef[];
  traits: TraitDef[];
  drinks: DrinkDef[];
  news: NewsDef[];
  events: EventDef[];
  names: string[];
}

// ───────────── 派生数值（spec 14.1，getDerived 的返回） ─────────────

export interface DogDerived {
  avgStar: number;
  skillCoef: number;
  /** 当前人气 p = p0 × m */
  p: number;
  attr: number;
  expectedWage: number;
  weeksEmployed: number;
}

export interface Derived {
  dogs: Record<string, DogDerived>;
  /** 当班（且未请假）狗的吸引力之和 */
  shiftAttrSum: number;
  /** 期望日客流 = baseTraffic × (ΣA / refAttr)^elasticity × trafficMul */
  expectedTraffic: number;
}

// ───────────── 期望值模式（spec 14.3、17.1） ─────────────

export interface FixtureDog {
  id: string;
  name: string;
  breed: BreedId;
  trait: TraitId;
  shownTrait: ShownTrait;
  drinks: DrinkId[];
  /** 全部饮品的初始星级（不套用品种特点） */
  star: Star;
  mood: number;
  loyalty: number;
  hiredWeek: number;
}

export interface FixtureScheduleItem {
  week: number;
  note: string;
  effect: Effect;
}

export interface ExpectedWeekRow {
  week: number;
  revenue: number;
  drinkCost: number;
  wages: number;
  profit: number;
  goldEnd: number;
}

export interface ExpectedTotals {
  revenue: number;
  drinkCost: number;
  wages: number;
  profit: number;
}

export interface ExpectedFixture {
  name: string;
  source: string;
  weeks: number;
  startGold: number;
  baseTraffic: number;
  calendarNews: boolean;
  allOnShift: boolean;
  startDogs: FixtureDog[];
  schedule: FixtureScheduleItem[];
  /** 对账允许的相对误差 */
  tolerance: number;
  expected: {
    weeks: ExpectedWeekRow[];
    total: ExpectedTotals;
    profitMarginPct: number;
    wageRatioPct: number;
  };
}

export interface ExpectedResult {
  weeks: ExpectedWeekRow[];
  total: ExpectedTotals;
  /** 整体净利率（小数） */
  profitMargin: number;
  /** 整体工资占营收（小数） */
  wageRatio: number;
}
