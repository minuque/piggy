import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"

import { ensureGatewayDist } from "../ensure-gateway-dist.mjs"

ensureGatewayDist(resolve(import.meta.dirname, "../.."))

const [
  { runOnboardingScenario },
  { runSidebarScenario },
  { runConversationScenario },
  { runSettingsScenario },
  { runWorkspaceScenario },
  { runTerminalScenario },
  { runTypingGuardScenario },
  { runDraftsScenario },
  { runBackgroundScenario },
  { runExternalScenario },
  { runReplyNotesScenario },
  { runDispatcherScenario },
  { runDailyNotesScenario },
  { runBoardScenario },
  { runUsageScenario },
  { runSuggestionScenario },
  { runGenuiScenario },
  { runSidechatScenario },
  { ensureArtifacts, runWithDeadline },
  { runLiveApiSmokeScenario },
] = await Promise.all([
  import("./01-onboarding.mjs"),
  import("./02-sidebar.mjs"),
  import("./03-conversation.mjs"),
  import("./04-settings.mjs"),
  import("./05-workspace.mjs"),
  import("./06-terminal.mjs"),
  import("./08-typing-guard.mjs"),
  import("./10-drafts.mjs"),
  import("./11-background.mjs"),
  import("./12-external.mjs"),
  import("./13-reply-notes.mjs"),
  import("./14-dispatcher.mjs"),
  import("./15-daily-notes.mjs"),
  import("./16-board.mjs"),
  import("./17-usage.mjs"),
  import("./18-suggestion.mjs"),
  import("./19-genui.mjs"),
  import("./20-sidechat.mjs"),
  import("./harness.mjs"),
  import("./smoke-live-api.mjs"),
])

const filter = process.argv[2]?.trim()
const buildDir = await mkdtemp(join(tmpdir(), "piggy-native-e2e-bin-"))

const scenarios = [
  ["01-onboarding", runOnboardingScenario],
  ["02-sidebar", runSidebarScenario],
  ["03-conversation", runConversationScenario],
  ["04-settings", runSettingsScenario],
  ["05-workspace", runWorkspaceScenario],
  ["06-terminal", runTerminalScenario],
  ["08-typing-guard", runTypingGuardScenario],
  ["10-drafts", runDraftsScenario],
  ["11-background", runBackgroundScenario],
  ["12-external", runExternalScenario],
  ["13-reply-notes", runReplyNotesScenario],
  ["14-dispatcher", runDispatcherScenario],
  ["15-daily-notes", runDailyNotesScenario],
  ["16-board", runBoardScenario],
  ["17-usage", runUsageScenario],
  ["18-suggestion", runSuggestionScenario],
  ["19-genui", runGenuiScenario],
  ["20-sidechat", runSidechatScenario],
  ["smoke-live-api", runLiveApiSmokeScenario],
]

const EXCLUSIVE = ["08-typing-guard", "06-terminal", "11-background", "16-board"]
const SCENARIO_TIMEOUT_MS = 300_000
const concurrency = Math.max(1, Math.floor(Number(process.env.PIGGY_E2E_CONCURRENCY)) || 2)
const failures = []
const seconds = (since) => `${((performance.now() - since) / 1000).toFixed(1)}s`

async function runScenario(binPath, [name, fn]) {
  const startedAt = performance.now()
  try {
    await runWithDeadline(() => fn(binPath), SCENARIO_TIMEOUT_MS)
    console.log(`e2e: ${name} took ${seconds(startedAt)}`)
  } catch (error) {
    failures.push({ name, error })
    console.error(`e2e: ${name} failed after ${seconds(startedAt)}`, error)
  }
}

async function runPool(binPath, queue, size) {
  const pending = [...queue]
  const worker = async () => {
    while (pending.length > 0) await runScenario(binPath, pending.shift())
  }
  await Promise.all(Array.from({ length: size }, worker))
}

const startedAt = performance.now()
const selected = scenarios.filter(([name]) => !filter || name.includes(filter))

try {
  const binPath = ensureArtifacts(buildDir)
  await runPool(
    binPath,
    selected.filter(([name]) => !EXCLUSIVE.includes(name)),
    concurrency,
  )
  await runPool(
    binPath,
    EXCLUSIVE.flatMap((name) => selected.filter(([candidate]) => candidate === name)),
    1,
  )
} finally {
  await rm(buildDir, { recursive: true, force: true, maxRetries: 5 })
}

console.log(
  `e2e: ${selected.length - failures.length}/${selected.length} scenarios passed in ${seconds(startedAt)} (concurrency ${concurrency})`,
)
for (const { name, error } of failures) console.error(`e2e: FAILED ${name}: ${error.message}`)
process.exit(failures.length > 0 ? 1 : 0)
