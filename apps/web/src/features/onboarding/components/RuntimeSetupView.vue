<template>
  <div
    class="onboarding"
    role="dialog"
    aria-modal="true"
    aria-labelledby="onboarding-title"
    tabindex="-1"
    :data-step="step"
  >
    <div class="onboarding-drag" aria-hidden="true" />
    <WindowControls />

    <header class="onboarding-bar">
      <div class="onboarding-brand">
        <img src="/icon-192.png" width="15" height="15" alt="" />
        pig
      </div>
      <ol class="onboarding-progress" :aria-label="t('onboarding.progress')">
        <li
          v-for="(entry, position) in STEPS"
          :key="entry"
          :class="{ 'is-done': position <= index }"
          :aria-current="position === index ? 'step' : undefined"
        >
          <span class="sr-only">{{ t(`onboarding.steps.${entry}`) }}</span>
        </li>
      </ol>
      <div class="onboarding-bar-end" />
    </header>

    <div class="onboarding-body">
      <div class="onboarding-layout">
        <section :key="step" class="onboarding-step" data-phase="entering">
          <template v-if="step === 'welcome'">
            <img class="onboarding-mark" src="/logo.png" width="112" height="112" alt="" />
            <h1 id="onboarding-title" data-focus class="onboarding-title" tabindex="-1">
              {{ t("onboarding.welcomeTitle") }}
            </h1>
            <p class="onboarding-lead">{{ t("onboarding.welcomeLead") }}</p>
            <footer class="onboarding-actions">
              <Button variant="solid" @click="step = 'runtime'">{{ t("onboarding.start") }}</Button>
            </footer>
          </template>

          <RuntimeSetupStep
            v-else
            :rows="runtime.rows.value"
            :ready="runtime.ready.value"
            :installing="runtime.state.value.installing"
            :checking="runtime.checking.value"
            :launching="runtime.launching.value"
            :has-error="Boolean(runtime.state.value.error || runtime.launchError.value)"
            :mirror="runtime.state.value.mirror"
            :missing-count="runtime.missingTargets.value.length"
            :manual-command="runtime.manualCommand.value"
            :show-manual="runtime.showManual.value"
            :copied="runtime.copied.value"
            show-back
            @back="step = 'welcome'"
            @install="runtime.installAll()"
            @retry-mirror="runtime.retryWithChinaMirror()"
            @cancel="runtime.cancel()"
            @recheck="runtime.recheck()"
            @continue="runtime.launch()"
            @toggle-manual="runtime.toggleManual()"
            @copy="runtime.copyManualCommand()"
          />
        </section>

        <div class="onboarding-preview">
          <OnboardingPreview
            name=""
            avatar="/icon-192.png"
            :models="[]"
            :runtime="step === 'runtime' ? runtime.preview.value : undefined"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import { Button } from "@pig/ui/button"
import WindowControls from "@components/layout/WindowControls.vue"
import { useI18n } from "@i18n/index.js"
import OnboardingPreview from "@features/onboarding/components/OnboardingPreview.vue"
import RuntimeSetupStep from "@features/onboarding/components/RuntimeSetupStep.vue"
import { useOnboardingRuntime } from "@features/onboarding/hooks/use-onboarding-runtime.js"
import "./onboarding.css"

const STEPS = ["welcome", "runtime", "profile", "appearance", "models", "project"] as const
const { t } = useI18n()
const runtime = useOnboardingRuntime()
const step = ref<"welcome" | "runtime">("runtime")
const index = computed(() => (step.value === "welcome" ? 0 : 1))

onMounted(() => document.getElementById("startup-splash")?.remove())
</script>
