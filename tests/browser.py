"""Run the dashboard with synthetic data and optionally capture README images."""

import asyncio
import base64
import hashlib
import json
import os
import random
import secrets
from pathlib import Path

from playwright.async_api import async_playwright

ROOT = Path(__file__).resolve().parents[1]
WEB = ROOT / "web"
DASHBOARD = "/v0/resource/plugins/cpa-queue/dashboard"
PAGE = "https://queue.example.invalid" + DASHBOARD
STATUS = "/v0/management/cpa-queue/status"
KEYS = "/v0/management/api-keys"
ALIASES = "/v0/management/api-key-aliases"
DIRECTORY = "/v0/management/cpa-queue/accounts"
MAIL = {
    "accounts": [
        {
            "code": "55d012bbc53e",
            "email": "studio@example.com",
            "provider": "Codex",
            "kind": "oauth",
        },
        {"code": "350cc102cd23", "email": "research@example.org", "provider": "Codex"},
        {"code": "123456789abc", "provider": "Gemini", "kind": "api_key"},
    ]
}
CONFIG = "/v0/management/plugins/cpa-queue/config"


def snapshot():
    now = 1778672095000
    rng = random.Random(56)
    series = []
    signal = 0
    for i in range(360):
        target = (
            2
            if i < 50
            else 4
            if i < 118
            else 7
            if i < 163
            else 3
            if i < 214
            else 6
            if i < 246
            else 2
            if i < 302
            else 6
        )
        if i % 4 == 0:
            signal = rng.choice([-1, 0, 0, 1, 1, 2])
        active = max(1, min(10, target + signal))
        waiting = 0
        for start, end in [(94, 102), (145, 155), (237, 246), (318, 330), (352, 360)]:
            if start <= i < end:
                active = 10
                waiting = rng.randint(1, 4)
        series.append([now - (359 - i) * 5000, active, waiting])
    series[-1][1:] = [10, 3]

    def row(n):
        return {
            "number": n,
            "caller": f"{n:012x}",
            "label": ["Research", "Web team", "QA", "Backend", "Design"][n % 5],
            "model": ["gpt-5-codex", "gpt-5-mini", "gpt-5"][n % 3],
            "at": now - rng.randint(900, 2300),
            "waitMs": 0,
        }

    active = [
        {**row(n), "at": now - (i + 1) * 2980}
        for i, n in enumerate(range(1832, 1822, -1))
    ][::-1]
    for index, r in enumerate(active):
        r["account"] = "55d012bbc53e" if index < 6 else "350cc102cd23"
    queue = [
        {**row(n), "at": now - d, "deadline": now - d + 5000}
        for n, d in [(1833, 1820), (1834, 960), (1835, 510)]
    ]
    queue[0]["account"] = "55d012bbc53e"
    recent = [
        {
            **row(1819 - i),
            "account": "55d012bbc53e" if i % 2 == 0 else "350cc102cd23",
            "at": now - 6400 - i * 13000,
            "waitMs": 120 + 120 * i,
            "outcome": "admitted",
        }
        for i in range(19)
    ]
    recent[2].update(
        account="123456789abc", model="gemini-test", waitMs=5000, outcome="timeout"
    )
    recent[6].update(waitMs=0, outcome="full")
    return {
        "version": "0.3.6",
        "now": now,
        "timezone": "Asia/Shanghai",
        "limit": 10,
        "accountLimit": 6,
        "accounts": [
            {
                "code": "55d012bbc53e",
                "running": 6,
                "waiting": 1,
                "peak": 6,
            },
            {
                "code": "350cc102cd23",
                "running": 4,
                "waiting": 0,
                "peak": 5,
            },
        ],
        "queueLimit": 10,
        "timeoutMs": 5000,
        "daily": {
            "date": "2026-05-13",
            "since": now - 5 * 3600000,
            "peak": 10,
            "admitted": 1832,
            "queued": 74,
            "waitCount": 68,
            "waitTotalMs": 70250,
            "timedOut": 2,
            "full": 1,
            "canceled": 1,
        },
        "active": active,
        "queue": queue,
        "recent": recent,
        "series": series,
    }


