"""Install the pinned plugin-capable CPA host on a native Actions runner."""

import hashlib
import os
import subprocess
import tarfile
import zipfile
from pathlib import Path

CPA = "8.1.37"
HOST_SHA256 = {
    "darwin_amd64": "559d9342e5b2956935b7c68ac6b5dab1a399d88b8356f58972a9779a301b3187",
    "darwin_arm64": "2b738c49af3e391e7bc6dd64148e03145fa080bd663bc97567dfc5b1aac34537",
    "linux_amd64": "e63e89304a3be3a43351acc6a204b6a84b54759ce220fae53e7e99fda5548044",
    "linux_arm64": "d565cb943f420bae23ed3bbc29f9842c93c8fc105b95d52578447209f855e837",
    "windows_amd64": "4519881c04fb9231c95628978e27d0c139b958289edab010d88ed4e3e168ee04",
    "windows_arm64": "0f8408023eb2af7a436d7efb7063fa8c3689f03baf68f9d1786fb0c057200136",
}
LLVM_MINGW = "20261215"
COMPILER_SHA256 = {
    "x86_64": "3a8a99a53ba23f48e8f9c41214e3170a97aeb1b0b7d9dd2eb4e2c514669a2797",
    "aarch64": "229e7ee3a76c1a8a1814691508bbd1671976262f7b63b9c260aeac3bad047bc6",
}


def download(repo, tag, name, digest):
    url = f"https://github.com/{repo}/releases/download/{tag}/{name}"
    path = Path(os.environ["RUNNER_TEMP"]) / name
    subprocess.run(["curl", "-fsSL", "--retry", "3", "-o", path, url], check=True)
    with path.open("rb") as f:
        if hashlib.file_digest(f, "sha256").hexdigest() != digest:
            raise ValueError(f"SHA-256 mismatch for {name}")
    print(f"Verified {name}")
    return path


def main():
    system, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], text=True
    ).split()
    target = f"{system}_{arch}"
    cpu = "aarch64" if arch == "arm64" else "amd64"
    windows = system == "windows"
    ext = "zip" if windows else "tar.gz"
    archive = download(
        "router-for-me/CLIProxyAPI",
        f"v{CPA}",
        f"CLIProxyAPI_{CPA}_{system}_{cpu}.{ext}",
        HOST_SHA256[target],
    )
    binary = archive.with_name("cli-proxy-api.exe" if windows else "cli-proxy-api")
    with open(os.environ["GITHUB_ENV"], "a", encoding="utf-8") as env:
        print(f"TARGET={target}", f"CPA_BIN={binary}", sep="\n", file=env)
        if windows:
            with zipfile.ZipFile(archive) as z:
                z.extract(binary.name, archive.parent)
            triplet = "x86_64" if arch == "amd64" else "aarch64"
            compiler = download(
                "mstorsjo/llvm-mingw",
                LLVM_MINGW,
                f"llvm-mingw-{LLVM_MINGW}-ucrt-{triplet}.zip",
                COMPILER_SHA256[triplet],
            )
            with zipfile.ZipFile(compiler) as z:
                z.extractall(compiler.parent)
            with open(os.environ["GITHUB_PATH"], "a", encoding="utf-8") as paths:
                print(compiler.with_suffix("") / "bin", file=paths)
            print(f"CC={triplet}-w64-mingw32-clang", file=env)
        else:
            with tarfile.open(archive) as tar:
                tar.extract(binary.name, archive.parent, filter="data")
            binary.chmod(0o755)


if __name__ == "__main__":
    main()
