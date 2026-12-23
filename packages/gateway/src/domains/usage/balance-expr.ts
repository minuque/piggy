type Token =
  | { type: "number"; value: number }
  | { type: "path"; value: string }
  | { type: "op"; value: "+" | "-" | "*" | "/" }
  | { type: "lparen" }
  | { type: "rparen" }

function isDigit(ch: string): boolean {
  return ch >= "0" && ch <= "9"
}

function isIdentChar(ch: string): boolean {
  return (
    (ch >= "a" && ch <= "z") ||
    (ch >= "A" && ch <= "Z") ||
    isDigit(ch) ||
    ch === "_" ||
    ch === "-"
  )
}

function tokenize(expr: string): Token[] | undefined {
  const tokens: Token[] = []
  let i = 0

  while (i < expr.length) {
    const ch = expr[i] ?? ""

    if (/\s/.test(ch)) {
      i += 1
      continue
    }

    if (ch === "+" || ch === "-" || ch === "*" || ch === "/") {
      tokens.push({ type: "op", value: ch })
      i += 1
      continue
    }

    if (ch === "(") {
      tokens.push({ type: "lparen" })
      i += 1
      continue
    }

    if (ch === ")") {
      tokens.push({ type: "rparen" })
      i += 1
      continue
    }

    if (ch === "$") {
      const start = i
      i += 1

      while (i < expr.length) {
        const cur = expr[i] ?? ""
        if (cur === "[") {
          const close = expr.indexOf("]", i + 1)
          if (close < 0) return undefined
          i = close + 1
          continue
        }
        if (cur === "." || isIdentChar(cur)) {
          i += 1
          continue
        }
        break
      }

      const path = expr.slice(start, i)
      if (path.length <= 1) return undefined
      tokens.push({ type: "path", value: path })
      continue
    }

    if (isDigit(ch) || ch === ".") {
      const start = i
      let seenDot = false

      while (i < expr.length) {
        const cur = expr[i] ?? ""
        if (cur === ".") {
          if (seenDot) return undefined
          seenDot = true
          i += 1
          continue
        }
        if (isDigit(cur)) {
          i += 1
          continue
        }
        break
      }

      const raw = expr.slice(start, i)
      const num = Number(raw)
      if (!Number.isFinite(num)) return undefined
      tokens.push({ type: "number", value: num })
      continue
    }

    return undefined
  }

  return tokens
}

function resolvePath(data: unknown, rawPath: string): number | undefined {
  let body = rawPath.slice(1)
  if (body.startsWith(".")) body = body.slice(1)
  if (!body) return undefined

  let current: unknown = data
  let i = 0

  while (i < body.length) {
    if (current === null || current === undefined || typeof current !== "object") return undefined
    const ch = body[i] ?? ""

    if (ch === ".") {
      i += 1
      continue
    }

    if (ch === "[") {
      const close = body.indexOf("]", i + 1)
      if (close < 0) return undefined
      const inner = body.slice(i + 1, close).trim()
      i = close + 1

      if (/^\d+$/.test(inner)) {
        if (!Array.isArray(current)) return undefined
        current = current[Number(inner)]
        continue
      }

      if (
        (inner.startsWith("'") && inner.endsWith("'")) ||
        (inner.startsWith('"') && inner.endsWith('"'))
      ) {
        const key = inner.slice(1, -1)
        if (Array.isArray(current)) return undefined
        current = (current as Record<string, unknown>)[key]
        continue
      }

      return undefined
    }

    const start = i
    while (i < body.length && body[i] !== "." && body[i] !== "[") i += 1
    const key = body.slice(start, i)
    if (!key || Array.isArray(current)) return undefined
    current = (current as Record<string, unknown>)[key]
  }

  if (typeof current === "number") {
    return Number.isFinite(current) ? current : undefined
  }

  if (typeof current === "string") {
    const trimmed = current.trim()
    if (!trimmed) return undefined
    const num = Number(trimmed)
    return Number.isFinite(num) ? num : undefined
  }

  return undefined
}

export function evalBalanceExpr(data: unknown, expr: string): number | undefined {
  const trimmed = expr.trim()
  if (!trimmed) return undefined
  const tokens = tokenize(trimmed)
  if (!tokens || tokens.length === 0) return undefined

  let index = 0

  const peek = () => tokens[index]
  const consume = () => tokens[index++]

  const parsePrimary = (): number | undefined => {
    const token = peek()
    if (!token) return undefined

    if (token.type === "number") {
      consume()
      return token.value
    }

    if (token.type === "path") {
      consume()
      return resolvePath(data, token.value)
    }

    if (token.type === "lparen") {
      consume()
      const inner = parseAddSub()
      if (inner === undefined) return undefined
      const close = consume()
      if (!close || close.type !== "rparen") return undefined
      return inner
    }

    return undefined
  }

  const parseUnary = (): number | undefined => {
    const token = peek()
    if (token && token.type === "op" && (token.value === "+" || token.value === "-")) {
      consume()
      const value = parseUnary()
      if (value === undefined) return undefined
      return token.value === "-" ? -value : value
    }
    return parsePrimary()
  }

  const parseMulDiv = (): number | undefined => {
    let left = parseUnary()
    if (left === undefined) return undefined

    for (;;) {
      const token = peek()
      if (!token || token.type !== "op" || (token.value !== "*" && token.value !== "/")) break
      consume()
      const right = parseUnary()
      if (right === undefined) return undefined
      if (token.value === "/") {
        if (right === 0) return undefined
        left /= right
      } else {
        left *= right
      }
      if (!Number.isFinite(left)) return undefined
    }

    return left
  }

  const parseAddSub = (): number | undefined => {
    let left = parseMulDiv()
    if (left === undefined) return undefined

    for (;;) {
      const token = peek()
      if (!token || token.type !== "op" || (token.value !== "+" && token.value !== "-")) break
      consume()
      const right = parseMulDiv()
      if (right === undefined) return undefined
      left = token.value === "+" ? left + right : left - right
      if (!Number.isFinite(left)) return undefined
    }

    return left
  }

  const result = parseAddSub()
  if (result === undefined || index !== tokens.length || !Number.isFinite(result)) {
    return undefined
  }
  return result
}
