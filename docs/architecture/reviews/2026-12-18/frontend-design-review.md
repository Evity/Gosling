# Gosling 工作台前端 · 页面盘点与设计改进建议

- 范围：`web/frontend`（React 18 + TypeScript + Vite，构建产物由 Go 在 `web/frontend/dist` 同源托管）
- 阶段：只做梳理与建议，**未修改任何代码**
- 依据：`src/App.tsx`、`src/navigation.ts`、`src/App.css`、`src/components/*`、`src/pages/**`、`src/api/*`、`src/types/*`、`index.html`、`vite.config.ts`、`eslint.config.js`，以及后端路由 `internal/app/router.go`、`internal/infrastructure/interfaces/rest/{platform,game_catalog,files_handler,supabase_auth,learning_access}.go`
- 说明：本机 `web/frontend/node_modules` 未安装，故未运行 `npm run lint` / `npm run build`；本文所有结论来自静态阅读。

---

## 1. 应用骨架与路由

| 项目 | 现状 |
| --- | --- |
| 路由方案 | 无 react-router。`tab` 由 `window.location.hash` 驱动（`navigation.tabFromHash`、`GamesPage.route`），`App.tsx` 内 `useEffect` 监听 `hashchange` |
| 一级导航 | 10 个 tab：`overview / integrations / commerce / billing / notifications / ai / supabase / files / games / activity`；`#orders` 被兼容映射到 `billing` |
| 二级导航 | 仅 Games 有：`#games/library`、`#games/discover`、`#games/jobs`、`#games/<gameID>` |
| 页面切换 | 条件渲染（`tab === "x" && <Page/>`），无路由层、无代码分割、无滚动位置恢复 |
| 全局数据 | `App.tsx` 串行取 `meta`，再 `Promise.all` 取 `overview/products/orders/runs`，作为 props 下发；`loading` 与 `error` 为全局唯一状态 |
| 本地数据 | Integrations / Supabase / Files / Games 各自 `useState + useEffect` 拉取，互不共享 |
| 刷新语义 | 顶栏「刷新」只重跑 `App.reload()`；`key={reloadRevision}` 仅在「保存/清除 token」时递增，因此 Integrations/Supabase/Files **不会随顶栏刷新而更新** |
| 鉴权 | `/api/v1/platform/meta` 公开；其余路径经 `LearningAccess` 校验 `Bearer <admin token>`；token 存 `sessionStorage`，输入框常驻侧边栏底部 |

---

## 2. 页面清单（含数据来源）

| Tab / hash | 组件 | 主要数据来源 | 核心交互 | 备注 |
| --- | --- | --- | --- | --- |
| `#overview` | `pages/OverviewPage.tsx` | `GET /platform/meta`、`/overview`（+ App 预取的 products/orders/runs） | 只读；错误页带「重试」 | 4 个计数 + 最近运行 + Revenue 两栏 |
| `#integrations` | `pages/IntegrationsPage.tsx` + `pages/ActionDialog.tsx` | `GET /platform/integrations`、`POST /platform/integrations/:provider/run` | 关键词过滤 → 打开 Action 弹窗 → 执行 → 结果进 Activity | 每个卡片最多展示 3 个 action |
| `#commerce` | `pages/CommercePage.tsx` | 共享 products/orders；`POST /platform/products`、`POST /platform/orders`、`POST /platform/orders/:id/demo-pay` | 建商品、建订单、Demo 支付 | 与 Billing 高度重叠 |
| `#billing` | `pages/BillingPage.tsx` | 共享 orders；`GET /platform/webhooks`、`POST /orders/:id/checkout`、`/demo-pay` | 支付状态、Webhook 回执 | 回执只在挂载时取一次 |
| `#notifications` | `pages/NotificationPage.tsx`（经 `UtilityPages.tsx` 以 `UtilityPage` 名导出） | `POST /platform/notifications` | 表单 → 即时结果 | 与 AI 共用同一组件，靠 `tab` 分支 |
| `#ai` | 同上 | `POST /platform/ai/summarize` | 表单 → 即时结果 | 同上 |
| `#supabase` | `pages/SupabasePage.tsx` | `POST /platform/auth/login`、`/auth/logout`、`GET /auth/session`、`POST /integrations/supabase/run` | 登录/注销、三类 action、建记录/传文本 | 内部再持有一份 `meta` 副本 |
| `#files` | `pages/FilesPage.tsx` | `GET/POST /platform/files`、`GET /platform/files/:id`（blob） | 上传（≤8 MiB）、下载 | 成功/失败共用绿色 `notice` |
| `#games` | `pages/GamesPage.tsx` | `/game-catalog/*`：`sources`、`search`、`imports`、`games`、`games/:id`、`fields`(PATCH)、`links`(PUT)、`sync-jobs`、`jobs`、`jobs/:id/cancel` | Library / Discover / Jobs / Detail | 自带 mode 切换，不校验 `meta.allow_live` |
| `#activity` | `pages/ActivityPage.tsx` | 复用 App 已取的 `GET /platform/runs` | 展开运行结果 | 与 Overview 的 `RunList` 是两份实现 |
| Games 二级 | `pages/games/LibraryView.tsx` | `GET /game-catalog/games?mode&query&page` | 搜索、翻页、进详情 | 表单用非受控 `defaultValue` |
| | `pages/games/DiscoverView.tsx` | `sources`、`search`、`imports` | 选来源 → 搜索 → 确认导入 | Steam 需数字 AppID 的前端校验 |
| | `pages/games/GameDetailView.tsx` | `games/:id`、`fields`、`sync-jobs`、`jobs/:id` | 编辑资料、恢复来源、同步（1.5s 轮询）、换来源 | 五段信息平铺 |
| | `pages/games/JobsView.tsx` | `jobs`、`jobs/:id/cancel` | 列表、取消、活跃任务 2s 轮询 | |

