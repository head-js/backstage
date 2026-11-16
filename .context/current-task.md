# Hub Vault 与 Type 功能实施方案

> updated_by: HBR - GPT-6
> updated_at: 2026-12-17 21:57:57

## 一、目标与范围

仅在 packages/hub 实现局域网文字接收 Type，保留 Vault 并增加常驻侧栏。本文覆盖此前任务方案，以用户最新澄清为准。小程序由另一项目实现，不修改 julai 或其他项目。

流程：启动 hub → Type 右侧展示地址和二维码 → 小程序扫码后 GET /ping → 用户手动发送时 POST /type → 内部接收入口交付 → Type 左侧显示文字。

不增加自动发现、局域网 WebSocket、登录、令牌、心跳、自动重试、幂等、专门的竞态处理、持久化、消息历史、剪贴板或自动输入业务。

## 二、接口契约

新增接口统一返回 application/json; charset=utf-8，不重定向网页、登录或 HTTPS。成功无数据时省略 data 字段，不使用原规范中的 ok 字段：

```json
{"code":0,"message":"ok"}
```

小程序成功判定为 HTTP 200 且 code 为 0。失败使用非 2xx 状态码，返回非零 code 和简明 message，没有有效数据时也省略 data。建议失败 code 与 HTTP 状态码一致：

| 场景 | 状态码 | message |
| --- | --- | --- |
| JSON 无效 | 400 | 请求 JSON 无效 |
| text 缺失、null 或非字符串 | 400 | text 必须是字符串 |
| 请求方法错误 | 405 | 请求方法不支持 |
| 内部接收失败 | 500 | 文字接收失败 |

新增接口的方法错误也返回 JSON，并设置 Allow。内部详情写日志。既有 Vault、版本和 MCP 不纳入本次响应格式迁移。

### GET /ping

固定根路径 /ping，返回 HTTP 200 和成功结构，设置 Cache-Control: no-store。无鉴权、无文字处理和业务副作用，快速响应，匹配小程序 3 秒超时。

### POST /type

```json
{"text":"这里是用户已经合并好的文字"}
```

区分 text 缺失、null 与空字符串；仅校验字符串类型，空字符串有效。不 trim、合并或改写，保留中文、换行、制表符、前后空白。拒绝无效 JSON 及追加第二个 JSON 值的正文。内部入口成功交付后返回 200，失败返回 500；不等待 UI 绘制，匹配小程序 5 秒超时。

## 三、现状与样式规范

hub 使用 React 18.3.1、Vite 6.4.2，尚无路由、Tailwind 和 daisyUI。Vault 在 src/App.jsx，使用 Wails bindings 调用 AddSecret、RemoveKey、ListRecords，每 2 秒刷新。HTTP 在 src-wails/internal/server/server.go，配置在 internal/config/config.go，已有 HUB_HOST、HUB_PORT，默认 127.0.0.1:20080。GetStatus 直接拼接监听地址，需要区分监听 Addr 和展示 BaseURL。

只读参考 /Users/shuaizhexu/lisitede/julai 的 tailwind.config.js、postcss.config.js、package.json、src/App.jsx、src/router/index.jsx、src/layout/AppShell.jsx、src/layout/Sidebar.jsx、src/styles.css。

| 依赖 | 沿用版本 |
| --- | --- |
| react-router-dom | 6.26.2 |
| tailwindcss | 3.4.17 |
| daisyui | 4.4.24 |
| postcss | 8.5.15 |
| autoprefixer | 10.5.0 |

Tailwind 使用 JS 配置，扫描 ./src/**/*.{html,js,jsx,ts,tsx}，theme.extend 为空，daisyui.themes 为 light、dark，plugins 使用 require("daisyui")。PostCSS 使用 tailwindcss、autoprefixer；CSS 添加 @tailwind base、components、utilities。按 hub 模块格式选择兼容的配置文件扩展名。

菜单采用 daisyUI 4 的 menu 和 active，使用 bg-base-100、bg-base-200、border-base-300、text-base-content 等语义类。自定义 CSS 使用 v4 的 --b1、--bc 等变量，不混入 v5 的 menu-active 或新版主题变量。

## 四、路由与页面

### 公共布局

新增 router/index.jsx、layout/AppShell.jsx、layout/Sidebar.jsx、pages/Vault.jsx、pages/Type.jsx。App 使用 HashRouter，Routes、Route、Navigate 定义路由；AppShell 使用 Sidebar 和 Outlet。根路径替换跳转 /vault，NavLink 指向 /vault、/type，设置 active 和当前项语义。WebView 地址表现为 #/vault、#/type，与 julai 一致，前端页面路由与 HTTP POST /type 分属不同通道。

