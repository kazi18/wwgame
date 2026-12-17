# 《喵老板的汪汪咖啡馆》开发规格书 · v2.2（AI 实现用）

> **项目名**：`wwgame`　**游戏名**：喵老板的汪汪咖啡馆
> **目标平台**：微信小游戏（主）+ Windows 桌面 demo（测试用）
> **技术路线**：规则、界面逻辑、渲染、构建工具全部用 **Go** 实现；平台层只做"显示帧缓冲 + 转发输入 + 读写存档"
> **状态**：`hypothesis`。经济公式已用 8 周数值模拟表跑通（附录 A.4），其余数值待原型验证
> **本文档的读者是 AI 编码助手**。人类读者先看第 1 节和附录 A

---

## 0. 文档使用说明（AI 必读）

### 0.1 事实来源与优先级

1. **本文档是唯一的需求来源。** 代码、测试、配置与本文档冲突时，以本文档为准。
2. 章节优先级：**第 3 节（规则）＝第 4 节（数据）＞ 第 2 节（架构）＝第 5 节（界面）＞ 第 6、7 节 ＞ 第 1 节 ＞ 附录 A**。附录 A 只解释"为什么"，**不得据此实现任何规则**。
3. 每条规则只在一个地方定义。其他地方引用时写"见 3.x"，不重复数值。看到两处数值不一致，停下来报告，不要自己挑一个。

### 0.2 规范用语

| 写法 | 含义 |
|---|---|
| **必须 / 禁止** | 硬性要求，违反即视为任务失败 |
| **应当** | 默认这样做；不这样做必须在 `docs/ASSUMPTIONS.md` 写明理由 |
| `【默认】` | 为实现补的初值。**一律放进配置文件**，可调，代码里不得写死 |
| `cfg:balance.xxx` | 对应的配置键（文件 `config/balance.json` 的 `xxx` 字段） |
| `#NN` | 第 6.1 节的验收用例编号 |
| `B-N` / `M-N` | 第 6.3 节的构建门禁 / 人工验收编号 |

### 0.3 各开发阶段需要读的章节

| 阶段（7.4） | 必读 | 不用读 |
|---|---|---|
| S0 骨架与测试 | 0、2.1、2.3–2.5、3.1、4、6.1、6.2 | 5、附录 |
| S1 双平台空壳 | 0、2 全部、5.1、5.8 | 3、附录 |
| S2 公式 | 0、2.5、2.7、3.1–3.5、3.11、3.13（开局） | 5、附录 |
| S3 状态机与结算 | 0、2.5、2.7、3 全部（3.12、3.14 除外）、4.1、4.2、4.5 | 5、附录 |
| S4 对账 | 0、3.14、6.2、6.3（B-3） | 5、附录 |
| S5 事件 | 0、3.10–3.12、4.4 | 5、附录 |
| S6–S8 界面 | 0、2.2、2.6、2.10、4.5、5 全部、3.2（只看阶段） | 3 的其余部分、附录 |
| **S7b 主玩法** | **0、1.2–1.5、2.5、2.7、3.2、3.6、4.1、4.2、4.3、4.5、5.3、5.4、5.9、6.3（B-1/B-3/B-7/B-8）、6.4（M-5）、7.4** | 3 的其余部分、附录 |
| **S8-b 用人体验** | **0、1.2、1.4、2.5、3.2、3.3、3.6（含 3.6.1）、3.8、3.14、4.1、4.2、4.3、5.3、5.9、6.1、6.3、6.4（M-5）、7.4** | 附录 |
| S9 微信适配 | 0、2.6、2.9、5.9、6.3、6.4（M-2、M-4） | 3、附录 |
| S10 内容 | 0、3.10–3.13、6.5 | 5、附录 |
| **S10-B 口碑** | **0、1.3、2.5、3.6（含 3.6.1）、3.8（含 3.8.1 / 3.8.2）、3.11 / 3.12、4.1 / 4.2 / 4.5、5.2 / 5.3 / 5.4、6.3、6.4（M-5）、7.4** | 附录 |

### 0.4 版本记录（只列对实现有影响的变化）

| 版本 | 变化 |
|---|---|
| v2.8 | **忠诚、涨薪与成长（用户口径）**：①忠诚初始 80；拒绝加薪时忠诚 >70 一定不走但有概率 -15，低忠诚有概率离职；②「接受」跳槽收 `2 × contractWage` 违约金（按钮文案「接受 / 拒绝」，悬停提示「获得 {n} 违约金」），连续高疲劳只扣忠诚不禁工作，低忠诚咖啡分数 -10 / -20，每周一忠诚 <30 有概率主动离职；③涨薪可选 5/10/20/30%，忠诚 +5/+10/+30/+50；④每款咖啡按各自 ID 记录生涯杯数，1→2→3→4→5 星需 10/20/40/60 本级杯数，升星后本级累计减阈值、生涯累计不清零，每只狗最多会做 5 种咖啡且不学新技能。**默认路径仍 3 星、验收 25/25 与 B-3 逐位不变** | 
| v2.7 | **菜单咖啡、季节与用人事件扩展**：①56 款咖啡（`config/coffees.json`，含经典 6 款 + 50 款商品名），tier 越高越贵、点单权重与技能权重越低；②`GameState.Menu` 同时最多 10 款，开店前可调整且只能上员工会做的咖啡；③四季（每季 2 周）按 `hotTags` 提高对应咖啡点单权重，菜单有热门咖啡时给客流加成；④店内大电视显示新闻，点击可看全文（越狱 / 爆品咖啡）；⑤面试可开合同周薪，Logistic 接受概率 + 性格 / 声望修正，拒绝即离开；⑥面试对话框第 4 个按钮「报警」，真报警发悬赏、误报罚款；⑦越狱狗制作咖啡有小概率被认出：已成交订单保留、其余客人离开（不回退账本）、罚款 150、当场带走越狱狗、警犬通报、声望下降与后续客流惩罚。**沿用双路径范式**：core 默认路径（验收 / Excel 对账 / `RunExpected` / `AdvanceDay` / B-3）仍为经典 6 款且逐位不变，新规则只由 `menuEnabled` 正式流程支路或新 Action 生效；`tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动。详见 3.4、3.8、3.12、4.1、4.2、4.3、5.2、5.3、5.6 与 ASSUMPTIONS A257–A264 |
| v2.6 | **营业体验扩展**：①营业界面删除「一键自动」，全部客人处理完后隐藏「指定员工 / 下一单」，改为「查看账本」显示今日销售记录（制作狗 / 饮品 / 分数 / 金额，未指派默认单标「未评分」）；②正式流程点单权重改用 `balance.liveOrderWeights`（拿铁从 30 降到 16，默认路径仍用 `drinks.json.orderWeight`，验收与对账逐位不变）；③新增「今日事项」标题栏右侧「日历」按钮与周视图弹窗，点击日期查看发薪日（总工资 + 每只狗合同周薪）、周结算、节日与饮品解锁详情（新增派生 `Derived.Payroll / PayrollTotal`）；④咖啡分数严格大于 `coffeePerfectAnimMin`（默认 90）时，客人反馈弹窗展示咖啡师立绘小动画（`ui.anim.perfectMs`）；⑤名片夹与面试简历小卡显示新增的 `dog_<breedId>_id.png` 32×40 证件照（8 张，独立造型）。详见 3.4、3.6.1、3.8.2、5.2、5.3、5.6、5.7 与 ASSUMPTIONS A251–A256 |
| v2.5 | **逐位面试、指派可视化与口碑经济（S10-B，待实施）**：①T-0 改为「一位一位来面试」并展示属性词条再选择；②营业 4 个订单按钮重排使文案完整可读；③选狗弹窗显示属性与今日剩余制作次数，次数用尽不可选；④员工详情去掉人效比、补今日剩余次数与擅长饮品；⑤指派后弹出客人反馈（很好喝 / 一般 / 难喝）并结算**小费**，一杯收入 = 咖啡基础价 + 小费（小费归老板）；⑥很好喝按概率触发次日好评事件，难喝且遇到挑剔客会投诉并在次日早晨收到差评，引入**声望**影响次日客流；⑦狗狗「老王」的特殊商店（宣传 / 扩编上限等），一次性消费、次日大量客人、第三日恢复。规格集中在 3.8.2；**沿用 v2.3 / S8-b 双路径范式**：core 默认路径（验收 / Excel 对账 / `RunExpected` / `AdvanceDay` / B-3）算法、数值与 RNG 顺序逐位不变，新规则只在正式玩家流程 / 新 Action 支路生效，`tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动。阶段表新增 S10-B（在 S10 之后） |
| v2.4 | **用人体验与开局招聘（S8-b，待实施）**：①选择框文字完整显示；②修掉开局"忙不过来"（由③的支路解决）；③每狗每日杯数上限按星级（至少 3 杯、满级 10 杯）并成为技能特性；④每只狗配属性面板；⑤新局第一天 T-0 事件随机 3 只狗应聘、可看基础属性与周薪并选聘；⑥周薪改为每周五（每周第 5 天）结算。**沿用 v2.3/S7b 的双路径范式**：新增配置键与 ActionType 的默认值保持 `CreateGame / runBusiness / AdvanceDay / RunExpected` 的算法、数值与 RNG 顺序逐位不变，`tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动；新行为只在正式玩家流程生效。阶段表新增 S8-b（在 S8 与 S9 之间） |
| v2.3 | **主玩法改为逐单指派（S7b）**：营业不再自动播放 20 秒 / ×1 ×2 ×4 / 跳过，改为今天来的 N 位客人逐个上柜台，玩家指定当班的狗制作，客人按出品星级给出反馈并影响当单售价。新增 `config/guests.json`、`ActServe`、`Sale` 反馈字段；**默认 / 自动指派路径（验收 / 对账 / 批量模拟）保持 3.6 原算法与 RNG 序列逐位不变**，`tests/acceptance`、`tests/fixtures`、`xlsx/` 零改动。1.3 设计原则补"两个出口"的唯一例外；1.5 把小费 / 指名排队改为简化版首版功能。阶段表新增 S7b（在 S7 与 S8 之间），S8 顺延并基于新营业画面做素材 / 动画 |
| v2.2 | **人事规则重写**（3.8）：编制全程固定 5、名片夹固定 5，开局 1 只狗；面试改为"从第 2 天起每天早晨按概率判定，每天最多 1 位"，编制满了也照常面试；名片 = 该狗的完整档案（同一个 `DogID`，邀请入职后属性、性格完全一致）；新增 `discardCard`（随时丢弃名片）；所有入职途径统一走 `joinDog`。**扩店删除**（冷萃改为第 6 周解锁），`ShopLevel`、`expandShop`、condition 键 `shopLevel` 一并删除。`inviteCard` 改用 `CardDogID` 定位。周结算第 8 步改为空步。验收 #18 重写，新增 #21–#25。迁移见 7.8 第二段提示词 |
| v2.1 | **逻辑语言从 C++17 改为 Go 1.24**：微信端用 wasip1 reactor（`go:wasmexport`），Windows 端用 Ebitengine；构建改为 `go run ./tools/build`，不再需要 CMake、Visual Studio、emsdk、Node.js；确定性规则新增 Go 特有的 map 遍历与 FMA 约束（2.7）；新增门禁 B-8（每帧堆分配） |
| v2.0 | **技术栈从 TypeScript + React 改为 C++17 全栈 + 微信小游戏 / Windows 双平台**（第 2 节）。文档按"给 AI 实现"重排：规则合并为单一来源（第 3 节），设计背景移入附录 A。音效延后。验收用例新增 #19–#20，新增构建门禁 B-1–B-7。开发阶段重排为 S0–S10 |
| v1.1 | 像素风柜台第一视角；一天流程改为"账本 → 晨报 → 访客 → 排班 → 开店 → 打烊"；面试分散到各天早晨 + 识人线索 |
| v1.0 | 配置来源：`xlsx/` → `resource/*.xml` → JSON |
| v0.9 | 开局 1 只随机狗；名字池外置；可输入种子；资讯可抽到"无事件" |

---

## 1. 产品概要

### 1.1 一句话与定位

| 项 | 内容 |
|---|---|
| 一句话 | 你是一只猫，开了一家必须靠狗狗打工的咖啡馆——每一只狗都可能在下一秒给你惹出大事 |
| 品类 | 治愈系模拟经营 × 员工管理；像素风，柜台第一视角，横屏 |
| 核心承诺 | **每一次招人都是一次下注** |
| 参考 | 《深空当铺：可能是偷得》的柜台第一视角、访客逐个上门、早晨看报与结算表、对照手册识别 |
| 一局长度 | 8 周（56 个游戏日），约 30–60 分钟 |

### 1.2 一天的流程（玩家视角）

```
早晨 ① 昨日账本（弹窗：昨天的收入、支出、净利）
     ② 汪汪晨报（弹窗：今天的新闻）
     ③ 柜台访客（面试者 / 事件 NPC / 员工请求，逐个走到柜台，逐个答复）
     ④ 排班（右上角员工列表，点名字切换上班 / 休息）
     ⑤ [开始营业] ──▶ 营业（v2.3 主玩法，见 3.6）：今天来的 N 位客人逐个上柜台，
        每位点一款饮品 → 玩家点一只当班且会做该饮品的狗来制作 → 立刻显示客人反馈
        （挑剔客嫌难喝少给钱 / 富有的傻白甜照给）→ 逐单处理完全部客人
        （此时隐藏「指定员工 / 下一单」并提供「查看账本」看今日销售记录）
        ──▶ 打烊（可能有晚间访客）
     ⑥ [进入下一天] ──▶ 回到 ①
每周第 7 天打烊后自动周结算；第 8 天早晨的账本多一页周报。
新局第 1 天还有 T-0 开局招聘；正式流程在每周第 5 天发周薪（见 3.8.1）
```

### 1.3 设计原则（实现时遇到文档没写的取舍，按这三条判断）

1. **两个出口**：所有系统只通过「吸引力」（带来客人）和「工资」（花掉金币）互相影响。新机制不得绕开这两个出口直接改营收。**例外**：v2.3 的逐单指派客人反馈只作用于当单售价（3.6），不改客流、工资与其它系统；v2.5 的小费、声望与老王商店也只在正式玩家流程支路生效（3.8.2），用现有 `trafficMul` 效果间接影响客流，默认 / 自动指派路径完全不应用。
2. **决策都在柜台**：需要玩家拍板的事都以「访客走到柜台前」出现；早晨访客处理完才能开始营业，营业阶段逐单决策（v2.3 起不再自动播放，也没有倍速 / 跳过）。
3. **首版做减法**：能用一个参数解释的，不再加一个系统。

### 1.4 首版范围

| 模块 | 内容 |
|---|---|
| 员工 | 8 品种、5 性格、心情、忠诚、按饮品的熟练度 |
| 经营 | 经典 6 款固定售价饮品（默认路径）+ 50 款正式流程菜单咖啡（v2.7，3.4）；按狗分配客人、单独记业绩；**营业逐单指派与客人反馈（3.6）** |
| 人事 | 编制固定 5（开局 1 只）、每日概率面试、名片夹 5 张与意向度、裁员赔偿、挖角、销冠跳槽、狗狗工会 |
| 晨报与事件 | 3 类标签、紧张度、11 条品种新闻、20 条事件、2 条事件链 |
| 界面 | 昨日账本、汪汪晨报、柜台访客、员工列表、识狗手册、结算页 |
| 平台 | 微信小游戏（横屏）、Windows 桌面 demo |

### 1.5 首版不做（禁止实现）

| 功能 | 说明 |
|---|---|
| 玩家自由定价、价格弹性 | 延后 |
| 培训、宿舍、店铺星级 | 删除 / 延后 |
| 第 9 个及以后的品种、第 6 种及以后的性格 | 延后 |
| 传闻标签、电台难度选择 | 延后。小费 / 指名排队自 v2.3 起改为简化版首版功能：小费 = 客人反馈系数 `payMul`，指名排队 = 逐单指派 `serve`（3.6、S7b）；不做玩家自由定价、不做排队时长与顾客落座 |
| 事件链「对面的猫咖」「灰帽投资人」 | 延后 |
| **贷款** | 延后。经营危机只有"缩短营业"（3.13） |
| **扩店** | 删除（v2.2）。编制与名片夹全程固定 5，不存在店铺等级；冷萃按周数解锁（3.4） |
| 店内全景视角、顾客落座、讨价还价 | 延后。首版只做柜台第一视角 |
| **音效与音乐** | 延后（v2.0 新增）。代码里不出现音频接口 |
| 多人、社交、排行榜、分享、广告、内购、登录 | 延后。首版不调用任何微信开放能力（存档用本地存储） |
| 运行时调用大模型 | 禁止。所有文本来自配置模板 |

---

## 2. 技术架构

### 2.1 技术选型（已决定，不要更换）

| 决策 | 选择 | 理由 |
|---|---|---|
| 逻辑语言 | **Go ≥ 1.24**（单一 Go module `wwgame`） | 用户要求；规则内核、界面逻辑、渲染、构建工具全部用 Go，两个平台共用同一份代码；交叉编译只需改环境变量 |
| 画面方式 | **Go 软件渲染到 480×270 帧缓冲**，平台层只负责把它整数倍放大显示 | ① 两个平台像素完全一致，天然不会发糊；② 平台层极薄，微信端只剩约 200 行 JS；③ 像素风 480×270 的软件渲染开销可以忽略 |
| 微信小游戏 | **`GOOS=wasip1 GOARCH=wasm` + `-buildmode=c-shared`（WASI reactor）**，用 `//go:wasmexport` 导出 2.6 的接口；手写 `minigame/game.js` 用 `WXWebAssembly` 加载、WebGL 1 显示 | 不用 `GOOS=js`：它依赖 `wasm_exec.js` 和浏览器对象，小游戏没有 DOM。wasip1 只需要 JS 提供十几个 WASI 桩函数 |
| Windows demo | **Ebitengine v2**，只用来开窗口、显示一张纹理、读鼠标 | Windows 上是纯 Go 实现、不需要 cgo，交叉编译直接出单个 exe；它只做显示，不参与绘制逻辑 |
| 构建 | Go 工具链 + `go generate` + `go run ./tools/build` | 不需要 CMake、Make、Visual Studio；Windows / macOS / Linux 上都能出 Windows exe 和 wasm |
| 测试 | Go 标准库 `testing` | `go test ./...` |
| JSON | 标准库 `encoding/json` | 配置与存档 |
| 跨平台一致性测试 | `github.com/tetratelabs/wazero`（纯 Go 的 wasm 运行时，只在 `tools/` 中使用） | 在同一个 Go 进程里同时跑原生内核和 wasm，比较结果（B-3），不需要 Node.js |
| 表格导出 | 沿用 `tools/xlsx2xml.py`（Python 3 + openpyxl） | 用户已有，策划熟悉；**唯一保留的 Python 工具** |
| 字体 | 像素中文字体 12px（推荐「缝合像素字体 Fusion Pixel 12px」或「方舟像素字体 12px」，SIL OFL）。**构建时用 `golang.org/x/image/font/opentype` 烘焙成 1 位位图**，运行时不解析字体文件 | 许可证以字体官方仓库为准 |

**依赖白名单**（`go.mod` 里只允许这些第三方模块，版本固定）

| 模块 | 只允许在哪里用 |
|---|---|
| `github.com/hajimehoshi/ebiten/v2` | `cmd/wwgame` |
| `golang.org/x/image` | `tools/bakefont` |
| `github.com/tetratelabs/wazero` | `tools/checkwasm` |
| `github.com/andybalholm/brotli` | `tools/build`（生成 `.wasm.br`） |

`internal/` 下的所有包**只允许依赖 Go 标准库**。

**不选的方案（不要回退到这些方案）**：
- `GOOS=js`：依赖 `wasm_exec.js`、`TextEncoder` 和全局浏览器对象，小游戏里要大量打桩。
- Ebitengine 直接编到微信：它的 Web 后端依赖 DOM 和 `GOOS=js`。
- TinyGo：包体小，但 `encoding/json` 等反射相关能力不完整，AI 写代码容易踩坑。

> 📌 微信相关的 API 名称与限制（2.9）来自 2026 年 10 月的官方文档；Go 的 `go:wasmexport` 与 reactor 模式自 Go 1.24 起提供（go.dev 官方博客）。实现前应当在官方文档核实一次。

### 2.2 分层与依赖规则

```
┌───────────────────────── 平台层（每个平台各一份，越薄越好）────────────────────────────┐
│ cmd/wwgame：Ebitengine 窗口、鼠标、存档文件     minigame/game.js：WebGL、触摸、wx 存储   │
│                                               cmd/wwgame-wasm：go:wasmexport 导出      │
└───────────────▲──────────────────────────────────────────▲─────────────────────────────┘
                │ 只经过 internal/app 的 Host 接口（2.6）     │
┌───────────────┴──────────────────────────────────────────┴─────────────────────────────┐
│ internal/app：屏幕流程、即时模式控件、动画、文本拼接；持有 GameState + UiState            │
├─────────────────────────────────────────────────────────────────────────────────────────┤
│ internal/render：480×270 RGBA 帧缓冲、调色板、精灵绘制、位图字体、占位图                  │
├─────────────────────────────────────────────────────────────────────────────────────────┤
│ internal/core：规则内核（纯函数、确定性）。只依赖标准库子集（2.7）                         │
└─────────────────────────────────────────────────────────────────────────────────────────┘
```

| 包 | 可以依赖 | 禁止 |
|---|---|---|
| `internal/core` | 标准库子集（2.7） | 依赖 render / app / cmd；任何 IO、时间、goroutine、包级可变变量 |
| `internal/render` | `internal/core`（只读类型）、`internal/res`（生成的资源） | 依赖 app / cmd；IO |
| `internal/app` | core、render、`config`、`internal/res` | 依赖 cmd 和 Ebitengine；IO；规则计算（数值一律取自 `core.Derive` / `core.CanDo`） |
| `cmd/*` | `internal/app` 的 Host 接口（`cmd/sim` 例外，可直接用 core） | 游戏逻辑；绘制任何像素 |

### 2.3 仓库目录

```
wwgame/
├─ go.mod  go.sum              module wwgame；go 1.24
├─ AGENTS.md                    AI 规则文件（7.3）
├─ docs/
│  ├─ spec.md                   本文档
│  ├─ ASSUMPTIONS.md            AI 记录的假设（编号、章节、假设、配置键）
│  └─ ref/                      《深空当铺》参考截图（只看质感，不看布局）
├─ xlsx/                        策划维护的 Excel（唯一允许手改的表格源）
├─ resource/                    xlsx 导出的 xml（生成，进版本库）
├─ config/                      运行时配置 JSON（4.3）+ embed.go（//go:embed *.json）
├─ assets_src/                  像素素材 PNG（5.6）
├─ icon/                        Windows 图标源图 wwgame.png（不受 5.5 调色板限制；tools/winicon 生成窗口图标与 exe 图标资源）
├─ fonts/                       像素字体源文件
├─ internal/
│  ├─ core/                     规则内核（3、4）
│  │  ├─ serve.go               逐单指派与客人反馈（v2.3、3.6）
│  │  └─ scripted_*.go          特殊事件处理函数（最多 4 个；与 core 同包，避免循环依赖）
│  ├─ render/                   帧缓冲、精灵、字体、占位图
│  ├─ res/                      go generate 产物：atlas.bin、font.bin + embed.go（进版本库）
│  └─ app/                      屏幕流程、控件、动画、Host 接口
├─ cmd/
│  ├─ wwgame/                   Windows：Ebitengine 外壳
│  ├─ wwgame-wasm/              微信：go:wasmexport 导出 2.6 的接口
│  └─ sim/                      ww_sim：期望值对账、随机模拟、批量统计、哈希、截图
├─ minigame/                    微信小游戏工程：game.js、game.json、project.config.json、wasi_imports.txt
├─ tools/
│  ├─ xlsx2xml.py               xlsx → resource/*.xml（沿用）
│  ├─ names/                    resource/name.xml → config/names.json
│  ├─ bakefont/                 字体烘焙（B-5）
│  ├─ packassets/               素材打包与调色板检查（B-6）
│  ├─ checkrules/               静态规则检查（B-7，用 go/ast + go/types）
│  ├─ checkwasm/                wasm 导入检查、跨平台哈希、包体大小（B-2、B-3、B-4）
│  └─ build/                    一键构建：generate → test → 构建两个平台 → 全部门禁
├─ tests/
│  ├─ acceptance/               6.1 的验收用例（S0 后锁定）
│  └─ fixtures/excel_8w.json    6.2 的对账夹具
└─ build/                       构建产物（不进版本库）
```

单元测试和被测代码放在同一个包里（`internal/core/*_test.go`）。

### 2.4 构建与命令

| 目标 | 命令（`tools/build` 会设置好环境变量） | 产物 |
|---|---|---|
| 生成资源 | `go generate ./...` | `internal/res/*.bin`、`config/names.json` |
| 测试 | `go test ./...` | |
| Windows | `GOOS=windows GOARCH=amd64 GOAMD64=v1 go build -trimpath -ldflags "-H windowsgui" -o build/wwgame.exe ./cmd/wwgame` | 单个 exe，配置、素材、字体全部内嵌，拷到任何 Windows 机器都能跑 |
| 微信 | `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -trimpath -ldflags "-s -w" -o build/wwgame.wasm ./cmd/wwgame-wasm`，再压成 `minigame/wwgame.wasm.br` | 只把 `.wasm.br` 放进 `minigame/` |
| 命令行工具 | `go build -o build/ww_sim(.exe) ./cmd/sim` | `expected` / `random` / `batch` / `hash` / `screenshot` 五个子命令 |

```
go run ./tools/build all        # generate → vet → test → checkrules → 两个平台构建 → checkwasm（B-1～B-7 全部）
go run ./tools/build win        # 只出 Windows exe
go run ./tools/build wasm       # 只出微信包并跑 B-2～B-4
python tools/xlsx2xml.py        # 改了 xlsx 之后；再 go generate ./... 刷新 names.json
go run ./cmd/sim expected --fixture tests/fixtures/excel_8w.json
go run ./cmd/sim screenshot ledger build/shots/ledger.png   # 无窗口截图（S6 用，任何系统都能跑）
```

### 2.5 内核 API（`internal/core`）

```go
package core

type Reason struct { Key string; Vars map[string]string }   // Key 为空 = 允许
func (r Reason) OK() bool { return r.Key == "" }

func LoadConfig(files map[string][]byte) (Config, error)     // 文件名 → JSON 内容
func ValidateConfig(c *Config) []string                      // 返回错误列表，空 = 合法
func CreateGame(seed uint32, c *Config) GameState
func CanDo(s *GameState, a Action, c *Config) Reason
func Apply(s *GameState, a Action, c *Config) (GameState, Reason)   // 不修改 *s，返回深拷贝后的新状态
func AdvanceDay(s *GameState, c *Config) GameState           // 脚本用：访客全选 default、全员上班，openShop → finishDay → nextDay
func Derive(s *GameState, c *Config) Derived                 // 界面需要的所有派生数值（3.5）
func RunExpected(c *Config, f Fixture) ExpectedReport        // 3.14
func ToJSON(s *GameState) []byte                             // 只含 ASCII（非 ASCII 转义为 \uXXXX）
func FromJSON(b []byte) (GameState, error)
func StateHash(s *GameState) uint64                          // FNV-1a 64（hash/fnv）of ToJSON
func (s *GameState) Clone() GameState                        // 深拷贝：切片、map 都复制
```

- `Reason.Key` 是文本模板键（`config/lines.json`），例如 `err.visitors_pending`，变量 `{n}`。界面用它显示"还有 2 位访客"。
- `Apply` 遇到不允许的操作：返回 `s.Clone()` 和非空 `Reason`。**core 里禁止 `panic`**；任何玩家操作序列都不得导致 panic（#19）。

### 2.6 平台边界接口

**Go 侧（`internal/app/host.go`，两个平台的外壳都只调用这些）**

```go
func Init(save []byte) error                                 // save 可为 nil
func SetViewport(physW, physH, safeX, safeY, safeW, safeH int32)
func Frame(dtMs int32)                                       // 推进动画并重绘；dt 截断到 [0, 100]
func Framebuffer() []byte                                    // 480*270*4 字节 RGBA，地址在整个生命周期内不变
func BlitRect() (x, y, w, h int32)                           // 帧缓冲放大后在屏幕上的物理像素矩形
func Pointer(kind int32 /*0 按下 1 移动 2 抬起*/, physX, physY int32)
func SaveDirty() bool;  func SaveData() []byte;  func SaveAck() // SaveData 只含 ASCII
func DebugSimHash(seed uint32, weeks int32) uint64           // B-3 用
```

**wasm 导出（`cmd/wwgame-wasm`，`//go:wasmexport`，参数只用 `int32` / `uint32` / `uint64`）**

