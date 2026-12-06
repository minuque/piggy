<template>
  <h1 id="onboarding-title" data-focus class="onboarding-title" tabindex="-1">
    {{ t("onboarding.runtime.title") }}
  </h1>

  <CardList class="onboarding-runtime-list">
    <CardRow v-for="row in rows" :key="row.key" class="onboarding-runtime-row">
      <StatusIndicator
        :status="row.status"
        :pulse="row.status === 'running'"
        :aria-label="row.version"
      />
      <div class="onboarding-runtime-body">
        <div class="onboarding-runtime-top">
          <span class="onboarding-runtime-name">{{ row.label }}</span>
          <span class="onboarding-runtime-version">{{ row.version }}</span>
        </div>
        <div class="onboarding-runtime-detail" :data-status="row.status" :title="row.detail">
          {{ row.detail }}
        </div>
        <div v-if="row.status === 'running'" class="onboarding-runtime-progress">
          <div class="onboarding-runtime-progress-fill" :style="{ width: `${row.progress}%` }" />
        </div>
      </div>
    </CardRow>
  </CardList>

  <div class="onboarding-runtime-tools">
    <Button
      v-if="manualCommand"
      variant="ghost"
      color="neutral"
      size="s"
      @click="emit('toggleManual')"
    >
      <TerminalIcon class="size-icon" aria-hidden="true" />
      {{ showManual ? t("onboarding.runtime.hideManual") : t("onboarding.runtime.showManual") }}
    </Button>
    <Button
      variant="ghost"
      color="neutral"
      size="s"
      :loading="checking"
      :disabled="installing"
      @click="emit('recheck')"
    >
      <RefreshCwIcon class="size-icon" aria-hidden="true" />
      {{ t("onboarding.runtime.recheck") }}
    </Button>
    <Button
      v-if="hasError && !installing && mirror !== 'cn'"
      variant="secondary"
      color="neutral"
      size="s"
      @click="emit('retryMirror')"
    >
      <GlobeIcon class="size-icon" aria-hidden="true" />
      {{ t("onboarding.runtime.useChinaMirror") }}
    </Button>
  </div>

  <div v-if="showManual && manualCommand" class="onboarding-runtime-manual">
    <code class="onboarding-runtime-cmd" :title="manualCommand">{{ manualCommand }}</code>
    <IconButton
      type="button"
      variant="ghost"
      :color="copied ? 'success' : 'neutral'"
      size="s"
      :aria-label="
        copied
          ? t('common.copied')
          : t('common.copyContent', { label: t('onboarding.runtime.showManual') })
      "
      @click="emit('copy')"
    >
      <CheckIcon v-if="copied" class="size-icon" aria-hidden="true" />
      <CopyIcon v-else class="size-icon" aria-hidden="true" />
    </IconButton>
  </div>

  <footer class="onboarding-actions">
    <BackButton v-if="showBack" @click="emit('back')" />
    <div class="onboarding-actions-end">
      <Button v-if="installing" variant="secondary" color="danger" @click="emit('cancel')">
        <SquareIcon class="size-icon" aria-hidden="true" />
        {{ t("onboarding.runtime.cancel") }}
      </Button>

      <Button v-else-if="ready" variant="solid" :loading="launching" @click="emit('continue')">
        {{ t("onboarding.next") }}
      </Button>

      <Button v-else variant="solid" :disabled="missingCount === 0" @click="emit('install')">
        {{ t("onboarding.runtime.installAll", { count: missingCount }) }}
      </Button>
    </div>
  </footer>
</template>

<script setup lang="ts">
import {
  CheckIcon,
  CopyIcon,
  GlobeIcon,
  RefreshCwIcon,
  SquareIcon,
  TerminalIcon,
} from "@lucide/vue"
import { Button, IconButton } from "@pig/ui/button"
import { CardList, CardRow } from "@pig/ui/card"
import { StatusIndicator } from "@pig/ui/status-indicator"
import { useI18n } from "@i18n/index.js"
import BackButton from "@features/onboarding/components/BackButton.vue"
import type { RuntimeRowItem } from "@features/onboarding/type.js"

defineProps<{
  rows: RuntimeRowItem[]
  ready: boolean
  installing: boolean
  checking: boolean
  launching: boolean
  hasError: boolean
  mirror: "official" | "cn"
  missingCount: number
  manualCommand: string
  showManual: boolean
  copied: boolean
  showBack?: boolean
}>()

const emit = defineEmits<{
  back: []
  install: []
  retryMirror: []
  cancel: []
  recheck: []
  continue: []
  toggleManual: []
  copy: []
}>()

const { t } = useI18n()
</script>
