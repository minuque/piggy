export { selectComposerPrompts } from "./composer-commands.js"
export {
  extensionSettingsFile,
  patchExtensionConfig,
  readExtensionConfig,
  readExtensionManifest,
  type ExtensionConfigSnapshot,
  type ExtensionManifest,
} from "./extension-config.js"
export { readExtensionDetail, readExtensionSummary } from "./extension-detail.js"
export type { ExtensionDirs, ExtensionSource, LoadedCapabilities } from "./extension-types.js"
export { killTree, McpCli, piRunner, type PiRunOptions, type PiRunner } from "./mcp-cli.js"
export { mcpConfigFile, readMcpScope, validateServer } from "./mcp-config.js"
export { patchMcpServer, putMcpServer, removeMcpServer } from "./mcp-config-write.js"
export {
  probeMcpScope,
  toToolView,
  type McpTransportFactory,
  type ProbeMcpOptions,
} from "./mcp-probe.js"
export {
  patchModelCompactionOverride,
  patchPiSettings,
  patchScopedPiSettings,
  PI_SETTINGS_DEFAULTS,
  readPiSettings,
  readScopedPiSettings,
  resolveDefaultShellPath,
} from "./pi-settings.js"
export {
  applyModelCompactionOverride,
  applyPiSettingsPatch,
  CACHE_WARMING_MODES,
  CODEMODE_MODES,
  GLOBAL_ONLY_PI_KEYS,
  isRecord,
  PiSettingsError,
  STEERING_MODES,
  THINKING_LEVELS,
  TRANSPORTS,
  validatePiSettingsPatch,
} from "./pi-settings-patch.js"
export {
  isProjectInstructionId,
  readProjectInstructions,
  writeProjectInstruction,
} from "./project-instructions.js"
export {
  createPrompt,
  isKnownPromptPath,
  isValidPromptName,
  listPrompts,
  readPromptFile,
  setPromptEnabled,
} from "./prompts-config.js"
export {
  clearExtensionModuleCache,
  createResourceLoader,
  settingsWithoutPackages,
  type ResourceLoaderOptions,
} from "./resource-loader.js"
export { piSettingsFile } from "./settings-file.js"
export { defaultToolNames, shellToolsOption } from "./shell-tools.js"
export {
  isKnownSkillPath,
  listSkills,
  readSkillAsset,
  readSkillFile,
  setSkillEnabled,
  updateSkillSettings,
} from "./skills-config.js"
export {
  CORE_EXTENSIONS,
  discoverPiggyExtensions,
  enabledExtensionPaths,
  EXPERIMENTAL_EXTENSIONS,
  extensionSources,
  listExtensions,
  onByDefault,
  OPTIONAL_BUILTIN_EXTENSIONS,
} from "./user-extensions.js"
export {
  WorkspaceResources,
  type ResourceSlot,
  type WorkspaceResourcesOptions,
} from "./workspace-resources.js"
