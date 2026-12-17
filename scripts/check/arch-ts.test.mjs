import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { auditTsArch } from "./arch-ts.mjs"

function audit(contents) {
  return auditTsArch({
    files: Object.keys(contents),
    read: (file) => contents[file],
  })
}

describe("arch-ts", () => {
  it("检测包内循环依赖并列出循环路径", () => {
    const problems = audit({
      "packages/gateway/src/pi/a.ts": 'import { b } from "./b.js"\nexport const a = b\n',
      "packages/gateway/src/pi/b.ts": 'export { a } from "./a.js"\nexport const b = 1\n',
    })

    assert.deepEqual(problems, [
      "循环依赖: packages/gateway/src/pi/a.ts -> packages/gateway/src/pi/b.ts -> packages/gateway/src/pi/a.ts",
    ])
  })

  it("检测反向包依赖", () => {
    const problems = audit({
      "packages/protocol/src/a.ts":
        'import type { Gateway } from "@piggy/gateway"\nexport type A = Gateway\n',
      "packages/environment/src/b.ts":
        'import type { Protocol } from "@piggy/protocol"\nexport type B = Protocol\n',
      "packages/extensions/src/c.ts":
        'import type { Gateway } from "@piggy/gateway/pi/service"\nexport type C = Gateway\n',
      "packages/extensions/src/d.ts":
        'import type { Protocol } from "@piggy/protocol"\nexport type D = Protocol\n',
    })

    assert.deepEqual(problems, [
      "反向包依赖: packages/protocol/src/a.ts 依赖 @piggy/gateway",
      "反向包依赖: packages/environment/src/b.ts 依赖 @piggy/protocol",
      "反向包依赖: packages/extensions/src/c.ts 依赖 @piggy/gateway",
    ])
  })

  it("检测 gateway 内部反向层依赖", () => {
    const problems = audit({
      "packages/gateway/src/infra/a.ts": 'import { pi } from "../pi/pi.js"\nexport const a = pi\n',
      "packages/gateway/src/infra/b.ts":
        'import { store } from "../store/store.js"\nexport const b = store\n',
      "packages/gateway/src/store/c.ts":
        'import { auth } from "../auth/auth.js"\nexport const c = auth\n',
      "packages/gateway/src/auth/d.ts":
        'import { server } from "../server/server.js"\nexport const d = server\n',
      "packages/gateway/src/pi/e.ts":
        'import { auth } from "../auth/auth.js"\nexport const e = auth\n',
      "packages/gateway/src/pi/f.ts":
        'import { server } from "../server/server.js"\nexport const f = server\n',
      "packages/gateway/src/pi/pi.ts": "export const pi = 1\n",
      "packages/gateway/src/server/server.ts": "export const server = 1\n",
      "packages/gateway/src/auth/auth.ts": "export const auth = 1\n",
      "packages/gateway/src/store/store.ts": "export const store = 1\n",
    })

    assert.deepEqual(problems, [
      "反向层依赖: packages/gateway/src/infra/a.ts -> packages/gateway/src/pi/pi.ts",
      "反向层依赖: packages/gateway/src/infra/b.ts -> packages/gateway/src/store/store.ts",
      "反向层依赖: packages/gateway/src/store/c.ts -> packages/gateway/src/auth/auth.ts",
      "反向层依赖: packages/gateway/src/auth/d.ts -> packages/gateway/src/server/server.ts",
      "反向层依赖: packages/gateway/src/pi/e.ts -> packages/gateway/src/auth/auth.ts",
      "反向层依赖: packages/gateway/src/pi/f.ts -> packages/gateway/src/server/server.ts",
    ])
  })

  it("合法分层 DAG 通过", () => {
    const problems = audit({
      "packages/protocol/src/types.ts": "export type Protocol = string\n",
      "packages/environment/src/env.ts": 'export const env = "x"\n',
      "packages/extensions/src/tasks/index.ts":
        'import type { Protocol } from "@piggy/protocol"\nimport { env } from "@piggy/environment"\nexport type T = [Protocol, typeof env]\n',
      "packages/gateway/src/infra/sys.ts":
        'import type { Protocol } from "@piggy/protocol"\nexport const sys: Protocol = "x"\n',
      "packages/gateway/src/store/store.ts":
        'import { sys } from "../infra/sys.js"\nexport const store = sys\n',
      "packages/gateway/src/auth/auth.ts":
        'import { sys } from "../infra/sys.js"\nimport type { Protocol } from "@piggy/protocol"\nexport type A = [Protocol, typeof sys]\n',
      "packages/gateway/src/pi/pi.ts":
        'import { store } from "../store/store.js"\nimport type { ExtensionDirs } from "./extension-types.js"\nexport type P = [typeof store, ExtensionDirs]\n',
      "packages/gateway/src/pi/extension-types.ts":
        "export interface ExtensionDirs { agentDir: string }\n",
      "packages/gateway/src/server/server.ts":
        'import { pi } from "../pi/pi.js"\nexport const server = pi\n',
    })

    assert.deepEqual(problems, [])
  })
})
