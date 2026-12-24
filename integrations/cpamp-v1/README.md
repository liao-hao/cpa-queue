# Optional CPAMP 1.14.14 panel adapter

[中文](#在-cpamp-11414-中复用登录) · [Back to CPA Queue](../../README.en.md)

This adapter lets the CPA Queue iframe reuse a signed-in CPAMP **full manager** session on the same origin. The manager sends requests on the page's behalf. The plugin receives no admin credential. Other plugins, standalone CPA and cross-origin panels keep their usual behavior. The official Queue ZIP contains only the native plugin and notices. This separate integration is optional.

### Build with a matching panel

These steps use the [CPAMP v1.14.14 source](https://github.com/cpamp-hq/cpamp/tree/v1.14.14), a supported Node.js version and npm. Start in the CPA Queue repository. Review the adapter and the changes in the temporary checkout before deploying.

```sh
panel=$(mktemp -d)/cpamp
git clone --depth 1 --branch v1.14.14 https://github.com/cpamp-hq/cpamp.git "$panel"
python3 integrations/cpamp-v1/prepare.py "$panel"
cd "$panel"
npm ci --ignore-scripts
npm --workspace apps/web run test -- src/features/plugins
VERSION=v1.14.14 npm run build
```

Place the built `apps/web/dist/index.html` in the matching manager's working directory as `queue-panel.html`. Keep the original configuration and any existing panel override as a backup. Set the manager's `PANEL_PATH` environment variable to `queue-panel.html` and restart the manager. The [panel service](https://github.com/cpamp-hq/cpamp/blob/v1.14.14/apps/manager-server/internal/service/panel/service.go) falls back to the embedded page when the override file is absent. Remove the override and restart to roll back. Keep custom pages version-specific. Review the host's own plugin API before upgrading or applying a custom page to another version.

### Verify

1. Refresh the management page. Sign in to CPAMP, open **Queue**, leave and return. Check the CPAMP session indicator in the dashboard footer.
2. Check that the manager sends only Queue status, account list and config requests for this adapter. No key should appear in the iframe URL or be returned by the bridge.
3. Sign out of CPAMP. The frame loses access on navigation, logout, session change or removal. A full browser refresh follows the manager's own sign-in persistence setting.

The manager authenticates the two read-only plugin routes and the Queue config GET/PATCH through its existing proxy. PATCH accepts only the limits, timeout, time zone and caller labels. The adapter never requests a full credential document. Use HTTPS, keep the management site private and install trusted plugins only. Same-origin iframes share a browser security boundary with the panel.

## 在 CPAMP 1.14.14 中复用登录

这是适用于 **CPAMP 1.14.14 完整版** 的可选前端适配器。登录后在菜单里反复进入队列无需再次输入密钥。原版 CPAMP 1.14.14 需要单独构建上述前端。安装 CPA Queue 的 ZIP 不会改动 CPAMP。

在队列仓库运行上面的构建命令。把生成的 `apps/web/dist/index.html` 放到对应版本 CPAMP 的工作目录，命名为 `queue-panel.html`。备份现有配置和自定义页面，在服务环境里设置 `PANEL_PATH=queue-panel.html`，重启 CPAMP 后刷新管理页。切换菜单、查看账号、打开队列设置，最后退出登录验证权限已撤销。整页刷新是否保留登录由 CPAMP 的“记住凭证”决定。

只有同源、当前已登录的管理页可为队列页面代发请求，范围包括读取队列和账号列表、读取与修改队列设置。插件本身不会取得管理员密钥。请使用可信的管理网络与插件。撤销环境变量并重启 CPAMP 即可回退。升级时应核对新版本的原生支持，避免沿用旧版页面。
