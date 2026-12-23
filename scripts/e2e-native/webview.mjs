import { sleep } from "./harness.mjs"

const REQUEST_LIMIT_MS = 15_000

export async function webviewTargets(port) {
  try {
    const response = await fetch(`http://127.0.0.1:${port}/json/list`)
    return (await response.json()).filter((target) => target.type === "page")
  } catch {
    return []
  }
}

export async function connectWebview(port, match, timeoutMs = 20_000) {
  const deadline = performance.now() + timeoutMs
  let target

  while (!target) {
    target = (await webviewTargets(port)).find((item) => item.url.includes(match))
    if (target) break
    if (performance.now() > deadline) throw new Error(`no web view shows ${match}`)
    await sleep(100)
  }

  const socket = new WebSocket(target.webSocketDebuggerUrl)
  const pending = new Map()
  let seq = 0

  await new Promise((resolve, reject) => {
    socket.addEventListener("open", resolve, { once: true })
    socket.addEventListener("error", () => reject(new Error("web view debugger refused")), {
      once: true,
    })
  })
  socket.addEventListener("message", ({ data }) => {
    const message = JSON.parse(data)
    pending.get(message.id)?.(message)
    pending.delete(message.id)
  })

  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = ++seq
      const timer = setTimeout(() => {
        pending.delete(id)
        reject(new Error(`web view did not answer ${method}`))
      }, REQUEST_LIMIT_MS)

      pending.set(id, ({ error, result }) => {
        clearTimeout(timer)
        if (error) reject(new Error(`${method}: ${error.message}`))
        else resolve(result)
      })
      socket.send(JSON.stringify({ id, method, params }))
    })

  return {
    send,
    async eval(expression) {
      const { result, exceptionDetails } = await send("Runtime.evaluate", {
        expression,
        awaitPromise: true,
        returnByValue: true,
      })
      if (exceptionDetails)
        throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text)
      return result.value
    },
    async drag(from, to) {
      const mouse = (type, [x, y], buttons) =>
        send("Input.dispatchMouseEvent", { type, x, y, button: "left", buttons, clickCount: 1 })

      await mouse("mouseMoved", from, 0)
      await mouse("mousePressed", from, 1)
      for (let step = 1; step <= 6; step += 1)
        await mouse(
          "mouseMoved",
          from.map((value, i) => value + ((to[i] - value) * step) / 6),
          1,
        )
      await mouse("mouseReleased", to, 0)
    },
    async key(key, code, keyCode) {
      const event = { key, code, windowsVirtualKeyCode: keyCode, text: key }
      await send("Input.dispatchKeyEvent", { type: "keyDown", ...event })
      await send("Input.dispatchKeyEvent", { type: "keyUp", ...event })
    },
    close: () => socket.close(),
  }
}
