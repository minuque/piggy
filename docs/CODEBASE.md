# 代码库

产品定位见 [`PRODUCT.md`](PRODUCT.md)，目录索引见 [`CODEMAP.md`](CODEMAP.md)。导入边界、文件行数、依赖锁版等规则写在 `.oxlintrc.json` 与 `scripts/check/`，`pnpm check` 的报错就是规则。

**收录标准**：只记「读代码看不出来、改错了测试也不一定拦得住」的约束，一条一两句，写约束和原因，不写实现过程。功能怎么用写进扩展自己的 README；能写成测试或检查的就不写在这里；约束失效时随代码一起删。

## 桌面端

- 原生桌面应用，基于 `github.com/egoist/mygo` 与 `mygo/ui`。`nativeui/` 分四层单向依赖：`gateway`/`theme` → `kit`/`session` → 各功能包 → 顶层编排壳，由 `nativeui/arch_test.go` 校验。`kit` 零网络、零业务。
- 文案改 `locales/en.json`（源语言）与 `zh-Hans.json`，再在 `apps/desktop` 跑 `go run github.com/egoist/mygo/cmd/mygo@<go.mod 中的版本> generate`，提交 `catalog_gen.go`。Go 单测与 e2e 固定用 `zh-Hans`。
- 自动化插件只在 `e2e`、`bench` 构建标签下启用，发布构建不含。
- WebView 只用于内置浏览器标签页与会话画板，其余界面一律原生控件。

## 测试准入

- 后端单测（`packages/*`）验证会话持久化、协议与扩展编排，始终保留。
- 原生 e2e（`pnpm test:e2e`）是桌面主防线：隔离沙箱里跑真实窗口、真实网关与 Pi 的 `fauxProvider`。不进 CI，改窗口、渲染或协议链路时在本机跑；`PIGGY_E2E_LIVE=1` 追加真实 API 冒烟。
- Go 单测覆盖纯逻辑、状态机、依赖边界和 `Workbench` 交互；要真实网关或 Pi 参与的链路交给 e2e。
- 体感基准（`pnpm bench`）按需在本机跑，不进 CI；结果写入 `.bench/`，`--save-baseline` 存基线。

## 网关与会话

- 网关自己决定何时退出：没有连接、运行中的回合、后台任务和排队消息满 60 秒才退。关窗只断开。桌面的启动、断线恢复、Pi 更新都走 `apps/desktop/gateway.go` 的 `connectGateway`，不另开启动路径。
- 一个数据目录只有一个网关：`infra/control-channel.ts` 的本机管道既是锁也是发现入口。`dist/build-id` 用来判断网关与桌面是否同一份代码。
- 会话文件同一时间只有一个写入者。外部回合没结束时不建运行时，只跟随文件；已打开的会话被别处写入时立刻停手，先断开持久化再清理。外部会话停在半途时只能分叉，不猜它是崩溃还是仍在运行；`open-turns/` 只用来认出自己中断的回合。
- 只读会话靠建运行时的工具白名单，名单外的工具根本不注册；状态记在 `piggy.access` 条目，切换时重建运行时。Pi 重开会话会恢复旧工具集，切回可写时要用 `+工具名` 把写工具补回来。用户自己敲的 `!` 命令不受限。
- 会话快照要带正在执行的工具项，否则中途挂载的窗口看不到等待中的提问。
- 每个活会话都订阅共享事件总线，所以不设监听上限；会话关闭后监听数须归零。
- `prompt`、`steer`、`follow_up` 的 `requestId` 去重只在内存里，网关重启后失效。

## 扩展

- 内置扩展只用 Pi 公开的 Extension API；不够用时只经 `pi.events` 上 `@piggy/protocol` 的契约通道：桌面能力走 `HOST_CALL_CHANNEL`，纯后端能力走 `GATEWAY_CALL_CHANNEL`，后者不能依赖桌面窗口。
- 默认开关在 `domains/extensions/user-extensions.ts`：`EXPERIMENTAL_EXTENSIONS` 发布包默认关、开发模式默认开；`OPT_IN_EXTENSIONS` 两边都默认关。
- 上下文交接靠 `turn_end` 时追加 `compaction` 条目，不用 `context` 事件过滤消息，否则 Pi 的用量估算与自动压缩仍按旧消息算。
- 下一句建议只在用户发起的回合正常结束后生成，结果只留内存。重发上下文时模型、思考强度、会话 id 必须与上一次一致才能命中缓存；没命中过一次，本会话就不再重发。
- 模型工具只走 Pi `ModelRuntime` 里已登录的服务商，不收自定义密钥和地址。服务商报错原样交给模型，不算工具抛错。生成的图存在 `generated-images/<会话 id>/`，删会话不删图，分叉出去的会话可能还在用。

## GenUI

