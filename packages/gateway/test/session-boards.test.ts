import { existsSync } from "node:fs"
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import {
  BOARD_READ_TOOLS,
  BOARD_TOOLS,
  type BoardElement,
  type BoardEvent,
  type BoardSkeleton,
} from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from "vitest"

import { BoardScene, slimElements } from "../src/store/board-skeleton.js"
import { SessionBoardsStore } from "../src/store/session-boards.js"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const PAIR: BoardSkeleton[] = [
  { type: "rectangle", id: "a", x: 0, y: 0, width: 200, height: 100, label: "客户端" },
  { type: "rectangle", id: "b", x: 400, y: 0, width: 200, height: 100, label: "Server" },
  { type: "arrow", id: "e", fromId: "a", toId: "b", label: "请求" },
]

const draw = (skeletons: BoardSkeleton[], from: BoardElement[] = []) => {
  const scene = new BoardScene(from)
  const { ids, idMap } = scene.add(skeletons)
  return { ids, idMap, elements: scene.finish() }
}

const get = (elements: BoardElement[], id: string) => elements.find((item) => item.id === id)!

const labelOf = (elements: BoardElement[], id: string) =>
  elements.find((item) => item.containerId === id)!

const center = ({ x, y, width, height }: BoardElement) => [x + width / 2, y + height / 2]

function endOf(element: BoardElement) {
  const [x, y] = (element.points as [number, number][]).at(-1)!
  return [element.x + x, element.y + y]
}

