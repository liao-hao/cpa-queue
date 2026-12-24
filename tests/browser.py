"""Run the dashboard with synthetic data and optionally capture README images."""

import asyncio
import os
import random
import secrets
from pathlib import Path

from playwright.async_api import async_playwright

ROOT = Path(__file__).resolve().parents[1]
WEB = ROOT / "web"
PAGE = "https://queue.example.invalid/v0/resource/plugins/cpa-queue/dashboard"
STATUS = "/v0/management/cpa-queue/status"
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
        "version": "0.3.3",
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


async def linked_dashboard(browser, html):
    # Exercise the documented host request contract. The iframe must work
    # without any key or direct fetch, even if the host attaches a little late.
    origin = "https://queue.example.invalid"
    panel = origin + "/management.html"
    ctx = await browser.new_context(
        locale="en", viewport={"width": 1080, "height": 860}
    )
    page = await ctx.new_page()
    page.set_default_timeout(6000)
    errors, direct = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))

    async def serve(route):
        if route.request.url == panel:
            return await route.fulfill(content_type="text/html", body="<main></main>")
        if route.request.url == PAGE:
            return await route.fulfill(
                content_type="text/html; charset=utf-8", body=html
            )
        if route.request.url.endswith((STATUS, CONFIG, DIRECTORY)):
            direct.append(route.request.method)
        return await route.abort()

    await ctx.route("**/*", serve)
    await page.goto(panel)
    await page.evaluate(
        """([url,status,data,directory,mail])=>{
        window.stats=data
        window.config={max_concurrency:10,max_account_concurrency:6,max_queue:10,wait_timeout:'5s',timezone:'Asia/Shanghai'}
        window.writes=[]
        window.openQueue=()=>{
          document.querySelector('iframe')?.remove()
          const el=document.createElement('iframe')
          el.width=980;el.height=760;el.src=url
          document.body.append(el)
        }
        window.link = () => {
          const valid = w=>w===document.querySelector('iframe')?.contentWindow
          window.__CPAMP_PLUGIN_HOST__={
            version:1,getBridgeContext(w){
              if(!valid(w)) return null
              return {version:1,mode:'full-web',pluginId:window.other?'other':'cpa-queue',capabilities:['config','plugin-routes','host-request']}
            },
            async request(w, req){
              if(!valid(w) || req.headers?.Authorization) throw Error('Invalid caller')
              if(window.expired)return {status:401,ok:false,body:''}
              if(window.unavailable)return {status:503,ok:false,body:''}
              if(req.target==='route' && req.path===directory && req.method==='GET')
                return {status:200,ok:true,body:JSON.stringify(mail)}
              if(req.target==='route' && req.path===status && req.method==='GET'){
                return {status:200,ok:true,body:JSON.stringify(stats)}
              }
              if(req.target!=='config'||req.path) throw Error('Unexpected request')
              if(req.method==='PATCH'){
                const obj=JSON.parse(req.body)
                window.writes.push(Object.keys(obj))
                Object.assign(config,obj)
                stats.accountLimit=obj.max_account_concurrency
                return {status:200,ok:true,body:''}
              }
              return {status:200,ok:true,body:JSON.stringify(config)}
            }
          }
        }
        openQueue()
        setTimeout(window.link,90)
    }""",
        [PAGE, STATUS, snapshot(), DIRECTORY, MAIL],
    )
    frame = page.frame_locator("iframe")
    await frame.locator("#dashboard").wait_for()
    assert "CPAMP" in await frame.locator("#version").inner_text()
    assert not await frame.locator("#signin").is_visible()
    assert not await frame.locator("#signout").is_visible()
    await frame.locator("#maskEmail").wait_for()
    assert "studio@example.com" in await frame.locator("#accountRows").inner_text()
    await frame.locator("#maskEmail").click()
    assert "studio@example.com" not in await frame.locator("main").inner_html()
    await frame.locator("#settings").click()
    await frame.locator("#cfgAccount").fill("8")
    await frame.locator("#save").click()
    await frame.locator("#editor").wait_for(state="hidden")
    assert "max_account_concurrency" in (await page.evaluate("window.writes"))[0]
    await page.evaluate("window.openQueue()")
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
        """async button => {
          const host = parent.__CPAMP_PLUGIN_HOST__
          const original = host.request
          const reads = []
          host.request = (w, req) => req.path?.endsWith('/status')
            ? new Promise(resolve => reads.push(resolve)) : original(w, req)
          const tick = () => new Promise(resolve => setTimeout(resolve, 0))
          button.click()
          button.click()
          button.click()
          if (reads.length !== 2) throw Error('Resume did not refresh immediately')
          reads[0]({ok:true, status:200, body:'{}'})
          await tick()
          const live = document.querySelector('#liveText').textContent
          document.dispatchEvent(new Event('visibilitychange'))
          if (reads.length !== 2) throw Error('Lost the current controller')
          const data = structuredClone(parent.stats)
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
          reads[1]({ok:true, status:200, body:JSON.stringify(data)})
          await tick()
          button.click()
          Intl.DateTimeFormat = formatter
          host.request = original
          return [live, attempts, document.querySelector('#longest').textContent]
        }"""
    )
    assert result == ["Live", 1, "4.2"], result
    assert "UTC" in await frame.locator("#since").inner_text()
    await page.evaluate("delete window.__CPAMP_PLUGIN_HOST__")
    await frame.locator("#signin").wait_for()
    assert not await frame.locator("#dashboard").is_visible()
    assert await frame.locator("#accountRows .accountRow").count() == 0
    assert "@example." not in await frame.locator("main").inner_html()
    assert not await frame.locator("#key").input_value()
    await page.evaluate("window.link(); window.other=true; window.openQueue()")
    await frame.locator("#signin").wait_for()
    await page.evaluate(
        "window.other=false; window.unavailable=true; window.openQueue()"
    )
    await frame.locator("#connecting[data-i=connectingRetry]").wait_for()
    assert not await frame.locator("#signin").is_visible()
    await page.evaluate("window.unavailable=false")
    await frame.locator("#dashboard").wait_for(timeout=12000)
    await page.evaluate("window.expired=true")
    await frame.locator("#settings").click()
    await frame.locator("#signin").wait_for()
    assert not await frame.locator("#editor").is_visible()
    assert not await page.evaluate("localStorage.length || sessionStorage.length")
    assert not errors and not direct, (errors, direct)
    await ctx.close()
    print(
        "PASS CPAMP repeated visits, saved settings, revocation, host identity, network recovery and expiry"
    )