---

## 3. 组件盘点

| 组件 | 职责 | 观察 |
| --- | --- | --- |
| `components/ui.tsx` · `Icon` | 字符名 → 手写 SVG path 映射 | 图标语义弱（Integrations=⌘、Supabase=▰、Files=↥），未知名回退成方块 |
| `ui.tsx` · `ModeBadge` | DEMO/LIVE 徽标 | 唯一的模式标识，但各页面出现位置不统一 |
| `ui.tsx` · `Surface` | 卡片容器 + eyebrow + h2 + actions | 全站唯一的版面单元，承载了过多层级职责 |
| `ui.tsx` · `StateMessage` | 加载/错误/空三态合一 | 三者视觉几乎同构；loading 无 `role="status"` |
| `ui.tsx` · `Dialog` | 模态 + Esc + 焦点陷阱 + 遮罩点击关闭 | 实现质量最好的一块；缺 body 滚动锁定与 `aria-labelledby` |
| `components/ExecutionDetails.tsx` | `<details>` 展示运行结果与安全 URL | 仅在 Activity/Supabase/ActionDialog 使用 |
| `pages/games/SourceLinkDialog.tsx` | 搜索并替换/新增来源映射 | 与 DiscoverView 的候选卡片逻辑重复 |
| `components/GameCard.tsx`、`GameForm.tsx`、`PriceModal.tsx` | 旧版游戏 CRUD UI | **未挂载**，仅互相引用 |
| `hooks/useGames.ts`、`api/gameApi.ts`、`types/game.ts` | 旧版 `/api/v1/games` 客户端 | **未挂载**，与 `game-catalog` 通路并存 |

---

## 4. 数据层与 `platformParsers` 影响面

### 4.1 两条通路并存

| 通路 | 入口 | 超时 | 错误类型 | 响应校验 | 使用方 |
| --- | --- | --- | --- | --- | --- |
| Platform | `api/platform.ts`（类型 + 再导出）、`api/platformClient.ts` | 12s | `PlatformError` | 全部经 `platformParsers` 严格解析 | Overview / Commerce / Billing / Notifications / AI / Supabase / Files / Integrations / ActionDialog |
| Game Catalog | `api/gameCatalogApi.ts` | 20s | `CatalogApiError` | 无解析层，直接 `response.json()` 后按接口类型断言 | Games 全部子页 |
| （遗留） | `api/gameApi.ts` | 无 | `ApiError` | 直接 `json()` | 无调用方 |

`gameCatalogApi` 从 `./platform` 取 `getAdminToken`，而 `platform.ts` 又从 `platformClient.ts` 再导出它；当前靠 `import type` 才没有运行时环，耦合方式脆弱。

### 4.2 `platformParsers` 的具体影响