describe("画板骨架展开", () => {
  it("补齐 Excalidraw 字段，index 严格递增，id 保留且不重复", () => {
    const { elements, ids, idMap } = draw(PAIR)
    const keys = elements.map((item) => item.index as string)

    expect(ids).toEqual(["a", "b", "e"])
    expect(idMap).toEqual({ a: "a", b: "b", e: "e" })
    expect(new Set(elements.map((item) => item.id)).size).toBe(elements.length)
    expect([...keys].sort()).toEqual(keys)
    for (const item of elements)
      expect(item).toMatchObject({
        seed: expect.any(Number),
        version: expect.any(Number),
        versionNonce: expect.any(Number),
        isDeleted: false,
        opacity: 100,
      })
    expect(get(elements, "a").roundness).toEqual({ type: 3 })
    const many = draw(
      Array.from({ length: 200 }, (_, i) => ({ type: "text", text: `${i}`, x: i, y: 0 })),
    ).elements.map((item) => item.index as string)

    expect(new Set(many).size).toBe(200)
    expect([...many].sort()).toEqual(many)
    expect(many.slice(61, 64)).toEqual(["az", "b00", "b01"])
  })

  it("容器 label 展开成居中的绑定文字，双向引用；放不下时撑高容器", () => {
    const { elements } = draw(PAIR)
    const box = get(elements, "a")
    const label = labelOf(elements, "a")

    expect(label).toMatchObject({ type: "text", text: "客户端", textAlign: "center" })
    expect(box.boundElements).toContainEqual({ type: "text", id: label.id })
    expect(center(label)).toEqual([100, 50])
    const tall = draw([
      { type: "rectangle", id: "t", width: 120, height: 40, label: "长".repeat(40) },
    ])
    const grown = get(tall.elements, "t")
    const inner = labelOf(tall.elements, "t")

    expect(grown.height).toBeGreaterThan(40)
    expect(inner.height).toBeLessThanOrEqual(grown.height)
    expect(inner.width).toBeLessThanOrEqual(grown.width)
    expect(inner.originalText).toBe("长".repeat(40))
  })

  it.each([
    ["rectangle", 204, 396],
    ["ellipse", 204, 396],
    ["diamond", 204, 396],
  ] as const)("连线贴着 %s 的边，两端都绑定", (type, start, end) => {
    const { elements } = draw(
      PAIR.map((item) => (item.type === "arrow" ? item : { ...item, type })),
    )
    const arrow = get(elements, "e")

    expect([arrow.x, arrow.y]).toEqual([start, 50])
    expect(endOf(arrow)).toEqual([end, 50])
    expect((arrow.points as number[][])[0]).toEqual([0, 0])
    expect(arrow).toMatchObject({
      startBinding: { elementId: "a" },
      endBinding: { elementId: "b" },
      endArrowhead: "arrow",
    })
    for (const id of ["a", "b"])
      expect(get(elements, id).boundElements).toContainEqual({ type: "arrow", id: "e" })
    expect(center(labelOf(elements, "e"))[0]).toBeCloseTo(300)
  })

  it("连线能指向已有元素和后面才出现的元素；自环不塌成一点", () => {
    const first = draw([PAIR[0]!]).elements
    const { elements } = draw(
      [
        { type: "arrow", id: "x", fromId: "a", toId: "late" },
        { type: "ellipse", id: "late", x: 0, y: 300 },
        { type: "arrow", id: "loop", fromId: "a", toId: "a" },
      ],
      first,
    )

    expect(get(elements, "x").endBinding).toMatchObject({ elementId: "late" })
    expect(get(elements, "a").version).toBeGreaterThan(get(first, "a").version)
    expect((get(elements, "loop").points as unknown[]).length).toBeGreaterThan(2)
    expect(get(elements, "loop").width).toBeGreaterThan(0)
  })

  it("撞名换新 id，同批引用跟着换；没给坐标就放到已有内容旁边", () => {
    const first = draw([PAIR[0]!]).elements
    const { elements, idMap } = draw(
      [
        { type: "rectangle", id: "a" },
        { type: "rectangle", id: "c", x: 900, y: 0 },
        { type: "arrow", id: "f", fromId: "a", toId: "c" },
      ],
      first,
    )

    expect(idMap.a).not.toBe("a")
    expect(get(elements, "f").startBinding).toMatchObject({ elementId: idMap.a })
    expect(get(elements, idMap.a!).x).toBeGreaterThan(200)
  })

  it("frame 框住 children，连同它们的文字", () => {
    const { elements } = draw([
      ...PAIR,
      { type: "frame", id: "f", label: "架构", children: ["a", "b"] },
    ])
    const frame = get(elements, "f")

    expect(frame.name).toBe("架构")
    expect(frame.x).toBeLessThan(0)
    expect(frame.x + frame.width).toBeGreaterThan(600)
    for (const id of ["a", "b"]) {
      expect(get(elements, id).frameId).toBe("f")
      expect(labelOf(elements, id).frameId).toBe("f")
    }
  })

  it.each([
    ["空批次", []],
    ["未知类型", [{ type: "star" }]],
    ["坐标不是数", [{ type: "rectangle", x: Number.NaN }]],
    ["负尺寸", [{ type: "rectangle", width: -1 }]],
    ["颜色里夹带样式", [{ type: "rectangle", strokeColor: "url(http://x)" }]],
    ["文字为空", [{ type: "text", text: " " }]],
    [
      "重复 id",
      [
        { type: "ellipse", id: "a" },
        { type: "ellipse", id: "a" },
      ],
    ],
    [
      "直线不能绑定",
      [
        { type: "ellipse", id: "a" },
        { type: "line", fromId: "a" },
      ],
    ],
  ])("拒绝%s", (_name, skeletons) => {
    expect(() => draw(skeletons as BoardSkeleton[])).toThrow(
      expect.objectContaining({ code: "INVALID_REQUEST" }),
    )
  })

  it("连线指向不存在的元素时说明是哪个", () => {
    expect(() => draw([{ type: "arrow", fromId: "没有" }])).toThrow(/fromId/)
    expect(() => draw([{ type: "arrow", fromId: "nope" }])).toThrow(/no element "nope"/)
  })
})

describe("slimElements", () => {
  it("文字折进容器，绑定折成 fromId / toId，噪音字段不出现", () => {
    const { elements } = draw(PAIR)
    const slim = slimElements(elements)

    expect(slim).toEqual([
      { id: "a", type: "rectangle", x: 0, y: 0, width: 200, height: 100, text: "客户端" },
      { id: "b", type: "rectangle", x: 400, y: 0, width: 200, height: 100, text: "Server" },
      {
        id: "e",
        type: "arrow",
        x: 204,
        y: 50,
        width: 192,
        height: 0,
        text: "请求",
        fromId: "a",
        toId: "b",
      },
    ])
    expect(slimElements(elements, [labelOf(elements, "b").id]).map((item) => item.id)).toEqual([
      "b",
    ])
    expect(slimElements(elements, [])).toEqual([])
  })
})