侧栏约 176px，固定宽度、shrink-0，所有窗口宽度下常驻。不复制 julai 的响应式 drawer，不使用抽屉开关、遮罩、汉堡按钮或断点隐藏。页面标题只显示一次。

### Vault

迁移原 App 的 Vault 逻辑，保留 Wails 调用、2 秒刷新、新增 secret、删除、记录、空态和错误提示。标题栏左侧 Vault、右侧新增按钮，新 secret 提示置于标题下方。检查 Tailwind 基础样式对按钮、表格的影响。

### Type

```text
常驻菜单 | Type 标题
         | 左侧：收到的文字 | 右侧：二维码
         | 独立滚动         | 完整 baseUrl
         |                  | 局域网连接提示
```

主体固定两列，建议 minmax(0, 1fr) 260px，设置必要的 min-height: 0，文字独立滚动，右侧始终可见。窄窗口不改上下布局、不隐藏菜单或二维码；调整初始宽度并设置合理最小窗口尺寸，以渲染结果确定。二维码约 200px，黑白配色及白色留白，兼容 light、dark。

未接收时显示空态，每次接收替换当前文字，不累积历史。普通文本节点配合 white-space: pre-wrap 和长行折行，不渲染 HTML 或 Markdown。仅使用组件内最小状态，不引入全局 store、缓存或 Go 文字存储。挂载订阅 Wails 事件，卸载取消，检查 StrictMode 下清理。切页允许清空，返回 Type 后接收后续消息，不补放期间消息。

## 五、监听、自动 IP 与二维码

复用现有 HTTP 服务，默认监听 0.0.0.0:20080，复用 HUB_HOST、HUB_PORT。非法端口明确报错，不静默回退。展示 IP 默认自动计算，HUB_DISPLAY_IP 仅作为多网卡时的可选覆盖，不是常量或必填配置。仅本机可访问的监听配置不生成误导性二维码。

后端集中计算：

1. net.Interfaces 枚举启用、非回环网卡的 IPv4。
2. 排除未指定、回环、组播和链路本地地址，优先局域网私有 IPv4。
3. 多候选稳定排序选择，不实现复杂选网；必要时可选覆盖。
4. 覆盖值必须属于当前活动网卡，并与具体监听地址兼容。
5. 使用实际监听端口，生成 http://IPv4:port，不含路径、查询、片段或末尾斜杠。
6. 无可用地址返回明确原因，不回退 localhost、127.0.0.1 或 0.0.0.0。

GetStatus 保留运行信息，返回展示 baseUrl 和不可用原因。Type 挂载、窗口恢复焦点时刷新；停留期间每 3 秒通过 Wails binding 重新读取本机状态、计算地址，以更新或撤下旧码。这是应用内部状态读取，不向手机发送心跳，不新增网络发现或自动重试。卸载清理定时器及监听。服务停止、地址无效、状态读取失败时清除旧码和旧地址。配置端口重启生效，每次启动从实际监听生成地址。

使用本地打包的普通二维码组件，例如 qrcode.react 的 SVG 输出，不调用远程生成服务。直接编码 UTF-8 JSON：

```json
{"type":"yanxi-host","version":1,"baseUrl":"http://192.168.1.3:20080"}
```

示例地址运行时替换，可读地址与二维码共用同一份连接信息。不使用小程序码、URL 包装或 Base64。

现有服务同时承载 Vault、MCP 和版本路径，扩大监听会改变其网络可达性。实施和交付明确记录这一实际影响，不顺带改写既有协议、鉴权或业务逻辑。保留 Vikunja Keychain 配置读取与启动失败行为。

## 六、内部接收入口

新增 src-wails/internal/typeinput，避免 Go 关键字作包名。提供明确抽象，例如 Receiver.Receive(text string) error，HTTP handler 通过依赖注入调用，便于验证失败。

```text
POST /type → JSON 校验 → Receiver.Receive(text)
           → Wails 内部事件 type:text-received
           → Type 左侧显示
```

生产入口完成向 Wails 事件系统交付，不缓存文字。应用事件交付器与入口就绪后才提供可成功接收的接口，未初始化不得返回成功。页面未打开或无订阅者时允许无可见展示；成功指入口接受且完成内部交付，不承诺已渲染。这里是桌面内部事件，不增加局域网 WebSocket。

## 七、文件改动清单

