/** 关键数据流：手写的语义，每步 ref 指向真实代码，pnpm check 校验它仍然存在。 */

export interface FlowStep {
  from: string
  to: string
  text: string
  /** 仓库相对路径，可带 #导出名 或 #导出名.成员。 */
  ref?: string
}

export interface Flow {
  id: string
  title: string
  channel: "ws" | "http" | "local"
  steps: FlowStep[]
}

export const flows: Flow[] = [
  {
    id: "startup",
    title: "启动与连接",
    channel: "ws",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "mygo 原生桌面窗口先首帧渲染，后台拉起本机 Node + Pi 网关子进程",
        ref: "apps/desktop/main.go",
      },
      {
        from: "Desktop",
        to: "Gateway",
        text: "带 Authorization Bearer launchToken 直连回环 /api/v1/pi",
        ref: "apps/desktop/nativeui/gateway/client.go",
      },
      {
        from: "Gateway",
        to: "Gateway",
        text: "升级前校验回环与本机通行证，通过后交给协议端",
        ref: "packages/gateway/src/server/websocket.ts#ProtocolServer.upgrade",
      },
      {
        from: "Gateway",
        to: "Desktop",
        text: "hello 返回 ServerSnapshot：会话列表与模型目录",
        ref: "packages/gateway/src/server/websocket.ts#ProtocolServer.serverSnapshot",
      },
    ],
  },
  {
    id: "auth",
    title: "本机通行证",
    channel: "http",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "桌面端经 stdio IPC 收到 launchToken，所有 HTTP 与 WS 请求携带 Bearer 头",
        ref: "packages/gateway/src/auth/browser-session.ts#BrowserSession.authorizationHeader",
      },
      {
        from: "Gateway",
        to: "Gateway",
        text: "非回环 host 拒绝 403，缺通行证拒绝 401；平台 API 与 WS 升级都过这道门",
        ref: "packages/gateway/src/auth/browser-session.ts#BrowserSession.rejection",
      },
    ],
  },
  {
    id: "open-session",
    title: "打开或创建会话",
    channel: "ws",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "并行拉取 GET platform/transcript 轻量历史与 WS attach_session / create_session",
        ref: "apps/desktop/nativeui/session/hub_actions.go",
      },
      {
        from: "Gateway",
        to: "Pi",
        text: "按 JSONL 打开或新建 AgentSession",
        ref: "packages/gateway/src/pi/service.ts#PiHostService.openSession",
      },
      {
        from: "Gateway",
        to: "Desktop",
        text: "SessionSnapshot 带元数据与在途项，历史正文由 HTTP 合并",
        ref: "packages/gateway/src/pi/session-runtime.ts#PiHostSession.snapshot",
      },
    ],
  },
  {
    id: "prompt",
    title: "发送 Prompt 与流式回显",
    channel: "ws",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "WS 命令 prompt 或 steer，支持附带已 stage 的附件批次",
        ref: "apps/desktop/nativeui/gateway/client_ws_commands.go",
      },
      {
        from: "Gateway",
        to: "Pi",
        text: "空闲时交给 AgentSession 跑 turn 与工具",
        ref: "packages/gateway/src/pi/session-runtime.ts#PiHostSession.prompt",
      },
      {
        from: "Pi",
        to: "Gateway",
        text: "message_* 与 tool_execution_* 事件投影成 progress 增量",
        ref: "packages/gateway/src/pi/transcript.ts#TranscriptProjection.progress",
      },
      {
        from: "Gateway",
        to: "Desktop",
        text: "session_progress 增量驱动 mygo/ui/markdown 流式渲染，message_end 后收敛权威快照",
        ref: "packages/gateway/src/pi/session-runtime.ts#PiHostSession",
      },
    ],
  },
  {
    id: "abort",
    title: "中止活动 Turn",
    channel: "ws",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "WS 命令 abort，立即中断当前生成",
        ref: "apps/desktop/nativeui/gateway/client_ws_commands.go",
      },
      {
        from: "Gateway",
        to: "Pi",
        text: "中止始终安全，不做 idle 检查，重复中止无副作用",
        ref: "packages/gateway/src/pi/session-runtime.ts#PiHostSession.abort",
      },
    ],
  },
  {
    id: "model",
    title: "换模型与 thinking",
    channel: "ws",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "WS 命令 set_model / set_thinking_level",
        ref: "apps/desktop/nativeui/session/hub_composer.go",
      },
      {
        from: "Gateway",
        to: "Pi",
        text: "互斥且须 idle，冲突操作直接拒绝",
        ref: "packages/gateway/src/pi/session-runtime.ts#PiHostSession.setModel",
      },
    ],
  },
  {
    id: "context-usage",
    title: "上下文占用",
    channel: "http",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "会话附着与回合结束后 GET platform/context-usage",
        ref: "apps/desktop/nativeui/session/hub_composer.go",
      },
      {
        from: "Gateway",
        to: "Pi",
        text: "读活动 AgentSession 估算；未打开的会话返回 null",
        ref: "packages/gateway/src/pi/service.ts#PiHostService.contextUsage",
      },
    ],
  },
  {
    id: "session-files",
    title: "目录与会话文件操作",
    channel: "http",
    steps: [
      {
        from: "Desktop",
        to: "Gateway",
        text: "重命名、归档、删除走平台 HTTP",
        ref: "apps/desktop/nativeui/session/hub_actions.go",
      },
      {
        from: "Gateway",
        to: "Disk",
        text: "SessionManager 直接更新本机 JSONL 会话文件",
        ref: "packages/gateway/src/pi/service.ts#PiHostService.renameSession",
      },
    ],
  },
  {
    id: "external-change",
    title: "外部进程改动会话文件",
    channel: "ws",
    steps: [
      {
        from: "Gateway",
        to: "Disk",
        text: "同一会话多连接共用一个 fs.watch，只在有订阅者时开着",
        ref: "packages/gateway/src/pi/session-watcher.ts#SessionFileWatcher",
      },
      {
        from: "Gateway",
        to: "Desktop",
        text: "事件防抖合并后推 session_file_changed",
        ref: "packages/gateway/src/server/live-sessions.ts#LiveSessions.watchFile",
      },
    ],
  },
  {
    id: "warm-workspace",
    title: "工作区预热",
    channel: "http",
    steps: [
      {
        from: "Gateway",
        to: "Pi",
        text: "按 canonical cwd 准备一份已 reload 的 loader，建会话时复用",
        ref: "packages/gateway/src/pi/service.ts#PiHostService.prepareWorkspace",
      },
    ],
  },
]