describe("增量修改与删除", () => {
  const edit = (change: (scene: BoardScene) => void, from = draw(PAIR).elements) => {
    const scene = new BoardScene(from)

    change(scene)
    return scene.finish()
  }

  it("移动容器，文字与连线跟着走，没动的元素版本不变", () => {
    const before = draw(PAIR).elements
    const after = edit((scene) => scene.update([{ id: "b", x: 400, y: 400 }]), before)
    const arrow = get(after, "e")
    const [x, y] = endOf(arrow)

    expect(center(labelOf(after, "b"))).toEqual([500, 450])
    expect(y).toBeCloseTo(396)
    expect(x).toBeGreaterThan(400)
    expect(center(labelOf(after, "e"))[1]).toBeGreaterThan(100)
    expect(get(after, "a")).toEqual(get(before, "a"))
    expect(arrow.version).toBeGreaterThan(get(before, "e").version)
  })

  it("改文字、样式、尺寸；空串删掉标签；拿文字 id 改也落到容器", () => {
    const before = draw(PAIR).elements
    const after = edit(
      (scene) =>
        scene.update([
          { id: labelOf(before, "a").id, text: "浏览器", backgroundColor: "#a5d8ff" },
          { id: "b", text: "", width: 300 },
        ]),
      before,
    )

    expect(slimElements(after)).toMatchObject([
      { id: "a", text: "浏览器", backgroundColor: "#a5d8ff" },
      { id: "b", width: 300 },
      { id: "e" },
    ])
    expect(labelOf(after, "b")).toBeUndefined()
    expect(get(after, "b").boundElements).toEqual([{ type: "arrow", id: "e" }])
  })

  it("绑定的连线不能单独挪，自由连线可以", () => {
    expect(() => edit((scene) => scene.update([{ id: "e", x: 1 }]))).toThrow(/move those instead/)
    const line = draw([
      {
        type: "line",
        id: "l",
        x: 0,
        y: 0,
        points: [
          [0, 0],
          [-50, 20],
        ],
      },
    ]).elements
    const moved = slimElements(edit((scene) => scene.update([{ id: "l", x: 100, y: 100 }]), line))

    expect(moved[0]).toMatchObject({ x: 100, y: 100, width: 50, height: 20 })
  })

  it("移动 frame 带着里面的东西一起走", () => {
    const framed = draw([...PAIR, { type: "frame", id: "f", children: ["a", "b"] }]).elements
    const x = get(framed, "f").x
    const after = edit((scene) => scene.update([{ id: "f", x: x + 1000 }]), framed)

    expect(get(after, "a").x).toBe(1000)
    expect(center(labelOf(after, "a"))).toEqual([1100, 50])
    expect(endOf(get(after, "e"))[0]).toBe(1396)
  })

  it("删容器连带绑定文字，连线留下但松开引用", () => {
    const before = draw(PAIR).elements
    const label = labelOf(before, "a").id
    const after = edit((scene) => expect(scene.remove(["a"])).toEqual(["a"]), before)

    expect(after.map((item) => item.id)).not.toContain(label)
    expect(get(after, "e")).toMatchObject({ startBinding: null, endBinding: { elementId: "b" } })
    const loose = edit((scene) => scene.remove(["e"]), before)

    expect(get(loose, "a").boundElements).toEqual([{ type: "text", id: label }])
    expect(edit((scene) => scene.remove(undefined, true))).toEqual([])
    expect(() => edit((scene) => scene.remove([]))).toThrow(/clear: true/)
    expect(() => edit((scene) => scene.remove(["zz"]))).toThrow(/no element "zz"/)
  })

  it("并入外来元素时避开已有内容，撞上的 id 连引用一起换", () => {
    const before = draw(PAIR).elements
    const scene = new BoardScene(before)
    const ids = scene.apply(before)
    const after = scene.finish()
    const copies = after.filter((item) => ids.includes(item.id))
    const arrow = copies.find((item) => item.type === "arrow")!

    expect(after).toHaveLength(before.length * 2)
    expect(new Set(after.map((item) => item.id)).size).toBe(after.length)
    expect(Math.min(...copies.map((item) => item.x))).toBeGreaterThan(600)
    expect(ids).toContain((arrow.startBinding as { elementId: string }).elementId)
    for (const item of copies)
      if (typeof item.containerId === "string") expect(ids).toContain(item.containerId)
    const replaced = new BoardScene(before)

    expect(replaced.apply(before, true)).toEqual(before.map((item) => item.id))
    expect(replaced.finish()).toHaveLength(before.length)
  })
})

