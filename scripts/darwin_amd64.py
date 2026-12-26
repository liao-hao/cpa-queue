"""Give the Intel Mac dylib its own Go g pointer instead of CPA's %gs:0x30."""

import json
import os
import subprocess
import sys
from pathlib import Path

work = Path(sys.argv[1])
src = Path(os.environ["GOROOT"]) / "src"
overlay = work / "overlay.json"
files = {}


def patch(name, *changes, append=""):
    original = src / name
    text = original.read_text()
    for old, new in changes:
        if text.count(old) != 1:
            raise SystemExit(f"Update the Intel Mac TLS patch for {name}: {old!r}")
        text = text.replace(old, new)
    target = work / original.name
    target.write_text(text + append)
    files[str(original)] = str(target)


# Reuse Go's two-instruction TLS sequence, with Darwin's GS segment.
patch(
    "cmd/internal/obj/x86/obj6.go",
    ("if isAndroid {", "if isAndroid || ctxt.Headtype == objabi.Hdarwin {"),
    (
        "(isAndroid || ctxt.Headtype == objabi.Hwindows)",
        "(isAndroid || ctxt.Headtype == objabi.Hdarwin || ctxt.Headtype == objabi.Hwindows)",
    ),
)
patch(
    "cmd/internal/obj/x86/asm6.go",
    (
        "case REG_TLS:\n\t\tif ctxt.Flag_shared",
        "case REG_TLS:\n\t\tif ctxt.Headtype == objabi.Hdarwin { return 0x65 }\n\t\tif ctxt.Flag_shared",
    ),
    (
        "a.Index == REG_TLS && !ctxt.Flag_shared && !isAndroid &&",
        "a.Index == REG_TLS && !ctxt.Flag_shared && !isAndroid && ctxt.Headtype != objabi.Hdarwin &&",
    ),
)
overlay.write_text(json.dumps({"Replace": files}))
subprocess.run(
    [
        "go",
        "build",
        "-trimpath",
        "-overlay",
        overlay,
        "-o",
        work,
        "cmd/asm",
        "cmd/compile",
    ],
    env=dict(os.environ, GOOS="", GOARCH=""),
    check=True,
)
(work / "tool").write_text("""\
tool=$1
shift
case "$tool" in
    */asm|*/compile) tool="${0%/*}/${tool##*/}" ;;
esac
exec "$tool" "$@"
""")

# Allocate before libpreinit installs signal handlers. Darwin x86-64 indexes
# pthread keys as eight-byte slots relative to GS. Align SP for the C call.
files.clear()
patch(
    "runtime/sys_darwin.go",
    append='\n//go:cgo_import_dynamic libc_pthread_key_create pthread_key_create "/usr/lib/libSystem.B.dylib"\n',
)
patch(
    "runtime/asm_amd64.s",
    (
        "MOVQ\tSI, _rt0_amd64_lib_argv<>(SB)",
        """MOVQ\tSI, _rt0_amd64_lib_argv<>(SB)
    ADJSP $8
    LEAQ runtime·tls_g(SB), DI
    XORL SI, SI
    CALL libc_pthread_key_create(SB)
    TESTL AX, AX
    JEQ 2(PC)
    UD2
    SHLQ $3, runtime·tls_g(SB)
    ADJSP $-8""",
    ),
)
patch(
    "runtime/sys_darwin_amd64.s",
    ("MOVQ\tDX, 0x30(GS)", "get_tls(CX)\n\tMOVQ\tDX, g(CX)"),
    append="\nGLOBL runtime·tls_g(SB), NOPTR, $8\n",
)
overlay.write_text(json.dumps({"Replace": files}))
