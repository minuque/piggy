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
      "packages/gateway/src/domains/session/a.ts":
        'import { b } from "./b.js"\nexport const a = b\n',
      "packages/gateway/src/domains/session/b.ts":
        'export { a } from "./a.js"\nexport const b = 1\n',
    })

    assert.deepEqual(problems, [
      "循环依赖: packages/gateway/src/domains/session/a.ts -> packages/gateway/src/domains/session/b.ts -> packages/gateway/src/domains/session/a.ts",
    ])
  })

  it("检测反向包依赖", () => {
    const problems = audit({
      "packages/protocol/src/a.ts":
        'import type { Gateway } from "@piggy/gateway"\nexport type A = Gateway\n',
      "packages/environment/src/b.ts":
        'import type { Protocol } from "@piggy/protocol"\nexport type B = Protocol\n',
      "packages/extensions/src/c.ts":
        'import type { Gateway } from "@piggy/gateway/app/service"\nexport type C = Gateway\n',
      "packages/extensions/src/d.ts":
        'import type { Protocol } from "@piggy/protocol"\nexport type D = Protocol\n',
    })

    assert.deepEqual(problems, [
      "反向包依赖: packages/protocol/src/a.ts 依赖 @piggy/gateway",
      "反向包依赖: packages/environment/src/b.ts 依赖 @piggy/protocol",
      "反向包依赖: packages/extensions/src/c.ts 依赖 @piggy/gateway",
    ])
  })

  it("检测 gateway 内部反向层依赖与领域间反向依赖", () => {
    const problems = audit({
      "packages/gateway/src/infra/a.ts":
        'import { s } from "../domains/session/index.js"\nexport const a = s\n',
      "packages/gateway/src/infra/b.ts":
        'import { store } from "../store/store.js"\nexport const b = store\n',
      "packages/gateway/src/infra/c.ts":
        'import { core } from "../core/core.js"\nexport const c = core\n',
      "packages/gateway/src/store/d.ts":
        'import { core } from "../core/core.js"\nexport const d = core\n',
      "packages/gateway/src/core/e.ts":
        'import { auth } from "../auth/auth.js"\nexport const e = auth\n',
      "packages/gateway/src/auth/f.ts":
        'import { store } from "../store/store.js"\nexport const f = store\n',
      "packages/gateway/src/domains/workspace/g.ts":
        'import { ext } from "../extensions/index.js"\nexport const g = ext\n',
      "packages/gateway/src/domains/extensions/h.ts":
        'import { session } from "../session/index.js"\nexport const h = session\n',
      "packages/gateway/src/domains/providers/i.ts":
        'import { session } from "../session/index.js"\nexport const i = session\n',
      "packages/gateway/src/domains/session/j.ts":
        'import { ext } from "../extensions/index.js"\nexport const j = ext\n',
      "packages/gateway/src/domains/session/k.ts":
        'import { workspace } from "../workspace/index.js"\nexport const k = workspace\n',
      "packages/gateway/src/app/l.ts":
        'import { server } from "../server/server.js"\nexport const l = server\n',
      "packages/gateway/src/app/m.ts":
        'import { auth } from "../auth/auth.js"\nexport const m = auth\n',
      "packages/gateway/src/domains/session/index.ts": "export const session = 1\n",
      "packages/gateway/src/domains/extensions/index.ts": "export const ext = 1\n",
      "packages/gateway/src/domains/workspace/index.ts": "export const workspace = 1\n",
      "packages/gateway/src/server/server.ts": "export const server = 1\n",
      "packages/gateway/src/auth/auth.ts": "export const auth = 1\n",
      "packages/gateway/src/store/store.ts": "export const store = 1\n",
      "packages/gateway/src/core/core.ts": "export const core = 1\n",
    })

    assert.deepEqual(problems, [
      "反向层依赖: packages/gateway/src/infra/a.ts -> packages/gateway/src/domains/session/index.ts",
      "反向层依赖: packages/gateway/src/infra/b.ts -> packages/gateway/src/store/store.ts",
      "反向层依赖: packages/gateway/src/infra/c.ts -> packages/gateway/src/core/core.ts",
      "反向层依赖: packages/gateway/src/store/d.ts -> packages/gateway/src/core/core.ts",
      "反向层依赖: packages/gateway/src/core/e.ts -> packages/gateway/src/auth/auth.ts",
      "反向层依赖: packages/gateway/src/auth/f.ts -> packages/gateway/src/store/store.ts",
      "反向层依赖: packages/gateway/src/domains/workspace/g.ts -> packages/gateway/src/domains/extensions/index.ts",
      "反向层依赖: packages/gateway/src/domains/extensions/h.ts -> packages/gateway/src/domains/session/index.ts",
      "反向层依赖: packages/gateway/src/domains/providers/i.ts -> packages/gateway/src/domains/session/index.ts",
      "反向层依赖: packages/gateway/src/domains/session/j.ts -> packages/gateway/src/domains/extensions/index.ts",
      "反向层依赖: packages/gateway/src/domains/session/k.ts -> packages/gateway/src/domains/workspace/index.ts",
      "反向层依赖: packages/gateway/src/app/l.ts -> packages/gateway/src/server/server.ts",
      "反向层依赖: packages/gateway/src/app/m.ts -> packages/gateway/src/auth/auth.ts",
    ])
  })

  it("检测跨领域穿透内部文件", () => {
    const problems = audit({
      "packages/gateway/src/app/a.ts":
        'import { store } from "../domains/session/attachments.js"\nexport const a = store\n',
      "packages/gateway/src/server/b.ts":
        'import { settings } from "../domains/extensions/pi-settings.js"\nexport const b = settings\n',
      "packages/gateway/src/domains/providers/c.ts":
        'import { settings } from "../extensions/pi-settings.js"\nexport const c = settings\n',
      "packages/gateway/src/domains/session/d.ts":
        'import { store } from "./attachments.js"\nexport const d = store\n',
      "packages/gateway/src/domains/session/e.ts":
        'import { view } from "../providers/index.js"\nexport const e = view\n',
      "packages/gateway/src/domains/session/attachments.ts": "export const store = 1\n",
      "packages/gateway/src/domains/providers/index.ts": "export const view = 1\n",
      "packages/gateway/src/domains/extensions/pi-settings.ts": "export const settings = 1\n",
    })

    assert.deepEqual(problems, [
      "穿透领域内部: packages/gateway/src/app/a.ts -> packages/gateway/src/domains/session/attachments.ts",
      "穿透领域内部: packages/gateway/src/server/b.ts -> packages/gateway/src/domains/extensions/pi-settings.ts",
      "穿透领域内部: packages/gateway/src/domains/providers/c.ts -> packages/gateway/src/domains/extensions/pi-settings.ts",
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
      "packages/gateway/src/core/core.ts":
        'import { store } from "../store/store.js"\nexport const core = store\n',
      "packages/gateway/src/auth/auth.ts":
        'import { sys } from "../infra/sys.js"\nexport const auth = sys\n',
      "packages/gateway/src/domains/workspace/git.ts":
        'import { core } from "../../core/core.js"\nexport const git = core\n',
      "packages/gateway/src/domains/workspace/index.ts": 'export { git } from "./git.js"\n',
      "packages/gateway/src/domains/extensions/settings.ts":
        'import { store } from "../../store/store.js"\nexport const settings = store\n',
      "packages/gateway/src/domains/extensions/index.ts":
        'export { settings } from "./settings.js"\n',
      "packages/gateway/src/domains/providers/service.ts":
        'import { settings } from "../extensions/index.js"\nexport const service = settings\n',
      "packages/gateway/src/domains/providers/index.ts": 'export { service } from "./service.js"\n',
      "packages/gateway/src/domains/session/runtime.ts":
        'import { service } from "../providers/index.js"\nexport const runtime = service\n',
      "packages/gateway/src/domains/session/index.ts": 'export { runtime } from "./runtime.js"\n',
      "packages/gateway/src/app/service.ts":
        'import { core } from "../core/core.js"\nimport { settings } from "../domains/extensions/index.js"\nimport { service } from "../domains/providers/index.js"\nimport { runtime } from "../domains/session/index.js"\nimport { git } from "../domains/workspace/index.js"\nimport { sys } from "../infra/sys.js"\nimport { store } from "../store/store.js"\nexport const app = [core, settings, service, runtime, git, sys, store]\n',
      "packages/gateway/src/server/server.ts":
        'import { app } from "../app/service.js"\nimport { runtime } from "../domains/session/index.js"\nexport const server = [app, runtime]\n',
    })

    assert.deepEqual(problems, [])
  })
})
