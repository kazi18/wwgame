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
| A04 | 3.2、6.4、14.5 | 柴犬"走红概率 ×2"同时作用于"网上走红"事件和"表情包走红"新闻的权重，共用一个系数 | `breeds.json[shiba].perk.viralWeightMul` | **S5 已定（Q2，见 A127）：只作用于 EVT_VIRAL 选狗**，新闻与事件抽取权重不变 |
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
| A38 | 3.4、3.8 | **[v2.2 作废：冷萃 `unlockWeek = 6`，`expandUnlockDrinks` 已删除]** 冷萃 `unlockWeek: null`；扩店解锁的饮品列在 `balance.expandUnlockDrinks = ["coldbrew"]`。饮品分组与小型犬分组放 `balance.drinkGroups.{hot, milk}`、`balance.breedGroups.small` | `drinks[].unlockWeek`、`balance.expandUnlockDrinks`、`balance.drinkGroups`、`balance.breedGroups` |
| A39 | 3.10、3.11 | `news.json` 字段：`targets`（品种 id 列表，或单个特殊记号 `small` / `random2` / `lastHot`）、`trigger`（`random` / `calendar` / `fade`）、`viral`（"走红"类新闻，只有 `NEWS_MEME`，其权重乘柴犬 `viralWeightMul`，与 A04 一致，S5 再确认）。日历在 `balance.calendar`，退烧新闻 id 在 `balance.fadeNews` | `news[].targets`、`news[].trigger`、`news[].viral`、`balance.calendar`、`balance.fadeNews` |
| A40 | 2.8、4.3 | 名字管线：`tools/names`（Go，挂在 `config/embed.go` 的 `//go:generate`）读 `resource/name.xml`，跳过 `TResHeadAll`，其余每个一级子元素取 `<name>`；trim、跳过空行、重复保留首个并打印警告；名字超过 `nameMaxLen` 个字**或**去重后少于 `namesMinPool` 个**都报错**；输出 UTF-8 的 JSON 字符串数组。4.3 写的 `tools/names.py` 按 2.1"唯一保留的 Python 工具是 xlsx2xml.py"理解为 Go 版。`tools/names` 的单元测试校验 names.json 未过期 | `balance.namesMinPool`、`balance.nameMaxLen` |
| A41 | 6.3 B-7 | checkrules 的边界：① 只检查非 `_test.go` 文件；② 包级 `var` 只允许白名单 `internal/core:AllDrinks`，且包内不得对其赋值 / 自增 / 取地址；③ `encoding/json` 在 internal/core 中只允许 `serialize.go`（`LoadConfig` 因此放在该文件）；④ `go.mod` 只检查直接依赖（`// indirect` 的传递依赖不检查）；⑤ 额外检查铁律 7 的分层（core 只依赖标准库；render 不依赖 app/cmd；app 不依赖 cmd；`cmd/wwgame`、`cmd/wwgame-wasm` 不直接 import core/render；render/app 不 import `os`/`net`/`io/ioutil`/`syscall`）；⑥ 禁用排序为 `sort.Slice/Sort/Strings/Ints/Float64s`、`slices.Sort/SortFunc`；⑦ D-2 的超越函数清单另含 `Exp2`、`Pow10`、`Cbrt`、`Hypot`、反三角 / 双曲 / 特殊函数和 `math.FMA` | — |
| A42 | 3.13 | 开局狗 `contractWage` = 开局时按 3.5 算出的 `expectedWage`（`weeksEmployed = 0`），`hiredWeek = 1`、`startsDay = 1`、`onShift = true`（#17 依赖"第 1 周 Σ contractWage > 0"） | — |
| A43 | 2.5、4.3 | `LoadConfig` 严格解析：除 `ui.json` 外，JSON 出现结构体没有的字段即报错（防拼错键名）；事件 `condition` 解析为 map，未知 condition 键不在加载时报错、交给 `ValidateConfig`（#20）。`ui.json` 中 core 只读 `maxVisitors`、`effWarn`、`openSeconds`，布局坐标由 app 层自行解析 | — |
| A44 | 2.4、D-4 | `tools/build` 所有步骤都设置 `GOAMD64=v1`，本地测试与发布构建一致；B-1 的 `gofmt -l .` 放在 vet 步骤里。S0 的 `all` 执行 generate / vet / test / checkrules 四步，其余步骤打印"未实现"后退出码 0；`win`、`wasm` 子命令打印"未实现"后退出码 1 | — |
| A45 | 7.2、2.3 | 仓库迁移：`docs/datasimulation.xlsx` → `xlsx/`；`scripts/xlsx2xml.py`（内容不变）及 `.sh` / `.bat` 包装脚本 → `tools/`，包装脚本的刷新步骤改为 `go generate ./...` | — |
| A46 | 6.2 | 夹具改为 v2.1 结构（期望值逐个核对未变）：狗 `id` 为 `uint32` 1–4，`shownTrait` → `shown`；`schedule[].effect` 用 3.12 的参数名（`breed`、`value`、`days` / `holdDays`）；期望值字段 `drinkCost` → `cost`、`profit` → `net`、`profitMarginPct` → `netMarginPct`，与 `WeekReport` 一致 | `fixture.*` |
| A47 | 4.5、7.5 S1 | S1 存档为 `{"version":2,"game":null,"ui":{...}}`：`core.ToJSON` 尚未实现，`game` 暂为 `null`，S7 换成正式对局。`ui` 在 4.5 的 `ledgerSeenDay`、`newsSeenDay`、`grain`（默认 true）之外加 `clicks`（S1 测试画面的点击计数）。存档为空、损坏或 version 不符时丢弃，不算 `Init` 错误 | — |
| A48 | 6.3 B-1、7.4 | `tools/build all` 加开关 `--accept=require\|report`（默认 require）。report 模式下验收用例照常运行并列出通过 / 失败，但不让构建失败；验收用例必须恰好 20 条且能编译；其余测试在两种模式下都必须全过。S1–S4 期间用 `--accept=report`，S5 起改回默认 | — |
| A49 | 2.10、7.5 S1 | `ww_sim screenshot` 只通过 Host 接口出图（`Init(nil)` → `SetViewport(960,540,…)` → `Frame(0)` → 帧缓冲按 2 倍最近邻放大写 PNG）。S1 只支持 `title`，显示的是测试画面（正式开局页在 S6）。cmd/ 不得有非 ASCII 字面量，命令行输出全用英文 | — |
| A50 | 5.1、2.6 | 视口：安全区宽或高 ≤ 0 时视为整屏；安全区比 480×270 还小时按 1 倍居中，超出部分被裁掉；居中余数（含负数）向下取整。指针：坐标落在画面矩形外的事件忽略（只有抬起会清掉按下状态）；只在画面内按下时计一次点击；十字跟随最后一次画面内的按下 / 移动；Windows 外壳把鼠标悬停移动也作为 kind 1 转发 | — |
| A51 | 2.9 | WASI 桩函数语义（`game.js` 与 `checkwasm smoke` 完全相同）：`fd_prestat_get` 返回 **EBADF(8)**——这偏离了 2.9"其他返回 0 或 ENOSYS"，原因是 Go 的 `syscall` 包在初始化时从 fd 3 起枚举预打开目录，直到 EBADF 才停：返回 ENOSYS 会让 `_initialize` panic（已实测，`syscall/fs_wasip1.go:370`），返回 0 会无限循环。`fd_read`、`fd_prestat_dir_name` 返回 ENOSYS；`args_sizes_get`、`environ_sizes_get` 写两个 0 后返回 0；其余按 2.9（`fd_write`、`random_get`、`clock_time_get`、`poll_oneoff`、`sched_yield`、`proc_exit`），未列出的返回 0。`wasi_imports.txt` 为每行一个函数名、按字母排序，`#` 开头为注释；由 `checkwasm imports --write` 首次生成，之后只检查 | — |
| A52 | 2.6 | wasm 导出细节：`ww_init` 的 `savePtr` 必须是 `ww_alloc` 返回的地址，返回 0 成功、1 `app.Init` 失败、2 地址或长度不合法；`ww_save_ptr` 取一次存档并缓存，`ww_save_len` 返回该次缓存的长度，所以要先调 ptr 再调 len；`ww_save_ptr` 的内存在下一次 `ww_save_ptr` 之前有效 | — |
| A53 | 6.3（D6） | 新增 `go run ./tools/checkwasm smoke`，并挂进 `tools/build all` 与 `wasm`：用 wazero（本来 S4 才引入）加载 `build/wwgame.wasm`，按 `game.js` 的顺序调用（`_initialize` → `ww_alloc` / `ww_init` 读档 → 改视口 → 指针 → `ww_frame`）；每一步都要求帧缓冲、blit 矩形与原生 `internal/app` 逐字节相同，存档内容相同，200 帧后帧缓冲地址不变。`checkwasm imports` 另外检查 2.6 的 18 个导出齐全、wasm 不导出 `_start`，以及 `game.js` 和 smoke 都为列表里每一项提供桩函数 | — |
| A54 | 2.2、2.4（D5） | `cmd/wwgame` 加 `//go:build windows`（Ebitengine 在 Linux 上需要 cgo 和 X11），`cmd/wwgame-wasm` 加 `//go:build wasip1`；本机的 `go build ./...` 会跳过这两个包。`tools/build` 的 vet 步骤另外用 `GOOS=windows` vet `cmd/wwgame`、用 `GOOS=wasip1` vet `cmd/wwgame-wasm`；Windows 构建另设 `CGO_ENABLED=0` | — |
| A55 | 2.9、6.3 B-4 | `minigame/` 只允许 `game.js`、`game.json`、`project.config.json`、`wasi_imports.txt`、`wwgame.wasm.br`；开发者工具生成的 `project.private.config.json` 允许存在，但不计入大小。上限按 3.5 × 1024 × 1024 字节算。`wwgame.wasm.br` 是构建产物，写进 `.gitignore`：克隆后先运行 `go run ./tools/build wasm` 再导入开发者工具。`project.config.json` 的 `libVersion` 暂填 2.32.3（需 ≥ 2.14），可在开发者工具里改 | — |
| A56 | 2.1（D1） | 依赖固定为兼容 `go 1.24` 的最高版本：ebiten v2.9.9、x/image v0.36.0、brotli v1.2.7、wazero v1.11.0（更新的版本要求 Go 1.25 / 1.26）；传递依赖也都要求 ≤ 1.24。`go.mod` 第一行由 Go 工具链写成 `go 1.24.0`，与 `go 1.24` 等价。本机工具链为 1.27.3 | — |
| A57 | 2.1、2.8、5.1（D3） | 字体用缝合像素字体 v2026.10.25 的 12px **monospaced** `zh_hans` TTF（西文和数字 6px 等宽，正好对上 5.1），OFL 许可证和上游组件许可证放在 `fonts/`。`font.bin` 格式见 `tools/bakefont` 的包注释：12 行 × 16 位 / 字形，按码点排序。烘焙时以下情况都会报错：缺字；步进宽度不是 6 或 12；出现覆盖率 25%–75% 的像素（说明字形没对齐像素网格）；墨迹超出步进宽度。运行时遇到字体里没有的字画全角问号 U+FF1F。字符集 = `config/*.json` 的全部键和值 + `charset_extra.txt` | — |
| A58 | 5.8、B-5 | `lines.json` 中 `traitfx.fragile` 的"−30"原本用的是数学减号 U+2212，字体里没有这个字，B-5 报错，改为 ASCII 连字符 "-30"（只改显示文本）。新增文本键 `debug.clicks`："点击 {n} 次" | `lines.json` |
| A59 | 2.9、2.10、5.1 | 平台层：① 画面外用 `#1b1420` 清屏，两个外壳各写一个颜色常量，不算"绘制像素"；② `game.js` 优先用 `wx.getWindowInfo`，没有时退回 2.9 写的 `wx.getSystemInfoSync`；③ `clock_time_get` 由 `Date.now()` 换算成纳秒，分两次 32 位写入，忽略 i64 精度参数；④ 每帧检查 `ww_save_dirty`，为 1 就立即 `setStorageSync` 再 `ww_save_ack`，`wx.onHide` 时再补写一次；⑤ 片元着色器有 highp 就用 highp（mediump 在 480 纹素宽时可能在右边缘采错纹素）；⑥ `touchcancel` 按抬起处理；处理 `onWindowResize`；⑦ Windows 外壳每次 Update 时如有待写存档，就写临时文件再改名到 `save/save.json`，关闭窗口时先写完再退出；窗口标题为 ASCII "wwgame"（cmd/ 不能有中文，外壳也读不到 lines.json）；⑧ 2.10 的 `F1`、`F5`、`--seed`、`--show-regions` 留到 S6 / S7 | — |
| A60 | 5.5、2.2、6.3 B-7 | 16 色写成 `internal/render` 的常量表（render 不能依赖 config），由 `render_test` 校验与 `ui.json` 的 `palette` 一致。checkrules 新增 2.10 的检查：`cmd/wwgame` 只能 import Ebitengine 根包与 `inpututil`，不得调用 `NewShader`、`DrawRectShader`、`DrawTriangles*`。字符字面量也算"字符串字面量"，所以 render 里的替代字形写成码点 `0xFF1F` | — |
| A61 | 2.7、3.8、3.13 | **随机数抽取顺序（定死，改动会改变同一种子的结果）**：`CreateGame` 先生成开局狗（品种 → 金毛判定 → 性格 → 名字），再生成第 1 周面试者：人数 → 逐位面试者（品种 → 金毛判定（仅 `eqHighChance > 0` 的品种）→ 性格 → 名字 → 技能数 → 选饮品 → 逐款星级（按 AllDrinks 顺序）→ 线索 → 到达日）。整数随机 `NextInt(n) = (u32 × n) >> 32`（只用整数运算）；`Chance(p) = rng() < p`，总是消耗 1 个数；`WeightedPick` 在 Σw ≤ 0 时返回 −1 且不消耗随机数，舍入导致没有项被选中时取最后一个权重 > 0 的项；`RngState` 初值 = 种子 | — |
| A62 | 3.2、3.10（Q1） | **第 1 天紧张度 = 50**：`CreateGame` 不执行早晨第 ③ 步（+3），从第 2 天早晨起每天 +3 | `balance.tensionStart`、`balance.tensionDaily` |
| A63 | 3.8 | **[v2.2 作废：面试者改为每日判定，见 A94；技能数超过已解锁款数时取全部仍适用]** 面试者生成：人数在 `applicantsMin–applicantsMax` 中等概率；技能数在 `skillCountMin–skillCountMax` 中等概率，超过已解锁款数时取全部（第 1 周只有 3 款）；选饮品用部分 Fisher–Yates，结果按 AllDrinks 顺序；星级按 `starChances` 加权；到达日逐位在"该周第 minDay–arrivalDayMax 天中还没满 `maxApplicantsPerDay` 位的日子"里等概率抽，都满了就不生成这一位；`ArrivalDay` 记绝对天数 = (周 − 1) × 7 + 周内第几天 | `balance.applicants*`、`skillCount*`、`starChances`、`arrivalDay*`、`maxApplicantsPerDay` |
| A64 | 2.7 D-2 | detmath：`DetExp` 先按 ln2 归约（fdlibm 的 hi/lo 拆分），再用 20 项 Taylor 级数，2^k 用平方乘法分两步乘（不用 `Ldexp`）；`DetLog` 先反复 ×½ / ×2 把 x 规约到 [√2/2, √2)，再用 atanh 级数（14 项）；`DetPow = DetExp(y·DetLog x)`。定义域：NaN 返回 0；`DetLog(x ≤ 0) = 0`；`DetPow(x, 0) = 1` 精确成立；`DetPow(0, y > 0) = 0`；`DetPow(x < 0, ·) = 0`；溢出返回 `MaxFloat64`。实测最大相对误差满足 < 1e-12 | — |
| A65 | 3.8、4.1（E9） | **[v2.2 部分作废：入职字段统一由 `joinDog` 设置，见 A96]** 面试者 / 名片狗：也从 `NextDogID` 取号；`hiredWeek = 0`、`contractWage = 0`、`onShift = false`、`startsDay = 0`，心情 / 忠诚为开局值。录用时由 S3 设置入职字段 | — |
| A66 | 3.5 | `weeksEmployed = week − hiredWeek`，小于 0 时取 0 | — |
| A67 | 3.5（E5） | 一款饮品都不会的狗 `avgStar` 按 1★ 计算（正常不会出现） | — |
| A68 | 3.5（E6） | "阴险狗单独上班"：它当班（上班且未请假），且当班狗只有它一只时 attr × `slySoloAttrMul`；同事请假也算。界面上单只狗的 attr 同样遵守这条 | `balance.slySoloAttrMul` |
| A69 | 3.6（E7） | `trafficMul` = 所有 `StartsDay ≤ day` 且 `DaysLeft > 0` 的 `trafficMul` 效果之积；`CrisisWeeksLeft > 0` 时再 × `shortHoursMul`（"14 天"与"2 周"在 S3 实现危机时对齐）。S5 的效果引擎可能细化"生效"的判定 | `balance.shortHoursMul` |
| A70 | 3.5、5.3 | `Derived` 扩充（A33 允许加字段）：每只狗增加 `ServeTime[6]`（不会做为 0）、`WeekRevenue`、`Efficiency` / `HasEfficiency` / `EfficiencyLow`（`contractWage = 0` 时没有人效比）；另有 `Applicants`、`Cards`（与状态中的顺序一一对应，按在职 0 周算期望工资），以及 `ShiftCount`、`TrafficMul` | `ui.effWarn` |
| A71 | 3.8（E10） | 名字池用完时：随机取池中一个名字，追加从 `nameSuffixStart`（2）起最小的、不重名的序号（如"豆豆2"），此时名字可以超过 3 个字。所有名字记入 `UsedNames` | `balance.nameSuffixStart` |
| A72 | 3.11 | `BreedM` 开局为 8 个品种都写 `{m: 1, holdDaysLeft: 0}`；表中没有的品种按 m = 1 读。新闻设置先做节日加成（`perk.festivalMul`）再截断到 [`breedMMin`, `breedMMax`]；每天递减、周结算回落都按品种 id 升序遍历（`sortedKeys`）。`LastHotBreed` 与"退烧"在 S5 实现 | `balance.breedMMin`、`breedMMax`、`newsDecay`、`newsSnap` |
| A73 | 2.10（W1–W4） | Windows 图标：源图放在 `icon/wwgame.png`（已写入 spec 2.3），不受 5.5 调色板限制，不进 `assets_src/`。`tools/winicon`（只用标准库）用面积平均缩到 16 / 32 / 48 / 256 → `cmd/wwgame/icons/*.png`，外壳用 `ebiten.SetWindowIcon` 设为窗口 / 任务栏图标；同时生成 `cmd/wwgame/rsrc_windows_amd64.syso`（COFF，`.rsrc` 节：RT_ICON × 4 + RT_GROUP_ICON，语言 0x0409，16–48 存 32 位 DIB，256 存 PNG，数据项用 ADDR32NB 重定位），Go 链接时自动带上，成为 exe 文件图标。`tools/build win` 构建后用 `winicon verify` 读回 exe 校验。源图不做任何修改（白色圆角保留）。生成器挂在 `internal/res/embed.go` 的 `//go:generate` 上（`cmd/wwgame` 只在 windows 下编译，`go generate` 读不到那里的指令） | — |
| A74 | 7.5 S5（Q2） | 面试线索在生成面试者时一起抽（S2，`pickTell`，规则见 3.9），因为它是面试者生成随机序列的一部分；S5 只做 `SeenTells` 与识狗手册 | `balance.tellTrue`、`tellFalse`、`tellFalseSlyShare` |
| A75 | 4.1 | **[v2.2：删除 `PendingShopLevel`，其余字段仍适用]** `GameState` 在 4.1 之外新增 6 个字段：`Queue`（顺延到之后早晨的访客 + 周结算生成的访客；`Visitors` 只放今天在柜台前的）、`PendingShopLevel`（扩店第二天生效）、`StrikeDaysLeft`（罢工剩余营业日）、`ShiftLog`（本周每个营业日当班的狗 id，抢功选同事用）、`MoodLog`（最近 `evidenceMoodDays + 1` 天营业后的全店平均心情，前兆 ② 用）、`WeekAcc`（本周已结束各天的营收 / 成本 / 事件收支 / 工资累计，生成周报用） | — |
| A76 | 3.2、3.6（E1） | "当班" = 排了班 且 未请假 且 不在调查中 且 已到上班日（`startsDay ≤ day`）。排班保留到第二天；请假、调查只影响当天，不改排班。新录用 / 邀请成功的狗默认排班，从第二天起算当班 | — |
| A77 | 3.7（E2） | 上班的心情消耗 = `moodWorkCost × 性格 moodCostMul × 品种 moodCostMul`，按 `math.Round`（远离零）取整：劳模 −8、田园犬 −4、劳模田园犬 −5 | `balance.moodWorkCost`、`traits[].effects.moodCostMul`、`breeds[].perk.moodCostMul` |
| A78 | 3.7（E3、E4） | 营业结束后：上班的狗扣心情；同班有高情商（不含自己，多只不叠加）再 +`eqAura`；"休息" = 能上班但没排班 → +`moodRestGain`；请假、调查中、未到上班日的狗心情不变。营业中被投诉时心情当场扣，之后的出品速度与投诉判定用扣过的心情 | `balance.eqAura`、`moodRestGain` |
| A79 | 3.6（E5、E6） | 营业的随机数顺序：① 客人数的小数判定（小数部分为 0 也抽 1 次；罢工日不抽）→ 逐位客人：② 点单（`WeightedPick`）→ ③ 指名判定 `Chance(nominateRatio)` → [④ 指名时在 able 中按 attr 加权] → [⑤ 未指名或指名的狗不空闲时，在 free 中等概率] → [⑥ 出品的狗心情 < `lowMood` 时投诉判定]。点单权重全为 0 时按"没人会做"流失。`today.perDog` 只列当班的狗（按 id 升序）；营收同时加到 `week.revenue` 和 `week.boardRevenue`；`timeline` 的流失记录 `dogId = 0` | — |
| A80 | 3.2、3.10 | **[v2.2：面试者不再顺延或作废，见 A94；其余仍适用]** 访客顺序：`Queue`（顺延的旧访客在前，周结算第 5、6、9 步生成的按步骤顺序在后）→ 今天到达的面试者 →（S5 的事件访客）。3.2 说周结算的访客"排在最前面"，理解为排在面试者和事件之前。多于 `ui.maxVisitors` 位时：非面试者回到 `Queue`；面试者的 `arrivalDay` 改为第二天，当天是每周第 7 天时直接作废（记 `note.applicant_expired`）。`Queue` 中关于已离职狗的访客（加薪、挖角、辞职、销冠）在上门前丢弃。非事件访客不会过期（E13） | `ui.maxVisitors` |
| A81 | 3.8、4.1 | 访客台词键 `visit.*`、账本备注键 `note.*`（都不带变量，因为 `Notes` 只存键）；狗访客的立绘为 `dog:<breed>`，NPC 为 `npc:<id>`（`fox_hunter`、`union_rep`、`owl_accountant`）；`Vars.name` 为狗名。标记：`good_shop`（谈判）、`strike`（发生过罢工）、`sly_revealed`（揭穿过阴险狗，结算页用） | `lines.json` |
| A82 | 4.1（Q5） | **[v2.2：扩店已删除，只剩裁员赔偿]** 裁员赔偿、扩店费用记入 `today.eventGold`（负数），并在账本 notes 记一笔，不改 4.1 的净利公式 | — |
| A83 | 3.9（E7–E9） | 前兆 ①：某同事满足 `today − 投诉日 < evidenceComplaintDays` 的投诉 ≥ `evidenceComplaints` 次；前兆 ②：`MoodLog` 最后 `evidenceMoodDays + 1` 个点严格递减；前兆 ③：history 最后一条中该狗 `board > revenue × (1 + evidenceBoardRatio)`。调查：三个前兆都满足且它不在调查中，否则 `err.no_evidence`；次日早晨 `shown = trait`，真实性格为阴险时设 `sly_revealed`。抢功：选本周 `ShiftLog` 中同班天数最多的同事（并列取 id 小的），最多为 0 天时不抢；多只阴险狗按顺序各自抢功、各自抽一次挑拨；挑拨在所有同事中等概率选一只 | `balance.evidence*`、`slySteal`、`slyIncite` |
| A84 | 3.8（E10–E12） | 加薪请求：每次周结算只要满足条件就生成，但同一只狗已有加薪访客在柜台或排队时不重复生成。销冠：本周 `week.revenue`（不是排行榜）最高且 > 0，并列取 id 小的，该品种 m ≥ `topSellerM`；同一只狗不重复。工会代表：怒气 ≥ `unionRageTrigger`，同时只有 1 位。"放走 / 祝你顺利"当场离职。谈判：合同工资 = max(合同, 当时的期望工资) | `balance.raiseThreshold`、`topSellerM`、`unionRageTrigger` |
| A85 | 3.2 ④、3.12 | 每天早晨：已开始生效（`startsDay < 今天`）的效果剩余天数 −1，到 0 移除；`daysLeft = −1` 表示永久（工会谈判的客流 ×`unionTrafficMul`，target = `union`）；狗身上的 `AttrMods` / `SpeedMods` 同理；冷却 −1，到 0 删除。效果是否生效：`startsDay ≤ day` 且（`daysLeft > 0` 或永久）。`demandMul` / `costMul` 的 target：空 = 全部饮品；饮品 id；或 `drinkGroups` 的组名 | — |
| A86 | 3.13（Q2、Q7、E14） | 危机：周结算第 9 步，不在危机中且 gold < 0 → `CrisisWeeksLeft = crisisWeeks`，每只狗忠诚 + `crisisLoyalty`，生成会计访客（唯一选项"确认"，只是通知，效果当场生效）；危机期间（`CrisisWeeksLeft > 0`）营业分钟和客流都 × `shortHoursMul`，发工资 × `crisisWageMul`（合同工资本身不变）。之后每次周结算 −1：gold ≥ 0 立即解除；减到 0 时仍为负 → `ended / bankrupt`。所以进入危机后，再连续 2 次周结算为负才破产。`crisisDays = 14` 与 `crisisWeeks × 7` 相同，不单独使用。第 8 周结算时刚进入危机仍判 `complete` | `balance.crisis*`、`shortHoursMul` |
| A87 | 3.8（Q6） | 工会硬扛：从当天起接下来 `strikeDays` 次 `openShop` 客流为 0（账本记 `note.strike`），罢工日的心情照常结算；怒气 = `rageAfterStrike`；名片意向度 + `intentScandal` | `balance.strikeDays`、`rageAfterStrike` |
| A88 | 3.2、3.4 | **[v2.2：第 8 步改为空步 `step08`，其余仍适用]** 周结算第 7 步"按周数解锁饮品"不改状态（`unlockedDrinks` 按 `s.Week` 实时计算）；第 8 步在最后一周不生成面试者，扩店已付款时按扩店后的等级决定可抽的饮品。周报（第 10 步）= `WeekAcc` + 当天，`perDog` 是抢功之后的排行榜（按 id 升序）；`weekAcc`、每只狗的 `week`、`shiftLog`、`warningsThisWeek` 在下一周第 1 天早晨清零 | — |
| A89 | 3.2（Q4、E15、E16） | 发工资：名单上的狗都发全周合同工资，包括本周刚录用、还没上过班的。`today.goldAfter` 在 nextDay 中（周结算之后、进入早晨之前）记下。结局时不进入下一天早晨，并清空柜台与队列 | — |
| A90 | 4.2（Q1） | `openShop` 的 `err.no_staff` 只在"有狗能上班却一只都没排班"时返回；没有一只狗能上班（全部请假 / 调查中 / 未到上班日，或店里没狗）时允许空店营业，当天客人为 0，避免卡死 | — |
| A91 | 3.4（Q3） | 升星：星级 = max(当前星级, 1 + 累计杯数达到的 `starCups` 阈值个数)，上限 `maxStar`。面试时就是 2★ 的狗要做到 120 杯才升 3★ | `balance.starCups`、`maxStar` |
| A92 | 2.5 | `AdvanceDay`：morning → 访客全选默认（面试者请回）→ 能上班的狗全部排班 → openShop → finishDay → 晚间访客全选默认 → nextDay；从 open / evening 进入时从当前步骤接着走；ended 原样返回（深拷贝）。注意：按默认玩法从不录用，全程只有开局的 1 只狗，S10 批量统计时要记住这一点 | — |
| A93 | 6.3 B-3（预演） | **[S4 作废：跨平台哈希改由 `checkwasm hash`（B-3）覆盖种子 1–20，smoke 不再比较]** `checkwasm smoke` 额外比较种子 1–3、各 8 周的 `ww_debug_sim_hash` 与原生结果（S4 的 `checkwasm hash` 扩展到 20 个种子） | — |

