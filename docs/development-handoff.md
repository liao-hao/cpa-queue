# CPA Queue 开发交接

当前开发版本为 v0.3.7。[用户配置](../README.md) · [构建与发布](../CONTRIBUTING.md) · [开发约定](../AGENTS.md)

[GitHub Actions](../.github/workflows/ci.yml) 在普通推送和 PR 上跑 Go、浏览器及 Linux amd64 集成测试。手动运行或推送 `release/` 下的分支可演练六个平台（Linux、macOS 和 Windows 各含 amd64、arm64），不会发布。各平台用真实 CPA 进程加载动态库，日志中的峰值来自本地模拟上游。只有推送与 `main.go` 版本相符的 `vX.Y.Z` 标签并通过全部检查，才会创建正式 Release。升级宿主或 Windows 编译器时同步更新[下载校验值](../scripts/ci_host.py)和工作流中的发布说明。

**Intel Mac**　直接编译的 Go `c-shared` 库与 CPA 共用 [`%gs:0x30`](https://go.dev/src/cmd/link/internal/ld/sym.go#L103)，导致 CPA 8.1.37 加载预检失败，面板返回 404。[构建脚本](../scripts/build.sh) 仅为 `darwin/amd64` 启用[临时 Go 源码覆盖](../scripts/darwin_amd64.py)，让插件在初始化时申请独立的 pthread 键，编译器和汇编器按该键读写当前 goroutine 指针。最低系统版本默认与宿主一致，为 macOS 15.0。

本地已用 Go 1.26.10 和 1.27.5 构建，通过 Rosetta 运行 x86-64 版 CPA 和模拟上游。修复后 [macos-15-intel 原生测试](https://github.com/liao-hao/cpa-queue/actions/runs/52013834569/job/160822501475) 也已通过，模拟上游实收双账号峰值为 2、2，三账号为 1、1、1。升级 Go 时核对覆盖点，重跑[集成测试](../CONTRIBUTING.md#intel-mac)。

## 从哪里入手

| 要改什么 | 入口 | 先检查什么 |
|---|---|---|
| 宿主回调、配置字段、面板路由 | [main.go](../main.go)、[config.go](../config.go) | `handle`、`register`、`defaults` 和 `location` |
| 排队、超时、取消、热更新 | [gate.go](../gate.go)、[gate_test.go](../gate_test.go) | `admit`、`enqueue`、`drain`、`complete` |
| 单账号上限、切号、粘性 | [account.go](../account.go)、[account_test.go](../account_test.go) | `advise` 给建议，`selectAccount` 核验实际凭据 |
| 监控、账号邮箱 | [history.go](../history.go)、[directory.go](../directory.go) | `snapshot` 用短编号标识上游账号，`directory` 单独读取邮箱 |
| 面板、登录态 | [web/app.js](../web/app.js)、[浏览器测试](../tests/browser.py) | `readPanelKey`、`identify`、`request`、`lock`、`refreshDirectory` |

修改排队或切号逻辑时，可先跑这组定向回归，再按构建指南跑完整测试。

```sh
go test -race -run 'Test(QueuedDoesNotBlockOtherCredential|FailoverNoDoubleHold|OneWaitBudgetAcrossBothLimits|NativeRoutingAndBurst)$' ./...
```

## 一轮请求怎样占用名额

1. `RequestInterceptBefore` 按请求 ID 申请全局名额。已有 `pinned_auth_id` 时一并检查对应凭据。空闲 WebSocket 不占名额。
2. CPA 为 Codex 新建或替换绑定时可调用 `SessionBindingAdvisor`。插件只在 CPA 给出的可用候选里建议分流。最高优先级组均未满时保留 CPA 原生权重。组内有满号时，在仍有名额的最高优先级组中比较实际占用与未确认的绑定提示之和，选择负载最低的凭据。并发选号时的短期提示仅供估算，不能据此放行。
3. `RequestInterceptAfter` 根据 `selected_auth_id` 在同一把锁下核验上限。同一请求重试换号时，先释放旧名额，再消费新凭据的绑定提示。开启单账号限制时，无法确认请求或凭据会拒绝并计入 `unavailable`。
4. 满额请求共用一个队列。等待凭据时让出全局名额，按到达顺序放行当前有资格执行的请求。多次等待累计消耗同一份预算。超时和队满返回 429，已开始生成的内容不受等待上限影响。
5. `RequestComplete` 释放名额或取消等待并唤醒后续请求。重复回调不能重复扣减。降低上限保留已运行请求，已有等待者保留原截止时间。即使全局满额也会扫描到队尾，清理已超时的请求。

计数范围为单个 CPA 进程内的凭据 ID。同一邮箱导入两份凭据会分开计数。内部使用完整摘要，展示用 12 位编号。发行默认值是全局 10、单凭据 0（关闭）、队列 10、等待 5 秒、UTC。

## 研究中最值得保留的结论

在 CPA 8.1.37 上用两个模拟 Codex 凭据 A、B，优先级 9 和 5，开启会话亲和。以下实验使用全局 20、单凭据 10、队列 10、等待 15 秒。

| 场景 | 预期与实测 |
|---|---|
| 20 个独立新会话 | 旧版只设全局 20 时曾全部选 A。新版连续 10 轮上游峰值均为 A 10、B 10 |
| 20 个已绑定 A 的会话续聊 | A 分两批执行，B 不接管。此时能使用 B 的新会话仍可执行 |
| 11 个已绑定 B 的会话用原会话 ID 重连 | 即使 A 空闲，B 仍运行 10 个、等待 1 个。新会话可选 A |
| 只有 A 支持该模型 | 上游峰值 10。不能为凑满全局并发而绕过模型排除 |
| A 在输出前返回真实格式的模拟 429 或 503 | CPA 可按策略改选 B。B 满载时仍需等名额 |
| 带 `previous_response_id` 的续轮 | 等约 2.1 秒拿到原账号后继续。等满 15 秒返回 429，原连接可能关闭 |

**保留 CPA 的绑定决策。** 早期完整调度器原型在满载时干扰了绑定查询，出现过续轮改投其他凭据或直接断开的情况。当前方案只在建立或更换绑定时提供建议。会话复用会刷新绑定有效期。排查时对照目标版本的 [绑定选择](https://github.com/router-for-me/CLIProxyAPI/blob/v8.1.37/sdk/cliproxy/auth/selector.go#L2828-L2910) 和 [WebSocket 重试](https://github.com/router-for-me/CLIProxyAPI/blob/v8.1.37/sdk/api/handlers/openai/openai_responses_websocket.go#L1358-L1395)。

**三账号回归**　CPA 的[默认候选池](https://github.com/router-for-me/CLIProxyAPI/blob/v8.1.37/sdk/cliproxy/auth/selector.go#L2021) 不知道插件的本地占用。优先级为 9、5、5 时，主号满载后若因两个备号同级而放弃建议，新会话仍会选到主号。修复后同一批 20 个新请求实测分配为 10、5、5。集成测试还覆盖了三个账号同级、其中一个已满的情况。所有候选都满时，交回 CPA 选号并沿用原队列。

## 资源基线

Linux amd64、CPA 8.1.37、Candy 0.4.10、开启请求日志，客户端与模拟上游均使用 WSS。新旧版共 45 轮、840 个合成请求，全部完成。下表选取每批 20 个执行、10 个等待的组合。每组重复三轮，RSS 为满载采样均值，峰值取最高 VmHWM，CPU 为每批消耗的平均处理器秒数。只统计 CPA 进程。

| 插件 | 每份输入 | 平均 RSS | 峰值 | CPU 秒/批 |
|---|---:|---:|---:|---:|
| 0.2.0 | 256 KiB | 184.2 MiB | 201.7 MiB | 1.29 |
| 0.3.1 | 256 KiB | 185.2 MiB | 199.8 MiB | 1.30 |
| 0.3.1 | 1 MiB | 249.7 MiB | 291.2 MiB | 3.21 |

排查内存先核对同时保留的请求数、输入大小和请求日志。延长等待会延长资源驻留。早期 5、15、30 秒对照中，固定等待人数和输入大小后，内存没有按等待时长成比例增加。以上数据不能用作生产内存上界。

## 面板与升级排查

- 静态页面可匿名加载。状态和账号目录分别由认证接口 `/v0/management/cpa-queue/status`、`/v0/management/cpa-queue/accounts` 提供。未登录应返回 401 或 403。前者约每 2 秒刷新，后者约每 2 分钟调用一次 `host.auth.list`。脱敏仅改变显示，标签页只保存开关。
- 面板按短编号合并状态和目录，尚未使用的已启用凭据也会显示。目录过滤 `disabled=true` 或 `status=disabled` 的记录。可选字段 `provider` 只返回已知供应商的显示名，`openai-compatible-*` 统一显示为 `OpenAI Compatible`，`kind` 只取宿主 `account_type` 中的 `api_key` 或 `oauth`。宿主的 `account` 可能包含完整密钥，禁止透传。缺少邮箱时保留短编号，不能据此推断凭据类型。
- 启动和从往返缓存恢复时先检查同源父窗口的 [CPAMP 2.0 Plugin Host Bridge v1](https://cpamp-docs.seakee.dev/reference/plugin-development.html)。通过 `getBridgeContext(window)` 核对插件 ID。状态和账号列表使用 `target: "route"` 和原声明路径，宿主负责添加管理前缀、鉴权及插件版本请求头。配置使用 `target: "config"`。此模式不读取面板凭证、客户端密钥或 CPAMP 备注，调用方显示插件备注或短编号。手动锁定后可在当前页重新连接。宿主在请求中途撤销授权时会抛出 `unauthorized_caller` 或 `request_aborted`，按登录失效清空页面。页面主动暂停或超时也可能中止请求，需区分本地信号。
- 没有桥接时检查 `/health`。`service=cpamp` 表示 CPAMP 2.0，单独打开资源页只引导用户回到菜单，不能直接向旧接口提交密钥。纯 HTTP 反代 CPAMP 1.x 时必须转发 `/health` 才能识别宿主并允许手动登录。仅在 HTTPS 或识别为 `cpa-manager-plus` 时只读尝试 `localStorage` 中的 `cli-proxy-auth`。原版 [CPAMP 1.14.14](https://github.com/cpamp-hq/cpamp/blob/v1.14.14/apps/web/src/utils/encryption.ts) 与 [CPAMC 1.29.9](https://github.com/router-for-me/Cli-Proxy-API-Management-Center/blob/v1.29.9/src/utils/encryption.ts) 的 v2 字节混淆格式不同，也兼容 v1 和明文 JSON。插件从不保存密钥。
- CPAMP 1.x 完整版的 `apiBase` 指向管理服务，直连模式和 CPAMC 指向 CPA。`sessionPanelBase` 是 CPAMP 面板地址。两个字段均须为空、缺省或同源。已退出、未记住密钥或初连失败时回到手动登录。完整版先验证配置接口，再取状态。自动登录时收到存储变更事件会重新核对密钥，失效或更换即锁定。手动锁定只清空当前页。
- 统计时区支持 IANA 名称或 `-12:00` 至 `+14:00` 的固定偏移（如 `UTC+8`）。面板仅列出 27 个整点偏移，本机按钮用当前的 `getTimezoneOffset()` 计算固定偏移。已有 IANA 名称和非整点值直接显示。默认 `UTC` 复用 `UTC+0` 选项。选项未变时写回原始值，避免仅因时区字符串变更而重置当日统计。
- 配置保存前检查冲突，保存后核对生效值。CPAMP 2.0 通过宿主读取最新配置及 ETag，合并保留其他字段，使用带 `If-Match` 的 PUT 写回。ConfigV8 的 PATCH 会递归合并对象，无法删除旧备注。旧版和直连使用 CPA 的 `PATCH /v0/management/plugins/cpa-queue/config`。
- 未使用桥接且登录成功时，`refreshCallers` 从同源认证接口 `/v0/management/api-keys` 读取客户端密钥，仅 CPAMP 1.x 完整版同时读取 `/v0/management/api-key-aliases`。当前页每两分钟更新，失败时约 30 秒后重试。CPAMP 用去除首尾空白后的密钥摘要，CPA 用带命名空间的 [CallerScope](https://github.com/router-for-me/CLIProxyAPI/blob/v8.1.37/sdk/cliproxy/session/identity.go#L220-L228) 前 12 位。[sha256.js](../web/sha256.js) 来自 CPAMP 1.14.14，兼容私网 HTTP，与 app.js 一起嵌入并计算 CSP 摘要。
- 面板只保留短编号、脱敏提示和可用备注，锁定时清空。显示顺序为插件备注、CPAMP 备注、脱敏密钥、短编号。设置按编号自动列出调用方，只有手填值进入 `caller_aliases`。测试需覆盖缺少管理权限、未安装 CPAMP、清空覆盖值和自动名称不回写。
- [集成测试](../tests/integration.py) 用较小的上限复现关键行为，包含真实 CPA 进程和模拟上游。[浏览器测试](../tests/browser.py) 使用合成数据。上面的完整规模压测与 OAuth 故障实验是历史专项验证，常规测试不会自动重跑全部场景。
- SDK 依赖为 v8.1.33，v0.3.7 已在 macOS arm64 上用 8.1.37、8.1.40 和 Linux amd64 上用 8.1.40 跑过模拟上游集成测试。8.1.40 热更新看文件路径，商店安装还需匹配 `store.version`。只覆盖同名库不会切换正在运行的代码。升级先确认原生插件 ABI v2 支持，再核对已注册、实际生效、版本和模拟上游峰值。仅检查进程存活可能漏掉注册失败。替换动态库会清空内存统计。
- [官方商店](https://github.com/router-for-me/CLIProxyAPI-Plugins-Store/pull/502) 按 GitHub 最新正式 Release 解析版本。若已安装版本可见而商店版本为空，先查重复源。手动安装且同 ID 来自多个源时，[CPA 可能跳过版本检查](https://github.com/router-for-me/CLIProxyAPI/blob/v8.1.37/internal/api/handlers/management/plugin_store.go#L812-L826)。
