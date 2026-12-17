import { posix, win32 } from "node:path"
import { localEnvironment, type Environment, type FileStat } from "@piggy/environment"
import type { DirectoryListResponse, FileTextResponse } from "@piggy/protocol"
import type { PiHostService } from "../app/service.js"
import { HttpError, type HttpDeps, type HttpRouteTable } from "./router.js"
import { searchContents } from "./content-search.js"
import { readIgnoredNames } from "../infra/git-ignore.js"

const TEXT_LIMIT = 1024 * 1024
const BINARY_PROBE = 8000

type PathApi = typeof posix

type Target = { env: Environment; file: string; root: string; path: PathApi }

type Workspace = { env: Environment; root: string; path: PathApi }

export type FileDeps = HttpDeps & { hostService: Pick<PiHostService, "isKnownWorkspace"> }

const cwd = (url: URL) => url.searchParams.get("cwd")?.trim() ?? ""

async function authorizedWorkspace(
  cwd: string,
  deps: Pick<FileDeps, "hostService">,
): Promise<Workspace | undefined> {
  if (!cwd || !(await deps.hostService.isKnownWorkspace(cwd))) return undefined
  return { env: localEnvironment, root: cwd, path: process.platform === "win32" ? win32 : posix }
}

async function resolveFile(
  cwd: string,
  requested: string,
  deps: Pick<FileDeps, "hostService">,
): Promise<Target | number> {
  const workspace = requested ? await authorizedWorkspace(cwd, deps) : undefined

  if (!workspace) return 403

  const { env, root, path } = workspace
  const file = path.resolve(root, requested)

  if (!inside(path, root, file)) return 403

  try {
    const [realRoot, realFile] = await Promise.all([env.realpath(root), env.realpath(file)])
    return inside(path, realRoot, realFile) ? { env, file: realFile, root: realRoot, path } : 403
  } catch {
    return 404
  }
}

async function openFile(url: URL, deps: FileDeps): Promise<Target> {
  const target = await resolveFile(cwd(url), url.searchParams.get("path") ?? "", deps)

  if (typeof target !== "number") return target
  throw new HttpError(target, target === 403 ? "FORBIDDEN" : "NOT_FOUND")
}

async function statFile(url: URL, deps: FileDeps): Promise<{ target: Target; info: FileStat }> {
  const target = await openFile(url, deps)
  const info = await target.env.stat(target.file)

  if (!info) throw new HttpError(404, "NOT_FOUND")
  return { target, info }
}

async function requireFile(url: URL, deps: FileDeps): Promise<{ target: Target; size: number }> {
  const { target, info } = await statFile(url, deps)

  if (info.kind !== "file") throw new HttpError(400, "NOT_A_FILE")
  return { target, size: info.size }
}

export const fsRoutes = {
  "GET /api/v1/platform/fs/text": async ({ url, deps }): Promise<FileTextResponse> => {
    const { target, size } = await requireFile(url, deps)
    return readText(target, size)
  },

  "GET /api/v1/platform/fs/list": async ({ url, deps }) => {
    const { target, info } = await statFile(url, deps)

    if (info.kind !== "directory") throw new HttpError(400, "NOT_A_DIRECTORY")
    return listDirectory(target)
  },

  "GET /api/v1/platform/fs/search": async ({ req, url, deps }) => {
    const workspace = await authorizedWorkspace(cwd(url), deps)

    if (!workspace) throw new HttpError(403, "FORBIDDEN")
    const controller = new AbortController()

    req.once("close", () => controller.abort())

    const { env, root, path } = workspace
    return searchContents(env, root, path.join, url.searchParams.get("q") ?? "", controller.signal)
  },
} satisfies HttpRouteTable<FileDeps>
const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" })

async function listDirectory({ env, file }: Target): Promise<DirectoryListResponse> {
  const listed = (await env.readdir(file))
    .filter((entry) => entry.name !== ".git")
    .sort(
      (a, b) =>
        Number(b.kind === "directory") - Number(a.kind === "directory") ||
        collator.compare(a.name, b.name),
    )
  const ignored = await readIgnoredNames(
    file,
    listed.map((entry) => entry.name),
  )
  return {
    entries: listed.map((entry) => (ignored.has(entry.name) ? { ...entry, ignored: true } : entry)),
  }
}

function inside(path: typeof posix, root: string, file: string) {
  const rel = path.relative(root, file)
  return rel === "" || (!rel.startsWith("..") && !path.isAbsolute(rel))
}

async function readText(target: Target, size: number): Promise<FileTextResponse> {
  if (size > TEXT_LIMIT) return { size, binary: false, tooLarge: true }

  const bytes = await target.env.readFile(target.file)
  const binary = bytes.subarray(0, BINARY_PROBE).includes(0)

  if (binary) return { size, binary, tooLarge: false }
  return { content: bytes.toString("utf8"), size, binary: false, tooLarge: false }
}