## v2.2 新增（A94 起，章节号为 spec v2.2）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A94 | 3.8、3.10、2.7 | 每日面试判定在早晨第 ⑥ 步、生成访客队列时进行：先收集 Queue（顺延 + 周结算访客，去掉已离职狗的访客）；第 1 天不判定（`CreateGame` 不走早晨步骤）；收集到的访客已满 `ui.maxVisitors` 时**不调用 rng**；否则 `rng() < applicantChance` 时生成 1 位面试者，排在队列访客之后。随机数顺序：面试判定 → [命中时] 品种 → [金毛判定] → 性格 → 名字 → 技能数 → 选饮品 → 逐款星级 → 线索；S5 的越狱狗替换判定排在其后。每天早晨先清空昨天的 `Applicants`，面试者不顺延、不跨天 | `balance.applicantChance`、`ui.maxVisitors` |
| A95 | 3.8、4.1（Q2） | `Dog` 新增字段 `Tell`（4.1 没有，但 3.8 要求名片和入职后的狗保留线索，#22、#24 依赖）。生成面试者时 `Dog.Tell` 与 `Applicant.Tell` 写同一个值，面试者访客的 `Visitor.Tell` 也相同 | — |
| A96 | 3.8（E3） | `joinDog` 在 3.8 列出的重置项之外，另外清空 `ComplaintsLog`、`AttrMods`、`SpeedMods`，并设 `OnLeave = Investigating = false`、`OnShift = true`（默认排班，A76）；名片冻结期间 `Cups`、`Week` 等字段本来就不变，入职时按 3.8 清零 | `balance.startMood`、`startLoyalty` |
| A97 | S3 提示词 5c（E4） | 不变式检查 `debugAssertInvariants`（狗 ≤ `staffCap`、名片 ≤ `cardCap`、面试者 ≤ 1）在 `Apply` 成功后和 `AdvanceDay` 末尾调用。Go 没有"测试构建"标记，core 又禁止 panic，所以用 build tag：`invariants_on.go`（`//go:build wwdebug`）定义 `invariantsEnabled = true` 并在违反时 panic；`invariants_off.go`（`//go:build !wwdebug`）为空操作。`tools/build` 的 test 步骤带 `-tags wwdebug`；直接 `go test ./...` 不启用（#25 自己检查不变式）。checkrules 改为按"不带自定义 tag"的构建选取 core 文件做类型检查，并规定 core 中只有这两个文件可以带 `//go:build` | — |
| A98 | 3.8（E6） | 账本备注新增 3 个键：`note.card_declined`（邀请名片被婉拒，名片作废）、`note.recruit_to_card`（事件招人时员工已满，自动收成名片）、`note.recruit_left`（员工和名片都满，它离开）。意向度降到 0 仍用 `note.card_expired`。删除 `note.applicant_expired`、`note.expand_*`、`err.already_expanded`、`err.no_money` | `lines.json` |
| A99 | 3.8 | 事件招人兜底函数 `recruitFromEvent` 在 S3 实现并单元测试，S5 的 `door_shiba`、越狱狗"自首后归来"调用它。它是 `joinDog` 之外唯一可以往 `Dogs` 里加狗的路径，而且内部也只调用 `joinDog` | — |
| A100 | 3.2、0.4（Q3） | spec 3.2 阶段表 morning 一行原本还列着 `expandShop`，与 0.4、1.5 的"扩店删除"冲突，视为笔误，已从 spec 中删除 | — |
| A101 | 3.2（E7） | 裁员、辞职都当场减少 `Dogs`，编制当场空出，当天早晨即可再录用；3.2 写的"第二天早晨起可补人"只是因为辞职发生在晚间 | — |
| A102 | 2.5、6.5（Q1） | `AdvanceDay` 仍按 2.5"全选默认"，面试者一律请回，所以用它跑出来的局全程只有开局的 1 只狗。S10 批量模拟若需要"会招人"的玩家，在 `cmd/sim` 中另写策略，不改内核规则 | — |
| A103 | 6.1 #18（E2） | #18 的面试者出现比例只统计第 2 天起、早晨队列中非面试者访客 < 3 的那些天 | — |
| A104 | 6.1 #25（E5） | 验收辅助函数 `makeState` 拼装状态时，把员工、名片、面试者的名字全部写进 `UsedNames`（3.8"同局不重名"，丢弃的名片名字也不回收） | — |

