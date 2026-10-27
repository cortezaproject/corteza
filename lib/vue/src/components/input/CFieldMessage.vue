<template>
  <small
    class="flex items-start gap-1.5 text-sm"
    :class="hue(PILL_MEANINGS[meaning]).text"
    :role="meaning === 'negative' ? 'alert' : undefined"
    :data-tone="meaning"
    data-field-message
  >
    <i :class="ICON[meaning]" class="text-xs mt-1 shrink-0" aria-hidden="true" />
    <span class="min-w-0 whitespace-normal break-words"><slot /></span>
  </small>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue } from '../../utils/hues'
import { PILL_MEANINGS, type PillMeaning } from '../chip/pillTones'

// One line under a control about its value: why it is refused (`negative`,
// the default), what to watch for, a hint, or that it checks out. Drawn in
// the hue a pill of that meaning takes, with its icon, no box.
defineOptions({ name: 'CFieldMessage' })

const props = withDefaults(defineProps<{ tone?: PillMeaning }>(), { tone: 'negative' })

const ICON: Record<PillMeaning, string> = {
  negative: 'pi pi-times-circle',
  attention: 'pi pi-exclamation-triangle',
  info: 'pi pi-info-circle',
  positive: 'pi pi-check-circle',
}

const meaning = computed<PillMeaning>(() => (props.tone in PILL_MEANINGS ? props.tone : 'negative'))
</script>
