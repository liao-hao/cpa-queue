"""Package a complete release, check archive structure, and write SHA-256 sums."""

import hashlib
import json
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
}
version = re.search(r'version\s*=\s*"(\d+\.\d+\.\d+)"', (root / "main.go").read_text())[
    1
]
record = json.loads((root / "registry.json").read_text())["plugins"][0]
assert record["id"] == "cpa-queue"
sums = []
dest.mkdir(exist_ok=True)
for platform, ext in targets.items():
    filename = "cpa-queue." + ext
    data = (root / "bin" / platform / filename).read_bytes()
    assert b"cliproxy_plugin_init_v2" in data
    assert all(
        name not in data
        for name in [b"/Users/", b"/home/runner/", b"\\Users\\", b"/private/tmp/"]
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