## S4 新增（A105 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A105 | 3.14（E1） | 期望值模式不逐日递减：夹具效果在该周第 1 天生效，每周结算时客流效果与新闻的剩余天数一次减 `daysPerWeek`，减到 ≤ 0 的效果移除、新闻按 `DecayBreedNews` 回落。所以 `holdDays = 7` 的新闻当周结算就回落（与 Excel 一致），14 天的到第 2 周结算才回落 | `balance.daysPerWeek` |
| A106 | 3.14（E2） | 期望值模式的星级 = 夹具初始星级 + 截至上周的累计杯数（小数）达到的 `starCups` 阈值个数，上限 `maxStar`，所有饮品同一星级。初始 1★ 时等同 3.14 的 `floor(累计 / 60)` | `balance.starCups`、`maxStar` |
| A107 | 3.14（E3、E4） | 期望值模式的客单价 / 单杯成本 = 已解锁且不在 `lockedDrinks` 中的饮品按 `orderWeight` 加权平均；不计品种售价加成、点单权重或成本乘数效果。夹具效果只支持 `breedM` 与 `trafficMul`，`allOnShift` 必须为 true，否则 `RunExpected` 返回空报告（`ww_sim expected` 报错）。`startGold`、`baseTraffic` 覆盖在配置副本上；`mood`、`loyalty`、`tolerance` 不参与计算 | — |
| A108 | 3.14 | 个人周杯数 = 周客流 × (`nominateRatio` × attr / Σattr + (1 − `nominateRatio`) / 当班数)，上限 = 周客流 × `capRatio`；超出部分在未超限的狗之间**等分**，只平摊一轮。杯数只用于星级，营收按店铺层面的周客流 × 客单价计算 | `balance.nominateRatio`、`capRatio` |
| A109 | 6.1 #10（E5） | `ExpectedReport.NetMarginPct` / `WageRatioPct` 按 8 周合计计算（23.93% / 45.48%）；`ww_sim expected` 表格中的每周比例按当周计算 | — |
| A110 | 2.6、7.5 S4（Q1） | 新增调试导出 `ww_debug_sim_hash_days(seed uint32, days int32) uint64` 与 `app.DebugSimHashDays`（按天数推进），`game.js` 不调用；`DebugSimHash(seed, weeks)` = `DebugSimHashDays(seed, weeks × daysPerWeek)`。`checkwasm hash` 发现某种子 8 周哈希不同时，用它二分查找第一个不同的天（状态一旦不同，之后的哈希都不同） | — |
| A111 | 6.3 B-3（E6） | `checkwasm hash`：先调 `_initialize`，再 `ww_init(0, 0)`（无存档）；原生一侧在同一进程里 `app.Init(nil)`。种子 1–20 各跑 8 周（`AdvanceDay`，全选默认）。挂在 `tools/build all` 的 smoke 之后。已用临时注入的偏差验证能报出"种子 5、第 23 天" | — |
| A112 | 2.4 | `ww_sim random --seed N --weeks W`：用 `AdvanceDay` 跑完后打印每周周报、当前天数 / 阶段 / 结局 / 金币 / 狗数 / 名片数和最终哈希；`hash` 只输出 `%016x`；`expected` 用严格解析读夹具（未知字段报错）；`batch` 留到 S10 | — |

## S5a 新增（A113 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A113 | 3.12、4.1 | `GameState` 新增 `Pending []Pending`：挂起的延时事项，只存事件 id、分支（default / option / pass / fail）、到期日、狗 id 等键，效果列表在结算时再从 config 读。四种：`effects`（早晨第 ④ 步、tickEffects 之后执行）、`check`（打烊时判定，EVT_CRITIC）、`poach`（打烊时递辞呈，EVT_POACH）、`fade`（次日早晨出退烧新闻） | — |
| A114 | 3.12 | 效果从生效日起算：早晨加入的效果当天生效（持续 3 天 = 今天到后天）；打烊时加入的（评论家判定结果）从**明天**起生效，持续天数不打折。`days = 0` 表示永久。`delayDays` 只推迟事件的 `default` 效果（在访客的 `expiresDay` 那天早晨生效）；选项自己的效果、花费、check 都立即执行 | — |
| A115 | 3.12、4.4（Q3） | 没有选项的事件可在顶层写 `check` / `pass` / `fail` / `notice`：触发时挂起，`delayDays` 那天打烊时按 `shiftAvgStar`（当天当班狗的平均星级，没有当班狗算不通过）判定，执行 pass / fail，并生成一位晚间通报访客（`Kind = notice`，唯一选项 `opt.ok`，台词为 passKey / failKey）。已写入 spec 3.12 | `events[].check / pass / fail / notice` |
| A116 | 3.12 | 带选项事件的访客：`Mandatory = true`，选项键 = 各选项的 `labelKey`，默认选项 = `isDefault` 那项，`expiresDay = 出现日 + delayDays`。`visitor.sprite = "dog"` 表示上门的是随机一只员工（狗狗生日）：`Visitor.DogID` 为它，立绘 `dog:<breed>`，`Vars.name` 为它的名字，效果的 `selected` 目标就是它 | `events[].visitor` |
| A117 | 3.8、3.12（Q3） | `EVT_POACH` 在代码里按 id 处理：在忠诚 < `poachLoyaltyLt` 的员工中等概率选 1 只（晨报 `Vars.name` 为它），记下当时的合同工资；`poachDelayDays` 天后打烊时，若它仍在职且合同工资 < 原工资 + 原工资 × `poachRetainRaise`（不写成乘法，避免浮点把恰好加到 110 判成不足），生成晚间挖角访客（沿用 S3 的 `poach` 类型与选项），同时 tension + `tensionBadHit` | `balance.poachLoyaltyLt`、`poachDelayDays`、`poachRetainRaise` |
| A118 | 3.10 | 紧张度：预警事件的 `default` 效果**真正落地且非空**时 + `tensionBadHit`（有延迟的在生效那天；EVT_POACH 在递辞呈时；评论家判定失败本身无事，不扣）；机会事件被玩家选了**非默认**选项时 + `tensionOppAccept` | `balance.tensionBadHit`、`tensionOppAccept` |
| A119 | 3.11、3.12 | 新闻 / `breedM` 的目标：品种 id；`small` = `balance.breedGroups.small`；`random2` = 按配置顺序从全部品种中等概率不放回抽 2 个（2 个随机数）；`lastHot` = `LastHotBreed`，为空时没有目标。晨报条目 `Vars.breeds` 为逗号分隔的品种 id | `balance.breedGroups` |
| A120 | 3.12 | condition：数值键（`weekGte`、`weekLte`、`anyDogLoyaltyLt`、`minStaff`）的值必须是数字，字符串键（`hasDrink`、`flag`、`notFlag`）必须是字符串，否则 `ValidateConfig` 报错、运行时视为不满足。`hasDrink` = 该饮品已解锁；`flag` = `Flags[键] ≠ 0`；`minStaff` = 员工数（含未上岗的）≥ 值 | — |
| A121 | 4.1、4.4、5.6 | NPC 立绘 id 统一为 5.6 的文件名 `npc_<id>`（`npc_mole_bean`、`npc_fox_hunter`、`npc_owl_accountant`、`npc_union_rep`、`npc_blogger`、`npc_critic`）；S3 的 `npc:<id>` 写法作废。狗仍是 4.1 的 `dog:<breed>` | — |
| A122 | 3.10、2.7 | 晨报在早晨第 ⑥ 步、访客队列之前生成，随机数顺序：日历节日 / 退烧新闻（不消耗）→ 资讯判定 →［品种新闻：抽新闻 → random2］或［资讯事件：抽事件 → 事件内随机］→ 机会判定 →［抽事件 → 事件内随机（如生日选狗）］→ 预警判定（本周预警已满 `warningsPerWeek` 时**不判定、不消耗随机数**）→［抽事件 → …］→ 面试判定（A94）。机会概率 = `oppChance × (statMax − tension) / tensionRef`，预警 = `warnChance × tension / tensionRef`。每天每类最多 1 条，所以"每天预警上限"天然为 1。抽中的事件立即进入冷却（`cooldownDays`，每天早晨 −1） | `balance.newsChance`、`oppChance`、`warnChance`、`tensionRef`、`warningsPerWeek` |
| A123 | 3.11 | 退烧在周结算第 4 步、回落之前判定：`holdDaysLeft = 0` 且 `m ≥ fadeThreshold` 的品种按 id 升序各判定一次 `fadeChance`；命中则 `LastHotBreed` = 该品种，并挂起到次日早晨出 `fadeNews`（目标就是该品种）。期望值模式（3.14）不判定退烧 | `balance.fadeThreshold`、`fadeChance`、`fadeNews` |
| A124 | 4.2 | `needDog` 选项要求 `Action.DogID` 是今天能上班的员工（未请假、不在调查中、已到上班日），否则 `err.need_dog`。默认选项不允许 `needDog` / `check`（ValidateConfig 检查），所以 AdvanceDay 和过期结算总能按默认处理 | — |
| A125 | 3.10 | 顺延的事件访客在 `expiresDay < 今天` 的早晨按默认结算，账本记 `note.event_expired`（新键），不再上门；结算时已过 default 的生效日，效果立即生效 | `lines.json` |
| A126 | 4.4 | `ValidateConfig` 在 4.4 的检查之外还检查：事件 id 为空或重复；tag 未知；weight / cooldownDays / delayDays / cost < 0；condition 值类型；选项 labelKey 重复；默认选项带 needDog / check；`attr` / `avgStar` 的 check 没有 needDog；check 的 stat 未知；`dogStat` 的 target / stat 未知、`selected` 用在既不是 needDog 选项也不是狗访客的地方、mood / loyalty 缺 delta、attr / speed 缺 mul；`trafficMul` / `demandMul` / `costMul` 的 value、days ≤ 0，饮品或饮品组未知；`breedM` 目标未知或 holdDays ≤ 0；顶层 check 与选项同时出现、缺 notice、stat 不是 shiftAvgStar；新闻的 trigger / 目标未知；日历和 fadeNews 引用的新闻不存在；线索的性格不是阴险 / 玻璃心。错误格式为 `位置: 说明`，说明里包含出错的键名 | — |
| A127 | 3.3、3.12（Q2） | 柴犬"走红 ×2"只用在 `EVT_VIRAL`（`events[].viral = true`）的 `dogStat random` 选狗：每只员工权重 = 品种 `perk.viralWeightMul`（柴犬 2，其余 1）。新闻与事件的抽取权重都不乘它；`news.json` 的 `viral` 字段目前不被读取 | `breeds[].perk.viralWeightMul` |
| A128 | 3.12 | 已配置事件的权重 / 冷却 / 延迟 / 条件 / 立绘（spec 只给了 4.4 示例）：HEAT 10/14（冷萃已解锁）、SNOW 8/14、EXAM 8/21、NAP 8/14、SQUIRREL 8/14、VIRAL 6/21（员工 ≥ 1）、NONE 40/0、BLOGGER 10/14 `npc_blogger`、GROUP 8/14（第 2 周起）`npc_mole_bean`、BIRTHDAY 8/7（员工 ≥ 1）狗访客、BEAN_PRICE 10/28 延迟 3（第 2 周起）`npc_mole_bean`、MILK 8/21 `npc_mole_bean`、CRITIC 6/28 延迟 3、POACH 10/14（有狗忠诚 < 40）。MILK 的默认是奶咖（拿铁、卡布奇诺、摩卡）成本 ×1.3 / 3 天，"改推美式"是非默认选项（3.12 表中的【默认】标注的是数值待定）。ROMANCE、DOOR_SHIBA 在 S5b 随 scripted 一起加入 | `events.json` |
| A129 | 3.9 | 识狗手册：面试者访客被答复（录用、收名片、请回、默认）时，它露出的线索按出现顺序加入 `SeenTells`，不重复；没有线索不加 | — |
| A130 | 3.12（Q1） | scripted 事件函数放在 core 包内的 `scripted_<名字>.go`（`internal/core/scripted/` 子包已删除），因为分包会循环依赖。已写入 spec 2.3、3.12、7.5 | — |

## S5b 新增（A131 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A131 | 3.12 `EVT_ROMANCE` | 触发：`condition: {minStaff: 2, notFlag: romance_active}`、`weight: 6`、`cooldownDays: 28`。晨报抽中且有 ≥ 2 只员工时，按 `Dogs` 顺序等概率不放回抽 2 只，记入 `Scripted.RomanceA/B` 并设 `flag.romance_active`；员工不足时不上晨报、不进冷却、不消耗随机数。两只狗同一天都当班时各自 `speedMul × romanceSpeedMul`。触发后 `romanceDays` 天的早晨判定一次 `romanceBreakup`：命中则两只心情各 `+ romanceBreakupMood`、清除标记与同班加成并记一笔账本备注；未命中则保持关系。任一方离职自动解除关系，不再判定 | `balance.romanceDays`、`romanceBreakup`、`romanceBreakupMood`、`romanceSpeedMul` |
| A132 | 3.12、3.8 `EVT_DOOR_SHIBA` | 触发：`condition: {notFlag: door_shiba_seen}`、`weight: 6`。首次被机会栏抽中当天算第 1 天并设 `flag.door_shiba_seen`；之后每天早晨自动上晨报，第 `doorShibaDays` 天生成柜台访客（`dog:shiba`），选项 `opt.give_water`（非默认）/ `opt.no_thanks`（默认）。选"给它一碗水"时按 `doorShibaStar` 造"门神"（柴犬、劳模、全部已解锁饮品、忠诚 `doorShibaLoyalty`），走 `recruitFromEvent` 的满员兜底并计入 `UsedNames`；机会被接受 `tension + tensionOppAccept`。默认答复或过期都结束链条，不再出现 | `balance.doorShibaDays`、`doorShibaStar`、`doorShibaLoyalty`，`lines.dog.door_shiba` |
| A133 | 3.12、3.8 越狱狗链 | 第 `jailbreakWeekMin..Max` 周，当天生成了 1 位面试者且未设 `flag.jailbreak_seen` 时，在面试生成之后判定一次 `jailbreakChance`：命中则复用该面试者的 ID / 品种 / 名字，改为劳模、无线索、会全部已解锁饮品且全 `maxStar`，并记下 `Scripted.JailbreakDogID`；其 `expectedWage` 全程 `× jailbreakWageMul`。录用（`hire`）或邀请名片入职（`inviteCard`）时设 `flag.jailbreak_hired`、`flag.jailbreak_week = 入职周`，并按 `IntRange(jailbreakPoliceWeekMin, jailbreakPoliceWeekMax)` 与周内等概率 1 天挂起警犬上门（超过 `totalWeeks` 截断到第 8 周）。名片期间链条暂停；名片被丢弃 / 作废 / 邀请被拒则链条结束（保留 `jailbreak_seen` 防重复）。警犬访客默认「包庇」：`jailbreakCheckDays` 天后早晨按 `jailbreakCaughtChance` 判定，命中罚 `jailbreakFine`、越狱狗被带走、tension `+ tensionBadHit`；「举报」立即 `+jailbreakBounty` 并离职；「劝它自首」当场离职（不占编制），`jailbreakAwayWeeks × daysPerWeek` 天后以忠诚 `jailbreakReturnLoyalty` 归来，走 `recruitFromEvent` 兜底 | `balance.jailbreak*`、`tensionBadHit` |
| A134 | 3.8、3.12 工会链 | `UnionRage ≥ unionFlyerEvery` 且未发过传单时，早晨晨报追加一条 `EVT_UNION_FLYER`（warning），怒气回落到阈值以下时清除标记以便下次可再发。任一天早晨 `UnionRage ≥ unionRageTrigger` 且没有待处理 / 排队的工会代表时，立即生成工会代表访客（不必等周结算第 6 步）；周结算已生成的排在 `Queue` 里，因此不会重复。谈判使怒气归零时也清除传单标记 | `balance.unionFlyerEvery`、`unionRageTrigger` |
| A135 | 4.1、3.12 | `GameState` 新增 `Scripted ScriptedState`（纯值字段：恋情两只狗 id、柴犬连续天数、越狱狗 id / 警犬日 / 自首待归来的完整 Dog），`Clone` 深拷贝其中的 Dog。新增 `Visitor.Kind = "scripted"` 承载 scripted 链生成的访客（`EventID` 为 `door_shiba` / `jailbreak_police`，不在 `events.json` 中），顺延过期同样按默认结算；新增 `Pending.Kind` 的 4 个值：`romance` / `jbCaught` / `jbReturn`。晨报条目 ID `EVT_UNION_FLYER`、`EVT_JAILBREAK_POLICE` 只用于显示，不进 `events.json` | — |

