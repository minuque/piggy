<template>
  <span class="pv" aria-hidden="true">
    <span
      class="pv-window"
      :data-runtime-state="
        runtime
          ? runtime.installing
            ? 'installing'
            : runtime.ready
              ? 'ready'
              : 'waiting'
          : undefined
      "
      data-morph="window"
    >
      <span class="pv-rail" data-morph="rail">
        <span class="pv-rail-top">
          <span class="pv-icon" data-morph="sidebar-toggle"><PanelLeftIcon /></span>
        </span>

        <span class="pv-toolbar">
          <span class="pv-primary" data-morph="new-chat">
            <SquarePenIcon />
            <span>{{ t("session.newSession") }}</span>
          </span>
          <span class="pv-tool" data-morph="filter"><ListFilterIcon /></span>
          <span class="pv-tool" data-morph="add-project"><FolderPlusIcon /></span>
          <span class="pv-tool" data-morph="search"><SearchIcon /></span>
        </span>

        <span class="pv-incoming" :data-state="newProject">
          <span class="pv-incoming-row">
            <span class="pv-card pv-card-new">
              <span class="pv-meta">
                <FolderOpenIcon v-if="newProject === 'ready'" />
                <FolderIcon v-else />
                <span>{{ t("onboarding.preview.project") }}</span>
              </span>
              <span class="pv-card-title">{{ t("onboarding.preview.firstSession") }}</span>
            </span>
          </span>
        </span>

        <span
          v-for="(card, index) in cards"
          :key="card.title"
          class="pv-card"
          :class="{ 'is-active': index === 0 }"
          :data-morph="index === 0 ? 'session' : undefined"
        >
          <span class="pv-meta">
            <span class="pv-mono">{{ card.mono }}</span>
            <span>{{ card.project }}</span>
            <time>{{ card.time }}</time>
          </span>
          <span class="pv-card-title">{{ card.title }}</span>
        </span>

        <span class="pv-footer">
          <span
            class="pv-profile"
            :data-hint="hint === 'profile' || undefined"
            data-land="profile"
            data-morph="profile"
          >
            <span class="pv-avatar" data-land="avatar"><img :src="avatar" alt="" /></span>
            <span class="pv-profile-name" data-land="name">{{ shownName }}</span>
          </span>
          <span class="pv-icon" data-morph="settings"><SettingsIcon /></span>
        </span>
      </span>

      <span class="pv-main">
        <span class="pv-topbar" data-morph="topbar">
          <span>my-app</span>
          <span>/</span>
          <span class="pv-title">{{ t("onboarding.preview.title") }}</span>
          <span class="pv-spacer" />
          <span
            v-if="runtime"
            class="pv-runtime-status"
            :data-state="runtime.installing ? 'installing' : runtime.ready ? 'ready' : 'waiting'"
          >
            {{ runtime.statusText }}
          </span>
          <template v-else>
            <span class="pv-icon"><BellIcon /></span>
            <span class="pv-icon"><PanelRightIcon /></span>
          </template>
        </span>

        <span class="pv-thread">
          <span class="pv-answer">{{ t("onboarding.preview.earlier") }}</span>
          <span class="pv-said">{{ t("onboarding.preview.ask") }}</span>
          <span class="pv-activity pv-activity-first">
            <span class="pv-activity-icon">
              <span class="pv-spinner" />
              <SearchIcon />
            </span>
            <span>{{ t("onboarding.preview.explored") }}</span>
            <ChevronRightIcon />
          </span>
          <span class="pv-activity pv-activity-second">
            <span class="pv-activity-icon">
              <span class="pv-spinner" />
              <PencilIcon />
            </span>
            <span>{{ t("onboarding.preview.edited") }}</span>
            <span class="pv-stat">
              <ins>+18</ins>
              <del>−2</del>
            </span>
          </span>
          <span class="pv-diff">
            <span
              v-for="(line, index) in diff"
              :key="index"
              class="pv-diff-line"
              :class="`is-${line.kind}`"
            >
              <b v-text="line.kind === 'added' ? '+' : '−'" />
              <code v-text="line.code" />
            </span>
          </span>
          <span class="pv-answer">{{ t("onboarding.preview.answer") }}</span>
          <span v-if="runtime" class="pv-runtime-panel">
            <span class="pv-runtime-note">
              <StatusIndicator
                size="s"
                :status="
                  runtime.installing
                    ? 'running'
                    : runtime.ready
                      ? 'success'
                      : runtime.failed
                        ? 'error'
                        : 'idle'
                "
                :pulse="runtime.installing"
              />
              <span>{{ runtime.note }}</span>
            </span>
            <span ref="runtimeLogEl" class="pv-runtime-log">
              <span
                v-for="(line, lineIndex) in runtime.logs"
                :key="lineIndex"
                class="pv-runtime-line"
                :data-level="line.level"
              >
                {{ line.text }}
              </span>
              <span v-if="!runtime.logs.length" class="pv-runtime-empty">
                {{ t("onboarding.runtime.logEmpty") }}
              </span>
            </span>
          </span>
        </span>

        <span class="pv-composer" data-morph="composer">
          <span class="pv-prompt">
            <span class="pv-caret" />
            <span>{{ t("onboarding.preview.prompt") }}</span>
          </span>
          <span class="pv-tools">
            <span class="pv-chip"><PlusIcon /></span>
            <span class="pv-spacer" />
            <span
              class="pv-model"
              :data-hint="hint === 'model' || undefined"
              data-land="model"
              data-morph="model"
            >
              <span class="pv-marks">
                <template v-if="models.length">
                  <span
                    v-for="model in models"
                    :key="model.key"
                    class="pv-mark"
                    :data-arriving="model.arriving || undefined"
                    :data-land="`model-${model.key}`"
                  >
                    <VendorMark :vendor="model.provider" :size="10" />
                  </span>
                </template>
                <span v-else class="pv-socket" />
              </span>
              <span :class="{ 'pv-muted': !lead, 'pv-pending': lead?.arriving }">
                {{ lead?.name ?? t("onboarding.preview.chooseModel") }}
              </span>
              <ChevronDownIcon />
            </span>
            <span class="pv-orb" data-morph="send"><ArrowUpIcon /></span>
          </span>
        </span>
      </span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue"
