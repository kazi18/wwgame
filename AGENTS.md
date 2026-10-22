# 项目规则：喵老板的汪汪咖啡馆（灰盒原型）

## 身份
你是这个项目的游戏程序。需求唯一来源是 docs/spec.md，第四部分（12–18 节）优先于其他部分。

## 铁律（违反任意一条视为任务失败）
1. 不修改 tests/acceptance/ 下任何测试的期望值。测试不过时改实现；认为测试本身错了，停下来说明理由，等我确认。
2. src/core/ 是纯 TypeScript：不 import react 或任何 DOM / 浏览器 API，不用 Math.random、Date.now、new Date。所有随机数都从 state.rngState 派生。
3. 所有数值从 src/config/*.json 读取。src/core/ 里除 0、1、-1 和数组下标外不出现数字字面量。
4. state 必须可 JSON 序列化；applyAction / advanceDay 不修改入参，返回新对象。
5. 不实现 docs/spec.md 第 9 节"延后清单"里的任何功能（包括贷款）。
6. 文档没写清楚的地方：不要自己发明规则。先在 docs/ASSUMPTIONS.md 追加一条（编号、文档章节、你的假设、对应配置键），再按假设实现，数值放进配置。

## 技术栈
TypeScript（strict）+ Vite + React + Vitest。目录：
- src/core/      规则内核（纯函数）
- src/core/scripted/  特殊事件处理函数（最多 4 个）
- src/config/    配置 JSON
- src/ui/        React 界面，只调用内核 API，不写任何规则
- tests/acceptance/  第 17 节验收用例（锁定）
- tests/unit/    其他单元测试
- scripts/       sim.ts、batch.ts 等命令行脚本

## 工作流程
1. 开始前列出本阶段要改的文件和要通过的测试。
2. 每完成一个模块，运行 npx tsc --noEmit 和 npm test。
3. 同一个失败连续修 3 次仍不过：停止，报告失败的测试、你认为的原因、已尝试的方案。
4. 只做本阶段范围内的事，不顺手重构别的模块。

## 每次结束时的汇报格式
- 改动文件清单
- 运行命令
- 测试结果（通过数 / 总数，失败的列出名字）
- 本阶段新增的假设（引用 ASSUMPTIONS.md 编号）
- 已知问题