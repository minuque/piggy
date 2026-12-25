import { appendFileSync, mkdirSync, rmSync, utimesSync, writeFileSync } from "node:fs"
import { mkdtemp } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { DatabaseSync } from "node:sqlite"
import { SUBAGENT_ENTRY, type UsageSummaryResponse } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"
import { localDateKey, UsageService } from "../src/domains/usage/index.js"
import Gateway from "../src/index.js"

const tempDirs: string[] = []
const services: UsageService[] = []
const gateways: Gateway[] = []

afterEach(async () => {
  for (const gw of gateways.splice(0)) await gw.stop()
  for (const svc of services.splice(0)) svc.close()
  for (const dir of tempDirs.splice(0)) rmSync(dir, { recursive: true, force: true, maxRetries: 5 })
})

async function setup() {
  const root = await mkdtemp(join(tmpdir(), "piggy-usage-"))
  const sessionDir = join(root, "sessions")
  const agentDir = join(root, "agent")
  mkdirSync(sessionDir, { recursive: true })
  mkdirSync(agentDir, { recursive: true })
  tempDirs.push(root)
  return { root, sessionDir, agentDir }
}

function createService(sessionDir: string, agentDir: string): UsageService {
  const svc = new UsageService({ sessionDir, agentDir })
  services.push(svc)
  return svc
}

function jsonl(entries: readonly Record<string, unknown>[]): string {
  return `${entries.map((entry) => JSON.stringify(entry)).join("\n")}\n`
}

function dayTimestamp(daysAgo: number, hour = 12, minute = 0): number {
  const now = new Date()
  return new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() - daysAgo,
    hour,
    minute,
    0,
    0,
  ).getTime()
}