| 导出名 | 签名 | 说明 |
|---|---|---|
| `ww_alloc` | `(n int32) uint32` | 分配 n 字节，返回线性内存地址；分配的切片存在包级 map 里防止被 GC |
| `ww_free` | `(ptr uint32)` | |
| `ww_init` | `(savePtr uint32, saveLen int32) int32` | `saveLen = 0` 表示没有存档；返回 0 = 成功 |
| `ww_set_viewport` | `(w, h, sx, sy, sw, sh int32)` | |
| `ww_frame` | `(dtMs int32)` | |
| `ww_framebuffer` | `() uint32` | 帧缓冲地址 |
| `ww_blit_x` / `ww_blit_y` / `ww_blit_w` / `ww_blit_h` | `() int32` | |
| `ww_pointer` | `(kind, x, y int32)` | 物理像素坐标 |
| `ww_save_dirty` | `() int32` | |
| `ww_save_ptr` / `ww_save_len` | `() uint32` / `() int32` | |
| `ww_save_ack` | `()` | |
| `ww_debug_sim_hash` | `(seed uint32, weeks int32) uint64` | 只给 B-3 用，`game.js` 不调用（避免 JS 端处理 64 位整数） |

- 指针到 `uint32` 的转换（`unsafe`）**只允许出现在 `cmd/wwgame-wasm`**。
- 平台外壳**禁止**直接调用 `internal/core` 或 `internal/render`。
- 存档只含 ASCII，JS 端逐字节转字符串即可，不需要 `TextEncoder` / `TextDecoder`。

### 2.7 确定性规则（同一种子 + 同一操作序列，Windows 与微信必须得到逐位相同的状态）

| # | 规则 |
|---|---|
| D-1 | 随机数只用 `core/rng.go` 的 mulberry32，状态存在 `GameState.RngState`。`internal/core` **禁止** import `math/rand`、`math/rand/v2`、`crypto/rand` |
| D-2 | **禁止** `math.Pow`、`Exp`、`Expm1`、`Log`、`Log2`、`Log10`、`Log1p`、`Sin`、`Cos`、`Tan` 等超越函数（Go 在 amd64 上部分函数用汇编实现，与 wasm 的纯 Go 实现可能差 1 ulp）。改用 `core/detmath.go` 的 `DetPow` / `DetExp` / `DetLog`，只用 `+ − × ÷`、`math.Sqrt`、`math.Floor`、`math.Ceil`、`math.Abs` 实现，相对误差 < 1e-12。整数次幂用循环乘法 |
| D-3 | 浮点只用 `float64`，**禁止** `float32` |
| D-4 | **FMA 融合**：Go 规范允许把 `x*y + z` 融合成一条指令，结果会变。Windows 构建固定 `GOARCH=amd64 GOAMD64=v1`（v1 不生成 FMA 指令），wasm 没有 FMA 指令。**禁止**发布 `GOAMD64=v3` 以上或 arm64 的构建。`tools/build` 显式设置这些环境变量 |
| D-5 | **Go 的 map 遍历顺序是随机的。** `internal/core` **禁止** `for … range` 遍历 map；需要遍历时用 `sortedKeys(m)` 先排序。`encoding/json` 序列化 map 时会排序，可以使用 |
| D-6 | 排序只用 `slices.SortStableFunc`（或 `sort.SliceStable`），比较函数给出全序（相同时按 id 再比）；**禁止** `sort.Slice` |
| D-7 | 状态字段用定宽整数（`int32` / `uint32` / `uint64`）；`int` 只用于循环下标和 `len` |
| D-8 | `internal/core` **禁止** import `time`、`os`、`io`、`net`、`syscall`、`unsafe`、`reflect`、`sync`、`runtime`、`fmt`；**禁止** `go` 语句和 channel。序列化单独放在 `core/serialize.go`，只用 `encoding/json` |
| D-9 | `internal/core` 禁止包级可变变量（只允许 `const` 和初始化后不再修改的查表） |

验证方式：B-3（同一组种子在 Windows 原生与 wasm 下的 `StateHash` 必须一致）。

### 2.8 配置与资源管线

```
xlsx/*.xlsx ──tools/xlsx2xml.py──▶ resource/*.xml ──go run ./tools/names──▶ config/names.json
config/*.json（手写 + 生成）──//go:embed──▶ config.FS（编进可执行文件）
assets_src/*.png ──go run ./tools/packassets──▶ internal/res/atlas.bin（转成 16 色索引，色外像素报错）
fonts/*.ttf + 全部配置里出现的字符 ──go run ./tools/bakefont──▶ internal/res/font.bin（缺字报错）
```

- `tools/names`、`packassets`、`bakefont`、`winicon` 都挂在 `//go:generate` 上（`names` 在 `config/embed.go`，其余在 `internal/res/embed.go`），`go generate ./...` 一次跑完；`tools/build` 会先自动执行。`atlas.bin` 的二进制格式见 5.6。
- 生成物进版本库，保证克隆后直接 `go build` 就能出包。
- 运行时**不读任何外部文件**（存档除外）。
- `cmd/sim` 额外支持 `--config <目录>` 从磁盘读配置，调参时不用重新编译。

### 2.9 微信小游戏适配要点

| 项 | 规定 |
|---|---|
| 屏幕方向 | `game.json`：`"deviceOrientation": "landscape"` |
| 加载 wasm | `WXWebAssembly.instantiate('wwgame.wasm.br', imports)`（基础库 ≥ 2.14 支持 `.br`；只接受代码包内路径）。`WXWebAssembly` 不存在时显示"请升级微信"并停止 |
| 初始化 | reactor 模式：先调用导出的 `_initialize`（Go 运行时与包初始化），再调用 `ww_init`。**不调用 `_start`** |
| wasm 导入 | 只允许 `wasi_snapshot_preview1` 模块。S1 首次构建成功后，把实际导入列表写进 `minigame/wasi_imports.txt`，`game.js` 必须为列表里的每一项提供桩函数。之后出现新导入时 B-2 失败，需要人确认 |
| 桩函数语义 | `fd_write` 转 `console.log`；`random_get` 用 `Math.random` 填充（只影响 Go 运行时内部，规则随机数不用它，见 D-1）；`clock_time_get` 写入当前时间（纳秒，**用两次 32 位写入，不用 BigInt**）；`poll_oneoff`、`sched_yield` 直接返回 0；`proc_exit` 抛错停止；其他返回 0 或 `ENOSYS`(52) |
| 64 位参数 | Go 的 WASI 导入里有 i64 参数（如 `clock_time_get`），需要 JS 引擎支持 wasm 的 BigInt 互操作（iOS 15+ 的 JavaScriptCore、Android 的 V8 均支持）。真机报 i64 / BigInt 相关错误时，见 A.6 的应对 |
| 内存 | Go 运行时会增长内存；**每帧重新取 `memory.buffer`** 再建帧缓冲视图（增长后旧视图失效）。帧缓冲地址不变（Go 的 GC 不移动对象） |
| 显示 | `wx.createCanvas()` 得到主画布，尺寸设为 `windowWidth × pixelRatio` 和 `windowHeight × pixelRatio`；WebGL 1，一张 480×270 纹理，`NEAREST` 过滤；每帧 `texSubImage2D` 后画到 `ww_blit_*` 的矩形。窗口变化（`wx.onWindowResize`）时**重取 `pixelRatio`** 再重设画布（A190） |
| 安全区 | 优先用 `wx.getWindowInfo()`、没有时退回 `wx.getSystemInfoSync()`（A59②）取 `safeArea`，乘以 `pixelRatio` 后调用 `ww_set_viewport`，画面放在安全区内 |
| 输入 | `wx.onTouchStart / onTouchMove / onTouchEnd`，只取第一个触点，坐标乘 `pixelRatio` 后传给 `ww_pointer` |
| 存档 | `wx.setStorageSync('wwgame_save', str)` / `wx.getStorageSync`；`wx.onHide` 时如果 `ww_save_dirty()` 为 1 立即保存。单个 key 上限 1MB，所以存档必须 < 512KB（#19） |
| 循环 | `requestAnimationFrame`，dt 由 JS 计算后传入 |
| 包体 | 主包上限 4MB、总包 30MB。Go 运行时使 wasm 原始体积约几 MB，brotli 压缩后通常 1–2MB（以实测为准）。本项目全部放主包，**目标 ≤ 3.5MB**（B-4） |
| 性能 | 稳定运行时每帧堆分配 ≤ 20 次（B-8），避免 Go GC 造成掉帧 |
| `game.js` | 不超过 300 行；不引入任何 npm 包、适配器或框架；不使用 `wasm_exec.js` |
| AppID | 开发阶段用微信开发者工具的小游戏测试号（以官方文档为准） |

### 2.10 Windows demo

| 项 | 规定 |
|---|---|
| 外壳 | `cmd/wwgame`：实现 `ebiten.Game`。`Update` 读鼠标转发给 `app.Pointer`；`Draw` 调用 `app.Frame` 后把 `app.Framebuffer()` 用 `WritePixels` 写进一张 480×270 的 `ebiten.Image`，按 `app.BlitRect()` 整数倍放大绘制（`FilterNearest`）；`Layout` 返回乘以 `DeviceScaleFactor` 后的物理像素尺寸 |
| 限制 | 只用 Ebitengine 的窗口、图像上传、绘制一张图、鼠标、键盘；**禁止**使用它的文字、矢量、着色器、音频等能力 |
| 窗口 | 默认 1440×810（3 倍），可拖动缩放；画面始终整数倍居中，余下区域填 `#1b1420` |
| 输入 | 鼠标左键 = 触摸；`F1` 显示区域框（5.2）；`F5` 从磁盘重新加载 `config/`（仅调试构建） |
| 存档 | exe 同目录下 `save/save.json` |
| 命令行 | `--seed N`（跳过开局页直接开局）、`--show-regions` |
| 截图 | 用 `go run ./cmd/sim screenshot <屏幕名> <输出.png> [--show-regions]`（不开窗口，2 倍 PNG，任何系统都能跑）。屏幕名：`title`、`ledger`、`newspaper`、`visitor`、`open`、`evening`、`handbook`、`ending` |

---

## 3. 规则规格（唯一事实来源）

> 本节每条规则都给出：时机、公式、默认值、配置键。`【默认】` 值一律进配置。

### 3.1 术语与 ID

| 中文 | 代码名 | 类型 / 范围 | 定义 |
|---|---|---|---|
| 金币 | `gold` | double | 1 金币 ≈ 1 元；可为负（触发危机） |
| 基础人气 | `p0` | double | 品种表 |
| 新闻乘数 | `m` | double，[0.4, 2.0] | 按品种存，默认 1（3.11） |
| 当前人气 | `p` | `p0 × m` | |
| 性格系数 / 工资倍率 | `c` / `s` | double | 性格表 |
| 熟练度 | `stars[drink]` | int32，1–3 | 按饮品存 |
| 饮品累计杯数 | `cups[drink]` | int32 | 用于升星 |
| 平均星级 | `avgStar` | double，1.0–3.0 | 会做饮品的星级均值 |
| 吸引力 | `attr` | double | 3.5 |
| 期望周薪 / 合同工资 | `expectedWage` / `contractWage` | double | 3.5 / 3.8 |
| 心情 / 忠诚 | `mood` / `loyalty` | int32，[0, 100] | 每次修改后截断 |
| 真实性格 / 表面性格 | `trait` / `shownTrait` | enum | 3.9 |
| 意向度 | `intent` | int32，[0, 100] | 名片（3.8） |
| 紧张度 | `tension` | int32，[0, 100] | 3.10 |
| 工会怒气 | `unionRage` | int32，[0, 100] | 3.8 |
| 柜台访客 | `Visitor` | 结构体 | 等玩家答复的决策（3.10、4.1） |
| 账本 | `DayReport` | 结构体 | 当天经营结果；第二天早晨显示（4.1） |
| 线索 | `tell` | 字符串 ID | 3.9 |

**ID（配置、存档、代码共用；Go 里是 `string` 类型常量（4.1），JSON 里同样是字符串）**

| 类别 | ID |
|---|---|
| 品种 `Breed` | `teddy` `tianyuan` `bichon` `golden` `corgi` `shiba` `dachs_long` `dachs_short` |
| 性格 `Trait` | `eq_high` `workhorse` `chill` `fragile` `sly` |
| 饮品 `Drink` | `espresso` `americano` `latte` `cappuccino` `mocha` `coldbrew` |
| 表面性格的伪装值 | `refined`（细腻，玻璃心伪装）、`shrewd`（精明，阴险伪装） |
| 狗 id | `uint32_t`，从 `GameState.nextDogId` 递增分配，从 1 开始 |

饮品分组：**热饮** = 除 `coldbrew` 外全部；**奶咖** = `latte` `cappuccino` `mocha`。**小型犬** = `teddy` `bichon` `dachs_long` `dachs_short`。

### 3.2 时间、阶段与结算顺序

**时间**
- `day` 从 1 开始，一局 1–56；`week = ceil(day / 7)`；"每周第 7 天" = `day % 7 == 0`。
- 每天营业 480 分钟（`cfg:balance.dayMinutes`）。规则只看分钟数；**v2.3 起界面改为逐单呈现，不存在播放时长**（S7 的 20 秒 / 倍速 / 跳过已删除）。
- `weeksEmployed = week − hiredWeek`；开局员工 `hiredWeek = 1`。

**阶段状态机**

```
CreateGame ─▶ morning(day 1)
morning ──openShop──▶ open ──finishDay──▶ evening ──nextDay──▶ morning(day+1)
                                           │ 若 day 是每周第 7 天：nextDay 内先做周结算（下方 10 步）
                                           └ 周结算后满足结局条件（3.13）：phase = ended
```

| 阶段 | 允许的操作（4.2） | 推进条件 |
|---|---|---|
| `morning` | `answer`、`hire`、`keepCard`、`rejectApplicant`、`setShift`、`investigate`、`fire`、`inviteCard`、`discardCard`、`openShop` | `openShop`：`when=morning` 且 `mandatory` 的访客全部已答复，且至少 1 只狗上班 |
| `open` | **`serve`**、`finishDay`、`discardCard` | `openShop` 时已一次算完「默认 / 自动指派」路径，结果在 `today`（含 `timeline`，逐单的客人 / 点单 / 默认制作狗）；玩家可对未指派订单发 `serve` 覆盖当单结果；`finishDay` 无额外前置，不指派即等价于自动结算（验收 / 对账 / `AdvanceDay` 走这条） |
| `evening` | `answer`、`discardCard`、`nextDay` | `nextDay`：`when=evening` 的访客全部已答复 |
| `ended` | 无 | |

- 新录用 / 邀请成功的狗**第二天**开始上班；裁员当场生效，编制当场空出。
- **不存在"离开阶段时自动按默认结算"**。`default` 只在两种情况下使用：玩家选了带 `isDefault` 的选项（如「请回」）；访客被顺延到过期（3.10）。
- 狗在周中辞职，编制当场空出，第二天早晨起可补人。

**每日步骤**

| 步骤 | 触发 | 内容（按顺序） |
|---|---|---|
| 早晨 | `nextDay`（第 1 天由 `CreateGame`） | ① `day += 1`（第 1 天不加）② `yesterday = today`，`today` 清零 ③ `tension += 3` ④ 结算到期的延时效果、效果剩余天数 −1、新闻 `holdDaysLeft −1` ⑤ 请假判定（3.7）⑥ 生成晨报与访客队列（3.10） |
| 营业 | `openShop` | 按 3.6 一次算完**默认 / 自动指派**路径并入账：营收、成本、杯数、升星、心情、投诉；写 `today.timeline`（含逐单客人类型）。玩家随后可逐单 `serve` 覆盖当单结果（3.6） |
| 打烊 | `finishDay` | 进入 `evening`；生成晚间访客（到期的辞职、事件结果通报） |
| 下一天 | `nextDay` | 若当天是每周第 7 天，先做周结算；然后执行"早晨" |

**周结算（在第 7 天的 `nextDay` 里执行，顺序固定）**

| 步 | 内容 |
|---|---|
| 1 | 发工资：`gold −= Σ contractWage`，记入 `today.wages`（第 8 天早晨账本显示） |
| 2 | 阴险狗抢功、挑拨（3.9） |
| 3 | 名片意向度变化（3.8），降到 0 的作废 |
| 4 | 新闻乘数：`holdDaysLeft ≤ 0` 的品种回落（3.11） |
| 5 | 重算所有狗的 `expectedWage`；忠诚变化（3.7）；生成加薪请求访客（3.8） |
| 6 | 判定销冠跳槽、工会怒气 ≥ 100，满足的生成访客（3.8） |
| 7 | 按周数解锁饮品（3.4） |
| 8 | 空步（v2.2 起面试者改为每天早晨生成，见 3.8）。保留编号，`step08` 为空函数，避免后续步骤改号 |
| 9 | 危机检查（3.13），进入危机时生成会计访客 |
| 10 | 生成周报存入 `history`；判定结局（3.13） |

第 5、6、9 步生成的访客排在下一天早晨队列的最前面。

### 3.3 狗：属性、品种、性格

**属性**

| 维度 | 内容 | 面试时可见 |
|---|---|---|
| 品种 | `p0`、基准周薪 `B`、1 条品种特点 | 是 |
| 性格 | 1 个，影响吸引力、工资、同事 | 只显示 `shownTrait`（3.9） |
| 技能 | 会做 2–4 款饮品，每款 1–3★ | 是 |
| 心情 | 0–100；初始 70（`cfg:balance.startMood`） | 上岗后 |
| 忠诚 | 0–100；初始 80（`cfg:balance.startLoyalty`，v2.8） | 上岗后 |

**品种表**（`config/breeds.json`）

| id | 名称 | p0 | B | 品种特点（`perk`） | 占位色 `color` |
|---|---|---|---|---|---|
| `teddy` | 泰迪 | 80 | 120 | 拿铁、卡布奇诺的初始星级 +1（上限 3） | `#8a5a3c` |
| `tianyuan` | 中华田园犬 | 70 | 80 | 上班的心情消耗 ×0.7 | `#e3b27a` |
| `bichon` | 比熊 | 70 | 110 | 节日新闻对它的 `m − 1` 部分 ×2 | `#fff8ec` |
| `golden` | 金毛 | 70 | 120 | 生成时 50% 概率性格直接为 `eq_high` | `#f2c14e` |
| `corgi` | 柯基 | 70 | 110 | 吸引力 ×1.15；出品速度 ×0.9 | `#c08552` |
| `shiba` | 柴犬 | 65 | 100 | 「网上走红」事件权重 ×2 | `#c08552` |
| `dachs_long` | 长毛腊肠 | 50 | 100 | 做摩卡、冷萃时售价 ×1.1 | `#5c3d2e` |
| `dachs_short` | 短毛腊肠 | 50 | 90 | 浓缩、美式出品速度 ×1.15；冷萃速度 ×0.8 | `#5c3d2e` |

**性格表**（`config/traits.json`）

