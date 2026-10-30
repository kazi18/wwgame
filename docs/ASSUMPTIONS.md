# 实现假设清单

文档没写清楚的地方，按此实现，数值都放进配置。格式：编号 · 文档章节 · 假设 · 对应配置键 · v2.1 状态。

> A01–A30 写于 spec v1.x（TypeScript），"章节"列是旧版章节号，原文保留不改。spec 升级到 v2.1（Go）后逐条核对，结果写在"v2.1 状态"列：
> - **仍适用**：v2.1 仍按此执行（括号内为 v2.1 对应章节）
> - **已写入规格**：v2.1 已明确写出该规则，以 spec 为准，本条不再作为假设
> - **作废**：与 v2.1 冲突或只针对旧技术栈，不再执行
>
> 新假设从 A31 起编号。

| 编号 | 章节 | 假设 | 配置键 | v2.1 状态 |
|---|---|---|---|---|
| A01 | 6.3、14.5 | 新闻抽取概率 = 单条 weight ÷ 可抽新闻 weight 之和。权重初值见 6.3 表；节日新闻、热潮退烧不进随机池（weight = 0），分别由日历和退烧机制触发 | `news.json[].weight` | 已写入规格（3.10、3.11 新闻表） |
| A02 | 6.3、14.4 | 新闻"N 周"持续 = 7N 天；"节日当周" = 7 天。退烧追加：涨幅 ≥ 0.5 的热潮结束时，以 0.5 概率追加 | `news.json[].holdDays`、`balance.news.fadeThreshold`、`balance.news.fadeChance` | 已写入规格（3.11：持续天数直接给出，退烧为 m ≥ 1.5 时 50%）；配置键按 v2.1 重新命名 |
| A03 | 3.2 | 比熊"节日新闻的人气加成翻倍"：m = 1 + (M − 1) × 2（1.5 → 2.0），再截断到 [0.4, 2.0] | `breeds.json[bichon].perk.festivalBoostMul` | 已写入规格（3.11 比熊特点、新闻触发截断） |
| A04 | 3.2、6.4、14.5 | 柴犬"走红概率 ×2"同时作用于"网上走红"事件和"表情包走红"新闻的权重，共用一个系数 | `breeds.json[shiba].perk.viralWeightMul` | 仍适用，待 S5 确认（3.3、3.10、3.12 三处说法不一致） |
| A05 | 3.3 | 佛系的"很稳、不太卖力"没有数值，除 c / s 外无额外效果；高情商"客人更爱指名"只体现在 c = 1.4 上 | `traits.json` | 已写入规格（3.3 性格表：佛系无额外效果；高情商为同班心情 +2） |
| A06 | 14.3 | 期望值模式下，开局狗不会做卡布奇诺，但该饮品解锁后仍按点单权重计入客单价（不算流失），与 Excel 第 2 周一致 | — | 已写入规格（3.14 客单价按已解锁饮品加权） |
| A07 | 17 #09、#14 | 测试用的操作序列 = 全部选默认：每天 openShop → finishDay，周结算 nextWeek；种子固定。#14 的存档点取第 1 天 morning、周中某天 morning、weekly 阶段 | — | 作废（v2.1 无 weekly 阶段；操作序列见 2.5 `AdvanceDay`） |
| A08 | 14.5 | "当天可能无事件"只作用于资讯栏位：EVT_NONE 和资讯类事件放在同一个池里按 weight 抽；机会、预警仍按 14.5 原有的概率门判定 | `events.json[EVT_NONE].weight` | 已写入规格（3.10 晨报生成） |
| A09 | 15.1 | 随机种子为 0 ~ 2³² − 1 的整数；留空时由界面（src/ui/）生成，内核不生成种子 | — | 已写入规格（2.5 `CreateGame(seed uint32)`、3.13） |
| A10 | 15.1 | 开局狗按 15.4 面试者规则随机品种和性格，但技能固定为 3 款开局饮品全 1★（不按 15.4 抽 2–4 款、不抽 2★/3★）；泰迪套用品种特点，拿铁 2★ | `balance.start.dogDrinks` | 已写入规格（3.13 开局）；配置键按 v2.1 重新命名 |
| A11 | 15.4 | 名字池用完时（同局已用完全部名字），在名字后加序号兜底（如"豆豆2"），保证不重复且不报错；config 测试要求池子 ≥ 40 个且无重复 | `balance.names.minPool` | 仍适用（3.8、4.3）；配置键按 v2.1 重新命名 |
| A12 | 15.4 | `docs/name.xlsx` 去重按去掉首尾空格后的完全相同判断（不做简繁、全半角归一） | — | 仍适用（4.3；源表路径改为 `xlsx/name.xlsx`） |
| A13 | 14.3、17.1 | 期望值模式的夹具加 `calendarNews` 开关，Excel 对账夹具为 false；正常模式不受影响 | `fixture.calendarNews` | 已写入规格（3.14、6.2） |
| A14 | 15.4、16.2、16.5 | 名字池完全来自 `xlsx/name.xlsx`：先由 `python3 scripts/xlsx2xml.py`（`npm run xlsx2xml`，openpyxl）导出 `resource/name.xml`，再由 `npm run names`（`scripts/names.ts`，用 `scripts/xml.ts` 解析）生成 `src/config/names.json`；xml 字段名不是 `name` 时报错；不足 minPool 时打印警告。config 测试校验 names.json 与 xml 清洗结果完全一致 | `balance.names.minPool` | 作废（v2.1 改为 `tools/xlsx2xml.py` + Go 的 `tools/names`，见 2.8、4.3） |
| A15 | 17 #15 | #15 是对 `src/core/` 的静态扫描，S0 骨架即满足，故 S0 门禁为"#01–#14 失败、#15 通过"。扫描前去掉注释 | — | 作废（v2.1 的 #15 改为调用 `tools/checkrules`，S0 门禁另行记录） |
| A16 | 17 #06、#07、#12 | 这三条直接测内核子模块：`decayBreedM(entry, config)`（src/core/news.ts）、`weeklyIntentChange(intent, breedM, config)`（src/core/cards.ts）、`clampStat(value, config)`（src/core/stats.ts），以便 S1 不依赖周结算就能通过 | — | 作废（TS 接口；v2.1 的测试钩子另行记录） |
| A17 | 16、14.3 | 内核接口：config 一律显式传入、不存进 state。`applyAction(state, action, config) → { state, error? }`；`advanceDay(state, config)`：morning 按默认操作开店 + 营业 + 日结到下一天 morning 或 weekly，weekly 执行 nextWeek，ended 原样返回，未处理弹窗按 default；`getDerived(state, config) → { dogs: {id: {avgStar, skillCoef, p, attr, expectedWage, weeksEmployed}}, shiftAttrSum, expectedTraffic }`；`runExpected(config, fixture) → { weeks[], total, profitMargin, wageRatio }`，比率为小数 | — | 作废（v2.1 接口见 2.5） |
| A18 | 17 #10 | 每周与合计按相对误差 < 0.5% 判定（14.3 原文）；整体净利率、工资占比按百分数比较到 1 位小数（文档只给到 1 位）。其余用例用 toBeCloseTo 2 位 | `fixture.tolerance` | 作废（v2.1 6.1 统一用相对误差 0.5% 的 `approx`） |
| A19 | 3.3、15.3 | 抢功 = 转移：同事 boardRevenue −10%，阴险狗 boardRevenue +同额，排行榜合计仍等于店铺营收；revenue（实际出品）不变 | `balance.sly.stealRatio` | 已写入规格（3.9 抢功）；配置键为 `balance.slySteal` |
| A20 | 13、14.2 | `today` 在 openShop 时清零，日结后保留到下一次开店（weekly 阶段仍可读最后一天）；营收、饮品成本在每天日结时计入 gold，工资在周结算第 1 步扣 | — | 作废（与 v2.1 3.2 冲突：`today` 在早晨第 ② 步清零；营收在 openShop 时入账） |
| A21 | 16.2 | balance.json 收录第四部分出现的全部数值：16.2 点名的 9 个键放顶层，其余按模块分组（time/start/skill/wage/stats/mood/loyalty/sly/fragile/news/cards/tension/broadcast/shop/applicants/jailbreak/hr/union/crisis/board/names） | `balance.*` | 作废（v2.1 0.2 规定 `cfg:balance.xxx` 为 balance.json 的顶层字段） |
| A22 | 3.2、3.3 | 品种特点 / 性格效果用结构化数值字段存，附 `desc` 文字；品种特点放 `breeds[].perk`，性格效果放 `traits[].effects`，阴险狗的数值放 `balance.sly`。伪装显示名放 `traits[].disguiseName`（细腻 / 精明） | `breeds[].perk.*`、`traits[].effects.*` | 部分适用：结构化数值字段仍用（3.3）；`desc`、伪装显示名等文字改放 lines.json（4.3）；阴险狗数值改为 balance 顶层键 |
| A23 | 6.3、14.4 | 节日新闻只配两条：第 4 周情人节 → 比熊、第 8 周春节 → 田园犬；"圣诞"在 8 周内无对应周，不触发。新闻用 `trigger`（random/calendar/fade）区分来源，日历周写在 `calendarWeek` | `news[].trigger`、`news[].calendarWeek` | 已写入规格（3.10 日历、3.11 新闻表）；日历改为 `balance.calendar` |
| A24 | 16.3、14.5 | S0 的 events.json 为空数组；EVT_NONE 及其权重在 S4 与 3 条示例事件一起加入 | `events.json` | 仍适用（7.5：S0 为空数组，S5 加入 15 条 + EVT_NONE） |
| A25 | 17.1 | 夹具格式：`startDogs`（固定 id 与名字，`star` 为全部饮品的初始星级）、`schedule`（16.3 效果格式，`week` 为生效周）、`expected`（17.1 表格）、`tolerance`。`tests/fixtures/` 与 `tests/acceptance/` 同样锁定 | `fixture.*` | 作废（S0 按 v2.1 4.1 / 6.2 重写夹具结构，期望值不变） |
| A26 | 16.1 | `Dog.stars` / `cups` 按 16.1 覆盖全部 6 款饮品；不会做的饮品填 1★ / 0 杯，规则只看 `drinks` 列表 | — | 作废（与 v2.1 4.1 冲突：不会做的饮品星级为 0） |
| A27 | 4.5、16.1 | WeekReport 字段：week、customers、lost、revenue、drinkCost、wages、otherIncome、otherCost、profit（= revenue − drinkCost − wages − otherCost + otherIncome）、goldEnd、profitMargin、wageRatio、board[]（dogId、name、served、revenue、boardRevenue、contractWage、efficiency、complaints） | — | 作废（v2.1 4.1 已定义 `WeekReport`） |
| A28 | 16.5 | xlsx → xml 的转换规则（`scripts/xlsx2xml.py`）：一个工作表导出一个 xml，单工作表叫 `<表名>.xml`，否则 `<表名>_<工作表名>.xml`；表头行 = 自上而下第一个「非空单元格 ≥ 2 个」的行（最多向下看 30 行，模拟表前面常有标题 / 说明行）；超过 24 字符的表头单元格视为说明文字，列名退化为 `col<列号>`；整行全空的行跳过；数值用最短往返表示、整数不带小数点；输出为 TRes 风格（参考 `LGame/main/resource/kdaFixNewbie.xml`），字段值后带 1 个空格，不写时间戳，保证同输入同输出 | — | 仍适用（2.8；脚本路径改为 `tools/xlsx2xml.py`） |
| A29 | 16.5 | xml 解析不引第三方依赖：`scripts/xml.ts` 自带最小解析器（元素 / 属性 / 文本 / 实体 / 注释 / CDATA / 自闭合），`readXmlTable` 跳过 `TResHeadAll`、其余一级子节点各为一行，并对字段文本 `trim`（正好消掉 A28 的尾随空格） | — | 作废（TS 实现；Go 版 `tools/names` 用标准库 `encoding/xml`，同样跳过 `TResHeadAll` 并 trim） |
| A30 | 16.5 | `xlsx/trait_weights.xlsx` 目前只做转换、不被内核读取：spec 15.4 的性格规则仍是「5 种等概率 + 金毛 50% 直接高情商」，权重表与文档不一致的部分等文档确认后再接 | `traits.json`（暂未接） | 已写入规格（4.3：`trait_weights.xlsx` 当前不被读取） |

