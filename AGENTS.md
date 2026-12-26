# AGENTS.md

- 不知道代码在哪先查 [`docs/CODEMAP.md`](docs/CODEMAP.md)里的搜索词；新增功能沿用统一命名，名字看不出关系的文件才登记；改 UI 前读 [`docs/DESIGN.md`](docs/DESIGN.md)；加功能或做取舍前读 [`docs/PRODUCT.md`](docs/PRODUCT.md)。
- 架构约束写成测试或检查，测试名和报错说清原因，不另写文档；改动碰红测试先弄懂它在守什么，不顺手改断言。
- 文档只写搜不到、也测不了的内容，能改旧条目就不新增；超过体积上限先删旧的，调高上限或改 `docs/PRODUCT.md` 要用户同意。

## 工作方式

- 直接在 main 开发、提交、push，不开分支或 PR，用户点名时除外。
- main 最近一次 CI 失败时 pre-push 会拦截推送：先修复；推送的正是修复时用 `PIGGY_CI_RED_OK=1 git push` 放行，不推无关提交。
- `pnpm check:touched` 与 pre-push 都把代码快照放到 `~/.cache/piggy-verify` 里验证，不碰本目录的构建产物；依赖内容没变且通过过的步骤直接跳过。pre-push 验的是待推送的提交本身，漏提交的文件会在这里暴露。
- 一个逻辑任务通过检查后做一次原子 commit；工作区可能有别的会话在改，只 add 本会话路径，只修本次引入的失败。
- 代码改动跑 `pnpm check:touched`；桌面窗口、渲染或协议链路改动加跑 `pnpm test:e2e`（不进 CI，只能本机跑），流式与长列表改动加跑 `go test ./nativeui -bench BenchmarkWorkbench -benchmem`（在 `apps/desktop` 下）。
- 改 `apps/desktop/nativeui` 界面后跑 `pnpm verify:ui`（`--diff` 出改前改后对比），看深浅两张图自查；复杂交互先 `--keep-open`，再用 `pnpm mygo:automation` 操作。
- 要真实网关或 Pi 参与的桌面链路用 e2e 测，其余写单测。
- 改 `apps/desktop/locales/*.json` 后在 `apps/desktop` 跑 `go run github.com/egoist/mygo/cmd/mygo@<go.mod 中的版本> generate`，一起提交 `catalog_gen.go`。
- 新建 worktree 后在源仓库跑 `pnpm setup:worktree <路径>`。
- 不连接、不操作用户正在运行的桌面实例；自动化探测或测试实例通过 `PIGGY_APP_NAME`、临时 `PIGGY_SESSION_DIR` / `PIGGY_HOME` 与 `PIGGY_GATEWAY_PORT=0` 隔离，退出时按 PID 精确清理。
- 发版的版本号问用户；`pnpm release:publish` 对外发布，用户明确要求才跑。

## 约束

- 已有依赖能表达就复用，不自写组件和行为，不引入功能重复的依赖；依赖缺陷不打本地补丁。
- 界面统一用 `github.com/egoist/mygo/ui` 原生控件与渲染原语，只有内置浏览器与会话画板用 WebView。
- 内置扩展只用 Pi 公开的 Extension API；不够用时走 `@piggy/protocol` 定义的契约通道，不开私有接口。