| id | 名称 | c | s | 效果 | 面试时显示 |
|---|---|---|---|---|---|
| `eq_high` | 高情商 | 1.4 | 1.2 | 同班其他狗心情每天 +2 | 如实 |
| `workhorse` | 劳模 | 1.0 | 1.0 | 出品速度 ×1.2；上班的心情消耗 ×1.5 | 如实 |
| `chill` | 佛系 | 0.9 | 0.85 | 无额外效果 | 如实 |
| `fragile` | 玻璃心 | 1.1 | 0.9 | 被投诉时心情 −30（而非 −20）；请假概率 30%（而非 20%） | `refined`（细腻） |
| `sly` | 阴险 | 1.1 | 1.5 | 抢功、挑拨、定期加薪（3.9、3.5） | `shrewd`（精明） |

### 3.4 饮品与技能

**饮品表**（`config/drinks.json`）

| id | 名称 | 成本 | 售价 | 基础出品分钟 `baseTime` | 点单权重 `orderWeight` | 解锁 `unlockWeek` |
|---|---|---|---|---|---|---|
| `espresso` | 意式浓缩 | 4 | 15 | 4 | 15 | 1 |
| `americano` | 美式 | 5 | 18 | 4 | 25 | 1 |
| `latte` | 拿铁 | 8 | 25 | 6 | 30 | 1 |
| `cappuccino` | 卡布奇诺 | 8 | 25 | 6 | 20 | 2 |
| `mocha` | 摩卡 | 10 | 30 | 6 | 10 | 4 |
| `coldbrew` | 冷萃 | 12 | 38 | 8 | 10 | 6【默认】 |

- 点单只在**已解锁**饮品之间按权重比例抽取。默认路径（验收 / 对账 / `AdvanceDay`）用 `orderWeight`；正式玩家流程由 `app.Init` 开启 `balance.orderWeightsLive = balance.liveOrderWeightsEnabled`，改从 `balance.liveOrderWeights` 取权重（缺项回退 `orderWeight`，初值：浓缩 22 / 美式 24 / 拿铁 16 / 卡布 18 / 摩卡 10 / 冷萃 10），避免拿铁占比过高（A252）。
- **v2.7 菜单咖啡（A257–A260）**：新增 `config/coffees.json` 共 56 款（经典 6 款 + 50 款商品名咖啡，用户确认可使用商品名），字段 `id / nameKey / tier / cost / price / baseTime / orderWeight / skillWeight / seasonTags / unlockWeek / icon / base`；`base` 为经典 6 款之一，用于复用星级 / 出品速度 / 价格加成规则。tier 1–5 价格严格递增，`orderWeight` 与 `skillWeight` 递减（越高级越贵、被点到与会做的狗都越稀有）。正式流程 `balance.menuEnabled` 开启时，`runBusiness` 的点单键改为 `GameState.Menu`（≤ `balance.menuCap = 10`），价格 / 成本 / 出品时间按咖啡定义，季节热门 tag 再乘 `demandMul`；`Sale.CoffeeID` 记录菜单咖啡 ID，`Sale.Drink` 仍为 base 饮品，默认路径该字段恒为空。菜单候选由 `core.MenuCandidates` 给出（只列员工会做且已解锁的咖啡）；`ActMenuInit` 初始化默认菜单，`ActToggleMenu` 早晨上架 / 下架，`CanDo` 返回 `err.menu_full / err.menu_skill / err.menu_locked / err.menu_empty`。
- **季节（A260）**：`config/seasons.json` 定义 4 季（每季 2 周），每季有 `hotTags` 与 `demandMul / trafficMul`；菜单命中热门咖啡时给 `expectedTraffic` 一个 `trafficMul` 乘数，热门咖啡点单权重乘 `demandMul`。不改 3.6 默认公式、不新增经济出口（1.3 两个出口）。
- **升星**：按饮品分别累计。`cups[d]` 达到 60 时升到 2★，达到 120 时升到 3★（`cfg:balance.starCups = [60, 120]`）。
- **硬约束**：当班没有狗会做的饮品，点它的客人直接离开（3.6）。

### 3.5 派生公式（每次读取时实时计算，不缓存进 GameState）

```
avgStar(dog)      = mean(dog.stars[d] for d in dog.drinks)
skillCoef(dog)    = 1 + 0.1 × (avgStar − 1)                                  // cfg:balance.skillStep = 0.1
attr(dog)         = p0 × m[breed] × c[trait] × skillCoef × Π(attrMods)
                    attrMods：柯基 1.15；走红事件 1.5；阴险狗"单独上班"（当天唯一上班的狗）0.8
expectedWage(dog) = B × sqrt(p / 50) × s[trait] × (1 + 0.15 × (avgStar − 1)) × slyRaise
                    slyRaise = trait == sly ? 1.1 ^ floor(weeksEmployed / 4) : 1   // 整数次幂用循环乘
                    // cfg:balance.wageRefP = 50, wageStarStep = 0.15, slyRaiseRate = 0.1, slyRaiseEvery = 4
serveTime(dog, d) = baseTime[d] × (1 − 0.15 × (stars[d] − 1)) / speedMul(dog, d)
                    speedMul = Π：劳模 1.2；柯基 0.9；短毛腊肠 浓缩/美式 1.15、冷萃 0.8；心情 < 30 时 0.7；松鼠事件 0.8
```

- 工资用**真实性格**计算（玩家看到的是表面性格）。
- 个人看板：个人营收 = 本周出品营收；人效比 = 个人营收 ÷ `contractWage`（`contractWage = 0` 时显示 "—"）；人效比 < 2.0（`cfg:ui.effWarn`）标红。

### 3.6 单日营业（默认路径一次算完 + 玩家逐单指派覆盖，v2.3 主玩法）

下面代码块是**默认 / 自动指派路径**：`openShop` 一次算完，验收用例、`xlsx` 对账、`RunExpected`、
`AdvanceDay`、批量模拟都走这条，**算法、数值与随机数抽取顺序逐位不变**（A61、A79）。

```
onShift   = 当班且未请假的狗
expected  = baseTraffic × DetPow(Σ attr(onShift) / refAttr, trafficElasticity) × trafficMul
            // cfg:balance.baseTraffic = 7.2, refAttr = 280, trafficElasticity = 0.8
            // trafficMul = 当前所有 trafficMul 效果相乘；缩短营业期间再 × 0.75
customers = floor(expected) + (rng() < frac(expected) ? 1 : 0)
cap       = ceil(customers × 0.4)                                            // cfg:balance.capRatio
每只狗的剩余分钟 = dayMinutes（缩短营业期间 × 0.75）

for i in 1..customers:
    minute = floor(dayMinutes × i / (customers + 1))                         // 只给动画用
    d    = 按 orderWeight[d] × demandMul[d] 在已解锁饮品中加权抽取
    able = onShift 中会做 d 的狗（按狗 id 升序）
    if able 为空:  lost.noSkill++；timeline 追加 {minute, dog: 0, d, lost: noSkill}；continue
    free = able 中 served < cap 且 剩余分钟 ≥ serveTime(dog, d) 的狗
    if free 为空:  lost.busy++；timeline 追加 {minute, dog: 0, d, lost: busy}；continue
    if rng() < 0.4（cfg:balance.nominateRatio）:
         pick = 在 able 中按 attr 加权抽取；若 pick ∉ free，改为在 free 中等概率抽取
    else pick = 在 free 中等概率抽取
    price = 售价[d] × (pick 是长毛腊肠且 d ∈ {mocha, coldbrew} ? 1.1 : 1)
    cost  = 成本[d] × costMul(d)
    pick.served++；pick.minutesLeft −= serveTime；pick.cups[d]++；pick.week.revenue += price
    today.revenue += price；today.cost += cost；gold += price − cost
    timeline 追加 {minute, pick.id, d, price}
    若 pick.cups[d] 达到升星阈值且 stars[d] < 3：stars[d]++
    若 pick.mood < 30：以 2%（cfg:balance.lowMoodComplaint）概率 pick 被投诉（3.7）
营业结束后：每只上班的狗按 3.7 扣心情；高情商同班加成
```

**加权抽取**（全项目统一）：按配置顺序（或 id 升序）遍历，`r = rng() × Σw`，取第一个累计和 > r 的项；Σw = 0 时返回空。

#### 3.6.1 逐单指派与客人反馈（v2.3 / S7b，主玩法）

`openShop` 生成的 `today.timeline` 就是今天上门的 N 位客人：每单含客人类型、点单饮品、默认制作狗、默认价格与流失标记。进入 `open` 后逐单呈现（5.3、5.4），玩家依次决策：

```
客人类型 = pickGuest(seed, day, orderIndex, cfg:guests[].weight)   // 确定性整数哈希，不消耗 rng()
可选狗   = onShift 且会做该饮品的狗（按 id 升序；产能已在默认路径算完，逐单覆盖不再校验）
serve{orderIndex, dogId} → CanDo 校验 → 重算这一单：
    star    = dog.stars[该饮品]                       // 0 = 不会做（不可选）
    payMul  = cfg:guests[type].payMulByStar[star]     // 挑剔客低星扣钱、富有的傻白甜不扣
    price   = round(售价[d] × priceMul(dog,d) × payMul)
    覆盖    today.revenue / gold / timeline[i] 的差额（记 dogId、payMul、feedbackKey、assigned）；cost 只随饮品与效果变，不变
    反馈    lines.json[feedbackKey]，立刻显示在对话框（不缓存最终文本）
```

- **反馈只影响当单售价**：不改客流、工资、心情、升星、投诉、周报结构，也不改变其它订单。
- `CanDo(serve)` 的前置：阶段 = `open`、订单下标合法、该单非流失且未被指派、狗存在且当班且会做该饮品（否则 `err.no_skill`，文本键同步进 `lines.json`）。不满足时按钮置灰并显示原因（5.3、5.9）。
- **客人类型不调用 `rng()`**：由 `seed / day / orderIndex` 的固定整数哈希按权重抽取，因此默认路径的 RNG 序列（A61、A79）与全部锁定期望值逐位不变。
- **未指派的订单保持默认结果**；`finishDay` 无额外前置，`AdvanceDay` / `RunExpected` / 25 条验收用例从不发 `serve`。营业界面已删除「一键自动」；未指派的默认单不计算 `CoffeeScore`，今日销售记录显示制作狗 / 金额 / 「未评分」（A251）。
- 客人类型与反馈文本全部来自配置（铁律 3、5.8）；新增字段在默认路径为零值，`FromJSON` 对旧存档兼容（4.5）。

### 3.7 心情、忠诚、请假、投诉

| 规则 | 数值（配置键） |
|---|---|
| 上班一天 | 心情 −5（`moodWorkCost`）；劳模 ×1.5，田园犬 ×0.7，两者相乘；结果四舍五入取整【默认】 |
| 休息一天（未上班且未请假） | 心情 +15（`moodRestGain`） |
| 同班有高情商狗（不含它自己） | 心情 +2 / 天（`eqAura`），多只不叠加 |
| 被投诉 | 心情 −20（`complaintMood`）；玻璃心 −30；`complaintsLog` 追加当天 `day` |
| 请假判定（每天早晨） | 心情 < 30 时以 20%（`leaveChance`）概率请假，玻璃心 30%；请假当天不能排班，计入 `today.leaves` |
| 周结算：`contractWage ≥ expectedWage` | 忠诚 +5（`loyaltyFairPay`） |
| 周结算：`contractWage < expectedWage × 0.8` | 忠诚 −10（`loyaltyUnderpay`），工会怒气 +10（`rageUnderpay`） |
| 拒绝加薪 | 忠诚 −15（`loyaltyRefuseRaise`） |

### 3.8 人事

**编制与名片夹**（全程固定，不随任何条件变化）

| 项 | 值 | 说明 |
|---|---|---|
| 员工上限 | 5（`cfg:balance.staffCap`） | `len(Dogs) ≤ 5` 是全局不变式。请假、调查中、`startsDay > day`（已录用未上岗）的狗**都占编制** |
| 名片上限 | 5（`cfg:balance.cardCap`） | `len(Cards) ≤ 5` 是全局不变式 |
| 开局员工 | 1 只（3.13） | |

**面试者生成**（每天早晨生成访客队列时判定，3.10）

| 项 | 规则 |
|---|---|
| 触发 | 从**第 2 天**起，每天早晨掷一次：`rng() < 0.5`（`cfg:balance.applicantChance`【默认】）→ 当天来 1 位面试者。**每天最多 1 位**。第 1 天不判定 |
| 不受编制影响 | 员工已满 5 只、名片也满 5 张时**照常判定、照常上门** |
| 不掷骰的唯一情况 | 当天早晨的访客队列（顺延的旧访客 + 周结算生成的访客）已满 `maxVisitors`。此时**不调用 rng**，当天没有面试者 |
| ID | 生成时立即分配 `DogID = NextDogID++`。之后收名片、录用、邀请**全程沿用这个 ID** |
| 停留 | 只在当天早晨作为访客出现，`Mandatory = true`；**不顺延、不跨天**。被答复后从 `Applicants` 移除 |
| 品种 | 按当前人气 `p` 加权抽取 |
| 性格 | 5 种等概率；金毛先以 50% 概率直接定为 `eq_high` |
| 表面性格 | 玻璃心 → `refined`，阴险 → `shrewd`，其余如实 |
| 线索 | 按 3.9 的概率抽 0–1 条 `tell` |
| 技能 | 从已解锁饮品中不重复抽 2–4 款；每款 1★ 70% / 2★ 25% / 3★ 5%；泰迪的拿铁、卡布奇诺再 +1★（上限 3） |
| 名字 | 从 `config/names.json` 抽，**同局所有狗不重名**（开局狗、员工、面试者、名片、越狱狗）；池子用完时名字后加数字【默认】 |
| 期望工资 | 按 3.5 计算（`weeksEmployed = 0`） |

**面试操作**：只能在面试者到访当天早晨、它作为访客时操作。v2.7 起四个按钮**始终显示**（录用 / 收名片 / 请回 / 报警），不可用的置灰并显示 `CanDo` 原因；四者都会答复掉该访客。

**合同薪资议价与报警（v2.7，A261/A262）**：点「录用」打开 `popOffer`，玩家在 `[offerMinMul, offerMaxMul] × expectedWage` 内以 `offerStep` 调整开价；`ActOfferWage` 的接受概率
`p = clamp(1/(1+DetExp(-(offer/expected − offerAnchor)/offerScale)) + offerTraitBias[trait] + (reputation − reputationInit)×offerReputationBias, offerMinChance, offerMaxChance)`，
只用 `detmath.DetExp`（D-2）、`mulberry32`（D-1），全部系数进 `balance.json`。接受后仍走唯一入职实现 `joinDogAtWage`（默认合同工资 = 期望工资），拒绝则直接离开并记 note。点「报警」发 `ActReport`：面试者是 `Scripted.JailbreakDogID` 时得 `reportBounty` 并结束越狱链，误报扣 `reportFalseFine`。

| 操作 | 前置条件 | 结果 |
|---|---|---|
| `hire` 录用 | `len(Dogs) < 5` | 走 `joinDog`（见下），第二天上班 |
| `keepCard` 收名片 | `len(Cards) < 5` | 追加一张名片 `{Dog: 面试者的完整 Dog, Intent: 100, KeptDay: day}`，排在名片夹末尾 |
| `rejectApplicant` 请回 | 无 | 它离开，之后不再出现 |

| 当前状态 | 可选操作 |
|---|---|
| 员工 < 5 | 录用 / 收名片（名片 < 5 时）/ 请回 |
| 员工 = 5，名片 < 5 | 收名片 / 请回 |
| 员工 = 5，名片 = 5 | **只能请回** |

**名片 = 该狗的完整档案**

- 名片保存的是面试者的**完整 `Dog` 记录**，不是摘要：`ID`、名字、品种、真实性格 `Trait`、表面性格 `Shown`、会做的饮品、每款星级、`Tell`，与面试时**逐字段相同**。
- 名片在夹子里期间这些字段**冻结**：不升星、不改性格、不改名字。只有 `Intent` 会变（见下）。期望工资是派生值（3.5），名片夹里显示的期望工资按**当前**人气实时算。
- 名片用 `DogID` 定位（`inviteCard`、`discardCard` 都带 `CardDogID`），**不用下标**——丢弃一张后其他名片的定位不变。
- 名片里的狗不会再以面试者身份出现；它的名字始终占用（丢弃后也不回收，保证同局不重名）。

**名片意向度**（周结算第 3 步）：每周 −15（`intentWeekly`）；该品种 `m ≥ 1.3` 时再 −10（`intentHot`）；店里发生罢工或"裁员不赔"时一次性 −20（`intentScandal`）；降到 0 名片作废（账本 notes 记一笔）。

**邀请名片**（`inviteCard`，早晨，`len(Dogs) < 5`）：`rng() × 100 < intent` → 走 `joinDog`，入职的就是名片里那只狗（同一 `ID`、全部冻结字段原样带入），名片移除；否则它拒绝，名片作废（账本 notes 记一笔）。

**丢弃名片**（`discardCard`，`morning` / `open` / `evening` 均可）：直接移除该名片，**无任何其他影响**（不扣金币、不影响其他名片意向度、不加工会怒气）。二次确认只在界面层做（5.3），core 收到即执行。

**入职统一规则 `joinDog(dog)`**（录用、邀请名片、事件招到的狗**必须**都走这一个函数，不得各写一套）

```
前置：len(Dogs) < staffCap（调用方已用 CanDo 或下面的兜底保证）
dog.Mood = startMood；dog.Loyalty = startLoyalty；dog.ContractWage = 当时 expectedWage
dog.HiredWeek = week；dog.StartsDay = day + 1；dog.Cups 全 0；dog.Week 清零
保留：ID、Name、Breed、Trait、Shown、Drinks、Stars、Tell（来自面试者或名片，原样不变）
追加到 Dogs 末尾
```

**事件招人时编制已满的兜底**（`door_shiba` 的"门神"、越狱狗"劝它自首"后归来）：员工 < 5 → `joinDog`；员工 = 5 且名片 < 5 → 自动收成名片（`Intent = 100`，账本 notes 记一笔）；两者都满 → 它离开，账本 notes 记一笔。

**加薪请求**（周结算第 5 步）：`expectedWage > contractWage × 1.05`（`raiseThreshold`）时生成访客「它想加薪」。默认路径：同意 → `contractWage = expectedWage`；拒绝（默认）→ 忠诚 −15。正式流程（v2.8）点「同意」打开 `popRaise`，从 `raisePercentOptions = [5,10,20,30]` 选一档：`contractWage × (1 + p/100)`，忠诚按 `raiseLoyaltyByPercent` 加 `5 / 10 / 30 / 50`；点「拒绝」时若忠诚 > `loyaltyStayAbove = 70` 一定不走但按 `raiseRefuseDropChance = 0.5` 扣 15 忠诚，否则按 `raiseRefuseLeaveChance = 0.3` 可能离职，否则扣 15 忠诚。

**v2.8 忠诚与跳槽**：连续 `fatigueLoyaltyStreak = 2` 天高疲劳上班后每天忠诚 -5（仍可工作，只 `serveTime × fatigueSlowMul`）；忠诚 < 40 咖啡分数 -10、< 10 分数 -20（不叠加）；每周一忠诚 < 30 的狗按 `loyaltyQuitChance = 0.25` 可能主动离职且至少保留 1 只。挖角 / 销冠跳槽访客的选项文案统一为「拒绝」（挽留）/「接受」（放走），放走时按 `poachPenaltyWeeks = 2` 收 `2 × contractWage` 违约金，鼠标悬停「接受」显示「获得 {n} 违约金」。

**裁员**（`fire`，早晨）：`pay = true` 扣 `2 × contractWage`；`pay = false` → 工会怒气 +40（`rageFireNoPay`），所有名片意向度 −20。

**挖角**：忠诚 < 40 的狗可被预警事件 `EVT_POACH` 选中（猎头狐狸上门）；3 天后的打烊时它作为晚间访客递辞呈，选项「加薪 10% 挽留」（忠诚 +20）/「祝你顺利」（默认，离职）。期间玩家已对它加薪 ≥ 10% 则不递辞呈。

**销冠跳槽**（周结算第 6 步）：本周个人营收第 1 且 `m ≥ 1.3` → 访客「猎头来挖销冠」：合同工资 +20% 留下 / 放走（默认）。

**狗狗工会**：怒气 ≥ 100 → 访客「工会代表」：谈判（所有合同工资提到 ≥ 期望工资，怒气清零，永久客流 ×1.1，设 `flag.good_shop`）/ 硬扛（默认，接下来 3 天罢工停业：`openShop` 后客流为 0；怒气降到 50；触发意向度 −20）。

#### 3.8.1 开局招聘与用人体验（v2.4 / S8-b 实施回写）

本节规则都是**正式玩家流程的配置支路**；验收、Excel 对账、`RunExpected`、`AdvanceDay`、
`checkwasm` 的默认路径由 `balance.json` 的默认值保持 3.6 / 3.8 原算法与 RNG 顺序逐位不变
（A158、A196）。`app.Init` 把 `dailyCupsEnabled` / `paydayWeekday` 覆盖成
`liveDailyCupsEnabled` / `livePaydayWeekday`；core 自己 `LoadConfig` 得到的仍是默认值。

- **T-0 开局招聘**：新局第 1 天「开始营业」前，由 `t0Start` 生成 `t0CandidateCount`（3）只应聘狗，
  弹窗显示名字 / 品种 / 表面性格 / 6 款星级 / 期望周薪；`t0Hire{dogId}` 选聘 1 只
  （`joinDog` 后当天即上班），`t0Skip` 都不录用。候选放 `GameState.t0Candidates` 独立字段，
  不占 `applicants`（≤1）与 `visitors`（≤3），`CreateGame` 默认状态与 RNG 消耗不变。
- **每日杯数上限（技能特性）**：`dailyCupsEnabled` 开启时，`runBusiness` 的按狗上限由
  `ceil(customers × capRatio)` 改为 `dailyCupsByStar[该狗最高星级 − 1]`（1★ = 3 杯、满级 = 10 杯），
  仍与 `dayMinutes` / `serveTime` 取交集；`DogDerived.dailyCups` 暴露给员工详情。默认关闭时逐位不变。
- **周五发周薪**：`ContractWage` 本来就是周薪。`paydayWeekday` 默认 = `daysPerWeek`（7，
  即周结算第 1 步发薪）；正式流程设为 5 时，`nextDay` 在每周第 5 天单独发薪，
  周结算（仍在第 7 天）不再重复发；周报 / 清零 / 解锁 / 结局的边界不变，顶栏在发薪日显示「周五发薪」。
- **属性面板**：员工详情弹窗分三页（`popup.page` 翻页，v2.8 第 3 页显示每款咖啡的生涯杯数、本级累计与成长星级）。基础页：品种、表面性格、吸引力、忠诚、
  合同周薪、期望周薪、人效比、投诉数；技能页：平均星级、每日杯数上限、出品分钟、本周杯数、6 款星级。
- **选择框文字**：`screens.button` 与弹窗行按像素宽截断补 `…`；4 个订单按钮文案缩短为
  「指派 / 自动 / 换单 / 打烊」（均 2 字，可完整显示）。8 个 `regions` 与 `minHit/hitPad` 不变。

#### 3.8.2 逐位面试、指派可视化与口碑经济（v2.5 / S10-B 规格）

> 本节是 **S10-B 的目标规格**，待实施；实现时若与 3.6.1 / 3.8.1 的旧措辞冲突，以本节为准，
> 并同步回写相关章节与 `docs/ASSUMPTIONS.md`（A210 起）。所有数值进 `config/*.json`（铁律 3）。

**（1）界面与信息可见性**

- **T-0 逐位面试**：`ActT0Start` 仍一次性确定性生成 `t0CandidateCount` 位候选（不改 `CreateGame`），
  但弹窗一次只显示第 `k` 位：进度、名字 / 品种 / 表面性格、期望周薪、**会做的饮品与星级列表**
  （如「美式 1 星」，不再显示 6 位星级数字串）、吸引力、已录用数量；弹窗右侧显示该应聘者的 48×48 证件照
  （立绘第 0 帧头部裁切 `ui.t0Photo`，同高的文字行只占照片左侧宽度，A258）。按钮「录用 / 上一位 / 下一位 / 完成」：
  **可翻页回看**，**可连续录用多位**（每位录用后从候选移除、不结束弹窗），全部录完或点「完成」才收敛 `t0Done`。
