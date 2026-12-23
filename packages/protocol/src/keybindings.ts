export const KEYBINDING_IDS = [
  "piggy.search",
  "piggy.session.new",
  "piggy.sidebar.toggle",
  "piggy.settings.toggle",
  "piggy.view.chat",
  "piggy.view.files",
  "piggy.view.git",
  "piggy.terminal.toggle",
  "piggy.browser.toggle",
  "piggy.board.toggle",
  "piggy.daily.toggle",
  "piggy.usage.toggle",
  "piggy.view.previous",
  "piggy.view.next",
  "piggy.session.previousActive",
  "piggy.session.nextActive",
  "piggy.interrupt",
  "piggy.model.next",
  "piggy.model.previous",
  "piggy.thinking.cycle",
  "piggy.composer.stash",
] as const

export type KeybindingId = (typeof KEYBINDING_IDS)[number]

export interface KeybindingView {
  id: KeybindingId
  key: string
  default: string
}

export interface KeybindingsView {
  file: string
  bindings: KeybindingView[]
}

export interface KeybindingsPatch {
  id: KeybindingId
  key: string | null
}
