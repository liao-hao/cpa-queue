# CPA Queue

[简体中文](README.md) · [Download](https://github.com/liao-hao/cpa-queue/releases/latest) · [Issues](https://github.com/liao-hao/cpa-queue/issues) · [Contributing](CONTRIBUTING.md)

**A per-process concurrency limiter and FIFO request queue for CLIProxyAPI (CPA).** A Codex WebSocket turn occupies a slot while it runs. Idle sockets consume no slots. HTTP, SSE and WebSocket requests share the same pool. The bilingual dashboard works inside CPA Manager Plus (CPAMP).

![CPA Queue dashboard with simulated activity, request wait times and concurrency history](docs/dashboard-en.png)

[Dark mode and queue history](docs/history.png) · [Mobile view](docs/mobile.png). All screenshots use synthetic data.

## How it works

With the defaults, a burst of 25 requests starts 10 immediately, queues 10, and rejects the remaining 5 with 429. Each free slot goes to the oldest waiter. A queued request expires after 5 seconds. This deadline applies only to time spent waiting. It never cuts off a running generation.

One CPA process has one admission pool across all callers, credentials and models. Admission runs before upstream credential selection. Each replica counts separately. There are no per-account limits, RPM, TPM, quota controls or distributed coordination. Upstream policies and limits still apply.

## Install

Use a CLIProxyAPI build with native ABI v2 plugin support. Avoid the `no-plugin` binaries. Native libraries run in the host process, so verify the publisher and release before installing.

**Plugin store.** Search for `cpa-queue`, `CPA Queue`, `concurrency`, or `FIFO queue`. If the default catalog does not list it yet, append this [registry](https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json) to your existing store sources and refresh. Verify the repository is `liao-hao/cpa-queue` before enabling the plugin.

```yaml
plugins:
    enabled: true
    store-sources:
        - "https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json"
```

**Manual installation.** Download your host platform's ZIP and `checksums.txt` from [Releases](https://github.com/liao-hao/cpa-queue/releases/latest). On Linux, run `sha256sum --check --ignore-missing checksums.txt` in the download directory. Extract the library into the appropriate directory, keeping only one copy. Merge the configuration below into the existing `plugins` section. Restart CPA during a maintenance window and check the current process for `plugin registered plugin_id=cpa-queue`.

| Platform | Default library path |
|---|---|
| Linux x86-64 | `plugins/linux/amd64/cpa-queue.so` |
| Linux ARM64 | `plugins/linux/arm64/cpa-queue.so` |
| macOS Intel | `plugins/darwin/amd64/cpa-queue.dylib` |
| macOS Apple Silicon | `plugins/darwin/arm64/cpa-queue.dylib` |
| Windows x86-64 | `plugins/windows/amd64/cpa-queue.dll` |
| Windows ARM64 | `plugins/windows/arm64/cpa-queue.dll` |

## Configuration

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
            timezone: UTC
```

| Field | Default | Meaning |
|---|---|---|
| `max_concurrency` | `10` | Concurrent executions, 1 to 1000 |
| `max_queue` | `10` | Waiting requests, 0 to 1000 |
| `wait_timeout` | `5s` | From 0 to 30 seconds in whole milliseconds, e.g. `500ms` |
| `timezone` | `UTC` | IANA time zone for daily rollovers. Changing it resets the daily counters. |
| `caller_aliases` | empty | Map the dashboard's 12-character caller IDs to display names. |

Set either queue capacity or wait timeout to zero to reject excess demand immediately. Lowering a limit leaves running requests intact. Existing waiters retain their original deadlines. Large queued payloads still consume host memory. Start with a short queue and observe your workload.

## Monitor and tune

Open **并发队列 · Queue** in the CPAMP sidebar or plugin manager. Enter the **CPAMP admin key** in full manager mode. For standalone CPA, use HTTPS to open `/v0/resource/plugins/cpa-queue/dashboard` and enter the CPA management key. Protect management access with HTTPS and appropriate network controls.

- The dashboard refreshes every two seconds while visible. Pause updates at any time. Inspect five-second peaks over the last 5, 15 or 30 minutes.
- View running and queued requests, including model, elapsed time and time left to wait. Select a caller to edit its label. IDs abbreviate CPA's opaque caller scope. Keep secrets out of labels. Plugin labels are independent of CPAMP usage aliases.
- The last 50 queue outcomes and immediate rejections stay in memory. Average wait covers admitted waiters only. Daily stats start at midnight or plugin startup, whichever came later. Restarting or replacing the library clears history.
- The public resource is a static UI. Runtime data comes from authenticated `GET /v0/management/cpa-queue/status`. Settings use CPA's built-in `PATCH /v0/management/plugins/cpa-queue/config`. The page keeps the key in memory, never reads the parent app's credentials and uses no third-party scripts. The plugin opts out of request bodies and does not log prompts, raw keys or request headers.
- Reverse proxies should forward both `/v0/resource/plugins/` and `/v0/management/` to the same management service. Invalid settings show a warning and retain the last good configuration, or defaults on first start.

## Compatibility and support

Tested with CLIProxyAPI 8.1.33 and 8.1.35 and the CPAMP 1.14.14 UI. Linux amd64 and macOS arm64 were runtime-tested. Other packages are cross-builds. The plugin requires no additional server, database or Redis. CPA can continue accepting traffic after a plugin load or callback failure. Check registration and verify limits with a local test upstream after upgrades. Clients may retry 429 responses or reconnect their WebSockets.

Stars, [issues](https://github.com/liao-hao/cpa-queue/issues) and pull requests are welcome. Remove credentials and real prompt content from reports.

[MIT License](LICENSE) · Independent community plugin