- **订单按钮**：营业 4 个操作必须**文字完整**，不再靠 `…` 截断猜功能；允许重排 `hits.go` 内部按钮矩形
  （如 2×2），5.2 的 8 个 `regions`、`palette`、`minHit/hitPad` 不变。
- **选狗弹窗（表格）**：表头是 `员工 | 6 款饮品简称 | 余`（如「浓缩 美式 拿铁 卡布 摩卡 冷萃」），
  每行是一只狗的**各饮品星级**与**今日剩余制作次数**（不会做的显示 `-`）；置灰行不可点、并保留
  `CanDo` 原因。剩余次数 = `DailyCups(d,c) − 今天已指派杯数`，启用与消耗只在正式玩家流程支路生效
  （默认路径的 `runBusiness` 局部 `served[]` 不变）。弹窗底部 Hint 提示「灰显=不能指派；横排是饮品星级」。
- **员工详情**：去掉「人效比」，改为显示今日剩余制作次数、擅长饮品与出品速度；仍分两页、最多 9 行。
- **面试简历小卡（96×130）**：会做的饮品用「意式浓缩 1 星 / 拿铁 2 星」这类**可读行**列出
  （按小卡高度最多 4 行），不再用 6 格数字格；**当前订单要做的饮品排在第一行**（其余按 `Drinks` 顺序），
  仍显示品种、性格与期望周薪。选狗表格的列头同样把当前订单饮品放第一列（A246）。

**（2）客人反馈、小费与收入**

- **咖啡好喝程度是 0~100 的分数**，由该咖啡师对**点单饮品**的擅长程度（星级）决定基础分与
  **搞砸概率**：擅长拿铁的狗被叫去做冰美式，搞砸概率高；做拿铁则低很多。用
  `seed / day / orderIndex / dogID` 的确定性哈希抽一次随机值判定是否搞砸（**不消耗 `rng()`**），
  未搞砸只做小范围浮动。基础分、各星级搞砸概率、搞砸扣分与浮动幅度全部进 `balance.coffee*`。
- **5 档**（阈值进配置）：`90~100 完美咖啡` / `75~90 好喝咖啡` / `50~75 普通咖啡` /
  `30~50 差劲咖啡` / `0~30 糟糕咖啡`。`ActServe` 后弹反馈弹窗显示档位、分数、小费与该单金额。
- **一杯收入 = 咖啡基础价 + 小费**（小费归老板）：售价 = `售价[d] × priceMul(dog,d) ×
  guests[].payMulByStar[star] × coffeeTipByGrade[档位]`。完美 / 好喝给更多小费，差劲少给，
  **糟糕档全额退款**（`coffeeTipByGrade[4] = 0`）。收入记账沿用 A161 的差额覆盖
  `Today.Revenue / Gold / Timeline[i]`，小费记为 `Sale.Tip`。
- 每档对应次日评价：完美 / 好喝按 `goodReviewChance` 预告好评并涨声望；差劲 + 挑剔客或糟糕档
  触发差评、掉声望与次日客流惩罚。反馈文本里**可预测**（「客人说要推荐给朋友」）。

**（3）声望、次日事件与客流**

- 新增**声望**状态（配置初值 / 上下限 / 增减量）。完美 / 好喝且满意时按配置概率
  在**次日早晨**生成好评事件；差劲 + 挑剔客或糟糕咖啡会记差评、次日早晨上报。
- 差评使声望下降，声望低时**次日客人变少**；实现上只用现有 `Effect{Type: trafficMul}` 的一天期乘数
  表达，不改 3.6 的 `expectedTraffic` 公式，也不改默认路径（A196 双路径）。
- 好评事件 / 差评事件走 `Newspaper` 追加或 `Pending` 挂起，不进 `pickEvent` 权重池、不消耗 `rng()`
  （A204 的 20 条事件计数与 A206 的 RNG 耦合保持不变）。

**（4）老王特殊商店**

- 设置弹窗里的**「联系老王」按钮**打开特殊商店（不做上门访客）：购买「宣传」与「扩编」。
  新 `ActionType` 只在正式流程触发，`AdvanceDay` 全选默认不会碰到。
- 宣传是**一次性**消费：扣金币、次日（且仅次日）给一个大客流乘数，第三日恢复；
  玩家可借这天大量客人提高评价与声望。商品价格、乘数、持续天数全部进配置。
- **扩编阶梯**：正式流程的咖啡师上限从 **4** 起，`4→5 花 500`、`5→6 花 1000`、
  `6→7 花 2000`、`7→8 花 5000`（满级）。价格数组 `balance.shopStaffPrices`，
  `GameState.StaffCapLive` 记录当前上限；`staffFull` 只在正式流程支路用它，
  core 的 `staffCap=5` 不变式与 3.8「编制全程固定 5」、#21–#25 全部保持。

> **S10-B 实施回写（A219 起）**：口碑开关沿用 A196 的 `live*` 模式
> （`balance.reputationEnabled=false`，`app.Init` 用 `liveReputationEnabled` 覆盖）；
> 逐位面试的 `t0Index` 是 UI 状态、读档从第一位重看；订单按钮 `SpeedRects` 改 2×2
> （不动 5.2 八个 regions），当单金额移到订单卡第 5 行；「今日剩余次数」由
> `LiveCupsUsed` / `LiveCupsLeft` 从 `Timeline` 派生、只在支路开启时由 `canServe` 校验；
> 小费 = 当单售价 − 基础价，记为 `Sale.Tip`，反馈弹窗显示档位 / 小费 / 金额；
> 好评差评用 `seed/day/orderIndex` 哈希 + `Newspaper` 追加，不进事件权重池；
> 声望低时的次日客流惩罚与老王宣传都用现有 `Effect{trafficMul, Days:1}`；
> 商店从设置弹窗的「联系老王」进入，购买发 `ActShopBuy{shopItem}`。
>
> **「配50%」澄清后的实施（A227 起）**：该词不是好评概率，而是**咖啡师技能与点单饮品的匹配度**
> 决定的搞砸概率（1★ 50%、2★ 25%、3★ 8%，`balance.coffeeRuinChanceByStar`）。
> 分数、5 档、小费 / 退款与次日评价见（2）；`Sale.CoffeeScore` / `CoffeeGrade` 记录结果，
> 反馈弹窗显示档位与分数；老王商店是设置里的按钮；扩编按 4→8 阶梯（见（4）），
> `staffFull` 在正式流程用 `StaffCapLive` 判定（默认路径仍 `staffCap=5`）。
>
> **咖啡保底与员工疲劳（A236–A239）**：
> - **咖啡分数保底**：`coffeeScoreFloorByStar=[55,60,65,70,80]`，计算后按该狗对点单饮品的星级取保底
>   （`maxStar=3` 用前 3 项：1★ ≥55、2★ ≥60、3★ ≥65），再夹到 0..100。保底生效后
>   差劲 / 糟糕档（差评与退款链）在默认配置下不会触发。
> - **疲劳值**：`Dog.Fatigue`（0..100），正式流程支路 `fatigueEnabled=true` 时每天早晨
>   `tickFatigue`：上班且未请假 +`fatiguePerDay`(30)、休息 −`fatigueRest`(60)；
>   `Fatigue ≥ fatigueWarn`(80) 时 `serveTime × fatigueSlowMul`(1.25)。默认路径恒 0。
> - **打烊后休息安排**：进入打烊画面弹 `popRest`，点员工切换「明天上班 / 明天休息」
>   （`ActSetShift`，evening 也允许），确认关闭；员工列表右侧的 6 格技能星级改为
>   **5 格疲劳值**（每格 20 点，≥80 标红）；员工行不再可点击切班次，只保留点头像看详情。
> - **账本分页与好评晨报（A243）**：账本改为 **3 页**、每页 ≤ 8 行（含 `scale=2` 的净利），
>   页 0 汇总+净利、页 1 每只狗昨日杯数营收与备注、页 2 周报+榜首，避免与底部页码提示/按钮重叠；
>   翻页按钮文案用新键 `ui.popup.pageKey`（「翻页」），页码在 Hint「翻页 {n}/{m}」；
>   好评 / 差评晨报**插到 `Newspaper` 最前**，保证「今日事项」与晨报弹窗（只显示前 3 条）看得到。

### 3.9 阴险狗、玻璃心与识人线索

**阴险狗**
- **抢功**（周结算第 2 步）：从本周和它同班天数最多的同事（并列取 id 小的）那里，把该同事 `week.revenue` 的 10%（`slySteal`）加到它的 `week.boardRevenue`、从同事的 `boardRevenue` 减去。**只改排行榜数字，不改店里营收和金币**。`boardRevenue` 每周初 = `revenue`。
- **挑拨**（周结算第 2 步）：30%（`slyIncite`）概率随机选一只同事被投诉（心情按 3.7 扣）。
- **前兆**：① 某同事近 7 天被投诉 ≥ 2 次；② 全店平均心情连续 3 天下降；③ 它的 `boardRevenue` 比 `revenue` 高 5% 以上（上周数据）。三个都满足后，详情卡出现「调查」：`investigate` 当天它不能上班，次日 `shownTrait = trait`。
- **玻璃心**：累计被投诉 ≥ 2 次后自动 `shownTrait = trait`。

**面试小动作**（生成面试者时抽取）

| 真实性格 | 规则（配置键） |
|---|---|
| 阴险 | 60%（`tellTrue`）露出 1 条阴险线索 |
| 玻璃心 | 60% 露出 1 条玻璃心线索 |
| 其他 | 15%（`tellFalse`）露出 1 条误导线索（阴险或玻璃心各一半） |

线索在 `config/tells.json`（`id`、`trait`、文本键）：

| 性格 | 线索文本 |
|---|---|
| 阴险 | 简历写着"前店销冠"，问它招牌饮品却答不上来 / 说话时眼睛一直瞟收银台 / 主动打听其他员工的工资 |
| 玻璃心 | 问它上一份工作为什么辞职，耳朵一下子耷拉下来 / 反复确认"这里的客人凶不凶" / 尾巴一直夹得紧紧的 |

访客被答复后，它的 `tell` 加入 `seenTells`（点亮识狗手册）。

### 3.10 晨报、访客与紧张度

**紧张度**：开局 50；每天早晨 +3；预警事件的坏结果落地 −25；机会事件被接受 +5；截断到 [0, 100]。

**晨报生成（每天早晨一次）**

```
资讯：先以 12%（cfg:balance.newsChance）概率抽品种新闻（按 news.json 的 weight；柴犬"走红"类 ×2）；
      否则在「满足 condition、不在冷却的 info 类事件 + EVT_NONE」中按 weight 抽 1 条；抽中 EVT_NONE 则当天无资讯
机会：rng() < 0.4 × (100 − tension) / 50 → 在满足 condition、不在冷却的 opportunity 事件中按 weight 抽 1 条
预警：本周预警 < 2 且 rng() < 0.3 × tension / 50 → 在 warning 事件中同样抽 1 条
晨报 = 当天抽到的资讯 + 机会 + 预警（顺序固定）
```

- 节日新闻按日历触发：第 4 周第 1 天情人节 → 比熊 `m = 1.5`；第 8 周第 1 天春节 → 田园犬 `m = 1.4`（`cfg:balance.calendar`）。持续 7 天。
- 抽到的事件进入冷却 `cooldownDays`。

**访客队列（每天早晨生成）**

```
顺序 = 顺延的旧访客 → 周结算生成的访客 → 今天的面试者（0 或 1 位，按 3.8 判定）→ 今天抽到的带 options 的机会 / 预警事件
每天最多 3 位 when=morning 的访客（cfg:ui.maxVisitors）；第 4 位起顺延到第二天
前两类已占满 3 位时，当天不做面试判定（不调用 rng，3.8）
面试者永不顺延：它要么当天上门，要么当天不生成
顺延的事件访客若已过期（expiresDay < 今天）：按 default 结算，账本 notes 记一笔，不再上门
```

### 3.11 新闻乘数

```
每个品种一条 { m, holdDaysLeft }，默认 { 1, 0 }
新闻触发：m = clamp(新闻值, 0.4, 2.0)；holdDaysLeft = 持续天数；同品种新新闻直接覆盖
每天早晨：holdDaysLeft = max(0, holdDaysLeft − 1)
周结算第 4 步：holdDaysLeft == 0 的品种 m = 1 + (m − 1) × 0.7（cfg:balance.newsDecay = 0.3），|m − 1| < 0.02 时 m = 1
退烧：m ≥ 1.5 的品种回落开始时，50% 概率追加一条"热潮退烧"新闻（该品种 m = 0.7，持续 14 天）
比熊特点：节日新闻对比熊生效时 m = 1 + (新闻值 − 1) × 2
```

**新闻表**（`config/news.json`；标题均为虚构）

| id | 标题 | 影响 | m | 持续天数 | weight |
|---|---|---|---|---|---|
| `NEWS_ROYAL` | 某国女王的短腿爱犬 | corgi | 1.5 | 21 | 8 |
| `NEWS_MEME` | "狗头保命"表情包刷屏 | shiba | 1.5 | 14 | 10 |
| `NEWS_GUIDE` | 导盲犬陪主人考上大学 | golden | 1.3 | 14 | 10 |
| `NEWS_IQ` | 《狗狗智商排行榜》刷屏 | teddy | 1.3 | 14 | 10 |
| `NEWS_RACE` | 腊肠犬短腿赛跑大赛爆火 | dachs_long + dachs_short | 1.6 | 14 | 8 |
| `NEWS_LIMIT` | 某市发布大型犬限养令 | golden | 0.7 | 21 | 6 |
| `NEWS_PARADE` | 某市小型犬上街游行抗议 | small（全部小型犬） | 0.6 | 21 | 5 |
| `NEWS_FIGHT` | 两个品种的狗为争地盘大打出手 | random2（随机 2 个品种） | 0.4 | 7 | 4 |
| `NEWS_VALENTINE` | 情人节 | bichon | 1.5 | 7 | 0（日历触发） |
| `NEWS_SPRING` | 春节"旺旺年" | tianyuan | 1.4 | 7 | 0（日历触发） |
| `NEWS_COOLDOWN` | 跟风养宠弃养潮调查 | lastHot（上一个爆红品种） | 0.7 | 14 | 0（退烧触发） |

### 3.12 事件

**事件配置**（`config/events.json`，格式见 4.4）
- `tag`：`info`（📰，只上报纸）/ `opportunity`（💡）/ `warning`（⚠️）。
- 带 `options` 的事件**必须**写 `visitor`（谁来柜台说）；**必须**有且只有 1 个 `isDefault` 选项。
- `delayDays`：效果在 N 天后的早晨生效；事件访客的 `expiresDay = 出现日 + delayDays`（无 delay 时为出现当天）。

**6 种效果类型（只允许这 6 种）**

| `type` | 参数 | 作用 |
|---|---|---|
| `trafficMul` | `value`、`days` | 日客流乘数（同类相乘） |
| `demandMul` | `drink` 或 `"hot"` / `"milk"`、`value`、`days` | 点单权重乘数 |
| `breedM` | `breed` / `"small"` / `"random2"` / `"lastHot"`、`value`、`holdDays` | 设置新闻乘数（3.11） |
| `costMul` | `value`、`days`、可选 `drinks` | 饮品成本乘数 |
| `dogStat` | `target`（`all` / `random` / `selected` / `top`）、`stat`（`mood` / `loyalty` / `attr` / `speed`）、`delta` 或 `mul`、可选 `days` | 改狗属性 |
| `gold` | `value` | 一次性加减金币（计入 `today.eventGold`） |

**condition**（只允许这些键，全部为"与"；未知键 `ValidateConfig` 报错）：`weekGte`、`weekLte`、`anyDogLoyaltyLt`、`hasDrink`、`flag`、`notFlag`、`minStaff`。（v2.2 删除 `shopLevel`）

**判定型选项**：`check: { stat: attr | avgStar | shiftAvgStar, gte: N }`，配合 `pass` / `fail` 效果列表；`attr`、`avgStar` 取 `answer.dogId` 指定的狗（选项 `needDog: true`），`shiftAvgStar` 取当天当班狗平均星级。没有选项的事件可以在顶层写 `check` / `pass` / `fail` 和 `notice: { sprite, passKey, failKey }`：在 `delayDays` 那天打烊时判定，并生成一位晚间通报访客（`EVT_CRITIC`）。

**scripted 事件**：配置写 `"scripted": "<名字>"`，在 `internal/core/scripted_<名字>.go` 实现（与 core 同包：scripted 要用 core 的类型，core 又要调用它，分包会循环依赖），接口 `func(s GameState, r *Rng, c *Config) GameState`（传入的 `s` 已是副本）。首版只有 4 个：`jailbreak`、`union`、`romance`、`door_shiba`。

**事件池**（首版 20 条，S10 已补齐；下表 16 条含 `EVT_NONE` + S10 新增 4 条）

| id | 类 | 内容 | 效果 / 选项 |
|---|---|---|---|
| `EVT_HEAT` | info | 高温预警 | 冷萃 demandMul 1.4、热饮 0.8，3 天 |
| `EVT_SNOW` | info | 初雪 | trafficMul 1.25，1 天 |
| `EVT_EXAM` | info | 考试周 | 美式 demandMul 2.0，5 天 |
| `EVT_BEAN_PRICE` | warning | 咖啡豆要涨价（豆商鼹鼠） | 默认：3 天后 costMul 1.2，14 天；选项「囤豆」−300 金币，不受影响 |
| `EVT_MILK` | warning | 牛奶断供（豆商鼹鼠） | 默认：奶咖 costMul 1.3，3 天；选项「改推美式」美式 demandMul 1.5、奶咖 0.7，3 天【默认】 |
| `EVT_BLOGGER` | opportunity | 探店博主 | 「让 X 接待」check attr ≥ 110：pass trafficMul 1.2 / 7 天，fail 0.9 / 7 天；「不用了」默认无事 |
| `EVT_GROUP` | opportunity | 团购大单 | 「接」gold +800、全员心情 −10；「不接」默认无事 |
| `EVT_CRITIC` | warning | 美食评论家本周暗访 | 3 天后当天 check shiftAvgStar ≥ 2.5：pass trafficMul 1.2 / 14 天；fail 无事（无选项，只上报纸 + 结果通报） |
| `EVT_BIRTHDAY` | opportunity | 狗狗生日 | 「送礼物」−50 金币【默认】、该狗心情 +30 忠诚 +10；「忘了」默认心情 −10 |
| `EVT_POACH` | warning | 有人来挖角（猎头狐狸） | 条件 anyDogLoyaltyLt 40；见 3.8 |
| `EVT_VIRAL` | info | 某员工网上走红 | 随机 1 只狗 attr ×1.5，5 天（柴犬权重 ×2） |
| `EVT_ROMANCE` | info | 办公室恋情 | scripted `romance`：两只狗同班时速度 ×1.15；之后 30% 分手，两只心情 −40 |
| `EVT_NAP` | info | 猫老板打盹被拍上新闻 | trafficMul 1.1，2 天 |
| `EVT_SQUIRREL` | info | 松鼠出没 | 当天全员 speed ×0.8 |
| `EVT_DOOR_SHIBA` | opportunity | 门口的神秘柴犬 | scripted `door_shiba`：连续 7 天出现，第 7 天「给它一碗水」→ 招到隐藏员工"门神"（忠诚 100）；入职按 3.8「事件招人时编制已满的兜底」 |
| `EVT_NONE` | info | 无事件 | 无（只参与资讯抽取） |
| `EVT_SHIFT_TRAINING` | info | 员工轮训开班（S10） | 全员 speed ×1.15，3 天 |
| `EVT_STAFF_MEAL` | info | 员工聚餐（S10） | 全员心情 +8 |
| `EVT_RECRUIT_FAIR` | opportunity | 狗狗招聘会（S10） | 「合办」check `shiftAvgStar ≥ 2`：pass 全员忠诚 +5 / fail 全员心情 −5；「谢绝」默认无事 |
| `EVT_UNION_BONUS` | warning | 工会申请奖金（S10） | 「发奖金」默认：金币 −120、全员心情 +10；「驳回」全员忠诚 −8 |

**越狱狗被认出（v2.7，A263）**：正式流程中若 `ActServe` 的咖啡师是已入职的越狱狗，按 `seed / day / orderIndex / dogID` 的确定性哈希（不消耗 `rng()`）以 `balance.jailbreakSpotChance` 判定被客人认出。命中后：已成交订单保留，当天其余订单只改 `LostLeft`（不回退 `Today.Revenue / Today.Cost / Gold`、不清零 `Sale.Price`）；直接罚款 `balance.jailbreakSpotFine = 150`，扣 `Gold`、记 `Today.EventGold` 与账本备注「罪犯员工被认出，交了一笔罚款。」；声望 `+jailbreakSpotReputation`（负数），挂 `Effect{trafficMul = jailbreakSpotTrafficMul, Days = jailbreakSpotDays}` 影响后续客流；越狱狗当场被带走，新增一位晚间警犬通报访客，越狱链结束（不重复触发原有警犬链）。

**事件链**

| 链 | 入口 | 发展 | 结局（访客选项） |
|---|---|---|---|
| 越狱狗 `jailbreak` | 第 3–6 周，某天早晨面试判定命中（3.8）且未设 `flag.jailbreak_seen` 时，以 8%（`cfg:balance.jailbreakChance`【默认】）概率把当天的面试者换成这位特殊面试者（同样只占当天 1 个面试名额）：品种随机、劳模、会全部已解锁饮品且全 3★、期望工资 × 0.4；录用时设 `jailbreak_hired` 与 `jailbreak_week` | 第 `jailbreak_week + 2..4` 周某天，晨报"警方寻找走失嫌疑犬"，警犬上门 | 包庇（默认：之后 30% 概率被查，罚 500）/ 举报（+300 悬赏，它离开）/ 劝它自首（离开 2 周后回来，忠诚 100；离开期间不占编制，回来时按 3.8「事件招人时编制已满的兜底」）。罚款、悬赏、离开周数均为【默认】。越狱狗被收成名片时**不设** `jailbreak_hired`，链条暂停；之后通过 `inviteCard` 入职时才设 `jailbreak_hired`，`jailbreak_week` = 入职当周；名片被丢弃或作废则链条结束 |
| 狗狗工会 `union` | 裁员不赔，或有狗合同工资 < 期望 × 80%（怒气累积，3.7、3.8） | 怒气每满 50 上一次晨报传单【默认】 | 怒气 ≥ 100 时工会代表上门（3.8） |

### 3.13 开局、经济、危机与结局

**开局**（`CreateGame`）

| 项 | 值 |
|---|---|
| 资金 | 1000（`startGold`） |
| 种子 | 开局页输入整数；留空时界面用当前时间生成（只在 app 层，core 只接收结果） |
| 员工 | 1 只，品种按 `p` 加权、性格与名字按 3.8 规则随机；会浓缩、美式、拿铁，全 1★（泰迪套用品种特点） |
| 名片夹 | 空 |
| 面试 | 第 1 天没有面试者；从第 2 天起每天早晨按 3.8 判定 |
| 第 1 天早晨 | 不显示账本，改为「开业须知」 |

**金币进出**：进账 = 饮品营收、💡 事件奖励；支出 = 工资（周结算）、饮品成本、裁员赔偿、⚠️ 事件损失、事件选项花费。

**经营危机**：周结算后 `gold < 0` → 设 `crisis = {weeksLeft: 2}`，第二天早晨会计猫头鹰上门（唯一选项「确认」）：接下来 14 天营业时长 ×0.75、所有合同工资 ×0.85、每只狗忠诚 −10。之后每次周结算 `weeksLeft − 1`；期间 `gold ≥ 0` 则解除。连续 2 次周结算仍 `gold < 0` → `ended`（结局 `bankrupt`："猫老板回老家了"）。

