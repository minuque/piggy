import { execFile } from "node:child_process"
import { readFile, stat } from "node:fs/promises"
import { basename, isAbsolute, relative, resolve } from "node:path"
import { promisify } from "node:util"
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  BOARD_ADD_TOOL,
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
const BOARD_WRITE_TOOLS = new Set<string>([BOARD_ADD_TOOL, BOARD_UPDATE_TOOL])
const READ_ONLY_TOOLS = new Set<string>([
  "read",
  "grep",
  "find",
  "ls",
  BOARD_READ_TOOL,
  BOARD_VIEW_TOOL,
])
const IMAGE_MAKER_RE = /(?:^|__)generate_images?$/i
const VIDEO_MAKER_RE = /(?:^|__)(?:generate|text_to|image_to)_video$/i
const SPEECH_MAKER_RE =
  /(?:^|__)(?:text_to_speech|text_to_audio|speech_to_speech|generate_speech)$/i
const MEDIA_POLL_RE = /(?:^|__)(?:generation_result|query_video_generation)$/i
const IMAGE_EXT = "png|jpe?g|webp|gif|svg|bmp|tiff?"
const AUDIO_EXT = "mp3|wav|m4a|aac|ogg|opus|flac"
const VIDEO_EXT = "mp4|m4v|mov|webm|mkv|avi"
const MEDIA_EXT = `(?:${IMAGE_EXT}|${AUDIO_EXT}|${VIDEO_EXT})`
const AUDIO_FILE_RE = new RegExp(String.raw`\.(?:${AUDIO_EXT})$`, "i")
const VIDEO_FILE_RE = new RegExp(String.raw`\.(?:${VIDEO_EXT})$`, "i")
const CODEMODE_IMAGE_MODEL = "models.generateImages"
const MAX_ESCAPE_DEPTH = 3
const CODEMODE_IMAGE_RE = /\[Image saved to ([^\]]+?)(?:\s+\([^)\r\n]*\))?\]/g
const SAVED_BLOCK_RE = /saved to:\r?\n((?:- [^\r\n]*(?:\r?\n|$))+)/g
const SAVED_LINE_RE = new RegExp(String.raw`^- (.+?\.${MEDIA_EXT})(?:["'\s\\]|$)`, "gim")
const SAVED_AS_RE = new RegExp(
  String.raw`(?:file|video|audio) saved as:[ \t]*([^\r\n]+?\.${MEDIA_EXT})(?:["'\s\\.]|$)`,
  "gi",
)
const REFERENCE_IMAGES_RE = /reference_?images\\*["']?\s*:\s*\[([^\]]*)/gi
const IMAGE_PATH_TOKEN_RE = new RegExp(
  String.raw`(?:[A-Za-z]:[\\/]|\/|\.\.?[\\/]|[\w.-]+[\\/])[^\s"'\x60<>()[\]{},;*?]+\.${MEDIA_EXT}\b`,
  "gi",
)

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

function collectSubjectImagePaths(details: unknown): string[] {
  const images = asRecord(asRecord(details)?.subject)?.images
  if (!Array.isArray(images)) return []
  return images.flatMap((image) => {
    const path = asRecord(image)?.path
    return typeof path === "string" && path.trim() ? [path.trim()] : []
  })
}

function matches(text: string, pattern: RegExp): string[] {
  return Array.from(text.matchAll(pattern), (match) => match[1] ?? match[0])
}

const collapsePath = (path: string) => path.trim().replaceAll(/\\{2,}/g, "\\")

const imagePathKey = (path: string) =>
  path
    .trim()
    .replaceAll(/[\\/]+/g, "/")
    .replace(/^\.\//, "")
    .toLowerCase()

type MediaKind = "image" | "speech" | "video"

function mediaKindOf(path: string): MediaKind {
  if (AUDIO_FILE_RE.test(path)) return "speech"
  return VIDEO_FILE_RE.test(path) ? "video" : "image"
}

function madeKind(tool: string): MediaKind | undefined {
  if (IMAGE_MAKER_RE.test(tool)) return "image"
  if (SPEECH_MAKER_RE.test(tool)) return "speech"
  return VIDEO_MAKER_RE.test(tool) ? "video" : undefined
}

const returnsMedia = (tool: string) => madeKind(tool) !== undefined || MEDIA_POLL_RE.test(tool)

function reportedImagePaths(output: string): string[] {
  let text = output
  for (let depth = 0; depth < MAX_ESCAPE_DEPTH; depth += 1) {
    const paths = matches(text, SAVED_BLOCK_RE).flatMap((block) => matches(block, SAVED_LINE_RE))
    paths.push(...matches(text, SAVED_AS_RE))
    if (paths.length > 0) return paths.map(collapsePath)
    text = text.replaceAll(/\\([\\nr"])/g, (_, char: string) =>
      char === "n" ? "\n" : char === "r" ? "\r" : char,
    )
  }
  return []
}

function mentionedImagePaths(text: string): string[] {
  const cleaned = text
    .replaceAll(CODEMODE_IMAGE_RE, " ")
    .replaceAll(/https?:\/\/\S+/gi, " ")
    .replaceAll(/(^|[\s"'(=])(?:\\\\|\/\/)\S+/g, "$1 ")
  return matches(cleaned, IMAGE_PATH_TOKEN_RE).map(collapsePath)
}

const referenceImagePaths = (text: string) =>
  matches(text, REFERENCE_IMAGES_RE).flatMap(mentionedImagePaths)

function imageInputPaths(name: string, args: string): string[] {
  const kind = madeKind(name)
  if (kind === "image") return referenceImagePaths(args)
  return mentionedImagePaths(args).filter((path) => mediaKindOf(path) !== kind)
}

function generatedImagePaths(output: string, inputs: string[]): string[] {
  const reported = reportedImagePaths(output)
  if (reported.length > 0) return reported
  const used = inputs.map(imagePathKey)
  return mentionedImagePaths(output).filter((path) => {
    const key = imagePathKey(path)
    return !used.some(
      (input) => key === input || key.endsWith(`/${input}`) || input.endsWith(`/${key}`),
    )
  })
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

async function readGitHead(cwd: string): Promise<string | null> {
  try {
    const { stdout } = await execFileAsync("git", ["rev-parse", "--verify", "HEAD"], {
      cwd,
      encoding: "utf8",
      timeout: GIT_TIMEOUT_MS,
      windowsHide: true,
    })
    const head = stdout.trim()
    return head || null
  } catch {
    return null
  }
}

function parseNumstatLine(stdout: string): { add: number; del: number } | null {
  const line = stdout.split(/\r?\n/).find((item) => item.trim().length > 0)
  if (!line) return null
  const [addRaw = "", delRaw = ""] = line.split("\t")
  if (/^\d+$/.test(addRaw) && /^\d+$/.test(delRaw)) {
    return { add: Number(addRaw), del: Number(delRaw) }
  }
  return { add: 0, del: 0 }
}

async function runGitNumstat(
  cwd: string,
  args: string[],
): Promise<{ add: number; del: number } | null> {
  try {
    const { stdout } = await execFileAsync("git", ["diff", "--numstat", ...args], {
      cwd,
      encoding: "utf8",
      timeout: GIT_TIMEOUT_MS,
      windowsHide: true,
    })
    return parseNumstatLine(stdout)
  } catch {
    return null
  }
}

async function readGitLineStats(
  cwd: string,
  entry: TrackedFile,
  baseRef: string | null,
): Promise<{ add: number; del: number }> {
  if (!entry.insideCwd) return { add: 0, del: 0 }

  if (baseRef) {
    const vsBase = await runGitNumstat(cwd, [baseRef, "--", entry.display])
    if (vsBase) return vsBase
  }

  const vsHead = await runGitNumstat(cwd, ["HEAD", "--", entry.display])
  if (vsHead) return vsHead

  const unstaged = await runGitNumstat(cwd, ["--", entry.display])
  if (unstaged) return unstaged

  const staged = await runGitNumstat(cwd, ["--cached", "--", entry.display])
  if (staged) return staged

  try {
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
  let startHeadPromise: Promise<string | null> = Promise.resolve(null)

  const reset = () => {
    files.clear()
    artifacts.clear()
    startHeadPromise = Promise.resolve(null)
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
    const kind = mediaKindOf(target.display) === "image" ? "image" : "file"
    addArtifact({ kind, label, target: target.display })
  }

  pi.on("agent_start", async (_event, ctx) => {
    reset()
    startHeadPromise = readGitHead(ctx.cwd)
    await startHeadPromise
  })

  pi.on("tool_result", (event, ctx) => {
    if (event.isError || READ_ONLY_TOOLS.has(event.toolName)) return

    if (FILE_TOOLS.has(event.toolName)) {
      const rawPath = asRecord(event.input)?.path
      if (typeof rawPath === "string" && rawPath.trim()) addFile(ctx.cwd, rawPath)
      return
    }

    if (event.toolName === GENERATE_IMAGES_TOOL) {
      for (const rawPath of collectSubjectImagePaths(event.details)) {
        addImagePath(ctx.cwd, rawPath)
      }
      return
    }

    if (BOARD_WRITE_TOOLS.has(event.toolName)) {
      const sessionId = ctx.sessionManager.getSessionId()?.trim() || "board"
      addArtifact({ kind: "board", label: "会话画板", target: sessionId })
      return
    }

    const input = JSON.stringify(event.input ?? {})
    const imageInputs = imageInputPaths(event.toolName, input)
    let madeImages = returnsMedia(event.toolName)
    let madeInlineImages = false
    let hasBoardWriteCall = false

    if (event.toolName === "codemode") {
      imageInputs.splice(0, imageInputs.length, ...referenceImagePaths(input))
      const calls = asRecord(event.details)?.calls
      if (Array.isArray(calls)) {
        for (const entry of calls) {
          const call = asRecord(entry)
          if (!call || typeof call.name !== "string") continue
          if (typeof call.args === "string") {
            imageInputs.push(...imageInputPaths(call.name, call.args))
          }
          if (call.status !== "ok") continue
          if (FILE_TOOLS.has(call.name)) {
            const rawPath = parseArgsObject(call.args)?.path
            if (typeof rawPath === "string" && rawPath.trim()) addFile(ctx.cwd, rawPath)
            continue
          }
          if (BOARD_WRITE_TOOLS.has(call.name)) {
            hasBoardWriteCall = true
            continue
          }
          if (call.name === CODEMODE_IMAGE_MODEL) madeInlineImages = true
          if (returnsMedia(call.name)) madeImages = true
        }
      }
    }

    if (madeImages || madeInlineImages) {
      const output = collectContentTexts(event.content).join("\n")
      const paths = generatedImagePaths(output, imageInputs)
      if (paths.length === 0 && madeInlineImages) paths.push(...matches(output, CODEMODE_IMAGE_RE))
      for (const rawPath of paths) addImagePath(ctx.cwd, rawPath)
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
    const headPromise = startHeadPromise
    reset()

    const inGit = turnFiles.length > 0 && (await isGitWorkTree(ctx.cwd))
    const baseRef = inGit ? await headPromise : null
    const resolvedFiles: PiggyUiDiffFile[] = await Promise.all(
      turnFiles.map(async (entry) => {
        const stats = inGit ? await readGitLineStats(ctx.cwd, entry, baseRef) : { add: 0, del: 0 }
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
