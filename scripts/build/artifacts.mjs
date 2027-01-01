const COMMON = [/\.tar\.gz$/, /\.delta$/, /^update-.+\.json$/]
const PLATFORMS = {
  win32: {
    installer: /-setup-.+\.exe$/,
    installerName: "Windows 安装包",
    extra: [/^install\.ps1$/, /^SHA256SUMS$/],
  },
  linux: {
    installer: /\.deb$/,
    installerName: "Linux deb 包",
    extra: [/^install\.sh$/],
  },
}

/**
 * @param {string} platform
 * @param {readonly string[]} names
 * @param {{ signed?: boolean }} [options]
 */
export function selectReleaseArtifacts(platform, names, { signed = true } = {}) {
  const rules = PLATFORMS[platform]

  if (!rules) throw new Error(`还不支持在 ${platform} 上构建安装包`)
  const patterns = [rules.installer, ...COMMON, ...rules.extra]
  const artifacts = names.filter((name) => patterns.some((pattern) => pattern.test(name)))

  if (!artifacts.some((name) => rules.installer.test(name)))
    throw new Error(`mygo 没有产出 ${rules.installerName}`)
  if (signed && !artifacts.some((name) => /^update-.+\.json$/.test(name)))
    throw new Error("mygo 没有产出签名更新清单")
  return artifacts
}
