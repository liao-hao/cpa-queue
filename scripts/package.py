"""Package a complete release, check archive structure, and write SHA-256 sums."""

import hashlib
import json
import os
import re
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
dest = root / "dist"
targets = {
    "darwin_amd64": "dylib",
    "darwin_arm64": "dylib",
    "linux_amd64": "so",
    "linux_arm64": "so",
    "windows_amd64": "dll",
    "windows_arm64": "dll",
}
version = re.search(r'version\s*=\s*"(\d+\.\d+\.\d+)"', (root / "main.go").read_text())[
    1
]
if (
    os.environ.get("GITHUB_REF_TYPE") == "tag"
    and os.environ["GITHUB_REF_NAME"] != f"v{version}"
):
    raise SystemExit(f"Release tag must match main.go (v{version})")
record = json.loads((root / "registry.json").read_text())["plugins"][0]
assert record["id"] == "cpa-queue"
sums = []
dest.mkdir(exist_ok=True)
for platform, ext in targets.items():
    filename = "cpa-queue." + ext
    data = (root / "bin" / platform / filename).read_bytes()
    arm = platform.endswith("arm64")
    if platform.startswith("linux_"):
        assert (
            data[:6] == b"\x7fELF\x02\x01"
            and int.from_bytes(data[16:18], "little") == 3
        )
        assert int.from_bytes(data[18:20], "little") == (183 if arm else 62)
    elif platform.startswith("darwin_"):
        assert (
            data[:4] == b"\xcf\xfa\xed\xfe"
            and int.from_bytes(data[12:16], "little") == 6
        )
        assert int.from_bytes(data[4:8], "little") == (
            0x0100000C if arm else 0x01000007
        )
    elif platform.startswith("windows_"):
        # Verify the PE machine field before publishing a cross-compiled DLL.
        pe = int.from_bytes(data[60:64], "little")
        expected = 0xAA64 if arm else 0x8664
        assert data[:2] == b"MZ" and data[pe : pe + 4] == b"PE\0\0"
        assert int.from_bytes(data[pe + 4 : pe + 6], "little") == expected
    assert b"cliproxy_plugin_init_v2" in data
    assert (root / "web" / "app.js").read_bytes() in data, f"Stale UI for {platform}"
    assert all(
        name not in data
        for name in [
            b"/Users/",
            b"/home/runner/",
            b"\\Users\\",
            b"/private/tmp/",
            b"/var/folders/",
        ]
    )
    out = dest / f"cpa-queue_{version}_{platform}.zip"
    files = {
        filename: data,
        "LICENSE": (root / "LICENSE").read_bytes(),
        "THIRD-PARTY.txt": (root / "THIRD-PARTY.txt").read_bytes(),
    }
    with zipfile.ZipFile(out, "w") as z:
        for name, payload in files.items():
            info = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0))
            info.create_system = 3
            info.external_attr = 0o100644 << 16
            z.writestr(
                info, payload, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9
            )
    with zipfile.ZipFile(out) as z:
        assert z.namelist() == list(files) and all(
            z.read(name) == payload for name, payload in files.items()
        )
    sums.append(hashlib.sha256(out.read_bytes()).hexdigest() + "  " + out.name)
(dest / "checksums.txt").write_text("\n".join(sums) + "\n", encoding="ascii")
print("\n".join(sums))
