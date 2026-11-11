<template>
  <div
    ref="root"
    :class="{ 'relative w-full min-w-0 overflow-hidden [contain:inline-size]': oneLine }"
    :data-test-id="`${testId}-fields`"
  >
    <div v-for="layer in layers" :key="layer" v-bind="layerAttrs(layer)">
      <span
        v-for="(f, i) in layer === MEASURE ? fields : shown"
        :key="f.name"
        class="inline-flex items-center gap-1.5 rounded-md border border-surface px-2 py-1 text-xs text-color"
        :class="[chipWrap(layer, i), { 'pr-0.5': removable }]"
        :title="kindLabelKey(f.kind) ? $t(kindLabelKey(f.kind)) : f.kind"
        :data-measure="layer === MEASURE ? 'chip' : undefined"
        :data-test-id="layer === MEASURE ? undefined : `${testId}-field`"
      >
        <i :class="kindIcon(f.kind)" class="text-[0.7rem] text-muted-color" />
        {{ f.label || f.name }}
        <span v-if="f.isRequired" class="text-red-500" aria-hidden="true">*</span>
        <button
          v-if="removable"
          type="button"
          class="w-5 h-5 grid place-items-center rounded text-muted-color hover:bg-emphasis hover:text-color"
          :tabindex="layer === MEASURE ? -1 : undefined"
          :aria-label="$t('project.console.fieldChips.remove', { field: f.label || f.name })"
          :title="$t('project.console.fieldChips.remove', { field: f.label || f.name })"
          :data-test-id="layer === MEASURE ? undefined : `${testId}-field-${f.name}-remove`"
          @click="$emit('remove', f.name)"
        >
          <i class="pi pi-times text-[0.6rem]" />
        </button>
      </span>
      <span
        v-if="layer === MEASURE ? fields.length > 1 : hidden.length"
        v-tooltip.bottom="layer === MEASURE ? '' : hiddenList"
        class="inline-flex shrink-0 items-center rounded-md bg-emphasis px-2 py-1 text-xs font-semibold text-muted-color whitespace-nowrap focus-visible:outline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary"
        :tabindex="layer === MEASURE ? undefined : 0"
        :aria-label="
          layer === MEASURE ? undefined : `${moreLabel(hidden.length)}: ${hiddenNames.join(', ')}`
        "
        :data-measure="layer === MEASURE ? 'more' : undefined"
        :data-test-id="layer === MEASURE ? undefined : `${testId}-more-fields`"
      >
        {{ moreLabel(layer === MEASURE ? fields.length : hidden.length) }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { kindIcon, kindLabelKey } from '../../config/dataLayer'
import { fitChips } from '../../utils/fitChips'

// A module's fields as square chips, each with its kind's icon and a mark when
// required. They wrap, up to `max`; `oneLine` keeps them to the one line the
// width allows instead. Either way the last chip counts the fields left out
// and lists them in its tooltip. Removable, each chip carries a remove control
// that emits the field's name.
const props = defineProps({
  fields: { type: Array, required: true },
  max: { type: Number, default: Infinity },
  oneLine: { type: Boolean, default: false },
  removable: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

defineEmits(['remove'])

const { t } = useI18n()

// One line is drawn twice: every chip at its natural width, hidden, to be
// measured, then the chips that fit.
const MEASURE = 'measure'
const SHOW = 'show'

const root = ref(null)
const fit = ref(props.fields.length)

const layers = computed(() => (props.oneLine ? [MEASURE, SHOW] : [SHOW]))
const count = computed(() => Math.min(props.oneLine ? fit.value : props.fields.length, props.max))
const shown = computed(() => props.fields.slice(0, count.value))
const hidden = computed(() => props.fields.slice(count.value))
const hiddenNames = computed(() =>
  hidden.value.map(f => `${f.label || f.name}${f.isRequired ? ' *' : ''}`),
)
const hiddenList = computed(() => hiddenNames.value.join('\n'))

const moreLabel = n => t('project.console.dataLayer.moreFields', { count: n })

const layerAttrs = layer =>
  layer === MEASURE
    ? {
        class: 'absolute left-0 top-0 w-max flex gap-1.5 invisible pointer-events-none',
        'aria-hidden': 'true',
        'data-measure': 'layer',
      }
    : { class: props.oneLine ? 'flex gap-1.5 overflow-hidden' : 'flex flex-wrap gap-1.5' }

// One line, a chip keeps its width; the first one alone may still wrap inside
// itself when it is wider than the whole line.
const chipWrap = (layer, i) => {
  if (!props.oneLine) return 'whitespace-normal break-words'
  if (layer === SHOW && i === 0) return 'min-w-0 whitespace-normal break-words'
  return 'shrink-0 whitespace-nowrap'
}

function measure() {
  const el = root.value
  const layer = el?.querySelector('[data-measure="layer"]')
  if (!layer) return
  const width = node => node?.getBoundingClientRect().width || 0
  fit.value = fitChips([...layer.querySelectorAll('[data-measure="chip"]')].map(width), {
    gap: parseFloat(getComputedStyle(layer).columnGap) || 0,
    more: width(layer.querySelector('[data-measure="more"]')),
    avail: el.clientWidth,
  })
}

let observer = null

onMounted(() => {
  if (!props.oneLine) return
  measure()
  if (typeof ResizeObserver === 'undefined') return
  observer = new ResizeObserver(() => measure())
  observer.observe(root.value)
  const layer = root.value.querySelector('[data-measure="layer"]')
  if (layer) observer.observe(layer)
})

onBeforeUnmount(() => observer?.disconnect())

watch(
  () => props.fields,
  async () => {
    if (!props.oneLine) return
    await nextTick()
    measure()
  },
  { deep: true },
)
</script>
