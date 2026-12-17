import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { join } from "node:path"
import type {
  ProjectInstructionFile,
  ProjectInstructionId,
  ProjectInstructionsView,
} from "@piggy/protocol"

import { writeTextAtomic } from "../../infra/piggy-file.js"

const MAX_INSTRUCTION_BYTES = 256 * 1024

interface InstructionSpec {
  id: ProjectInstructionId
  name: string
  rel: readonly string[]
}

const INSTRUCTION_SPECS: readonly InstructionSpec[] = [
  { id: "agents", name: "AGENTS.md", rel: ["AGENTS.md"] },
  { id: "append-system", name: ".pi/APPEND_SYSTEM.md", rel: [".pi", "APPEND_SYSTEM.md"] },
]

export function isProjectInstructionId(value: unknown): value is ProjectInstructionId {
  return value === "agents" || value === "append-system"
}

async function readSpec(cwd: string, spec: InstructionSpec): Promise<ProjectInstructionFile> {
  const path = join(cwd, ...spec.rel)

  if (!existsSync(path)) {
    return { id: spec.id, name: spec.name, path, exists: false, content: "" }
  }

  const content = await readFile(path, "utf8")
  return { id: spec.id, name: spec.name, path, exists: true, content }
}

export async function readProjectInstructions(cwd: string): Promise<ProjectInstructionsView> {
  const files = await Promise.all(INSTRUCTION_SPECS.map((spec) => readSpec(cwd, spec)))
  return { files }
}

export async function writeProjectInstruction(
  cwd: string,
  id: ProjectInstructionId,
  content: string,
): Promise<ProjectInstructionFile> {
  const spec = INSTRUCTION_SPECS.find((entry) => entry.id === id)

  if (!spec) throw new Error("UNKNOWN_INSTRUCTION_ID")

  if (Buffer.byteLength(content, "utf8") > MAX_INSTRUCTION_BYTES)
    throw new Error("INSTRUCTION_TOO_LARGE")

  const path = join(cwd, ...spec.rel)

  await writeTextAtomic(path, content)
  return { id: spec.id, name: spec.name, path, exists: true, content }
}
