import {
  type ExtensionAPI,
  type ExtensionContext,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  type BrowserActAction,
  type BrowserConsoleEntry,
  type BrowserTabSummary,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostCallResultFor,
} from "@piggy/protocol/source"

const DEFAULT_CALL_TIMEOUT_MS = 30_000
const DEFAULT_WAIT_TIMEOUT_S = 15
const MAX_WAIT_TIMEOUT_S = 120

type Ctx = Pick<ExtensionContext, "cwd" | "sessionManager">

function text(value: string, details: Record<string, unknown> = {}) {
  return { content: [{ type: "text" as const, text: value }], details }
}

function formatTab(tab: BrowserTabSummary): string {
  const parts = [`${tab.id} (${tab.title || tab.url || "blank"})`]

  if (tab.url) parts.push(tab.url)
  parts.push(tab.loading ? "loading" : "ready")
  parts.push(tab.humanControl ? "control=human" : "control=agent")
  parts.push(`epoch=${tab.epoch}`)

  if (tab.errorCount > 0) parts.push(`errors=${tab.errorCount}`)
  return parts.join(" · ")
}

function formatErrors(entries: readonly BrowserConsoleEntry[] | undefined): string {
  if (!entries?.length) return ""
  return entries
    .map((entry) => {
      const src = entry.source ? ` (${entry.source})` : ""
      return `[${entry.level}] ${entry.message}${src}`
    })
    .join("\n")
}

function callHost<Call extends HostCall>(
  pi: ExtensionAPI,
  call: Call,
  timeoutMs = DEFAULT_CALL_TIMEOUT_MS,
): Promise<HostCallOutcome<Call["op"]>> {
  return new Promise((resolve) => {
    let settled = false
    const finish = (outcome: HostCallOutcome) => {
      if (settled) return
      settled = true
      clearTimeout(timer)
      resolve(outcome as HostCallOutcome<Call["op"]>)
    }
    const timer = setTimeout(() => {
      finish({
        ok: false,
        error: {
          code: "unavailable",
          message:
            "Desktop browser host did not respond. Ensure the piggy desktop app is connected.",
        },
      })
    }, timeoutMs + 2_000)

    timer.unref()
    const envelope: HostCallEnvelope = {
      call,
      timeoutMs,
      respond: finish,
    }

    pi.events.emit(HOST_CALL_CHANNEL, envelope)
  })
}

function formatFailure(outcome: Extract<HostCallOutcome, { ok: false }>): string {
  return `Browser error (${outcome.error.code}): ${outcome.error.message}`
}