## S6 新增（A136 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A136 | 2.6、7.5 S6、A59⑧ | 2.6 的 Host 接口没有"选屏 / 区域框"入口，S6 又要求 8 个 `screenshot` 屏幕名与 `--show-regions` / `F1`。在 `internal/app` 增加 1 个**仅调试**导出函数 `DebugScreen(name string, showRegions bool) bool`：只由 `cmd/sim`（截图）与 `cmd/wwgame`（启动参数 / F1 输入转发）调用；`cmd/wwgame-wasm` 与 `game.js` 不调用，2.6 的 wasm 导出表与 `wasi_imports.txt` 不变，平台层仍只显示帧缓冲 / 转发输入 / 读写存档、不绘制像素 | — |
| A137 | A49、7.4 S6 | `Init(nil)` 默认仍是 S1 测试画面（色条、点击计数、十字），8 张静态画面只在调试选屏后生效；`screenshot title` 显示正式开局页。这样 `app_test.go` 的既有断言与 `checkwasm smoke` 的逐像素比对都不变，S7 接流程时再换默认画面 | — |
| A138 | 铁律 3 / 8、7.5 S6 | "写死的假数据"数值全部放 `config/ui.json` 新增的 `mock` 段（A43 允许 ui.json 有 core 不认识的字段）；8 个画面所需文案新增为 `config/lines.json` 的 `ui.*` 键（含 `{n}` / `{w}` / `{a}` 等模板变量，由 app 层在 `ParseUI` 时格式化一次），`internal/app` 与 `internal/render` 不出现非 ASCII 字面量，也不写死规则数值。新增汉字由 `go generate ./...` 重烘焙字体（B-5）；emoji（📰💡⚠️）不进字体，用 8×8 占位色块 | `ui.json.mock`、`lines.json` 的 `ui.*` |
| A139 | 5.2、5.3 | `visitor` / `open` / `evening` 画 5.2 的完整主画面（8 区域）；`ledger` / `newspaper` / `handbook` 在主画面上压暗后以 `popup` 240×180 居中弹窗承载；`title` / `ending` 为整屏独立版式，同样用 `popup` 矩形承载标题、种子键盘与结算摘要；`resumeCard` 只在 `visitor` 出现。背景压暗 50% 用 `Frame.Dim` 的棋盘覆盖（只用 16 色、不做 alpha 混合 / 渐变），账本第 2 页、名片夹弹窗、员工详情弹窗、设置弹窗由 S7 流程展开 | `ui.json.regions.popup`、`popupDim` |
| A140 | 5.7、2.2、5.5 | `internal/render/placeholder.go` 只接收 `render.Color` 与尺寸参数，不 import `config`；`internal/app/uiconfig.go` 把 `breeds.json` 的 `color` 经新增的 `render.ColorByHex` 映射到 16 色后传入（8 个品种色本来都在 5.5 调色板里）。NPC 头顶单字存为 `lines.json` 的 `ui.npc.*` 键。占位图内部的矩形比例只是绘制常数，不是规则数值 | `breeds[].color`、`lines.ui.npc.*` |
| A141 | 5.2 调试、5.8 | 区域框标签是 app 层格式化的 ASCII `x,y,w,h` 数字串（不进 `lines.json`，与"数字格式化在 app 层"一致）；1px `Gold` 框 + `Milk` 字，标签贴在区域左上角内缩 1px；`F1`（Windows）与 `--show-regions`（截图 / 启动参数）共用同一开关，仍只使用 5.5 调色板颜色 | — |
| A142 | 7.5 S6、7.4 S7/S8 | 8 张图只画静态内容：打字机显示全文、按钮 / 键盘 / 选项一律不响应点击、置灰与 `CanDo` 原因用假文案；不调用 `core.Derive` / `core.CanDo` / `core.Apply`。5.7 的 8 种动画（S7 做 #1/#3、S8 补齐）、5.5 的颗粒 / 暗角（S8）均不在本阶段。所有屏幕每帧 0 堆分配（已有 `TestSteadyFrameNoAlloc` 的约束） | — |
| A143 | 2.10、7.4 S6 | 截图不挂进 `tools/build all`（不改变门禁步骤）：循环调用 `go run ./cmd/sim screenshot <name> <out.png> [--show-regions]` 生成 8 张 + 8 张区域框版共 16 张 PNG 到 `build/shots/`，命名 `<name>.png` / `<name>_regions.png`，仍是 2 倍最近邻 960×540；`go run ./tools/build all` 只验证 B-1～B-5 / B-7 与 B-2～B-4 仍全绿 | — |

## S7 新增（A144 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A144 | 5.4、2.10、A137 | `Init(nil)` / 无存档 / 存档损坏 → 开局页 `Title`；`--seed N` 跳过 Title 直接 `CreateGame(N)`；存档有效时按 `phase` 与 `ui.*SeenDay` 恢复画面（M-3）。S7 起 `Frame` 默认走正式流程，S1 测试画面只保留在 `DebugScreen("test")` 调试通道 | — |
| A145 | 4.5、A47 | 存档 `version` 仍为 3；`game` 为 `null`、JSON 损坏或 `core.FromJSON` 失败时**整份存档丢弃并回 Title**（不做迁移、不半恢复），`ui` 解析失败同样丢弃。`checkwasm smoke` 的夹具同步改为 `CreateGame` 的正式存档。A47 里 `version:2` 是 S1 的历史描述，以 spec 4.5 / 代码为准 | — |
| A146 | A136、A142、A143 | 保留 `internal/app/screens` 作为**唯一渲染层**，新增 `View`（ViewModel）：正式流程由 `GameState + Derived + Lines` 构造，`DebugScreen` 的 8 张静态图由 `ui.json.mock` 构造；不维护两套 UI。`DebugScreen` 仍是仅调试导出，`cmd/wwgame-wasm` / `game.js` 不调用，2.6 导出表与 `wasi_imports.txt` 不变 | `ui.json.mock` |
| A147 | 铁律 7、4.1、5.8 | `app` 不新增规则计算：`DayReport` 净利按 4.1 注释公式、结算页总净利 = `Σ History[].Net`、周几名称、`Reason.Vars` 的 `{n}` 填充、数字取整 / 千分位都属"展示层格式化 / 求和"，只在 `buildView()`（Apply / 读档 / 初始化时）算一次并缓存，不改 `GameState`。所有按钮可否点击与原因**严格来自 `core.CanDo`**（文本 = `Lines[Reason.Key]` + `Reason.Vars`），所有狗 / 饮品数值来自 `core.Derive` / `Config` | — |
| A148 | 5.4、5.7 #4、4.5 | 点「开店」时立即 `Apply(ActOpenShop)`（规则已算完 `today.timeline`），之后只按 `clockMs` 推进 `openSeconds × 1000` 毫秒的时间轴；×2 / ×4 用倍速乘 dt，跳过直接 `Apply(ActFinishDay)`，播完自动 `Apply(ActFinishDay)`。动画只改绘制、不改规则，跳过与否 `GameState` 相同。`Frame` 内 `Apply` 会置 dirty，符合 4.5 | `ui.openSeconds`、`ui.playSpeeds` |
| A149 | 5.4、3.2 | "逐个展示访客"的游标（`visitorIndex`、walk-in / typing / waiting / walk-out 动画阶段、弹窗栈、翻页码、种子输入）是 UI 状态，存在 `app.flowState`，**不进 `GameState` 也不进存档**；读档后从 `Visitors[0]`（第一个未答复）重新开始，恢复到同一天 / 同一阶段即满足 M-3 | — |
| A150 | 5.3、3.2 | `weekday = (day-1) % balance.daysPerWeek + 1`，新增 `ui.weekday.1..7` 文案键；`week = ceil(day / daysPerWeek)` 用 `GameState.Week` | `balance.daysPerWeek`、`lines.ui.weekday.*` |
| A151 | 5.3、3.13、4.1 | 结算页：新增破产标题键；总净利用 `Σ History[].Net`、周数取 `balance.totalWeeks`；最佳员工 = `History[].PerDog[].Board` 累计最高（并列取 id 小）；事件链由 `Flags` 白名单映射（`jailbreak_hired` / `good_shop` / `strike` / `sly_revealed`）；是否揭穿阴险狗 = `Flags["sly_revealed"]` | `balance.totalWeeks`、`lines.ui.ending.*` |
| A152 | 5.3、4.2 | 原因文本追加 `n/m` 数量用新增的 `ui.reason.*` 模板（`{n}` / `{m}`），不修改任何 `err.*` 文本（验收期望锁定）。账本第 2 页排行榜按 `WeekReport.PerDog[].Board`，人效比标红用 `Derived.EfficiencyLow`（`ui.effWarn`） | `ui.effWarn`、`lines.ui.reason.*` |
| A153 | 6.3 B-8、7.5 S7 | 新建 `frame_alloc_test.go` 按 spec 的 **≤20 次/帧** 且覆盖早晨 / 营业 / 打烊三个画面；实现仍争取 0 次（`app_test.go` 的 0 分配断言保留）。动画计时器全部预分配，不在 `Frame` 里构造对象 | — |
| A154 | 2.10、A59⑧ | S7 补 `--seed N`（Windows 外壳解析后调 `Init` 时直接开局；只转发参数，不画像素）；`F5`（调试构建从磁盘重载 `config/`）留到 S8 | — |
| A155 | 5.3、2.7 | 开局页「随机」种子用 `clockMs` + 指针坐标 + 点击计数的固定整数哈希生成（不引入 `time` / `os` / `math/rand`），保证 Windows 与 wasm 逐位一致；种子数字键盘不调用系统键盘 | — |
| A156 | 5.7、7.5 S7 | S7 只做动画 #1（访客进出，`walkMs` / `walkFrames`）与 #3（打字机，`typeCps`，点击立即全文）；营业画面只显示时间轴进度与倍速 / 跳过按钮，不画 #4 小客人走动、#5 飘字、#6 金币滚动、#7 弹窗落下、#8 打烊叠加（留 S8）；打烊变暗沿用 S6 的静态棋盘 | `ui.anim.*` |
| A157 | 4.2、5.3 | `needDog` 选项（如 `opt.let_dog_host`）点击时弹出"选一只狗"列表（当班员工按 id 升序），选中后再 `Apply(ActAnswer, DogID=...)`；无可选狗或 `CanDo` 返回 `err.need_dog` 时按钮置灰并显示原因。`Visitor.Vars` 的 `{name}` 由 app 层替换 | `lines.ui.pickdog.*` |

## S7b 规格变更（A158 起，v2.3 主玩法：逐单指派与客人反馈）

> 用户反馈：S7 的「开店 → 20 秒自动播放 → ×1 / ×2 / ×4 / 跳过」不符合主玩法预期；希望像《深空当铺》那样，每天有 N 位客人逐个上门，玩家指定哪只狗制作，并立刻看到客人反馈（例如让不擅长拿铁的狗做拿铁，挑剔客少给钱；富有的傻白甜客难喝也照给）。这是**规格级变更**，先改 spec / 本文件，S7b 实施，不进入 S8。

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A158 | 3.2、3.6、6.2、铁律 1 | **双路径设计**：`ActOpenShop` 仍按 3.6 原算法一次算完全天（默认 / 自动指派路径），验收用例、`tests/fixtures/excel_8w.json` 对账、`RunExpected`、`AdvanceDay`、批量模拟、B-3 全部走这条，**算法、数值与 RNG 抽取顺序逐位不变**；玩家逐单 `serve` 是 `open` 阶段的可选覆盖，只改被指派的那一单。`tests/acceptance/`、`tests/fixtures/`、`xlsx/` 零改动，25/25 仍通过 | — |
| A159 | 3.6.1、4.3 | 新增 `config/guests.json`，首版 3 类客人：`regular`（普通，payMul 恒 1）、`picky`（挑剔，低星级扣钱）、`rich`（富有的傻白甜，不随星级扣钱甚至加成）。每类含 `id / nameKey / tag / weight / payMulByStar[1..3] / feedbackKeys`；名字与反馈文本都在 `lines.json` | `guests.json`、`lines.json` |
| A160 | 2.7、A61、A79 | 客人类型由 `seed / day / orderIndex` 的固定整数哈希按 `weight` 抽取，**不调用 `rng()`**，因此默认路径随机数序列逐位不变，#18 面试比例与 #10 对账不漂移。同一 seed 的同一天同一单客人类型恒定 | `guests[].weight` |
| A161 | 3.6.1、1.3 | 反馈只作用于**当单售价**：`price = round(售价[d] × priceMul(dog,d) × payMulByStar[star])`，用差额覆盖 `Today.Revenue / Gold / Timeline[i]`；`cost` 只随饮品与效果变，不变。不改客流、工资、心情、升星、投诉、周报结构与其它订单。`star = dog.Stars[该饮品]`，不会做的狗不可选；产能已在默认路径算完，逐单覆盖不再校验（不新增状态字段） | `guests[].payMulByStar` |
| A162 | 4.2、4.1、5.9 | 新增 `ActServe` 与 `Action.OrderIndex`（`Today.Timeline` 下标）；`CanDo` 校验阶段 / 下标 / 非流失单 / 未指派 / 狗当班且会做（`err.no_skill` 等文本键同步进 `lines.json`）。选狗列表复用 A157 的弹窗范式（当班且会做，按 id 升序，最多 5 只），按钮置灰时显示 `CanDo` 原因 | `lines.err.*` |
| A163 | 4.1、4.5 | `Sale` 新增 `Guest / PayMul / FeedbackKey / Assigned`；默认路径全为零值（#08 逐字段断言不受影响），`PayMul = 0` 等价 1、不应用反馈。存档 `version` **保持 3**：`FromJSON` 用普通 `json.Unmarshal`，旧存档缺字段按零值读入（视为未指派 / 无反馈），不迁移、不废弃已有进度 | — |
| A164 | 1.2、5.3、5.4、A149 | 保留一个「开始营业」入口（原「开店」改名）作为早晨 → 营业的转折；**删除 ×1 / ×2 / ×4 / 跳过与 20 秒播放**，改为逐单订单卡 + 「一键自动」（把未指派订单按默认结果结算）+ 「打烊」。`finishDay` 无额外前置。当前第几单是 UI 游标，不进 `GameState`、不进存档。**待用户确认**：若"没必要按开始"指完全不要这个按钮，则改为早晨访客处理完自动进入营业 | `ui.json`（`openSeconds` / `playSpeeds` 保留但不再消费） |
| A165 | 1.3、1.5、铁律 5 | 1.3「两个出口」补唯一例外：逐单反馈只改当单售价，不改客流 / 工资 / 其它系统；1.5 把「小费、指名排队」从禁止项改为简化版首版功能（小费 = `payMul`，指名排队 = `serve`），玩家自由定价、价格弹性、顾客落座、讨价还价仍延后 | — |
| A166 | 7.4、7.5、0.3、0.4 | 阶段表新增 **S7b（在 S7 与 S8 之间）**：S8「不改流程 / 规则 / 坐标」且素材动画需按新营业画面制作，主玩法不能塞进 S8；S9 微信适配、S10「只改 config/cmd/sim，不改 core」也不合适。S8 顺延并微调为"基于 S7b 营业画面补素材 / 动画"，S9 / S10 编号不变 | — |
| A167 | 6.4 M-5⑧、5.7、B-8 | M-5⑧ 改为「逐单指派 / 一键自动 / 不指派对未指派订单结果相同」；5.7 #4 按订单逐个上门、#5 飘字改为该单金额与反馈文本；B-8 仍在早晨 / 营业 / 打烊三画面测 ≤20 次/帧，`serve` 走 `buildView` 缓存、不在 `Frame` 里分配 | — |
| A168 | 3.6.1、3.3、6.1 #01–#05 | 「不擅长某款饮品」= 该狗对该饮品星级低（1★）；**不会做的狗不可选**（`err.no_skill`）。既有 `breeds[].perk.starBonus`、`startStar`、`starCups`、`drinks[].price/cost` 等数值**一律不动**（#01–#05 期望工资、#10 对账都锁定），客人反馈只按当前实际星级查 `payMulByStar`。用户举例中的"泰迪不擅长拿铁"与现有配置（泰迪拿铁 `starBonus +1`）方向相反，以配置为准，不为此改品种数值 | `guests[].payMulByStar` |
| A169 | 3.6.1、5.3 | 流失单（`noSkill` / `busy`）在逐单呈现时显示"没人会做 / 忙不过来"且不可指派，点「下一单」推进；`Sale.Guest` 留空，因此 #08 的 `Timeline[0]` 除零值新字段外完全不变 | `lines.ui.order.lost.*` |
| A170 | 3.6.1、5.4、A164 | 「一键自动」是**纯 UI 动作**：只把 `flowState.orderIndex` 设为订单总数，不调用 `Apply`、`GameState` 完全不变；与逐单不指派直接 `ActFinishDay` 的 `StateHash` 相同（由 `TestAutoAndUnassignedSameRules` 钉住） | — |
| A171 | 4.5、A149、M-3 | 读档恢复到 `open` 阶段时，订单游标定位到第一个 `Lost == "" && !Assigned` 的订单；已 `serve` 过的单不可再指派（A162），一键自动跳过的单因未写 `Assigned` 会在读档后重新出现（游标不进存档的已知代价，玩家再点一次即可） | — |
| A172 | 5.2、5.3、S6 | 逐单订单卡**完全复用 5.2 已有区域、不新增坐标**：`dialog` 显示订单标题 / 客人 / 点单 / 反馈，`staffList` 仍是员工列表（选狗走弹窗），`actions` 放「指定员工 / 一键自动 / 下一单 / 打烊」四个按钮（原 `SpeedRects` 位置）。S6 已确认的 8 个 `regions` 与 `palette` 零改动 | `ui.regions`、`ui.minHit`、`ui.hitPad` |
| A173 | 3.6.1、A159 | `guests[].payMulByStar` 与 `feedbackKeys` 长度都等于 `balance.maxStar`（3），下标 = `star - 1`；`star == 0`（不会做）由 `CanDo` 提前挡掉，`ValidateConfig` 校验数组长度与所有文本键 | `balance.maxStar`、`guests[]` |
| A174 | 2.7、A160、3.6.1 | 客人类型哈希定死为：`h = seed ^ day*2654435761 ^ orderIndex*2246822519`；`h ^= h>>16`；`h *= 2246822519`；`h ^= h>>16`；取 `h % 65536 / 65536 × Σweight` 按 `guests.json` 顺序加权取第一个累计和超过者。全部乘子 / 位移 / 除数写成 `core/serve.go` 的 const（B-7），不调用 `rng()`，两平台逐位一致 | `guests[].weight` |
| A175 | 5.7 #5、A156 | S7b 的客人反馈在订单卡里**静态显示一行**（指派后显示 `FeedbackKey` 对应文本），点「下一单」清除；飘字 / 金币滚动 / 弹窗落下等动画留 S8。价格用 `roundPrice`（`float64(int64(v+0.5))`，常量写进 `serve.go`），与 spec 3.6.1 的 `round(...)` 一致 | `lines.guest.feedback.*` |
| A176 | 5.3、5.5 | 客人类型 `tag` 复用 5.3 已有的 `info` / `opportunity` / `warning` 三色（蓝 / 金 / 红），不新增调色板颜色；`guest.regular/picky/rich` 分别用 info / warning / opportunity | `guests[].tag` |
| A177 | 4.1、6.1 #08 | `Sale` 的新字段在 `runBusiness` 里只有成功单填 `Guest`；`PayMul / FeedbackKey / Assigned` 默认全零值，`PayMul == 0` 等价 1、不应用反馈。lost 单连 `Guest` 也留空 | — |
| A178 | 3.6.1、A161 | **serve 不转移业绩**：按 spec 3.6.1 只覆盖 `Today.Revenue / Gold / Timeline[i]`，`Today.PerDog`、`Dog.Cups`、`Dog.Week.*` 保持默认 / 自动指派的记录不变；因此账本的"每只狗杯数与营收"仍按默认指派显示。若后续要让业绩跟随玩家指派，需先改规格再实现 | — |

