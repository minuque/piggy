import { open, stat } from "node:fs/promises"
import { isAbsolute } from "node:path"
import type { GenuiMediaSource } from "@piggy/protocol/source"

import {
  describe,
  isRecord,
  optionalEnum,
  rejectUnknownFields,
  requiredText,
  type ElementContext,
  type MediaRule,
  type Raw,
} from "./component.ts"

const HEAD_BYTES = 64

export const mediaSourceSchema = {
  type: "object",
  description: "Where the media comes from",
  properties: {
    kind: { type: "string", enum: ["file"] },
    path: { type: "string", description: "Absolute path of a local file" },
  },
  required: ["kind", "path"],
}

export function readMediaSource(raw: Raw, ctx: ElementContext): GenuiMediaSource {
  const { source } = raw

  if (!isRecord(source)) return ctx.fail("source", `must be an object, got ${describe(source)}`)
  const inner = ctx.within("source")
  const kind =
    optionalEnum(source, "kind", ["file"] as const, inner) ??
    inner.fail("kind", 'is required; use "file"')

  rejectUnknownFields(source, ["kind", "path", "mimeType"], inner)
  const path = requiredText(source, "path", inner)

  if (!isAbsolute(path)) inner.fail("path", `must be an absolute path, got ${describe(path)}`)
  return { kind, path }
}

export async function verifyMedia(
  source: GenuiMediaSource,
  rule: MediaRule,
  ctx: ElementContext,
): Promise<GenuiMediaSource> {
  const inner = ctx.within("source")
  const { path } = source
  const unreadable = (error: NodeJS.ErrnoException) =>
    inner.fail("path", `cannot be read (${error.code ?? error.message}): ${path}`)
  const info = await stat(path).catch(unreadable)

  if (!info.isFile()) return inner.fail("path", `is not a regular file: ${path}`)
  if (info.size > rule.maxBytes)
    return inner.fail("path", `is ${info.size} bytes, over the ${rule.maxBytes} byte limit`)
  const file = await open(path, "r").catch(unreadable)

  try {
    const head = Buffer.alloc(HEAD_BYTES)
    const { bytesRead } = await file.read(head, 0, HEAD_BYTES, 0)
    const content = head.subarray(0, bytesRead)
    const mimeType = Object.keys(rule.types).find((type) => rule.types[type]!(content))

    return mimeType
      ? { ...source, mimeType }
      : inner.fail(
          "path",
          `is not a supported file: its content is none of ${Object.keys(rule.types).join(", ")}`,
        )
  } finally {
    await file.close()
  }
}
