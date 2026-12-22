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
    queue = [
        {**row(n), "at": now - d, "deadline": now - d + 5000}
        for n, d in [(1833, 1820), (1834, 960), (1835, 510)]
    ]
    recent = [
        {
            **row(1819 - i),
            "at": now - 6400 - i * 13000,
            "waitMs": 120 + 120 * i,
            "outcome": "admitted",
        }
        for i in range(19)
    ]
    recent[2].update(waitMs=5000, outcome="timeout")
    recent[6].update(waitMs=0, outcome="full")
    return {
        "version": "0.2.0",
        "now": now,
        "timezone": "Asia/Shanghai",
        "limit": 10,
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
        "max_queue": 10,
        "wait_timeout": "5s",
        "timezone": "Asia/Shanghai",
    }
    calls = []

    async def mock(route):
        req = route.request
        if req.url == PAGE:
            return await route.fulfill(
                content_type="text/html; charset=utf-8", body=html
            )
        if req.url.endswith("/health"):
            return await route.fulfill(json={"service": "cpa-manager-plus"})
        if req.url.endswith((STATUS, CONFIG)):
            if req.headers.get("authorization") != "Bearer " + token:
                return await route.fulfill(status=401)
            if req.url.endswith(STATUS):
                calls.append(1)
                return await route.fulfill(json=state)
            if req.method == "PATCH":
                config.update(req.post_data_json)
                state.update(
                    limit=config["max_concurrency"],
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
                    path=str(Path(os.environ["SCREENSHOTS"]) / (file + ".png"))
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
        await shot("dashboard")
        await page.click("#locale")
        await shot("dashboard-en")
        await page.click("#refresh")
        total = len(calls)
        await page.wait_for_timeout(2300)
        assert len(calls) == total
        await page.click('[data-span="5"]')
        await page.locator("#plotArea").press("ArrowLeft")
        assert await page.locator("#tip").is_visible()
        await page.click('[data-view="recent"]')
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
        await page.locator(".alias-row input:nth-child(2)").first.fill("Local team")
        await page.locator("#cfgQueue").fill("4")
        await page.click("#save")
        await page.locator("#editor").wait_for(state="hidden")
        assert config["max_queue"] == 4 and list(config["caller_aliases"].values()) == [
            "Local team"
        ]
        await page.click("#settings")
        await page.locator("#save:enabled").wait_for()
        config["max_queue"] = 1
        await page.click("#save")
        await page.locator("#formError").wait_for()
        assert config["max_queue"] == 1
        await page.click("#discard")
        for width in (320, 360, 412, 768, 1024, 1440):
            await page.set_viewport_size({"width": width, "height": 820})
            await fit()
        await page.click("#signout")
        assert await page.locator("#key").input_value() == ""
        assert not await page.evaluate("localStorage.length || sessionStorage.length")
        assert token not in await page.content()
        assert not errors, errors
        await browser.close()
    print(
        "PASS bilingual dashboard, widths, themes, session, chart, paging, labels, conflicts"
    )


if __name__ == "__main__":
    asyncio.run(test())
