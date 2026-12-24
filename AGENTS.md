# CPA Queue 开发约定

本仓库维护 CLIProxyAPI 原生 Go 插件、内嵌面板和可选的 CPAMP 适配器。先看 [开发交接](docs/development-handoff.md) 中与任务有关的部分。构建环境、完整测试和发布命令见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 修改前

- 用 `git status -sb` 确认工作区，保留已有修改。插件版本看 `main.go`，SDK 依赖看 `go.mod`，实测宿主版本看 README。
- 调整并发先读 `gate.go`、`account.go` 和对应测试。改配置时核对 `config.go`、注册字段、面板、测试及中英文 README。
- 保持 WebSocket 每轮计数、HTTP 共用名额、绑定会话等原凭据、每次上游尝试核验实际凭据。不要为分流强制切换已绑定账号。
- 面板使用原生 HTML、CSS、JS，由 Go 内嵌。管理数据只走认证接口。保留邮箱脱敏开关和调用方备注，避免在统计、浏览器存储、示例和截图中写入真实邮箱或密钥。

## 按改动验证

| 改动 | 验证 |
|---|---|
| Go 代码 | 对改动文件执行 `gofmt`，运行 `go test -race -count=5 ./...`、`go vet ./...` |
| 准入、调度、管理接口或 SDK | 重新构建动态库，用目标 CPA 跑 `python3 tests/integration.py`，检查模拟上游实收峰值 |
| 面板 | `python3 tests/browser.py`，改动内嵌资源后重新构建插件 |
| CPAMP 登录适配 | 按 [适配器说明](integrations/cpamp-v1/README.md) 跑宿主权限测试及构建，验证重复进入、退出和撤权 |
| 纯文档 | 核对版本、相对链接和 `git diff --check` |

测试使用虚构凭据和本地模拟上游。交付时区分实机运行、模拟上游与仅交叉编译，说明未验证的范围。功能或兼容性发生变化时同步更新交接文档。