## S8 新增（A179 起，素材管线 / 8 种动画 / 质感）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A179 | 5.6、7.5 S8、2.8 | `assets_src/` 目前只有 `.gitkeep`，且 spec 7.5 附注明确"像素画由美术提供，AI 不画"。S8 交付的是**资源管线 + 动画 + 质感**，不生成 / 绘制任何正式 PNG：`tools/packassets` 对空目录输出一个合法的**空图集** `atlas.bin`（只有头部），全部画面继续回退 `placeholder.go`；5.6 的 13 类素材逐条列进 `docs/ASSETS_TODO.md`（文件名 / 尺寸 / 帧数 / 用途 / 状态）。美术交图后只需把 PNG 放进 `assets_src/` 再 `go generate ./...`，渲染层自动切换、无需改代码 | `assets_src/`、`internal/res/atlas.bin` |
| A180 | 2.8、5.6、4.1 | `atlas.bin` 格式定死为：4 字节 `WWA1` + `uint16 version=1` + `uint16 count`；每个条目 `uint8 nameLen` + ASCII 名字（不含 `.png`）+ `uint16 frameW/frameH/frames` + `uint32 dataLen` + 4 位索引数据。数据按帧连续、行优先，每两个水平相邻像素打包成 1 字节（低 4 位 = 左像素；奇数宽最后一字节高 4 位补 0）；**索引 0 = 透明，1..16 = `render.Palette[0..15]`**。`tools/packassets` 与 `internal/render/atlas.go` 共用一个格式常量，单测钉住往返一致 | — |
| A181 | 5.5、B-7、A142 | spec 5.5 写"叠加层不受调色板限制"，但 `screens_test.go` / `placeholder_test.go` 钉死整帧只用 16 色。S8 的噪点（2%）与暗角仍**只用 16 色内的 `Outline` / `Night`**，不引入新色值；`screens.Context` 增加 `Grain bool` + 预计算 `Effects`：正式流程按存档 `uiState.Grain` 叠加，**8 张静态回归图与所有测试 Context 默认 false**（A142 保持）。噪点用固定整数哈希生成一次查找表，不用 core 的随机数、不逐帧变化；暗角同样固定。噪点取 `PanelDark`、暗角取 `Night`，且**跳过 `Milk` / `Cream` / `Gold` 的亮色文字与按钮像素**（否则 2% 噪点会把弹窗文字打脏、可读性下降） | `ui.grainStrength`、`ui.vignetteRadius` |
| A182 | 5.7 #8、A139 | "透明度 0→50% 分 4 步"与 A139"不做 alpha / 渐变"冲突：实现为 `DimStep(step, steps)` 按 `(x+y) % (steps*2) < step` 逐帧增加 `Night` 棋盘覆盖率，step=0 无覆盖、step=4 为 50%，只用 16 色；`closeAlpha` 只作为目标覆盖率常量（0.5）入参，不做混合。静态 8 图的 `evening` 仍用固定 50% `Dim` | `ui.anim.closeSteps`、`closeAlpha` |
| A183 | 5.7 #1、5.6 | 5.6 的狗 4 帧已被"待机 2 + 说话 2"占满，#1 的"2 帧走路"**复用待机 2 帧**逐帧切换 + x 从 `visitorDoorX` → `visitorCounterX`，不新增素材帧；`walkFrames=2` 就是这两个待机帧。答复后 `vpWalkOut` 把 x 切回门口并在 `walkMs/2` 后回到 `vpWalkIn`（新访客走入）。`customer_<n>.png` 的 2 帧直接对应 #4 的走路 | `ui.anim.walkMs`、`walkFrames` |
| A184 | 5.7 #6、A149 | 金币滚动起点：`buildView` 记 `GoldFrom → GoldTo`（上次显示值 → 当前 `GameState.Gold`），在 buildView 时预格式化 `goldSteps` 个中间字符串缓存进 `View`，`Frame` 只按整数步号取索引、不拼接字符串；`Init` / 读档时 from=to 不滚动，`serve` 改价后同样滚动。计时器是 UI 状态、不进存档 | `ui.anim.goldSteps`、`goldMs` |
| A185 | 6.3 B-6、7.5 S8、tools/build | B-6 由 `go generate ./...` 里的 `tools/packassets` 实质保证（尺寸 / 帧数 / 16 色不合规即报错退出，generate 步骤失败 → `tools/build all` 失败）；删除 `tools/build/main.go` 里只打印的 `todo("packassets（B-6，S8）")`，并把 generate 描述补上 packassets / winicon。不改 GOOS/GOARCH/GOAMD64/-buildmode（铁律 9） | — |
| A186 | 2.10、A154、A136 | `F5` 纳入 S8：`cmd/wwgame` 在 `//go:build windows && wwdebug` 之外的普通构建里也响应 F5，从**当前工作目录的 `config/`** 读全部 `*.json`（平台层负责 IO），把 `map[string][]byte` 传给新增的仅调试导出 `app.DebugReloadConfig`；app 用 `core.LoadConfig` + `screens.ParseUI` 重建 cfg / Layout / Mock / Lines 并 `buildView()`，字体不重载（仍是 embed 的 `font.bin`，新文案若含未烘焙字会显示 fallback，故改文案仍需 `go generate`）。`loadDebugUI` 增加 files 参数以支持磁盘 ui.json；`cmd/wwgame-wasm` / `game.js` 不调用，2.6 导出表不变 | — |
| A187 | 5.7、铁律 3 | 8 种动画的数值语义统一为"逐帧切换、不做插值"：#2 说话每 `talkFrameMs` 在 2 帧间切换；#4 订单客人按 `walkMs/walkFrames` 逐帧从门口到柜台（流失单走到一半转身，头顶 `ui.open.lost` 的 `?`）；#5 飘字 `floatMs` 内上移 `floatPx`（总位移，分 4 步），`serve` 后当单 `Sale.PayMul < 1` 用番茄红、否则金色；#6 金币 `goldMs` 内 `goldSteps` 步线性取整；#7 弹窗 `popupMs` 内 `popupSteps` 步从上方落到居中（命中区保持最终位置，动画期间 200ms 的偏差可接受）；#8 见 A182。新增 `ui.anim.goldMs` / `closeMs` 与 `ui.vignetteRadius`，全部数值进配置 | `ui.anim.*`、`ui.vignetteRadius` |
| A188 | A142、A172、5.6 | 静态 8 图接入 atlas 精灵（缺素材仍回退占位图）但**不叠加颗粒 / 暗角、不播放动画**，保证 16 色断言与 5.2 坐标对照表不变；8 个 `regions`、`palette`、`minHit/hitPad` 与所有坐标零改动。NPC 数量按 5.6 的 7 个（含 `police`），A121 的 6 个列表视为历史遗漏；`PlaceholderCustomer` 由 #4 启用；`openSeconds` / `playSpeeds` 按 A164 保留但继续不消费 | — |

## S9 新增（A189 起，微信小游戏完整适配）

> S9 提示词第 1 条的 7 项（安全区、pixelRatio、每帧重取 `memory.buffer`、`wx.onHide` 存档、`WXWebAssembly` 提示、只加载 `.wasm.br`、`ww_set_viewport`）在 S1 已全部实现；本阶段只补缺口、订正文档、做小屏客观回归。

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A189 | 5.9、7.5 S9、A172、A188 | 「12px 字在 2 倍下清晰可读」的判定口径：`cmd/sim screenshot` 的 960×540（2 倍最近邻）PNG 目视；命中区由 `screens/hits_test.go`（扩 pad 后 ≥ `minHit`、不越界、同排按钮中心不互相覆盖）与 `app/small_screen_test.go`（1334×750 scale=2、2400×1080 安全区 scale=4 的换算与真实 `Pointer` 点击）自动检查。**S6 已确认的 8 个 `regions`、全部坐标、`minHit/hitPad` 一律不动**；若目视发现问题，按规格变更同时改 `ui.json`、spec 5.2 与 `TestRegionsMatchSpec52`，而不是随手调坐标 | `ui.minHit`、`ui.hitPad` |
| A190 | 2.9 显示、A59⑥ | `wx.onWindowResize` 时除重取窗口信息外**也要重取 `pixelRatio`**（`dpr = info.pixelRatio \|\| 1`）再设画布尺寸并 `setViewport()`；WebGL 纹理不变，`present()` 每帧 `gl.viewport` 自适应，无需重建 GL。这是 2.9「画布 = windowWidth × pixelRatio」在窗口变化后的唯一缺口 | — |
| A191 | 7.9、6.3 B-4 | 「不留旧产物」由 `checkwasm size` 的白名单**检测并让构建失败**实现，不自动删除 `minigame/` 里的任何文件（避免误删用户文件）；`buildWasm` 只覆盖 `wwgame.wasm.br` | — |
| A192 | 0.3、2.9、5.1、6.3、7.9 | 本阶段只订正文字与现状不符处，不改实现：0.3 的 S9 必读补 5.9/6.4；2.9 安全区改为「优先 `wx.getWindowInfo`、退回 `getSystemInfoSync`」（A59②）；5.1 的幽灵符号 `ww_blit_rect` 改为 2.6 的 `ww_blit_x/y/w/h` 四个导出；6.3 B-4 明确 4 个壳文件 + 唯一 `.wasm.br` 与 1 个忽略文件（A55）；7.9 措辞与 A191 对齐。2.9「64 位参数」指向附录 A.6 的引用**有效**（A.6 风险表确有 `wasm-opt --legalize-js-interface` 应对），不订正 | — |
| A193 | 6.4 M-2 / M-4、7.5 S9 | 真机预览步骤由 AI 在阶段汇报里给出，不写进 spec（按 S9 门禁措辞）；`750p 小屏` 统一理解为 5.9 的横屏 1334×750（scale=2）；「画面清晰 / 按钮点得准 / 玩完 1 周不卡顿」分别对照 960×540 截图、B-8（≤20 次/帧）、B-4 与 B-3，不另设量化阈值。M-2 / M-4 由用户实测后回复结果，AI 不代报通过 | — |
| A194 | 2.9 64 位参数、附录 A.6 | `clock_time_get` 的 i64 `precision` 参数仍需引擎的 i64↔JS 互操作；实现只用两次 32 位写入规避 BigInt **写内存**，本阶段不引入 `wasm-opt` 等后处理工具（A.6 要求"需人确认后再引入"）；iOS 若报 i64 / BigInt 错误，列为 M-4 的真机结果再按 A.6 处理 | — |
| A195 | 2.9 `game.js`、6.3 B-7、铁律 10 | `game.js` 300 行上限由 `checkrules` 的 `checkGameJS` 只数 `\n` 实现（空行 / 注释也计入，末尾无换行 +1）；不检查「不引入 npm / 适配器 / 框架 / 不用 wasm_exec.js」，由人工审查。S9 增补 1 行后为 234 行，仍有余量；本阶段不改检查器口径 | — |

## S8-b 实施（A196 起，v2.4 用人体验）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A196 | 3.8.1、铁律 1、A158 | **双路径范式延续**：`balance.json` 的 `dailyCupsEnabled=false` / `paydayWeekday=7` 是 core 默认路径（验收 / `xlsx` 对账 / `RunExpected` / `AdvanceDay` / `DebugSimHash` / `checkwasm`），逐位不变；另设 `liveDailyCupsEnabled` / `livePaydayWeekday` 两个配置键，由 `app.Init` 覆盖到 `st.cfg.Balance`，只影响正式玩家流程。这样既不改锁定夹具，又不需要在 Go 里写死数值（铁律 3） | `balance.dailyCupsEnabled`、`paydayWeekday`、`liveDailyCupsEnabled`、`livePaydayWeekday` |
| A197 | 3.6、3.8.1、5.3 | 「每狗每日至少 3 杯、满级 10 杯」实现为 `DailyCups(d,c)` 派生：按该狗**最高饮品星级**查 `dailyCupsByStar`（长度 = `maxStar`，下标 = 星级−1），开启时替换 `runBusiness` 的统一 `capServed`，仍与 `dayMinutes` / `serveTime` 取交集；关闭时返回 0 沿用 `ceil(customers×capRatio)`。**不写进 `Dog` 结构**（#22/#24 的完整档案比对、存档格式都不动），只在 `DogDerived.dailyCups` 暴露为技能特性 | `balance.dailyCupsByStar` |
| A198 | 1.2、3.2、3.8.1 | 「每周五结算」= 每周第 5 天**发周薪**（`ContractWage` 本来就是周薪），周报 / 清零 / 解锁 / `Ending` / `WeekAcc` 边界仍在每周第 7 天。`nextDay` 只在非周结算日且 `isPayday` 时调 `step01PayWages`；`weeklySettlement` 在 `paydayWeekday != daysPerWeek` 时跳过第 1 步，避免双发。默认 7 时完全走原路径；顶栏在发薪日追加「周五发薪」，用 ASCII 空格分隔（B-7） | `balance.paydayWeekday` |
| A199 | 3.8.1、4.1、4.2、7.5 S8-b | T-0 用 3 个新 `ActionType`（`t0Start` / `t0Hire` / `t0Skip`）+ `GameState.t0Candidates` / `t0Done` 独立字段实现；候选复用 `newApplicant` 的抽取顺序，只消耗本次 `Apply` 的 `Rng`。**不塞进 `Applicants`（`maxApplicants=1` 不变式）与 `Visitors`（`ui.maxVisitors=3`）**，`CreateGame` 默认状态与 RNG 次数不变（#18/#21/#19/B-3 不受影响）。`t0Hire` 走 `joinDog` 后把 `StartsDay` 改为当天，让第一天开张就能用；`t0Skip` 也收敛 `t0Done`。读档时 `restorePopups` 恢复未完成的 T-0 弹窗 | `balance.t0CandidateCount` |
| A200 | 3.8.1、5.3 | 弹窗最多 9 行，因此员工详情做**两页**（`popup.page` 翻页）：基础属性 / 技能特性；T-0 弹窗每个候选占 2 行（名字·品种·性格 / 星级·周薪），共 7 行，候选行用不绘制的命中区（`hidden`）点击。候选周薪由 `core.T0Wage` 派生（`deriveDog`），app 不做规则计算（铁律 7） | `lines.ui.t0.*`、`ui.dog.*` |
| A201 | 5.9、A188/A189 | ① 的解决方式：`screens.button` 与弹窗行新增 `fittedWidth`（按 `Font.Advance` 逐 rune 累加、超宽补 `…`，不分配内存），并把 4 个订单按钮文案缩短为「指派 / 自动 / 换单 / 打烊」（2 字 = 24px ≤ 35px 按钮）。**不改 8 个 `regions`、`minHit/hitPad` 与任何坐标** | `lines.ui.order.*` |
| A202 | 4.5、A145 | 存档 `version` 仍为 3；`t0Candidates` / `t0Done` 在默认路径为零值，`FromJSON` 用普通 `json.Unmarshal`，旧存档缺字段按零值读入（视为 T-0 已完成或未触发），不迁移、不废弃进度；`Clone` 用 `cloneEach(..., cloneDog)` 深拷贝候选 | — |
| A203 | 7.5 S8-b、测试 | 既有 app 测试用 `StartSeed` 开新局后会先遇到 T-0 弹窗，因此 `clickHitByID` 辅助在目标不是 T-0 按钮时自动先点 `t0.skip`；`TestWindowsPointerEndToEnd` / `TestFlowSaveRoundTrip` 显式验证 T-0 → 开业须知的顺序。新增 `core/s8b_test.go`、`app/s8b_test.go`、`screens.TestOrderButtonLabelsFit` 覆盖 6 项需求 | — |

