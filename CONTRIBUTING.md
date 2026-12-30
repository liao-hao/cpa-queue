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

The integration test covers two different priorities, sticky WebSocket reconnects, spare capacity, configuration changes and the account list. The browser suite uses a simulated CPAMP 2.0.0 Host Bridge and synthetic CPAMP 1.14.14 and CPAMC 1.29.9 records to test read-only sign-in, origin and transport checks, logout, manual fallback and dashboard controls. Only the tab’s email masking preference may be stored by the dashboard.

Use `gofmt` for Go. Keep the UI self-contained, use the authenticated management route for live data, and never expose secrets on public resources. Include tests for changes to queue lifetimes, admission, cancellation or settings.

### Intel Mac

Use `./scripts/build.sh` on Intel Macs. It targets macOS 15.0 by default to match CPA 8.1.37. A library built directly with `go build -buildmode=c-shared` shares [Go's fixed TLS slot](https://go.dev/src/cmd/link/internal/ld/sym.go#L103) with CPA and fails the load probe. The [Intel build helper](scripts/darwin_amd64.py) uses a temporary compiler, assembler and Go source overlay so the plugin can allocate its own pthread key. It leaves the installed Go toolchain and CPA unchanged.

To test from an Apple Silicon Mac with Rosetta, use the **amd64** CPA binary. Set `GOARCH` for both commands so the test installs the library in the host's plugin directory.

```sh
QUEUE_LIB=$(GOARCH=amd64 CC=clang ./scripts/build.sh)
GOARCH=amd64 CPA_BIN=/path/to/intel/cli-proxy-api QUEUE_LIB="$QUEUE_LIB" python3 tests/integration.py
```

## GitHub Actions

[Test and release](.github/workflows/ci.yml) runs the race tests, vet, browser tests and a Linux amd64 CPA integration test on branch pushes and pull requests.

For a release rehearsal, use **Actions → Test and release → Run workflow** or push a branch under `release/`. Both paths run the integration test on Linux, macOS and Windows for amd64 and arm64, then package the six tested libraries. A failed target blocks packaging and publication. After a successful rehearsal, download the `release` artifact within seven days. Neither path publishes a release.

Only pushing a `v*` tag matching the version in `main.go` can publish. The workflow repeats the full rehearsal and creates a new release with six ZIPs and `checksums.txt`. Only the publishing job has write access. It uses the built-in GitHub token and does not check out or run project code.

When updating the test host or Windows compiler, update the asset names and SHA-256 values in [ci_host.py](scripts/ci_host.py) from the upstream releases, check the release note in the workflow and rehearse all six targets.

## Release checklist

1. Update the version in `main.go`, documentation and UI fixtures. Review the rehearsal results, then push the matching `vX.Y.Z` tag. Check the published assets and generated notes. For a manual release without Actions, follow the remaining steps after running the tests locally.
2. Run `scripts/build.sh` on each target or specify `GOOS`, `GOARCH` and an appropriate cross compiler in `CC`. Build amd64 and arm64 for Linux, macOS and Windows. For Windows ARM64, use an ARM64-targeting C compiler such as llvm-mingw or a Zig wrapper targeting `aarch64-windows-gnu`. Keep each resulting library in `bin/<goos>_<goarch>/`.
3. Run `python3 scripts/package.py`. Verify the six ZIPs and `dist/checksums.txt` against the [store requirements](https://github.com/router-for-me/CLIProxyAPI-Plugins-Store). Confirm the extracted artifacts load on the platforms being tested.
4. Publish a dotted numeric tag starting with `v` and attach only the versioned ZIPs and checksum file. Keep the ID and repository in `registry.json` aligned with the public catalog and describe testing limits in the release notes.
