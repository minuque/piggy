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
  { runBrowserScenario },
  { runTypingGuardScenario },
  { runComposerFocusScenario },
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
  { ensureArtifacts },
  { runLiveApiSmokeScenario },
] = await Promise.all([
  import("./01-onboarding.mjs"),
  import("./02-sidebar.mjs"),
  import("./03-conversation.mjs"),
  import("./04-settings.mjs"),
  import("./05-workspace.mjs"),
  import("./06-terminal.mjs"),
  import("./07-browser.mjs"),
  import("./08-typing-guard.mjs"),
  import("./09-composer-focus.mjs"),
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
  ["07-browser", runBrowserScenario],
  ["08-typing-guard", runTypingGuardScenario],
  ["09-composer-focus", runComposerFocusScenario],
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
  ["smoke-live-api", runLiveApiSmokeScenario],
]

try {
  const binPath = ensureArtifacts(buildDir)
  for (const [name, fn] of scenarios) {
    if (filter && !name.includes(filter)) continue
    await fn(binPath)
  }
} finally {
  await rm(buildDir, { recursive: true, force: true, maxRetries: 5 })
}
