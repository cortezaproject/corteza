<template>
  <div
    class="metric-item flex flex-col h-full p-3"
    :class="{ 'cursor-pointer hover:bg-emphasis': metric.drillDown?.enabled }"
    :style="containerStyle"
    @click="onClick"
  >
    <!-- Top row: label + change badge -->
    <div class="flex items-center gap-2 mb-1">
      <span
        v-if="metric.label"
        class="min-w-0 text-muted-color text-sm font-medium whitespace-normal break-words"
      >
        {{ metric.label }}
      </span>

      <CPill
        v-if="changeValue != null"
        :tone="changeTone"
        :icon="changeIcon"
        class="ml-auto shrink-0"
      >
        {{ formattedChange }}
      </CPill>
    </div>

    <!-- Value row -->
    <span class="metric-value font-bold text-color" :style="valueStyle">
      <template v-if="metric.prefix">{{ metric.prefix }}</template>
      {{ value.value }}
      <template v-if="metric.suffix">{{ metric.suffix }}</template>
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { components } from '@planetcrust/human-vue'

const { CPill } = components

const props = defineProps({
  metric: {
    type: Object,
    default: () => ({}),
  },
  value: {
    type: Object,
    default: () => ({}),
  },
  changeValue: {
    type: Number,
    default: null,
  },
})

const emit = defineEmits(['drill-down'])

function onClick() {
  if (props.metric?.drillDown?.enabled) {
    emit('drill-down')
  }
}

const containerStyle = computed(() => {
  const s = props.metric.valueStyle || {}
  const d = {}
  if (s.backgroundColor && s.backgroundColor !== 'transparent')
    d.backgroundColor = s.backgroundColor
  return d
})

// What the value row actually renders, prefix and suffix included — the CSS
// sizes the text against this length, so it has to match the template.
const valueChars = computed(() =>
  Math.max(
    [props.metric.prefix, props.value.value, props.metric.suffix]
      .filter(part => part !== undefined && part !== null && part !== '')
      .join(' ').length,
    1,
  ),
)

const valueStyle = computed(() => {
  const s = props.metric.valueStyle || {}
  const d = { '--metric-chars': valueChars.value }
  if (s.color && s.color !== 'transparent') d.color = s.color
  // A set size in pixels replaces the size fitted to the card
  if (Number(s.fontSize) > 0) d.fontSize = `${Number(s.fontSize)}px`
  return d
})

// Change indicator computed properties
const changeTone = computed(() => {
  if (props.changeValue > 0) return 'positive'
  if (props.changeValue < 0) return 'negative'
  return 'neutral'
})

const changeIcon = computed(() => {
  if (props.changeValue == null) return ''
  if (props.changeValue > 0) return 'pi pi-arrow-up-right'
  if (props.changeValue < 0) return 'pi pi-arrow-down-right'
  return 'pi pi-arrow-right'
})

const formattedChange = computed(() => {
  if (props.changeValue == null) return ''
  if (props.changeValue === 0) return '—'
  const val = Math.abs(props.changeValue).toFixed(1)
  if (props.changeValue > 0) return `+${val}%`
  return `-${val}%`
})
</script>

<style scoped>
.metric-item {
  min-height: 0;
  container-type: size;
}

.metric-value {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
  min-height: 0;
  /* Container units size one glyph against the box, so the width budget has to
   * be shared out over the characters there are: a bold digit advances about
   * 0.6em, and 150cqw / chars fills ~90% of the width whatever the length. */
  font-size: min(calc(150cqw / var(--metric-chars, 3)), 60cqh);
  line-height: 1;
  letter-spacing: -0.02em;
}
</style>
