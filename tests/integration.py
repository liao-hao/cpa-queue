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
CONFIG = "/v0/management/plugins/cpa-queue/config"
PAGE = "/v0/resource/plugins/cpa-queue/dashboard"


def port():
    with socket.socket() as s:
        s.bind((HOST, 0))
        return s.getsockname()[1]


class Upstream:
    def __init__(self):
        self.active = self.peak = self.count = 0
        self.release = asyncio.Event()

    async def handle(self, r):
        if r.method == "GET":
            ws = web.WebSocketResponse(compress=False)
            await ws.prepare(r)
            async for _ in ws:
                await self.respond(ws.send_json)
            return ws
        await r.read()
        res = web.StreamResponse(headers={"Content-Type": "text/event-stream"})
        await res.prepare(r)

        async def send(obj):
            await res.write(("data: " + json.dumps(obj) + "\n\n").encode())

        await self.respond(send)
        return res

    async def respond(self, send):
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


@contextlib.asynccontextmanager
async def process(args, base, extra=None):
    env = {"HOME": str(base), "PATH": os.defpath, "TMPDIR": str(base), **(extra or {})}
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


async def run(base, stack, extra=None):
    host_port, up = port(), port()
    upstream = Upstream()
    app = web.Application()
    app.router.add_route("*", "/{tail:.*}", upstream.handle)
    runner = web.AppRunner(app)
    await runner.setup()
    stack.push_async_callback(runner.cleanup)
    await web.TCPSite(runner, HOST, up).start()
    binary = Path(os.environ["CPA_BIN"]).resolve()
    plugin = Path(os.environ["QUEUE_LIB"]).resolve()
    machine = {"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[
        platform.machine()
    ]
    directory = base / "plugins" / platform.system().lower() / machine
    directory.mkdir(parents=True)
    shutil.copyfile(plugin, directory / ("cpa-queue" + plugin.suffix))
    (base / "auth").mkdir()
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
            "codex": [
                {
                    "name": "mock",
                    "base-url": f"http://{HOST}:{up}",
                    "models": [{"name": MODEL, "alias": MODEL}],
                    "keys": [{"api-key": secrets.token_hex(15), "websockets": True}],
                }
            ]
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

    async def state():
        async with c.get(url + STATUS, headers=auth) as r:
            assert r.status == 200, ("status", r.status)
            raw = await r.text()
            assert client not in raw and mgmt not in raw and "private-prompt" not in raw
            return json.loads(raw)

    async def patch(obj):
        async with c.patch(url + CONFIG, json=obj, headers=auth) as r:
            assert r.status == 200, r.status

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
            async with c.post(url + "/v1/responses", headers=access, json=payload) as r:
                return 200 if "response.completed" in await r.text() else r.status
        if ws is None:
            async with c.ws_connect(url + "/v1/responses", headers=access) as conn:
                return await turn(conn)
        await ws.send_json(payload)
        while True:
            message = await ws.receive_json(timeout=12)
            if message["type"] == "response.completed":
                return 200
            if message["type"] in ("error", "response.failed"):
                return message.get("status", message.get("status_code", 500))

    async with c.get(url + PAGE) as r:
        assert r.status == 200 and "CPA Queue" in await r.text(), (
            "dashboard",
            r.status,
        )
    async with c.get(url + STATUS) as r:
        assert r.status in (401, 403), ("unauthenticated", r.status)
    async with c.get(url + "/v0/management/plugins", headers=auth) as r:
        listing = await r.json()
        assert PAGE in json.dumps(listing) and "max_concurrency" in json.dumps(
            listing
        ), list(listing)
    s = await state()
    assert (
        s["limit"] == 2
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
        "PASS WS reuse, mixed HTTP and WS, caller labels, FIFO and overflow", flush=True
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
    with tempfile.TemporaryDirectory(prefix="cpa-queue-") as tmp:
        async with contextlib.AsyncExitStack() as stack:
            await run(Path(tmp), stack, extra)


if __name__ == "__main__":
    asyncio.run(main())
