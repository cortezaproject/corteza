<template>
  <span
    class="inline-flex items-center max-w-full min-w-0 rounded-full py-0.5 text-xs whitespace-nowrap"
    :class="classes"
    :data-tone="toneName"
    :title="fullText || undefined"
    @mouseenter="measure"
  >
    <i v-if="icon" :class="icon" class="text-xs shrink-0" />
    <span ref="label" class="min-w-0 truncate" data-pill-part="label"><slot /></span>
  </span>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { hue, isHue } from '../../utils/hues'
import { PILL_MEANINGS } from './pillTones'

// A small rounded pill for a count, a status or a fact. `soft` is a tinted
// pill in bold; `outline` adds a border and reads as a quieter fact chip.
// `tone` is what the state means — `positive`, `info`, `attention`,
// `negative` — which this pill colours the same way everywhere; or a hue name
// from utils/hues, `neutral` (grey surface) or `plain` (no fill, muted text). A pill wider than its container is cut short with
// an ellipsis, and its whole text shows on hover.
defineOptions({ name: 'CPill' })

export type PillVariant = 'soft' | 'outline'

const props = withDefaults(
  defineProps<{
    tone?: string
    variant?: PillVariant
    icon?: string
  }>(),
  { tone: 'neutral', variant: 'soft', icon: '' },
)

const SHAPE: Record<PillVariant, string> = {
  soft: 'gap-1 px-2 font-bold',
  outline: 'gap-1.5 px-2.5 font-semibold border',
}

const NEUTRAL: Record<PillVariant, Record<'neutral' | 'plain', string>> = {
  soft: { neutral: 'bg-emphasis text-muted-color', plain: 'text-muted-color' },
  outline: {
    neutral: 'bg-emphasis border-surface text-color',
    plain: 'border-surface text-muted-color',
  },
}

const label = ref<HTMLElement | null>(null)
const fullText = ref('')

// The label's text as the hover title, while it does not fit.
const measure = () => {
  const el = label.value
  fullText.value = el && el.scrollWidth > el.clientWidth ? (el.textContent || '').trim() : ''
}

const variantName = computed<PillVariant>(() => (props.variant === 'outline' ? 'outline' : 'soft'))

const toneName = computed(() => {
  // A meaning resolves to its hue; `data-tone` carries the hue.
  const tone = PILL_MEANINGS[props.tone as keyof typeof PILL_MEANINGS] ?? props.tone
  return isHue(tone) || tone === 'plain' ? tone : 'neutral'
})

const classes = computed(() => {
  const v = variantName.value
  const t = toneName.value
  let colour: string
  if (t === 'neutral' || t === 'plain') colour = NEUTRAL[v][t]
  else colour = v === 'outline' ? `${hue(t).pill} ${hue(t).border}` : hue(t).pill
  return `${SHAPE[v]} ${colour}`
})
</script>