**正常结局**：第 8 周结算后 → `ended`（结局 `complete`）。结算页数据：8 周总净利、最佳员工（8 周营收最高）、发生过的事件链、是否揭穿过阴险狗。

### 3.14 期望值模式（`RunExpected`，只用于和 Excel 对账）

不掷骰子、不触发随机事件、杯数可为小数。与正常模式的差别**只有**下面这些，其余公式复用 3.5：

```
开局员工       = 夹具的 startDogs（6.2），全员每天上班，不请假，没有心情 / 忠诚 / 投诉
日客流         = expected（不取整）
个人周杯数     = 日客流 × 7 × (0.4 × attr / Σattr + 0.6 / 当班数)；超过 周客流 × 0.4 的部分平摊给未超限的狗（只平摊一轮）
客单价 / 单杯成本 = 已解锁饮品按 orderWeight 加权平均
星级           = 初始星级 + floor(截至上周的个人累计总杯数 / 60)，上限 3；所有饮品同一星级
第 w 周工资    = 用第 w 周的 m 与星级算出的 expectedWage（weeksEmployed = w − 1）；不走合同工资与加薪
新闻 m         = 夹具在第 w 周第 1 天设置，holdDays = 7，本周结算时开始回落
节日新闻       = 由夹具 calendarNews 决定（对账夹具为 false）
饮品解锁       = 夹具的 lockedDrinks 中的饮品始终不解锁（对账夹具为 ["coldbrew"]，与 Excel 一致；v2.2 冷萃改为第 6 周解锁后必须这样，否则 #10 对不上）
```

---

## 4. 数据结构与配置

### 4.1 运行时状态（`internal/core/state.go`）

所有类型都是**纯数据**（无函数字段、无接口、无指针字段），全部导出字段都进 `ToJSON` / `FromJSON`，JSON 键名用小驼峰（struct tag）。修改状态前必须先 `Clone()`（2.5）。

```go
package core

type Breed string   // "teddy" "tianyuan" "bichon" "golden" "corgi" "shiba" "dachs_long" "dachs_short"
type Trait string   // "eq_high" "workhorse" "chill" "fragile" "sly"
type Shown string   // Trait 的全部取值 + "refined" "shrewd"
type Drink string   // "espresso" "americano" "latte" "cappuccino" "mocha" "coldbrew"
type Phase string   // "morning" "open" "evening" "ended"

const DrinkCount = 6
var AllDrinks = [DrinkCount]Drink{"espresso", "americano", "latte", "cappuccino", "mocha", "coldbrew"} // 固定顺序，只读
func DrinkIndex(d Drink) int                                                                            // 0–5

type Mod struct { Source string; Mul float64; DaysLeft int32 }        // 带剩余天数的临时修正

type WeekStat struct { Served int32; Revenue, BoardRevenue float64; ShiftDays int32 }

type Dog struct {
	ID            uint32
	Name          string
	Breed         Breed
	Trait         Trait
	Shown         Shown
	Drinks        []Drink                 // 会做的饮品，按 AllDrinks 顺序
	Stars         [DrinkCount]int32       // 不会做的为 0
	Cups          [DrinkCount]int32
	Mood, Loyalty int32
	ContractWage  float64
	HiredWeek     int32
	OnShift, OnLeave, Investigating bool
	StartsDay     int32                   // 第几天起可以上班（录用 = 次日）
	ComplaintsLog []int32                 // 被投诉的 day
	Week          WeekStat
	AttrMods, SpeedMods []Mod
}

type Applicant struct { Dog Dog; Tell string }               // 只存当天的面试者，最多 1 个（3.8）
type Card struct { Dog Dog; Intent int32; KeptDay int32 }   // Dog 是面试时的完整记录，ID 不变、字段冻结（3.8）

type Visitor struct {
	ID        uint32
	Kind      string                      // applicant / raise / poach / resign / topSeller / union / crisis / event
	Evening   bool
	Mandatory bool
	Sprite    string                      // 立绘 ID（5.6）；狗用 "dog:<breedId>"
	LineKey   string
	Vars      map[string]string           // 台词模板变量（只读取，不遍历）
	DogID     uint32
	EventID   string
	Options   []string                    // 选项文本键
	DefaultOption string
	ExpiresDay int32
	Tell      string
}

type Sale struct {
	Minute int32; DogID uint32; Drink Drink; Price float64
	Lost        string  // "" / noSkill / busy
	Guest       string  // v2.3：guests.json 的 id；默认路径为 ""
	PayMul      float64 // v2.3：客人反馈系数；默认路径为 0（等价 1，不应用）
	FeedbackKey string  // v2.3：lines.json 的反馈模板键；默认路径为 ""
	Assigned    bool    // v2.3：该单是否由玩家 serve 覆盖过
}

type DogDay struct { DogID uint32; Cups int32; Revenue float64 }

type DayReport struct {
	Day, Customers, LostNoSkill, LostBusy int32
	Revenue, Cost, EventGold, Wages, GoldAfter float64     // 净利 = Revenue − Cost + EventGold − Wages
	PerDog   []DogDay                                       // 按 DogID 升序
	Leaves   []uint32
	Notes    []string                                       // 文本模板键
	Timeline []Sale
}

type WeekReport struct {
	Week int32
	Revenue, Cost, Wages, EventGold, Net, GoldEnd float64
	PerDog []DogWeek                                        // 按 DogID 升序
}
type DogWeek struct { DogID uint32; Revenue, Board float64 }

type NewsItem struct { ID, Tag string; Vars map[string]string }
type BreedNews struct { M float64; HoldDaysLeft int32 }
type Effect struct { Type, Target string; Value float64; DaysLeft, StartsDay int32 }

type GameState struct {
	Seed, RngState, NextDogID, NextVisitorID uint32
	Phase     Phase
	Day, Week int32
	Gold      float64
	Dogs       []Dog                                        // len ≤ staffCap(5)，不变式
	Cards      []Card                                       // len ≤ cardCap(5)，不变式；按收下顺序
	Applicants []Applicant                                  // len ≤ 1；只在当天早晨非空
	Visitors   []Visitor                                    // 今天还没答复的访客，按上门顺序
	BreedM     map[Breed]BreedNews                          // 遍历时先 sortedKeys（D-5）
	LastHotBreed Breed                                      // "" = 无
	Tension, UnionRage, WarningsThisWeek, CrisisWeeksLeft int32
	Effects    []Effect
	Cooldowns  map[string]int32
	Today, Yesterday DayReport
	HasYesterday bool
	Newspaper  []NewsItem
	History    []WeekReport
	Flags      map[string]int32
	SeenTells, UsedNames []string
	Ending     string                                       // "" / complete / bankrupt
}
```

- 需要按顺序处理的集合一律用切片；map 只用于按键查找（D-5）。
- **core 只存文本模板键和变量，不存最终显示文本**。
- **v2.7 新增状态字段**：`Dog.CoffeeSkills []CoffeeSkill{ID, Star}`、`Sale.CoffeeID`、`GameState.Menu []string`、`GameState.TVNews []NewsItem`，`Lost` 新增 `left`；`CoffeeSkill` 为纯数据，`Clone` 深拷贝新增切片，旧存档缺字段按零值读入（`version` 仍为 3）。
- **v2.8 新增状态字段**：`Dog.Career []CareerCup{ID, CareerCups, LevelCups, Star}`、`Dog.FatigueHighDays`，以及 `Derived.PoachPenalty`；「每款咖啡各自 ID」记录生涯杯数与成长星级，与默认路径的 `Dog.Cups / Stars` 分开，`Clone` 深拷贝 `Career`。

### 4.2 玩家操作（`internal/core/action.go`）

```go
type ActionType string   // 取值见下表第一列

type Action struct {
	Type           ActionType
	VisitorID      uint32   // answer
	Option         string   // answer
	DogID          uint32   // answer（needDog）/ setShift / investigate / fire
	ApplicantDogID uint32   // hire / keepCard / rejectApplicant
	CardDogID      uint32   // inviteCard / discardCard（按 DogID 定位，不用下标）
	OrderIndex     int32    // serve：today.timeline 的订单下标（v2.3）
	Flag           bool     // setShift：true = 上班；fire：true = 赔偿
}
```

| 操作 | 阶段 | 前置条件（不满足时 `CanDo` 返回的 `Reason.Key`） |
|---|---|---|
| `answer` | morning / evening | 访客存在（`err.no_visitor`）；选项合法（`err.bad_option`）；`needDog` 选项要带 `dogId`（`err.need_dog`） |
| `hire` | morning | 该面试者是今天的访客（`err.not_today`）；有空编制（`err.staff_full`） |
| `keepCard` | morning | 同上；名片夹未满（`err.cards_full`） |
| `rejectApplicant` | morning | 该面试者是今天的访客 |
| `setShift` | morning | 狗存在；请假或调查中的狗不能设为上班（`err.on_leave`）；`startsDay > day` 的狗不能上班（`err.not_started`） |
| `investigate` | morning | 3 个前兆都满足（`err.no_evidence`） |
| `fire` | morning | 狗存在；至少保留 1 只（`err.last_dog`） |
| `inviteCard` | morning | 名片存在（`err.no_card`）；`len(Dogs) < 5`（`err.staff_full`） |
| `discardCard` | morning / open / evening | 名片存在（`err.no_card`） |
| `openShop` | morning | 早晨必答访客已答复（`err.visitors_pending`，变量 `n`）；至少 1 只上班（`err.no_staff`） |
| `serve` | open | 订单下标合法且未被指派（`err.bad_option`）；订单非流失；狗存在、当班且会做该饮品（`err.no_skill`）；阶段不对统一 `err.wrong_phase` |
| `finishDay` | open | — （不指派即等价于自动结算，`AdvanceDay` 依赖此条） |
| `nextDay` | evening | 晚间访客已答复（`err.visitors_pending`） |
| `menuInit` | morning | 正式流程且 `Menu` 为空（初始化默认菜单，A259） |
| `toggleMenu` | morning | 咖啡已解锁、有员工会做；新增时菜单未满（`err.menu_locked / err.menu_skill / err.menu_full`） |
| `offerWage` | morning | 该面试者今天的访客存在、有空编制、开价在 `[offerMinMul, offerMaxMul] × expectedWage` 内（`err.offer_bad`） |
| `report` | morning | 该面试者今天的访客存在（`err.not_today`） |
| `raiseChoice` | morning | 正式流程且该访客是加薪请求访客、`raisePercent` 在 `raisePercentOptions` 中（A269） |

阶段不对时统一返回 `err.wrong_phase`。

### 4.3 配置文件（`config/`）

| 文件 | 来源 | 内容 |
|---|---|---|
| `balance.json` | 手写（数值照抄第 3 节） | 全部全局参数，键名见第 3 节的 `cfg:balance.xxx` |
| `breeds.json` | 手写 | 3.3 品种表 |
| `traits.json` | 手写 | 3.3 性格表 |
| `drinks.json` | 手写 | 3.4 饮品表（经典 6 款，默认路径不变） |
| `coffees.json` | 手写（v2.7） | 3.4 菜单咖啡表（56 款 + tier / 季节 tag / 图标） |
| `seasons.json` | 手写（v2.7） | 四季与 `hotTags / demandMul / trafficMul` |
| `guests.json` | 手写（v2.3 / S7b） | 3.6 客人类型表：`id / nameKey / tag / weight / payMulByStar / feedbackKeys`，数值与文案键全在配置 |
| `news.json` | 手写 | 3.11 新闻表 |
| `events.json` | 手写 | 3.12 事件（格式 4.4） |
| `tells.json` | 手写 | 3.9 线索 |
| `lines.json` | 手写 | **全部显示文本**：界面文字、台词、晨报标题、错误原因。`key → 文本`，变量写 `{name}` |
| `ui.json` | 手写 | 5.2 布局坐标、5.7 动画时长、`maxVisitors`、`effWarn`、打字速度等 |
| `names.json` | **生成**（`xlsx/name.xlsx` → `resource/name.xml` → `tools/names.py`），不手改 | 名字池；去空格、去重（打印警告）；每个名字 ≤ 3 个字，否则报错；至少 40 个 |

- v2.6 新增正式流程配置键：`balance.orderWeightsLive` / `liveOrderWeightsEnabled` / `liveOrderWeights`、`balance.coffeePerfectAnimMin` 与 `ui.anim.perfectMs`（A251–A254）。
- `xlsx/datasimulation.xlsx` 是 6.2 对账数据的来源；`xlsx/trait_weights.xlsx` 当前不被读取。
- `resource/` 与 `config/` 都进版本库，保证克隆后直接能构建。
- 启动时（以及测试中）调用 `ValidateConfig`，必须返回空列表（#20）。

### 4.4 事件 JSON 格式

```json
{
  "id": "EVT_BEAN_PRICE", "tag": "warning", "titleKey": "news.bean_price",
  "condition": { "weekGte": 2 }, "weight": 10, "cooldownDays": 28, "delayDays": 3,
  "visitor": { "sprite": "npc_mole_bean", "lineKey": "visit.bean_price" },
  "default": [ { "type": "costMul", "value": 1.2, "days": 14 } ],
  "options": [
    { "labelKey": "opt.stock_beans", "cost": 300, "effects": [] },
    { "labelKey": "opt.decline", "isDefault": true }
  ]
}
```

判定型选项：

```json
{ "labelKey": "opt.let_dog_host", "needDog": true,
  "check": { "stat": "attr", "gte": 110 },
  "pass": [ { "type": "trafficMul", "value": 1.2, "days": 7 } ],
  "fail": [ { "type": "trafficMul", "value": 0.9, "days": 7 } ] }
```

`ValidateConfig` 至少检查：未知 `type` / condition 键；带 `options` 却没有 `visitor`；`isDefault` 不是恰好 1 个；引用的文本键在 `lines.json` 中不存在；`scripted` 名字不在 4 个之内。

### 4.5 存档格式

```json
{ "version": 3, "game": { ...ToJSON(GameState)... }, "ui": { "ledgerSeenDay": 12, "newsSeenDay": 12, "grain": true } }
```

- 由 app 层组装：`game` 来自 `core.ToJSON`，`ui` 是不影响规则的界面状态（账本 / 晨报看过没有、颗粒质感开关）。
- 整个字符串只含 ASCII，长度 < 512KB（#19）。
- `version` 不匹配时丢弃存档、回到开局页，不做迁移。（v2.2 起为 3：删除 `ShopLevel`、`Applicant.ArrivalDay`，`Card` 新增 `KeptDay`）
- **v2.3 起 `version` 仍为 3**：`Sale` 新增的反馈字段在默认路径为零值，`FromJSON` 用普通 `json.Unmarshal`，旧存档缺字段按零值读入（该单视为"未指派 / 无反馈"），不需要迁移，也不废弃已有进度。
- 写存档时机：每次 `Apply` 成功后标记为待写，平台层在下一帧写入（`serve` 也是一次 `Apply`）。

---

## 5. 界面规格（像素风，参考《深空当铺》）

> 借鉴：柜台第一视角、访客逐个走到柜台、早晨的结算表和报纸、对照手册识别。
> 不借鉴：赛博朋克冷色调、讨价还价、进货鉴定。
> **所有绘制都由 Go 写进 480×270 帧缓冲**，平台层不画任何东西。

### 5.1 画面、缩放与字体

| 项 | 规格 |
|---|---|
| 逻辑分辨率 | 480 × 270，横屏。所有坐标、尺寸单位都是逻辑像素 |
| 缩放 | `scale = max(1, floor(min(安全区宽 / 480, 安全区高 / 270)))`，画面居中放在安全区内，其余填 `#1b1420`。**只允许整数倍**，由 `ww_set_viewport` 计算，结果由 2.6 的 `ww_blit_x` / `ww_blit_y` / `ww_blit_w` / `ww_blit_h` 四个导出返回 |
| 采样 | 平台层放大时只用最近邻（WebGL `NEAREST`；Ebitengine `FilterNearest`） |
| 字体 | 12px 像素中文字体烘焙的 1 位位图。24px 标题 = 12px 字形整数 2 倍放大。数字按 6px 等宽排版 |
| 排版 | 行高 14；对话框一行最多 24 个汉字；超长文本截断加 `…`，**禁止**缩小字号 |

### 5.2 布局（`config/ui.json` 里的坐标，格式 x, y, w, h）

```
┌──────────────────────────── 顶栏 0,0,480,18 ─────────────────────────────┐
│ 柜台场景 0,18,320,172                        │ 员工列表 320,18,160,136   │
│  门口 x=24 → 访客走到柜台中央 x=128（立绘 96×120）│  每行 20 高，最多 6 行     │
│  柜台前景盖住访客下半身，猫爪搭在柜台上         ├───────────────────────────┤
│  面试时简历小卡 220,30,96,130                  │ 今日事项 320,154,160,60   │
├──────────────────────────────────────────────┼───────────────────────────┤
│ 对话框 0,190,320,80                           │ 行动区 320,214,160,56     │
│  名牌 + 3 行台词 + 最多 4 个选项按钮（v2.7）    │  名片夹/手册 + 主按钮      │
└──────────────────────────────────────────────┴───────────────────────────┘
弹窗（账本 / 晨报 / 员工详情 / 名片夹 / 识狗手册 / 设置 / 结算 / 丢弃名片确认）：居中 240×180，背景压暗 50%
```

调试：Windows 按 `F1` 或启动参数 `--show-regions`，每个区域画 1 像素框并标出 `x,y,w,h`。

### 5.3 各区域内容与交互

| 区域 | 显示 | 交互 |
|---|---|---|
| 顶栏 | 「第 X 周 · 周 X（第 N 天）」、阶段（早晨 / 营业中 / 打烊）、金币（变化时滚动）、齿轮 | 齿轮 → 设置：颗粒质感开关、新游戏（二次确认） |
| 柜台场景 | 早晨：当前访客站在柜台前；**营业（v2.3）：当前客人 + 点单饮品 + 玩家指派的狗出品 → 立刻显示反馈与金额**；打烊：画面变暗 | 点击场景无反应 |
| 员工列表 | 标题「员工 n/5」（开局 1/5）；最多 5 行，空位显示虚线框「空位」；每行：16×16 头像、名字（≤ 3 字）、状态（上班薄荷 / 休息灰 / 请假红）、心情条 24×3（< 30 变红）、6 个 8×8 饮品格（不会做 = 灰框；1★ / 2★ / 3★ = 奶油 / 焦糖 / 金） | 早晨点名字 = `setShift` 切换；点头像 = 员工详情（性格（表面）、合同工资、期望工资、忠诚、本周杯数、人效比、投诉数、「调查」「裁员」按钮） |
| 今日事项 | 晨报条目（📰 蓝 / 💡 金 / ⚠️ 红，一行一条，超出截断）+「访客 1/3」 | 点条目 = 重开晨报 |
| 对话框 | 名牌（如「小柴 · 面试」）；台词打字机效果；面试者的小动作单独一行灰字；选项按钮最多 4 个（v2.7）。面试者固定 4 个按钮「录用」「收名片」「请回」「报警」，不可用的置灰，下方一行显示 `CanDo` 原因 | 点对话框 = 立即显示全文；点选项 = `answer` / 面试操作 / 议价 / 报警；没有访客时显示猫老板的一句闲话 |
| 行动区 | 小按钮：名片夹（n/5）、识狗手册；「今日事项」标题栏右侧另有「日历」按钮；主按钮：早晨「开始营业」/ 营业未完成时第一排「指定员工 / 下一单」+ 整行「打烊」/ 处理完全部客人后隐藏前两钮，改为整行「查看账本」+「打烊」/ 打烊「进入下一天」。**v2.3 起删除 ×1 ×2 ×4 与跳过；v2.6 删除「一键自动」** | 主按钮不可点时，下方显示 `CanDo` 返回的原因文本 |
| 简历小卡 | 品种、表面性格、会做的饮品与星级、期望周薪，**标题下方左侧显示 36×36 狗狗证件照**（取立绘 `dog_<breedId>.png` 第 0 帧的头部裁切 `ui.resumePhoto`，品种 / 性格排在照片右侧，A258） | — |
| **逐单订单卡（v2.3）** | 营业阶段当前客人：名牌 / 类型标签 / 要喝的饮品 / 已指派狗与该单金额 / 反馈一行 | 点「指定员工」弹出当班且会做该饮品的狗列表（按 id 升序，复用 A157 的选狗弹窗），选中即 `serve`；不可用的按钮置灰并显示 `CanDo` 原因；点「下一单」推进；全部处理后改为「查看账本」 |
| 今日销售记录（v2.6，`popSales`） | 标题「今日销售记录」；逐单读取 `Today.Timeline`，每页 7 条：序号、制作狗、饮品、好喝分数、金额；已指派单显示分数，默认单显示「未评分」；流失单显示「流失」；底部页码提示 | 「翻页 / 返回」 |
| 营业日历（v2.6，`popCalendar`） | 标题「营业日历」+ 当前周；一周 7 天格子（周几 + 绝对天数，今天薄荷描边、选中金色、有事件右上角红点）；下方显示选中日期详情（最多 6 行）；发薪日显示工资合计 + 员工周薪，周结算 / 节日 / 饮品解锁各自说明 | 点日期选中；「上一周 / 下一周 / 返回」 |
| 菜单（v2.7，`popMenu`） | 顶栏「菜单」按钮；标题「调整菜单」+ 本季 / 热门 tag；每页 7 行显示员工会做且已解锁的咖啡名、价格、tier 与上架状态（已上架金色、禁用灰显） | 点行 = `toggleMenu`；「翻页 / 返回」，仅早晨可改 |
| 合同议价（v2.7，`popOffer`） | 面试时点「录用」；显示期望周薪、当前开价、接受希望档位（避免显示精确概率） | 「减 / 加 / 按此开价 / 返回」 |
| 大电视新闻（v2.7，`popTV`） | 柜台上方 64×32 电视素材（点击命中区），底部叠一行新闻；弹窗显示最多 3 条电视新闻（越狱 / 爆品咖啡 / 当天晨报）与本季 | 「返回」 |
| 昨日账本 | 第 1 页：客人数（流失：没人会做 x / 忙不过来 y）、营收、饮品成本、事件收支、工资（仅发薪日后）、**昨日净利**（24px）、当前金币、每只狗的杯数和营收、请假名单、notes。第 2 页（仅发薪日后）：周报、个人看板（人效比 < 2.0 标红）、排行榜（按 `boardRevenue`） | 「知道了」/ 翻页 |
| 汪汪晨报 | 报头「汪汪晨报 · 第 N 期」、头条（品种新闻优先）、1–2 条小新闻（带标签图标）、署名「主播：鹦鹉喳喳」；无事时头条「今天风平浪静，适合晒太阳」 | 「收起」 |
| 名片夹 | 标题「名片夹 n/5」；最多 5 张，按收下顺序排列；每张：名字、品种、表面性格、技能与星级（与面试时完全相同）、期望工资（按当前人气）、意向度条、收下于第几天，**右上角显示该狗 32×40 证件照**（A255） | 「邀请」（仅早晨可点，不可点时显示 `CanDo` 原因）；「丢弃」（早晨 / 营业 / 打烊都可点，先弹二次确认「丢掉 xx 的名片？丢掉后它不会再来」） |
| 识狗手册 | 阴险、玻璃心各 3 条线索；见过的显示文本，没见过的显示「？？？」 | 翻页 |
| 开局页 | 标题、种子数字键盘（0–9、清除、随机、开始）、「继续游戏」（有存档时） | 不调用系统键盘 |
| 结算页 | 结局标题、8 周总净利、最佳员工、发生过的事件链、是否揭穿阴险狗 | 「再来一局」 |

### 5.4 屏幕流程（app 层，`internal/app/flow.go`）

