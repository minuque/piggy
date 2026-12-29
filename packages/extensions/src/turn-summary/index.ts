import { execFile } from "node:child_process"
import { readFile, stat } from "node:fs/promises"
import { basename, extname, isAbsolute, relative, resolve } from "node:path"
import { promisify } from "node:util"
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  BOARD_ADD_TOOL,
  BOARD_MERMAID_TOOL,
  BOARD_READ_TOOL,
  BOARD_UPDATE_TOOL,
  BOARD_VIEW_TOOL,
  GENERATE_IMAGES_TOOL,
  type PiggyUiDiffFile,
  type PiggyUiDiffSummaryCard,
  type PiggyUiTurnArtifact,
} from "@piggy/protocol/source"

const execFileAsync = promisify(execFile)

const CUSTOM_TYPE = "turn-summary"
const CARD_TITLE = "本轮产物"
const MAX_ITEMS = 30
const MAX_LINE_COUNT_BYTES = 1024 * 1024
const GIT_TIMEOUT_MS = 2_000
const FILE_TOOLS = new Set(["edit", "write"])
const BOARD_WRITE_TOOLS = new Set<string>([BOARD_ADD_TOOL, BOARD_UPDATE_TOOL, BOARD_MERMAID_TOOL])
const READ_ONLY_TOOLS = new Set<string>([
  "read",
  "grep",
  "find",
  "ls",
  BOARD_READ_TOOL,
  BOARD_VIEW_TOOL,
])
const IMAGE_EXTS = new Set([
  ".png",
  ".jpg",
  ".jpeg",
  ".webp",
  ".gif",
  ".svg",
  ".bmp",
  ".tif",
  ".tiff",
])
const IMAGE_SAVED_RE = /\[Image saved to ([^\]]+?)(?:\s+\([^)\r\n]*\))?\]/g
const IMAGE_TOOL_NAME_RE = /(?:^|__)(?:generate_images?|generation_result|take_screenshot)$/i
const IMAGE_PATH_TOKEN_RE =
  /(?:[A-Za-z]:[\\/]|\/|\.\.?[\\/]|[\w.-]+[\\/])[^\s"'`<>()[\]{},;*?]+\.(?:png|jpe?g|webp|gif|svg|bmp|tiff?)\b/gi
const OUTPUT_ERROR_JSON_RE = /"isError"\s*:\s*true\b/i
const OUTPUT_ERROR_PREFIX_RE =
  /(?:^|[\r\n"]|\btext"\s*:\s*")\s*(?:script\s+)?(?:error|access denied|permission denied|enoent|failed to)\s*:/i

interface TrackedFile {
  display: string
  abs: string
  insideCwd: boolean
}

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined
}

function parseArgsObject(raw: unknown): Record<string, unknown> | undefined {
  if (typeof raw === "string") {
    try {
      return asRecord(JSON.parse(raw))
    } catch {
      return undefined
    }
  }
  return asRecord(raw)
}

function isBlockedArtifactPath(rawPath: string): boolean {
  const trimmed = rawPath.trim()
  if (!trimmed) return true
  if (/^(?:https?|data|javascript):/i.test(trimmed)) return true
  if (trimmed.startsWith("\\\\") || trimmed.startsWith("//")) return true
  return false
}

function isImagePath(rawPath: string): boolean {
  return IMAGE_EXTS.has(extname(rawPath.trim()).toLowerCase())
}

function normalizeTarget(cwd: string, rawPath: string): TrackedFile {
  const trimmed = rawPath.trim()
  const abs = resolve(cwd, trimmed)
  const rel = relative(cwd, abs)
  const insideCwd = rel !== "" && !rel.startsWith("..") && !isAbsolute(rel)
  const display = (insideCwd ? rel : abs).replaceAll("\\", "/")
  return { display, abs, insideCwd }
}

function collectContentTexts(content: unknown): string[] {
  if (!Array.isArray(content)) return []
  const texts: string[] = []
  for (const part of content) {
    const rec = asRecord(part)
    if (rec?.type === "text" && typeof rec.text === "string" && rec.text.trim()) {
      texts.push(rec.text)
    }
  }
  return texts
}

function collectDetailImagePaths(details: unknown): string[] {
  const paths: string[] = []
  const root = asRecord(details)
  if (!root) return paths
  const lists = [asRecord(root.subject)?.images, root.images]
  for (const list of lists) {
    if (!Array.isArray(list)) continue
    for (const item of list) {
      if (typeof item === "string" && item.trim()) {
        paths.push(item.trim())
        continue
      }
      const rec = asRecord(item)
      const raw = rec?.path ?? rec?.filePath ?? rec?.file_path
      if (typeof raw === "string" && raw.trim()) paths.push(raw.trim())
    }
  }
  return paths
}

function collectSavedImagePaths(texts: string[]): string[] {
  const paths: string[] = []
  for (const text of texts) {
    IMAGE_SAVED_RE.lastIndex = 0
    for (const match of text.matchAll(IMAGE_SAVED_RE)) {
      const candidate = match[1]?.trim()
      if (candidate && !isBlockedArtifactPath(candidate)) {
        paths.push(candidate)
      }
    }
  }
  return paths
}

function outputLooksLikeError(text: string): boolean {
  return OUTPUT_ERROR_JSON_RE.test(text) || OUTPUT_ERROR_PREFIX_RE.test(text)
}

function collectTextImagePaths(texts: string[]): string[] {
  const paths: string[] = []
  for (const text of texts) {
    if (outputLooksLikeError(text)) continue
    const cleaned = text.replace(/https?:\/\/\S+/gi, " ").replace(/(?:\\\\|\/\/)\S+/g, " ")
    IMAGE_PATH_TOKEN_RE.lastIndex = 0
    for (const match of cleaned.matchAll(IMAGE_PATH_TOKEN_RE)) {
      const candidate = match[0]?.trim()
      if (candidate && !isBlockedArtifactPath(candidate) && isImagePath(candidate)) {
        paths.push(candidate)
      }
    }
  }
  return paths
}

async function countFileLines(absPath: string): Promise<number> {
  try {
    const info = await stat(absPath)
    if (!info.isFile() || info.size > MAX_LINE_COUNT_BYTES) return 0
    const content = await readFile(absPath, "utf8")
    if (!content) return 0
    const lines = content.split(/\r?\n/)
    return content.endsWith("\n") ? Math.max(0, lines.length - 1) : lines.length
  } catch {
    return 0
  }
}

async function isGitWorkTree(cwd: string): Promise<boolean> {
  try {
    const { stdout } = await execFileAsync("git", ["rev-parse", "--is-inside-work-tree"], {
      cwd,
      encoding: "utf8",
      timeout: GIT_TIMEOUT_MS,
      windowsHide: true,
    })
    return stdout.trim() === "true"
  } catch {
    return false
  }
}

async function readGitLineStats(
  cwd: string,
  entry: TrackedFile,
): Promise<{ add: number; del: number }> {
  if (!entry.insideCwd) return { add: 0, del: 0 }

  try {
    const { stdout } = await execFileAsync("git", ["diff", "--numstat", "--", entry.display], {
      cwd,
      encoding: "utf8",
      timeout: GIT_TIMEOUT_MS,
      windowsHide: true,
    })
    const line = stdout.split(/\r?\n/).find((item) => item.trim().length > 0)
    if (line) {
      const [addRaw = "", delRaw = ""] = line.split("\t")
      if (/^\d+$/.test(addRaw) && /^\d+$/.test(delRaw)) {
        return { add: Number(addRaw), del: Number(delRaw) }
      }
      return { add: 0, del: 0 }
    }

    const untracked = await execFileAsync(
      "git",
      ["ls-files", "--others", "--exclude-standard", "--", entry.display],
      {
        cwd,
        encoding: "utf8",
        timeout: GIT_TIMEOUT_MS,
        windowsHide: true,
      },
    )
    if (untracked.stdout.trim()) {
      return { add: await countFileLines(entry.abs), del: 0 }
    }
  } catch {
    return { add: 0, del: 0 }
  }

  return { add: 0, del: 0 }
}

function buildFallbackText(files: PiggyUiDiffFile[], artifacts: PiggyUiTurnArtifact[]): string {
  const parts: string[] = []
  if (files.length > 0) parts.push(`${files.length} 个文件`)
  const fileArtifactCount = artifacts.filter((item) => item.kind === "file").length
  const imageCount = artifacts.filter((item) => item.kind === "image").length
  const boardCount = artifacts.filter((item) => item.kind === "board").length
  if (fileArtifactCount > 0) parts.push(`${fileArtifactCount} 个附件`)
  if (imageCount > 0) parts.push(`${imageCount} 张图片`)
  if (boardCount > 0) parts.push(`${boardCount} 个画板`)

  return [
    `${CARD_TITLE}：${parts.join("，")}`,
    ...files.map((file) => `- ${file.path} (+${file.add} -${file.del})`),
    ...artifacts.map((artifact) => `- ${artifact.label} (${artifact.target})`),
  ].join("\n")
}

export default function turnSummary(pi: ExtensionAPI) {
  const files = new Map<string, TrackedFile>()
  const artifacts = new Map<string, PiggyUiTurnArtifact>()

  const reset = () => {
    files.clear()
    artifacts.clear()
  }

  const addFile = (cwd: string, rawPath: string) => {
    if (isBlockedArtifactPath(rawPath)) return
    const target = normalizeTarget(cwd, rawPath)
    if (!files.has(target.display) && files.size < MAX_ITEMS) files.set(target.display, target)
  }

  const addArtifact = (artifact: PiggyUiTurnArtifact) => {
    const key = `${artifact.kind}:${artifact.target}`
    if (!artifacts.has(key) && artifacts.size < MAX_ITEMS) artifacts.set(key, artifact)
  }

  const addImagePath = (cwd: string, rawPath: string) => {
    if (isBlockedArtifactPath(rawPath)) return
    const target = normalizeTarget(cwd, rawPath)
    const label = basename(target.display) || target.display
    addArtifact({ kind: "image", label, target: target.display })
  }

  pi.on("agent_start", () => {
    reset()
  })

  pi.on("tool_result", (event, ctx) => {
    if (event.isError || READ_ONLY_TOOLS.has(event.toolName)) return

    if (FILE_TOOLS.has(event.toolName)) {
      const rawPath = asRecord(event.input)?.path
      if (typeof rawPath === "string" && rawPath.trim()) addFile(ctx.cwd, rawPath)
      return
    }

    if (event.toolName === GENERATE_IMAGES_TOOL) {
      for (const rawPath of collectDetailImagePaths(event.details)) {
        addImagePath(ctx.cwd, rawPath)
      }
      return
    }

    if (BOARD_WRITE_TOOLS.has(event.toolName)) {
      const sessionId = ctx.sessionManager.getSessionId()?.trim() || "board"
      addArtifact({ kind: "board", label: "会话画板", target: sessionId })
      return
    }

    let hasImageProducerCall = IMAGE_TOOL_NAME_RE.test(event.toolName)
    let hasBoardWriteCall = false

    if (event.toolName === "codemode") {
      const calls = asRecord(event.details)?.calls
      if (Array.isArray(calls)) {
        for (const entry of calls) {
          const call = asRecord(entry)
          if (!call || call.status !== "ok" || typeof call.name !== "string") continue
          if (FILE_TOOLS.has(call.name)) {
            const rawPath = parseArgsObject(call.args)?.path
            if (typeof rawPath === "string" && rawPath.trim()) addFile(ctx.cwd, rawPath)
            continue
          }
          if (BOARD_WRITE_TOOLS.has(call.name)) {
            hasBoardWriteCall = true
            continue
          }
          if (IMAGE_TOOL_NAME_RE.test(call.name)) {
            hasImageProducerCall = true
          }
        }
      }
    }

    for (const rawPath of collectDetailImagePaths(event.details)) {
      addImagePath(ctx.cwd, rawPath)
    }

    const texts = collectContentTexts(event.content)
    for (const rawPath of collectSavedImagePaths(texts)) {
      addImagePath(ctx.cwd, rawPath)
    }
    if (hasImageProducerCall) {
      for (const rawPath of collectTextImagePaths(texts)) {
        addImagePath(ctx.cwd, rawPath)
      }
    }
    if (hasBoardWriteCall) {
      const sessionId = ctx.sessionManager.getSessionId()?.trim() || "board"
      addArtifact({ kind: "board", label: "会话画板", target: sessionId })
    }
  })

  pi.on("agent_end", async (_event, ctx) => {
    if (files.size === 0 && artifacts.size === 0) return

    const turnFiles = [...files.values()]
    const turnArtifacts = [...artifacts.values()]
    reset()

    const inGit = turnFiles.length > 0 && (await isGitWorkTree(ctx.cwd))
    const resolvedFiles: PiggyUiDiffFile[] = await Promise.all(
      turnFiles.map(async (entry) => {
        const stats = inGit ? await readGitLineStats(ctx.cwd, entry) : { add: 0, del: 0 }
        return { path: entry.display, add: stats.add, del: stats.del }
      }),
    )

    const piggyUi: PiggyUiDiffSummaryCard = {
      version: 1,
      kind: "diff_summary",
      title: CARD_TITLE,
      files: resolvedFiles,
      ...(turnArtifacts.length > 0 ? { artifacts: turnArtifacts } : {}),
    }

    pi.sendMessage(
      {
        customType: CUSTOM_TYPE,
        content: buildFallbackText(resolvedFiles, turnArtifacts),
        display: true,
        details: { piggyUi },
      },
      { triggerTurn: false },
    )
  })

  pi.on("session_shutdown", () => {
    reset()
  })
}
