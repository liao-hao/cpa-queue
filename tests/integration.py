"""Exercise the built plugin against an isolated CPA instance and a local WS upstream."""

import asyncio
import contextlib
import hashlib
import json
import os
import platform
import secrets
import shutil
import socket
import ssl
import subprocess
import tempfile
from pathlib import Path

import aiohttp
import yaml
from aiohttp import web

HOST = "127.0.0.1"
MODEL = "queue-test"
STATUS = "/v0/management/cpa-queue/status"
ACCOUNTS = "/v0/management/cpa-queue/accounts"
CONFIG = "/v0/management/plugins/cpa-queue/config"
PAGE = "/v0/resource/plugins/cpa-queue/dashboard"


def port():
    with socket.socket() as s:
        s.bind((HOST, 0))
        return s.getsockname()[1]


class Upstream:
    def __init__(self, size):
        self.keys = [secrets.token_hex(15) for _ in range(size)]
        self.running = [0] * size
        self.peaks = [0] * size
        self.active = self.peak = self.count = 0
        self.release = asyncio.Event()

    async def handle(self, r):
        account = self.keys.index(r.headers["Authorization"].removeprefix("Bearer "))
        if r.method == "GET":
            ws = web.WebSocketResponse(compress=False)
            await ws.prepare(r)
            async for _ in ws:
                await self.respond(account, ws.send_json)
            return ws
        await r.read()
        res = web.StreamResponse(headers={"Content-Type": "text/event-stream"})
        await res.prepare(r)

        async def send(obj):
            await res.write(("data: " + json.dumps(obj) + "\n\n").encode())

        await self.respond(account, send)
        return res

    async def respond(self, account, send):
        self.running[account] += 1
        self.peaks[account] = max(self.peaks[account], self.running[account])
        self.active += 1
        self.count += 1
        self.peak = max(self.peak, self.active)
        response = {
            "id": f"resp_{self.count}",
            "object": "response",
            "model": MODEL,
            "output": [],
            "status": "in_progress",
        }
        try:
            await send(
                {"type": "response.created", "response": response, "sequence_number": 0}
            )
            await asyncio.wait_for(self.release.wait(), 12)
            response.update(
                status="completed",
                usage={"input_tokens": 1, "output_tokens": 1, "total_tokens": 2},
            )
            await send(
                {
                    "type": "response.completed",
                    "response": response,
                    "sequence_number": 1,
                }
            )
        except ConnectionError:
            pass
        finally:
            self.active -= 1
            self.running[account] -= 1


@contextlib.asynccontextmanager
async def process(args, base, extra=None):
    env = {"HOME": str(base), "PATH": os.defpath, "TMPDIR": str(base), **(extra or {})}
    if os.name == "nt":
        env.update(
            SystemRoot=os.environ["SystemRoot"],
            USERPROFILE=str(base),
            TEMP=str(base),
            TMP=str(base),
        )
    if platform.system() == "Darwin":
        profile = '(version 1)(allow default)(deny network-outbound)(allow network-outbound (remote ip "localhost:*"))'
        args = ["sandbox-exec", "-p", profile, *args]
    with (base / "service.log").open("w") as log:
        p = await asyncio.create_subprocess_exec(
            *args, cwd=base, env=env, stdout=log, stderr=log
        )
        try:
            yield p
        finally:
            if p.returncode is None:
                p.terminate()
                try:
                    await asyncio.wait_for(p.wait(), 4)
                except TimeoutError:
                    p.kill()
                    await p.wait()


async def until(check, seconds=10):
    async with asyncio.timeout(seconds):
        while not await check():
            await asyncio.sleep(0.05)


