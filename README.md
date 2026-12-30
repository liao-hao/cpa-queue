# CPA Queue

[English](README.en.md) · [下载插件](https://github.com/liao-hao/cpa-queue/releases/latest) · [报告问题](https://github.com/liao-hao/cpa-queue/issues) · [参与开发](CONTRIBUTING.md) · [开发交接](docs/development-handoff.md)

**CLIProxyAPI（CPA）并发限制与请求排队插件**。Codex WebSocket 长连接只在一轮生成期间占用名额，空闲连接不占用。HTTP、SSE 与 WebSocket 请求共享同一个进程级上限。可按上游账号单独限流，在 CPAMP（CPA Manager Plus）查看每个账号的执行数、排队数与峰值，在线调整设置。

**兼容性**　CPA Queue v0.3.7 已在 CLIProxyAPI **8.1.37 和 8.1.40** 上验证，需使用支持原生插件 ABI v2 的版本。Linux 发布包需要 **glibc 2.34 或更高版本**（`GLIBC_2.34`），由 Ubuntu 24.04 构建。

**v0.3.7** 支持从 CPAMP 2.0 的「并发队列」菜单直接进入，保留 CPAMP 1.x 的登录方式。由 v0.3.6 升级时可以沿用原配置。

**支持 Intel Mac**。macOS 请按 CPA 进程架构选包。Intel 版 CPA（含 Rosetta）使用 `darwin_amd64`，原生 Apple Silicon 版使用 `darwin_arm64`。

![CPA Queue 并发管理面板，使用模拟数据展示运行数、等待时间和并发曲线](docs/dashboard.png)

[队列设置](docs/settings.png) · [深色模式和排队记录](docs/history.png) · [手机布局](docs/mobile.png) · 截图均使用模拟数据。

## 默认行为

例如同一时刻来了 25 个请求，前 10 个执行，随后 10 个按先进先出顺序排队，最后 5 个立即收到 429。已有请求结束时，排在最前的请求立即补位。每个请求从入队开始最多等 5 秒，超时返回 429。**已经开始的生成不受这 5 秒限制。**

## 双账号怎么设置

在 **并发队列 · Queue → 队列设置** 中，把全局并发上限设为 `20`、单账号并发上限设为 `10`。例如排队上限为 `10`、最长等待为 `15` 秒，两个账号 A、B 各有一份凭据。

| 情况 | 实际处理 |
|---|---|
| 两个账号都支持该模型，20 个新会话同时到达 | 最多 A 10 个、B 10 个。要用满 20 路，需要 CPA 能将请求分到两个账号 |
| 20 个会话都已绑定 A | A 运行 10 个，其余 10 个等 A。可以用 B 的新请求仍可执行 |
| 只有 A 支持该模型 | 最多运行 10 个。不会把不支持的模型发给 B |
| CPA 因上游错误改选 B | 释放 A 的名额，重新检查 B。B 已满时，继续使用这轮请求剩余的等待时间 |

- CPA 负责决定可用账号、优先级、权重、模型匹配、会话绑定与故障切换。新建或更换 Codex 绑定时，最高优先级的候选都未满就沿用 CPA 权重。其中有账号满载时，插件从仍有空位的最高优先级组中建议负载最低的账号。每次发往上游前再检查实际选中的凭据。没有会话标识、未启用会话亲和或已绑定单个账号时，总容量可能用不满。
- 等待全局和单账号名额共用一个队列和一份时间预算。能执行的请求按到达顺序补位。超时或队满返回 429，WebSocket 可能需要重连。开启单账号限制但无法确认请求或凭据时，插件也会拒绝，并单独计数。
- **计数范围为同一个 CPA 进程内的一份上游凭据**。同一账号导入多份凭据、运行多个 CPA 实例或通过其他客户端直连时，流量会分别计算。并发限制无法替代 RPM、TPM、上游额度或使用政策。
- 插件通过 CPA 原生 ABI v2 加载，无额外端口、数据库或 Redis。请使用支持插件的 CPA 构建，避开 `no-plugin` 发行包。

## 安装

**已有安装**　建议先更新插件，再升级 CPAMP。商店安装的插件可在商店更新。手动更新时先备份配置和旧库到插件目录之外，停止 CPA，替换动态库后再启动，检查面板页脚版本和限额。请保留现有 `config.yaml`，无需复制示例。运行中覆盖同名文件可能不会加载新代码。重启会中断连接，重新加载动态库会清空队列的内存统计。

### 从插件商店安装

已收录到 [CLIProxyAPI 插件商店](https://github.com/router-for-me/CLIProxyAPI-Plugins-Store/pull/502)。在支持插件的管理面板里搜索 `cpa-queue`、`CPA Queue`、`并发限制` 或 `请求排队`。如果使用自建的商店源，也可以把本仓库的 [registry.json](https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json) 加到现有的插件商店源，再刷新商店。请合并配置，保留原有插件和其他源。

```yaml
plugins:
    enabled: true
    store-sources:
        - "https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json"
```

核对仓库为 `liao-hao/cpa-queue`。安装并启用后，检查插件已注册和正在生效。原生动态库在 CPA 进程内运行，请只使用可信的构建。

### 手动安装

1. 在 [Releases](https://github.com/liao-hao/cpa-queue/releases/latest) 下载与 **CPA 所在系统和架构** 匹配的 ZIP 以及 `checksums.txt`。在 Linux 上可用 `sha256sum --check --ignore-missing checksums.txt` 检查已下载的包。
2. 将压缩包根目录的库放进 CPA 的插件目录。以下路径以默认的 `plugins` 目录为例。插件目录只保留一份要加载的库。备份旧版时放到扫描目录之外。
3. 在现有配置中合并下方的插件参数。重启 CPA 会中断当前连接，请安排合适的时间。启动后确认出现 `plugin registered plugin_id=cpa-queue`，并检查面板中的实际限制值。

| 平台 | 动态库相对路径 |
|---|---|
| Linux x86-64 | `plugins/linux/amd64/cpa-queue.so` |
| Linux ARM64 | `plugins/linux/arm64/cpa-queue.so` |
| macOS Intel | `plugins/darwin/amd64/cpa-queue.dylib` |
| macOS Apple Silicon | `plugins/darwin/arm64/cpa-queue.dylib` |
| Windows x86-64 | `plugins/windows/amd64/cpa-queue.dll` |
| Windows ARM64 | `plugins/windows/arm64/cpa-queue.dll` |

## 配置

```yaml
plugins:
    enabled: true
    dir: "plugins"
    configs:
        cpa-queue:
            enabled: true
            priority: 100
            max_concurrency: 10
            max_account_concurrency: 0
            max_queue: 10
            wait_timeout: 5s
            timezone: "Asia/Shanghai"
```

| 参数 | 默认值 | 含义 |
|---|---|---|
| `max_concurrency` | `10` | 执行上限，1 到 1000 |
| `max_account_concurrency` | `0` | 0 关闭。1 到 1000 为每份上游凭据的并发上限 |
| `max_queue` | `10` | 等待名额，0 到 1000 |
| `wait_timeout` | `5s` | 等待上限，0 到 30 秒，支持 `500ms` 等整毫秒时长 |
| `timezone` | `UTC` | 当天统计所用时区。支持 IANA 名称（如 `Asia/Shanghai`）或固定偏移（如 `UTC+8`），偏移范围为 `-12:00` 至 `+14:00`。不接受 `Local`。修改后重置当日统计。 |
| `caller_aliases` | 空 | 面板中 12 位调用方编号与显示名称的映射 |

队列容量或等待上限设为 0 时，超出执行上限就立即拒绝。在线降低上限时，已放行的请求会继续完成，已排队的请求保留原截止时间。超大请求体仍可能占用 CPA 内存，建议从较短的队列开始观察。

## CPAMP 面板

打开左侧 **并发队列 · Queue**，也可从插件管理打开菜单。

- **CPAMP 2.0** 通过 [Plugin Host Bridge v1](https://cpamp-docs.seakee.dev/reference/plugin-development.html) 代发队列、账号和设置请求。队列页无需管理员密钥，也无需勾选记住密码。手动锁定后可点击「重新连接」。CPAMP 登录过期时，队列页会清空数据，请先重新登录 CPAMP。若旧版插件仍提示使用 HTTPS，请先更新插件并刷新 CPAMP。
- **CPAMP 1.14.14 和 CPAMC 1.29.9** 可只读复用同源面板已保存的登录凭证。面板和 API 地址都须与当前站点同源。凭证移除或更换后，自动登录的队列页会锁定。
- 无可用凭证或连接失败时，CPAMP 1.x 完整版可手动输入 **CPAMP 管理员密钥**。直连 CPA 请通过 HTTPS 打开 `/v0/resource/plugins/cpa-queue/dashboard`，使用 CPA 管理密钥。HTTP 仅限可信私网内的 CPAMP。
- 队列页仅在内存中使用密钥，不写回浏览器存储。**锁定面板** 会清空当前页面，保留管理面板的登录。重新打开队列时仍可自动登录。
- 上游账号列表和请求表会标出已识别的供应商，例如 `Codex · studio@example.com`、`Gemini · API Key · 123456789abc`。命名的 OpenAI 兼容源统一显示为 `OpenAI Compatible`。列表也包含尚未使用的已启用凭据。没有邮箱时显示 12 位编号，多份凭据共用邮箱时附加编号后四位。
- 点击 **脱敏** 同时隐藏账号列表和请求表中的完整邮箱，保留供应商和凭据类型标签。点击 **取消脱敏** 可恢复显示。当前标签页记住开关。
- 面板可见时每 2 秒刷新，可暂停。趋势图记录 5 秒内的峰值，支持查看最近 5、15、30 分钟。
- 统计时区可选 `UTC-12` 到 `UTC+14` 的整点偏移。「使用本机时区」选取本机当前的固定偏移，含半小时等非整点偏移。需要跟随夏令时变化时，在 `config.yaml` 中填写 IANA 名称。设置弹窗会保留原值，直到你另选时区。默认的 `UTC` 显示为 `UTC+0`，重选同一偏移不会重置当日统计。
- **调用方**优先显示队列自定义备注。CPAMP 2.0 的插件接口不提供客户端密钥或 CPAMP 备注，未设置备注时显示 12 位匿名编号。点击编号，或在设置里展开「调用方备注」即可填写名称。清空并保存可恢复默认显示，不会修改 CPAMP 备注。请勿填写密钥。
- 其他登录方式约每两分钟通过同源管理接口读取客户端 API Key 列表，在浏览器内存中匹配调用方。仅 CPAMP 1.x 完整版会额外读取备注。没有自定义备注时，依次尝试显示 CPAMP 备注、脱敏密钥和匿名编号。自动名称和密钥不会写入插件配置或浏览器存储。
- “排队记录”保留最近 50 次排队结果或拒绝。平均等待只统计排队后成功放行的请求。今日统计从当天零点或最近一次启动开始，重启或重新加载动态库会清空内存记录。
- 资源页面只包含静态界面。运行数据来自已认证的 `GET /v0/management/cpa-queue/status`。已登录的面板从 `GET /v0/management/cpa-queue/accounts` 读取账号编号、已识别的供应商、凭据类型和可用的邮箱，页面可见且持续刷新时约每两分钟更新一次。脱敏只影响显示，管理员接口仍返回邮箱。邮箱不写入插件配置、统计或浏览器存储。
- CPAMP 2.0 通过宿主的 ConfigV8 接口保存设置。旧版面板和直连使用 `PATCH /v0/management/plugins/cpa-queue/config`。插件无需推理请求正文，不记录提示词、原始密钥或请求头。
- 反代 CPAMP 时请将面板、管理 API、`/v0/resource/plugins/` 和 **`/health`** 一并转发到同一服务。纯 HTTP 下，缺少 `/health` 会导致插件无法识别 CPAMP 1.x 并禁用手动登录。1.x 使用 `/v0/management/`，2.0 使用 CPAMP 配置的管理前缀。

## 验证和支持

完整的 [GitHub Actions 演练](.github/workflows/ci.yml) 在上述六个平台分别运行原生版 CPA 8.1.37 加载插件。Intel 版也已在 Apple Silicon 上通过 Rosetta 验证。测试使用本地模拟上游，覆盖双账号和三账号并发上限、粘性会话重连、WebSocket 与 HTTP 混合流量、超时及设置热更新。插件加载或回调异常时 CPA 仍可能继续接收请求。升级后应确认注册状态并在隔离环境复测。客户端可能自动重试 429，WebSocket 也可能在错误后重连。

欢迎在 GitHub 点 Star、[提交反馈](https://github.com/liao-hao/cpa-queue/issues) 或贡献测试和翻译。请先移除日志、截图中的凭据和真实请求内容。

[MIT License](LICENSE) · 独立社区插件
