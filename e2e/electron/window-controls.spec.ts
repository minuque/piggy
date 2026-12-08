import { expect, test } from "@playwright/test"

import { launchDesktop } from "../support/desktop.js"

test.skip(process.platform === "darwin", "macOS 用原生红绿灯，不渲染自画窗控")

test("自画窗控经 IPC 操作真实窗口", async () => {
  const { app, close } = await launchDesktop({ dev: true })
  const isMaximized = () =>
    app.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0]?.isMaximized() ?? false)
  const isAlwaysOnTop = () =>
    app.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0]?.isAlwaysOnTop() ?? false)

  try {
    const page = await app.firstWindow()
    const pin = page.locator('[data-window-control="pin"]')
    const maximize = page.locator('[data-window-control="maximize"]')
    const restore = page.locator('[data-window-control="restore"]')
    const closeBtn = page.locator('[data-window-control="close"]')

    await expect(pin).toBeVisible()
    await expect(page.locator('[data-window-control="minimize"]')).toBeVisible()
    await expect(maximize.or(restore)).toBeVisible()
    await expect(closeBtn).toBeVisible()

    expect(await isAlwaysOnTop()).toBe(false)
    await pin.click()
    await expect.poll(isAlwaysOnTop).toBe(true)
    await expect(pin).toHaveAttribute("aria-pressed", "true")
    await pin.click()
    await expect.poll(isAlwaysOnTop).toBe(false)
    await expect(pin).toHaveAttribute("aria-pressed", "false")

    const closeBox = (await closeBtn.boundingBox())!
    await page.mouse.move(closeBox.x + closeBox.width / 2, closeBox.y + closeBox.height * 2)
    await page.mouse.move(closeBox.x + closeBox.width / 2, closeBox.y + closeBox.height / 2, {
      steps: 5,
    })
    await expect(page.locator('[data-slot="tooltip-content"][data-open]')).toContainText("关闭")

    const closeStyle = await closeBtn.evaluate((el) => {
      const style = getComputedStyle(el)
      const probe = document.createElement("span")
      probe.style.backgroundColor = "var(--danger-solid)"
      document.body.appendChild(probe)
      const dangerBg = getComputedStyle(probe).backgroundColor
      probe.remove()
      return {
        transitionDuration: style.transitionDuration,
        backgroundColor: style.backgroundColor,
        dangerBg,
      }
    })
    expect(closeStyle.transitionDuration).toBe("0s")
    expect(closeStyle.backgroundColor).toBe(closeStyle.dangerBg)

    const before = await isMaximized()

    await (before ? restore : maximize).click()
    await expect.poll(isMaximized).toBe(!before)

    await (before ? maximize : restore).click()
    await expect.poll(isMaximized).toBe(before)

    await closeBtn.click()
    const dialog = page.locator('[data-slot="alert-dialog-content"]')
    await expect(dialog).toBeVisible()
    await dialog.getByRole("button", { name: "取消" }).click()
    await expect(dialog).toBeHidden()

    const closed = page.waitForEvent("close")
    await closeBtn.click()
    await expect(dialog).toBeVisible()
    await dialog.getByRole("button", { name: "关闭" }).click()
    await closed
  } finally {
    await close()
  }
})
