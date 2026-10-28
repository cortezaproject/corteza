<template>
  <div
    class="flex items-start gap-2.5 rounded-lg border px-3 py-2 text-sm"
    :class="colours"
    role="note"
    :data-tone="meaning"
  >
    <div class="flex-1 min-w-0 self-center flex items-start gap-2.5">
      <i
        :class="[icon || ICON[meaning], iconColour]"
        class="text-sm mt-0.5 shrink-0"
        aria-hidden="true"
      />
      <div class="flex-1 min-w-0 whitespace-normal break-words" data-notice-part="message">
        <slot />
      </div>
    </div>
    <div v-if="$slots.action" class="shrink-0 self-center" data-notice-part="action">
      <slot name="action" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue } from '../utils/hues'
import { PILL_MEANINGS, type PillMeaning } from './chip/pillTones'

// A note inside a form, panel or dialog that something about it needs reading:
// a compact tinted box at the text's own size, with the tone's icon. `tone` is
// what the note means — info, attention, negative, positive — drawn in the
// same hue a pill of that meaning takes; `neutral` is a grey note. An `action`
// slot holds a control on the right, and a one-line message centres on it.
defineOptions({ name: 'CNotice' })

export type NoticeTone = PillMeaning | 'neutral'

const props = withDefaults(defineProps<{ tone?: NoticeTone; icon?: string }>(), {
  tone: 'info',
  icon: '',
})

const ICON: Record<NoticeTone, string> = {
  info: 'pi pi-info-circle',
  attention: 'pi pi-exclamation-triangle',
  negative: 'pi pi-times-circle',
  positive: 'pi pi-check-circle',
  neutral: 'pi pi-info-circle',
}

const meaning = computed<NoticeTone>(() =>
  props.tone in PILL_MEANINGS || props.tone === 'neutral' ? props.tone : 'info',
)

const colours = computed(() => {
  if (meaning.value === 'neutral') return 'bg-emphasis border-surface text-color'
  const h = hue(PILL_MEANINGS[meaning.value as PillMeaning])
  return `${h.pill} ${h.border}`
})

const iconColour = computed(() =>
  meaning.value === 'neutral'
    ? 'text-muted-color'
    : hue(PILL_MEANINGS[meaning.value as PillMeaning]).text,
)
</script>
