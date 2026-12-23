# 代码库

全仓目录与文件轻索引见 [`docs/CODEMAP.md`](CODEMAP.md)（由 `pnpm codemap` 生成、`pnpm check` 校验同步）。导入边界、文件行数、依赖锁版等规则写在 `.oxlintrc.json` 与 `scripts/check/`，`pnpm check` 报错信息就是规则。本文只记静态检查抓不到的架构取舍与测试准入。

## apps/desktop

- 纯原生桌面应用，基于 `github.com/egoist/mygo` 与 `mygo/ui` GPU 渲染。
- `main.go` 负责单实例锁、原生窗口生命周期、本机 Node 与 Pi 预检、网关的接入与恢复及自动更新适配；`nativeui/` 采用四层扁平子包（`gateway`/`theme` → `kit`/`session` → 各独立功能包 → 顶层 `nativeui` 编排壳），其中 `kit` 是零网络、零业务的通用交互控件层，`theme` 只做设计令牌与图标资产，由 `nativeui/arch_test.go` 校验单向依赖边界。
- 界面文案放在 `locales/` 的 mygo 消息目录：源语言 `en.json`，另附 `zh-Hans.json`，应用按系统语言或设置页的选择显示。改 JSON 后在 `apps/desktop` 跑 `go run github.com/egoist/mygo/cmd/mygo@<go.mod 中的版本> generate`，重新生成并提交 `catalog_gen.go`。Go 单测（`TestMain`）与原生 e2e（`MYGO_LOCALE`）固定用 `zh-Hans`。
- 端到端自动化通过构建标签 `e2e`（`internal/platform/automation_e2e.go`）启用 `mygo/plugins/automation`，发布构建不包含自动化插件。

## 测试

- 后端单测（`packages/gateway`、`packages/protocol`、`packages/extensions`、`packages/environment`）验证本机会话持久化、协议与扩展编排，始终保留。
- 原生端到端测试（`pnpm test:e2e`，`scripts/e2e-native/`）作为主防线：单次编译带 `e2e` 标签的原生桌面程序，在隔离 `mkdtemp` 沙箱中拉起真实 `@piggy/gateway`、`SessionManager` 会话文件与 Pi 内置 `fauxProvider`，经 `mygo` 自动化协议驱动真实窗口走完引导、侧栏、流式对话与问答板、设置持久化闭环（设置 `PIGGY_E2E_LIVE=1` 可追加真实外部 API 冒烟）。
- 体感基准（`pnpm bench`，`scripts/bench-native/`）按需在本机跑，不进 CI：以 `bench` 标签编译可见窗口，复用 e2e 沙箱与假模型网关，量启动、切会话、流式、滚动、面板切换与空闲资源，帧数据取自 `MYGO_FRAME_STATS`，帧预算按本机刷新率算。结果与报告写入 `.bench/`，`--save-baseline` 存为下次对比的基线。
- Go 层只保留零 mock 守卫：`nativeui/arch_test.go`（四层依赖边界）、`nativeui/session/transcript_test.go`（纯时间线与流式状态机）、`nativeui/composer_test.go`（中文 IME 组合态防误发）、`nativeui/bench_test.go`（长会话/流式帧耗时基准）。

## gateway 与扩展

- 网关自己决定何时退出：有连接、运行中的回合或后台任务、排队消息时保持运行，都没有满 60 秒后退出。桌面只是窗口：关窗只断开，要停就经控制通道请它停。启动、断线恢复、Pi 更新都走 `apps/desktop/gateway.go` 的 `connectGateway`：有同版本的就接上，旧版本等任务跑完再换，没有才启动。网关日志在数据目录的 `logs/gateway.log`。
- 一个数据目录只有一个网关：`infra/control-channel.ts` 的本机管道既是锁也是发现入口，应答用 `browser-session-secret` 签名。`dist/build-id` 是构建产物的内容哈希，用来判断网关与桌面是否同一份代码。
- 会话文件同一时间只有一个写入者。外部回合没结束时网关不建运行时，客户端只跟随文件；已打开的会话被别处写入时网关立刻停手，先断开持久化再清理，不往外部分支追加消息。外部会话停在半途时只能分叉：崩溃和长时间运行留下的文件一样，不猜。Pi 没有会话锁，外部 Pi 空闲时开着无法得知，只能在它写入后让出。
- `open-turns/` 记录本数据目录里未结束回合的最后一条消息，用来区分自己中断的回合（重启后直接可用）和外部的回合。
- 内置扩展只用 pi 公开的 Extension API；不够用时不在 gateway 给扩展开私有接口，只经 `pi.events` 上 `@piggy/protocol` 定义的契约通道：桌面能力走 `HOST_CALL_CHANNEL`，纯后端能力走 `GATEWAY_CALL_CHANNEL`，后者不依赖桌面窗口。
- 上下文交接在 `turn_end` 边界追加 `piggy.context-handoff` 条目和一条不保留旧条目的 `compaction`，截断由 Pi 自己的上下文投影完成；不用 `context` 事件过滤消息，否则 Pi 的用量估算与自动压缩仍按旧消息算。
- 子代理就是一个普通的 Pi 会话文件：`parentSession` 指向主会话，`piggy.subagent` 条目记录名字与限制，条目里的 `sessionId` 与文件自身一致才算数，用户从子代理分叉出去的会话因此是普通会话。完成、失败、停止都从文件末尾推出，不另存状态。
- 子代理的汇报以 `<sender kind="subagent">` 自定义消息进主会话，网关自己排队，主会话空闲时才写入并唤起；不用 Pi 的 follow-up 队列，用户停止时会把它清空。用户停止主会话不影响子代理，已到的汇报只落盘不唤起。
- 子代理拿不到 `subagent_spawn`、`subagent_stop` 和 `ask_user_question`：前两个防止层层嵌套，后一个会让它停在没人看见的问题上。
- `prompt`、`steer`、`follow_up` 的 `requestId` 去重记录只在网关内存里，只记成功的；网关重启后失效。
- 用户在 pi 里装的扩展默认不加载，设置页打开且 pi 里也启用才加载；`packages` 里的包 piggy 不加载也不替用户安装。
- SDK 跟版：本机 pi 支持 `MIN_PI_VERSION`（`packages/gateway/src/infra/pi-locator.ts`）到最新版，且两边 `CURRENT_SESSION_VERSION` 一致。`REQUIRED_PI_*_EXPORTS` 只列最低版本已有的导出；新版才有的导出用命名空间导入按需读取，不写静态命名导入。`pnpm test:pi-compat` 用根 `package.json` 锁定的 `pi-coding-agent-min`（须等于最低版本）跑预检、真实模块链接与后端单测，CI 每次都跑；带版本参数时临时从 npm 安装该版本，只在本地用。改最低版本时同步改这个别名依赖和 README 的兼容性表。

## worktree

需要隔离时 `git worktree add ../<name> -b <branch>`，再在源仓库跑 `pnpm setup:worktree ../<name>`。
