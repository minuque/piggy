import { computed, onBeforeUnmount, onMounted, ref } from "vue"
import { useI18n } from "@i18n/index.js"
import type { RuntimePreviewState, RuntimeRowItem } from "@features/onboarding/type.js"

const DEFAULT_REPORT: DesktopRuntimePreflightReport = {
  ok: false,
  checks: [],
}

export function useOnboardingRuntime() {
  const { t } = useI18n()
  const bridge = typeof window === "undefined" ? undefined : window.pigDesktop?.runtime
  const state = ref<DesktopRuntimeState>({
    report: DEFAULT_REPORT,
    installing: false,
    progress: 0,
    mirror: "official",
    justInstalled: false,
    commands: {},
    logs: [],
  })
  const checking = ref(false)
  const launching = ref(false)
  const launchError = ref("")
  const showManual = ref(false)
  const copied = ref(false)
  let unsubState: (() => void) | undefined
  let unsubLog: (() => void) | undefined
  let copyTimer = 0

  function applyState(next: DesktopRuntimeState | undefined) {
    if (!next) return
    state.value = {
      ...next,
      report: next.report ?? DEFAULT_REPORT,
      commands: next.commands ?? {},
      logs: Array.isArray(next.logs) ? next.logs : state.value.logs,
    }
  }

  onMounted(async () => {
    if (!bridge) return
    unsubState = bridge.onState(applyState)
    unsubLog = bridge.onLog((line) => {
      const nextLogs = [...state.value.logs, line]
      state.value = {
        ...state.value,
        logs: nextLogs.length > 300 ? nextLogs.slice(nextLogs.length - 300) : nextLogs,
      }
    })
    applyState(await bridge.getState())
  })

  onBeforeUnmount(() => {
    unsubState?.()
    unsubLog?.()
    window.clearTimeout(copyTimer)
  })

  function findCheck(id: DesktopRuntimeCheckItem["id"]) {
    return state.value.report.checks.find((item) => item.id === id)
  }

  const rows = computed<RuntimeRowItem[]>(() => {
    const { installing, activeTarget, progress, error, report } = state.value
    const nodeCheck = findCheck("node")
    const piCheck = findCheck("pi")
    const exportsCheck = findCheck("pi-exports")
    const sessionCheck = findCheck("session-version")
    const shellCheck = findCheck("shell")

    const nodeReady = Boolean(nodeCheck?.ok)
    const piOk = Boolean(
      piCheck?.ok &&
      (exportsCheck === undefined || exportsCheck.ok) &&
      (sessionCheck === undefined || sessionCheck.ok),
    )

    const nodeRow: RuntimeRowItem = {
      key: "node",
      label: "Node.js",
      version:
        installing && activeTarget === "node"
          ? t("onboarding.runtime.installing")
          : nodeReady
            ? (report.nodeVersion ?? t("onboarding.runtime.ready"))
            : t("onboarding.runtime.missing"),
      detail: nodeCheck?.detail ?? nodeCheck?.summary ?? t("onboarding.runtime.nodeHint"),
      status:
        installing && activeTarget === "node"
          ? "running"
          : nodeReady
            ? "success"
            : error && !nodeReady
              ? "error"
              : "idle",
      required: true,
      progress: installing && activeTarget === "node" ? progress : nodeReady ? 100 : 0,
    }

    const piFailure =
      (exportsCheck && !exportsCheck.ok ? exportsCheck.summary : undefined) ??
      (sessionCheck && !sessionCheck.ok ? sessionCheck.summary : undefined) ??
      (piCheck && !piCheck.ok ? piCheck.summary : undefined)
    const piRow: RuntimeRowItem = {
      key: "pi",
      label: "Pi CLI",
      version:
        installing && activeTarget === "pi"
          ? t("onboarding.runtime.installing")
          : piOk
            ? (report.pi?.version ?? t("onboarding.runtime.ready"))
            : piFailure && error
              ? t("onboarding.runtime.failed")
              : t("onboarding.runtime.missing"),
      detail:
        (piOk ? report.pi?.packageDir : piFailure) ??
        (nodeReady ? t("onboarding.runtime.piHint") : t("onboarding.runtime.requiresNode")),
      status:
        installing && activeTarget === "pi"
          ? "running"
          : piOk
            ? "success"
            : error && nodeReady && !piOk
              ? "error"
              : "idle",
      required: true,
      progress: installing && activeTarget === "pi" ? progress : piOk ? 100 : 0,
    }

    const items: RuntimeRowItem[] = [nodeRow, piRow]

    if (shellCheck || state.value.commands.shell) {
      const shellReady = Boolean(shellCheck?.ok)
      items.push({
        key: "shell",
        label: "Git Bash",
        version:
          installing && activeTarget === "shell"
            ? t("onboarding.runtime.installing")
            : shellReady
              ? t("onboarding.runtime.ready")
              : t("onboarding.runtime.optional"),
        detail: shellCheck?.detail ?? t("onboarding.runtime.shellHint"),
        status:
          installing && activeTarget === "shell" ? "running" : shellReady ? "success" : "warning",
        required: false,
        progress: installing && activeTarget === "shell" ? progress : shellReady ? 100 : 0,
      })
    }

    return items
  })

  const ready = computed(() => Boolean(state.value.report.ok))

  const missingTargets = computed(() =>
    rows.value.filter((row) => row.status !== "success").map((row) => row.key),
  )

  const manualCommand = computed(() => {
    const commands = state.value.commands
    const list = missingTargets.value
      .map((key) => commands[key])
      .filter((cmd): cmd is string => Boolean(cmd))
    return list.join(" && ")
  })

  const preview = computed<RuntimePreviewState>(() => ({
    ready: ready.value,
    installing: state.value.installing,
    failed: Boolean(state.value.error || launchError.value),
    statusText: state.value.installing
      ? t("onboarding.runtime.previewInstalling")
      : ready.value
        ? t("onboarding.runtime.previewReady", { version: state.value.report.pi?.version ?? "" })
        : t("onboarding.runtime.previewWaiting"),
    note: state.value.installing
      ? t("onboarding.runtime.previewNoteInstalling")
      : ready.value
        ? t("onboarding.runtime.previewNoteReady")
        : state.value.error || launchError.value || t("onboarding.runtime.previewNoteWaiting"),
    logs: state.value.logs,
  }))

  async function recheck() {
    if (!bridge || checking.value || state.value.installing) return
    checking.value = true
    launchError.value = ""

    try {
      applyState(await bridge.check())
    } finally {
      checking.value = false
    }
  }

  async function installAll(mirror: "official" | "cn" = state.value.mirror) {
    if (!bridge || state.value.installing || missingTargets.value.length === 0) return
    launchError.value = ""
    applyState(await bridge.install(missingTargets.value, mirror))
  }

  async function retryWithChinaMirror() {
    if (!bridge || state.value.installing) return
    const targets = missingTargets.value.length > 0 ? missingTargets.value : ["pi"]
    launchError.value = ""
    applyState(await bridge.install(targets, "cn"))
  }

  async function cancel() {
    if (!bridge || !state.value.installing) return
    await bridge.cancel()
  }

  async function launch() {
    if (!bridge || launching.value || !ready.value) return
    launching.value = true
    launchError.value = ""

    try {
      await bridge.launch()
    } catch (error) {
      launchError.value = error instanceof Error ? error.message : String(error)
    } finally {
      launching.value = false
    }
  }

  function toggleManual() {
    showManual.value = !showManual.value
  }

  async function copyManualCommand() {
    if (!manualCommand.value || typeof navigator === "undefined") return

    try {
      await navigator.clipboard?.writeText(manualCommand.value)
      copied.value = true
      window.clearTimeout(copyTimer)
      copyTimer = window.setTimeout(() => {
        copied.value = false
      }, 1500)
    } catch {}
  }

  return {
    state,
    rows,
    ready,
    checking,
    launching,
    launchError,
    missingTargets,
    manualCommand,
    showManual,
    copied,
    preview,
    recheck,
    installAll,
    retryWithChinaMirror,
    cancel,
    launch,
    toggleManual,
    copyManualCommand,
  }
}
