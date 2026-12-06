import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"

import { runOnboardingScenario } from "./e2e-native/01-onboarding.mjs"
import { runSidebarScenario } from "./e2e-native/02-sidebar.mjs"
import { runConversationScenario } from "./e2e-native/03-conversation.mjs"
import { runSettingsScenario } from "./e2e-native/04-settings.mjs"
import { ensureArtifacts } from "./e2e-native/harness.mjs"
import { runLiveApiSmokeScenario } from "./e2e-native/smoke-live-api.mjs"

const filter = process.argv[2]?.trim()
const buildDir = await mkdtemp(join(tmpdir(), "pig-native-e2e-bin-"))

const scenarios = [
  ["01-onboarding", runOnboardingScenario],
  ["02-sidebar", runSidebarScenario],
  ["03-conversation", runConversationScenario],
  ["04-settings", runSettingsScenario],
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
