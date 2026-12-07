# 待补像素素材清单（S8 / spec 5.6）

`assets_src/` 当前只有 `.gitkeep`。按 spec 7.5 S8 的附注，像素画由美术提供，本阶段只交付
`tools/packassets`（B-6）、`internal/res/atlas.bin` 与 8 种动画；**没有素材时全部继续用
`internal/render/placeholder.go` 的占位图**，画面、坐标、流程都不变。

把 PNG 放进 `assets_src/` 后运行 `go generate ./...` 即会自动打包成 `atlas.bin` 并接入渲染，
无需改代码。每个 PNG 必须：透明背景、只使用 5.5 的 16 色、尺寸与横排帧数严格等于下表，
否则 `packassets` 会报错并列出越界像素坐标。

| 文件名模式 | 尺寸 | 帧数 | 数量 | 用途 | 状态 | 当前替代 |
|---|---|---|---|---|---|---|
| `bg_cafe.png` | 320×172 | 1 | 1 | 柜台场景背景（墙、窗、门、菜单板、咖啡机） | 缺 | `PlaceholderBackground` |
| `fg_counter.png` | 320×40 | 1 | 1 | 柜台前景，含收银机与猫爪 | 缺 | `PlaceholderCounter` |
| `cat_paws.png` | 64×24 | 2（呼吸） | 1 | 猫老板的爪子 | 缺 | `PlaceholderCounter` 内色块 |
| `dog_<breedId>.png` | 64×80 | 4（待机 2 + 说话 2） | 8 | 访客 / 员工立绘 | 缺 | `PlaceholderDog`（品种色） |
| `dog_<breedId>_icon.png` | 16×16 | 1 | 8 | 员工列表头像 | 缺 | `PlaceholderIcon` |
| `npc_<id>.png` | 64×80 | 4 | 7 | `mole_bean` / `fox_hunter` / `owl_accountant` / `union_rep` / `blogger` / `critic` / `police` | 缺 | `PlaceholderNPC` + `lines.json` 单字 |
| `parrot_zhazha.png` | 32×32 | 2 | 1 | 晨报主播 | 缺 | `PlaceholderIcon` |
| `customer_<n>.png` | 16×24 | 2（走路） | 4 | 营业时的逐单小客人 | 缺 | `PlaceholderCustomer` |
| `drink_<drinkId>.png` | 8×8 | 1 | 6 | 饮品图标 / 员工星级格 | 缺 | `PlaceholderIcon` |
| `ui_panel.png` | 24×24（九宫格，边 8） | 1 | 1 | 面板 / 弹窗边框 | 缺 | `Context.panel` 纯色 + 描边 |
| `ui_button.png` | 24×12 | 3（常态 / 按下 / 禁用） | 1 | 按钮（九宫格） | 缺 | `Context.button` 纯色 + 描边 |
| `ui_icons.png` | 8×8 × 12 | 1 | 1 | 金币、心情、星、报、灯泡、警告、齿轮、名片、手册、垃圾桶、锁、箭头 | 缺 | `PlaceholderIcon` 色块 |
| `paper_news.png` | 240×180 | 1 | 1 | 晨报底图 | 缺 | `Context.panel` |
| `paper_ledger.png` | 240×180 | 1 | 1 | 账本底图 | 缺 | `Context.panel` |

合计 **13 类 / 42 张**（`paper_news` 与 `paper_ledger` 在 spec 5.6 里算一行、2 个文件）。

## 命名与帧约定

- `<breedId>` 取 `config/breeds.json` 的 8 个 id；`<drinkId>` 取 `config/drinks.json` 的 6 个 id。
- 横排精灵表：第 `k` 帧的像素区间是 `x ∈ [k*frameW, (k+1)*frameW)`。
- 索引 0 = 透明；其余必须是 5.5 的 16 色之一（`#1b1420` … `#2b2440`）。
- 5.7 #1 的走路 2 帧复用 `dog_*.png` 的待机 2 帧；#2 说话 2 帧取后 2 帧（A183）。
- `ui_panel.png` 的边宽固定 8 像素，`ui_button.png` 按 3 个横排帧对应常态 / 按下 / 禁用。