```
Title ─开始─▶ [Day N 早晨]
  早晨：若 day == 1 → 弹「开业须知」；否则若 ui.ledgerSeenDay < day → 弹「昨日账本」
        → 若 ui.newsSeenDay < day → 弹「汪汪晨报」
        → 逐个展示 visitors（when=morning）：访客走入 → 打字 → 等待选项 → 走出
        → 访客处理完：玩家排班，点「开始营业」
  营业（v2.3 主玩法）：按 today.timeline 逐单呈现今天来的 N 位客人
        → 每位：点单 + 玩家点一只当班的狗制作（serve）→ 立刻显示反馈与该单金额
        → 逐单处理完全部客人（隐藏「指定员工 / 下一单」，显示「查看账本」）→ 点「打烊」→ finishDay
  打烊：逐个展示 visitors（when=evening）→ 点「进入下一天」→ nextDay
  phase == ended → 结算页
```

- 弹窗打开时，下层区域不响应点击。
- **默认 / 自动指派路径的规则在 `openShop` 时已算完**：逐单不指派与直接打烊的 `GameState` 完全相同；只有玩家发 `serve` 的订单会被覆盖（3.6.1）。删除了 20 秒播放与 ×1 / ×2 / ×4 / 跳过；v2.6 起营业界面不再提供「一键自动」。完成全部客人后「查看账本」打开 `popSales`，「日历」按钮打开 `popCalendar`。
- 读档后按 `phase` 和 `ui.*SeenDay` 恢复到对应画面（M-3）；营业阶段当前第几单属于 UI 游标，不进 `GameState`（A149）。

### 5.5 调色板与质感

素材只能用下面 16 色（B-6 检查）。描边统一 1 像素 `#1b1420`；不做抗锯齿、不做渐变。

| 用途 | 色值 | 用途 | 色值 |
|---|---|---|---|
| 描边 / 最深底色 | `#1b1420` | 牛奶白（高光） | `#fff8ec` |
| 深棕紫（面板底） | `#3a2a32` | 薄荷（上班、正向） | `#7fbfa4` |
| 深咖啡 | `#5c3d2e` | 深薄荷 | `#4e8a74` |
| 咖啡 | `#8a5a3c` | 番茄红（⚠️、支出、心情低） | `#e86a5c` |
| 焦糖 | `#c08552` | 金币金（💡、收入、3★） | `#f2c14e` |
| 拿铁 | `#e3b27a` | 晨报蓝（📰） | `#6c8fd1` |
| 奶油（墙面、正文底） | `#f5e6c8` | 灰（休息、禁用） | `#9a8c98` |
| 粉（舌头、腮红） | `#f0a6a0` | 夜色（打烊叠加） | `#2b2440` |

**颗粒质感**（设置里可关闭）：帧缓冲最后叠加一层固定的噪点图（2% 强度，用固定哈希生成，**不用 core 的随机数**）和四角暗角。叠加层不受调色板限制。

> v2.3 / S8 实现口径（A181）：噪点表与暗角表在初始化时用固定整数哈希**预计算一次**，逐帧只读查表、不逐帧变化；叠加像素仍只取 5.5 调色板内的 `Outline`（噪点）与 `Night`（暗角），因此整帧保持 16 色（`screens_test.go` 的断言不变）。`screens.Context.Grain` 控制开关：正式流程取存档 `ui.grain`，8 张静态回归图与测试一律关闭（A142）。噪点强度取 `ui.grainStrength`，暗角半径取 `ui.vignetteRadius`（归一化 0..1，超过该半径的四角区域按固定棋盘加深）。噪点取 `PanelDark`、暗角取 `Night`，并跳过 `Milk` / `Cream` / `Gold` 的亮色文字与按钮像素以保证可读性。

### 5.6 素材清单（`assets_src/`，PNG，透明背景）

| 文件名 | 尺寸 | 帧（横排精灵表） | 数量 | 用途 |
|---|---|---|---|---|
| `bg_cafe.png` | 320×172 | 1 | 1 | 柜台场景背景（墙、窗、门、菜单板、咖啡机） |
| `fg_counter.png` | 320×40 | 1 | 1 | 柜台前景，含收银机 |
| `cat_paws.png` | 64×24 | 2（呼吸） | 1 | 猫老板的爪子 |
| `dog_<breedId>.png` | 96×120 | 4（待机 2 + 说话 2） | 8 | 访客 / 员工立绘（A250：由 64×80 放大） |
| `dog_<breedId>_icon.png` | 16×16 | 1 | 8 | 员工列表头像 |
| `dog_<breedId>_id.png` | 32×40 | 1 | 8 | 旧的狗狗证件照（A255）；自 A258 起简历小卡、开局招聘与名片夹弹窗都改用立绘 `dog_<breedId>.png` 第 0 帧的头部裁切，本素材保留但不再显示 |
| `npc_<id>.png` | 96×120 | 4 | 7 | `mole_bean` 豆商鼹鼠、`fox_hunter` 猎头狐狸、`owl_accountant` 会计猫头鹰、`union_rep` 工会代表、`blogger` 探店博主、`critic` 美食评论家、`police` 警犬（A250：由 64×80 放大） |
| `npc_laowang.png` | 96×120 | 4 | 1 | 商店老板老王（吉娃娃，A250）：只在商店弹窗的名片卡里显示第 0 帧顶部的 96×60 裁切，不作为访客出现 |
| `parrot_zhazha.png` | 32×32 | 2 | 1 | 晨报主播 |
| `patron_01.png`～`patron_20.png` | 96×120 | 2（横排，整图 192×120） | 20 | 营业订单的精细像素半身顾客（A248） |
| `customer_1.png`～`customer_4.png` | 16×24 | 2（走路） | 4 | 缺少近景素材时回退用的小顾客 |
| `drink_<drinkId>.png` | 8×8 | 1 | 6 | 饮品图标 |
| `drink_cat_01.png`～`drink_cat_10.png` | 8×8 | 1 | 10 | 菜单咖啡按品类复用的图标（A264） |
| `tv_news.png` | 64×32 | 1 | 1 | 店内大电视（A264），命中区 `ui.tv` |
| `ui_panel.png` | 24×24（九宫格，边 8） | 1 | 1 | 面板 / 弹窗边框 |
| `ui_button.png` | 24×12 | 3（常态 / 按下 / 禁用） | 1 | 按钮（九宫格） |
| `ui_icons.png` | 8×8 × 12 | 1 | 1 | 金币、心情、星、📰、💡、⚠️、齿轮、名片、手册、垃圾桶（丢弃名片）、锁、箭头 |
| `paper_news.png` / `paper_ledger.png` | 240×180 | 1 | 2 | 晨报、账本底图 |

`tools/packassets`：检查尺寸与帧数；所有非透明像素必须使用 5.5 中 WWA1 可编码的前 15 色（否则报错并列出坐标）；输出 4 位索引图集。**`assets_src/` 为空时输出合法的空图集**（只有头部），运行时全部回退 5.7 占位图，缺素材清单写在 `docs/ASSETS_TODO.md`（A179）。

**`internal/res/atlas.bin` 格式**（v2.3 / A180，小端）：

```
magic     4 字节 ASCII "WWA1"
version   uint16 = 1
count     uint16 = 条目数
每个条目：
  nameLen  uint8
  name     ASCII 名字（不含 .png）
  frameW   uint16   单帧宽
  frameH   uint16   单帧高
  frames   uint16   横排帧数
  dataLen  uint32   = frames × ceil(frameW × frameH / 2)
  data     4 位索引，按帧连续、每帧行优先；两个水平相邻像素打包成 1 字节
           （低 4 位 = 左像素，高 4 位 = 右像素；奇数宽最后一字节高 4 位补 0）
```

在保持 WWA1 格式不变的前提下，索引 `0` = 透明，`1..15` = `Palette[0..14]`；调色板末色 `#2b2440` 不可用 4 位索引表示，正式 PNG 不使用它，仅由渲染层绘制夜色（A247）。九宫格 `ui_panel.png`（边 8）与三态 `ui_button.png` 由 `internal/render` 按帧号切分绘制；按 `(name, frame)` 查询，查不到一律回退占位图。

### 5.7 占位图与动画

**占位图**（`internal/render/placeholder.go`）：素材缺失时自动使用，保证 S6、S7 不等美术。
- 狗：品种色（`breeds.json` 的 `color`）的身体矩形 + 两只耳朵 + 2 个眼点 + 薄荷色围裙。
- NPC：同尺寸，颜色区分，头顶 1 个字（鼹 / 狐 / 鹰 / 工 / 博 / 评 / 警，文字来自 `lines.json`）。
- 背景：奶油墙 + 焦糖墙裙 + 深咖啡门框 + 咖啡色柜台。
- 图标：8×8 色块 + 1 像素描边。

**动画**（只做这 9 种；全部按毫秒计时、逐帧切换，不做插值缓动；时长在 `ui.json`）

| # | 动画 | 规格 |
|---|---|---|
| 1 | 访客进出 | 门口 x=24 → 柜台中央 x=128，2 帧走路，600ms；答复后反向走出 |
| 2 | 说话 | 打字时播放说话 2 帧，每帧 150ms |
| 3 | 打字机 | 30 字/秒；点击立即显示全文 |
| 4 | 营业客人 | **v2.3：按订单逐个上门**（不再按 `timeline.minute / dayMinutes` 映射到 20 秒）；进门 → 报出点单 → 玩家指派 → 反馈 → 离开；流失的客人走到一半转身，头顶 `?` |
| 5 | 出品飘字 | **v2.3：狗头顶 `+该单金额`（金色，挑剔客扣钱时改番茄红）**，向上 8 像素，500ms；同时显示 `lines.json` 的反馈一行 |
| 6 | 金币滚动 | 分 6 步滚到新值（`serve` 覆盖当单金额后同样滚动） |
| 7 | 弹窗落下 | 从上方 4 步落到居中，200ms |
| 8 | 打烊 | `#2b2440` 叠加层透明度 0 → 50%，分 4 步 |
| 9 | 完美饮品（v2.6） | `Sale.CoffeeScore > balance.coffeePerfectAnimMin`（默认 90）时在客人反馈弹窗展示：左侧当单咖啡师 `dog_<breed>.png` 说话 2 帧、饮品图标浮动、四角星光闪烁（4 帧循环，周期 `ui.anim.perfectMs`），右侧显示名字 / 完美咖啡 / 好喝程度与分数 / 小费 / 这一单；缺素材回退占位图 |

> v2.3 / S8 实现口径（A182–A187，只补动画、不改流程 / 规则 / 坐标）：
> - #1 走路 2 帧复用 5.6 狗立绘的待机 2 帧逐帧切换，不新增素材帧；答复后反向走出。
> - #4 按 S7b 的逐单订单卡：每单客人从门口逐帧到柜台，流失单走到一半转身、头顶 `?`。
> - #5 `serve` 后飘该单金额（`Sale.PayMul < 1` 用番茄红，否则金色），`floatPx` 是总位移、分 4 步。
> - #6 `buildView` 记 `GoldFrom → GoldTo` 并预格式化 `goldSteps` 个中间字符串，`Frame` 只按步号取索引；`Init` / 读档不滚动。
> - #7 命中区始终按弹窗最终位置计算，200ms 落下动画期间的偏差可接受。
> - #8 用 `DimStep` 逐帧增加 `Night` 棋盘覆盖率（step 0 无、step 4 为 50%），不做 alpha 混合。
> - 所有计时器、噪点表、精灵表在初始化 / `buildView` 预分配，`Frame` 内 0 堆分配（B-8）。

**营业客人近景（A248）**：使用 `patron_01`～`patron_20`；按游戏种子、日期和日内订单索引稳定地从池中等概率选择，允许重复，不影响订单客群或游戏随机数。同一角色按原动画时长和帧数经过门口、中点到柜台中心 x=160，顶部场景 y 取 `ui.customerPortraitY`（默认 49）；柜台前景和营业猫爪（`ui.openPawsY`，默认 142）画在角色上方。流失客人在中点镜像转身并显示问号，动画结束隐藏。缺少近景时回退小顾客，再不足则显示占位图；静态营业截图使用固定示例。布局命中区不变。

**立绘尺寸与老王名片（A250）**：`dog_<breedId>.png`、`npc_<id>.png` 每帧 96×120（`ui.portraitW` / `ui.portraitH`），4 帧仍是「待机 2 + 说话 2」，说话帧只做整体上下 1 像素浮动，不做口型。访客立绘左上角 y = 柜台底 − 立绘高 − 28（= 42），底部 12 像素被柜台前景盖住，头顶在柜台区域内；x 仍取 `ui.visitorCounterX`（128），近景顾客的中心不随立绘宽度变化。商店弹窗在最后一行文字与按钮之间的空白带里放一张 ui_panel 风格的奶油色名片：左侧是 `npc_laowang` 第 0 帧顶部 96×60 的 1:1 裁切（不缩放），右侧是 `ui.shop.owner`（名字，2 倍字号）与 `ui.shop.ownerRole`（身份）；缺素材时头像回退 NPC 占位图。名片不是命中区，不改变任何行、按钮或命中区；空白带放不下时不画。

### 5.8 文本规则

- `internal/app`、`internal/render`、`cmd/` **禁止出现非 ASCII 字符串字面量**。所有显示文字通过 `lines.json` 的键取得（B-7）。
- 文本模板变量写法 `{name}`，由 app 层替换；数字格式化（取整、千分位）也在 app 层做。
- `tools/bakefont` 收集 `config/*.json` 里出现的全部字符 + `tools/bakefont/charset_extra.txt`（ASCII、数字、常用标点、`…★？`），缺字直接构建失败（B-5）。新增文案后重新构建即可。
- emoji（📰💡⚠️）**不进字体**，用 `ui_icons.png` 里的图标绘制。

### 5.9 触屏可用性

- 可点击元素最小 14×14 逻辑像素；命中判定区域向外扩 2 像素。
- 最小屏幕按 `scale = 2` 设计（如 1334×750 的横屏手机），12px 字在 2 倍下必须清晰可读。
- 不支持多指、长按、滑动手势；只用单击。

> v2.3 / S9 判定口径（A189）：可读性用 `go run ./cmd/sim screenshot` 导出的 **960×540（2 倍最近邻）** 画面目视确认；命中区域用 `internal/app/screens/hits_test.go`（全部命中矩形扩 pad 后 ≥ `minHit`、不越界、同排按钮中心不互相覆盖）与 `internal/app/small_screen_test.go`（`1334×750` scale=2、`2400×1080` 安全区 scale=4 的物理→逻辑换算与真实 `Pointer` 点击）自动检查。**S6 已确认的 8 个 `regions` 与全部坐标不因此调整**；若目视发现问题，须按规格变更同时改 `ui.json`、5.2 与 `TestRegionsMatchSpec52`。

---

## 6. 验收

### 6.1 内核验收用例（`tests/acceptance/`，Go `testing`，S0 写好后锁定）

测试函数名以编号开头，如 `TestA01_TeddyWorkhorseWage`（#01 ↔ `TestA01_…`）。数值比较用相对误差 0.5% 的辅助函数 `approx(t, got, want)`，期望值保留 2 位小数。

| # | 输入 | 期望输出 |
|---|---|---|
| 01 | 泰迪·劳模，m=1，全 1★，在职 0 周 | `expectedWage` = 151.79 |
| 02 | 柴犬·高情商，m=1.5，全 1★ | `expectedWage` = 167.57 |
| 03 | 短毛腊肠·阴险，m=1，全 1★，在职 4 周 | `expectedWage` = 148.50 |
| 04 | 用例 01 的狗全部升到 3★ | `expectedWage` = 197.33 |
| 05 | 当班 Σattr = 334.5，baseTraffic 7.2，trafficMul 1 | 期望日客流 = 8.30 |
| 06 | m = 1.5、持续期已结束，经过 1 次 / 2 次周结算 | 1.35 / 1.245 |
| 07 | 名片 intent 100、该品种 m ≥ 1.3，经过 2 次周结算 | intent = 50 |
| 08 | 当班没有狗会做拿铁，来 1 位点拿铁的客人 | `lostNoSkill` +1，营收不变 |
| 09 | 同一 seed、同一操作序列跑 8 周两次 | 两次 `ToJSON` 完全相同 |
| 10 | `RunExpected(config, 6.2 夹具)` | 每周营收、饮品成本、工资、净利与 6.2 表一致（误差 < 0.5%）；整体净利率 23.9%、工资占比 45.5% |
| 11 | 阴险狗抢功后 | 店里营收与金币不变，`boardRevenue` 变化 |
| 12 | 心情 −50、忠诚 +80 等越界修改 | 截断在 [0, 100] |
| 13 | `open` 阶段发 `hire` | 返回 `err.wrong_phase`，`ToJSON` 与调用前相同 |
| 14 | 任意时刻 `FromJSON(ToJSON(&s))` 后继续跑 7 天 | 与不经过序列化的结果 `ToJSON` 完全相同 |
| 15 | `go run ./tools/checkrules`（验收测试里用 `os/exec` 调用） | 通过（规则见 6.3 的 B-7） |
| 16 | `morning` 还有必答访客时发 `openShop`；`evening` 还有晚间访客时发 `nextDay` | 都返回 `err.visitors_pending`，状态不变；答复完后成功 |
| 17 | 从第 1 天跑到第 7 天 `evening`，发 `nextDay` | 进入第 8 天 `morning`；`yesterday.wages` = 第 1 周 Σ`contractWage`；`gold` 已扣；`history` 多 1 条 |
| 18 | 固定种子 1–20，每天对面试者选"请回"，跑满 56 天 | 第 1 天没有面试者；每天早晨面试者 ≤ 1 位；面试者只在当天出现、次日 `Applicants` 为空；任何一天早晨 `when=morning` 的访客 ≤ 3；在"顺延 + 周结算访客 < 3"的天数里，出现面试者的比例在 0.5 ± 0.05 |
| 19 | 种子 1–20 各跑 8 周（`AdvanceDay`） | 全程不 panic；存档 JSON 全是 ASCII，长度 < 512KB |
| 20 | `ValidateConfig(正式配置)`；再注入一个未知 condition 键 | 前者返回空；后者返回包含该键名的错误 |
| 21 | `CreateGame(seed=任意)` | `len(Dogs) = 1`；`len(Cards) = 0`；`len(Applicants) = 0`；GameState 里没有 `ShopLevel` 字段；`staffCap = cardCap = 5` |
| 22 | 构造：员工 5 只、名片 2 张，当天有面试者 X（阴险，表面 `shrewd`） | `CanDo(hire)` = `err.staff_full`；`keepCard` 成功；新名片的 `Dog` 与 X **逐字段相等**（`reflect.DeepEqual`，含 `ID`、`Trait`、`Shown`、`Stars`、`Tell`）；`len(Cards) = 3` |
| 23 | 构造：员工 5 只、名片 5 张，当天有面试者 | `hire` = `err.staff_full`；`keepCard` = `err.cards_full`，两者状态均不变；`rejectApplicant` 成功；之后 `openShop` 成功 |
| 24 | 构造：员工 4 只，名片里有 X（intent 100）；`inviteCard{CardDogID: X.ID}` | 成功；次日 `Dogs` 里有 `ID = X.ID` 的狗，其 `Name`、`Breed`、`Trait`、`Shown`、`Drinks`、`Stars`、`Tell` 与名片一致；`HiredWeek` = 当周、`StartsDay` = 次日；`len(Cards)` −1；员工满 5 时同一操作返回 `err.staff_full` |
| 25 | 名片 3 张 A、B、C：在 `evening` 丢弃 B；再对 B 发 `discardCard` 和 `inviteCard`；`ended` 阶段发 `discardCard`；另跑种子 1–20 共 56 天（`AdvanceDay`） | 丢弃后剩 A、C 且顺序不变，金币 / 意向度 / 工会怒气不变；再操作 B 返回 `err.no_card`；`ended` 返回 `err.wrong_phase`；全程每天都满足 `len(Dogs) ≤ 5`、`len(Cards) ≤ 5`，B 的名字之后没有再出现在任何面试者身上 |

### 6.2 Excel 对账夹具（`tests/fixtures/excel_8w.json`）

**配置**：`startDogs` = 4 只：泰迪·劳模、田园犬·佛系、柴犬·高情商、短毛腊肠·阴险（表面 `shrewd`）；每只会浓缩、美式、拿铁，全 1★（不套用泰迪特点）；心情 / 忠诚 70 / 60；`hiredWeek = 1`。全员每天上班；开局资金 1000；`baseTraffic = 7.2`；`calendarNews = false`；`lockedDrinks = ["coldbrew"]`；其余取默认。（夹具的 4 只开局狗只用于对账，不受 3.13"开局 1 只"约束，也不经过面试）

**排入的新闻与事件**（该周第 1 天生效，持续 7 天）：第 3 周 柴犬 m = 1.5；第 4 周 trafficMul 0.8；第 5 周 泰迪 m = 0.6；第 6 周 trafficMul 1.25。

**期望输出**（来自 `xlsx/datasimulation.xlsx`）

| 周 | 营收 | 饮品成本 | 工资 | 净利 | 期末资金 |
|---|---|---|---|---|---|
| 1 | 1052.30 | 313.84 | 504.07 | 234.39 | 1234.39 |
| 2 | 1105.63 | 336.00 | 504.07 | 265.57 | 1499.95 |
| 3 | 1242.82 | 377.69 | 534.82 | 330.32 | 1830.27 |
| 4 | 1000.38 | 307.98 | 526.22 | 166.18 | 1996.45 |
| 5 | 1155.31 | 355.68 | 522.10 | 277.54 | 2273.98 |
| 6 | 1500.73 | 462.02 | 559.45 | 479.26 | 2753.24 |
| 7 | 1224.90 | 377.11 | 586.34 | 261.46 | 3014.69 |
| 8 | 1229.82 | 378.62 | 589.27 | 261.94 | 3276.63 |
| 合计 | 9511.90 | 2908.94 | 4326.33 | 2276.63 | — |

对不上时先查三处：星级是否用"截至上周"的累计杯数；阴险狗加薪是否用 `weeksEmployed = w − 1`；40% 上限的超额是否只平摊给未超限的狗。

### 6.3 构建门禁（`go run ./tools/build all` 依次执行，全部可自动检查）

| # | 检查 | 工具 |
|---|---|---|
| B-1 | `gofmt -l .` 为空；`go vet ./...` 无报错；`go test ./...` 全部通过 | Go 工具链 |
| B-2 | wasm 只导入 `wasi_snapshot_preview1` 模块，且全部导入都在 `minigame/wasi_imports.txt` 中；`game.js` 为列表里每一项都提供了桩函数 | `tools/checkwasm imports`（解析 wasm 二进制的 import 段） |
| B-3 | 种子 1–20 各跑 8 周：原生 `core.StateHash` 与 wasm 的 `ww_debug_sim_hash` 逐个相等 | `tools/checkwasm hash`（用 wazero 在同一进程里加载 `build/wwgame.wasm`，先调 `_initialize`） |
| B-4 | `minigame/` 目录总大小 ≤ 3.5MB；只允许 `game.js` / `game.json` / `project.config.json` / `wasi_imports.txt` 四个壳文件加 **唯一一个** `wwgame.wasm.br`（A55），不含未压缩的 `.wasm`、`.map`、`.bak` 和旧版本文件；`project.private.config.json` 允许存在但不计大小 | `tools/checkwasm size` |
| B-5 | 字体覆盖全部配置文本 | `tools/bakefont`（`go generate` 时） |
| B-6 | `assets_src/` 全部素材只用 16 色，尺寸与帧数符合 5.6 | `tools/packassets`（挂在 `internal/res/embed.go` 的 `//go:generate`，**报错即 generate 步骤失败**，`tools/build all` 第一步因此失败；A185） |
| B-7 | 静态规则检查（用 `go/ast` + `go/types`）：`internal/core` 满足 D-1～D-9（禁用的包、`math` 超越函数、`float32`、range 遍历 map、`sort.Slice`、`go` 语句、channel、`panic`、包级可变变量）；除 `detmath.go` 和 `const` 声明外不含 0、1、-1 以外的数字字面量；`internal/render`、`internal/app`、`cmd/` 不含非 ASCII 字符串字面量；`unsafe` 只出现在 `cmd/wwgame-wasm`；第三方依赖只在 2.1 白名单规定的包里使用；`minigame/game.js` ≤ 300 行 | `tools/checkrules` |
| B-8 | 稳定运行时 `app.Frame` 每帧堆分配 ≤ 20 次（`testing.AllocsPerRun`，在早晨、营业、打烊三个画面各测一次） | `internal/app/frame_alloc_test.go` |