## S10 实施（A204 起，事件补齐与批量模拟）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A204 | 3.12、7.5 S10 | 「20 条事件」按 `config/events.json` 的条目数计（16 + 4 = 20，**含 `EVT_NONE`**）；`EVT_UNION_FLYER` / `EVT_JAILBREAK_POLICE` 只是 scripted 链的晨报显示 ID（A135）、4 条 scripted 链也不在 `events.json`，都不计入这 20 条。`news.json` 的 11 条新闻是另一套 ID 命名空间，不作对应、不修改（`TestConfigNews` 逐项钉住）。3.12 的「下面 15 条已定」订正为「下表 16 条 + S10 新增 4 条」 | `events.json` |
| A205 | 3.12、7.5 S10、A92/A102 | 新增 4 条「用人」主题事件：`EVT_SHIFT_TRAINING`（info，全员 speed ×1.15 / 3 天）、`EVT_STAFF_MEAL`（info，全员心情 +8）、`EVT_RECRUIT_FAIR`（opportunity，带 visitor + 2 选项 + `shiftAvgStar` check，恰好 1 个 isDefault）、`EVT_UNION_BONUS`（warning，带 visitor + 2 选项，`gold −120` 与 `dogStat`）。只用 3.12 的 6 种效果或 check，「写全字段」按形态理解（info 用 default，带选项的必须 visitor，顶层 check 不与 options 同时）。**不设 `minStaff:2` / `hasDrink:coldbrew` / `anyDogLoyaltyLt`** 等 `AdvanceDay` 全默认（全程 1 只狗）永不满足的 condition，使 `TestFullGameEvents` 的「20 局至少出现一次」由配置自然满足，不改 `internal/core` 任何文件 | `events.json`、`lines.json` 的 `evt.*` / `visit.*` / `opt.*` |
| A206 | 7.5 S10、core 测试 | 新事件把 4 个权重槽加入 `pickEvent` 的权重池，会改变晨报抽取结果（RNG 消耗次数不变）。`TestUnionStrikeAndNegotiate` 隐含「`advanceN(...,30)` 后无临时 trafficMul 效果」，在 4 条新事件 weight=10 时失败（1.5125 vs 1.1）。**用纯配置调整解决**：4 条统一 weight=8，测试通过；不改 core 规则也不改 core 测试。此权重与既有随机序列耦合，后续若再改事件权重需重跑该测试（已记入已知问题） | `events.json` 的 `weight` |
| A207 | 6.5、7.5 S10、B-7 | `ww_sim batch --runs N [--weeks W]`：`seed = 1..N`（默认 100，上限 10000）、周数默认 `balance.totalWeeks`，严格走 `core.CreateGame` + 逐次 `core.AdvanceDay`（全选默认，A92/A102，不引入招人策略）。6 项统计口径：破产率 = `EndingBankrupt` 局数 / 局数；平均周净利率与平均工资占比 = **8 周 × 100 局合计** 的 `ΣNet / ΣRevenue`、`ΣWages / ΣRevenue`（与 `TestExpectedCmdTable` 的 23.93%/45.48% 同一口径）；事件触发次数按 `GameState.Newspaper` 的晨报 ID（`EVT_NONE` 抽中不入晨报、不计数）；事件链触发次数按 4 个链里程碑晨报 ID + `flag.jailbreak_hired` / `flag.good_shop`（每局每标志最多 1 次）；单次坏事最大损失取 `WeekReport.EventGold` 的最小负值，除以**当周净利绝对值**（亏损周避免负比值误判达标）。输出全英文、仿 `ww_sim expected` 的列格式，附 6.5 目标与 `ok/low/high` 状态 | — |
| A208 | 6.5、7.5 S10、附录 A.4 | 6.5 对照只给「配置键 + 调整方向」的文字建议，**不落盘任何数值改动**（铁律 1、A158/A196 双路径）。批量模拟玩家全选默认、全程只有开局 1 只狗，而 6.2 / A.4 的期望值模型是 4 只狗 + 排入新闻，两者口径不同，因此「周净利率 / 工资占营收」不达标属结构性差异，不能直接当作调参结论；A.4 的「×5 倍」「40%→55%–60%」属设计背景、0.3 也规定 S10 不用读附录，不据此实现 | — |
| A209 | 7.5 S10、B-5 | S10 限定「只改 `config/` 和 `cmd/sim`」；新增汉字触发 `go generate ./...` 更新 `internal/res/font.bin`（B-5 必需的生成物，不改 `tools/bakefont` 代码）。`go run ./tools/build all` 的 10 步**不含 batch**，因此「batch 能跑完」由单独执行 `go run ./cmd/sim batch --runs 100` 验证并把输出贴给用户；`docs/spec.md` 3.12 补 4 行与计数订正，避免规格与配置不一致 | — |

## S10-B 规格变更（A210 起，v2.5：逐位面试 / 指派可视化 / 口碑经济）

