<template>
  <div v-if="bridge" class="window-controls">
    <Tooltip>
      <Toggle :pressed="alwaysOnTop" @pressed-change="onToggleAlwaysOnTop">
        <template #render="{ props: togglePart }">
          <TooltipTrigger v-bind="togglePart">
            <template #render="{ props: part }">
              <IconButton
                v-bind="part"
                type="button"
                size="m"
                color="neutral"
                variant="ghost"
                data-window-control="pin"
                :aria-label="pinLabel"
              >
                <PinIcon class="size-icon-lg" />
              </IconButton>
            </template>
          </TooltipTrigger>
        </template>
      </Toggle>

      <TooltipContent>{{ pinLabel }}</TooltipContent>
    </Tooltip>

    <template v-if="showFrameControls">
      <Tooltip v-for="control in controls" :key="control.id">
        <TooltipTrigger>
          <template #render="{ props: part }">
            <IconButton
              v-bind="part"
              type="button"
              size="m"
              color="neutral"
              variant="ghost"
              :data-window-control="control.id"
              :aria-label="control.label"
              @click="control.run"
            >
              <component :is="control.icon" :class="control.iconClass" />
            </IconButton>
          </template>
        </TooltipTrigger>

        <TooltipContent>{{ control.label }}</TooltipContent>
      </Tooltip>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onScopeDispose, ref } from "vue"
import { CopyIcon, MinusIcon, PinIcon, SquareIcon, XIcon } from "@components/icons/index.js"
import { requestConfirm } from "@components/layout/hooks/use-close-guard.js"
import { IconButton } from "@pig/ui/button"
import { Toggle } from "@pig/ui/toggle"
import { Tooltip, TooltipContent, TooltipTrigger } from "@pig/ui/tooltip"
import { useI18n } from "@i18n/index.js"

const platform = document.documentElement.dataset.pigDesktopPlatform
const showFrameControls = platform === "win32" || platform === "linux"
const bridge = platform === "darwin" || showFrameControls ? window.pigDesktop?.window : undefined
const { t } = useI18n()
const maximized = ref(false)
const alwaysOnTop = ref(false)
const pinLabel = computed(() => (alwaysOnTop.value ? t("window.unpin") : t("window.pin")))

if (bridge) {
  void bridge.isAlwaysOnTop().then((value) => (alwaysOnTop.value = value))
  onScopeDispose(bridge.onAlwaysOnTopChange((value) => (alwaysOnTop.value = value)))

  if (showFrameControls) {
    void bridge.isMaximized().then((value) => (maximized.value = value))
    onScopeDispose(bridge.onMaximizedChange((value) => (maximized.value = value)))
  }
}

function onToggleAlwaysOnTop(next: boolean) {
  alwaysOnTop.value = next
  bridge?.setAlwaysOnTop(next)
}

const controls = computed(() => [
  {
    id: "minimize",
    label: t("window.minimize"),
    icon: MinusIcon,
    iconClass: "size-icon-lg",
    run: () => bridge?.minimize(),
  },
  {
    id: maximized.value ? "restore" : "maximize",
    label: maximized.value ? t("window.restore") : t("window.maximize"),
    icon: maximized.value ? CopyIcon : SquareIcon,
    iconClass: "size-icon-sm",
    run: () => bridge?.toggleMaximize(),
  },
  {
    id: "close",
    label: t("window.close"),
    icon: XIcon,
    iconClass: "size-icon-lg",
    run: () => requestConfirm({ kind: "close", run: () => bridge?.forceClose() }),
  },
])
</script>

<style scoped>
.window-controls {
  position: absolute;
  inset-block-start: 0;
  inset-inline-end: 0;
  z-index: var(--z-raise);
  display: flex;
  align-items: center;
  gap: var(--space-2xs);
  height: var(--header-height);
  padding-inline-end: var(--space-sm);
  -webkit-app-region: no-drag;
  app-region: no-drag;
}

.window-controls :deep([data-window-control="pin"][data-pressed]) {
  background-color: var(--bg-selected);
  color: var(--fg);
}

.window-controls :deep([data-window-control="close"]) {
  transition: none;
}

.window-controls :deep([data-window-control="close"]:active) {
  transform: none;
}

.window-controls :deep([data-window-control="close"]:is(:hover, :focus-visible)) {
  background-color: var(--danger-solid);
  color: var(--fg-on-accent);
}

.window-controls :deep([data-window-control="close"]:focus-visible) {
  outline-color: var(--danger-text);
}

.window-controls :deep([data-window-control="close"]:is(:hover, :focus-visible) svg) {
  color: inherit;
}
</style>
