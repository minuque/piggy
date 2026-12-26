import { mkdir, mkdtemp, realpath, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import {
  fauxAssistantMessage,
  fauxProvider,
  type FauxResponseStep,
} from "@earendil-works/pi-ai/providers/faux"
import {
  GATEWAY_CALL_CHANNEL,
  type Command,
  type GatewayCall,
  type GatewayCallFor,
  type GatewayCallOutcome,
  type ServerEvent,
  type ServerMessage,
} from "@piggy/protocol"
import { WebSocket } from "ws"

import type { PiHostService } from "../src/app/service.js"
import { OPTIONAL_BUILTIN_EXTENSIONS } from "../src/domains/extensions/index.js"
import Gateway from "../src/index.js"

type Response = Extract<ServerMessage, { type: "response" }>

export type FauxContext = Parameters<Extract<FauxResponseStep, (...args: never[]) => unknown>>[0]

type Message = ReturnType<typeof fauxAssistantMessage>

export type Reply = (
  context: FauxContext,
  signal: AbortSignal | undefined,
) => Message | Promise<Message>

function lastInput(context: FauxContext): string {
  const { content } = context.messages.at(-1)!
  return typeof content === "string"
    ? content
    : content.map((part) => (part.type === "text" ? part.text : "")).join("")
}

export function gate() {
  let open = () => {}
  const opened = new Promise<void>((resolve) => (open = resolve))
  let started = () => {}
  const running = new Promise<void>((resolve) => (started = resolve))
  const reply =
    (message: Message | string): Reply =>
    async (_context, signal) => {
      started()
      await Promise.race([
        opened,
        new Promise((resolve) => signal?.addEventListener("abort", resolve, { once: true })),
      ])
      return typeof message === "string" ? fauxAssistantMessage(message) : message
    }

  return { open, running, reply }
}

export async function disableSuggestion(service: PiHostService) {
  const path = OPTIONAL_BUILTIN_EXTENSIONS.find((item) => item.includes("prompt-suggestion"))!
  await service.extensionAllowlist.set(path, false, true)
}

export async function startFauxGateway(name: string, reopen?: string) {
  const root = reopen ?? (await realpath(await mkdtemp(join(tmpdir(), `piggy-${name}-`))))
  const workspace = join(root, "workspace")
  const replies: { match: string; reply: Reply }[] = []
  const unexpected: string[] = []
  const pending = new Map<string, (message: Response) => void>()
  const events: ServerEvent[] = []
  const faux = fauxProvider({ api: "faux", provider: "faux", models: [{ id: "faux-1" }] })
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })
  let seq = 0

  await mkdir(workspace, { recursive: true })
  runtime.registerNativeProvider(faux.provider)
  const gateway = new Gateway({
    experimentalExtensions: true,
    sessionDir: join(root, "sessions"),
    piggyHome: join(root, "home"),
    worktreeBase: root,
    cwd: workspace,
    port: 0,
    createRuntime: async () => runtime,
  })
  const service = (gateway as unknown as { hostService: PiHostService }).hostService
  await disableSuggestion(service)
  const port = await gateway.start()
  const socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
    headers: { authorization: gateway.authorizationHeader() },
  })

  socket.on("message", (data) => {
    const message = JSON.parse(String(data)) as ServerMessage
    if (message.type === "response") pending.get(message.id)?.(message)
    else if (message.type === "event") events.push(message.event)
  })
  await new Promise((resolve) => socket.once("open", resolve))
  await new Promise<void>((resolve) => {
    socket.once("message", () => resolve())
    socket.send(JSON.stringify({ type: "hello", version: 1 }))
  })
  const route: FauxResponseStep = async (context, options) => {
    const input = lastInput(context)

    if (input.includes("Create a concise session title")) return fauxAssistantMessage("自动标题")
    const at = replies.findIndex((item) => input.includes(item.match))

    if (at < 0) {
      unexpected.push(input)
      return fauxAssistantMessage("（没有脚本）")
    }
    const [found] = replies.splice(at, 1)
    return found!.reply(context, options?.signal)
  }

  faux.setResponses(Array.from({ length: 200 }, () => route))
  const request = (command: Command) => {
    const id = `t-${(seq += 1)}`
    return new Promise<Response>((resolve) => {
      pending.set(id, resolve)
      socket.send(JSON.stringify({ type: "request", id, command }))
    })
  }

  return {
    root,
    workspace,
    gateway,
    service,
    events,
    request,
    on: (match: string, reply: Reply | string) =>
      void replies.push({
        match,
        reply: typeof reply === "string" ? () => fauxAssistantMessage(reply) : reply,
      }),
    leftovers: () => ({
      unexpected: unexpected.splice(0),
      unused: replies.splice(0).map((item) => item.match),
    }),
    async session(options: Omit<Extract<Command, { command: "create_session" }>, "command"> = {}) {
      const reply = await request({
        command: "create_session",
        cwd: workspace,
        model: { provider: "faux", id: "faux-1" },
        ...options,
      })

      if (!reply.ok) throw new Error(reply.error.message)
      if (!("session" in reply.result)) throw new Error("没有会话")
      return reply.result.session
    },
    async call<Op extends GatewayCall["op"]>(call: GatewayCallFor<Op>) {
      const outcome = await new Promise<GatewayCallOutcome<Op>>((resolve) =>
        service.eventBus.emit(GATEWAY_CALL_CHANNEL, { call, respond: resolve }),
      )

      if (!outcome.ok) throw new Error(outcome.error.message)
      return outcome.result
    },
    async stop({ keep = false } = {}) {
      socket.close()
      await gateway.stop()
      if (!keep) await rm(root, { recursive: true, force: true, maxRetries: 5 })
    },
  }
}

export type FauxGateway = Awaited<ReturnType<typeof startFauxGateway>>