async def test():
    token = secrets.token_hex(16)
    html = (
        (WEB / "index.html")
        .read_text()
        .replace("/*QUEUE_JS*/", (WEB / "app.js").read_text())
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
        if req.url.endswith((STATUS, CONFIG, DIRECTORY)):
            if req.headers.get("authorization") != "Bearer " + token:
                return await route.fulfill(status=401)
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
                )
            return await route.fulfill(json=config)
        return await route.abort()

    async with async_playwright() as pw:
        browser = await pw.chromium.launch(
            channel=os.getenv("CHROME_CHANNEL", "chrome") or None, headless=True
        )
        page = await browser.new_page(
            locale="zh-CN", viewport={"width": 1260, "height": 956}
        )
        page.set_default_timeout(5000)
        await page.route("**/*", mock)
        errors = []
        page.on("pageerror", lambda err: errors.append(str(err)))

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
        await page.mouse.move(0, 0)
        await shot("settings")
        await page.click("#discard")
        await page.click("#locale")
        await page.mouse.move(0, 0)
        await shot("dashboard-en")
        await page.click("#refresh")
        total = len(calls)
        await page.wait_for_timeout(2300)
        assert len(calls) == total
        await page.click('[data-span="5"]')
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
        await linked_dashboard(browser, html)
        await browser.close()
    print(
        "PASS bilingual dashboard, widths, themes, session, chart, paging, email masking, caller labels, conflicts"
    )


if __name__ == "__main__":
    asyncio.run(test())