## v2.1 新增（A31 起，章节号为 spec v2.1）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A31 | 6.1、7.4 | S0 门禁"20 条验收测试都存在且失败"改为：**#15 通过（骨架即满足 checkrules），其余 19 条失败**。为保证空实现下必然失败：#09、#14、#19、#18 断言跑完后 `Phase == ended` / 天数已推进；#13、#16、#17 等经 `newGame` 断言 `CreateGame` 后为第 1 周第 1 天 morning；#12 含区间内的值（50 → 50）。这些都是新增的前置断言，不改 6.1 的期望值 | — |
| A32 | 2.5、6.1 #06 #07 #11 #12 | 2.5 没有可供外部测试包调用的单步接口，core 额外导出 4 个纯函数：`DecayBreedNews(BreedNews, *Config) BreedNews`（周结算第 4 步对单个品种的回落，**不判定退烧**，避免 #06 受 50% 随机影响）；`WeeklyIntent(intent int32, m float64, *Config) int32`（第 3 步，不含丑闻 −20）；`ClampStat(v int32, *Config) int32`（截断到 [statMin, statMax]）；`SlySteal(s *GameState, slyID, victimID uint32, *Config) GameState`（第 2 步抢功的转移部分，选谁做 victim 由周结算决定，不修改入参） | `balance.newsDecay`、`newsSnap`、`intentWeekly`、`intentHotM`、`intentHot`、`statMin`、`statMax`、`slySteal` |
| A33 | 2.5、3.14、6.2 | 2.5 未定义的类型：`Derived{Dogs []DogDerived（按 DogID 升序）; ShiftAttrSum; ExpectedTraffic}`，`DogDerived{DogID, AvgStar, SkillCoef, P, Attr, ExpectedWage, WeeksEmployed}`；`Fixture`（字段同夹具 JSON）；`ExpectedReport{Weeks []ExpectedWeek; Total; NetMarginPct; WageRatioPct}`，`ExpectedWeek{Week, Revenue, Cost, Wages, Net, GoldEnd}`，命名与 `WeekReport` 一致，百分比为百分数（23.9 = 23.9%）。`Derived` 之后可加字段，已有字段不改名 | — |
| A34 | 6.1 #08 | "来 1 位点拿铁的客人"的搭法：测试只改配置副本——除拿铁外 `orderWeight = 0`，`baseTraffic = 1`、`trafficElasticity = 0`，使 expected 恰为 1；走公开 API `openShop`。客人流失时 timeline 记 `{dogId: 0, drink, lost: noSkill}`（3.6） | `drinks[].orderWeight`、`balance.baseTraffic`、`balance.trafficElasticity` |
| A35 | 3.2、3.8、4.1、4.2 | 访客答复：① **早晨访客一律 `Mandatory = true`**（字段保留给以后）；② 面试者访客 `Visitor.DogID` = 面试者 `Dog.ID`，只能用 `hire` / `keepCard` / `rejectApplicant` 答复，对它发 `answer` 返回 `err.bad_option`；其 `Options = [opt.hire, opt.keep_card, opt.reject]`，默认 `opt.reject`，`AdvanceDay` 用 `rejectApplicant`；③ 非事件访客的选项键（最后一个为默认）：raise `opt.raise_accept / opt.raise_refuse`、poach `opt.poach_retain / opt.poach_farewell`、topSeller `opt.top_keep / opt.top_release`、union `opt.union_negotiate / opt.union_resist`、crisis `opt.confirm`（唯一）；④ 新增 `Kind = notice`（"事件结果通报"等晚间通知，唯一选项 `opt.ok`）；⑤ 4.2 未给键名的两条前置条件："狗存在"→ `err.no_dog`，"名片存在"→ `err.no_card` | `lines.json` |
| A36 | 0.2、第 3 节 | `balance.json` 全部为**顶层小驼峰键**。spec 已命名的键原样使用；未命名的数值按"规则名 + 含义"新起键名（如 `tensionStart`、`oppChance`、`breedMMin`、`crisisWageMul`、`jailbreakFine`），全部列在 balance.json，由 `internal/core/config_test.go` 逐项钉住。**增量类键存带符号的增量**：`moodWorkCost = −5`、`complaintMood = −20`、`loyaltyUnderpay = −10`、`loyaltyRefuseRaise = −15`、`intentWeekly = −15`、`intentHot = −10`、`intentScandal = −20`、`tensionBadHit = −25`、`crisisLoyalty = −10`、`romanceBreakupMood = −40`；正向的（`moodRestGain`、`rageUnderpay` 等）为正数。三处"心情 < 30"（速度、投诉、请假）共用 `lowMood`；缩短营业的客流与营业分钟共用 `shortHoursMul`；"intent / tension 的 100"用 `statMax` | `balance.*` |
| A37 | 3.3、4.3 | 品种特点 / 性格效果的结构：`breeds[].perk = {attrMul, speedMul, moodCostMul, festivalMul, eqHighChance, viralWeightMul, speedByDrink, priceByDrink, starBonus}`，标量每个品种都写全，按饮品的 map 中缺省视为 ×1 / +0；`traits[].effects = {speedMul, moodCostMul, aura, complaintMood?, leaveChance?}`，后两项缺省时用 balance 的默认值（只有玻璃心写 −30 / 0.3）；`aura = true` 表示 3.7 的高情商同班加成（数值 `balance.eqAura`）。名称 / 特点文字在 lines.json，用 `nameKey`、`perkKey`、`effectKey` 引用；表面性格名称键为 `shown.refined` / `shown.shrewd`，如实显示时用 `trait.<id>`。品种表的 B 字段名为 `baseWage` | `breeds[].perk.*`、`traits[].effects.*` |
| A38 | 3.4、3.8 | 冷萃 `unlockWeek: null`；扩店解锁的饮品列在 `balance.expandUnlockDrinks = ["coldbrew"]`。饮品分组与小型犬分组放 `balance.drinkGroups.{hot, milk}`、`balance.breedGroups.small` | `drinks[].unlockWeek`、`balance.expandUnlockDrinks`、`balance.drinkGroups`、`balance.breedGroups` |
| A39 | 3.10、3.11 | `news.json` 字段：`targets`（品种 id 列表，或单个特殊记号 `small` / `random2` / `lastHot`）、`trigger`（`random` / `calendar` / `fade`）、`viral`（"走红"类新闻，只有 `NEWS_MEME`，其权重乘柴犬 `viralWeightMul`，与 A04 一致，S5 再确认）。日历在 `balance.calendar`，退烧新闻 id 在 `balance.fadeNews` | `news[].targets`、`news[].trigger`、`news[].viral`、`balance.calendar`、`balance.fadeNews` |
| A40 | 2.8、4.3 | 名字管线：`tools/names`（Go，挂在 `config/embed.go` 的 `//go:generate`）读 `resource/name.xml`，跳过 `TResHeadAll`，其余每个一级子元素取 `<name>`；trim、跳过空行、重复保留首个并打印警告；名字超过 `nameMaxLen` 个字**或**去重后少于 `namesMinPool` 个**都报错**；输出 UTF-8 的 JSON 字符串数组。4.3 写的 `tools/names.py` 按 2.1"唯一保留的 Python 工具是 xlsx2xml.py"理解为 Go 版。`tools/names` 的单元测试校验 names.json 未过期 | `balance.namesMinPool`、`balance.nameMaxLen` |
| A41 | 6.3 B-7 | checkrules 的边界：① 只检查非 `_test.go` 文件；② 包级 `var` 只允许白名单 `internal/core:AllDrinks`，且包内不得对其赋值 / 自增 / 取地址；③ `encoding/json` 在 internal/core 中只允许 `serialize.go`（`LoadConfig` 因此放在该文件）；④ `go.mod` 只检查直接依赖（`// indirect` 的传递依赖不检查）；⑤ 额外检查铁律 7 的分层（core 只依赖标准库；render 不依赖 app/cmd；app 不依赖 cmd；`cmd/wwgame`、`cmd/wwgame-wasm` 不直接 import core/render；render/app 不 import `os`/`net`/`io/ioutil`/`syscall`）；⑥ 禁用排序为 `sort.Slice/Sort/Strings/Ints/Float64s`、`slices.Sort/SortFunc`；⑦ D-2 的超越函数清单另含 `Exp2`、`Pow10`、`Cbrt`、`Hypot`、反三角 / 双曲 / 特殊函数和 `math.FMA` | — |
| A42 | 3.13 | 开局狗 `contractWage` = 开局时按 3.5 算出的 `expectedWage`（`weeksEmployed = 0`），`hiredWeek = 1`、`startsDay = 1`、`onShift = true`（#17 依赖"第 1 周 Σ contractWage > 0"） | — |
| A43 | 2.5、4.3 | `LoadConfig` 严格解析：除 `ui.json` 外，JSON 出现结构体没有的字段即报错（防拼错键名）；事件 `condition` 解析为 map，未知 condition 键不在加载时报错、交给 `ValidateConfig`（#20）。`ui.json` 中 core 只读 `maxVisitors`、`effWarn`、`openSeconds`，布局坐标由 app 层自行解析 | — |
| A44 | 2.4、D-4 | `tools/build` 所有步骤都设置 `GOAMD64=v1`，本地测试与发布构建一致；B-1 的 `gofmt -l .` 放在 vet 步骤里。S0 的 `all` 执行 generate / vet / test / checkrules 四步，其余步骤打印"未实现"后退出码 0；`win`、`wasm` 子命令打印"未实现"后退出码 1 | — |
| A45 | 7.2、2.3 | 仓库迁移：`docs/datasimulation.xlsx` → `xlsx/`；`scripts/xlsx2xml.py`（内容不变）及 `.sh` / `.bat` 包装脚本 → `tools/`，包装脚本的刷新步骤改为 `go generate ./...` | — |
| A46 | 6.2 | 夹具改为 v2.1 结构（期望值逐个核对未变）：狗 `id` 为 `uint32` 1–4，`shownTrait` → `shown`；`schedule[].effect` 用 3.12 的参数名（`breed`、`value`、`days` / `holdDays`）；期望值字段 `drinkCost` → `cost`、`profit` → `net`、`profitMarginPct` → `netMarginPct`，与 `WeekReport` 一致 | `fixture.*` |
