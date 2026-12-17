import type { ComposerCommand } from "@piggy/protocol"

const INVOKABLE_TEMPLATE_NAME = /^\S+$/

export function selectComposerPrompts(
  prompts: readonly ComposerCommand[],
  reservedNames: ReadonlySet<string>,
): ComposerCommand[] {
  return prompts.filter(
    (prompt) => !reservedNames.has(prompt.name) && INVOKABLE_TEMPLATE_NAME.test(prompt.name),
  )
}
