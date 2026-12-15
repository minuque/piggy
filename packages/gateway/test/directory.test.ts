import { describe, expect, it } from "vitest"

import { canonicalizePath } from "../src/system/directory.js"

describe("canonicalizePath", () => {
  it("把盘符改成小写、反斜杠改成斜杠，并去掉末尾斜杠", () => {
    if (process.platform === "win32") {
      expect(canonicalizePath("C:\\Projects\\Demo\\")).toBe("c:/projects/demo")
      return
    }

    expect(canonicalizePath("/Projects/Demo/")).toBe("/Projects/Demo")
  })

  it("根路径保留尾斜杠", () => {
    if (process.platform === "win32") {
      expect(canonicalizePath("C:\\")).toBe("c:/")
      return
    }

    expect(canonicalizePath("/")).toBe("/")
  })

  it("解析相对段后再规范化", () => {
    if (process.platform === "win32") {
      expect(canonicalizePath("C:\\Projects\\Demo\\..\\App")).toBe("c:/projects/app")
      return
    }

    expect(canonicalizePath("/Projects/Demo/../App")).toBe("/Projects/App")
  })
})