> 来源：用户 4 张真机截图 + 一段玩法设想。**本轮只把总结写进 md，尚未实现**；下列是"建议口径"，
> 标「待确认」的必须在回复"开始"前拍板。规格集中在 `docs/spec.md` 3.8.2。

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A210 | 0.4、7.4/7.5、A158/A196 | 新增 **S10-B（在 S10 之后）**，v2.5 规格变更。沿用双路径范式：core 默认路径（验收、`tests/fixtures/excel_8w.json` 对账、`RunExpected`、`AdvanceDay`、批量模拟、B-3）算法、数值与 RNG 顺序逐位不变；小费 / 声望 / 商店 / 剩余次数只在正式玩家流程或新 `Action` 支路生效。`tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动，25/25 仍通过 | `balance.live*` 系列 |
| A211 | 3.8.2（1）、A199/A200 | T-0 改「一位一位来面试」：候选仍由 `ActT0Start` 一次性确定性生成（`t0CandidateCount` 不变、`CreateGame` 不变），弹窗一次只显示第 k 位的**属性词条**（名字 / 品种 / 表面性格 / 星级 / 期望周薪 / 擅长饮品），玩家选「录用 / 下一位 / 都不录用」，逐位消费后收敛 `t0Done`。候选游标是 UI 状态还是 GameState 字段**待确认**（进状态更利于读档恢复，但改存档形状） | `balance.t0CandidateCount`、`lines.ui.t0.*` |
| A212 | 3.8.2（1）、A172/A189/A201 | 用户允许「调整排版」：只改 `hits.go` 内部的订单按钮矩形（建议 2×2，每个 74×14，可放 5 汉字），把文案换回完整词组；**5.2 的 8 个 `regions`、`palette`、`minHit/hitPad` 与 `TestRegionsMatchSpec52` 全不动**。`flow.go` 的「这一单 15」需避让第二排。`fits_test` 的 `[4]string` 与同排不重叠检查要按新排版调整 | `lines.ui.order.*` |
| A213 | 3.8.2（1）、A197、A178 | 「今日剩余制作次数」= `DailyCups(d,c) − 今天已被玩家指派的杯数`。建议**新增正式流程支路的计数字段**（不写进 `Dog`，避免 #22/#24 全档案比对），`canServe` 只在开关开启时校验并给 `err.*` 原因；`runBusiness` 的局部 `served[]` / `cupCaps` 不变。员工详情去掉人效比，加剩余次数与「擅长饮品」（**待确认**：按 `Stars` 最高且会做的饮品，还是列出全部会做饮品与星级？） | `balance.dailyCupsByStar`、`lines.ui.dog.*` |
| A214 | 3.8.2（2）、A161/A165/A178 | `ActServe` 后弹**反馈弹窗**（很好喝 / 一般 / 难喝）替代订单卡静态一行；档位由 `seed/day/orderIndex` 确定性哈希 + `guests.json` 概率配置抽取，不消耗 `rng()`。**一杯收入 = 基础价 + 小费**（小费归老板）：基础价沿用 `售价[d] × priceMul(dog,d)`，小费按档位 × 客人类型配置（挑剔客 + 低星级可为 0 或负评）。记账沿用 A161 差额覆盖 `Today.Revenue / Gold / Timeline[i]`；**待确认**：小费是否单独成 `Sale.Tip` / 账本行、是否进 `Dog.Week.*`（进则改 A178 与 `serve_test.go`） | `guests.json` 新增档位 / 小费键、`lines.guest.feedback.*` |
| A215 | 3.8.2（2）（3）、A204/A206 | 「**配50%**」原文含义不明：建议理解为「很好喝且满意时按 **50% 概率**触发次日好评事件」，概率写进 `guests.json` / `balance` 配置，并在反馈文本里显示**可预测**的提示（如「客人说要推荐给朋友」）。好评 / 差评走 `Newspaper` 追加或 `Pending` 挂起，**不进 `pickEvent` 权重池、不消耗 `rng()`**，保住 A204 的 20 条事件计数与 A206 的随机序列耦合。**待用户确认含义** | 新 `balance.goodReviewChance` 等 |
| A216 | 3.8.2（3）、A196、1.3 | 新增**声望**状态（初值 / 上下限 / 好评差评增减 / 衰减全进配置）；难喝 + 挑剔客 → 投诉 + 次日差评 → 声望下降 → **次日客人变少**。实现只用现有 `Effect{Type:"trafficMul", Days:1}` 的一天期乘数表达，不改 `expectedTraffic` 与默认客流公式；声望字段在 `CreateGame` / `AdvanceDay` 恒为零值，Clone/ToJSON 深拷贝，`version` 仍 3、旧存档缺字段按零值读入。声望初值与乘数**待确认** | `balance.reputation*` |
| A217 | 3.8.2（4）、3.8、铁律 1 | 狗狗「老王」特殊商店：新 `Visitor.Kind` + 新 `ActionType`，只在正式流程触发（`AdvanceDay` 全选 default 不碰到）。商品建议「宣传」（一次性扣金币，次日且仅次日大客流乘数，第三日恢复，用 `Effect.DaysLeft=1`）与「扩展服务员上限」（只在正式流程支路放宽显示 / 判定，core `staffCap=5` 不变式、3.8「编制固定 5」、#21–#25 全不动）。**入口时机（早晨访客 / 打烊后 / 按钮）、商品清单与价格待确认** | `balance.shop*` 或新 `config/shop.json` |
| A218 | 6.3、7.5 S10-B、B-5/B-7 | S10-B 要动 `internal/core` / `internal/app` / `internal/app/screens`（S10 提示词的「只改 config/ 和 cmd/sim」不适用于本阶段）；新汉字触发 `go generate`（B-5），core 内不得出现 0/1/-1 之外的数字字面量（铁律 3）、app/render/cmd 不得有非 ASCII 字面量（铁律 8）。门禁：25/25、`checkrules`、`build all`（B-1～B-8）、M-5 仍全部为"是"、19 张截图重生成 | — |

## S10-B 实施（A219 起，v2.5 口碑经济）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A219 | 3.8.2、A196/A210 | 口碑开关沿用 `live*` 模式：`balance.reputationEnabled=false` 是 core 默认路径，`app.Init` 用 `liveReputationEnabled=true` 覆盖，只影响正式玩家流程。`GameState` 新增 `Reputation / PendingReview / ExtraStaff`（标量，Clone 自动带），`CreateGame` 设 `Reputation = reputationInit`；默认路径不发 `ActServe` / `ActShopBuy`，三者恒为初值或零值，`version` 仍 3、旧存档缺字段按零值 | `balance.reputationEnabled`、`liveReputationEnabled`、`reputationInit` |
| A220 | 3.8.2（1）、A211 | T-0 候选仍由 `ActT0Start` 一次性确定性生成（`t0CandidateCount=3`、`CreateGame` 与 RNG 消耗不变），弹窗一次只显示第 `t0Index` 位：进度 / 名字·品种·表面性格 / 星级·周薪 / 最多 3 行饮品星级 / 吸引力 / 提示，共 ≤9 行；按钮「录用 / 下一位 / 都不录用」。`t0Index` 是 **UI 状态、不进存档**，读档回到第一位重看（A211 的取舍） | `lines.ui.t0.*` |
| A221 | 3.8.2（1）、A212 | `SpeedRects` 改 2×2（`w=(actions.W-12)/2=74`），4 个文案换回完整词组「指定员工 / 一键自动 / 下一单 / 打烊」（48px ≤ 70px 可用宽）；当单金额从 `actions` 底部改画到订单卡第 5 行以避让第二排。**5.2 的 8 个 regions、palette、minHit/hitPad 与 `TestRegionsMatchSpec52` 全不动** | `lines.ui.order.*` |
| A222 | 3.8.2（1）、A213 | 「今日剩余制作次数」不新增状态字段：由 `LiveCupsUsed`（遍历 `Timeline` 数 `Assigned && DogID`）与 `LiveCupsLeft = DailyCups − Used` 派生；`canServe` 只在 `DailyCupsEnabled` 开启时校验并给 `err.no_cups`，关闭时完全不校验（core 默认路径与 `serve_test.go` 不变）。选狗弹窗列出**全部**狗、可否点击由 `CanDo` 决定，置灰显示原因；员工详情去掉人效比、加剩余次数与「擅长 X N星」（按 `Stars` 最高且会做的饮品） | `balance.dailyCupsByStar`、`lines.err.no_cups`、`ui.dog.*` |
| A223 | 3.8.2（2）、A214 | `ActServe` 后弹 `popReview`：「很好喝 / 一般 / 难喝」档位（按 `PayMul` 相对 1 判定）+ `guest.feedback.*` 文本 + 小费 + 当单金额 + 可预测提示，点「知道了」关闭；`applyAction` 已把游标 +1，弹窗显示的是 `reviewOrder` 那一单。**小费 = 当单售价 − 基础价**（`basePrice = round(售价 × priceMul)`），记为 `Sale.Tip`，沿用 A161 差额覆盖 `Today.Revenue/Gold/Timeline[i]`，不单独进 `Dog.Week.*`（A178 保持）；`payMulByStar` 公式与 `serve_test.go` 断言不变 | `guests.json`、`lines.ui.review.*` |
| A224 | 3.8.2（3）、A215/A216 | 「配50%」按 **50% 好评概率**实现（`goodReviewChance=0.5`），用 `seed/day/orderIndex` 固定整数哈希判定、不消耗 `rng()`；很好喝涨声望并预告好评，难喝 + 挑剔客掉声望、记差评并追加 `Effect{trafficMul, Days:1, StartsDay=明天}` 使次日客人变少。次日 `morning` 在 `buildNewspaper` 后追加 `EVT_GOOD_REVIEW` / `EVT_BAD_REVIEW` 晨报（app 层 `newsTitle` 映射标题），**不进 `pickEvent` 权重池**，保住 A204 的 20 条计数与 A206 的 RNG 耦合 | `balance.goodReviewChance`、`reputation*`、`reputationTrafficMul` |
| A225 | 3.8.2（4）、A217 | 老王商店**不新增 Visitor.Kind**（避免进默认访客队列），从设置弹窗的「联系老王」进入 `popShop`；购买发新 `ActShopBuy{shopItem}`，`CanDo` 校验 `ReputationEnabled` / 商品 / 金币（按钮置灰来自 CanDo）。宣传：一次性扣金币 + `Effect{trafficMul, Value=shopPromoMul, DaysLeft=shopPromoDays=1, StartsDay=明天}`，次日大客流、第三日恢复；扩编：`ExtraStaff++`，`staffFull` 改为 `len(Dogs) >= staffCap + ExtraStaff`（默认 0 → 不变式、#21–#25 不动） | `balance.shop*` |
| A226 | 3.8.2、6.3 | 新增 `internal/core/review.go`（口碑与商店）、`review_test.go`、`internal/app/s10b_test.go`、`TestConfigS10bDefaults`；`core/config.go` 的 Balance 新键与 `balance.json` 一一对应，避免 `DisallowUnknownFields` 报错。19 张截图重生成；`go run ./tools/build all` 10 步全绿（B-1～B-8，包体 1.10 MB / 3.5 MB）、`checkwasm smoke` 逐字节一致 | — |

## S10-B 澄清修订（A227 起，「配50%」与扩编阶梯）

> 用户澄清：「配50%」不是好评概率，而是**咖啡师技能匹配度决定的搞砸概率**；
> 咖啡好喝程度定义成 0~100 分数并分 5 档；老王改成按钮；扩编有明确的 4→8 阶梯价格。

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A227 | 3.8.2（2）、A215 | 咖啡好喝程度 = 0~100 分数。基础分按**该狗对点单饮品的星级**取 `coffeeScoreByStar=[62,78,92]`；用 `seed/day/orderIndex/dogID` 的固定整数哈希抽一次随机值（不消耗 `rng()`），若 `< coffeeRuinChanceByStar[star-1]=[0.5,0.25,0.08]` 则扣 `coffeeRuinPenalty=45`（搞砸），否则只在 `±coffeeJitter/2=±6` 内浮动；最后夹到 0~100。**擅长拿铁的狗做冰美式搞砸概率高、做拿铁低很多**由星级自然表达；哈希盐写成 const（B-7） | `balance.coffeeScoreByStar`、`coffeeRuinChanceByStar`、`coffeeRuinPenalty`、`coffeeJitter` |
| A228 | 3.8.2（2）（3）、A223/A224 | 分数按阈值分 5 档：`[90,100] 完美 / [75,90) 好喝 / [50,75) 普通 / [30,50) 差劲 / [0,30) 糟糕`（`coffeePerfectMin/GoodMin/NormalMin/BadMin`）。售价乘 `coffeeTipByGrade=[1.35,1.15,1.0,0.75,0.0]`，因此完美 / 好喝多给小费、差劲少给、**糟糕全额退款**；`Sale.CoffeeScore/CoffeeGrade` 记录结果，反馈弹窗显示档位 / 分数 / 小费 / 金额，反馈文本用 `coffee.*` 五档键。完美或好喝按 `goodReviewChance` 预告次日好评并涨声望；差劲 + 挑剔客或糟糕档触发差评、掉声望、次日客流惩罚 | `balance.coffee*Min`、`coffeeTipByGrade`、`goodReviewChance`、`lines.coffee.*` |
| A229 | 3.8.2（4）、A217 | 老王**就是按钮**：设置弹窗里的「联系老王」打开 `popShop`，不做上门访客、不新增 `Visitor.Kind`（避免进 `AdvanceDay` 默认访客队列）。商店常驻可进，不做"声望低才出现"的条件 | `lines.ui.settings.shop` |
| A230 | 3.8.2（4）、A217、3.8 | 扩编阶梯：正式流程上限从 **4** 起，`shopStaffPrices=[500,1000,2000,5000]`，依次 4→5→6→7→8（满级 8）。`GameState.StaffCapLive` 记录当前上限（`CreateGame` 设 `shopStaffCapStart=4`），`staffFull` 只在 `ReputationEnabled` 且 `StaffCapLive>0` 时用它，默认路径仍 `staffCap=5`（#21–#25 不变式不动）；`ShopStaffPrice` 导出给商店弹窗显示当前档位价格，满级返回 0、按钮由 `CanDo` 置灰。员工列表标题同步显示 `StaffCapLive`。旧 `ExtraStaff` 字段保留兼容但不再使用 | `balance.shopStaffCapStart`、`shopStaffPrices` |
| A231 | 3.6.1、A158/A196 | 新评分体系**只在 `ReputationEnabled=true`（正式流程）时生效**：`applyServe` 走 `coffeeScore → coffeeGrade → coffeeTipMul → applyCoffeeReview`；关闭时完全走原 `payMulByStar` 公式与 `guest.feedback.*` 键，因此 `serve_test.go` 的价格断言、默认路径的 `AdvanceDay` / 验收 / B-3 全部逐位不变，`Sale` 新字段在默认路径为零值 | `balance.reputationEnabled` |
| A232 | 6.3、7.5 S10-B | 重写 `review.go` / `review_test.go`（`TestCoffeeScoreAndGrade`、`TestShopBuyPromoAndStaffLadder` 等），`TestConfigS10bDefaults` 补咖啡数组与阶梯价格断言，弹窗测试补「好喝程度」与「扩编 4→5」。新汉字触发 `go generate`（796 字形）；`go run ./tools/build all` 10 步全绿、M-5 逐条仍为"是"、19 张截图重生成 | — |

## S10-B 澄清修订二（A233 起，T-0 可读性与翻页）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A233 | 3.8.2（1）、A220 | `ui.t0.stats` 去掉 6 位星级数字串（`starText`），改为只显示「期望周薪 {w}」；会做的饮品逐行显示「意式浓缩 1 星 / 美式 1 星 / …」（最多 3 行）。**员工详情技能页与名片夹同步**把星级数字串改成同样的饮品列表。`Sale` 不涉及；`starText` 仅剩名片夹旧用法已替换，函数保留未删 | `lines.ui.t0.stats`、`ui.t0.drink`、`ui.t0.hired` |
| A234 | 3.8.2（1）、A220、A199 | T-0 改为**可连续录用多位**：`applyT0Hire` 只把该候选从 `T0Candidates` 移除（继续 `joinDog`、当天上班），只有候选清空才 `T0Done=true`；`ActT0Skip`（「完成」按钮）清空剩余并 `T0Done=true`。弹窗按钮改为「录用 / 上一位 / 下一位 / 完成」四个（`PopupButtonRects(l,4)` 每按钮 54px，文案均 ≤3 字），`t0.prev`/`t0.next` 边界不越界、不循环；弹窗显示「已录用 {n} 只」（`len(Dogs)-1`，开局 1 只）。录用后弹窗保持打开，全部录完自动回到开业须知 | `lines.ui.t0.*` |
| A235 | 6.3、7.5 S10-B | 更新 `core/s8b_test.go`（连续录完 3 位）、`app/s8b_test.go`（翻页、已录用计数、不再出现星级数字串）；`clickHitByID` 的自动跳过名单补 `t0.prev`。`go generate`（796 字形）、`go test ./...` 全绿、`checkrules` OK、`go run ./tools/build all` 10 步全绿、19 张截图重生成 | — |

## S10-B 澄清修订三（A236 起，咖啡保底与员工疲劳）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A236 | 3.8.2（2）、A227 | 用户要求咖啡分数按星级保底：`coffeeScoreFloorByStar=[55,60,65,70,80]`（1★ 55、2★ 60、3★ 65、4★ 70、5★ 80）。`coffeeScore` 算出分数后按该狗对点单饮品的星级取保底（下标 `min(star-1, len-1)`，`maxStar=3` 时用前 3 项），再夹 0..100。**副作用**：保底 55 起，差劲 / 糟糕档（30–50 / 0–30）不再出现，差评与退款链在默认配置下不触发；若要恢复差评链，把保底调低或调高 `coffeeBadMin` 即可（只建议，不改用户给定值） | `balance.coffeeScoreFloorByStar` |
| A237 | 3.8.2（5）、A196 | **疲劳值**：`Dog.Fatigue int32`（0..`fatigueMax`=100）；`balance.fatigueEnabled=false` 为 core 默认路径、`liveFatigueEnabled=true` 由 `app.Init` 覆盖；每天早晨 `tickFatigue`：`OnShift && !OnLeave` → `+fatiguePerDay(30)` 封顶、否则 `−fatigueRest(60)` 下限 0；`Fatigue ≥ fatigueWarn(80)` 时 `serveTime × fatigueSlowMul(1.25)`。默认路径 Fatigue 恒 0，`AdvanceDay` / 验收 / B-3 逐位不变 | `balance.fatigue*`、`liveFatigueEnabled` |
| A238 | 3.8.2（5）、3.2/4.2、5.3 | **打烊后休息安排**：进入打烊画面时弹 `popRest`（标题「安排明天休息」+ 提示 + 每只狗一行「名字 疲劳 N · 明天上班/明天休息」），点 `rest:i` 发 `ActSetShift`（`phaseAllows` 的 evening 放开 setShift），确认按钮 `popup.ok`；读档到 evening 不重弹。**员工列表右侧的 6 格技能星级改为 5 格疲劳值**（`fatigueRow`：每格 20 点，≥80 标红，空 Gray、满 Mint）；**员工行去掉 `staff:` 命中**（不再能点「上班」随意切休息，只保留点头像 `dog:` 看详情）；`starRow` 仍用于简历小卡/名片等其它画面 | `lines.ui.rest.*` |
| A239 | 6.3、7.5 S10-B | 新增 `core/s10c_test.go`（保底分、疲劳 tick 与 slowdown、evening 的 setShift）与 `app/s10c_test.go`（休息弹窗、员工行无 staff 命中且显示疲劳）；`core/actions_test.go` 阶段表补 evening 的 `ActSetShift`；`clickHitByID` 增加 `popRest` 自动确认；`TestConfigS10bDefaults` 补保底分与疲劳断言。`go generate`（798 字形）、`go test ./...`、`checkrules`、`build all`、19 张截图 | — |

## S10-B 澄清修订四（A240 起，选狗弹窗表格）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A240 | 3.8.2（1）、5.3、A213 | 选狗弹窗 `popPickOrder` 由单行文本改为**列对齐表格**：`screens.Popup` 新增 `Table *PopupTable{Head, Widths, Rows, Disabled}`，`drawFlowPopup` 有表格时跳过 Rows 循环、调用 `drawPopupTable`（表头灰、数据行 Cream 或置灰 Gray、单元格列内居中、最多 7 行数据）；命中区换成 `PopupTableRowRects`（表头占第 0 行，数据从第 1 行起）。列头 = `ui.pickdog.colName`(「员工」) + 6 款饮品**两字简称**（`drink.short.*`：浓缩 / 美式 / 拿铁 / 卡布 / 摩卡 / 冷萃）+ `ui.pickdog.colLeft`(「余」)；数据 = 名字 + 每饮品星级（0 显示 `-`）+ 今日剩余杯数；行宽按字体 `Measure` 算，总宽 ≤ 弹窗内宽 228px，置灰原因不再塞进行内（避免截断），改为底部 Hint「灰显=不能指派；横排是饮品星级」。`popPickDog`（事件 needDog 选狗）仍用原文本列表 | `lines.drink.short.*`、`lines.ui.pickdog.colName/colLeft/hint` |
| A241 | 6.3、7.5 S10-B | 测试：`popupText()` 兼拼 `Popup.Table` 的表头/行文本；`TestPickOrderAndDogDetailShowAttributes` 改断言表格（列头含 4 个饮品简称与「余」「员工」，8 列、行数 = `pickIDs`、每行首尾非空）。新增汉字触发 `go generate`（801 字形）；`go test ./...`、`checkrules`、`build all`、19 张截图 | — |

## S10-B 澄清修订五（A242 起，面试简历小卡可读化）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A242 | 3.8.2（1）、5.3、A233 | 面试者简历小卡（`resumeCard` 96×110）里「会做的饮品」6 格数字格改成**可读行**：`ViewResume.Skills []string` 由 `resumeSkills` 预格式化（「意式浓缩 1 星 / 拿铁 2 星」，`ui.t0.drink` 键，最多 3 行），`drawFlowResume` 用 `render.Outline` 深色绘制；未填 `Skills` 时回退到旧的 `starRow`（静态/测试兼容）。仍显示品种、性格与期望周薪；`resumeSkills` 用 `d.Drinks` 顺序、不改变 `Dog` 结构 | `lines.ui.t0.drink` |

## S10-B 澄清修订六（A243 起，账本分页与好评晨报可见性）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A243 | 3.8.2（3）（4）、5.3 | 用户截图：账本弹窗第 1 页「阿福 2 杯 营收 43」与页码提示「翻页 1/2」重叠。根因：页 0 有 7 行汇总 + `scale=2` 净利（占 2 行）+ 每只狗行 + 备注，超出弹窗安全行数（有 Hint 时最多 8 行；行 8 的 y=177 起与 `r.Y+r.H-36=189` 的 Hint 重叠）。改为**账本 3 页**：页 0 = 汇总 7 行 + 净利；页 1 = 每只狗（最多 6 只）+ 备注（最多 2 条），空则显示 `ui.ledger.nodogs`；页 2 = 周报 7 行 + 榜首 1 行（`ui.week.top`，去掉原 board/rank 标题与多行排行）。`ledgerPages(g)` 决定页数（周结算次日才有第 3 页），`widgets.go` 的 `popup.page` 用它循环。 | `lines.ui.ledger.nodogs`、`ui.week.top` |
| A244 | 4.2、5.3、A215 | 翻页按钮原来把 `ui.popup.page`（「翻页 {n}/{m}」）当固定文本传给 `f.line`，导致按钮显示 `翻页 {n}/{m}`；新增 `ui.popup.pageKey`（「翻页」）给按钮用，页码仍由 `p.Hint` 显示。**好评 / 差评晨报插到 `Newspaper` 最前**（`resolveReviewNews` 用 `append([]NewsItem{item}, s.Newspaper...)`），因为「今日事项」栏与 `popNews` 弹窗都只显示前 3 条，原先追加在末尾会被挤出可见区——这是用户「没看到好评事件」的直接原因；另一个原因是只有逐单 `ActServe` 且档位为完美/好喝时才有 50% 概率，1★ 保底 55 分属普通档不触发（A236） | `lines.ui.popup.pageKey` |
| A245 | 6.3、7.5 S10-B | 新增 `app/s10d_test.go`（账本每页 ≤8 行且每狗行不挤汇总页、翻页按钮无 `{n}`、`ledgerPages` 2/3 页、好评插晨报最前且「今日事项」第一条是好评）；`go generate`、`go test ./...`（验收 25/25）、`checkrules`、`build all`、19 张截图 | — |

## S10-B 澄清修订七（A246 起，简历卡加高与当前饮品优先）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A246 | 3.8.2（1）、5.2、A240/A242 | 用户要求「扩大简历卡片」并「优先展示当前客人要的饮品技能」。`ui.regions.resumeCard` 由 `[220,30,96,110]` 加高到 `[220,30,96,130]`（4 行技能不再被截），`drawFlowResume` 改为按卡片高度动态算可显示行数（`(p.Y+p.H-16-y)/LineHeight` = 4 行），`TestRegionsMatchSpec52`、`TestConfigUI` 与 spec 5.2 布局图同步。**当前订单饮品优先**：新增 `currentDrink()`（营业阶段当前订单的饮品）；`resumeSkills(d, pref)` 把该饮品技能行排第一、其余按 `Drinks` 原顺序；选狗表格 `buildPickOrderTable` 的列头与数据也把该饮品放第一列（其余按 `AllDrinks`）。面试时没有当前订单 → 顺序不变。新增 `TestResumeSkillsPreferOrderDrink`、`TestPickOrderTableColumnPriority` | `ui.regions.resumeCard` |

## S8 正式美术更新（A247 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A247 | 5.5、5.6、7.5 S8 | 用户确认本轮由 AI 绘制正式像素图，覆盖 5.6 的 42 张游戏素材和 Windows 源图标；历史 A179 的 S8 管线交付记录仍保留，不限制本轮。保持 WWA1 兼容：0 用于透明，正式游戏 PNG 仅使用能编码的前 15 个色值；夜色 `#2b2440` 继续由渲染层用于暗角和打烊，不出现在素材里。原生画布、布局和命中区不改。 | `ui.palette`、`assets_src/`、`icon/wwgame.png` |
| A248 | 5.5、5.6、5.7 #4 | 用户确认给营业阶段新增 20 位不同动物顾客的精细像素半身近景。`patron_01`～`patron_20` 各为 2 帧横排，每帧 96×120；同一角色从门口移动到柜台，使用原走路时长与帧数。按种子、日期、当天订单索引稳定散列并均匀从池中选择，允许重复；不读取或消费 core 随机数，不新增存档字段，不绑定客群玩法。近景以柜台中央 x=160 为中心，顶部是场景 y=49（全屏 y=67），先画角色再画柜台前景；营业猫爪在场景 y=142（全屏 y=160），其他画面不变。流失者在半程用同一立绘镜像转身，头顶显示问号，结束后隐藏。缺近景图时按同一散列回退旧 `customer_1`～`customer_4`，仍缺则用程序占位图。静态营业截图固定示例；布局、命中区及实际订单不变。 | `ui.customerPortraitY`、`ui.openPawsY`、`ui.anim.walkMs`、`ui.anim.walkFrames`、`assets_src/patron_*.png` |
| A249 | 5.5、5.6、5.7、A247 | 用户提供一张柴犬像素参考图，要求按其形象重画游戏角色。`dog_<breedId>.png`、`dog_<breedId>_icon.png`、`npc_<id>.png` 与 Windows 源图标改为同一风格：四分之三侧身朝入口方向、细深色描边、抖动过渡的毛发、衬衫加围裙（店员）。调色板、每帧 64×80、4 帧含义、图集格式、坐标与玩法都不变；20 位顾客（A248）本轮不改。 | `ui.palette`、`assets_src/`、`icon/wwgame.png` |
| A250 | 5.2、5.6、5.7、5.8、A249、A217 | 用户确认角色立绘改为 AI 生成后转换的精细像素风，单帧由 64×80 放大到 **96×120**（A249 的 64×80 作废）：`dog_<breedId>.png`、`npc_<id>.png` 每帧 96×120、4 帧横排（整图 384×120），`ui.portraitW` / `ui.portraitH` = 96 / 120；`dog_<breedId>_icon.png` 仍 16×16，`patron_*` 仍 192×120（2 帧），`customer_1..4` 保留，`tools/packassets` 同步校验。**4 帧含义不变**（待机 2 + 说话 2），新素材的说话帧只是待机帧整体上下浮动 1 像素，不做口型；走路仍复用待机 2 帧。访客立绘左上角公式不变（`Counter.Y+Counter.H-PortraitH-28` = 全屏 y 42），底部仍被柜台前景盖住 12 像素、头顶在柜台区域内（距顶栏下沿 24 像素），因此不新增纵向偏移配置；x 仍取 `visitorCounterX`=128（立绘占 128..224，中心比柜台中央右移 16 像素），近景顾客的中心改为与 `PortraitW` 无关（仍为 x+32=160），否则随立绘加宽漂移。**老王名片**：商店老板老王以吉娃娃为基准，新增 `npc_laowang.png`（不作为访客出现）；`popShop` 弹窗在最后一行文字与按钮之间的空白带里放一张名片卡（`ui_panel` 九宫格边框 + 奶油底，126,125,228,76）：左侧头像 = `npc_laowang` 第 0 帧顶部 96×60 的 1:1 裁切（新增 `render.Frame.DrawSpritePart`，不缩放），右侧名字（`ui.shop.owner`，2 倍字号，放不下退 1 倍）与身份（`ui.shop.ownerRole`）。缺 `npc_laowang` 时头像回退 `PlaceholderNPC`，不 panic；名片不是命中区，文字行、按钮与命中区不变，空白带不足时不画。新增汉字「娃」需重新烘焙字体。 | `ui.portraitW`、`ui.portraitH`、`lines.ui.shop.owner`、`lines.ui.shop.ownerRole` |