describe("SessionBoardsStore", () => {
  let home: string
  let store: SessionBoardsStore
  let events: BoardEvent[]
  const file = (id = "s-1") => join(home, "boards", `${id}.excalidraw`)

  beforeEach(async () => {
    home = await mkdtemp(join(tmpdir(), "piggy-boards-"))
    store = new SessionBoardsStore(join(home, "boards"))
    events = []
    store.watch((event) => events.push(event))
  })
  afterEach(async () => {
    await store.close()
    await rm(home, { recursive: true, force: true, maxRetries: 5 })
  })

  it("读不建文件，存空画板也不建；第一次画才落盘并广播", async () => {
    expect(await store.read("s-1")).toEqual({
      sessionId: "s-1",
      exists: false,
      rev: "",
      elements: [],
    })
    expect(await store.save("s-1", { elements: [], expectedRev: "" })).toMatchObject({
      status: "saved",
      board: { exists: false },
    })
    await store.remove("s-1", undefined, true)
    expect(await readdir(home)).toEqual([])
    const { rev, elementCount } = await store.add("s-1", PAIR)
    const saved = JSON.parse(await readFile(file(), "utf8")) as Record<string, unknown>

    expect(Object.keys(saved)).toEqual([
      "type",
      "version",
      "source",
      "elements",
      "appState",
      "files",
    ])
    expect(saved).toMatchObject({ type: "excalidraw", version: 2, source: "piggy" })
    expect(rev).toMatch(/^[0-9a-f]{16}$/)
    expect(elementCount).toBe(3)
    expect(events).toEqual([
      {
        type: "session_board_updated",
        source: "agent",
        sessionId: "s-1",
        exists: true,
        rev,
        elementCount: 3,
        updatedAt: expect.any(Number),
      },
    ])
  })

  it("版本对不上：页面保存拿回最新内容，工具修改直接报错，文件都不动", async () => {
    const { rev } = await store.add("s-1", PAIR)
    const { elements } = await store.read("s-1")

    expect(await store.save("s-1", { elements: [], expectedRev: "旧" })).toMatchObject({
      status: "conflict",
      board: { rev, elements },
    })
    await expect(store.update("s-1", [{ id: "a", x: 1 }], "旧")).rejects.toThrow(/Read it again/)
    expect((await store.read("s-1")).rev).toBe(rev)
    expect(events).toHaveLength(1)
    const saved = await store.save("s-1", {
      elements,
      appState: { viewBackgroundColor: "#fff", scrollX: 9 },
      files: { unused: {} },
      expectedRev: rev,
    })

    expect(saved.status).toBe("saved")
    expect(events.at(-1)).toMatchObject({ source: "user" })
    expect(await store.read("s-1")).toMatchObject({
      appState: { viewBackgroundColor: "#fff" },
      files: {},
    })
  })

  it("并发修改排队执行，谁也不丢", async () => {
    await Promise.all(
      Array.from({ length: 10 }, (_, i) =>
        store.add("s-1", [{ type: "ellipse", id: `n${i}`, x: i * 200, y: 0 }]),
      ),
    )
    expect((await store.slim("s-1")).elements).toHaveLength(10)
  })

  it("路径穿越被拒；文件坏了报错且不覆盖", async () => {
    for (const id of ["../x", "a/b", "", ".", "a.b", null])
      await expect(store.read(id)).rejects.toMatchObject({ code: "INVALID_REQUEST" })
    await mkdir(join(home, "boards"))
    await writeFile(file(), "{坏")
    await expect(store.add("s-1", PAIR)).rejects.toMatchObject({ code: "BOARD_CORRUPTED" })
    expect(await readFile(file(), "utf8")).toBe("{坏")
  })

  it("删会话清掉文件，迟到的保存不会让它复活", async () => {
    await store.add("s-1", PAIR)
    await store.add("s-2", PAIR)
    await store.forget("s-1")
    await expect(
      store.save("s-1", { elements: draw(PAIR).elements, expectedRev: "" }),
    ).rejects.toMatchObject({ code: "NOT_FOUND" })
    expect(existsSync(file())).toBe(false)
    expect(existsSync(file("s-2"))).toBe(true)
  })
})

