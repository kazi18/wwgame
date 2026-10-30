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