### 6.4 人工验收

| # | 内容 |
|---|---|
| M-1 | Windows：`wwgame.exe` 双击运行，从开局玩到第 8 周结算页 |
| M-2 | 微信开发者工具（Windows 版）：导入 `minigame/`，横屏显示，鼠标模拟触摸可玩一天，关闭再打开能读档 |
| M-3 | 读档后回到同一画面（同一天、同一阶段，账本 / 晨报不重复弹出） |
| M-4 | 真机预览（iOS、Android 各 1 台，其中 1 台为 750p 小屏）：画面清晰、按钮点得准、玩完 1 周不卡顿 |
| M-5 | 5.x 界面清单逐条回答是 / 否：① 任意窗口尺寸都是整数倍、不发糊；② 截图与 5.2 布局一致；③ 第 2 天早晨先出账本，数字与前一天一致，第 8 天有周报页；④ 晨报关掉后能从今日事项重开；⑤ 访客没处理完「开始营业」不可点并显示原因；⑥ 面试有简历小卡、小动作灰字，见过的线索在手册点亮；⑦ 员工列表能看到状态、心情、咖啡与星级，请假的狗不能切换；⑧ 营业中「逐单指派 / 不指派」对未指派订单的结果相同（3.6.1），玩家 `serve` 过的订单只改当单；全部处理完后不再显示「指定员工 / 下一单」，可点「查看账本」看今日销售记录；⑨ 晚间访客处理完才能进入下一天；⑩ `internal/app` 里没有规则判断（按钮状态全部来自 `CanDo`） |

### 6.5 数值健康目标（S10 批量模拟的对照标准）

| 指标 | 目标区间 | 说明 |
|---|---|---|
| 周净利率 | 15%–25% | 低于 10% 太苦，高于 35% 没压力 |
| 工资占营收 | 40%–55% | 保证用人始终是最大的成本 |
| 单次坏事损失 | ≤ 2 周净利 | 疼但不致命 |
| 破产率（100 局，玩家全选默认） | < 3% | 配合 3.13 的经营危机 |

---

## 7. AI 开发流程

### 7.1 原则

- **游戏运行时不调用大模型**。规则确定、可复现、要和 Excel 对账；所有文本来自配置模板。
- **生成代码只用一个 AI 编码助手，按阶段推进**。每个阶段开一个新会话，以测试和门禁作为进入下一阶段的条件。**不要**让它一次写完整个游戏，也不需要多个 AI 协作。
- **风险前置**：Go → wasip1 → 微信这条链路风险最高，所以 S1 先打通两个平台的空壳，再写规则。

### 7.2 准备工作（一次性，由人完成）

| # | 事项 |
|---|---|
| 1 | 安装：Go 1.24 或更新版本（go.dev 下载）、Python 3.10+（`pip install openpyxl`，只给 `xlsx2xml.py` 用）、Git、微信开发者工具。**不需要** Visual Studio、CMake、Node.js、emsdk |
| 2 | 新建仓库；把本文档放到 `docs/spec.md`；Excel 放到 `xlsx/`（`name.xlsx`、`datasimulation.xlsx`）；`xlsx2xml.py` 放到 `tools/`；像素字体放到 `fonts/`；可选：放 2–3 张《深空当铺》截图到 `docs/ref/` |
| 3 | 把 7.3 的内容存为仓库根目录的 `AGENTS.md`（工具不自动读取时，每次会话开头手动贴上） |
| 4 | 在微信开发者工具里申请小游戏测试号，记下 AppID（S1 要填进 `project.config.json`） |
| 5 | 每个阶段门禁通过后 `git commit`，出问题可以回退 |

### 7.3 项目规则文件 `AGENTS.md`（全文复制）

```markdown
# 项目规则：喵老板的汪汪咖啡馆（wwgame，Go）

## 身份
你是这个项目的游戏程序。需求唯一来源是 docs/spec.md，优先级见其 0.1 节。
每个阶段只读 0.3 节表格里列出的章节。

## 铁律（违反任意一条视为任务失败）
1. 不修改 tests/acceptance/ 和 tests/fixtures/ 下任何期望值。测试不过就改实现；认为测试错了，停下来说明理由，等我确认。
2. internal/core 遵守 spec 2.7 的确定性规则 D-1～D-9：只用 mulberry32；不用 math 的超越函数（用 detmath）；只用 float64；不 range 遍历 map（先 sortedKeys）；只用稳定排序；不 import time/os/io/fmt/reflect/unsafe/sync/runtime；不写 go 语句和 channel；不 panic；没有包级可变变量。
3. 所有数值来自 config/*.json。internal/core 除 0、1、-1 和 const 声明外不出现数字字面量（detmath.go 除外）。
4. GameState 是纯数据、可完整 JSON 往返；Apply/AdvanceDay 不修改入参，先 Clone 再改，返回新状态。
5. 不实现 spec 1.5"首版不做"里的任何功能（包括贷款、音效、微信开放能力）。
6. 文档没写清楚的地方不要自己发明规则：先在 docs/ASSUMPTIONS.md 追加一条（编号、spec 章节、假设内容、配置键），再按假设实现，数值放进配置。
7. 分层：core 不依赖 render/app/cmd；app 不做规则计算（只用 Derive/CanDo/Apply）；cmd/wwgame 与 minigame/game.js 只做显示帧缓冲、转发输入、读写存档，只调用 spec 2.6 的接口，不绘制任何像素。
8. 像素：一切绘制写进 480×270 帧缓冲，放大只用整数倍 + 最近邻；internal/render、internal/app、cmd/ 不出现非 ASCII 字符串字面量，文字一律来自 config/lines.json。
9. 依赖只用 spec 2.1 的白名单，且只能在规定的包里用；不修改 tools/build 里设定的 GOOS/GOARCH/GOAMD64/-buildmode。
10. minigame/game.js 不超过 300 行，不引入任何 npm 包、适配器或 wasm_exec.js。

## 常用命令
- 全部构建与门禁：go run ./tools/build all
- 只跑测试：go test ./...
- 只出 Windows：go run ./tools/build win；只出微信：go run ./tools/build wasm
- 规则检查：go run ./tools/checkrules

## 工作流程
1. 开始前先列计划：要新建 / 修改的文件、要通过的测试和门禁、你发现的文档不清楚之处。等我回复"开始"再写代码。
2. 每完成一个模块就运行 go test ./...（涉及平台时运行 go run ./tools/build all）。
3. 同一个失败连续修 3 次仍不过：停止，报告失败项、你判断的原因、已尝试的方案。
4. 只做本阶段范围内的事，不顺手重构其他模块。

## 每次结束时的汇报格式
- 改动文件清单
- 运行的命令和结果（测试通过数 / 总数，失败的列名字；门禁逐条 是/否）
- 本阶段新增的假设（ASSUMPTIONS.md 编号）
- 已知问题
```

### 7.4 阶段总览

| 阶段 | 内容 | 门禁（全部满足才进入下一阶段） |
|---|---|---|
| S0 | 仓库骨架、配置文件、**先写全部验收测试** | 能编译；配置一致性测试通过；20 条验收测试都存在且失败（未实现）；你人工核对期望值 |
| S1 | **双平台空壳**：渲染测试图，Windows 窗口 + 微信开发者工具都能显示和点击 | B-1、B-2、B-4、B-5、B-7 通过；M-2 中"显示与点击"部分通过 |
| S2 | 随机数、detmath、派生公式、新闻乘数、开局 | #01–#07、#12 通过 |
| S3 | 状态机、单日营业、周结算、人事（含每日面试、名片、`joinDog`）、访客队列、存档往返 | #08、#09、#11、#13、#14、#16–#19、#22–#25 通过 |
| S4 | 期望值模式、`ww_sim`、跨平台哈希 | #10、B-3 通过 |
| S5 | 事件引擎、晨报、事件访客、scripted、识人线索 | 事件单元测试、#15、#20 通过 |
| S6 | **静态布局**（假数据，截图给你确认） | 8 张截图；你回复"布局确认" |
| S7 | 接上完整一天流程（Windows） | M-1、M-3、M-5、B-8 通过 |
| **S7b** | **主玩法：逐单指派与客人反馈**（新 `serve` / `guests.json` / 订单卡与反馈 / 删倍速与跳过） | **验收 25/25 仍通过、`tests/acceptance` 与 `tests/fixtures` 零改动；B-1、B-3、B-7、B-8；M-5 逐条仍为"是"；`go run ./tools/build all` 全绿** |
| S8 | 正式素材与 8 种动画、颗粒质感（**基于 S7b 的营业画面**） | B-6、B-8 通过；流程不变 |
| **S8-b** | **用人体验与开局招聘（v2.4）**：选择框文字完整、开局产能、每日杯数上限与技能特性、狗的属性面板、T-0 三人应聘选聘、周五发周薪 | **验收 25/25 仍通过、`tests/acceptance`/`tests/fixtures`/`xlsx` 零改动；B-1～B-8 全绿；`go run ./tools/build all` 全绿；M-5 逐条仍为"是"** |
| S9 | 微信小游戏完整适配（安全区、存档、生命周期、包体） | B-2、B-3、B-4 通过；M-2、M-4 通过 |
| S10 | 事件补齐到 20 条、批量模拟调参建议 | `ww_sim batch` 输出统计表 |
| **S10-B** | **逐位面试、指派可视化、客人反馈与小费、声望与老王商店（v2.5）** | **验收 25/25 且 `tests/acceptance` / `tests/fixtures` / `xlsx` 零改动；B-1～B-8 全绿；`go run ./tools/build all` 全绿；M-5 逐条仍为"是"** |

### 7.5 各阶段提示词

每个阶段开新会话，第一条消息固定为：

```
请先阅读 AGENTS.md，以及 docs/spec.md 中 0 节和下面提示词指定的章节。
现在执行阶段 S?（上一阶段已完成并提交；go test ./... 结果：x/x 通过）。
<粘贴下面对应阶段的代码块>
先不要写代码，按 AGENTS.md 工作流程第 1 条列出计划，等我回复"开始"。
```

**S0 · 仓库骨架与验收测试**

```
阅读 spec 第 2.1、2.3、2.4、2.5、3.1、4、6.1、6.2 节。本阶段只搭骨架和写测试，不实现规则。
1. go mod init wwgame（go 1.24）；按 2.3 建目录；暂时只引入标准库。
2. 按 4.3 写 config/ 下全部手写 JSON，数值照抄第 3 节表格；lines.json 先放 4.2 表里的错误原因键和事件文本键；ui.json 放 5.2 坐标。config/embed.go：package config，//go:embed *.json。
3. tools/names（resource/name.xml → config/names.json，规则见 4.3，挂到 //go:generate）；tools/checkrules（6.3 B-7）；tools/build（先实现 all 中的 generate、vet、test、checkrules 四步，其余步骤留 TODO 并打印"未实现"）。tools/xlsx2xml.py 保持原样。
4. internal/core：按 4.1、4.2 写 state.go、action.go；按 2.5 写全部函数签名，函数体返回零值或 Reason{Key: "err.not_implemented"}。
5. tests/acceptance/：把 6.1 的 25 条用例全部写好，函数名 TestA01_xxx … TestA25_xxx；tests/fixtures/excel_8w.json 按 6.2 写。#22–#25 需要"构造状态"的，在 tests/acceptance/helpers_test.go 写 makeState(dogs, cards, applicant) 辅助函数，只拼装 GameState，不调用规则。
6. internal/core/config_test.go：逐项核对 config 与第 3 节表格（品种 8、性格 5、饮品 6、新闻 11 条的每个数值；staffCap = 5、cardCap = 5、applicantChance = 0.5、冷萃 unlockWeek = 6）。
门禁：go build ./... 通过；config_test 通过；25 条验收测试全部存在且失败；go run ./tools/checkrules 通过。
交付时列出每条验收测试的期望值，方便我核对。
```

> S0 结束后**人工核对测试里的期望值**，这是唯一需要你逐行看代码的地方。核对后测试锁定。

**S1 · 双平台空壳（风险前置）**

```
阅读 spec 第 2 节全部、5.1、5.8 节。本阶段不写规则，只打通显示、输入、存档三条通路。
1. internal/render：480×270 RGBA 帧缓冲；画矩形、画 1 像素线、画位图文字。tools/bakefont 用 golang.org/x/image/font/opentype 以 12px 烘焙 fonts/ 下的字体到 internal/res/font.bin（B-5 缺字报错，挂到 //go:generate）。
2. internal/app：实现 2.6 的 Host 接口。测试画面：16 色调色板色条 + 一行中文"喵老板的汪汪咖啡馆"（文字来自 lines.json）+ 手指 / 鼠标位置的十字 + 点击计数（计数写进存档，重启后保留）。
3. cmd/wwgame：Ebitengine 外壳（2.10），整数倍缩放、FilterNearest，鼠标转发，save/save.json 读写。
4. cmd/wwgame-wasm：按 2.6 的表格用 //go:wasmexport 导出全部函数；main 函数留空。
5. minigame/：game.json（横屏）、project.config.json（AppID 先填 touristappid 占位，我稍后换成测试号）、game.js（按 2.9 实现，≤ 300 行，先调用 _initialize 再调用 ww_init）。构建后把实际 WASI 导入列表写进 minigame/wasi_imports.txt，并在 game.js 中为每一项实现桩函数。
6. cmd/sim 的 screenshot 子命令（先支持 title 这一个屏幕）；tools/checkwasm 的 imports、size 两个子命令（B-2、B-4）；tools/build 补齐 win、wasm 两步（含 brotli 压缩）。
门禁：B-1、B-2、B-4、B-5、B-7 通过；给我测试画面的截图；告诉我在微信开发者工具里导入哪个目录、预期看到什么。
```

> 你在微信开发者工具里确认：色条清晰、中文清晰、点哪十字就在哪、关闭重开计数还在。不通过就停在 S1 修，**不要带着平台问题往下做**。

**S2 · 公式**

```
阅读 spec 第 2.5、2.7、3.1–3.5、3.11、3.13（开局部分）节。实现：
1. core/rng.go：mulberry32；Next01、NextInt(n)、WeightedPick（3.6 末尾的统一算法）。
2. core/detmath.go：DetExp、DetLog、DetPow（D-2），单元测试对比已知值，相对误差 < 1e-12。
3. core/derive.go：avgStar、skillCoef、attr、expectedWage、serveTime（3.5）；Derived 结构给界面用。
4. core/news.go：新闻设置、每天 HoldDaysLeft 递减、周结算回落、截断（3.11）；名片意向度周变化（3.8）；心情 / 忠诚截断工具；sortedKeys。
5. CreateGame（3.13 开局：1 只狗、名片夹空、没有面试者、名字去重）；GameState.Clone。
不实现营业、周结算流程、面试和事件。
门禁：#01–#07、#12、#21 通过；之前的门禁仍通过。
```

**S3 · 状态机、营业与结算**

```
阅读 spec 第 2.5、2.7、3.2、3.3–3.10、3.13、4.1、4.2、4.5 节（事件内容 3.12 留到 S5）。实现：
1. core/actions.go：CanDo 与 Apply，按 3.2 阶段表和 4.2 前置条件校验，错误返回 Reason，不改状态。
2. core/day.go：早晨步骤①–⑥、openShop（3.6 逐客分配并入账、写 Timeline）、finishDay、晚间访客。
3. core/week.go：周结算 10 步，每步一个函数，函数名带步骤号（step01PayWages …）。
4. core/visitors.go：访客队列（3.10）：每日上限 3、事件访客顺延与过期、Mandatory 校验；面试判定（3.8：第 2 天起、每天最多 1 位、队列已满时不调用 rng、不顺延）。
5. core/staff.go：人事全部规则（3.8）。硬性要求：
   a. 只有一个入职函数 joinDog；hire、inviteCard、事件招人都调用它，不得另写入职逻辑。
   b. 名片存面试者的完整 Dog，inviteCard / discardCard 按 CardDogID 查找，不用下标。
   c. staffCap、cardCap 只从 config 读；len(Dogs) ≤ 5、len(Cards) ≤ 5 在 Apply 末尾用 debugAssertInvariants 检查（仅测试构建启用）。
   d. 事件招人编制已满时按 3.8 的兜底：转名片 → 再满则离开。
   阴险狗与玻璃心（3.9）、危机与结局（3.13）。
6. AdvanceDay、core/serialize.go（ToJSON 全 ASCII、FromJSON）、StateHash。
晨报本阶段返回空列表；事件访客留到 S5。
门禁：#08、#09、#11、#13、#14、#16–#19、#22–#25 通过；另写 internal/core/week_test.go，至少覆盖：裁员不赔怒气 +40；危机后连续 2 次周结算为负进入 ended；工会硬扛 3 天客流为 0。
```

**S4 · 期望值模式与跨平台哈希**

```
阅读 spec 第 3.14、6.2、6.3（B-3）节。实现：
1. RunExpected：严格按 3.14 的差异计算，其余公式复用 derive.go，不另写一套。
2. cmd/sim：expected --fixture <json>；random --seed N --weeks W；hash --seed N --weeks W（输出 16 位十六进制）；batch 先留空。expected 打印每周营收 / 成本 / 工资 / 净利 / 净利率 / 工资占比 / 期末资金表。
3. app.DebugSimHash 与 wasm 导出 ww_debug_sim_hash；tools/checkwasm hash：用 wazero 加载 build/wwgame.wasm（先调 _initialize），对种子 1–20 与原生 core.StateHash 比较，不一致时打印第一个不同的种子和第几天开始不同。tools/build all 加入这一步。
门禁：#10 通过；B-3 通过。对账不上时先按 6.2 末尾三处排查，输出逐周差异表，不要改夹具。
```

**S5 · 事件、晨报与识人线索**

```
阅读 spec 第 3.10、3.11、3.12、3.9（线索部分）、4.4 节。实现：
1. core/effects.go：6 种效果，每种一个函数；同类乘数相乘；到期移除；delayDays。
2. core/conditions.go：只支持 3.12 列出的 condition 键。
3. 选项 check / pass / fail；needDog。
4. core/newspaper.go：3.10 的晨报抽取（紧张度、冷却、每周与每天预警上限、节日日历、退烧）；带 options 的事件生成访客进入 S3 的队列。
5. core/scripted_jailbreak.go、scripted_union.go、scripted_romance.go、scripted_door_shiba.go（与 core 同包）。
6. 面试线索抽取与 SeenTells（3.9）；ValidateConfig（4.4 的检查项）。
7. events.json 先放 3.12 已定的 15 条 + EVT_NONE。
门禁：#15、#20 通过；新增 internal/core/events_test.go 覆盖：咖啡豆涨价 3 天后成本 ×1.2；选"囤豆"扣 300 且成本不变；选"请回"按 default；探店博主 pass / fail；固定种子 1000 天里 tension 低时机会更多；固定种子 1000 位阴险面试者中带阴险线索的比例在 55%–65%。之前全部用例仍通过。
```

**S6 · 静态布局（等你确认）**

```
阅读 spec 第 1.2、5.1–5.3、5.5、5.7（占位图）、2.10 节。只做静态画面：用写死的假数据，不接内核、不写交互。
1. internal/app/screens/：title、ledger、newspaper、visitor（含面试者 + 简历小卡 + 小动作灰字 + 3 个选项）、open、evening、handbook、ending 共 8 个画面，坐标严格取自 ui.json（5.2）。
2. 占位图按 5.7（internal/render/placeholder.go）；颜色只用 5.5。
3. 区域框调试开关（--show-regions / F1）。
交付：用 go run ./cmd/sim screenshot 导出 8 张 PNG（再各导一张 --show-regions 版本）放到 build/shots/；一张表格逐个区域列出坐标与 5.2 是否一致。
不要开始做流程，等我回复"布局确认"。
```

> 这是你对画面的把关点。不满意直接说改哪里（例如"对话框选项改竖排""员工列表加忠诚图标"）。**确认后的改动要回写到 spec 5.2 / 5.3 和 ui.json**，避免后续阶段按旧规格做。

**S7 · 一天流程（Windows）**

```
布局已确认，坐标不再改。阅读 spec 第 5.3、5.4、5.9、3.2（阶段表）、4.5 节，把静态画面接到内核。
1. internal/app/flow.go：按 5.4 的屏幕流程；按钮可否点击和原因全部来自 CanDo；数值全部来自 Derive。
2. 即时模式控件：按钮（14×14 最小、命中扩 2 像素）、弹窗、翻页、数字键盘。
3. 营业播放 Today.Timeline（×1 / ×2 / ×4 / 跳过）；动画先只做 5.7 的 #1 访客进出、#3 打字机，其余留到 S8。
4. 存档：4.5 格式，每次 Apply 成功后标记待写；读档按 5.4 恢复画面。
5. internal/app/frame_alloc_test.go（B-8）。
门禁：M-1、M-3、M-5 逐条回答是 / 否；B-8 通过；go test ./... 全部通过。
```

> v2.3 注：本阶段（S7）第 3 条的「×1 / ×2 / ×4 / 跳过」与 20 秒播放已在 **S7b** 删除，见 0.4、3.6.1、5.4。S7 的其余交付保持不变。

**S7b · 主玩法：逐单指派与客人反馈（v2.3）**

```
阅读 spec 1.2–1.5、3.2、3.6（含 3.6.1）、4.1–4.5、5.3、5.4、5.9、6.3（B-1/B-3/B-7/B-8）、6.4（M-5）、AGENTS.md 铁律 1/3/6/7/8。
1. 新增 config/guests.json（3 类客人：普通 / 挑剔 / 富有的傻白甜；weight、payMulByStar、反馈文本键）与 lines.json 文案；同步 Config/ValidateConfig/config_test，数值全进配置，新增汉字重跑 go generate。
2. internal/core/serve.go：ActServe、Action.OrderIndex、Sale 反馈字段、CanDo、Apply.serve；客人类型用 seed+day+orderIndex 的确定性整数哈希按权重抽取，不消耗 rng()；只改指定订单的结果。
   默认路径（ActOpenShop → runBusiness → AdvanceDay → RunExpected）的算法、数值与 RNG 顺序逐位不变，验收 / 对账 / 批量模拟走这条。
3. internal/app + screens：营业画面改为「订单卡 + 选狗列表（复用 A157 弹窗）+ 反馈一行」，删除 ×1/×2/×4/跳过与 20 秒播放，改为「一键自动」「打烊」；playMs/playSpeed 退役，按钮可否点击与原因全部来自 CanDo。
4. 补 core 单测（客人类型 × 星级 → payMul、CanDo 前置、默认路径逐位不变、serve 只差当单）、flow_test、frame_alloc_test（B-8 三画面）。
门禁：tests/acceptance/、tests/fixtures/、xlsx/ 零改动且 25/25 通过；go run ./tools/checkrules 通过；go run ./tools/build all 全绿；M-5 逐条仍为"是"。
```

**S8 · 素材与动画**

```
阅读 spec 第 5.5–5.7 节。只替换素材、补动画和质感，不改流程、规则和坐标；动画按 S7b 的逐单营业画面（5.7 #4 / #5）实现。
1. tools/packassets（B-6，挂到 //go:generate）：assets_src/ 里有的素材替换占位，缺的继续用占位，并在 docs/ASSETS_TODO.md 列出（文件名、尺寸、帧数、用途）。
2. 补齐 5.7 的 8 种动画；颗粒质感与暗角（设置可关）。动画计时器预先分配，不在每帧创建对象。
门禁：B-6、B-8 通过；M-5 仍全部为"是"；go test ./... 全部通过。
```