以下路径相对 packages/hub：

| 文件 | 工作 |
| --- | --- |
| package.json、pnpm-lock.yaml | 同版本路由和样式依赖、普通二维码组件 |
| tailwind.config.js、postcss.config.js | 参考规范配置，扩展名按模块兼容性处理 |
| src/styles.css | Tailwind 入口、常驻布局、滚动、二维码，清理冲突样式 |
| src/App.jsx | HashRouter 入口 |
| src/router/index.jsx | 默认跳转、两个页面路由 |
| src/layout/AppShell.jsx、src/layout/Sidebar.jsx | 常驻侧栏与 Outlet |
| src/pages/Vault.jsx | 原功能迁移、标题微调 |
| src/pages/Type.jsx | 双列、连接信息、二维码、文字订阅 |
| src-wails/internal/config/config.go | 默认监听、端口验证、可选展示 IP |
| src-wails/internal/server/server.go | 路由、接收依赖、连接信息 |
| src-wails/internal/server/address.go | 网卡筛选、覆盖校验、地址生成 |
| src-wails/internal/typeinput/receiver.go | 内部接收入口 |
| src-wails/internal/typeinput/handler.go | 新 HTTP 接口与响应辅助函数 |
| src-wails/main.go | Wails 接线、状态方法、窗口尺寸 |
| src/bindings/ | 按现有任务重新生成，禁止手改 |

测试文件随模块新增。vite.config.js 仅在构建实际需要时调整，不增加另一套 Tailwind 插件或 UI 库。

## 八、实施顺序

1. 检查工作区和约束，保留用户已有改动。
2. 接入 julai 同版本样式与路由依赖，验证前端构建。
3. 拆出 Vault、接入侧栏与路由，验证原功能。
4. 实现监听配置、自动 IP 和连接状态。
5. 实现内部入口、HTTP 契约、Wails 事件接线。
6. 使用现有任务生成 Wails bindings。
7. 完成 Type 双列、地址刷新、二维码与文字显示。
8. 执行后端测试、前端构建、Wails 编译和桌面验证。
9. 使用实际局域网地址做 HTTP 冒烟，解码二维码。
10. 记录手机联调结果，未实测不得宣称通过。

## 九、验证与验收

### 后端

- /ping 状态码、JSON UTF-8、no-store、无空 data。
- /type 入口收到原文，覆盖中文、多行、制表符、前后空白、空字符串。
- 无效 JSON、缺失 text、null、数字或数组返回 400，不调用入口。
- 注入接收错误返回 500；错误方法返回 405 JSON。
- 可控网卡候选验证过滤、选择、覆盖校验、端口、无地址，不依赖开发机 IP。
- 在 src-wails 执行相关包测试，环境支持时 go test ./...，平台限制如实记录。

### 前端和桌面

- pnpm build:frontend 和必要 Wails 编译检查通过。
- pnpm dev 默认 Vault，菜单及 HashRouter 正常。
- Vault 新增、删除、记录和刷新功能保留。
- 窄窗口、长文本下菜单和二维码常驻，文字独立滚动。
- light/dark 可读、二维码可扫描。
- POST 后显示原文，允许切页清空，返回后继续接收。
- 卸载清理事件与定时器，无重复订阅累积。
- 二维码解码符合协议，与可读地址和实际服务一致。
- 改端口或展示覆盖后重启同步更新，无效 IP 不生成二维码。
- 网卡变化或读取状态失败后更新状态，撤下旧码。

### 局域网和手机

- 以实际局域网地址测试，不只 localhost。
- 手机与 host 同网段，防火墙允许该端口入站。
- 扫码仅 /ping，用户手动发送才 /type，HTTP 200 且 code 为 0 判定成功。
- 响应直接为 JSON，无页面或 HTTPS 重定向。
- 手机扫码与 3 秒联通、5 秒发送超时需另项目实机协作，未执行则明确待执行。

## 十、启动和交付

在 packages/hub 执行 pnpm dev，沿用现有 Keychain 配置。默认 0.0.0.0:20080，展示 IP 自动计算。

```sh
HUB_PORT=20081 pnpm dev
```

多网卡时可选覆盖，示例 IP 需替换为当前活动网卡实际地址：

```sh
HUB_DISPLAY_IP=192.168.1.3 HUB_PORT=20081 pnpm dev
```

最终说明实际修改文件、启动和配置、Type 右侧查看地址与二维码、内部接收入口、验证结果与限制、手机联调状态，以及共用监听扩展后的既有路径可达性变化。
