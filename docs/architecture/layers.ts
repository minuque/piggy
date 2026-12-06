/** 依赖看板的分层：从上到下排，下层引用上层算违规；pnpm arch 校验每个模块都归了层。 */

export interface Layer {
  name: string
  note: string
  /** 包内分组，相对包的 src；"" 指 src 根目录。包之间那一档直接写包目录。 */
  dirs: string[]
}

/** 键是包目录；"" 是包之间。只有一个分组的包不用写。 */
export const layers: Record<string, Layer[]> = {
  "": [
    { name: "服务", note: "网关与扩展", dirs: ["packages/gateway", "packages/extensions"] },
    { name: "底座", note: "协议与环境", dirs: ["packages/protocol", "packages/environment"] },
  ],
  "packages/gateway": [
    { name: "入口", note: "桌面子进程与导出", dirs: [""] },
    { name: "服务", note: "HTTP 与 WebSocket", dirs: ["server"] },
    { name: "运行时", note: "Pi Agent 会话", dirs: ["pi"] },
    { name: "底座", note: "鉴权与系统对接", dirs: ["auth", "system"] },
  ],
  "packages/extensions": [
    {
      name: "扩展",
      note: "对外能力",
      dirs: ["subagent", "turn-timing", "file-mentions", "context-references", "ask"],
    },
    { name: "底座", note: "被其他扩展复用", dirs: ["tasks"] },
  ],
}
