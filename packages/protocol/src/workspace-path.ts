export function canonicalizeWorkspacePath(
  path: string,
  options?: { caseInsensitive?: boolean },
): string {
  const trimmed = path.replaceAll("\\", "/").replace(/\/+$/, "")
  const normalized =
    (trimmed === "" && path !== "") || /^[a-zA-Z]:$/.test(trimmed) ? `${trimmed}/` : trimmed

  if (options?.caseInsensitive || /^[a-zA-Z]:/.test(normalized)) return normalized.toLowerCase()
  return normalized
}
