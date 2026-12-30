# CPA Queue

[简体中文](README.md) · [Download](https://github.com/liao-hao/cpa-queue/releases/latest) · [Issues](https://github.com/liao-hao/cpa-queue/issues) · [Contributing](CONTRIBUTING.md) · [Maintainer notes (中文)](docs/development-handoff.md)

**A global and per-account concurrency limiter with a FIFO request queue for CLIProxyAPI (CPA).** A Codex WebSocket turn occupies a slot while it runs. Idle sockets consume no slots. HTTP, SSE and WebSocket requests share the same pool. The bilingual dashboard works inside CPA Manager Plus (CPAMP).

**Compatibility** · CPA Queue v0.3.7 was tested with CLIProxyAPI **8.1.37 and 8.1.40**. Use a build with native plugin ABI v2 support. Linux releases are built on Ubuntu 24.04 and require **glibc 2.34 or later** (`GLIBC_2.34`).

**v0.3.7** opens directly from the CPAMP 2.0 Queue menu and retains CPAMP 1.x sign-in. Existing v0.3.6 settings carry over.

**Intel Mac support.** On macOS, match the CPA process architecture. Use `darwin_amd64` for Intel CPA, including under Rosetta, and `darwin_arm64` for native Apple Silicon CPA.

![CPA Queue dashboard with simulated activity, request wait times and concurrency history](docs/dashboard-en.png)

[Settings](docs/settings.png) · [Dark mode and queue history](docs/history.png) · [Mobile view](docs/mobile.png). All screenshots use synthetic data.

## How it works

With the defaults, a burst of 25 requests starts 10 immediately, queues 10, and rejects the remaining 5 with 429. Each free slot goes to the oldest waiter. A queued request expires after 5 seconds. This deadline applies only to time spent waiting. It never cuts off a running generation.

## Two-account example

Open **Queue settings** and set the global limit to `20` and the per-account limit to `10`. Assume a queue capacity of `10`, a wait limit of `15` seconds and one credential for each account A and B.

| Scenario | Result |
|---|---|
| 20 fresh sessions for a model on both accounts | Up to 10 on A and 10 on B if CPA can distribute the sessions |
| 20 turns already bound to A | 10 run and 10 wait for A. Eligible new requests can still use B. |
| A is the only credential eligible for the model | At most 10 run. B receives none. |
| CPA retries on B after an upstream error | The plugin releases A and checks B, using any remaining wait time if B is full. |

CPA controls eligibility, priorities, weights, session affinity and failure recovery. For new or replacement Codex bindings, CPA keeps its native weighting while every top-priority candidate has capacity. When one fills up, the plugin suggests the least loaded credential in the highest priority group with available slots. The plugin checks the actual credential again before each attempt. Without affinity or a usable session ID, or with many sessions bound to one account, some capacity can remain unused.

The oldest eligible waiter goes first. Both limits share one queue and one wait budget. A full queue or timeout returns 429 and a WebSocket may close. With per-account limiting enabled, missing request or credential information also causes a rejection, counted separately.

**Each CPA process counts each upstream credential independently.** Multiple credentials for the same account, replicas and direct traffic do not share counters. Upstream rate limits, quotas and terms still apply.

## Install

Use a CLIProxyAPI build with native ABI v2 plugin support. Avoid the `no-plugin` binaries. Native libraries run in the host process, so verify the publisher and release before installing.

**Upgrading** · Update the plugin before CPAMP if possible. Use the store for store installations. For manual updates, back up the config and old library outside the plugin directory, stop CPA, replace the library and start CPA. Keep your current `config.yaml` and check the dashboard version and limits. Replacing a file under the same name while CPA runs may leave the old code active. A restart interrupts connections. Reloading the library clears in-memory queue statistics.

**[Plugin store](https://github.com/router-for-me/CLIProxyAPI-Plugins-Store/pull/502)** · Search for `cpa-queue`, `CPA Queue`, `concurrency`, or `FIFO queue`. For a custom catalog, append this [registry](https://raw.githubusercontent.com/liao-hao/cpa-queue/main/registry.json) to your existing store sources and refresh. Verify the repository is `liao-hao/cpa-queue` before enabling the plugin.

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
            max_account_concurrency: 0
            max_queue: 10
            wait_timeout: 5s
            timezone: UTC
```

| Field | Default | Meaning |
|---|---|---|
| `max_concurrency` | `10` | Concurrent executions, 1 to 1000 |
| `max_account_concurrency` | `0` | Off at 0. Set 1 to 1000 for a limit per upstream credential. |
| `max_queue` | `10` | Waiting requests, 0 to 1000 |
| `wait_timeout` | `5s` | From 0 to 30 seconds in whole milliseconds, e.g. `500ms` |
| `timezone` | `UTC` | Time zone for daily rollovers. Accepts IANA names such as `Asia/Shanghai` or fixed offsets such as `UTC+8`, from `-12:00` to `+14:00`. `Local` is rejected. Changing it resets the daily counters. |
| `caller_aliases` | empty | Map the dashboard's 12-character caller IDs to display names. |

Set either queue capacity or wait timeout to zero to reject excess demand immediately. Lowering a limit leaves running requests intact. Existing waiters retain their original deadlines. Large queued payloads still consume host memory. Start with a short queue and observe your workload.

## Monitor and tune

Open **并发队列 · Queue** in the CPAMP sidebar or plugin manager.

- **CPAMP 2.0** sends queue, account and settings requests through [Plugin Host Bridge v1](https://cpamp-docs.seakee.dev/reference/plugin-development.html). Queue needs no admin key or saved password. Select **Reconnect** after locking the dashboard. If the CPAMP session expires, the dashboard clears its data and you need to sign in to CPAMP again. If an older plugin asks for HTTPS, update the plugin and refresh CPAMP.
- **CPAMP 1.14.14 and CPAMC 1.29.9** can reuse saved credentials. Both the panel and API must share the dashboard’s origin. Removing or changing the saved key locks a dashboard opened this way.
- For manual sign-in with CPAMP 1.x in full manager mode, enter the **CPAMP admin key**. For direct CPA access, open `/v0/resource/plugins/cpa-queue/dashboard` over HTTPS and enter the CPA management key. Restrict HTTP to CPAMP on a trusted private network.
- The dashboard uses keys in memory only and never writes them to browser storage. **Lock dashboard** clears the current view and leaves your manager login intact. Reopening the dashboard can sign you in again.
- The account list and request tables show recognized providers, for example `Codex · studio@example.com` and `Gemini · API Key · 123456789abc`. Named OpenAI-compatible providers share the display name `OpenAI Compatible`. The list includes unused enabled credentials and shows running, waiting and peak counts. Credentials without an email use a 12-character ID. Duplicate emails get an ID suffix.
- **Mask emails** hides addresses in both views while keeping the provider and credential type labels visible. **Show emails** restores addresses. The current tab remembers the toggle.
- The dashboard refreshes every two seconds while visible. Pause updates at any time. Inspect five-second peaks over the last 5, 15 or 30 minutes.
- Choose a whole-hour offset from `UTC-12` to `UTC+14`. **Use device time zone** selects the current fixed offset, including fractional hours. For daylight saving rules, set an IANA name in `config.yaml`. Settings retain the current value until you select another zone. The default `UTC` appears as `UTC+0`. Reselecting it retains the daily counters.
- **Caller labels** take precedence in all views. The CPAMP 2.0 bridge does not expose client keys or CPAMP aliases, so callers without a custom label appear as 12-character IDs. Select an ID or expand **Caller labels** in settings to enter a name. Clear it and save to restore the default display. This leaves CPAMP aliases unchanged. Never enter keys in labels.
- Other sign-in modes read the client key list from the same-origin management API about every two minutes and match callers in memory. Only full CPAMP 1.x requests aliases. Without a custom label, Queue displays the CPAMP alias, a masked key or the caller ID, in that order. Automatic names and keys stay out of plugin configuration and browser storage.
- The last 50 queue outcomes and immediate rejections stay in memory. Average wait covers admitted waiters only. Daily stats start at midnight or plugin startup, whichever came later. Restarting or replacing the library clears history.
- The public page is a static UI. Authenticated `GET /v0/management/cpa-queue/status` returns counters and short IDs. A separate management route, `GET /v0/management/cpa-queue/accounts`, returns IDs, recognized providers, credential types and available emails. The visible dashboard refreshes this mapping approximately every two minutes while polling. Masking affects display only. Authorized administrators can still retrieve the email list. The plugin keeps addresses out of configuration, statistics and browser storage.
- CPAMP 2.0 saves settings through the host's ConfigV8 API. Older panels and direct connections use `PATCH /v0/management/plugins/cpa-queue/config`. The plugin opts out of inference request bodies and does not log prompts, raw keys or headers.
- Reverse proxies should route the console, management API, `/v0/resource/plugins/` and **`/health`** to the same CPAMP service. Over plain HTTP, omitting `/health` prevents detection of CPAMP 1.x and disables manual sign-in. Use `/v0/management/` on 1.x and the configured management prefix on 2.0.

## Compatibility and support

The full [GitHub Actions rehearsal](.github/workflows/ci.yml) loads the plugin in CPA 8.1.37 on native runners for all six platforms. The Intel Mac build also passed integration tests under Rosetta on Apple Silicon. Local mock upstreams exercised two- and three-credential admission, sticky WebSocket reconnects, mixed HTTP/WS traffic, timeouts and live configuration. The plugin requires no additional server, database or Redis. CPA can continue accepting traffic after a plugin load or callback failure. Check registration and verify limits with a local test upstream after upgrades. Clients may retry 429 responses or reconnect their WebSockets.

Stars, [issues](https://github.com/liao-hao/cpa-queue/issues) and pull requests are welcome. Remove credentials and real prompt content from reports.

[MIT License](LICENSE) · Independent community plugin