# Watch even temporary writes. The simulated parent owns the auth record.
WATCH_STORAGE = """
if (location.pathname.endsWith('/dashboard')) {
  window.authReads = 0
  const storage = Storage.prototype
  const read = storage.getItem
  storage.getItem = function (name) {
    if (name === 'cli-proxy-auth') window.authReads++
    return read.call(this, name)
  }
  for (const method of ['setItem', 'removeItem', 'clear']) {
    const original = storage[method]
    storage[method] = function (name, value) {
      if (!(this === sessionStorage && name === 'cpa-queue.maskEmail' &&
            (method === 'removeItem' || (method === 'setItem' && value === '1'))))
        console.error('Unexpected dashboard storage write')
      return original.apply(this, arguments)
    }
  }
}
"""


async def watch_storage(page, errors):
    await page.add_init_script(WATCH_STORAGE)
    page.on("pageerror", lambda err: errors.append(str(err)))

    def check_write(msg):
        if msg.text == "Unexpected dashboard storage write":
            errors.append(msg.text)

    page.on("console", check_write)


def auth_record(state, encoding, host, user_agent):
    data = json.dumps({"state": state, "version": 0}, ensure_ascii=False)
    if encoding == "plain":
        return data
    suffix = {"cpamp": f"v2|{host}", "cpamc": host, "v1": f"{host}|{user_agent}"}[
        encoding
    ]
    mask = f"cli-proxy-api-webui::secure-storage|{suffix}".encode()
    payload = bytes(b ^ mask[i % len(mask)] for i, b in enumerate(data.encode()))
    version = "v1" if encoding == "v1" else "v2"
    return f"enc::{version}::" + base64.b64encode(payload).decode()


