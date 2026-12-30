# AGENTS.md

- 找代码先查 [`docs/CODEMAP.md`](docs/CODEMAP.md)；新增功能沿用统一命名，名字看不出关系的才登记。改 UI 前读 [`docs/DESIGN.md`](docs/DESIGN.md)，加功能或做取舍前读 [`docs/PRODUCT.md`](docs/PRODUCT.md)。
- 架构约束写成测试或检查，测试名和报错说清原因；碰红测试先弄懂它在守什么，不顺手改断言。删改功能时同步日落对应单测、e2e、bench 与 designlab 场景。
- 文档只写搜不到也测不了的内容，能改旧条目就不新增；超上限先删旧的，调上限或改 `docs/PRODUCT.md` 需用户同意。

## 工作方式

- 直接在 `main` 开发、提交、push，不开分支或 PR（用户点名除外）。一个逻辑任务通过检查后做一次原子 commit；多会话并行时只提交本会话路径，只修本次引入的失败。
- `main` 最近一次 CI 失败时 pre-push 会拦截推送：先修；推送修复本身用 `PIGGY_CI_RED_OK=1 git push`，不推无关提交。
- 常规改动跑 `pnpm check:touched`（快照在 `~/.cache/piggy-verify` 验证，未变步骤跳过）；桌面窗口、渲染或协议链路加跑 `pnpm test:e2e`（不进 CI）。
- 改 `apps/desktop/nativeui` 界面后跑 `pnpm verify:ui`（`--diff` 出对比，`--motion` 查动效，`--live` 网页交互试玩），深浅两图自查；复杂交互可用 `--play` 或 `--keep-open` + `pnpm mygo:automation`。
- 改启动、切会话、流式、长列表、滚动或面板开合动画时，加跑 `pnpm bench` 与 `apps/desktop` 下 `go test ./nativeui/... -bench . -benchmem`。
- 要真实网关或 Pi 参与的桌面链路用 e2e 测，其余写单测。
- 改 `apps/desktop/locales/*.json` 后在 `apps/desktop` 跑 `go run github.com/egoist/mygo/cmd/mygo@<go.mod 版本> generate`，一起提交 `catalog_gen.go`。
- 新建 worktree 后在源仓库跑 `pnpm setup:worktree <路径>`。
- 不连接用户正在运行的桌面实例；自动化实例用 `PIGGY_APP_NAME`、临时 `PIGGY_SESSION_DIR` / `PIGGY_HOME` 与 `PIGGY_GATEWAY_PORT=0` 隔离，退出按 PID 精确清理。
- 发版版本号问用户；`pnpm release:publish` 仅在用户明确要求时执行。

## 约束

- 已有依赖能表达就复用，不自写组件与重复依赖，依赖缺陷不打本地补丁。
- 界面统一用 `github.com/egoist/mygo/ui` 原生控件与原语，仅内置浏览器与会话画板用 WebView。
- 内置扩展只用 Pi 公开 Extension API；不够用时走 `@piggy/protocol` 契约通道，不开私有接口。
