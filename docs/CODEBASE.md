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
- Beta 扩展（终端、子代理、跨会话协作、调度器、每日笔记）列在 `EXPERIMENTAL_EXTENSIONS`：发布包默认关闭，开发模式默认打开；侧栏顶部的调度器与每日笔记入口只在开发模式显示。
- 上下文交接在 `turn_end` 边界追加 `piggy.context-handoff` 条目和一条不保留旧条目的 `compaction`，截断由 Pi 自己的上下文投影完成；不用 `context` 事件过滤消息，否则 Pi 的用量估算与自动压缩仍按旧消息算。
- 子代理就是一个普通的 Pi 会话文件：`parentSession` 指向主会话，`piggy.subagent` 条目记录名字与限制，条目里的 `sessionId` 与文件自身一致才算数，用户从子代理分叉出去的会话因此是普通会话。完成、失败、停止都从文件末尾推出，不另存状态。
- 子代理的汇报以 `<sender kind="subagent">` 自定义消息进主会话，网关自己排队，主会话空闲时才写入并唤起；不用 Pi 的 follow-up 队列，用户停止时会把它清空。用户停止主会话不影响子代理，已到的汇报只落盘不唤起。
- 子代理拿不到 `subagent_spawn`、`subagent_stop`、`ask_user_question`、`render_ui`、`ask_with_ui`、全部 `a2a_*` 和 `dispatch_*`：前两个防止层层嵌套，两个提问工具会让它停在没人看见的问题上，`render_ui` 画了也没人看，跨会话通信只归主代理。
- 跨会话消息与子代理汇报共用 `AgentNotes` 投递：默认等目标空闲再写入并唤起；`steer` 走 Pi 的转向队列，没赶上就在本轮结束时收回重投，不丢也不重复。`a2a.stop` 只撤代理消息，用户自己排的队照常继续。
- 每条主动发出的跨会话消息给对方一次回信配额。被某会话唤起的主代理对它只能用配额回信，收件箱开着也一样，直到用户在这边说话，防止两个代理互相唤醒停不下来；调度器是例外，它是用户的总入口，对任何会话都按受信任处理。配额与 `a2a.send` 的去重记录只在网关内存里，收件箱设置落盘。
- 会话只读靠建运行时的工具白名单：名单外的工具根本不注册，扩展也激活不了。只读状态记在会话文件的 `piggy.access` 条目里，重开、分叉都沿用；切换时重建运行时。Pi 重开会话会恢复对话里记的工具集，从只读切回可写时用 `+工具名` 把写工具补回来：有可写时期的记录就照那份补，没有就补 Pi 默认工具。用户自己敲的 `!` 命令不受限。只读会话和子代理的名单不含 `mcp__*`，建运行时就不加载 MCP 扩展，也就不会连服务或报配置警告。
- 工作区占用只算打开着或在干活的会话，后台保温的空闲会话不算。占用只用来决定新会话放哪，不拦已有会话。普通建会话照旧用原目录，带 `workspace` 参数才走五档隔离。
- 托管 worktree 放在同盘根目录（POSIX 为家目录）的 `.piggy-worktrees/`，空闲时不自动清理；删除会话时，没有别的会话在用且内容干净的才一并移除，有未提交改动或游离提交时拒绝移除。移除前先用 Node 删内容再交给 Git，避免 Git 顺着目录联接删到外面。
- 调度器（界面上叫 Piggy）是一个普通会话，靠 `piggy.dispatcher` 条目和账本里记的会话 id 认出，第一次打开时才建，文件没了就重建。它派出去的任务也是普通会话，用户随时能打开接着聊；`dispatch_*` 只注册给调度器。
- 任务状态以 `store/dispatch-ledger.ts` 的账本为准，不从对话里推：调度器压缩、交接或重建都不影响任务。账本先改内存再排队原子写盘，文件损坏时报错且不覆盖；网关重启后按子会话文件末尾修正还标着运行中的任务。提问只有活着的运行时才能回答，重启打断的提问记为 `stopped` 并带 `interrupted`；会话列表的 `awaitingAnswer` 同样以活会话为准，磁盘上没答的提问只在外部回合里才算。
- 任务回执走 `AgentNotes`，同一结果只报一次；`waiting_ask` 不发回执，提问只由用户在子会话里回答。用户直接在已结束的任务里聊天不会唤起调度器，调度器再次 `a2a_send` 后才重新等回执。
- 合入只能由用户在桌面上点，不给模型；强制清理要用户明确说了才让模型带 `force`。合入先试快进再普通合并，冲突就撤销；主工作区或 worktree 不干净、主工作区游离或正在合并时直接拒绝，不替用户处理。`diffStats` 只算还没进主工作区的改动，合入后归零；用户会在 worktree 里自己提交，所以重启后、打开收件箱和点清理时都重新统计。在 worktree 里干活的任务，系统提示会要求它完工前自己 commit；没提交时收件箱不给「合入」，只给「让它提交」，由桌面往子会话发一条跟进消息。
- 每日笔记的正文就是 `~/.piggy/daily/<日期>.md`，不塞任何私有标记，用别的编辑器改也认；批注放旁路的 `.meta` 文件。写入都带 `rev` 比对，对不上就返回最新内容让调用方合并，不会静默覆盖。撤销删除批注走 `PUT …/comments/:id` 按原 id 写回，已存在就原样返回。
- 用户正在写的段落由桌面上报给网关，几秒没续报就失效。Agent 改到这一段会被拒绝并告知原因，追加不受影响；用户自己的保存永远不受这条限制。
- 桌面收到别处的改动时，拿上次保存的内容当基准做段落级三方合并，只换变了的段落，光标留着；输入法组字时先攒着，上屏后再合。两边改了同一段就都保留。外部改动不能成为一步可撤销的编辑：合并时把它重放到用户撤销历史的每一步上再重建历史，撤销只退用户自己写的；比上次保存更早的历史里两边撞在同一段时以外部内容为准。
- `ui/richtext` 解析 Markdown 时会丢掉分隔线、HTML 注释这类它不认识的东西，所以保存时按行把没动过的原文拼回去，只有改过的行才用编辑器导出的写法；光打开不写盘。
- 会话画板是界面统一用原生控件的唯一例外：Excalidraw 只有网页版。整个应用只有一个 WebView，打开画板或模型要截图、转 Mermaid 时才建；关掉画板就先落盘、降内存再挂起，切会话复用同一个页面。
- 画板页的源码在 `apps/board-ui`，产物提交在 `boardpanel/assets` 里随 `go:embed` 打进程序，改完要跑 `pnpm --filter @piggy/board-ui build`；`scripts/board-ui.test.mjs` 比对源码哈希，忘了重建会报错。页面只经 `piggy-board://` 取资源和收发数据，CSP 不放行任何外网地址。
- 画板存在数据目录的 `boards/<会话 id>.excalidraw`，第一次画才建，删会话一起删。图形展开、绑定、级联清理都在网关里做，不开窗口也能画；网关没有字体，文字宽度是估的，页面打开时按真实字体重新量。
- 用户和模型同时改画板时，页面拿上次同步的版本当基准按元素三方合并；同一个元素两边都改过，留版本号大的。画板保存带 `rev`，对不上就返回最新场景让页面合并重存。
- 纯文字问题用 `ask_user_question`，问题要配图、表或表单才说得清才用 `ask_with_ui`，只展示用 `render_ui`。`genui` 扩展可以关掉，所以分工只写在它自己的工具说明里，ask 的说明不提它。
- 等用户回应的工具列在协议的 `WAITING_TOOLS`，会话列表、调度器与运行时都认这一组。`turnMark` 不认：它把提问结果当回合终点是为了兼容旧会话，`ask_with_ui` 的结果之后模型还要接着说。
- 超过 4 KB 的工具结果默认按需从磁盘读回，读回前没有 `details`。桌面靠 `details` 画卡片的工具列进 `disk-transcripts.ts` 的 `EAGER_TOOLS`，任何时候读到的条目都完整。
- 加 GenUI 组件只写一份定义并放进 `extensions/src/genui/registry.ts` 的 `COMPONENTS`，在协议的 `GenuiElement` 里补类型，桌面注册同名渲染器；工具 schema、说明、校验、摘要都由注册表生成，主流程不按 `type` 分支。媒体类的文件校验共用 `media.ts`，组件只给文件头识别规则和大小上限。
- 桌面的 GenUI 输入组件实现 `field()`，草稿统一是协议的 `GenuiValue`，用 `Context` 的 `Value`、`SetValue` 读写；必填检查、定位缺项和提交只认这一层，新增输入组件不改提交流程。草稿放在按会话保存的 `Store` 里，卡片滚出视口不丢；等待中的卡片由 `Hold` 标记，不参与 128 张的淘汰。
- 等待 `ask_with_ui` 时输入框沿用普通草稿，不进 ask 的答题模式：发送走 `respond_genui` 的 `replied`，附件与粘贴内容一起带上，`/` 和 `!` 当普通文字，失败时放回原会话的草稿。回复作为工具结果返回，不经过 Pi 的 `input` 事件，所以引用在网关的 `respondGenui` 里展开。
- 工具进度事件不触发会话状态刷新，等待中的提问由 `Hub.noteWaiting` 在快照和进度两条路径上统一识别，通知、提示条和输入框都以它为准。
- GenUI 的结构校验放在 `prepareArguments`，抢在 Pi 按 schema 做类型转换之前：Pi 会把可选字段里的 `null` 转成字符串，错误信息也不带元素 id。
- 模型工具只走 Pi `ModelRuntime` 里已登录的服务商，不收自定义密钥和地址。服务商报错不算工具抛错，`stopReason` 和 `errorMessage` 原样交给模型，已经生成的图照样落盘。
- 生成的图存在数据目录的 `generated-images/<会话 id>/`，用新文件名写入、不覆盖。回给模型的图先用 Pi 的 `resizeImage` 缩到上限内，`details` 只记路径和类型。桌面优先读原图，文件没了就退回会话里那份缩小的图；删除会话不删图，分叉出去的会话和用户可能还在用。
- 桌面把调度器会话单独放在 `hub.Dispatcher`，不进 `hub.Sessions`，会话列表、搜索与项目推断因此都看不到它。
- 会话快照带上正在执行的工具项：中途挂载的窗口收不到之前的进度事件，缺了它就看不到等待中的提问。
- 共享事件总线不设监听上限：每个活会话都要订阅任务与宿主事件，超过 10 个会话是正常情况。会话关闭后监听数须归零，由单测守着。
- `prompt`、`steer`、`follow_up` 的 `requestId` 去重记录只在网关内存里，只记成功的；网关重启后失效。
- 用户在 pi 里装的扩展默认不加载，设置页打开且 pi 里也启用才加载；`packages` 里的包 piggy 不加载也不替用户安装。
- SDK 跟版：本机 pi 支持 `MIN_PI_VERSION`（`packages/gateway/src/infra/pi-locator.ts`）到最新版，且两边 `CURRENT_SESSION_VERSION` 一致。`REQUIRED_PI_*_EXPORTS` 只列最低版本已有的导出；新版才有的导出用命名空间导入按需读取，不写静态命名导入。`pnpm test:pi-compat` 用根 `package.json` 锁定的 `pi-coding-agent-min`（须等于最低版本）跑预检、真实模块链接与后端单测，CI 每次都跑；带版本参数时临时从 npm 安装该版本，只在本地用。改最低版本时同步改这个别名依赖和 README 的兼容性表。

## worktree

需要隔离时 `git worktree add ../<name> -b <branch>`，再在源仓库跑 `pnpm setup:worktree ../<name>`。