async def run(base, stack, extra=None, *, priorities=(9,)):
    host_port, up = port(), port()
    upstream = Upstream(len(priorities))
    app = web.Application()
    app.router.add_route("*", "/{tail:.*}", upstream.handle)
    runner = web.AppRunner(app)
    await runner.setup()
    stack.push_async_callback(runner.cleanup)
    await web.TCPSite(runner, HOST, up).start()
    binary = Path(os.environ["CPA_BIN"]).resolve()
    plugin = Path(os.environ["QUEUE_LIB"]).resolve()
    machine = {
        "x86_64": "amd64",
        "amd64": "amd64",
        "aarch64": "arm64",
        "arm64": "arm64",
    }[os.getenv("GOARCH", platform.machine()).lower()]
    directory = base / "plugins" / platform.system().lower() / machine
    directory.mkdir(parents=True)
    shutil.copyfile(plugin, directory / ("cpa-queue" + plugin.suffix))
    (base / "auth").mkdir()
    # A synthetic, ineligible OAuth credential lets the test exercise the
    # metadata projection without ever sending it an inference request.
    fixture = {
        "type": "codex",
        "email": "test.one@example.invalid",
        "access_token": secrets.token_hex(16),
        "account_id": "synthetic-account",
        "excluded_models": [MODEL],
        "websockets": True,
    }
    (base / "auth" / "fixture.json").write_text(json.dumps(fixture))
    crt, key = base / "cert.pem", base / "private.pem"
    await asyncio.to_thread(
        subprocess.run,
        [
            "openssl",
            "req",
            "-x509",
            "-newkey",
            "rsa:2048",
            "-nodes",
            "-days",
            "1",
            "-subj",
            "/CN=localhost",
            "-addext",
            f"subjectAltName=IP:{HOST}",
            "-keyout",
            key,
            "-out",
            crt,
        ],
        check=True,
        stderr=subprocess.DEVNULL,
    )
    client, mgmt = secrets.token_hex(20), secrets.token_hex(20)
    gemini_key = secrets.token_hex(20)
    code = hashlib.sha256(
        b"cli-proxy-api:caller-scope:v1\0" + client.encode()
    ).hexdigest()[:12]
    cfg = {
        "config-version": 8,
        "server": {
            "host": HOST,
            "port": host_port,
            "tls": {"enable": True, "cert": str(crt), "key": str(key)},
        },
        "management": {
            "disable-control-panel": True,
            "disable-auto-update-panel": True,
            "secret-key": mgmt,
        },
        "access": {"api-keys": [client]},
        "oauth": {"auth-dir": str(base / "auth")},
        "routing": {
            "strategy": "weighted-round-robin",
            "session-affinity": True,
            "retry": {"request-retry": 0},
        },
        "api-keys": {
            "openai-compatibility": [
                {
                    "name": "private-channel",
                    "base-url": f"http://{HOST}:{up}",
                    "models": [{"name": "compat-test"}],
                    "keys": [{"api-key": secrets.token_hex(15)}],
                }
            ],
            "gemini": [
                {
                    "name": "mock-gemini",
                    "base-url": f"http://{HOST}:{up}",
                    "models": [{"name": "gemini-test"}],
                    "keys": [{"api-key": gemini_key}],
                }
            ],
            "codex": [
                {
                    "name": "mock",
                    "base-url": f"http://{HOST}:{up}",
                    "models": [{"name": MODEL, "alias": MODEL}],
                    "keys": [
                        {"api-key": k, "websockets": True, "priority": priority}
                        for k, priority in zip(upstream.keys, priorities)
                    ],
                }
            ],
        },
        "plugins": {
            "enabled": True,
            "dir": str(base / "plugins"),
            "configs": {
                "cpa-queue": {
                    "enabled": True,
                    "priority": 100,
                    "max_concurrency": 2,
                    "max_queue": 2,
                    "wait_timeout": "3s",
                    "caller_aliases": {code: "Demo team"},
                }
            },
        },
    }
    config = base / "config.yaml"
    config.write_text(yaml.safe_dump(cfg))
    p = await stack.enter_async_context(
        process([str(binary), "-config", str(config), "-local-model"], base)
    )
    c = await stack.enter_async_context(
        aiohttp.ClientSession(
            connector=aiohttp.TCPConnector(
                ssl=ssl.create_default_context(cafile=str(crt))
            ),
            timeout=aiohttp.ClientTimeout(total=15),
        )
    )
    url = f"https://{HOST}:{host_port}"
    auth = {"Authorization": "Bearer " + mgmt}
    access = {"Authorization": "Bearer " + client}

    async def ready():
        if p.returncode is not None:
            raise RuntimeError("CPA failed to start")
        try:
            async with c.get(url + "/v1/models", headers=access) as r:
                return r.status == 200 and MODEL in await r.text()
        except aiohttp.ClientError:
            return False

    await until(ready)

    # The listener can accept requests before CPA starts monitoring config
    # changes. Wait for the watcher before sending the first settings PATCH.
    async def watching():
        return b"file watcher started" in (base / "service.log").read_bytes()

    await until(watching)

    async def state():
        async with c.get(url + STATUS, headers=auth) as r:
            assert r.status == 200, ("status", r.status)
            raw = await r.text()
            assert client not in raw and mgmt not in raw and "private-prompt" not in raw
            assert all(k not in raw for k in upstream.keys)
            assert gemini_key not in raw
            assert fixture["email"] not in raw and fixture["access_token"] not in raw
            return json.loads(raw)

    async def patch(obj):
        async with c.patch(url + CONFIG, json=obj, headers=auth) as r:
            assert r.status == 200, r.status

    def session_headers():
        sid = secrets.token_hex(16)
        return {**access, "X-Session-ID": sid, "session_id": sid}

    async def turn(ws=None):
        payload = {
            "type": "response.create",
            "model": MODEL,
            "stream": True,
            "store": False,
            "input": [
                {
                    "role": "user",
                    "content": [{"type": "input_text", "text": "private-prompt"}],
                }
            ],
        }
        if ws is False:
            del payload["type"]
            async with c.post(
                url + "/v1/responses", headers=session_headers(), json=payload
            ) as r:
                return 200 if "response.completed" in await r.text() else r.status
        if ws is None:
            async with c.ws_connect(
                url + "/v1/responses", headers=session_headers()
            ) as conn:
                return await turn(conn)
        await ws.send_json(payload)
        while True:
            message = await ws.receive_json(timeout=12)
            if message["type"] == "response.completed":
                return 200
            if message["type"] in ("error", "response.failed"):
                return message.get("status", message.get("status_code", 500))

    async with c.get(url + PAGE) as r:
        if r.status == 404:
            # A healthy CPA listener can hide a failed native plugin probe.
            # Report only the loader diagnostic, never the full service log.
            for line in (base / "service.log").read_text(errors="replace").splitlines():
                if "pluginhost: failed to load plugin cpa-queue " in line:
                    _, marker, reason = line.partition("preflight probe failed")
                    raise RuntimeError(
                        "CPA could not load cpa-queue"
                        + (f": {marker}{reason}" if marker else "")
                    )
        assert r.status == 200 and "CPA Queue" in await r.text(), (
            "dashboard",
            r.status,
        )
    async with c.get(url + STATUS) as r:
        assert r.status in (401, 403), ("unauthenticated", r.status)
    async with c.get(url + ACCOUNTS) as r:
        assert r.status in (401, 403)
    async with c.get(url + ACCOUNTS, headers=auth) as r:
        assert r.status == 200, ("account list", r.status)
        raw = await r.text()
        assert not any(
            x in raw
            for x in [
                client,
                mgmt,
                gemini_key,
                fixture["access_token"],
                "fixture.json",
                "synthetic-account",
                "private-channel",
                *upstream.keys,
            ]
        )
        accounts = json.loads(raw)["accounts"]
        assert all(
            set(a) <= {"code", "email", "provider", "kind"} and len(a["code"]) == 12
            for a in accounts
        )
        expected = hashlib.sha256(b"cpa-queue:account:v1\x00fixture.json").hexdigest()[
            :12
        ]
        assert {
            "code": expected,
            "email": fixture["email"],
            "provider": "Codex",
            "kind": "oauth",
        } in accounts
        gemini = [a for a in accounts if a.get("provider") == "Gemini"]
        assert len(gemini) == 1 and gemini[0].get("kind") == "api_key"
        assert "email" not in gemini[0]
        assert any(a.get("provider") == "OpenAI Compatible" for a in accounts)
        codes = {a["code"] for a in accounts}
    async with c.get(url + "/v0/management/plugins", headers=auth) as r:
        listing = await r.json()
        assert PAGE in json.dumps(listing) and "max_concurrency" in json.dumps(
            listing
        ), list(listing)
    s = await state()
    assert (
        s["accountLimit"] == 0
        and s["limit"] == 2
        and s["timeoutMs"] == 3000
        and s["queueLimit"] == 2
        and not s.get("warning")
    ), s.get("warning")
    print("PASS authenticated status, public shell, menu and config schema", flush=True)
    if extra:
        await extra(base, stack, c, url, mgmt, upstream, turn, state, patch)
        return

    async def counts(a, q):
        s = await state()
        return len(s["active"]) == a and len(s["queue"]) == q

    if len(priorities) == 3:
        # Keep the first credential busy while two equally ranked peers are
        # free. All three slots must be usable before any response completes.
        await patch({"max_concurrency": 3, "max_account_concurrency": 1})

        async def ready_for_three():
            s = await state()
            return s["limit"] == 3 and s["accountLimit"] == 1

        async def reached(n):
            return upstream.active == n and await counts(n, 0)

        await until(ready_for_three)
        jobs = [asyncio.create_task(turn())]
        try:
            await until(lambda: reached(1))
            jobs.extend(asyncio.create_task(turn(ws)) for ws in (None, False))
            await until(lambda: reached(3), seconds=2)
        finally:
            upstream.release.set()
            results = await asyncio.gather(*jobs)
        assert results == [200] * 3 and upstream.peaks == [1, 1, 1]
        await until(lambda: counts(0, 0))
        assert (await state())["daily"]["queued"] == 0
        print(
            "PASS tied peers under load",
            priorities,
            "peaks",
            upstream.peaks,
            flush=True,
        )
        return

    if len(priorities) == 2:
        # Warm two sockets on the preferred credential. While its two slots
        # are occupied, bound turns should wait without blocking new sessions.
        await patch(
            {"max_concurrency": 4, "max_account_concurrency": 2, "wait_timeout": "6s"}
        )

        async def configured():
            s = await state()
            return s["limit"] == 4 and s["accountLimit"] == 2 and not s.get("warning")

        await until(configured)
        upstream.release.set()
        pinned = [
            await stack.enter_async_context(
                c.ws_connect(url + "/v1/responses", headers=session_headers())
            )
            for _ in range(2)
        ]
        for ws in pinned:
            assert await turn(ws) == 200
        await until(lambda: counts(0, 0))
        s = await state()
        assert len(s["accounts"]) == 1 and upstream.peaks == [1, 0]
        preferred = s["accounts"][0]["code"]
        assert len(preferred) == 12
        assert preferred in codes
        upstream.release.clear()

        async def occupied(running, waiting):
            return upstream.running == running and await counts(sum(running), waiting)

        jobs = [asyncio.create_task(turn()) for _ in range(2)]
        await until(lambda: occupied([2, 0], 0))
        jobs.extend(asyncio.create_task(turn(ws)) for ws in pinned)
        await until(lambda: occupied([2, 0], 2))
        s = await state()
        assert all(r["account"] == preferred for r in s["queue"])
        assert any(a["code"] == preferred and a["waiting"] == 2 for a in s["accounts"])
        spare_headers = session_headers()
        spare = await stack.enter_async_context(
            c.ws_connect(url + "/v1/responses", headers=spare_headers)
        )
        jobs.extend(asyncio.create_task(turn(ws)) for ws in [spare, False])
        await until(lambda: occupied([2, 2], 2))
        assert await turn() == 429
        assert upstream.count == 6
        upstream.release.set()
        assert await asyncio.gather(*jobs) == [200] * 6
        await until(lambda: occupied([0, 0], 0))
        s = await state()
        assert upstream.peaks == [2, 2] and upstream.count == 8
        assert s["daily"]["full"] == 1 and s["daily"]["queued"] == 2
        assert [a["peak"] for a in s["accounts"]] == [2, 2]
        assert not any(a["running"] or a["waiting"] for a in s["accounts"])
        print(
            "PASS per-credential caps, account directory, pinned WS queue and spare HTTP/WS capacity",
            "peaks",
            upstream.peaks,
            flush=True,
        )
        # Reconnecting with the same explicit session ID keeps the
        # secondary binding even after the preferred credential is free.
        await spare.close()
        upstream.release.clear()
        async with c.ws_connect(
            url + "/v1/responses", headers=spare_headers
        ) as reopened:
            job = asyncio.create_task(turn(reopened))
            await until(lambda: occupied([0, 1], 0))
            upstream.release.set()
            assert await job == 200
        await until(lambda: occupied([0, 0], 0))
        print("PASS sticky secondary credential after WS reconnect", flush=True)
        await patch({"max_account_concurrency": 0})

        async def disabled():
            s = await state()
            return s["accountLimit"] == 0

        await until(disabled)
        upstream.release.clear()
        jobs = [asyncio.create_task(turn()) for _ in range(4)]
        await until(lambda: occupied([4, 0], 0))
        upstream.release.set()
        assert await asyncio.gather(*jobs) == [200] * 4
        await until(lambda: occupied([0, 0], 0))
        print(
            "PASS live disable restores CPA priority routing for fresh sessions",
            flush=True,
        )
        return

    async with c.ws_connect(url + "/v1/responses", headers=access) as persistent:
        jobs = [asyncio.create_task(turn(persistent)), asyncio.create_task(turn(False))]
        await until(lambda: counts(2, 0))
        jobs.extend(asyncio.create_task(turn()) for _ in range(2))
        await until(lambda: counts(2, 2))
        s = await state()
        assert all(x.get("label") == "Demo team" for x in s["active"] + s["queue"]), [
            (x.get("label"), x.get("model")) for x in s["active"] + s["queue"]
        ]
        assert await turn() == 429
        assert upstream.count == 2 and upstream.peak == 2
        upstream.release.set()
        assert await asyncio.gather(*jobs) == [200] * 4
        await until(lambda: counts(0, 0))
        assert await turn(persistent) == 200
    print(
        "PASS WS reuse, mixed HTTP and WS, caller labels, FIFO and overflow",
        "peak",
        upstream.peak,
        flush=True,
    )
    await until(lambda: counts(0, 0))
    await patch({"max_concurrency": 1, "wait_timeout": "300ms"})

    async def changed():
        s = await state()
        return s["limit"] == 1 and s["timeoutMs"] == 300

    await until(changed)
    assert (await state())["daily"]["full"] == 1
    upstream.release.clear()
    running = asyncio.create_task(turn())
    await until(lambda: counts(1, 0))
    assert await turn() == 429
    assert (await state())["daily"]["timedOut"] == 1
    upstream.release.set()
    assert await running == 200
    await until(lambda: counts(0, 0))
    assert await turn() == 200
    print("PASS hot reload, retained counters, timeout and slot recovery", flush=True)


async def main(extra=None):
    for priorities in [(9,)] if extra else [(9,), (9, 5), (9, 5, 5), (9, 9, 9)]:
        with tempfile.TemporaryDirectory(prefix="cpa-queue-") as tmp:
            async with contextlib.AsyncExitStack() as stack:
                await run(Path(tmp), stack, extra, priorities=priorities)


if __name__ == "__main__":
    asyncio.run(main())
