<template>
  <div
    v-if="banner"
    class="flex items-start gap-2.5 px-3 py-2.5 rounded-lg ring-1 ring-inset"
    :class="TONE"
    role="status"
    data-test-id="copilot-banner"
  >
    <i class="pi pi-sparkles text-sm mt-0.5" :class="ACCENT" />
    <span class="flex-1 min-w-0 text-sm text-color" data-test-id="copilot-banner-text">
      {{ banner.message }}
    </span>
    <slot />
    <button
      v-tooltip.bottom="$t('project.console.copilot.dismiss')"
      type="button"
      class="w-6 h-6 rounded grid place-items-center text-muted-color hover:text-color"
      :aria-label="$t('project.console.copilot.dismiss')"
      data-test-id="copilot-banner-dismiss"
      @click="copilot.dismissBanner()"
    >
      <i class="pi pi-times text-xs" />
    </button>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '@planetcrust/human-vue'
import { useConsoleStore } from '../stores/console'
import { useCopilotStore } from '../stores/copilot'

// What a flow left on its section once applied, until dismissed or another
// co-pilot opens; the default slot holds an action next to the message.
const props = defineProps({
  flow: { type: String, required: true },
  project: { type: Object, required: true },
})

const TONE = [hue('purple').bg, hue('purple').ring].join(' ')
const ACCENT = hue('purple').text

const copilot = useCopilotStore()
const consoleStore = useConsoleStore()

const banner = computed(() => copilot.bannerFor(consoleStore.rootOf(props.project), props.flow))
</script>