async def linked_dashboard(browser, html):
    ctx = await browser.new_context(
        locale="en", viewport={"width": 1080, "height": 860}
    )
    page = await ctx.new_page()
    page.set_default_timeout(6000)
    errors, requests, writes = [], [], []
    await watch_storage(page, errors)
    token = secrets.token_hex(16)
    stats = snapshot()
    keys = ["sk-ab" + secrets.token_hex(10) + "8f2a", secrets.token_hex(18), "tiny"]
    aliases = [
        {"apiKeyHash": hashlib.sha256(value.encode()).hexdigest(), "alias": label}
        for value, label in zip(keys, ["Studio", "Automatic", "tiny"])
    ]
    for idx, value in enumerate(keys):
        caller = hashlib.sha256(b"cli-proxy-api:caller-scope:v1\0" + value.encode())
        stats["active"][idx].update(caller=caller.hexdigest()[:12], label="")
    stats["active"][1]["label"] = "Manual"
    stats["active"][3]["label"] = ""

    config = {
        "max_concurrency": 10,
        "max_account_concurrency": 6,
        "max_queue": 10,
        "wait_timeout": "5s",
        "timezone": "Asia/Shanghai",
    }
    plus = True
    failure = None

    async def serve(route):
        req = route.request
        if req.url.endswith("/management.html"):
            return await route.fulfill(content_type="text/html", body="<main></main>")
        if req.url.endswith("/dashboard"):
            return await route.fulfill(
                content_type="text/html; charset=utf-8", body=html
            )
        if req.url.endswith("/health"):
            assert "authorization" not in req.headers
            return await route.fulfill(
                json={"service": "cpa-manager-plus" if plus else "cpa"}
            )
        path = next(
            (
                p
                for p in (STATUS, CONFIG, DIRECTORY, KEYS, ALIASES)
                if req.url == origin + p
            ),
            None,
        )
        if not path:
            if "authorization" in req.headers:
                errors.append("Unexpected request with credentials")
            return await route.abort()
        requests.append(path)
        if req.headers.get("authorization") != "Bearer " + token:
            return await route.fulfill(status=401)
        if failure and path == failure[0]:
            return await route.fulfill(status=failure[1])
        if path in (KEYS, ALIASES):
            assert req.method == "GET" and (plus or path != ALIASES)
            return await route.fulfill(
                json={"api-keys": keys} if path == KEYS else {"items": aliases}
            )
        if req.method == "PATCH":
            assert path == CONFIG
            writes.append(list(req.post_data_json))
            config.update(req.post_data_json)
            stats["accountLimit"] = config["max_account_concurrency"]
        return await route.fulfill(
            json={STATUS: stats, CONFIG: config, DIRECTORY: MAIL}[path]
        )

    await ctx.route("**/*", serve)
    host = "queue.example.invalid:8443"
    origin = "http://" + host
    await page.goto(origin + "/management.html")
    ua = await page.evaluate("navigator.userAgent")
    frame = page.frame_locator("iframe")

    async def save_record(encoding="plain", **fields):
        # Multibyte data before the key exercises UTF-8 byte alignment.
        state = {
            "apiBase": origin + "/管理",
            "managementKey": token,
            "rememberPassword": True,
            **fields,
        }
        raw = auth_record(state, encoding, host, ua)
        await page.evaluate(
            """raw => {
          window.saved = raw
          localStorage.setItem('cli-proxy-auth', raw)
        }""",
            raw,
        )

    async def open_queue(encoding="plain", **fields):
        await page.evaluate("document.querySelector('iframe')?.remove()")
        await save_record(encoding, **fields)
        requests.clear()
        await page.evaluate(
            """url => {
          const el = document.createElement('iframe')
          el.width = 980
          el.height = 760
          el.src = url
          document.body.append(el)
        }""",
            origin + DASHBOARD,
        )

    async def locked():
        await frame.locator("#signin").wait_for()
        assert not await frame.locator("#dashboard").is_visible()
        assert not await frame.locator("#editor").is_visible()
        assert await frame.locator("#accountRows .accountRow").count() == 0
        assert "@example." not in await frame.locator("main").inner_html()
        assert not await frame.locator("#key").input_value()

    # The manager also works on trusted HTTP networks, after /health detection.
    await open_queue(
        "cpamp",
        apiBase=origin,
        sessionPanelBase=origin,
        sessionMode="manager_embedded",
        serverVersion="版本 🧪",
    )
    await frame.locator("#dashboard").wait_for()
    assert "Using panel sign-in" in await frame.locator("#version").inner_text()
    assert not await frame.locator("#signin").is_visible()
    assert await frame.locator("#signout").is_visible()
    await frame.locator("#maskEmail").wait_for()
    first = frame.locator("#items .caller").first
    await first.filter(has_text="Studio").wait_for()
    assert requests[:3] == [CONFIG, STATUS, DIRECTORY]
    assert requests.count(KEYS) == requests.count(ALIASES) == 1
    assert (await frame.locator("#items .caller").all_text_contents())[:4] == [
        "Studio",
        "Manual",
        "••••",
        stats["active"][3]["caller"],
    ]
    await first.click()
    await frame.locator("#save:enabled").wait_for()
    assert (
        await frame.locator("#aliasRows input").first.get_attribute("placeholder")
        == "Studio"
    )
    assert await frame.locator("#aliasRows span").first.inner_text() == "sk-ab••••8f2a"
    markup = await frame.locator("body").inner_html()
    assert not any(k in markup for k in keys)
    await frame.locator("#aliasRows input").first.fill(keys[1])
    await frame.locator("#save").click()
    await frame.locator("#formError").wait_for()
    assert not writes
    await frame.locator("#aliasRows button").first.click()
    assert not await frame.locator("#aliasRows input").first.input_value()
    await frame.locator("#discard").click()
    assert "studio@example.com" in await frame.locator("#accountRows").inner_text()
    await frame.locator("#maskEmail").click()
    assert "studio@example.com" not in await frame.locator("main").inner_html()
    await frame.locator("#settings").click()
    await frame.locator("#cfgAccount").fill("8")
    await frame.locator("#save").click()
    await frame.locator("#editor").wait_for(state="hidden")
    assert "max_account_concurrency" in writes[0]
    assert "caller_aliases" not in writes[0]
    failure = (ALIASES, 404)
    await open_queue("cpamp")
    await first.filter(has_text="sk-ab••••8f2a").wait_for()
    failure = (KEYS, 403)
    await open_queue("cpamp")
    await first.filter(has_text=stats["active"][0]["caller"]).wait_for()
    await frame.locator("#maskEmail").wait_for()
    # Manual labels work without the optional key directory.
    await first.click()
    await frame.locator("#save:enabled").wait_for()
    await frame.locator("#aliasRows input").first.fill("Example")
    await frame.locator("#save").click()
    await frame.locator("#editor").wait_for(state="hidden")
    assert config["caller_aliases"] == {stats["active"][0]["caller"]: "Example"}
    assert requests.count(KEYS) == 1
    failure = None
    await open_queue("cpamp", apiBase=origin, sessionPanelBase=origin)
    await frame.locator("#dashboard").wait_for()
    assert "8 per account" in await frame.locator("#accountPolicy").inner_text()
    await frame.locator("#maskEmail").wait_for()
    assert await frame.locator("#maskEmail").inner_text() == "Show emails"
    assert "@example." not in await frame.locator("main").inner_html()
    await frame.locator("#maskEmail").click()
    assert "studio@example.com" in await frame.locator("#accountRows").inner_text()
    await frame.locator("#refresh").click()
    # Hold two status reads across pause/resume. The abandoned read finishes
    # first and must neither mark the dashboard offline nor clear its successor.
    result = await frame.locator("#refresh").evaluate(
        """async (button, data) => {
          const original = window.fetch
          const reads = []
          window.fetch = (path, options) => path.endsWith('/status')
            ? new Promise(resolve => reads.push(resolve)) : original(path, options)
          const tick = () => new Promise(resolve => setTimeout(resolve, 0))
          button.click()
          button.click()
          button.click()
          if (reads.length !== 2) throw Error('Resume did not refresh immediately')
          reads[0]({ok:true, json:async () => ({})})
          await tick()
          const live = document.querySelector('#liveText').textContent
          document.dispatchEvent(new Event('visibilitychange'))
          if (reads.length !== 2) throw Error('Lost the current controller')
          data.queue[2].at = data.now - 4200
          data.timezone = 'Invalid/Zone'
          let attempts = 0
          const formatter = Intl.DateTimeFormat
          Intl.DateTimeFormat = new Proxy(formatter, {
            construct(target, args) {
              if (args[1]?.timeZone === data.timezone) attempts++
              return Reflect.construct(target, args)
            }
          })
          reads[1]({ok:true, json:async () => data})
          await tick()
          button.click()
          Intl.DateTimeFormat = formatter
          window.fetch = original
          return [live, attempts, document.querySelector('#longest').textContent]
        }""",
        stats,
    )
    assert result == ["Live", 1, "4.2"], result
    assert "UTC" in await frame.locator("#since").inner_text()
    # Real cross-document storage events must lock even when polling is paused.
    await save_record("cpamp", managementKey="")
    await locked()
    assert "session ended" in await frame.locator("#authError").inner_text()
    await open_queue("cpamp")
    await frame.locator("#maskEmail").wait_for()
    await page.evaluate("localStorage.clear()")
    await locked()
    await open_queue("cpamp")
    await frame.locator("#maskEmail").wait_for()
    await save_record("cpamp", serverVersion="changed")
    await frame.locator("#settings").click()
    await frame.locator("#save:enabled").wait_for()
    await save_record("cpamp", managementKey=secrets.token_hex(16))
    await locked()

    await open_queue("cpamp")
    await frame.locator("#maskEmail").wait_for()
    failure = (CONFIG, 401)
    await frame.locator("#settings").click()
    await locked()
    failure = (CONFIG, 403)
    await open_queue("cpamp")
    await locked()
    assert requests == [CONFIG]
    failure = (STATUS, 503)
    await open_queue("cpamp")
    await locked()
    assert requests == [CONFIG, STATUS]
    failure = None
    await frame.locator("#key").fill(token)
    await frame.locator("#enter").click()
    await frame.locator("#maskEmail").wait_for()
    await page.evaluate("localStorage.clear()")
    await frame.locator("#signout").click()
    await locked()

    # Plain HTTP without the manager must neither read nor submit a key.
    plus = False
    await open_queue("cpamc")
    await locked()
    assert await frame.locator("#key").is_disabled()
    assert await frame.locator("#enter").is_disabled()
    assert "HTTPS" in await frame.locator("#authHelp").inner_text()
    assert await frame.locator("body").evaluate("() => window.authReads") == 0
    assert not requests

    origin = "https://" + host
    await page.goto(origin + "/management.html")
    for encoding, base in [("cpamc", origin + "/管理"), ("v1", "/"), ("plain", "")]:
        # A Unicode space around the key must survive decoding and trim cleanly.
        await open_queue(encoding, apiBase=base, managementKey="\u3000" + token)
        await frame.locator("#maskEmail").wait_for()
        assert await page.evaluate(
            "localStorage.getItem('cli-proxy-auth') === window.saved"
        )
        await first.filter(has_text="sk-ab••••8f2a").wait_for()
        assert requests[:3] == [STATUS, DIRECTORY, KEYS] and ALIASES not in requests
        assert await frame.locator("#signout").is_visible()
    await frame.locator("#signout").click()
    assert await page.evaluate(
        "localStorage.getItem('cli-proxy-auth') === window.saved"
    )
    await save_record("cpamc")
    await frame.locator("body").evaluate(
        "() => document.dispatchEvent(new Event('visibilitychange'))"
    )
    await locked()
    assert await frame.locator("body").evaluate("() => window.authReads") == 1
    assert requests == [STATUS, DIRECTORY, KEYS]
    assert await page.evaluate("localStorage.length === 1 && !sessionStorage.length")

    for fields in [
        {"apiBase": "https://other.example.invalid"},
        {"apiBase": "//other.example.invalid"},
        {"apiBase": "http://" + host},
        {"apiBase": "https://queue.example.invalid"},
        {"apiBase": "invalid address"},
        {"sessionPanelBase": "https://other.example.invalid"},
        {"isAuthenticated": False},
        {"managementKey": "  "},
        {"managementKey": 123},
    ]:
        await open_queue("cpamc", **fields)
        await locked()
        assert not requests
    await open_queue("cpamp", sessionMode="external_panel", sessionPanelBase=origin)
    await frame.locator("#maskEmail").wait_for()
    assert requests[:2] == [STATUS, DIRECTORY]
    await page.evaluate("localStorage.setItem('cli-proxy-auth', 'enc::v2::!')")
    await locked()
    await open_queue("cpamc", managementKey=secrets.token_hex(16))
    await locked()
    await frame.locator("#authError").wait_for()
    assert requests == [STATUS]
    # Simulate a bfcache restore after the manager has updated its login.
    await frame.locator("body").evaluate(
        "() => dispatchEvent(new PageTransitionEvent('pagehide', {persisted:true}))"
    )
    await save_record("cpamc")
    await frame.locator("body").evaluate(
        "() => dispatchEvent(new PageTransitionEvent('pageshow', {persisted:true}))"
    )
    await frame.locator("#maskEmail").wait_for()
    await first.filter(has_text="sk-ab••••8f2a").wait_for()
    assert requests == [STATUS, STATUS, DIRECTORY, KEYS]
    assert not errors, errors
    await ctx.close()
    print(
        "PASS read-only CPAMP/CPAMC login, transport, origin, logout, lock, recovery and settings"
    )