| 解析器 | 严格点 | 失败后果 |
| --- | --- | --- |
| `record` / `requiredText` | 顶层必须是对象；`id`、`mode`、`status`、`started_at` 等缺失即抛 | 抛 `InvalidApiResponse`，被 `request` 包装成 `PlatformError(0, …)`，UI 呈现为「网络请求失败」 |
| `mode` | 只接受 `demo`/`live` | 后端新增模式会直接打断整页 |
| `parseExecution` | `items` 逐项要求 `id` | 任意一条 run 的 item 异常 → **整个 `/runs` 或 `/overview` 失败**，Overview 整页进入错误态 |
| `parseMeta` | `persistence`、`game_storage` 必填 | 与后端 `Meta` 中硬编码的 `json_file` / `memory` 强绑定 |
| `parseOverview` | 四个 `*_count` 必须为安全整数 | 字段漂移 → 首页不可用 |
| `parseOrder`/`parseProduct`/`parseFile`/`parseReceipt`/`parseAuth` | 关键字段必填 | 对应页面整体失败，无局部降级 |

结论：解析层的价值（尽早暴露契约漂移）成立，但**缺少「降级」与「定位」** —— 失败粒度是整页，错误信息不含字段路径与 HTTP 状态，用户与开发者都难以判断是网络问题还是契约问题。它的影响面是 Platform 通路的**全部端点（`platformClient` 约 20 个方法）**，而 Catalog 通路完全不受保护（例如 `GameDetailView` 直接 `game.links.map(...)`，后端若省略 `links` 会白屏，且全站无 ErrorBoundary 兜底）。

---

## 5. 样式与视觉现状

- 单文件 `src/App.css`（869 行）承载全部样式；第 836 行之后是压缩成单行的长规则（`.catalog-card`、`.catalog-card-body` 等），可读性与后续维护成本高。
- 已有一层 CSS 变量（`--ink/--canvas/--panel/--green/...`），但规则中仍大量硬编码色值（`#9db0a7`、`#b7d2c6`、`#34564e`、`#e9f2ed`），变量与字面值混用。
- 圆角出现 4/5/6/7/8/9/10 七种，间距出现 3–34 十余种取值，未收敛成尺度。
- 字号 30/27/26/25/22/17/15/14/13/12/11/10 十二级，其中 10–11px 用于正文辅助信息，偏小。
- `body` 声明 `font-family: Inter, ui-sans-serif, system-ui...`，但 `index.html` 与 CSS 都没有加载 Inter，实际渲染回退到系统字体 —— 字体栈是「名义上」的。
- 两套按钮类并存：`.button/.button-primary/.button-quiet`（主力）与 `.btn/.btn-primary/.btn-danger`（仅旧版 `GameCard`）。`.game-card*`、`.btn*` 随组件一起成为死样式。
- 两套金额格式化（`USD 12.00` 字符串拼接 vs `Intl.NumberFormat`），三套日期格式化（`toLocaleString("zh-CN")`、`toLocaleDateString("zh-CN")`、无 locale 的 `toLocaleDateString()`）。
- 动效只有 `spinner` 与 `.catalog-card:hover` 的 1px 位移；页面切换无过渡；已有 `prefers-reduced-motion` 兜底（这点是对的）。
- 响应式：900px 收窄侧栏；768px 侧栏变成顶部横向滚动导航（10 项），token 区块仍在首屏；420px 再做一轮收窄。
- 无深色模式，无 `prefers-color-scheme`。

---

## 6. 改进建议（按优先级分层）

### P0 · 正确性与可用性硬伤（改动小、影响面大）

**R1 统一语言策略与术语表**
- 现状：导航/标题英文（Overview、Commerce / Orders、Billing），正文中文，按钮中英混排（`Demo pay`、`Open checkout`、`Create record`、`Upload text`、`Stripe test Checkout` 与「保存并刷新」「取消任务」并存）；`USER` 被写成 `builder`，称呼不统一。
- 方向：定一条规则 —— 界面框架（导航、页面标题）保持英文品牌感，**所有操作动词、状态、空态、错误一律中文**；建立 20 条左右的术语表（demo=演示、live=真实、run=运行、execution=执行、offer=报价、source=来源），落到文案常量而非散落在 JSX。
- 影响：`navigation.ts`、全部 `pages/*`、`components/ui.tsx`；纯文案改动，不动接口。