import {
  ArrowUpIcon,
  BellIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  FolderIcon,
  FolderOpenIcon,
  FolderPlusIcon,
  ListFilterIcon,
  PanelLeftIcon,
  PanelRightIcon,
  PencilIcon,
  PlusIcon,
  SearchIcon,
  SettingsIcon,
  SquarePenIcon,
} from "@lucide/vue"
import { StatusIndicator } from "@pig/ui/status-indicator"
import VendorMark from "@components/icons/VendorMark.vue"
import { useI18n } from "@i18n/index.js"
import type { RuntimePreviewState } from "@features/onboarding/type.js"

export interface PreviewModel {
  key: string
  provider: string
  name: string
  arriving?: boolean
}

const props = defineProps<{
  name: string
  avatar: string
  models: PreviewModel[]
  hint?: "profile" | "model" | undefined
  newProject?: "open" | "ready" | undefined
  runtime?: RuntimePreviewState | undefined
}>()

const { t } = useI18n()
const runtimeLogEl = ref<HTMLElement>()

watch(
  () => props.runtime?.logs.length ?? 0,
  () =>
    nextTick(() => {
      if (runtimeLogEl.value) runtimeLogEl.value.scrollTop = runtimeLogEl.value.scrollHeight
    }),
)
const cards = computed(() => [
  { mono: "MA", project: "my-app", title: t("onboarding.preview.title"), time: "" },
  {
    mono: "MA",
    project: "my-app",
    title: t("onboarding.preview.flaky"),
    time: t("onboarding.preview.hours"),
  },
  {
    mono: "AS",
    project: "api-server",
    title: t("onboarding.preview.deps"),
    time: t("onboarding.preview.day"),
  },
])
const diff = computed(() => [
  { kind: "removed", code: "const theme = 'dark'" },
  { kind: "added", code: "const { scheme, setScheme } = useColorScheme()" },
  { kind: "added", code: '<RadioCards v-model="scheme">' },
  {
    kind: "added",
    code: `  <RadioCard value="auto">${t("onboarding.preview.autoOption")}</RadioCard>`,
  },
])
const shownName = computed(() => props.name.trim() || "Pig")
const lead = computed(() => props.models[0])
</script>