export function createBrowserExtension() {
  return function browser(pi: ExtensionAPI) {
    const sessionOf = (ctx: Ctx) => ctx.sessionManager.getSessionId()

    const register = (definition: {
      name: string
      label: string
      description: string
      properties: Record<string, unknown>
      required: string[]
      run(
        params: Record<string, unknown>,
        ctx: Ctx,
      ): Promise<{
        content: Array<
          { type: "text"; text: string } | { type: "image"; data: string; mimeType: string }
        >
        details: Record<string, unknown>
      }>
    }) =>
      pi.registerTool({
        name: definition.name,
        label: definition.label,
        description: definition.description,
        parameters: {
          type: "object",
          properties: definition.properties,
          required: definition.required,
        } as never,
        execute: async (_id, params, _signal, _update, ctx) =>
          definition.run(params as Record<string, unknown>, ctx),
      } as ToolDefinition)

    register({
      name: "browser_list",
      label: "List browser tabs",
      description:
        "List built-in browser tabs open in this session, including URL, title, loading state, human/agent control owner, epoch, and captured console/network error count.",
      properties: {},
      required: [],
      async run(_params, ctx) {
        const outcome = await callHost(pi, {
          op: "browser.list",
          sessionId: sessionOf(ctx),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const tabs = (outcome.result as HostCallResultFor<"browser.list">).tabs

        if (tabs.length === 0)
          return text("No browser tabs are open in this session.", { tabs: [] })
        return text(tabs.map(formatTab).join("\n"), { tabs })
      },
    })

    register({
      name: "browser_open",
      label: "Open browser tab",
      description:
        "Open a web page in the built-in browser and wait for initial load. Pass `url` for a website or `port` for a local dev server (for example port=5173). The page stays in the background unless `reveal=true`; the user can open it from the Browser tab in the top bar. Reuses an existing agent tab unless `reuseExisting=false` (parallel subagents should pass `reuseExisting=false`).",
      properties: {
        url: { type: "string", description: "URL to open" },
        port: { type: "number", description: "Localhost port to open (e.g. 5173)" },
        reuseExisting: {
          type: "boolean",
          description: "Reuse an existing agent-controlled tab in this session (default true)",
        },
        reveal: {
          type: "boolean",
          description: "Show the browser in the main area (default false)",
        },
      },
      required: [],
      async run(params, ctx) {
        const url =
          typeof params.url === "string" && params.url.trim() ? params.url.trim() : undefined
        const port =
          typeof params.port === "number" && params.port > 0 ? Math.floor(params.port) : undefined
        const reuseExisting =
          typeof params.reuseExisting === "boolean" ? params.reuseExisting : true
        const reveal = typeof params.reveal === "boolean" ? params.reveal : false
        const outcome = await callHost(pi, {
          op: "browser.open",
          sessionId: sessionOf(ctx),
          ...(url ? { url } : {}),
          ...(port ? { port } : {}),
          reuseExisting,
          reveal,
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const tab = (outcome.result as HostCallResultFor<"browser.open">).tab
        return text(`Opened ${formatTab(tab)}`, { tab })
      },
    })

    register({
      name: "browser_navigate",
      label: "Navigate browser tab",
      description:
        "Navigate an existing browser tab to a new `url` or localhost `port`, or perform `action` (back, forward, reload). Blocked while a human holds control.",
      properties: {
        tabId: { type: "string", description: "Tab id returned by browser_open or browser_list" },
        url: { type: "string", description: "Target URL" },
        port: { type: "number", description: "Target localhost port" },
        action: {
          type: "string",
          enum: ["back", "forward", "reload"],
          description: "History navigation or reload",
        },
      },
      required: ["tabId"],
      async run(params, ctx) {
        const url =
          typeof params.url === "string" && params.url.trim() ? params.url.trim() : undefined
        const port =
          typeof params.port === "number" && params.port > 0 ? Math.floor(params.port) : undefined
        const action =
          params.action === "back" || params.action === "forward" || params.action === "reload"
            ? params.action
            : undefined
        const outcome = await callHost(pi, {
          op: "browser.navigate",
          sessionId: sessionOf(ctx),
          tabId: String(params.tabId),
          ...(url ? { url } : {}),
          ...(port ? { port } : {}),
          ...(action ? { action } : {}),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const tab = (outcome.result as HostCallResultFor<"browser.navigate">).tab
        return text(`Navigated ${formatTab(tab)}`, { tab })
      },
    })

    register({
      name: "browser_snapshot",
      label: "Snapshot browser page",
      description:
        "Inspect a browser tab's semantic accessibility tree with interactive element refs (`[ref=e1]`), plus recent console/runtime errors. Read-only and works even while a human controls the tab. Set `screenshot=true` to also capture a visual PNG of the page.",
      properties: {
        tabId: { type: "string", description: "Tab id returned by browser_open or browser_list" },
        selector: {
          type: "string",
          description: "Optional CSS selector to scope the snapshot subtree",
        },
        screenshot: {
          type: "boolean",
          description: "Also capture and attach a PNG screenshot of the page (default false)",
        },
      },
      required: ["tabId"],
      async run(params, ctx) {
        const selector =
          typeof params.selector === "string" && params.selector.trim()
            ? params.selector.trim()
            : undefined
        const screenshot = params.screenshot === true
        const outcome = await callHost(pi, {
          op: "browser.snapshot",
          sessionId: sessionOf(ctx),
          tabId: String(params.tabId),
          ...(selector ? { selector } : {}),
          ...(screenshot ? { screenshot: true } : {}),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"browser.snapshot">
        const sections = [formatTab(res.tab)]
        const errText = formatErrors(res.errors)

        if (errText) sections.push(`Console & runtime errors:\n${errText}`)
        sections.push(res.snapshot || "(empty page)")
        const content: Array<
          { type: "text"; text: string } | { type: "image"; data: string; mimeType: string }
        > = [{ type: "text", text: sections.join("\n\n") }]

        if (res.screenshotBase64) {
          content.push({
            type: "image",
            data: res.screenshotBase64,
            mimeType: "image/png",
          })
        }

        return {
          content,
          details: { tab: res.tab, errorCount: res.errors?.length ?? 0 },
        }
      },
    })

    register({
      name: "browser_act",
      label: "Interact with browser page",
      description:
        'Perform an interaction on a browser tab using a snapshot `ref` (preferred, e.g. "e5") or CSS `selector`. Supports click, type, fill, press, hover, and scroll. Blocked while a human holds control.',
      properties: {
        tabId: { type: "string", description: "Tab id" },
        action: {
          type: "string",
          enum: ["click", "type", "fill", "press", "hover", "scroll"],
          description: "Action to perform",
        },
        ref: { type: "string", description: "Element ref from browser_snapshot (e.g. e5)" },
        selector: { type: "string", description: "CSS selector fallback when ref is not used" },
        text: { type: "string", description: "Text to type or fill" },
        key: { type: "string", description: "Key name for press (e.g. Enter, Escape, Tab)" },
        enter: { type: "boolean", description: "Press Enter after type/fill" },
        deltaY: { type: "number", description: "Vertical pixels to scroll (positive down)" },
        timeout: {
          type: "number",
          description: "Seconds to wait for element visibility (default 10)",
        },
      },
      required: ["tabId", "action"],
      async run(params, ctx) {
        const action = String(params.action) as BrowserActAction
        const timeoutMs =
          typeof params.timeout === "number" && params.timeout > 0
            ? Math.round(Math.min(params.timeout, MAX_WAIT_TIMEOUT_S) * 1_000)
            : 10_000
        const outcome = await callHost(
          pi,
          {
            op: "browser.act",
            sessionId: sessionOf(ctx),
            tabId: String(params.tabId),
            action,
            ...(typeof params.ref === "string" && params.ref ? { ref: params.ref } : {}),
            ...(typeof params.selector === "string" && params.selector
              ? { selector: params.selector }
              : {}),
            ...(typeof params.text === "string" ? { text: params.text } : {}),
            ...(typeof params.key === "string" && params.key ? { key: params.key } : {}),
            ...(params.enter === true ? { enter: true } : {}),
            ...(typeof params.deltaY === "number" ? { deltaY: params.deltaY } : {}),
            timeoutMs,
          },
          timeoutMs + 5_000,
        )

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"browser.act">
        const suffix = res.output ? `\n${res.output}` : ""
        return text(`Acted (${action}) on ${formatTab(res.tab)}${suffix}`, { tab: res.tab })
      },
    })

    register({
      name: "browser_wait",
      label: "Wait on browser page",
      description:
        "Wait until visible `text`, a CSS `selector`, or a snapshot `ref` appears in the page, or wait for page navigation to settle.",
      properties: {
        tabId: { type: "string", description: "Tab id" },
        text: { type: "string", description: "Visible text substring to wait for" },
        selector: { type: "string", description: "CSS selector to wait for" },
        ref: { type: "string", description: "Element ref to wait for" },
        timeout: {
          type: "number",
          description: `Seconds to wait (default ${DEFAULT_WAIT_TIMEOUT_S}, max ${MAX_WAIT_TIMEOUT_S})`,
        },
      },
      required: ["tabId"],
      async run(params, ctx) {
        const timeoutS =
          typeof params.timeout === "number" && params.timeout > 0
            ? Math.min(params.timeout, MAX_WAIT_TIMEOUT_S)
            : DEFAULT_WAIT_TIMEOUT_S
        const timeoutMs = Math.round(timeoutS * 1_000)
        const outcome = await callHost(
          pi,
          {
            op: "browser.wait",
            sessionId: sessionOf(ctx),
            tabId: String(params.tabId),
            ...(typeof params.text === "string" && params.text ? { text: params.text } : {}),
            ...(typeof params.selector === "string" && params.selector
              ? { selector: params.selector }
              : {}),
            ...(typeof params.ref === "string" && params.ref ? { ref: params.ref } : {}),
            timeoutMs,
          },
          timeoutMs + 5_000,
        )

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"browser.wait">
        return text(`${formatTab(res.tab)} · matched=${String(res.matched)}`, {
          tab: res.tab,
          matched: res.matched,
        })
      },
    })

    register({
      name: "browser_console",
      label: "Read browser console errors",
      description:
        "Read captured console.error, console.warn, uncaught exceptions, unhandled promise rejections, and failed fetch requests from a browser tab.",
      properties: {
        tabId: { type: "string", description: "Tab id" },
        clear: { type: "boolean", description: "Clear captured entries after reading" },
      },
      required: ["tabId"],
      async run(params, ctx) {
        const outcome = await callHost(pi, {
          op: "browser.console",
          sessionId: sessionOf(ctx),
          tabId: String(params.tabId),
          ...(params.clear === true ? { clear: true } : {}),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"browser.console">
        const body = formatErrors(res.entries) || "(no captured console or network errors)"
        return text(`${formatTab(res.tab)}\n\n${body}`, {
          tab: res.tab,
          entries: res.entries,
        })
      },
    })

    register({
      name: "browser_eval",
      label: "Evaluate browser JS",
      description:
        "Evaluate JavaScript inside a browser tab and return the JSON-serialized result. Blocked while a human holds control.",
      properties: {
        tabId: { type: "string", description: "Tab id" },
        expression: {
          type: "string",
          description: "JavaScript code to evaluate (use return ... for statements)",
        },
      },
      required: ["tabId", "expression"],
      async run(params, ctx) {
        const outcome = await callHost(pi, {
          op: "browser.eval",
          sessionId: sessionOf(ctx),
          tabId: String(params.tabId),
          expression: String(params.expression),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"browser.eval">
        return text(`${formatTab(res.tab)}\n\n${res.value}`, {
          tab: res.tab,
          value: res.value,
        })
      },
    })

    register({
      name: "browser_close",
      label: "Close browser tab",
      description:
        "Close a browser tab when finished checking a page. Blocked while a human holds control.",
      properties: {
        tabId: { type: "string", description: "Tab id to close" },
      },
      required: ["tabId"],
      async run(params, ctx) {
        const outcome = await callHost(pi, {
          op: "browser.close",
          sessionId: sessionOf(ctx),
          tabId: String(params.tabId),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const closed = (outcome.result as HostCallResultFor<"browser.close">).closed
        return text(
          closed
            ? `Closed browser tab ${String(params.tabId)}.`
            : `Browser tab ${String(params.tabId)} was not open.`,
          { closed },
        )
      },
    })
  }
}

export default createBrowserExtension()