**R2 成功与失败反馈分色分位**
- 现状：`FilesPage` 与 `CommercePage` 的 `message` 同时承载成功与失败，统一渲染为绿色 `.notice`（如「文件加载失败」「创建失败」也是绿色）；`GamesPage` 另有一套右上角 `toast`（3.2s 自动消失）；`BillingPage` 用红色 `.error-text`；四种反馈形态并存。
- 方向：收敛为两种原语 —— 页面级 `InlineNotice(tone: success|warning|danger|info)` 与全局 `Toast(tone)`；失败必须可关闭且不自动消失，成功可自动消失；错误文案紧贴触发的操作。
- 影响：`ui.tsx` 新增 1 个组件，`FilesPage/CommercePage/BillingPage/GamesPage` 各替换 1–2 处；无接口影响。

**R3 修掉「设置」这个不存在的入口**
- 现状：401 时提示「需要管理员令牌，**请在设置中配置**后重试。」，但应用没有「设置」；真实入口是侧边栏底部一个 placeholder 为 `optional` 的密码框。
- 方向：把鉴权做成显式的环境面板（顶栏右侧「环境」按钮 → 弹层展示 Demo/Live 可用性、持久化方式、token 输入与校验结果），401 文案改为指向该按钮。
- 影响：`App.tsx` 侧边栏底部 + 顶栏、`ui.tsx`；与 R12 合并实施。

**R4 状态不能只靠颜色**
- 现状：`RunList` 用 `run-status status-${run.status}` 圆点表示状态，但 CSS 只定义了 `.status-failed`，其余状态（queued/running/succeeded/canceled）都是同一个绿点；`JobsView` 另有 `job-status` 文本标签体系，两处不一致。
- 方向：统一状态词汇表 →「文字标签 + 形状/色」双编码（成功✓/运行中●/排队○/失败!/取消—），`RunList` 与 `JobsView` 共用同一个 `StatusBadge`。
- 影响：`OverviewPage.tsx`、`ActivityPage.tsx`、`JobsView.tsx`、`App.css`（`.run-status/.job-status` 合并）。

**R5 顶栏「刷新」的语义要一致**
- 现状：顶栏刷新只重取 App 级数据，Integrations/Supabase/Files 不更新；这三个页面反而依赖「保存 token」才重挂载。
- 方向：把 `reloadRevision` 提升为「全局数据版本」，顶栏刷新同时递增它并触发各页重新取数；页面内再保留局部刷新按钮（Jobs 已有「刷新状态」）。
- 影响：`App.tsx` 一行逻辑 + 三个页面的 `key` 传递；无接口影响。

**R6 错误不能只在 Overview 出现**
- 现状：全局 `error` 只传给 `OverviewPage`。一旦 `/overview` 失败，Commerce/Billing 仍渲染空列表并显示「暂无商品」「暂无订单」，用户会误判为「没有数据」。
- 方向：把加载态/错误态下沉到每个数据域（meta / commerce / activity 各自的状态），或至少在共享数据缺失时于 Commerce/Billing 顶部呈现同一条可重试错误条。
- 影响：`App.tsx` + `CommercePage/BillingPage`；属于结构性小改，建议与 R21 的数据 hooks 一起做。

**R7 格式化与 Live 门禁统一**
- 现状：金额两种格式化；日期三种；`Commerce/Notification/Supabase/ActionDialog` 都会依据 `meta.allow_live` 禁用 Live，而 `GamesPage` 的模式下拉框**无条件下可选 Live**。
- 方向：抽出 `formatMoney(minor, currency)`、`formatDate(value, style)` 两个工具；Live 门禁统一走一个 `canUseLive(meta)` 判断，Games 的 mode 切换同步禁用并给出原因。
- 影响：`Overview/Commerce/Billing/GameDetailView`、`GamesPage`；对齐后端 `/meta.allow_live`。

### P1 · 信息层级与页面结构

**R8 Games 二级结构要「可定位」**
- 现状：Library/Discover/Jobs 是页面内 tab 条，顶栏面包屑仍写死 `GOSLING / GAMES`；进入详情后 section 信息消失，只能靠页面内「← 返回 Library」；mode（demo/live）只存在组件 state，切换 tab 或刷新即回落到 demo，也无法通过链接分享。
- 方向：面包屑反映真实路径（`Games / Library / 星露谷物语`）；mode 进入 hash 或查询参数（如 `#games/library?mode=demo`）；详情页保留 section 上下文与返回栈。
- 影响：`navigation.ts`、`App.tsx` 顶栏、`GamesPage.tsx` 及三个子视图。

