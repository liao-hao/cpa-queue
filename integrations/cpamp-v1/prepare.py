"""Add the optional queue host adapter to a local CPAMP v1.14.14 source checkout."""

import sys
from pathlib import Path

folder = Path(sys.argv[1]).resolve() / "apps/web/src/features/plugins"
page = folder / "PluginResourcePage.tsx"
adapter = folder / "queueHost.ts"
tests = folder / "queueHost.test.ts"
source = page.read_text()
anchor = "  const iframeSrc = resource ? resolvePluginAssetURL(resource.menu.path, apiBase) : '';"
if (
    source.count(anchor) != 1
    or "attachQueueHost" in source
    or adapter.exists()
    or tests.exists()
):
    raise SystemExit("Expected an unmodified CPAMP v1.14.14 PluginResourcePage.tsx")
hook = """
  useEffect(() => {
    const frame = iframeRef.current;
    if (connected && supportsPlugin && pluginID === 'cpa-queue' && menuIndex === 0 && iframeSrc && frame) {
      return attachQueueHost(frame);
    }
  }, [connected, supportsPlugin, pluginID, menuIndex, iframeSrc]);
"""
for file in (adapter, tests):
    file.write_text(Path(__file__).with_name(file.name).read_text())
page.write_text(
    "import { attachQueueHost } from './queueHost';\n"
    + source.replace(anchor, anchor + "\n" + hook)
)
