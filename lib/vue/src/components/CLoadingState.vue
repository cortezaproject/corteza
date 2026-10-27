<template>
  <div
    class="flex flex-col items-center justify-center gap-2 text-sm text-muted-color"
    :class="fill ? 'h-full min-h-0' : 'p-4'"
    role="status"
    aria-busy="true"
    :aria-label="label || t('general.loading')"
  >
    <ProgressSpinner :style="SIZE[size]" stroke-width="4" />
    <span v-if="label" class="whitespace-normal break-words">{{ label }}</span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

// Shown while a pane, list or block loads: a spinner centred in the space it
// will take, with an optional label. `fill` centres it in the parent's full
// height.
defineOptions({ name: 'CLoadingState' })

withDefaults(defineProps<{ label?: string; size?: 'md' | 'sm'; fill?: boolean }>(), {
  label: '',
  size: 'md',
  fill: false,
})

const { t } = useI18n()

const SIZE = {
  md: { width: '2.5rem', height: '2.5rem' },
  sm: { width: '1.5rem', height: '1.5rem' },
}
</script>