async def test():
    token = secrets.token_hex(16)
    html = (
        (WEB / "index.html")
        .read_text()
        .replace(
            "/*QUEUE_JS*/",
            (WEB / "sha256.js").read_text() + "\n" + (WEB / "app.js").read_text(),
        )
        .replace("/*QUEUE_CSS*/", (WEB / "style.css").read_text())
    )
    state = snapshot()
    config = {
        "max_concurrency": 10,
        "max_account_concurrency": 6,
        "max_queue": 10,
        "wait_timeout": "5s",
        "timezone": "Asia/Shanghai",
    }
    calls = []
    directories = []

    async def mock(route):
        req = route.request
        if req.url == PAGE:
            return await route.fulfill(
                content_type="text/html; charset=utf-8", body=html
            )
        if req.url.endswith("/health"):
            return await route.fulfill(json={"service": "cpa-manager-plus"})
        if req.url.endswith((STATUS, CONFIG, DIRECTORY, KEYS, ALIASES)):
            if req.headers.get("authorization") != "Bearer " + token:
                return await route.fulfill(status=401)
            if req.url.endswith((KEYS, ALIASES)):
                return await route.fulfill(json={"api-keys": [], "items": []})
            if req.url.endswith(DIRECTORY):
                directories.append(1)
                return await route.fulfill(json=MAIL)
            if req.url.endswith(STATUS):
                calls.append(1)
                return await route.fulfill(json=state)
            if req.method == "PATCH":
                config.update(req.post_data_json)
                state.update(
                    limit=config["max_concurrency"],
                    accountLimit=config["max_account_concurrency"],
                    timeoutMs=int(config["wait_timeout"][:-2]),
                    queueLimit=config["max_queue"],
                    timezone=config["timezone"],
                )
            return await route.fulfill(json=config)
        return await route.abort()

    async with async_playwright() as pw:
        browser = await pw.chromium.launch(
            channel=os.getenv("CHROME_CHANNEL", "chrome") or None, headless=True
        )
        page = await browser.new_page(
            locale="zh-CN",
            timezone_id="Asia/Kolkata",
            viewport={"width": 1260, "height": 956},
        )
        page.set_default_timeout(5000)
        await page.route("**/*", mock)
        errors = []
        await watch_storage(page, errors)

        async def shot(file):
            if os.getenv("SCREENSHOTS"):
                await page.screenshot(
                    path=str(Path(os.environ["SCREENSHOTS"]) / (file + ".png")),
                    animations="disabled",
                )

        async def fit():
            assert await page.evaluate(
                "document.documentElement.scrollWidth <= innerWidth"
            )

        await page.goto(PAGE)
        await page.fill("#key", "incorrect")
        await page.click("#enter")
        await page.locator("#authError").wait_for()
        await page.fill("#key", token)
        await page.click("#enter")
        await page.locator("#dashboard").wait_for()
        await fit()
        await page.locator("#maskEmail").wait_for()
        gemini = "Gemini · API Key · 123456789abc"
        codex = "Codex · studio@example.com"
        assert await page.locator("#accountRows .accountName").all_text_contents() == [
            codex,
            "Codex · research@example.org",
            gemini,
        ]
        assert codex in await page.locator("#items tr").first.inner_text()
        assert await page.locator("#maskEmail").inner_text() == "脱敏"
        await shot("dashboard")
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        assert await page.locator("#accountsEditor").count() == 0
        zone = page.locator("#cfgZone")
        custom_zone = page.locator("#cfgCustomZone")
        assert await zone.input_value() == "Asia/Shanghai"
        assert not await custom_zone.is_visible()
        await page.mouse.move(0, 0)
        await shot("settings")
        await zone.select_option("Asia/Tokyo")
        await page.click("#save")
        await page.locator("#editor").wait_for(state="hidden")
        assert config["timezone"] == "Asia/Tokyo"
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        assert await zone.input_value() == "Asia/Tokyo"
        await page.click("#useLocalZone")
        assert await zone.input_value() == "__custom__"
        assert await custom_zone.is_visible()
        assert await custom_zone.input_value() in ("Asia/Kolkata", "Asia/Calcutta")
        await custom_zone.fill("UTC+8:60")
        await page.click("#save")
        await page.locator("#formError").wait_for()
        assert config["timezone"] == "Asia/Tokyo"
        await custom_zone.fill("UTC+8")
        await page.click("#save")
        await page.locator("#editor").wait_for(state="hidden")
        assert config["timezone"] == "UTC+8"
        fixed_time = await page.evaluate(
            """ms => new Date(ms + 8 * 3600000).toISOString().slice(11, 19)""",
            state["daily"]["since"],
        )
        assert f"{fixed_time} 起 · UTC+8" in await page.locator("#since").inner_text()
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        assert await zone.input_value() == "__custom__"
        assert await custom_zone.is_visible()
        assert await custom_zone.input_value() == "UTC+8"
        await page.click("#discard")
        await page.click("#locale")
        await page.mouse.move(0, 0)
        await shot("dashboard-en")
        await page.click("#refresh")
        total = len(calls)
        await page.wait_for_timeout(2300)
        assert len(calls) == total
        await page.click('[data-span="5"]')
        hover_result = await page.evaluate(
            """async () => {
              const box = document.querySelector('#plotArea')
              const graph = document.querySelector('#chart')
              const tip = document.querySelector('#tip')
              const paths = Array.from(graph.querySelectorAll('path'))
              let childMutations = 0
              const observer = new MutationObserver(records => {
                for (const r of records) {
                  if (r.type === 'childList') childMutations++
                }
              })
              observer.observe(graph, { childList: true, subtree: true })
              const rect = box.getBoundingClientRect()
              const nextFrame = () => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
              for (let i = 0; i < 20; i++) {
                const x = rect.left + 40 + i * 10
                box.dispatchEvent(new PointerEvent('pointermove', { clientX: x, clientY: rect.top + 40, bubbles: true }))
              }
              await nextFrame()
              const firstVisible = !tip.hidden
              const firstText = tip.textContent
              const x2 = rect.left + rect.width - 40
              for (let i = 0; i < 10; i++) {
                box.dispatchEvent(new PointerEvent('pointermove', { clientX: x2 - i * 2, clientY: rect.top + 40, bubbles: true }))
              }
              await nextFrame()
              const secondText = tip.textContent
              // Queue a pointermove frame and immediately cancel with pointerleave.
              box.dispatchEvent(new PointerEvent('pointermove', { clientX: rect.left + 80, clientY: rect.top + 40, bubbles: true }))
              box.dispatchEvent(new PointerEvent('pointerleave', { bubbles: true }))
              await nextFrame()
              const hiddenAfterLeave = tip.hidden
              const overlayAfterLeave = graph.querySelector('g')?.getAttribute('display')
              const samePaths = paths.length > 0 && Array.from(graph.querySelectorAll('path')).every((p, idx) => p === paths[idx])
              observer.disconnect()
              return { firstVisible, firstText, secondText, hiddenAfterLeave, overlayAfterLeave, samePaths, childMutations }
            }"""
        )
        assert hover_result["firstVisible"], hover_result
        assert hover_result["firstText"] and hover_result["secondText"], hover_result
        assert hover_result["firstText"] != hover_result["secondText"], hover_result
        assert hover_result["hiddenAfterLeave"], hover_result
        assert hover_result["overlayAfterLeave"] == "none", hover_result
        assert hover_result["samePaths"], hover_result
        assert hover_result["childMutations"] == 0, hover_result
        await page.locator("#plotArea").press("ArrowLeft")
        assert await page.locator("#tip").is_visible()
        await page.locator("#plotArea").press("Escape")
        assert not await page.locator("#tip").is_visible()
        await page.locator("#plotArea").press("ArrowLeft")
        assert await page.locator("#tip").is_visible()
        await page.click('[data-view="recent"]')
        assert gemini in await page.locator("#items").inner_text()
        await page.click("#next")
        assert await page.locator("#items tr").count() == 9
        await page.click("#prev")
        await page.emulate_media(color_scheme="dark")
        await page.click("#refresh")
        await page.click("#locale")
        await page.click('[data-span="30"]')
        await page.mouse.move(0, 0)
        await shot("history")
        await page.click('[data-view="queue"]')
        await page.set_viewport_size({"width": 390, "height": 1016})
        await fit()
        await shot("mobile")
        await page.locator("#items button").first.click()
        label = page.locator("#aliasRows .alias-row input:nth-child(2)").first
        await label.fill("team:SK-redacted")
        await page.click("#save")
        await page.locator("#formError").wait_for()
        assert "caller_aliases" not in config
        await label.fill("task-123456")
        await page.locator("#cfgQueue").fill("4")
        await page.locator("#cfgAccount").fill("7")
        await page.click("#save")
        await page.locator("#editor").wait_for(state="hidden")
        assert config["max_queue"] == 4 and list(config["caller_aliases"].values()) == [
            "task-123456"
        ]
        assert config["max_account_concurrency"] == 7
        assert "account_aliases" not in config and "@example." not in str(config)
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        await page.click("#aliases summary")
        assert await label.input_value() == "task-123456"
        await page.locator("#aliasRows button").first.click()
        await page.click("#save")
        await page.locator("#editor").wait_for(state="hidden")
        assert config["caller_aliases"] is None
        await page.click("#maskEmail")
        assert await page.locator("#maskEmail").inner_text() == "取消脱敏"
        for section in ("queue", "active", "recent"):
            await page.click(f'[data-view="{section}"]')
            assert "@example." not in await page.content()
            assert (
                "Codex · s***@*** · c53e" in await page.locator("#items").inner_text()
            )
        assert gemini in await page.locator("#accountRows").inner_text()
        assert gemini in await page.locator("#items").inner_text()
        await page.click("#maskEmail")
        assert "studio@example.com" in await page.locator("#items").inner_text()
        assert len(directories) == 1
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        config["max_queue"] = 1
        await page.click("#save")
        await page.locator("#formError").wait_for()
        assert config["max_queue"] == 1
        await page.click("#discard")
        assert not await page.evaluate("localStorage.length || sessionStorage.length")
        for width in (320, 360, 412, 768, 1024, 1440):
            await page.set_viewport_size({"width": width, "height": 820})
            await fit()
        await page.click("#signout")
        assert await page.locator("#key").input_value() == ""
        assert not await page.evaluate("localStorage.length || sessionStorage.length")
        assert token not in await page.content()
        assert "@example." not in await page.content()
        assert not errors, errors
        await focus_and_reconciliation(browser, html)
        await linked_dashboard(browser, html)
        await browser.close()
    print(
        "PASS bilingual dashboard, widths, themes, session, chart, paging, email masking, time zones, caller labels, conflicts"
    )