> 正式像素画可由美术或 AI 制作。本轮经用户确认先由 AI 制作，以现有 Windows 图标和柜台第一视角为风格参考；游戏内最终 PNG 必须在 5.5 / 5.6 的原生像素网格上绘制，不使用抗锯齿、渐变或半透明边缘。

**S8-b · 用人体验与开局招聘（v2.4 规格变更）**

```
阅读 spec 0.3、1.2、1.4、3.2、3.3、3.6（含 3.6.1）、3.8、3.14、4.1、4.2、5.3、5.9、6.1、6.3、6.4（M-5），
以及 AGENTS.md 铁律 1 / 3 / 6 / 7。本阶段实现下列 6 项，一律沿用 S7b 的**双路径范式**（A158）：
新增配置键 / ActionType / 状态字段的默认值必须让 `CreateGame → runBusiness → AdvanceDay → RunExpected`
的算法、数值与 RNG 顺序逐位不变；tests/acceptance、tests/fixtures、xlsx/ 零改动；
新行为只在正式玩家流程（app 开新局 / 玩家操作）生效。

1. 选择框文字完整：screens.button 与弹窗行改走按像素宽的截断（或缩短 lines.json 的 ui.order.* 文案），
   4 个 SpeedRects 按钮（35px / 2 个汉字）不得互相覆盖；不改 8 个 regions、minHit/hitPad 与任何坐标（A188/A189）。
2. 修掉开局"忙不过来"：由第 3 条的每日杯数上限支路解决；capRatio 默认路径、LostBusy 语义与 A169 不变。
3. 每日杯数上限成为技能特性：新增 balance.dailyCupsByStar（1★=3、3★=10，中间按星级插值）与开关，
   开启时 sales.go 的按狗上限改取该值；DogDerived 暴露 DailyCups，员工详情 / 简历卡显示。
   默认关闭时 runBusiness 与 expected.go 的 splitCups 逐位不变。
4. 每只狗的属性面板：员工详情弹窗 / 简历小卡展示品种、表面性格、吸引力、出品速度、平均星级、
   每日杯数上限、合同周薪、期望周薪、心情、忠诚；不改 Dog 结构（#22/#24 的档案比对）。
5. T-0 开局招聘：新局第一天「开始营业」前，随机 3 只狗应聘，弹窗展示每只的基础属性与周薪，
   玩家选聘 1 只（也可不选）；用新 ActionType + 独立候选字段，不塞进 Applicants/Visitors
   （maxApplicants=1 不变式、ui.maxVisitors=3），CreateGame 默认状态与 RNG 消耗不变。
6. 周薪与周五结算：ContractWage 本来就是周薪；新增 balance.paydayWeekday（默认 7 保持不变），
   正式流程设为 5（每周五 = 每周第 5 天）发薪，周报 / 清零 / 结局仍在每周第 7 天。

门禁：验收 25/25 且 tests/acceptance、tests/fixtures 零改动；B-1～B-8 与 go run ./tools/build all 全绿；
M-5 逐条仍为"是"；新配置键同步 Config/ValidateConfig/config_test，新汉字重跑 go generate（B-5）。
实施时把上述规格回写 1.2 / 3.2 / 3.3 / 3.6 / 3.8 / 4.1 / 4.2 / 5.3 与 ASSUMPTIONS.md（从 A196 起）。
```

**S9 · 微信小游戏完整适配**

```
阅读 spec 第 2.6、2.9、5.9、6.3、6.4（M-2、M-4）节。
1. game.js：安全区、pixelRatio、每帧重取 memory.buffer、wx.onHide 存档、WXWebAssembly 不存在时的提示；只加载 .wasm.br。
2. 检查小屏（scale = 2）下的可读性与命中区域，必要时只调 ui.json 的坐标并同步回写 spec 5.2。
3. 跑 go run ./tools/build all，输出 minigame/ 的文件清单与大小。
门禁：B-2、B-3、B-4 通过；告诉我真机预览的步骤，我完成 M-2、M-4 后回复结果。
```

**S10 · 内容补齐与批量模拟**

```
阅读 spec 第 3.10–3.13、6.5 节。本阶段只改 config/ 和 cmd/sim，不改 internal/core（发现 core 的 bug 先报告）。
1. events.json 补齐到 20 条：新增 4 条，主题限定"用人"相关，只用 6 种效果或 check；每条写全 condition / weight / cooldownDays / default / options / visitor，并补 lines.json 文本。
2. ww_sim batch --runs 100：100 个种子、玩家全选默认，输出：破产率、平均周净利率、平均工资占比、各事件触发次数、事件链触发次数、单次坏事最大损失 / 当周净利。
3. 对照 6.5 的健康目标逐项列出不达标项，并给出建议调整的配置键和方向（只建议，不改数值）。
门禁：batch 能跑完并输出统计表；go test ./... 全部通过。
```

**S10-B · 逐位面试、指派可视化与口碑经济（v2.5）**

```
阅读 spec 0.3、1.3、3.6（含 3.6.1）、3.8（含 3.8.1 / 3.8.2）、3.11 / 3.12、
4.1 / 4.2 / 4.5、5.2 / 5.3 / 5.4、6.3、6.4（M-5）、7.4，以及 AGENTS.md 铁律 1 / 3 / 6 / 8。
本阶段是 v2.5 规格变更：沿用 A158 / A196 双路径范式，core 默认路径（验收 / Excel 对账 /
RunExpected / AdvanceDay / B-3）算法、数值与 RNG 顺序逐位不变；新规则只由正式玩家流程或新
Action 支路触发，tests/acceptance、tests/fixtures、xlsx/ 零改动。数值全部进 config/*.json（铁律 3），
新汉字重跑 go generate（B-5），cmd/ 与 app/render 不出现非 ASCII 字面量（铁律 8）。

1. 界面修复（用户 4 张截图）：
   ① T-0 改为「一位一位来面试」：一次只显示一位应聘狗的完整属性词条，再选「录用 / 下一位 / 都不录用」，
      逐位消费 t0CandidateCount 位候选；候选仍一次性确定性生成，CreateGame 默认状态不变。
   ② 营业 4 个订单按钮重排，保证 4 个文案完整可读（可只改 hits.go 内部排版，不动 5.2 的 8 个 regions）。
   ③ 选狗弹窗每只候选显示属性词条、擅长饮品与今日剩余制作次数；次数用尽时按钮置灰并显示 CanDo 原因。
   ④ 员工详情去掉人效比，补今日剩余制作次数与擅长饮品；弹窗最多 9 行的约束不变。
2. 客人反馈与小费：ActServe 后弹反馈（很好喝 / 一般 / 难喝）与对应小费，
   一杯收入 = 咖啡基础价 + 小费（小费归老板）；反馈档位、小费与概率全部由 guests.json 配置，
   用 seed / day / orderIndex 的确定性哈希抽取，不消耗 rng()。
   很好喝按配置概率在次日晨报生成好评事件（反馈文本里可预测）；差评与投诉见第 3 组。
3. 声望与老王商店：新增声望状态与次日客流影响（只用正式流程支路，不改默认客流公式）；
   难喝 + 挑剔客触发投诉并在次日早晨收到差评 → 声望下降 → 次日客人变少。
   狗狗「老王」提供特殊商店（宣传 / 扩编上限等），一次性消费金币，次日大量客人、第三日恢复；
   商品、价格、乘数与持续天数全部进配置。扩编与 3.8「编制固定 5」冲突，只在正式流程支路放宽。
4. 补 core / app / screens 单测与 B-8 画面，重新生成 19 张截图；把 3.8.2 的规格回写实现。
门禁：验收 25/25 且 tests/acceptance、tests/fixtures、xlsx 零改动；go run ./tools/checkrules 通过；
go run ./tools/build all 全绿（B-1～B-8）；M-5 逐条仍为"是"。
```

### 7.6 过程中常用的回复

| 情况 | 回复 |
|---|---|
| 计划没问题 | `可以，开始。每完成一个模块跑一次 go test ./...。` |
| 计划超范围 | `第 X 条不属于本阶段，去掉。` |
| 它问文档没写清楚的地方 | `按你的假设做，记到 ASSUMPTIONS.md，数值放进配置。`（关系到玩法手感的你自己拍板） |
| 它想改验收测试 | `不允许修改 tests/acceptance/，按 AGENTS.md 铁律 1 改实现。` |
| 同一问题修了 3 次 | 让它停下，把报错和它的分析带回来，必要时改 spec |
| 它说做完了 | `运行 go run ./tools/build all，贴出结果，并按 AGENTS.md 的汇报格式总结。` |
| 阶段收尾 | 发 7.7 的自查提示词，然后 `git commit -m "S? 完成"` |
| 界面问题 | 给复现步骤：`第 2 周早晨：收过 1 张名片 → 裁员 → 点名片夹"邀请"→ 没反应` |

### 7.7 出错与自查提示词

```
<测试名或门禁编号> 失败，报错如下：
<粘贴报错>
先不要改代码。请：① 指出 spec 中对应的规则（章节号）；② 说明实现和规则哪里不一致；③ 给出修改方案。我确认后再改。
```

```
请检查本阶段代码是否违反 AGENTS.md 的 10 条铁律，逐条回答"是 / 否"并给出证据（文件名 + 行号）。违反的列出修复方案，先不改。
```

```
请运行 go run ./tools/checkrules 和 go test ./...，并检查 git diff tests/acceptance/ tests/fixtures/ 是否为空，把三项结果贴给我。
```

### 7.8 从旧版仓库迁移

如果仓库里已经按 v1.x（TypeScript）或 v2.0（C++）做过某些阶段，单独开一个会话发：

```
docs/spec.md 已升级到 v2.1：技术栈改为 Go 1.24 + 微信小游戏（wasip1 reactor）/ Windows（Ebitengine），见 spec 第 2 节。这次是规格变更。
先不要写代码。请：
1. 列出可以保留的文件：xlsx/、resource/、tools/xlsx2xml.py、config 下的 JSON 数据（按 spec 4.3 核对字段名）、docs/ASSUMPTIONS.md（逐条核对是否仍然适用）、assets_src/、fonts/。
2. 列出要删除的文件：旧语言的全部源码、构建脚本与依赖清单（package.json / CMakeLists.txt 等）、旧测试（验收用例按 spec 6.1 用 Go 重写，期望值不变）。
3. 列出新旧验收用例的对应关系（#01–#25）。
我确认清单后，从 S0 开始执行；保留的文件不要重写。
```

如果仓库已经是 Go 版（v2.1），只是要同步 **v2.2 的人事规则变更**，单独开一个会话发：

```
docs/spec.md 已从 v2.1 升级到 v2.2，变更只涉及人事规则，清单见 spec 0.4 的 v2.2 一行。这次是规格变更，tests/acceptance/ 中 #18 重写、#21–#25 新增，这 6 条以 spec 6.1 为准，其余用例的期望值不变。
先不要写代码。请按下面的顺序列出影响清单，等我确认：
1. config：staffCap / cardCap 从数组改为整数 5；新增 applicantChance、jailbreakChance；drinks.json 冷萃 unlockWeek = 6；删除 expandCost；tests/fixtures/excel_8w.json 加 lockedDrinks: ["coldbrew"]，RunExpected 按 3.14 读取它（保证 #10 不变）。
2. core 要删除的：ShopLevel、expandShop 及其 Reason 键、condition 键 shopLevel、Applicant.ArrivalDay、周结算第 8 步的面试者生成（改为空函数 step08，保留编号）。
3. core 要新增 / 修改的：每日面试判定（3.8、3.10）；Card 存完整 Dog + KeptDay；inviteCard 改用 CardDogID；新增 discardCard（morning / open / evening）；唯一入职函数 joinDog；事件招人的满员兜底（door_shiba、jailbreak）；存档 version 改为 3。
4. app 要改的：员工列表 n/5 与空位框、名片夹 n/5 与「丢弃」二次确认、面试对话框固定 3 个按钮且置灰显示 CanDo 原因、删除店铺按钮和店铺弹窗。
5. 测试：先写 #18、#21–#25（确认它们在旧实现上失败），再改实现。列出会受影响的已有单元测试。
约束：不改 #18、#21–#25 以外任何验收用例的期望值；不实现 spec 没写的过渡逻辑（旧存档直接丢弃，见 4.5）；改完后 go test ./... 与 go run ./tools/checkrules 全部通过。
```

### 7.9 AI 生成代码的常见失败模式

| 失败模式 | 表现 | 怎么发现 | 怎么防 |
|---|---|---|---|
| 改测试让它通过 | 期望值悄悄变了 | `git diff tests/acceptance/ tests/fixtures/` 不为空 | 铁律 1；S0 后人工核对 |
| 发明规则 | 出现文档里没有的数值或机制 | ASSUMPTIONS.md 为空但代码里有新常数 | 铁律 3、6；B-7 |
| 遍历了 map | 同一种子两次结果不同 | #09；B-7 | D-5；`sortedKeys` |
| 两平台结果不同 | 微信里第 3 周数字和 Windows 不一样 | B-3 | D-1～D-9；铁律 2、9 |
| 用了 `GOOS=js` / `wasm_exec.js` | 微信里报 `document` / `TextEncoder` 未定义 | B-2 | 2.9；S1 先打通 |
| 忘了先调 `_initialize` | wasm 一调用就崩 | S1 冒烟 | 2.9 初始化顺序 |
| wasm 内存增长后画面花屏 | 玩一段时间后画面错乱 | 长时间运行 | 每帧重取 `memory.buffer`（2.9） |
| GC 掉帧 | 营业动画周期性卡顿 | B-8；真机试玩 | 预分配缓冲；每帧分配 ≤ 20 |
| 平台层越权 | game.js 或 cmd/wwgame 里出现绘制或规则判断 | B-7；代码审查 | 铁律 7、10 |
| 规则写进界面 | 按钮自己判断"有没有空编制" | `internal/app` 里出现 `staffCap`、`cardCap`、`len(s.Dogs)`、`len(s.Cards)` 判断 | 一律用 `CanDo` |
| 名片入职变成了"新狗" | 邀请后 ID / 性格 / 星级与名片不一致，或阴险狗邀请后变成劳模 | #22、#24 | 3.8：只走 `joinDog`，名片存完整 `Dog`，按 `CardDogID` 定位 |
| 编制被绕过 | 事件招人后出现第 6 只狗 | #25 的不变式检查 | 3.8「事件招人时编制已满的兜底」 |
| 中文写死在代码里 | 新增文字后缺字 | B-5、B-7 | 铁律 8；5.8 |
| 画面发糊 | 文字边缘发虚 | 改窗口尺寸看边缘 | 整数倍 + 最近邻（5.1） |
| 布局自由发挥 | 员工列表跑到左边 | 截图与 5.2 对比 | S6 先确认布局 |
| 顺手做延后功能 | 出现贷款、音效、分享代码 | 搜 1.5 的关键词 | 铁律 5 |
| 期望值模式另写一套公式 | 对账通过但正常模式算错 | 两套代码重复 | S4 要求复用 derive.go |
| 一个阶段塞太多 | 测试大面积失败 | 单次改动文件 > 15 个 | 严格分阶段，每阶段新会话 |
| 包体超限 | 上传失败或"假成功" | B-4 | 只放 `.wasm.br`；多余 / 旧产物由 `checkwasm size` 检测并让构建失败（不自动删除，A191） |

### 7.10 用量量级

本文档约 4 万字，整篇放入上下文约 4–5 万 token；按 0.3 节只读指定章节，每轮实际读入通常不到一半。规则文件加单阶段提示词约 3 千 token。每个阶段的会话要反复读代码、编译、跑测试，累计消耗通常是文档本身的十几到几十倍，S3、S5、S7 最多。控制方法：每阶段新开会话、只读指定章节、连续 3 次失败就停。实际费用以所用工具的计费为准。

---

## 附录 A：设计背景（非规范内容，AI 实现时可跳过；不得据此实现规则）

### A.1 四个乐趣来源

| 乐趣 | 怎么做到 | 玩家的感受 |
|---|---|---|
| 下注感 | 面试时只能看简历和小动作，部分性格会伪装 | "这只狗到底是宝还是雷？" |
| 追热点 | 晨报让某个品种突然爆红或退烧 | "名片夹里正好有一只柯基！" |
| 因果感 | 坏事一定有前兆：投诉变多、心情下滑、晨报预警 | "我早该看出来的！"——输得服气 |
| 反差萌 | 猫老板 × 狗员工；裁员、罢工都用治愈风格演出 | 笑着心疼，愿意截图分享 |

### A.2 关键数值的由来

- **品种人气 p0**：参考《2025 年中国宠物行业白皮书》的犬种偏好（中华田园犬 23.0%、贵宾 / 泰迪 22.5%，比熊、金毛、博美、柯基各约 10%）换算，并按"咖啡馆颜值经济"调整。
- **饮品价格**：参照国内连锁店（美式约 19–27 元、拿铁 / 卡布约 25–30 元、摩卡约 30 元、冷萃约 50 元），游戏内略压低。
- **工资开根号**：人气翻倍工资只涨约 41%，热门狗"贵但值得"，而不是"贵到用不起"。
- **升星涨薪 15%**：不加这条时，菜单解锁和升星只抬营收不抬工资，模拟中第 6 周起净利率冲到 29%–37%。
- **客流弹性 0.8**：没有这条，人气上涨只会抬高工资，招热门狗永远亏；0.8 让堆人气边际递减（Σattr 翻倍，客流约 ×1.74）。

### A.3 新闻的现实参照（标题全部虚构）

| 新闻 | 现实参照 |
|---|---|
| 王室宠物 | 英国女王的柯基 |
| 表情包走红 | 柴犬 Doge 表情包 |
| 暖心新闻 | 导盲犬多为金毛、拉布拉多 |
| 智商榜热帖 | 贵宾犬常年位列智商榜前列 |
| 腊肠赛跑 | 海外真实存在的腊肠犬赛跑活动 |
| 限养政策 | 多地对大型犬有登记 / 限养要求 |
| 热潮退烧 | 影视作品热播后，斑点狗、哈士奇都出现过弃养潮。用来惩罚"只追热点"，也传递"养宠是终身责任" |

### A.4 数值模拟结论（`xlsx/datasimulation.xlsx`）

前 8 周期望值模型：开局 4 只狗（见 6.2）、资金 1000、基础客流 7.2 人/天，排入柴犬走红、连续阴雨、泰迪负面新闻、初雪。

| 指标 | 目标 | 结果 |
|---|---|---|
| 整体周净利率 | 15%–25% | 23.9%（单周 16.6%–31.9%，8 周中 6 周达标，超标的 2 周都是好事件周） |
| 工资占营收 | 40%–55% | 45.5%（8 周中 7 周达标） |
| 资金 | 不进危机 | 1000 → 3277，最低 1234 |

**待调问题**（S10 批量模拟后再决定）

| 问题 | 现象 | 方向 |
|---|---|---|
| 店里太冷清 | 按现有周薪水平，每天约 8 位客人就能达标 | 工资、成本同比放大约 5 倍，或改成日薪 |
| 冷门狗人效反而最高 | 田园犬人效比 3.3 排第一；泰迪 1.94、阴险腊肠 1.80 低于 2.0 | 指名比例 40% → 55%–60% |

模拟表未覆盖：阴险狗抢功与挑拨、心情与请假、缺饮品流失、品种的饮品加成、出品产能上限、坏事件的一次性损失。

### A.5 原型验证与里程碑

| 信号 | 判定标准（运行前写死，事后不改） |
|---|---|
| ✅ 通过 | ≥ 60% 试玩者自发开第二局；≥ 50% 主动用过 1 次名片夹替换；≥ 50% 能说出 1 个事件的前因后果 |
| ❌ 失败 | 首次遇到阴险狗或危机后，≥ 40% 试玩者表示"不公平 / 想退出" |
| ⚠️ 结论无效 | 美术 / UI 问题被提及比例 > 30%，修好后重测 |
| 🛑 停止 | 迭代 2 轮仍未通过，回到概念层重新审视核心钩子 |

- 每轮只调 ≤ 2 个变量（新闻乘数上限、名片意向度每周衰减）；固定不动：饮品价格、p0、性格系数、工资公式、客流弹性。
- 每轮 ≥ 15 名目标用户，试玩 30 分钟（约玩到第 3–4 周）。
- 观察（不作为通过条件）：晨报重看率、💡 机会接取率、面试时翻识狗手册的比例。

| 里程碑 | 对应阶段 | 通过标准 |
|---|---|---|
| M0 模拟内核 | S0–S5 | 6.1 全部用例 + B-1–B-3 通过 |
| M1 像素原型 | S6–S9（素材可用占位） | 上表"通过" |
| M2 数值原型 | S10 | 6.5 全部落进区间 |
| M3 垂直切片 | 正式美术 + 20 条事件 + 2 条事件链 | 外部试玩推荐意愿 ≥ 70% |

### A.6 风险

| 风险 | 等级 | 应对 | 监控信号 |
|---|---|---|---|
| 模拟经营同质化 | 高 | "招人即下注 + 追热点" | 试玩反馈提到"和别的经营游戏不一样"的比例 |
| 系统太复杂劝退 | 高 | 两个出口原则 + 1.5 的减法 | 首局 30 分钟内流失率 |
| 负面性格让人不爽 | 中 | 前兆 + 调查揭穿 + 多种应对；阴险狗业绩确实好 | 试玩者能否说出"我是怎么发现它的" |
| 随机性显得不公平 | 中 | 预警提前 1–3 天；紧张度防连续倒霉 | 无视预警后的负面反馈比例 |
| 微信端技术风险 | 中 | S1 先打通双平台；B-2、B-3 自动检查 | S1 能否在 1–2 个会话内通过 |
| iOS 真机不支持 wasm 的 i64 参数互操作 | 中 | Go 的 WASI 导入含 i64 参数；若真机报错，用 Binaryen 的 `wasm-opt --legalize-js-interface` 后处理 wasm（把 i64 拆成两个 i32），**需人确认后再引入该工具** | M-4 的 iOS 真机 |
| Go wasm 包体偏大 | 中 | 只放 `.wasm.br`；core / app 不用 `fmt`；必要时把素材移到分包 | B-4 |
| 小屏手机字太小 | 中 | 5.9 按 scale = 2 设计；M-4 用 750p 机型验收 | 真机试玩反馈 |

### A.7 商业模式（待定）

- 原定 PC 买断制；改为微信小游戏后，常见变现是广告或道具内购。**带内购需要游戏版号**，首版不接任何变现（1.5）。
- 原则不变：只卖外观 / 装饰，**不卖影响数值的内容**；如有概率性内容须公示概率。
- 文案统一传递"领养代替购买、养宠是终身责任"。

### A.8 删减理由（对应 1.5）

| 功能 | 理由 |
|---|---|
| 自由定价 | 和"用人"核心无关，还会让新手卡在算账上 |
| 培训 | "熟能生巧"已经体现成长 |
| 宿舍 | 首版不验证"养成" |
| 品种 20 → 8、性格 8 → 5、饮品 9 → 6 | 社牛与高情商重复；傲娇需要熟客系统；戏精与"网上走红"重复；其余放进内容更新 |
| 熟练度 5★ → 3★ | 3 档足够区分新手和高手 |
| 店铺星级 | 解锁改为按周数，少一套数值 |
| 扩店（v2.2） | 编制固定 5 后扩店只剩"解锁冷萃"，3000 金币换一款 10% 点单权重的饮品不值；"满员 → 收名片 → 等时机替换"本身就是用人决策，不需要再用扩店缓解满员 |
| 传闻标签 | 有趣但增加理解成本，等晨报验证后再加 |
| 指名排队 | 效果与"单狗 40% 上限"重复 |
| 贷款 | 首版危机只保留"缩短营业"，少一套还款规则 |
| 音效 | 首版先验证玩法；也省掉两个平台各一套音频适配 |

---

*本文档为设计草稿，所有数值均为待验证的假设；新闻标题为参照现实规律的虚构内容。微信小游戏相关的接口与限制以官方最新文档为准。*