## v2.6 体验扩展（A251 起，营业按钮 / 点单随机 / 日历 / 完美动画 / 证件照）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A251 | 3.6.1、5.3、5.4、6.4 M-5⑧ | 营业界面删除「一键自动」按钮与点击分支；未处理完时第一排为「指定员工 / 下一单」、第二排整行为「打烊」；`OrderDone`（订单游标走完）后隐藏前两个按钮，改为整行「查看账本」+「打烊」。新增 `popSales` 读取 `Today.Timeline`，按 7 条/页显示序号、制作狗、饮品、分数与金额（流失单显示流失原因）；未经「指定员工」的默认单核心路径不计算 `CoffeeScore`，记录页显示制作狗、金额与「未评分」，不改默认路径算法与 RNG。命中区新增 `OrderTopRects / OrderBottomRect / OrderLedgerRect`，不改 5.2 八个 regions | `lines.ui.order.sales`、`lines.ui.sales.*` |
| A252 | 3.4、3.6、3.8.1、3.8.2 | 用户反馈拿铁点单概率偏高，需要更随机。沿用 A196 的 `live*` 双路径：core 默认路径（验收 / Excel 对账 / `RunExpected` / `AdvanceDay` / B-3）仍用 `drinks.json` 的 `orderWeight` 逐位不变；正式玩家流程由 `app.Init` 把 `balance.orderWeightsLive` 覆盖为 `balance.liveOrderWeightsEnabled`，`sales.go` 按 `balance.liveOrderWeights` 取权重（缺项回退 `orderWeight`）。初值：espresso 22 / americano 24 / latte 16 / cappuccino 18 / mocha 10 / coldbrew 10，第 1 周拿铁占比从 43% 降到约 26% | `balance.orderWeightsLive`、`liveOrderWeightsEnabled`、`liveOrderWeights` |
| A253 | 3.2、3.5、5.3 | 新增营业日历：入口为「今日事项」标题栏右侧的「日历」按钮（`CalendarButtonRect`），打开 `popCalendar`。弹窗显示当前周 7 天（可上一周 / 下一周浏览 1～totalWeeks 周），今天薄荷描边、选中日金色、有事的日子右上角红点；点击日期（`cal.day:i`）显示该日详情，最多 6 行。事件由现有配置推导：发薪日（`balance.livePaydayWeekday` = 5，详情显示 `Derived.PayrollTotal` 与每只狗合同周薪两两一行）、周结算日（每周第 daysPerWeek 天）、节日（`balance.calendar` 对应新闻标题）、饮品解锁周（`drinks.json.unlockWeek` 第 1 天）。core 新增派生 `Derived.Payroll / PayrollTotal`（含危机工资系数），不改 GameState / 存档。`calWeek` / `calSelDay` 是 UI 状态不进存档 | `balance.paydayWeekday`、`daysPerWeek`、`calendar`、`drinks.unlockWeek`、`lines.ui.calendar.*` |
| A254 | 3.8.2、5.3、5.7 | 用户要求超过 90 分展示咖啡师制作完美饮品的小动画。新增 `balance.coffeePerfectAnimMin`（默认 90，严格大于触发）与 `ui.anim.perfectMs`（默认 1200，驱动 4 帧循环）；`ActServe` 命中时 `popReview` 改为展示 `PopupPerfect`：左侧为当单咖啡师的 `dog_<breed>.png` 说话帧（缺素材回退 `PlaceholderDog`），饮品图标上下浮动、四角星光闪烁，右侧显示名字 / 「完美咖啡！」/ `<饮品> 好喝程度 N 分` / 小费 / 金额；点击「知道了」关闭。动画只在 `advance` 改 `Phase` 整数，稳定帧仍 0 分配 | `balance.coffeePerfectAnimMin`、`ui.anim.perfectMs`、`lines.ui.perfect.*` |
| A255 | 5.5、5.6、5.7、A250 | 名片夹与面试简历小卡增加狗狗证件照：新增 8 张 `assets_src/dog_<breedId>_id.png`（单帧 32×40、1 帧、仅用前 15 个不透明调色板色），每只品种独立生成后转为调色板限定像素图，风格与现有角色一致但造型 / 表情 / 毛色各不相同；`tools/packassets` 增加 `dog_*_id` 32×40 规格。名片夹弹窗右上角显示 32×40 证件照并缩短前几行文本可用宽度；简历小卡在标题下方左侧显示证件照，品种 / 性格在右侧，技能行从 y+56 起仍可放 4 行（`resumeCard` 区域坐标不变）。缺素材时回退新增 `PlaceholderPhoto`（蓝底 + 品种色） | `assets_src/dog_*_id.png`、`lines.ui.*` |
| A256 | 5.8、5.9、测试 | `screens.fittedWidth` 先判断整串是否能放下，放得下就完整显示，放不下才保留省略号截断（修复 2 字短按钮被误截断的问题）；新增文案进入 `lines.json` 后需重跑 `go generate ./...` 烘焙字体与图集。测试覆盖 live 权重分支、发薪派生、销售记录与完成按钮、日历发薪 / 节日解锁详情、完美动画使用咖啡师立绘与帧切换、名片夹 / 简历证件照、`dog_*_id` 打包规格 | — |
| A257 | 2.4、2.10、D-4、铁律 5/9 | 用户要求 `build.sh` 增加 `--build-mac` 并默认 Windows。新增 `go run ./tools/build mac`：`GOOS=darwin GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o build/wwgame_mac ./cmd/wwgame`（不加入 `all` 门禁）。`cmd/wwgame` 的 build tag 扩为 `windows \|\| darwin`；macOS 上 Ebitengine 必须 cgo，Linux 上交叉编译需外部 osxcross 工具链（通过 `CC` / `CXX` 指定）。按 D-4 不构建 arm64，Apple Silicon 需 Rosetta 2 运行。`--build-mac` 输出 `build/wwgame_mac`，不带参数仍输出 `build/wwgame.exe` | — |
| A258 | 5.3、5.6、5.7、5.9、A255 | 真机截图反馈：面试简历小卡、开局招聘弹窗（`popT0`）与名片夹弹窗（`popCards`）里的狗狗照片看不清、像另一只狗。三处不再使用单独生成的 `dog_<breedId>_id.png`，改为从同一品种立绘 `dog_<breedId>.png` **第 0 帧裁出头部区域**（1:1 不缩放，`render.DrawSpritePart`），与柜台前的狗是同一张脸；员工列表的 16×16 头像 `dog_<breedId>_icon.png` 不变。裁切坐标放在 `config/ui.json`：`resumePhoto = [30, 0, 36, 36]`（简历小卡，标题下方左侧 36×36，为的是右侧还能给品种 / 性格留出 50 像素，保证 4 个汉字不被截断；5 个汉字的品种名仍会按像素宽截断加省略号）、`t0Photo = [24, 0, 48, 48]`（开局招聘弹窗，右侧 48×48，顶边与第 1 行文字对齐，与照片同高的文字行只使用照片左侧的宽度，底部提示行与按钮行、命中区不变）、`cardPhoto = [32, 0, 32, 40]`（名片夹弹窗，右上角 32×40，位置与行宽规则与原证件照相同）。缺素材或未配置裁切时回退 `PlaceholderPhoto`（蓝底 + 品种色），不 panic；`Popup.Photo` 新增 `Crop / SX / SY` 字段，`Photo=nil` 的既有弹窗画面不变；`dog_<breedId>_id.png` 与打包规格保留但不再被界面使用 | `ui.resumePhoto`、`ui.t0Photo`、`ui.cardPhoto` |

## v2.7 菜单咖啡 / 季节 / 用人事件（A257 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A257 | 1.4、1.5、3.4、3.6、A158/A196 | 用户确认 v2.7 规格变更：删除 1.5「第 7 款及以后的饮品」限制，允许新增 50+ 款咖啡；沿用双路径范式，core 默认路径（验收 / Excel 对账 / `RunExpected` / `AdvanceDay` / B-3）仍只用 `drinks.json` 的经典 6 款，算法、数值与 RNG 顺序逐位不变；新咖啡由 `app.Init` 覆盖 `balance.menuEnabled = liveMenuEnabled` 后只在正式流程生效。`config/drinks.json` 与 `tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动 | `balance.menuEnabled`、`liveMenuEnabled` |
| A258 | 1.4、3.4、4.3、5.6 | 用户确认可以使用真实商品名；`config/coffees.json` 共 56 款（经典 6 款 + 50 款瑞幸 / 星巴克风格的虚构化商品名），tier 1–5 价格严格递增、`orderWeight` 与 `skillWeight` 递减（越高级越贵、被点到与会做的狗都越稀有）。每条咖啡有 `base`（经典 6 款之一）复用星级 / 速度 / 价格加成规则；`Sale.CoffeeID` 记录菜单咖啡、`Sale.Drink` 仍是 base，默认路径 `CoffeeID` 恒空。50 款咖啡按 10 个品类复用 8×8 图标，避免 50 张近似图重复 | `config/coffees.json`、`balance.menuCap` |
| A259 | 3.2、4.1、4.2、5.3 | `GameState.Menu []string`（≤10）与 `Dog.CoffeeSkills` 为正式流程新字段，旧存档缺字段按零值读入（version 仍 3）；`ActMenuInit` 在新局 / 读档早晨按当前员工技能初始化默认菜单，`ActToggleMenu` 仅早晨可上架 / 下架，`CanDo` 只放行已解锁且至少一只狗会做的咖啡；`core.MenuCandidates` 供菜单弹窗分页（7 行/页）展示，早晨 `menuValidate` 清掉失效条目 | `balance.menuCap`、`err.menu_*`、`lines.ui.menu.*` |
| A260 | 3.4、3.6、5.3 | 8 周划为 4 季（每季 2 周），每季 `hotTags` 命中菜单咖啡时：`demandMul` 提高点单权重、菜单有热门咖啡时 `trafficMul` 提高期望客流；只用现有 `demandMul / trafficMul` 两类乘数，不改 3.6 的 `expectedTraffic` 默认公式，也不新增经济出口（1.3 两个出口）。电视新闻会播报本季爆品咖啡 | `config/seasons.json`、`season.tag.*` |
| A261 | 3.8、4.2、5.3 | 面试「录用」改为合同议价：开价范围 `[offerMinMul, offerMaxMul] × expectedWage`，按 `offerStep` 加减；接受概率用 `DetExp` 的 Logistic 平滑曲线 + 性格 bias + 声望偏移并夹到 `[offerMinChance, offerMaxChance]`（D-2 不用 math 超越函数，数值全进配置）；接受后走唯一入职实现 `joinDogAtWage`（默认路径 `joinDog` 仍取期望工资），拒绝直接离开并记 note。界面只显示「接受希望 高/中/低」档位，不显示精确概率 | `balance.offer*`、`lines.ui.offer.*`、`note.offer_*` |
| A262 | 3.8、5.2、5.3、4.1 | 用户确认报警按钮放在「请回」之后作为第 4 个按钮；`ui.dialogMaxOptions` 由 3 改 4，5.2 八个 regions 与命中区规则不变。`ActReport` 用 `Scripted.JailbreakDogID` 判真伪：真报警得 `reportBounty` 并结束越狱链，误报扣 `reportFalseFine`，两者都答复掉面试者并记 note | `balance.reportBounty`、`reportFalseFine`、`opt.report`、`note.report_*` |
| A263 | 3.12、3.8.2、4.1 | 用户确认越狱狗认出后「已成交订单保留，当场带走」：按 `seed/day/orderIndex/dogID` 哈希（不消耗 rng）以 `jailbreakSpotChance` 判定；其余订单改 `LostLeft` 并回退 `Today.Revenue / Today.Cost / Gold`（不回退狗的周统计 / 杯数，避免改默认路径结构）；声望下降 + `Effect{trafficMul}` 后续客流惩罚；`removeDog` 当场带走、生成晚间警犬通报访客、`jailbreakChainEnd` 避免与旧警犬链重复 | `balance.jailbreakSpot*`、`note.jailbreak_spot`、`visit.jailbreak_spot_police`、`evt.jailbreak_spot.title` |
| A264 | 4.1、5.2、5.3、5.6、5.8 | 新增 `GameState.TVNews []NewsItem`，由 `buildTVNews` 在早晨 / 开店 / 菜单调整时确定性生成（爆品咖啡 / 越狱 / 当天晨报，不进事件权重池、不消耗 rng）；`ui.tv` 命中区（96,22,64,32）点击打开 `popTV` 看全文，`ui.menuButton` 顶栏（290,2,36,14）打开 `popMenu`。电视素材 `tv_news.png` 64×32、10 张 `drink_cat_*.png` 8×8 均只用前 15 色，`tools/packassets` 增加 `tv_news` exact 规格；新汉字重跑 `go generate`（B-5） | `ui.tv`、`ui.menuButton`、`lines.ui.tv.*`、`evt.coffee_hot.title` |

## v2.7 认出事件修正（A265）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A265 | 3.12、A263 | 用户确认取消 A263 的「回退当天账本营收 / 成本 / 金币与 Timeline 金额」：越狱狗被认出后，其余订单仍标记 `LostLeft`（客人离开），但 `Sale.Price`、`Today.Revenue / Cost / Gold` 全部保持默认结算结果，不回退；改为直接罚 `balance.jailbreakSpotFine = 150`（扣 `Gold`、记 `Today.EventGold`），账本备注文案改为「罪犯员工被认出，交了一笔罚款。」（复用 `note.jailbreak_spot`，不新增键）。狗的周统计 / 杯数、声望下降、`Effect{trafficMul}` 后续客流惩罚、当场带走越狱狗、晚间警犬通报与结束越狱链均保持 A263 口径 | `balance.jailbreakSpotFine`、`lines.note.jailbreak_spot` |

## v2.8 忠诚 / 涨薪 / 成长（A266 起）

| 编号 | 章节 | 假设 | 配置键 |
|---|---|---|---|
| A266 | 3.3、3.7、3.8、A158/A196 | 用户确认忠诚初始改为 80；沿用双路径：`balance.loyaltyEnabled=false` / `careerEnabled=false` 时 core 默认路径（验收 / 对账 / `RunExpected` / `AdvanceDay` / B-3）不消耗新 rng、不生成新状态字段；`app.Init` 用 `liveLoyaltyEnabled` / `liveCareerEnabled` 覆盖。默认路径仍是 `maxStar=3` / `starCups=[60,120]`；5 星成长只在正式流程用独立配置数组 | `balance.startLoyalty`、`loyaltyEnabled`、`liveLoyaltyEnabled`、`careerEnabled`、`liveCareerEnabled` |
| A267 | 3.7、3.8、3.8.2、5.3 | 用户确认「拒绝加薪，忠诚 >70 不会走，但有概率扣 -15 忠诚」：高忠诚时按 `raiseRefuseDropChance=0.5` 扣 15；低忠诚时按 `raiseRefuseLeaveChance=0.3` 离职，否则扣 15。连续 `fatigueLoyaltyStreak=2` 天高疲劳上班后每天忠诚 -5，仍可工作（只 `serveTime × fatigueSlowMul`）；忠诚 <40 咖啡分数 -10、<10 -20（不叠加，保底之后扣减）；每周一忠诚 <30 按 `loyaltyQuitChance=0.25` 可能主动离职，至少保留 1 只狗 | `balance.loyaltyStayAbove`、`raiseRefuse*`、`loyaltyScore*`、`loyaltyQuit*`、`fatigueLoyalty*` |
| A268 | 3.8、5.3、5.8 | 用户确认挖角 / 销冠跳槽按钮文案改为「拒绝」（挽留）/「接受」（放走），不用「接受他的跳槽」长文案；「接受」放走时按 `poachPenaltyWeeks=2` 收 `2 × contractWage` 违约金（`Gold` / `Today.EventGold` / note）。鼠标悬停「接受」显示 `ui.poach.penalty`「获得 {n} 违约金」：`screens.Hit.Tooltip` 由 `Derived.PoachPenalty` 预格式化，`Pointer` 的 move/down 更新 `View.Tooltip`，抬起清除；触屏按下也能看到 | `balance.poachPenaltyWeeks`、`lines.opt.poach_*`、`opt.top_*`、`ui.poach.penalty`、`note.poach_penalty` |
| A269 | 3.8、4.2、5.3 | 涨薪 4 档 `5/10/20/30%`，忠诚增量 `5/10/30/50`；工资基数按 `contractWage × (1+p/100)`（不再直接设为期望工资）。`ui.dialogMaxOptions=4` 放不下 4 档 + 拒绝，故点「同意」进 `popRaise`：2×2 的 4 个比例按钮（`RaiseOptionRects`） + 「拒绝 / 返回」，发 `ActRaiseChoice`；拒绝发 `ActAnswer` 的原默认选项 | `balance.raisePercentOptions`、`raiseLoyaltyByPercent`、`lines.ui.raise.*` |
| A270 | 4.1、3.4、5.3 | 用户确认成长按**每款咖啡各自 ID** 记录，且每只狗最多会做 5 种咖啡、基本无法掌握新技能：`Dog.Career []CareerCup` 每款记录 `CareerCups`（永久生涯累计）/ `LevelCups`（本级累计）/ `Star`（1–5），`careerStarCups=[10,20,40,60]`，升星时 `LevelCups -= 阈值`、超出带入下一级，`CareerCups` 不清零；`pickCoffeeSkills` 按 `careerSkillCap - len(Drinks)` 限制新技能数，不提供学新技能系统。打烊时按最终 Timeline 统一结算（`settleCareer`，不消耗 rng，避免 `ActServe` 覆盖重复计数）；正式流程咖啡评分用 5 项 `careerScoreByStar / careerRuinChanceByStar / careerFloorByStar`，`starColor` 补 4★ 薄荷 / 5★ 牛奶白；员工详情第 3 页显示生涯记录 | `balance.career*`、`lines.ui.dog.career*` |
