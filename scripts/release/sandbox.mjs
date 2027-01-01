const SHARE = "C:\\Users\\WDAGUtilityAccount\\Desktop\\piggy"

const escapeXml = (text) =>
  text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;")

/** @param {{ hostDir: string, installer: string }} options */
export function sandboxConfig({ hostDir, installer }) {
  return `<Configuration>
  <vGPU>Disable</vGPU>
  <Networking>Enable</Networking>
  <ClipboardRedirection>Enable</ClipboardRedirection>
  <MemoryInMB>8192</MemoryInMB>
  <MappedFolders>
    <MappedFolder>
      <HostFolder>${escapeXml(hostDir)}</HostFolder>
      <SandboxFolder>${SHARE}</SandboxFolder>
      <ReadOnly>true</ReadOnly>
    </MappedFolder>
  </MappedFolders>
  <LogonCommand>
    <Command>${SHARE}\\${escapeXml(installer)}</Command>
  </LogonCommand>
</Configuration>
`
}
