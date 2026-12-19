import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { KeybindingsView } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"

import { KeybindingsError, KeybindingsStore, keybindingDefaults } from "../src/store/keybindings.js"

const dirs: string[] = []
const stores: KeybindingsStore[] = []

async function store() {
  const dir = await mkdtemp(join(tmpdir(), "piggy-keybindings-"))
  const file = join(dir, "keybindings.json")
  const kb = new KeybindingsStore(file)

  dirs.push(dir)
  stores.push(kb)
  return { dir, kb, file }
}

function keyOf(view: KeybindingsView, id: string) {
  return view.bindings.find((binding) => binding.id === id)?.key
}

afterEach(async () => {
  for (const kb of stores.splice(0)) kb.close()
  await Promise.all(dirs.splice(0).map((dir) => rm(dir, { recursive: true, force: true })))
})

describe("KeybindingsStore", () => {
  it("没有文件时按平台返回单个默认键", async () => {
    const { kb } = await store()
    const view = await kb.read()

    expect(keyOf(view, "piggy.view.next")).toBe("ctrl+right")
    expect(keyOf(view, "piggy.thinking.cycle")).toBe("shift+tab")
    expect(keybindingDefaults("win32")["piggy.search"]).toBe("ctrl+k")
    expect(keybindingDefaults("linux")["piggy.search"]).toBe("ctrl+k")
    expect(keybindingDefaults("darwin")["piggy.search"]).toBe("super+k")
    expect(keybindingDefaults("darwin")["piggy.browser.toggle"]).toBe("shift+super+b")
    expect(keybindingDefaults("win32")["piggy.composer.stash"]).toBe("ctrl+s")
    expect(keybindingDefaults("darwin")["piggy.composer.stash"]).toBe("super+s")
  })

  it("Windows 与 WSL 的上一个模型默认 alt+p，其他平台用平台修饰键", () => {
    expect(keybindingDefaults("win32")["piggy.model.previous"]).toBe("alt+p")
    expect(keybindingDefaults("linux", { WSL_DISTRO_NAME: "Ubuntu" })["piggy.model.previous"]).toBe(
      "alt+p",
    )
    expect(keybindingDefaults("linux")["piggy.model.previous"]).toBe("shift+ctrl+p")
    expect(keybindingDefaults("darwin")["piggy.model.previous"]).toBe("shift+super+p")
  })

  it("只写与默认不同的键，并保留文件里的其他条目", async () => {
    const { kb, file } = await store()

    await writeFile(file, JSON.stringify({ "piggy.unknown": "alt+left" }))

    const view = await kb.patch({ id: "piggy.view.next", key: "ctrl+alt+right" })

    expect(keyOf(view, "piggy.view.next")).toBe("ctrl+alt+right")
    expect(JSON.parse(await readFile(file, "utf-8"))).toEqual({
      "piggy.unknown": "alt+left",
      "piggy.view.next": "ctrl+alt+right",
    })

    await kb.patch({ id: "piggy.view.next", key: null })
    expect(JSON.parse(await readFile(file, "utf-8"))).not.toHaveProperty("piggy.view.next")

    await kb.patch({ id: "piggy.search", key: "ctrl+j" })
    expect(JSON.parse(await readFile(file, "utf-8"))["piggy.search"]).toBe("ctrl+j")

    await kb.patch({ id: "piggy.interrupt", key: "" })
    expect(JSON.parse(await readFile(file, "utf-8"))["piggy.interrupt"]).toBe("")
  })

  it("重置后所有键回到默认，文件里的其他条目保留", async () => {
    const { kb, file } = await store()

    await writeFile(
      file,
      JSON.stringify({
        "piggy.unknown": "alt+left",
        "piggy.search": "ctrl+j",
        "piggy.interrupt": "",
      }),
    )

    const view = await kb.reset()

    expect(keyOf(view, "piggy.search")).toBe(keybindingDefaults()["piggy.search"])
    expect(keyOf(view, "piggy.interrupt")).toBe(keybindingDefaults()["piggy.interrupt"])
    expect(JSON.parse(await readFile(file, "utf-8"))).toEqual({ "piggy.unknown": "alt+left" })
  })

  it("忽略旧的多键位数组，回退到默认", async () => {
    const { kb, file } = await store()

    await writeFile(file, JSON.stringify({ "piggy.search": ["ctrl+k", "super+k"] }))

    expect(keyOf(await kb.read(), "piggy.search")).toBe(keybindingDefaults()["piggy.search"])
  })

  it("拒绝未知动作和非法键", async () => {
    const { kb } = await store()

    await expect(kb.patch({ id: "app.exit", key: "ctrl+d" })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
    await expect(kb.patch({ id: "piggy.search", key: "cmd+k" })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
    await expect(kb.patch({ id: "piggy.search", keys: ["ctrl+k"] })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
  })

  it("文件损坏时拒绝覆写", async () => {
    const { kb, file } = await store()

    await writeFile(file, "{")
    await expect(kb.patch({ id: "piggy.search", key: "ctrl+j" })).rejects.toBeInstanceOf(
      KeybindingsError,
    )
    expect(await readFile(file, "utf-8")).toBe("{")
  })

  it("外部改文件后推送新的键位", async () => {
    const { kb, file } = await store()
    const changed = new Promise<KeybindingsView>((resolve) => kb.watch(resolve))

    await new Promise((resolve) => setTimeout(resolve, 50))
    await writeFile(file, JSON.stringify({ "piggy.model.next": "alt+m" }))

    expect(keyOf(await changed, "piggy.model.next")).toBe("alt+m")
  })
})