**R9 Overview 的信息密度与可下钻**
- 现状：4 个指标卡片下方都写同一句「来自当前工作区」，信息熵为零；指标不可点击；「最近运行」限 8 条且**不可展开结果**，而 Activity 的同名组件可展开 —— 同一概念两种行为。
- 方向：指标卡改为「数值 + 环比/说明 + 点击跳转对应 tab」；Overview 的 `RunList` 与 Activity 合并为一个组件，通过 `limit` / `expandable` 参数区分，不再维护两份。
- 影响：`OverviewPage.tsx`（删除重复 `RunList`）、`ActivityPage.tsx`、`App.tsx`（跳转回调）。

**R10 详情页从「数据墙」改为「优先级叙事」**
- 现状：`GameDetailView` 依次铺 Ratings / Offers / Players / News / Source provenance 五段，视觉权重相同；Offers 的国家/货币是硬编码三选一并在前端本地过滤，很容易出现「该地区暂无报价」的困惑空态。
- 方向：首屏只保留「身份（封面/名称/开发商/平台）+ 主行动（同步 / 编辑）+ 关键指标（综合评分、最低价、当前玩家）」；其余改为分区折叠或次级 tab；Offers 改为「按来源实际提供的国家/货币」动态生成选项，并在无数据时提示数据来源状态。
- 影响：`GameDetailView.tsx`、`App.css`（`.detail-*`）；Offers 的选项来源需与后端确认 `offers[].country/currency` 是否可枚举。

**R11 Commerce 与 Billing 的职责重叠**
- 现状：两个 tab 都在渲染订单列表 + `Demo pay` 按钮；`#orders` 又被映射到 `billing`；导航里同时存在「Commerce / Orders」与「Billing」，名实不符。
- 方向：Commerce 只管「商品与下单」，Billing 只管「支付状态与 Webhook 回执」，订单行只在 Billing 出现操作按钮；导航重命名为「商店 / 结算」或保留英文但去掉 `/ Orders`。
- 影响：`CommercePage.tsx`、`BillingPage.tsx`、`navigation.ts`。

**R12 侧边栏承载了过多「系统级」内容**
- 现状：品牌 + 10 项导航 + 环境卡片 + token 输入 + 两个按钮全在左侧 244px 内；768px 下变成顶部横滚条，token 区仍在首屏挤占空间。
- 方向：侧栏只留品牌与导航；环境/鉴权收进顶栏右侧的「环境」弹层（与 R3 合并）；移动端改为抽屉式菜单，顶栏只留标题与菜单按钮。
- 影响：`App.tsx`、`App.css`（`.sidebar/.token-label/.env-card` 与 768px 媒体查询）。

**R13 Integrations 卡片的「能力」要完整**
- 现状：`provider.actions.slice(0, 3)` 截断且没有「更多」入口，超过 3 个 action 的连接器能力不可达；`Action.mutating` 字段存在但 UI 未提示；`configuration` 直接渲染英文原值（`not configured`）；只能按关键词过滤，不能按「已配置/未配置」筛。
- 方向：卡片展示全部 action（或 3 + 「查看全部 N 个」展开）；对 `mutating` 加显式标记与二次确认；配置状态做成可点击的筛选 chip。
- 影响：`IntegrationsPage.tsx`、`ActionDialog.tsx`、`App.css`；不改接口。

**R14 移动端信息优先级**
- 现状：768px 下 10 个 tab 横向滚动，无分组；页面 `page-intro` 标题 + 说明 + 日期堆叠，首屏有效内容少。
- 方向：一级导航按「学习模块 / 数据目录 / 系统」分组；移动端标题与说明折叠为一行 + 说明气泡；表格化列表在窄屏改为「键值对卡片」而不是换行压缩。
- 影响：`navigation.ts`（增加分组元数据）、`App.css` 媒体查询、`CommercePage/BillingPage` 的行结构。

### P2 · 视觉语言与品牌

**R15 让字体栈名副其实**
- 现状：声明 Inter 但从未加载，实际是系统字体；工作台因此缺少可辨识的性格。
- 方向：二选一 —— (a) 自托管一套有性格的字体（如展示用 `Fraunces`/`Instrument Serif` 类衬线 + 正文 `IBM Plex Sans`/`Public Sans`），(b) 明确使用系统字体但去掉虚假声明。建议 (a)，并只用于标题与数字，正文仍保持高可读性；数字列用等宽（`tabular-nums`）。
- 影响：`index.html`、`App.css` 的 `body` 与标题规则；需要新增字体资源目录 `web/frontend/public/fonts`（或 `src/assets`），注意与 Go 托管 `/assets` 路径兼容。

