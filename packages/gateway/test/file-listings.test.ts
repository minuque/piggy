import type { SearchEntry } from "@piggy/environment"
import { afterEach, expect, test, vi } from "vitest"

import { FileListings } from "../src/server/file-listings.js"

afterEach(() => vi.useRealTimers())

test("连续输入只扫一次目录，过期后重扫，失败不留缓存", async () => {
  vi.useFakeTimers()
  let entries: SearchEntry[] = [{ path: "main.ts", kind: "file" }]
  const search = vi.fn(async () => entries)
  const listings = new FileListings({ search })
  const paths = async (query: string) =>
    (await listings.search("/w", query)).map((entry) => entry.path)

  expect(await Promise.all(["m", "ma", "x"].map(paths))).toEqual([["main.ts"], ["main.ts"], []])
  expect(await paths("mai")).toEqual(["main.ts"])
  expect(search).toHaveBeenCalledTimes(1)

  entries = [...entries, { path: "maid.ts", kind: "file" }]
  await vi.advanceTimersByTimeAsync(5_000)
  expect(await paths("maid")).toEqual(["maid.ts"])
  expect(search).toHaveBeenCalledTimes(2)

  await vi.advanceTimersByTimeAsync(5_000)
  search.mockRejectedValueOnce(new Error("gone"))
  await expect(paths("m")).rejects.toThrow("gone")
  expect(await paths("maid")).toEqual(["maid.ts"])
})
