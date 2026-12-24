# Contributing to CPA Queue

[Development handoff (中文)](docs/development-handoff.md) · [Codex instructions (中文)](AGENTS.md)

Contributions to the admission logic, dashboard, translations and platform coverage are welcome. For a bug report, include the CPA and plugin versions, host OS and architecture, transport, limits, expected outcome and a minimal reproducer using synthetic traffic. Keep keys, private domains, caller labels and actual conversations out of reports.

## Build and test

Use Go 1.26.10 or newer, CGO, a native C compiler, Python 3.12 or newer, OpenSSL and Chrome. The shell commands below target macOS and Linux. Run the integration test in a disposable network namespace with loopback enabled if you want to block unrelated CPA background traffic. The test creates a short-lived local TLS certificate and routes synthetic requests to an in-process mock upstream.

```sh
go test -race -count=5 ./...
go vet ./...
export QUEUE_LIB="$(./scripts/build.sh)"
export CPA_BIN=/path/to/cli-proxy-api
python3 -m venv .venv
. .venv/bin/activate
python3 -m pip install aiohttp PyYAML playwright
python3 tests/integration.py
python3 tests/browser.py
```

Set `CHROME_CHANNEL=chrome` to use installed Chrome (the default) or install Chromium with `python3 -m playwright install chromium` and set `CHROME_CHANNEL=` to use that build. Set `SCREENSHOTS=docs` to regenerate the screenshots from synthetic fixtures.

The integration test covers two different priorities, sticky WebSocket reconnects, spare capacity, configuration changes and the account list. Browser tests simulate both standalone sign-in and the host request bridge. The [optional CPAMP 1.14.14 adapter](integrations/cpamp-v1/README.md) has its own host permission tests. A manager rebuild is only needed for that integration.

Use `gofmt` for Go. Keep the UI self-contained, use the authenticated management route for live data, and never expose secrets on public resources. Include tests for changes to queue lifetimes, admission, cancellation or settings.

## Release checklist

1. Update the version in `main.go`, documentation and UI fixtures. Run the unit, integration and browser tests.
2. Run `scripts/build.sh` on each target or specify `GOOS`, `GOARCH` and an appropriate cross compiler in `CC`. Build both amd64 and arm64 for Linux, macOS and Windows. For Windows ARM64, use an ARM64-targeting C compiler such as llvm-mingw or a Zig wrapper targeting `aarch64-windows-gnu`. Keep each resulting library in `bin/<goos>_<goarch>/`.
3. Run `python3 scripts/package.py`. Verify the six ZIPs and `dist/checksums.txt` against the [store requirements](https://github.com/router-for-me/CLIProxyAPI-Plugins-Store). Confirm the extracted artifacts load on the platforms being tested.
4. Publish a dotted numeric tag starting with `v` and attach only the versioned ZIPs and checksum file. Keep the ID and repository in `registry.json` aligned with the public catalog and describe testing limits in the release notes.
