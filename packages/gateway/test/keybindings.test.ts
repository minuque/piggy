import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { KeybindingsView } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"

import {
  KeybindingsError,
  KeybindingsStore,
  keybindingDefaults,
} from "../src/system/keybindings.js"

const dirs: string[] = []
const stores: KeybindingsStore[] = []

async function store() {
  const dir = await mkdtemp(join(tmpdir(), "piggy-keybindings-"))
  const kb = new KeybindingsStore(dir)

  dirs.push(dir)
  stores.push(kb)
  return { dir, kb, file: join(dir, "keybindings.json") }
}

function keysOf(view: KeybindingsView, id: string) {
  return view.bindings.find((binding) => binding.id === id)?.keys
}

afterEach(async () => {
  for (const kb of stores.splice(0)) kb.close()
  await Promise.all(dirs.splice(0).map((dir) => rm(dir, { recursive: true, force: true })))
})

describe("KeybindingsStore", () => {
  it("没有文件时返回默认键", async () => {
    const { kb } = await store()
    const view = await kb.read()

    expect(keysOf(view, "piggy.view.next")).toEqual(["ctrl+right"])
    expect(keysOf(view, "app.thinking.cycle")).toEqual(["shift+tab"])
  })

  it("Windows 与 WSL 的上一个模型默认 alt+p，其他平台 shift+ctrl+p", () => {
    expect(keybindingDefaults(true)["app.model.cycleBackward"]).toEqual(["alt+p"])
    expect(keybindingDefaults(false)["app.model.cycleBackward"]).toEqual(["shift+ctrl+p"])
  })

  it("只写与默认不同的键，并保留 pi 自己的键和 $schema", async () => {
    const { kb, file } = await store()

    await writeFile(
      file,
      JSON.stringify({
        $schema: "https://pi.dev/schemas/keybindings.schema.json",
        "tui.editor.cursorWordLeft": ["alt+left"],
      }),
    )

    const view = await kb.patch({ id: "piggy.view.next", keys: ["ctrl+alt+right"] })

    expect(keysOf(view, "piggy.view.next")).toEqual(["ctrl+alt+right"])
    expect(JSON.parse(await readFile(file, "utf-8"))).toEqual({
      $schema: "https://pi.dev/schemas/keybindings.schema.json",
      "tui.editor.cursorWordLeft": ["alt+left"],
      "piggy.view.next": "ctrl+alt+right",
    })

    await kb.patch({ id: "piggy.view.next", keys: null })
    expect(JSON.parse(await readFile(file, "utf-8"))).not.toHaveProperty("piggy.view.next")

    await kb.patch({ id: "piggy.search", keys: ["ctrl+k", "super+k"] })
    expect(JSON.parse(await readFile(file, "utf-8"))).not.toHaveProperty("piggy.search")

    await kb.patch({ id: "app.interrupt", keys: [] })
    expect(JSON.parse(await readFile(file, "utf-8"))["app.interrupt"]).toEqual([])
  })

  it("拒绝未知动作和非法键", async () => {
    const { kb } = await store()

    await expect(kb.patch({ id: "app.exit", keys: ["ctrl+d"] })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
    await expect(kb.patch({ id: "piggy.search", keys: ["cmd+k"] })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
  })

  it("文件损坏时拒绝覆写", async () => {
    const { kb, file } = await store()

    await writeFile(file, "{")
    await expect(kb.patch({ id: "piggy.search", keys: ["ctrl+j"] })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
    expect(await readFile(file, "utf-8")).toBe("{")
  })

  it("外部改文件后推送新的键位", async () => {
    const { kb, file } = await store()
    const changed = new Promise<KeybindingsView>((resolve) => kb.watch(resolve))

    await new Promise((resolve) => setTimeout(resolve, 50))
    await writeFile(file, JSON.stringify({ "app.model.cycleForward": "alt+m" }))

    expect(keysOf(await changed, "app.model.cycleForward")).toEqual(["alt+m"])
  })
})
