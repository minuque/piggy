const COMMON = [/\.tar\.gz$/, /\.delta$/, /^update-.+\.json$/]
const PLATFORMS = {
  windows: {
    installer: /-setup-.+\.exe$/,
    installerName: "Windows 安装包",
    extra: [/^install\.ps1$/, /^SHA256SUMS$/],
  },
  darwin: {
    installer: /\.dmg$/,
    installerName: "macOS 磁盘镜像",
    extra: [/^install\.sh$/],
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
 * @param {{ signed?: boolean, installer?: boolean }} [options]
 */
export function selectReleaseArtifacts(platform, names, { signed = true, installer = true } = {}) {
  const rules = PLATFORMS[platform]

  if (!rules) throw new Error(`还不支持在 ${platform} 上构建安装包`)
  const patterns = [rules.installer, ...COMMON, ...rules.extra]
  const artifacts = names.filter((name) => patterns.some((pattern) => pattern.test(name)))

  if (installer && !artifacts.some((name) => rules.installer.test(name)))
    throw new Error(`mygo 没有产出 ${rules.installerName}`)
  if (signed && !artifacts.some((name) => /^update-.+\.json$/.test(name)))
    throw new Error("mygo 没有产出签名更新清单")
  return artifacts
}
