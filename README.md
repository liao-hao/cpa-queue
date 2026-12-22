# CPA Queue

[English](README.en.md) · [下载插件](https://github.com/liao-hao/cpa-queue/releases/latest) · [报告问题](https://github.com/liao-hao/cpa-queue/issues) · [参与开发](CONTRIBUTING.md)

**CLIProxyAPI（CPA）并发限制与请求排队插件**。Codex WebSocket 长连接只在一轮生成期间占用名额，空闲连接不占用。HTTP、SSE 与 WebSocket 请求共享同一个进程级上限。支持 CPAMP（CPA Manager Plus）实时监控和在线调整。

![CPA Queue 并发管理面板，使用模拟数据展示运行数、等待时间和并发曲线](docs/dashboard.png)

[深色模式和排队记录](docs/history.png) · [手机布局](docs/mobile.png) · 截图均使用模拟数据。

## 默认行为

例如同一时刻来了 25 个请求，前 10 个执行，随后 10 个按先进先出顺序排队，最后 5 个立即收到 429。已有请求结束时，排在最前的请求立即补位。每个请求从入队开始最多等 5 秒，超时返回 429。**已经开始的生成不受这 5 秒限制。**

- 适合单实例控制突发流量，限制正在处理的请求数。插件在选取上游账号之前工作，所有模型、调用方和账号共用名额。
- 多进程各自计数。没有按账号分配、分布式协调、RPM、TPM 或额度控制。上游自身的限额和使用政策仍然适用。
- 通过 CPA 原生插件 ABI 2 加载，无独立监听端口、数据库或 Redis 依赖。安装前请确认 CPA 构建支持原生插件，避开带 `no-plugin` 的发行包。

## 安装

### 从插件商店安装

在支持插件的管理面板里搜索 `cpa-queue`、`CPA Queue`、`并发限制` 或 `请求排队`。如果默认的商店还未收录，可把本仓库的 [registry.json](https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json) 加到现有的插件商店源，再刷新商店。请合并配置，保留原有插件和其他源。

```yaml
plugins:
    enabled: true
    store-sources:
        - "https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json"
```

核对仓库为 `liao-hao/cpa-queue`。安装并启用后，检查插件已注册和正在生效。原生动态库在 CPA 进程内运行，请只使用可信的构建。

### 手动安装

1. 在 [Releases](https://github.com/liao-hao/cpa-queue/releases/latest) 下载与 **CPA 所在系统和架构** 匹配的 ZIP 以及 `checksums.txt`。在 Linux 上可用 `sha256sum --check --ignore-missing checksums.txt` 检查已下载的包。
2. 将压缩包根目录的库放进 CPA 的插件目录。以下路径以默认的 `plugins` 目录为例。同一版本只保留一份库，避免同时加载多个副本。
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
            max_queue: 10
            wait_timeout: 5s
            timezone: "Asia/Shanghai"
```

| 参数 | 默认值 | 含义 |
|---|---|---|
| `max_concurrency` | `10` | 执行上限，1 到 1000 |
| `max_queue` | `10` | 等待名额，0 到 1000 |
| `wait_timeout` | `5s` | 等待上限，0 到 30 秒，支持 `500ms` 等整毫秒时长 |
| `timezone` | `UTC` | 当天统计使用的 IANA 时区，修改后重置当日统计 |
| `caller_aliases` | 空 | 面板中 12 位调用方编号与显示名称的映射 |

队列容量或等待上限设为 0 时，超出执行上限就立即拒绝。在线降低上限时，已放行的请求会继续完成，已排队的请求保留原截止时间。超大请求体仍可能占用 CPA 内存，建议从较短的队列开始观察。

## CPAMP 面板

打开左侧 **并发队列 · Queue**，也可从插件管理打开菜单。使用 CPAMP 完整模式时，输入 **CPAMP 管理员密钥**。直接使用 CPA 时，通过 HTTPS 访问 `/v0/resource/plugins/cpa-queue/dashboard`，使用 CPA 管理密钥。请保护管理入口，优先使用 HTTPS。

- 面板可见时每 2 秒刷新，可暂停。趋势图记录 5 秒内的峰值，支持查看最近 5、15、30 分钟。
- “正在执行”和“正在排队”显示模型、调用方和耗时。点击调用方可编辑备注。编号来自 CPA 提供的匿名标识，只作区分，请勿在备注中填写 API Key。备注保存在插件配置里，与 CPAMP 用量页的备注独立。
- “排队记录”保留最近 50 次排队结果或拒绝。平均等待只统计排队后成功放行的请求。今日统计从当天零点或最近一次启动开始，重启或重新加载动态库会清空内存记录。
- 资源页面只包含静态界面。运行数据由已认证的 `GET /v0/management/cpa-queue/status` 提供，设置通过 CPA 自带的 `PATCH /v0/management/plugins/cpa-queue/config` 写入。页面不读取宿主保存的登录凭据，不把密钥写进浏览器存储。插件声明无需请求正文，不记录提示词、原始 Key 或请求头。
- 如果页面无法打开，检查反向代理是否将 `/v0/resource/plugins/` 和 `/v0/management/` 交给同一管理服务。配置无效时面板会提示，保留上次可用配置，首次加载则使用默认值。

## 验证和支持

已在 CLIProxyAPI 8.1.33、8.1.35 上验证请求生命周期和管理接口，并在 CPAMP 1.14.14 界面测试。已运行 Linux amd64、macOS arm64 动态库，其余平台提供交叉编译包。插件加载或回调异常时 CPA 仍可能继续接收请求。升级后应确认注册状态并在隔离环境复测。客户端可能自动重试 429，WebSocket 也可能在错误后重连。

欢迎在 GitHub 点 Star、[提交反馈](https://github.com/liao-hao/cpa-queue/issues) 或贡献测试和翻译。请先移除日志、截图中的凭据和真实请求内容。

[MIT License](LICENSE) · 独立社区插件