async def focus_and_reconciliation(browser, html):
    ctx = await browser.new_context(
        locale="en", viewport={"width": 1260, "height": 900}
    )
    page = await ctx.new_page()
    page.set_default_timeout(8000)
    token = secrets.token_hex(16)
    state = snapshot()
    errors = []
    status_polls = []
    await watch_storage(page, errors)

    async def serve(route):
        req = route.request
        if req.url == PAGE:
            return await route.fulfill(
                content_type="text/html; charset=utf-8", body=html
            )
        if req.url.endswith("/health"):
            return await route.fulfill(json={"service": "cpa-manager-plus"})
        if req.url.endswith((STATUS, CONFIG, DIRECTORY, KEYS, ALIASES)):
            if req.headers.get("authorization") != "Bearer " + token:
                return await route.fulfill(status=401)
            if req.url.endswith((KEYS, ALIASES)):
                return await route.fulfill(json={"api-keys": [], "items": []})
            if req.url.endswith(DIRECTORY):
                return await route.fulfill(json=MAIL)
            if req.url.endswith(STATUS):
                status_polls.append(1)
                state["now"] += 2000
                state["accounts"][0]["peak"] = 6 + len(status_polls)
                return await route.fulfill(json=state)
            return await route.fulfill(
                json={
                    "max_concurrency": 10,
                    "max_account_concurrency": 6,
                    "max_queue": 10,
                    "wait_timeout": "5s",
                    "timezone": "Asia/Shanghai",
                }
            )
        return await route.abort()

    await ctx.route("**/*", serve)
    await page.goto(PAGE)
    await page.fill("#key", token)
    await page.click("#enter")
    await page.locator("#dashboard").wait_for()
    await page.locator("#maskEmail").wait_for()

    # Focus a caller button and verify it stays focused with zero blur events
    # across 3 real 2-second live poll cycles, while reusing thead and account rows.
    await page.evaluate(
        """() => {
          const btn = document.querySelectorAll('#items button.caller')[2]
          btn.focus()
          window._savedBtn = btn
          window._savedHead = document.querySelector('#heads tr')
          window._savedAccounts = Array.from(document.querySelectorAll('#accountRows .accountRow'))
          window._blurs = 0
          btn.addEventListener('blur', () => { window._blurs++ })
        }"""
    )
    baseline_polls = len(status_polls)
    while len(status_polls) < baseline_polls + 3:
        await page.wait_for_timeout(200)
    await page.wait_for_timeout(150)

    retained = await page.evaluate(
        """() => {
          const accounts = Array.from(document.querySelectorAll('#accountRows .accountRow'))
          return {
            sameFocus: document.activeElement === window._savedBtn,
            blurs: window._blurs,
            sameHead: document.querySelector('#heads tr') === window._savedHead,
            sameAccounts:
              accounts.length === window._savedAccounts.length &&
              accounts.every((el, idx) => el === window._savedAccounts[idx]),
            firstAccountText: accounts[0]?.textContent || '',
          }
        }"""
    )
    assert retained["sameFocus"], retained
    assert retained["blurs"] == 0, retained
    assert retained["sameHead"], retained
    assert retained["sameAccounts"], retained
    assert f"Peak today {6 + len(status_polls)}" in retained["firstAccountText"], retained

    async def trigger_refresh():
        before = len(status_polls)
        await page.evaluate("() => document.dispatchEvent(new Event('visibilitychange'))")
        while len(status_polls) == before:
            await page.wait_for_timeout(50)
        await page.wait_for_timeout(100)

    # 1) Middle focused row departs -> focus moves to next row's button.caller.
    await page.evaluate(
        "() => document.querySelectorAll('#items button.caller')[2].focus()"
    )
    next_row_key = f"active:{state['active'][3]['number']}"
    state["active"].pop(2)
    await trigger_refresh()
    focused_key = await page.evaluate(
        "() => document.activeElement?.closest('tr')?.dataset.rowKey || ''"
    )
    assert focused_key == next_row_key, (focused_key, next_row_key)

    # 2) Last focused row departs -> focus moves to previous row's button.caller.
    await page.evaluate(
        """() => {
          const btns = document.querySelectorAll('#items button.caller')
          btns[btns.length - 1].focus()
        }"""
    )
    prev_row_key = f"active:{state['active'][-2]['number']}"
    state["active"].pop()
    await trigger_refresh()
    focused_key = await page.evaluate(
        "() => document.activeElement?.closest('tr')?.dataset.rowKey || ''"
    )
    assert focused_key == prev_row_key, (focused_key, prev_row_key)

    # 3) All rows depart -> focus moves to active tab button in #tabs.
    state["active"].clear()
    await trigger_refresh()
    focused_tab = await page.evaluate(
        """() => {
          const el = document.activeElement
          return el?.matches('#tabs [data-view][aria-pressed="true"]') ? el.dataset.view : ''
        }"""
    )
    assert focused_tab == "active", focused_tab

    assert not errors, errors
    await ctx.close()
    print(
        "PASS live table focus retention, account row reuse, and departing row focus restoration"
    )


if __name__ == "__main__":
    asyncio.run(test())