describe("画板接入网关", () => {
  let gw: FauxGateway
  let origin: string

  const http = async (method: string, path: string, body?: unknown) => {
    const response = await fetch(`${origin}/api/v1/platform/${path}`, {
      method,
      headers: { authorization: gw.gateway.authorizationHeader() },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    })
    return { status: response.status, body: await response.json() }
  }

  beforeAll(async () => {
    gw = await startFauxGateway("boards")
    const { server } = gw.gateway as unknown as { server: { address(): { port: number } } }

    origin = `http://127.0.0.1:${server.address().port}`
  })
  afterAll(() => gw.stop())

  it("只读会话只有读与看，可写会话拿到全部", async () => {
    const names = (id: string) =>
      gw.service
        .liveSession(id)!
        .toolNames("active")
        .filter((name) => name.startsWith("board_"))
        .sort()
    const writable = await gw.session({ name: "可写" })
    const readonly = await gw.session({ name: "只读", workspace: { access: "readonly" } })

    expect(names(writable.id)).toEqual([...BOARD_TOOLS].sort())
    expect(names(readonly.id)).toEqual([...BOARD_READ_TOOLS].sort())
  })

  it("扩展与 HTTP 看到同一块画板；大场景能存；删会话后画板消失，生成的图留给分叉会话", async () => {
    const { id } = await gw.session({ name: "画图" })
    const added = await gw.call<"board.add">({ op: "board.add", sessionId: id, elements: PAIR })

    expect((await http("GET", `boards/${id}/summary`)).body.summary).toMatchObject({
      rev: added.rev,
      elementCount: 3,
    })
    expect((await http("GET", `boards/${id}/elements?ids=a,zz`)).body.elements).toMatchObject([
      { id: "a", text: "客户端" },
    ])
    const { board } = (await http("GET", `boards/${id}`)).body
    const files = { pic: { id: "pic", dataURL: "x".repeat(3_000_000) } }
    const elements = [
      ...board.elements,
      { ...board.elements[0], id: "img", type: "image", fileId: "pic" },
    ]
    const saved = await http("PUT", `boards/${id}`, { elements, files, expectedRev: board.rev })

    expect(saved).toMatchObject({ status: 200, body: { status: "saved" } })
    expect((await http("PUT", `boards/${id}`, { elements, expectedRev: "旧" })).body.status).toBe(
      "conflict",
    )
    expect((await http("PUT", `boards/${id}`, { elements })).status).toBe(400)
    expect(
      (await http("POST", `boards/${id}/elements`, { elements: board.elements })).body.ids,
    ).toHaveLength(board.elements.length)
    await expect(
      gw.call<"board.update">({ op: "board.update", sessionId: id, patches: [{ id: "zz" }] }),
    ).rejects.toThrow(/no element "zz"/)
    expect((await http("GET", "boards/a.b")).status).toBe(400)

    const path = join(gw.root, "home", "boards", `${id}.excalidraw`)

    const image = join(gw.root, "home", "generated-images", id, "a.png")

    await mkdir(dirname(image), { recursive: true })
    await writeFile(image, "x")
    expect(existsSync(path)).toBe(true)
    gw.on("留个底", "好")
    await gw.request({ command: "prompt", sessionId: id, message: "留个底" })
    await gw.request({ command: "detach_session", sessionId: id })
    await expect
      .poll(
        async () =>
          ((await http("POST", "delete-sessions", { ids: [id] })).body as { deleted: string[] })
            .deleted,
        { timeout: 10_000 },
      )
      .toEqual([id])
    expect(existsSync(path)).toBe(false)
    expect(existsSync(image)).toBe(true)
  })
})