describe("UsageService", () => {
  it("supports incremental tailing and never advances past incomplete lines", async () => {
    const { sessionDir, agentDir } = await setup()
    const file = join(sessionDir, "tail.jsonl")
    const t1 = dayTimestamp(0, 10, 0)
    const t2 = dayTimestamp(0, 10, 1)
    const t3 = dayTimestamp(0, 10, 2)

    writeFileSync(
      file,
      jsonl([
        { type: "session", id: "s1", cwd: "/proj/alpha", timestamp: t1 },
        { type: "message", id: "u1", message: { role: "user", content: "hi", timestamp: t1 } },
        {
          type: "message",
          id: "a1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t2,
            usage: {
              input: 100,
              output: 50,
              cacheRead: 20,
              cacheWrite: 0,
              cost: { total: 0.01 },
            },
          },
        },
      ]),
    )

    const partial = JSON.stringify({
      type: "message",
      id: "a2",
      message: {
        role: "assistant",
        provider: "openai",
        model: "gpt-4o",
        stopReason: "stop",
        timestamp: t3,
        usage: {
          input: 200,
          output: 100,
          cacheRead: 0,
          cacheWrite: 0,
          cost: { total: 0.02 },
        },
      },
    })
    const split = Math.floor(partial.length / 2)
    appendFileSync(file, partial.slice(0, split))

    const svc = createService(sessionDir, agentDir)
    const first = await svc.query({ range: "7d" })
    expect(first.totals.requests).toBe(1)
    expect(first.totals.inputTokens).toBe(100)
    expect(first.totals.billedMicroUsd).toBe(10_000)

    appendFileSync(file, `${partial.slice(split)}\n`)
    const second = await svc.query({ range: "7d" })
    expect(second.totals.requests).toBe(2)
    expect(second.totals.inputTokens).toBe(300)
    expect(second.totals.outputTokens).toBe(150)
    expect(second.totals.billedMicroUsd).toBe(30_000)
  })

  it("removes deleted files and handles truncated rewrites", async () => {
    const { sessionDir, agentDir } = await setup()
    const fileA = join(sessionDir, "a.jsonl")
    const fileB = join(sessionDir, "b.jsonl")
    const t = dayTimestamp(0, 9, 0)

    writeFileSync(
      fileA,
      jsonl([
        { type: "session", id: "sa", cwd: "/proj/a", timestamp: t },
        {
          type: "message",
          id: "ea1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t,
            usage: { input: 100, output: 10, cost: { total: 0.01 } },
          },
        },
      ]),
    )
    writeFileSync(
      fileB,
      jsonl([
        { type: "session", id: "sb", cwd: "/proj/b", timestamp: t },
        {
          type: "message",
          id: "eb1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t,
            usage: { input: 300, output: 30, cost: { total: 0.03 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    expect((await svc.query({ range: "7d" })).totals.requests).toBe(2)

    rmSync(fileA)
    const afterDelete = await svc.query({ range: "7d" })
    expect(afterDelete.totals.requests).toBe(1)
    expect(afterDelete.totals.inputTokens).toBe(300)

    writeFileSync(
      fileB,
      jsonl([
        { type: "session", id: "sb", cwd: "/proj/b", timestamp: t },
        {
          type: "message",
          id: "eb2",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t,
            usage: { input: 50, output: 5, cost: { total: 0.005 } },
          },
        },
      ]),
    )
    const afterRewrite = await svc.query({ range: "7d" })
    expect(afterRewrite.totals.requests).toBe(1)
    expect(afterRewrite.totals.inputTokens).toBe(50)
  })

  it("bills abandoned tree branches and deduplicates forks by entry id", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 11, 0)
    const parentFile = join(sessionDir, "parent.jsonl")
    const forkFile = join(sessionDir, "fork.jsonl")

    writeFileSync(
      parentFile,
      jsonl([
        { type: "session", id: "root-s", cwd: "/proj/tree", timestamp: t },
        {
          type: "message",
          id: "u1",
          parentId: null,
          message: { role: "user", content: "q", timestamp: t },
        },
        {
          type: "message",
          id: "branch-a",
          parentId: "u1",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            stopReason: "stop",
            timestamp: t + 1000,
            usage: { input: 100, output: 20, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "branch-b",
          parentId: "u1",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            stopReason: "stop",
            timestamp: t + 2000,
            usage: { input: 150, output: 30, cost: { total: 0.02 } },
          },
        },
        {
          type: "message",
          id: "branch-b",
          parentId: "u1",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            stopReason: "stop",
            timestamp: t + 2500,
            usage: { input: 200, output: 40, cost: { total: 0.025 } },
          },
        },
      ]),
    )

    writeFileSync(
      forkFile,
      jsonl([
        {
          type: "session",
          id: "fork-s",
          cwd: "/proj/tree",
          parentSession: parentFile,
          timestamp: t + 3000,
        },
        {
          type: "message",
          id: "branch-a",
          parentId: "u1",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            stopReason: "stop",
            timestamp: t + 1000,
            usage: { input: 100, output: 20, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "fork-only",
          parentId: "branch-a",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            stopReason: "stop",
            timestamp: t + 4000,
            usage: { input: 50, output: 10, cost: { total: 0.005 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const summary = await svc.query({ range: "7d" })
    expect(summary.totals.requests).toBe(3)
    expect(summary.totals.inputTokens).toBe(350)
    expect(summary.totals.outputTokens).toBe(70)
    expect(summary.totals.billedMicroUsd).toBe(40_000)
  })

  it("rolls subagent usage into root session and excludes subagents from activeSeconds", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 14, 0)
    const rootFile = join(sessionDir, "root.jsonl")
    const childFile = join(sessionDir, "child.jsonl")
    const grandChildFile = join(sessionDir, "grandchild.jsonl")

    writeFileSync(
      rootFile,
      jsonl([
        { type: "session", id: "main-1", cwd: "/proj/sub", timestamp: t },
        { type: "session_info", name: "Main Task", timestamp: t },
        { type: "message", id: "m-u1", message: { role: "user", content: "start", timestamp: t } },
        {
          type: "message",
          id: "m-a1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t + 60_000,
            usage: { input: 100, output: 50, cost: { total: 0.01 } },
          },
        },
      ]),
    )

    writeFileSync(
      childFile,
      jsonl([
        {
          type: "session",
          id: "sub-1",
          cwd: "/proj/sub",
          parentSession: rootFile,
          timestamp: t + 10_000,
        },
        {
          type: "custom",
          customType: SUBAGENT_ENTRY,
          data: { sessionId: "sub-1", parentSessionId: "main-1", name: "worker" },
          timestamp: t + 10_000,
        },
        {
          type: "message",
          id: "c-a1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t + 120_000,
            usage: { input: 200, output: 80, cost: { total: 0.02 } },
          },
        },
      ]),
    )

    writeFileSync(
      grandChildFile,
      jsonl([
        {
          type: "session",
          id: "sub-2",
          cwd: "/proj/sub",
          parentSession: childFile,
          timestamp: t + 15_000,
        },
        {
          type: "message",
          id: "g-a1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t + 180_000,
            usage: { input: 50, output: 20, cost: { total: 0.005 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const summary = await svc.query({ range: "7d" })
    expect(summary.totals.sessions).toBe(1)
    expect(summary.totals.requests).toBe(3)
    expect(summary.totals.activeSeconds).toBe(60)
    expect(summary.topSessions).toHaveLength(1)
    expect(summary.topSessions[0]?.sessionId).toBe("main-1")
    expect(summary.topSessions[0]?.title).toBe("Main Task")
    expect(summary.topSessions[0]?.requests).toBe(3)
    expect(summary.topSessions[0]?.subagentRequests).toBe(2)
  })

  it("captures toolResult, compaction, branch_summary and standalone usage entries", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 8, 0)
    const file = join(sessionDir, "misc.jsonl")

    writeFileSync(
      file,
      jsonl([
        { type: "session", id: "s-misc", cwd: "/proj/misc", timestamp: t },
        {
          type: "message",
          id: "tr1",
          message: {
            role: "toolResult",
            toolCallId: "tc1",
            toolName: "web",
            timestamp: t,
            usage: { input: 40, output: 10, cost: { total: 0.002 } },
          },
        },
        {
          type: "compaction",
          id: "cp1",
          timestamp: t + 1000,
          usage: { input: 500, output: 100, cost: { total: 0.01 } },
        },
        {
          type: "branch_summary",
          id: "bs1",
          timestamp: t + 2000,
          usage: { input: 300, output: 50, cost: { total: 0.006 } },
        },
        {
          type: "usage",
          id: "u-standalone",
          timestamp: t + 3000,
          usage: { input: 100, output: 20, cost: { total: 0.003 } },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const summary = await svc.query({ range: "7d" })
    expect(summary.totals.requests).toBe(4)
    expect(summary.totals.inputTokens).toBe(940)
    expect(summary.totals.outputTokens).toBe(180)
    expect(summary.totals.billedMicroUsd).toBe(21_000)
    expect(summary.byModel[0]).toMatchObject({
      key: "unknown/tools/summaries",
      provider: "unknown",
      label: "tools/summaries",
      requests: 4,
    })
  })

  it("applies dual-track billing for oauth, api key, local_free, unpriced and models.json overrides", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 12, 0)

    writeFileSync(
      join(agentDir, "auth.json"),
      JSON.stringify({
        anthropic: { type: "oauth", access: "tok" },
        openai: { type: "api_key", key: "sk-test" },
      }),
    )
    writeFileSync(
      join(agentDir, "models.json"),
      JSON.stringify({
        providers: {
          customapi: {
            models: [
              {
                id: "my-priced",
                cost: { input: 10, output: 20, cacheRead: 1, cacheWrite: 5 },
              },
            ],
          },
          anthropic: {
            modelOverrides: {
              "oauth-model": {
                cost: { input: 2, output: 10, cacheRead: 0, cacheWrite: 4 },
              },
            },
          },
        },
      }),
    )

    writeFileSync(
      join(sessionDir, "billing.jsonl"),
      jsonl([
        { type: "session", id: "s-bill", cwd: "/proj/bill", timestamp: t },
        {
          type: "message",
          id: "e-oauth",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "oauth-model",
            timestamp: t,
            usage: {
              input: 1_000_000,
              output: 100_000,
              cacheRead: 0,
              cacheWrite: 200_000,
              cacheWrite1h: 100_000,
            },
          },
        },
        {
          type: "message",
          id: "e-api",
          message: {
            role: "assistant",
            provider: "customapi",
            model: "my-priced",
            timestamp: t + 1000,
            usage: { input: 500_000, output: 100_000, cacheRead: 1_000_000, cacheWrite: 0 },
          },
        },
        {
          type: "message",
          id: "e-local",
          message: {
            role: "assistant",
            provider: "ollama",
            model: "qwen3:8b",
            timestamp: t + 2000,
            usage: { input: 10_000, output: 2_000, cacheRead: 0, cacheWrite: 0 },
          },
        },
        {
          type: "message",
          id: "e-unpriced",
          message: {
            role: "assistant",
            provider: "mystery",
            model: "unknown-llm",
            timestamp: t + 3000,
            usage: { input: 1000, output: 500, cacheRead: 0, cacheWrite: 0 },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const summary = await svc.query({ range: "7d" })
    expect(summary.totals.equivMicroUsd).toBe(4_040_000)
    expect(summary.totals.billedMicroUsd).toBe(8_000_000)
    expect(summary.totals.unpricedRequests).toBe(1)
    expect(summary.unpricedModels).toEqual(["mystery/unknown-llm"])

    const localRow = summary.byProvider.find((row) => row.key === "ollama")
    expect(localRow?.costSource).toBe("local_free")
    expect(localRow?.billedMicroUsd).toBe(0)
    expect(localRow?.equivMicroUsd).toBe(0)

    writeFileSync(
      join(agentDir, "auth.json"),
      JSON.stringify({
        anthropic: { type: "api_key", key: "sk-ant" },
      }),
    )
    const future = new Date(Date.now() + 2000)
    utimesSync(join(agentDir, "auth.json"), future, future)
    const repriced = await svc.query({ range: "7d" })
    expect(repriced.totals.equivMicroUsd).toBe(0)
    expect(repriced.totals.billedMicroUsd).toBe(12_040_000)
  })

  it("attributes events by message timestamp instead of file mtime and splits outcomes", async () => {
    const { sessionDir, agentDir } = await setup()
    const file = join(sessionDir, "dates.jsonl")
    const oldTs = dayTimestamp(5, 10, 0)
    const oldDate = localDateKey(oldTs)

    writeFileSync(
      file,
      jsonl([
        { type: "session", id: "s-date", cwd: "/proj/date", timestamp: oldTs },
        {
          type: "message",
          id: "ok1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: oldTs,
            usage: { input: 100, output: 20, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "err1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "error",
            timestamp: oldTs + 1000,
            usage: { input: 80, output: 10, cost: { total: 0.005 } },
          },
        },
        {
          type: "message",
          id: "abort1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "aborted",
            timestamp: oldTs + 2000,
            usage: { input: 60, output: 15, cost: { total: 0.004 } },
          },
        },
      ]),
    )
    const now = new Date()
    utimesSync(file, now, now)

    const svc = createService(sessionDir, agentDir)
    expect((await svc.query({ range: "today" })).totals.requests).toBe(0)

    const week = await svc.query({ range: "7d" })
    expect(week.totals.requests).toBe(3)
    expect(week.totals.answered).toBe(1)
    expect(week.totals.failed).toBe(1)
    expect(week.totals.canceled).toBe(1)
    expect(week.totals.billedMicroUsd).toBe(19_000)
    const bucket = week.series.find((b) => b.key === oldDate)
    expect(bucket?.requests).toBe(3)
  })

  it("filters short, non-answered and burst outliers when computing medianTps", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 15, 0)

    writeFileSync(
      join(sessionDir, "tps.jsonl"),
      jsonl([
        { type: "session", id: "s-tps", cwd: "/proj/tps", timestamp: t },
        {
          type: "message",
          id: "short-out",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t,
            durationMs: 1000,
            usage: { input: 50, output: 50, cost: { total: 0.001 } },
          },
        },
        {
          type: "message",
          id: "burst",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t + 1000,
            durationMs: 100,
            usage: { input: 50, output: 5000, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "error-turn",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "error",
            timestamp: t + 2000,
            durationMs: 1000,
            usage: { input: 50, output: 500, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "good-1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t + 3000,
            durationMs: 2500,
            ttftMs: 500,
            usage: { input: 50, output: 100, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "good-2",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t + 6000,
            durationMs: 2000,
            usage: { input: 50, output: 200, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "good-3",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            stopReason: "stop",
            timestamp: t + 9000,
            durationMs: 1000,
            usage: { input: 50, output: 300, cost: { total: 0.01 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    expect((await svc.query({ range: "7d" })).totals.medianTps).toBe(100)
  })

  it("rebuilds corrupted or outdated sqlite ledgers automatically", async () => {
    const { sessionDir, agentDir } = await setup()
    const dbPath = join(sessionDir, "usage.sqlite")
    const t = dayTimestamp(0, 10, 0)

    writeFileSync(dbPath, "not a sqlite database")
    writeFileSync(
      join(sessionDir, "ok.jsonl"),
      jsonl([
        { type: "session", id: "s-ok", cwd: "/proj/ok", timestamp: t },
        {
          type: "message",
          id: "m1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t,
            usage: { input: 100, output: 20, cost: { total: 0.01 } },
          },
        },
      ]),
    )

    const svc1 = createService(sessionDir, agentDir)
    expect((await svc1.query({ range: "7d" })).totals.requests).toBe(1)
    svc1.close()

    const bump = new DatabaseSync(dbPath)
    bump.exec("PRAGMA user_version = 99;")
    bump.close()

    const svc2 = createService(sessionDir, agentDir)
    expect((await svc2.query({ range: "7d" })).totals.requests).toBe(1)
  })

  it("builds today hourly buckets, all weekly buckets, 84-day heatmap and streakDays", async () => {
    const { sessionDir, agentDir } = await setup()
    const tToday = dayTimestamp(0, 9, 0)
    const tYest = dayTimestamp(1, 10, 0)
    const tOld = dayTimestamp(120, 10, 0)

    writeFileSync(
      join(sessionDir, "ranges.jsonl"),
      jsonl([
        { type: "session", id: "s-range", cwd: "/proj/range", timestamp: tOld },
        {
          type: "message",
          id: "r1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: tOld,
            usage: { input: 100, output: 10, cost: { total: 0.01 } },
          },
        },
        {
          type: "message",
          id: "r2",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: tYest,
            usage: { input: 200, output: 20, cost: { total: 0.02 } },
          },
        },
        {
          type: "message",
          id: "r3",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: tToday,
            usage: { input: 400, output: 40, cost: { total: 0.04 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const todayRes = await svc.query({ range: "today" })
    expect(todayRes.bucketUnit).toBe("hour")
    expect(todayRes.series).toHaveLength(24)
    expect(todayRes.series[9]?.requests).toBe(1)
    expect(todayRes.heatmap).toHaveLength(84)
    expect(todayRes.totals.streakDays).toBe(2)

    const allRes = await svc.query({ range: "all" })
    expect(allRes.bucketUnit).toBe("week")
    expect(allRes.totals.requests).toBe(3)
    expect(allRes.heatmap).toHaveLength(84)
    expect(allRes.heatmap.at(-1)?.level).toBe(4)
  })
})

describe("GET /api/v1/platform/usage", () => {
  it("filters by range, project, provider and costMode while preserving facet options", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 12, 0)

    writeFileSync(
      join(sessionDir, "http.jsonl"),
      jsonl([
        { type: "session", id: "s-h1", cwd: "/proj/one", timestamp: t },
        {
          type: "message",
          id: "h1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4o",
            timestamp: t,
            usage: { input: 100, output: 50, cost: { total: 0.01 } },
          },
        },
      ]),
    )
    writeFileSync(
      join(sessionDir, "http2.jsonl"),
      jsonl([
        { type: "session", id: "s-h2", cwd: "/proj/two", timestamp: t },
        {
          type: "message",
          id: "h2",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4",
            timestamp: t,
            usage: { input: 300, output: 100, cost: { total: 0.03 } },
          },
        },
      ]),
    )

    const gateway = new Gateway({
      sessionDir,
      agentDir,
      createRuntime: async () =>
        ({
          getProviders: () => [],
          getProvider: () => undefined,
          getProviderAuthStatus: () => ({ configured: false, source: "none" }),
          getModels: () => [],
          getAvailable: async () => [],
          hasConfiguredAuth: () => false,
          getModel: () => undefined,
        }) as never,
    })
    gateways.push(gateway)
    const port = await gateway.start()
    const base = `http://127.0.0.1:${port}`
    const auth = gateway.authorizationHeader()

    const params = new URLSearchParams({
      range: "7d",
      project: "/proj/one",
      provider: "openai",
      costMode: "calculate",
    })
    const res = await fetch(`${base}/api/v1/platform/usage?${params.toString()}`, {
      headers: { authorization: auth },
    })

    expect(res.status).toBe(200)
    const body = (await res.json()) as UsageSummaryResponse
    expect(body.range).toBe("7d")
    expect(body.costMode).toBe("calculate")
    expect(body.totals.requests).toBe(1)
    expect(body.totals.billedMicroUsd).toBe(10_000)
    expect(body.projects.map((p) => p.value)).toEqual(["/proj/one", "/proj/two"])
    expect(body.providers.map((p) => p.value)).toEqual(["anthropic", "openai"])
  })

  it("deduplicates Windows project paths with different case or separators", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 14, 0)

    writeFileSync(
      join(sessionDir, "win1.jsonl"),
      jsonl([
        { type: "session", id: "win-1", cwd: "G:\\AICode\\piggy", timestamp: t - 5000 },
        {
          type: "message",
          id: "w1",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4.1",
            timestamp: t - 4000,
            usage: { input: 100, output: 50, cost: { total: 0.01 } },
          },
        },
      ]),
    )
    writeFileSync(
      join(sessionDir, "win2.jsonl"),
      jsonl([
        { type: "session", id: "win-2", cwd: "g:/AICode/piggy/", timestamp: t - 2000 },
        {
          type: "message",
          id: "w2",
          message: {
            role: "assistant",
            provider: "openai",
            model: "gpt-4.1",
            timestamp: t - 1000,
            usage: { input: 200, output: 100, cost: { total: 0.02 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)

    const all = await svc.query({ range: "7d" })
    expect(all.projects).toHaveLength(1)
    expect(all.projects[0]?.label).toBe("piggy")
    expect(all.byProject).toHaveLength(1)
    expect(all.byProject[0]?.totalTokens).toBe(450)
    expect(all.byProject[0]?.billedMicroUsd).toBe(30_000)

    const filtered = await svc.query({ range: "7d", project: "g:\\aicode\\piggy" })
    expect(filtered.totals.requests).toBe(2)
    expect(filtered.totals.totalTokens).toBe(450)
  })

  it("skips JSON.parse on oversized toolResult lines while preserving surrounding events and activity", async () => {
    const { sessionDir, agentDir } = await setup()
    const t = dayTimestamp(0, 15, 0)
    const hugeBlob = "B".repeat(2_500_000)

    writeFileSync(
      join(sessionDir, "huge.jsonl"),
      jsonl([
        { type: "session", id: "huge-1", cwd: "/proj/huge", timestamp: t },
        {
          type: "message",
          id: "h-u1",
          message: { role: "user", content: "read screenshot", timestamp: t + 1000 },
        },
        {
          type: "message",
          id: "h-tr1",
          message: {
            role: "toolResult",
            content: [{ type: "text", text: hugeBlob }],
            timestamp: t + 31_000,
          },
        },
        {
          type: "message",
          id: "h-a1",
          message: {
            role: "assistant",
            provider: "anthropic",
            model: "claude-sonnet-4-5",
            timestamp: t + 61_000,
            usage: { input: 300, output: 100, cost: { total: 0.005 } },
          },
        },
      ]),
    )

    const svc = createService(sessionDir, agentDir)
    const summary = await svc.query({ range: "7d" })
    expect(summary.totals.requests).toBe(1)
    expect(summary.totals.totalTokens).toBe(400)
    expect(summary.totals.activeSeconds).toBe(60)
  })
})
