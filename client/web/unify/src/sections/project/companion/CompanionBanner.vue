<template>
  <div
    v-if="banner"
    class="flex items-start gap-2.5 px-3 py-2.5 rounded-lg ring-1 ring-inset"
    :class="TONE"
    role="status"
    data-test-id="companion-banner"
  >
    <i class="pi pi-sparkles text-sm mt-0.5" :class="ACCENT" />
    <span class="flex-1 min-w-0 text-sm text-color" data-test-id="companion-banner-text">
      {{ banner.message }}
    </span>
    <slot />
    <button
      v-tooltip.bottom="$t('project.console.companion.dismiss')"
      type="button"
      class="w-6 h-6 rounded grid place-items-center text-muted-color hover:text-color"
      :aria-label="$t('project.console.companion.dismiss')"
      data-test-id="companion-banner-dismiss"
      @click="companion.dismissBanner()"
    >
      <i class="pi pi-times text-xs" />
    </button>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '@planetcrust/human-vue'
import { useConsoleStore } from '../stores/console'
import { useCompanionStore } from '../stores/companion'

// What a flow left on its section once applied, until dismissed or another
// companion opens; the default slot holds an action next to the message.
const props = defineProps({
  flow: { type: String, required: true },
  project: { type: Object, required: true },
})

const TONE = [hue('purple').bg, hue('purple').ring].join(' ')
const ACCENT = hue('purple').text

const companion = useCompanionStore()
const consoleStore = useConsoleStore()

const banner = computed(() => companion.bannerFor(consoleStore.rootOf(props.project), props.flow))
</script>