- 纯文字问题用 `ask_user_question`，要配图、表或表单才用 `ask_with_ui`，只展示用 `render_ui`。`genui` 扩展可以关掉，分工只写在它自己的工具说明里，ask 的说明不提它。
- 加组件要三处同时改：`extensions/src/genui/registry.ts` 的 `COMPONENTS`、协议的 `GenuiElement`、桌面的同名渲染器。主流程不按 `type` 分支。
- 等用户回应的工具列在协议的 `WAITING_TOOLS`。`turnMark` 故意不认：它把提问结果当回合终点是为了兼容旧会话，`ask_with_ui` 的结果之后模型还要接着说。
- 桌面靠 `details` 画卡片的工具要列进 `disk-transcripts.ts` 的 `EAGER_TOOLS`，否则超过 4 KB 的结果从磁盘读回前没有 `details`。
- 结构校验放在 `prepareArguments`，抢在 Pi 按 schema 转换类型之前：Pi 会把可选字段里的 `null` 转成字符串，报错也不带元素 id。
- 等待 `ask_with_ui` 时直接打字的回复作为工具结果返回，不经过 Pi 的 `input` 事件，所以引用在网关的 `respondGenui` 里展开。

## 代理协作

- 子代理是普通 Pi 会话文件，`piggy.subagent` 条目里的 `sessionId` 与文件自身一致才算子代理，分叉出去的因此是普通会话。完成、失败、停止都从文件末尾推出，不另存状态。
- 子代理拿不到 `subagent_spawn`、`subagent_stop`、`ask_user_question`、`render_ui`、`ask_with_ui`、全部 `a2a_*` 和 `dispatch_*`：防止层层嵌套，也防止停在没人看见的提问上。子代理和只读会话都不加载 MCP 扩展。
- 子代理汇报、跨会话消息和任务回执共用 `AgentNotes` 投递，默认等目标空闲再写入并唤起。不用 Pi 的 follow-up 队列，用户停止时会把它清空。
- 被别的会话唤起的主代理只有一次回信配额，直到用户在这边说话，防止两个代理互相唤醒停不下来；调度器是用户的总入口，不受此限。`a2a.stop` 只撤代理消息，不动用户排的队。

## 工作区与调度器

- 工作区占用只算打开着或在干活的会话，只决定新会话放哪，不拦已有会话。普通建会话用原目录，带 `workspace` 参数才走隔离。
- 托管 worktree 放在同盘根目录（POSIX 为家目录）的 `.piggy-worktrees/`，有未提交改动或游离提交时拒绝移除。移除前先用 Node 删内容再交给 Git，避免 Git 顺着目录联接删到外面。
- 调度器（界面上叫 Piggy）是普通会话，靠 `piggy.dispatcher` 条目与账本里的会话 id 认出；桌面把它放在 `hub.Dispatcher`，不进 `hub.Sessions`。`dispatch_*` 只注册给它。
- 任务状态以 `store/dispatch-ledger.ts` 的账本为准，不从对话里推；文件损坏时报错且不覆盖。提问只有活着的运行时才能回答，重启打断的提问记为 `stopped` 并带 `interrupted`。
- 合入不给模型，只能由用户在桌面上点；强制清理要用户明说才带 `force`。先试快进再普通合并，冲突就撤销；工作区不干净、游离或正在合并时直接拒绝。

## 每日笔记与画板

- 笔记正文就是 `~/.piggy/daily/<日期>.md`，不塞私有标记，批注放旁路 `.meta` 文件。笔记与画板的写入都带 `rev` 比对，对不上就返回最新内容让调用方合并，不静默覆盖。
- 用户正在写的段落由桌面上报，Agent 改到会被拒绝，追加不受影响；用户自己的保存永远不受限。
- 外部改动按段落三方合并，输入法组字时先攒着。它不能成为一步可撤销的编辑：要重放进撤销历史，撤销只退用户自己写的。
- `ui/richtext` 会丢掉它不认识的 Markdown（分隔线、HTML 注释），保存时没动过的行必须用原文；光打开不写盘。
- 所有会话共用一个画板 WebView，用到才建，关掉后先落盘再挂起。页面只经 `piggy-board://` 收发数据，CSP 不放行外网。
- 改 `apps/board-ui` 后跑 `pnpm --filter @piggy/board-ui build`，产物提交在 `boardpanel/assets`。
- 画板的图形展开、绑定和级联清理都在网关做，不开窗口也能画；网关没有字体，文字宽度是估的，页面打开时重新量。

## Pi 跟版

- 支持 `MIN_PI_VERSION`（`infra/pi-locator.ts`）到最新版，且两边 `CURRENT_SESSION_VERSION` 一致。
- `REQUIRED_PI_*_EXPORTS` 只列最低版本已有的导出；新版才有的用命名空间导入按需读取，不写静态命名导入。
- 改最低版本时同步改根 `package.json` 的 `pi-coding-agent-min` 与 README 兼容性表，再跑 `pnpm test:pi-compat`。

## worktree

需要隔离时 `git worktree add ../<name> -b <branch>`，再在源仓库跑 `pnpm setup:worktree ../<name>`。