**R16 设计 token 收敛与死样式清理**
- 现状：869 行单文件；圆角 7 种、间距十余种、硬编码色值散落；`.game-card*`、`.btn*` 为死样式；836 行后是单行长规则。
- 方向：拆为 `styles/tokens.css`（色/间距/圆角/字号/阴影/动效五组）+ `styles/base.css` + 按域拆分的 `styles/{layout,pages,games}.css`；所有新规则只允许引用 token；删除死样式与 `.btn` 体系。
- 影响：`App.css` 与所有引用类名的地方（类名本身可保持不变，先拆文件、再换 token）；风险中等，建议在图示快照下分两步做。

**R17 图标体系统一**
- 现状：导航图标用字符 ◈⌘□◌✦▰↥◉≡ 混手写 path，语义弱且风格不统一（细线 + 文字符号）。
- 方向：换成一整套线性图标（同一 stroke 宽度、24 网格），按语义映射（Integrations→插头、Supabase→数据库、Files→文件夹、Activity→脉冲），`Icon` 只做名称到 path 的查表，不再回退成方块。
- 影响：`components/ui.tsx`、`navigation.ts`；不改布局。

**R18 三态（加载/空/错误）需要图形与引导**
- 现状：`StateMessage` 三种状态都是一行灰字；空态有时给引导（「请从 Discover 导入」），有时不给（「暂无同步任务」）。
- 方向：每个列表明确「空态三件套」：一句解释 + 一个主行动 + 一个次级链接（去相关 tab）；错误态附「重试 + 复制错误详情」；加载态用骨架屏替代整页 spinner，避免布局跳动。
- 影响：`ui.tsx`、各页面空态文案；工作量集中在文案与 1 个骨架组件。

**R19 加入克制的动效与层级**
- 现状：只有 spinner 与 1px hover；页面切换是硬替换，缺乏「发生了什么」的反馈。
- 方向：只做三处高价值动效 —— 页面进入的 120ms 淡入上移、列表新增项的短暂高亮、弹窗的缩放淡入；全部走 CSS，尊重 `prefers-reduced-motion`（现有兜底可复用）。
- 影响：`App.css` + `Dialog`；不影响逻辑。

**R20 深色模式（可选）**
- 现状：无。
- 方向：因为色值几乎都走变量，补齐一套 `[data-theme="dark"]` 变量即可；侧栏已经是深色，主区转深色后需重新校准 `.mode-badge`、`.notice`、`.config-configured` 的对比度。
- 影响：`tokens.css` + `App.tsx` 主题切换入口；建议排在 R16 之后。

### P3 · 工程化与数据层（支撑后续改版）

**R21 解析层从「整页失败」改为「可定位 + 可降级」**
- 现状：`platformParserPrimitives` 抛出的 `InvalidApiResponse` 被包装成 `PlatformError(0, …)`，丢失字段路径与真实 HTTP 状态；`parseExecution` 中任一 item 异常会导致整个 `/runs` 失败。
- 方向：错误携带 `path` 与 `status`；列表型字段改为「跳过坏项 + 计数」并上报一条聚合告警；`PlatformError(0)` 与真实网络错误在 UI 上区分文案（「响应格式不符：execution.items[2].id」vs「网络不可达」）。
- 影响：`platformParserPrimitives.ts`、`platformParsers.ts`、`platformClient.ts`、`StateMessage` 展示；属于数据层核心改动，回归面覆盖全部 Platform 页面。

**R22 Catalog 通路对齐 Platform 通路的契约策略**
- 现状：`gameCatalogApi` 无解析、直接断言类型；`GameDetailView` 假定 `game.links` 必存在；两条通路超时（12s/20s）与错误类型也不同。
- 方向：为 Catalog 补一层同风格的解析器（或至少为 `links/ratings/offers/players/news/source_states` 提供数组默认值）；统一超时与错误封装；在 `App` 外层加 ErrorBoundary 兜底白屏。
- 影响：`gameCatalogApi.ts`、`types/gameCatalog.ts`、Games 四个子视图、`App.tsx`；需与后端确认哪些字段是可选的。

