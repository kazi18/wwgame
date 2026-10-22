# 实现假设清单

文档没写清楚的地方，按此实现，数值都放进配置。格式：编号 · 文档章节 · 假设 · 对应配置键。

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A01 | 6.3、14.5 | 新闻抽取概率 = 单条 weight ÷ 可抽新闻 weight 之和。权重初值见 6.3 表；节日新闻、热潮退烧不进随机池（weight = 0），分别由日历和退烧机制触发 | `news.json[].weight` |
| A02 | 6.3、14.4 | 新闻"N 周"持续 = 7N 天；"节日当周" = 7 天。退烧追加：涨幅 ≥ 0.5 的热潮结束时，以 0.5 概率追加 | `news.json[].holdDays`、`balance.news.fadeThreshold`、`balance.news.fadeChance` |
| A03 | 3.2 | 比熊"节日新闻的人气加成翻倍"：m = 1 + (M − 1) × 2（1.5 → 2.0），再截断到 [0.4, 2.0] | `breeds.json[bichon].perk.festivalBoostMul` |
| A04 | 3.2、6.4、14.5 | 柴犬"走红概率 ×2"同时作用于"网上走红"事件和"表情包走红"新闻的权重，共用一个系数 | `breeds.json[shiba].perk.viralWeightMul` |
| A05 | 3.3 | 佛系的"很稳、不太卖力"没有数值，除 c / s 外无额外效果；高情商"客人更爱指名"只体现在 c = 1.4 上 | `traits.json` |
| A06 | 14.3 | 期望值模式下，开局狗不会做卡布奇诺，但该饮品解锁后仍按点单权重计入客单价（不算流失），与 Excel 第 2 周一致 | — |
| A07 | 17 #09、#14 | 测试用的操作序列 = 全部选默认：每天 openShop → finishDay，周结算 nextWeek；种子固定。#14 的存档点取第 1 天 morning、周中某天 morning、weekly 阶段 | — |
| A08 | 14.5 | "当天可能无事件"只作用于资讯栏位：EVT_NONE 和资讯类事件放在同一个池里按 weight 抽；机会、预警仍按 14.5 原有的概率门判定 | `events.json[EVT_NONE].weight` |
| A09 | 15.1 | 随机种子为 0 ~ 2³² − 1 的整数；留空时由界面（src/ui/）生成，内核不生成种子 | — |
| A10 | 15.1 | 开局狗按 15.4 面试者规则随机品种和性格，但技能固定为 3 款开局饮品全 1★（不按 15.4 抽 2–4 款、不抽 2★/3★）；泰迪套用品种特点，拿铁 2★ | `balance.start.dogDrinks` |
| A11 | 15.4 | 名字池用完时（同局已用完全部名字），在名字后加序号兜底（如"豆豆2"），保证不重复且不报错；config 测试要求池子 ≥ 40 个且无重复 | `balance.names.minPool` |
| A12 | 15.4 | `docs/name.xlsx` 去重按去掉首尾空格后的完全相同判断（不做简繁、全半角归一） | — |
| A13 | 14.3、17.1 | 期望值模式的夹具加 `calendarNews` 开关，Excel 对账夹具为 false；正常模式不受影响 | `fixture.calendarNews` |
| A14 | 15.4、16.2 | 名字池完全来自 `docs/name.xlsx`：`npm run names`（`scripts/names.ts`，用 exceljs 读取）生成 `src/config/names.json`；A1 表头不是 `name` 时报错；不足 minPool 时打印警告。config 测试校验 names.json 与 xlsx 清洗结果完全一致 | `balance.names.minPool` |
| A15 | 17 #15 | #15 是对 `src/core/` 的静态扫描，S0 骨架即满足，故 S0 门禁为"#01–#14 失败、#15 通过"。扫描前去掉注释 | — |
| A16 | 17 #06、#07、#12 | 这三条直接测内核子模块：`decayBreedM(entry, config)`（src/core/news.ts）、`weeklyIntentChange(intent, breedM, config)`（src/core/cards.ts）、`clampStat(value, config)`（src/core/stats.ts），以便 S1 不依赖周结算就能通过 | — |
| A17 | 16、14.3 | 内核接口：config 一律显式传入、不存进 state。`applyAction(state, action, config) → { state, error? }`；`advanceDay(state, config)`：morning 按默认操作开店 + 营业 + 日结到下一天 morning 或 weekly，weekly 执行 nextWeek，ended 原样返回，未处理弹窗按 default；`getDerived(state, config) → { dogs: {id: {avgStar, skillCoef, p, attr, expectedWage, weeksEmployed}}, shiftAttrSum, expectedTraffic }`；`runExpected(config, fixture) → { weeks[], total, profitMargin, wageRatio }`，比率为小数 | — |
| A18 | 17 #10 | 每周与合计按相对误差 < 0.5% 判定（14.3 原文）；整体净利率、工资占比按百分数比较到 1 位小数（文档只给到 1 位）。其余用例用 toBeCloseTo 2 位 | `fixture.tolerance` |
| A19 | 3.3、15.3 | 抢功 = 转移：同事 boardRevenue −10%，阴险狗 boardRevenue +同额，排行榜合计仍等于店铺营收；revenue（实际出品）不变 | `balance.sly.stealRatio` |
| A20 | 13、14.2 | `today` 在 openShop 时清零，日结后保留到下一次开店（weekly 阶段仍可读最后一天）；营收、饮品成本在每天日结时计入 gold，工资在周结算第 1 步扣 | — |
| A21 | 16.2 | balance.json 收录第四部分出现的全部数值：16.2 点名的 9 个键放顶层，其余按模块分组（time/start/skill/wage/stats/mood/loyalty/sly/fragile/news/cards/tension/broadcast/shop/applicants/jailbreak/hr/union/crisis/board/names） | `balance.*` |
| A22 | 3.2、3.3 | 品种特点 / 性格效果用结构化数值字段存，附 `desc` 文字；品种特点放 `breeds[].perk`，性格效果放 `traits[].effects`，阴险狗的数值放 `balance.sly`。伪装显示名放 `traits[].disguiseName`（细腻 / 精明） | `breeds[].perk.*`、`traits[].effects.*` |
| A23 | 6.3、14.4 | 节日新闻只配两条：第 4 周情人节 → 比熊、第 8 周春节 → 田园犬；"圣诞"在 8 周内无对应周，不触发。新闻用 `trigger`（random/calendar/fade）区分来源，日历周写在 `calendarWeek` | `news[].trigger`、`news[].calendarWeek` |
| A24 | 16.3、14.5 | S0 的 events.json 为空数组；EVT_NONE 及其权重在 S4 与 3 条示例事件一起加入 | `events.json` |
| A25 | 17.1 | 夹具格式：`startDogs`（固定 id 与名字，`star` 为全部饮品的初始星级）、`schedule`（16.3 效果格式，`week` 为生效周）、`expected`（17.1 表格）、`tolerance`。`tests/fixtures/` 与 `tests/acceptance/` 同样锁定 | `fixture.*` |
| A26 | 16.1 | `Dog.stars` / `cups` 按 16.1 覆盖全部 6 款饮品；不会做的饮品填 1★ / 0 杯，规则只看 `drinks` 列表 | — |
| A27 | 4.5、16.1 | WeekReport 字段：week、customers、lost、revenue、drinkCost、wages、otherIncome、otherCost、profit（= revenue − drinkCost − wages − otherCost + otherIncome）、goldEnd、profitMargin、wageRatio、board[]（dogId、name、served、revenue、boardRevenue、contractWage、efficiency、complaints） | — |
