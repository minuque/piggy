import { GENUI_LIMITS, type GenuiImage } from "@piggy/protocol/source"

import { named, type MediaComponent } from "../component.ts"

const startsWith =
  (...bytes: number[]) =>
  (head: Buffer) =>
    head.subarray(0, bytes.length).equals(Buffer.from(bytes))

const startsWithText = (head: Buffer, text: string, at = 0) =>
  head.toString("latin1", at, at + text.length) === text

export const image: MediaComponent<GenuiImage> = {
  type: "image",
  category: "media",
  description: "Local PNG, JPEG, GIF or WebP image",
  media: {
    types: {
      "image/png": startsWith(0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a),
      "image/jpeg": startsWith(0xff, 0xd8, 0xff),
      "image/gif": (head) => startsWithText(head, "GIF87a") || startsWithText(head, "GIF89a"),
      "image/webp": (head) => startsWithText(head, "RIFF") && startsWithText(head, "WEBP", 8),
    },
    maxBytes: GENUI_LIMITS.imageBytes,
  },
  properties: {},
  required: [],
  normalize: () => ({}),
  summary: ({ alt }) => named("image", alt),
}