**R23 数据获取收敛成轻量 hooks**
- 现状：每个页面自造 `loading/error/reload` 三件套，取消（abort）只有 `LibraryView/GamesPage` 用 `active` 标记兜住；`App.reload` 没有并发保护，快速连点刷新可能后发先至。
- 方向：实现 `useResource(fetcher, deps)`（返回 `data/loading/error/refresh`，内置 AbortController 与「只接受最新请求」）；单页内复用，不引入新依赖。
- 影响：全部页面；可与 R6 合并，逐步替换而非一次性重写。

**R24 拆包与死代码清理**
- 现状：10 个页面全部静态 import，首屏加载整站代码；`GameCard/GameForm/PriceModal/useGames/gameApi/types/game` 为孤岛代码；`platformApi.importShopify` 无调用方；`UtilityPages.tsx` 把 `NotificationPage` 改名为 `UtilityPage` 再导出，命名与实现错位。
- 方向：`React.lazy` + `Suspense` 按 tab 拆包（Games 内部再拆）；删除孤岛文件；把 `NotificationPage.tsx` 直接改名为 `UtilityPage.tsx`（或拆成 `AiPage`/`NotificationsPage` 两个薄壳）；未使用的 API 方法要么接入 UI 要么移除。
- 影响：`src/components`、`src/hooks`、`src/api`、`App.tsx`；删除文件属于不可逆操作，需先确认无外部引用（本次已确认仅互相引用）。

**R25 前端测试缺口**
- 现状：`web/frontend` 无测试依赖（`package.json` 只有 build/lint/preview），AGENTS.md 的覆盖率要求对前端无对应实现。
- 方向：加 `vitest` + `@testing-library/react`，先覆盖三块高价值逻辑：`platformParsers`（含坏数据降级）、`navigation.tabFromHash`/`GamesPage.route`、`Dialog` 焦点陷阱；不需要快照海洋。
- 影响：`package.json`、新增测试文件；与 R21 天然配套。

---

## 7. 建议的落地批次（每批可独立验证）

| 批次 | 内容 | 验证方式 |
| --- | --- | --- |
| 1 | R1 R2 R3 R4 R5 R7（文案、反馈、鉴权入口、状态标签、刷新语义、格式化） | `cd web/frontend && npm ci --no-bin-links && npm run lint && npm run build`；逐页点检 |
| 2 | R6 R21 R22 R23（错误粒度、解析层降级、Catalog 契约对齐、数据 hooks）+ ErrorBoundary | 同上；用构造的坏响应手工验证降级与报错定位 |
| 3 | R8 R9 R10 R11 R13（导航定位、Overview、详情叙事、Commerce/Billing 拆分、Integrations 能力） | 同上；核对 `#games/*` 深链可分享、刷新保持 mode |
| 4 | R16 R15 R17 R18 R19（token 化拆文件、字体、图标、三态、动效） | 同上；重点回归 Go 同源托管路径 `/assets` 与 `dist/` 不变 |
| 5 | R12 R14 R20 R24 R25（移动端与环境面板、深色模式、拆包、测试） | 同上；`make frontend-build` 后由 Go 服务访问 `/` 验证 |

约束不变：构建输出仍为 `web/frontend/dist`（`internal/app/router.go` 以 `/assets` + `index.html` 兜底所有非 `/api` GET），因此 hash 路由方案可以继续沿用，无需后端加路由。

---

## 8. 需与后端对齐的契约点（改版前确认）

1. `GET /platform/meta` 的 `persistence`（当前硬编码 `json_file`）与 `game_storage`（硬编码 `memory`）是否会被前端展示为可信状态。
2. 错误信封统一为 `{ code, message }`（`LearningAccess` 与 `writePlatformError` 已如此）—— 前端 R2/R21 的文案映射依赖此结构。
3. `Execution.status` 与 `CatalogJob.status` 的完整取值集合（前端目前是字符串直出 + 局部映射表）。
4. `Order.status` 取值（`pending/paid/...`）与 `checkout_url` 是否可能为空。
5. Catalog 中 `links`、`ratings`、`offers`、`players`、`news`、`source_states` 是否可能缺失（决定 R22 的默认值策略）。
6. `offers[].country/currency` 的可枚举集合（决定 R10 的筛选器是否可动态生成）。
