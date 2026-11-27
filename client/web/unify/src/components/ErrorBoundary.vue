<template>
  <div
    v-if="failed"
    class="relative flex h-full flex-col items-center justify-center gap-2 p-4 text-center text-sm"
    :class="
      framed &&
      'rounded-xl border border-red-200 bg-surface-0 dark:border-red-900 dark:bg-surface-900'
    "
    role="alert"
    data-test-id="error-boundary"
  >
    <span
      v-if="shownTitle"
      class="absolute start-3 top-2.5 end-3 text-start text-xl font-medium whitespace-normal break-words"
      data-test-id="error-boundary-title"
    >
      {{ shownTitle }}
    </span>
    <span class="font-semibold text-red-700 dark:text-red-300 whitespace-normal break-words">
      {{ $t(`general.drawFailed.${scope}.title`) }}
    </span>
    <span class="text-caption whitespace-normal break-words">
      {{ $t(`general.drawFailed.${scope}.detail`) }}
    </span>
    <div class="flex flex-wrap justify-center gap-2">
      <Button
        :label="$t('general.tryAgain')"
        icon="pi pi-refresh"
        severity="secondary"
        size="small"
        outlined
        data-test-id="error-boundary-retry"
        @click="retry"
      />
      <Button
        v-if="scope === 'screen'"
        :label="$t('general.drawFailed.reload')"
        severity="secondary"
        size="small"
        variant="text"
        data-test-id="error-boundary-reload"
        @click="reload"
      />
    </div>
  </div>
  <slot v-else :key="attempt" />
</template>

<script>
import { ErrorCodes } from 'vue'

// What Vue calls the two failures that leave a component undrawn: its name for
// each in a dev build, the error-reference link that stands for it in a
// production one.
const DEV_NAMES = ['setup function', 'render function']
const CODES = [ErrorCodes.SETUP_FUNCTION, ErrorCodes.RENDER_FUNCTION]

// True when an error caught from a child left that child with nothing on
// screen; an error in a click handler or a watcher leaves it drawn.
export function stopsDrawing(info) {
  if (typeof info !== 'string') return false
  return DEV_NAMES.includes(info) || CODES.some(code => info.endsWith(`#runtime-${code}`))
}
</script>

<script setup>
import Button from 'primevue/button'
import { computed, onErrorCaptured, ref, watch } from 'vue'

import { reportError } from '@/plugins/errorReporting'

// Stands in for content that threw while being drawn, so what is around it
// keeps working: `screen` for a routed screen, `block` for one piece of a page.
// A change of `resetOn` draws the content again. `framed` gives the message the
// card the content would have drawn, with `title` in its corner.
defineOptions({ name: 'ErrorBoundary' })

const props = defineProps({
  scope: { type: String, default: 'screen', validator: v => ['screen', 'block'].includes(v) },
  resetOn: { type: null, default: undefined },
  framed: { type: Boolean, default: false },
  title: { type: String, default: '' },
})

// A title holding an expression is drawn by the content alone.
const shownTitle = computed(() => (props.title.includes('${') ? '' : props.title))

const failed = ref(false)
const attempt = ref(0)

onErrorCaptured((err, _instance, info) => {
  if (!stopsDrawing(info)) return true

  failed.value = true
  reportError(err, { info })
  console.error(err)
  return false
})

function retry() {
  attempt.value++
  failed.value = false
}

function reload() {
  window.location.reload()
}

watch(
  () => props.resetOn,
  () => {
    if (failed.value) retry()
  },
)
</script>
