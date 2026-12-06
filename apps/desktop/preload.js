;(() => {
  if (typeof window === "undefined" || !window.mygo || window.pigDesktop) return

  const mygo = window.mygo

  function stampDesktopPlatform() {
    const platform = mygo.platform

    if (platform !== "darwin" && platform !== "win32" && platform !== "linux") return

    if (!document.documentElement) return
    document.documentElement.dataset.pigDesktopPlatform = platform
  }

  window.pigDesktop = {
    setThemeColor(color) {
      void mygo.call("Desktop.SetThemeColor", String(color))
    },
    openPath(target) {
      return mygo.call("Desktop.OpenPath", String(target))
    },
    runtime: {
      getState() {
        return mygo.call("Desktop.RuntimeState")
      },
      check() {
        return mygo.call("Desktop.RuntimeCheck")
      },
      install(targets, mirror) {
        return mygo.call(
          "Desktop.RuntimeInstall",
          Array.isArray(targets) ? targets : [],
          String(mirror || "official"),
        )
      },
      cancel() {
        return mygo.call("Desktop.RuntimeCancel")
      },
      launch() {
        return mygo.call("Desktop.RuntimeLaunch")
      },
      onState(listener) {
        return mygo.on("pig:runtime:state", listener)
      },
      onLog(listener) {
        return mygo.on("pig:runtime:log", listener)
      },
    },
    update: {
      getState() {
        return mygo.call("Desktop.UpdateGetState")
      },
      check() {
        return mygo.call("Desktop.UpdateCheck")
      },
      download() {
        return mygo.call("Desktop.UpdateDownload")
      },
      install() {
        return mygo.call("Desktop.UpdateInstall")
      },
      setAuto(value) {
        return mygo.call("Desktop.UpdateSetAuto", Boolean(value))
      },
      onChange(listener) {
        return mygo.on("pig:update:changed", listener)
      },
    },
    window: {
      minimize() {
        void mygo.call("Desktop.WindowMinimize")
      },
      toggleMaximize() {
        void mygo.call("Desktop.WindowToggleMaximize")
      },
      close() {
        void mygo.call("Desktop.WindowClose")
      },
      forceClose() {
        void mygo.call("Desktop.WindowForceClose")
      },
      setCloseGuard(guarded) {
        void mygo.call("Desktop.WindowSetCloseGuard", Boolean(guarded))
      },
      onCloseRequested(listener) {
        return mygo.on("pig:window:close-requested", () => listener())
      },
      isMaximized() {
        return mygo.call("Desktop.WindowIsMaximized")
      },
      onMaximizedChange(listener) {
        return mygo.on("pig:window:maximized", (value) => listener(Boolean(value)))
      },
    },
  }

  stampDesktopPlatform()
  document.addEventListener("DOMContentLoaded", stampDesktopPlatform)
})()
