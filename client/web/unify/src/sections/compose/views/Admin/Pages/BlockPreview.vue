<template>
  <section
    class="block-preview bg-surface-0 dark:bg-surface-900 flex flex-col min-h-0 rounded-xl shadow-xl overflow-hidden"
    data-test-id="block-preview"
  >
    <header
      ref="headerEl"
      class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 border-b border-surface"
    >
      <h2 class="text-base font-semibold text-color m-0">{{ $t('page.build.preview.title') }}</h2>
      <div class="flex flex-wrap items-center gap-2">
        <CSegmented
          v-if="isRecordPage"
          v-model="mode"
          :options="modeOptions"
          size="small"
          test-id="block-preview-mode"
          :aria-label="$t('page.build.preview.mode.label')"
        />
        <CPill v-if="dirty" tone="positive" data-test-id="block-preview-unsaved">
          {{ $t('page.build.preview.unsaved') }}
        </CPill>
        <Button
          v-tooltip.bottom="$t('page.build.preview.hide')"
          icon="pi pi-eye-slash"
          severity="secondary"
          text
          rounded
          size="small"
          :aria-label="$t('page.build.preview.hide')"
          data-test-id="block-preview-hide"
          @click="emit('hide')"
        />
      </div>
    </header>

    <div
      class="block-preview-body bg-surface-50 dark:bg-surface-950 p-3 min-h-0 overflow-auto"
      data-test-id="block-preview-body"
      @click.capture="keepLinksHere"
      @submit.capture="keepFormsHere"
    >
      <div ref="contentEl" class="block-content" :style="{ height: `${blockHeight}px` }">
        <ErrorBoundary
          v-if="component"
          :key="drawKey"
          scope="block"
          framed
          :title="shown.title || ''"
          :reset-on="shown"
        >
          <component
            :is="component"
            :block="shown"
            :blocks="blocks"
            :namespace="namespace"
            :page="page"
          />
        </ErrorBoundary>
        <UnsupportedBlock v-else :kind="shown.kind" :empty="$t('block.noConfiguration')" />
      </div>
    </div>
  </section>
</template>

<script setup>
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  provide,
  ref,
  shallowRef,
  toRaw,
  watch,
} from 'vue'
import { useI18n } from 'vue-i18n'
import { compose } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import ErrorBoundary from '@/components/ErrorBoundary.vue'
import { resolveBlock } from '@/sections/compose/components/PageBlocks/registry'
import UnsupportedBlock from '@/sections/compose/components/PageBlocks/Blocks/UnsupportedBlock.vue'
import { BLOCK_PREVIEW } from '@/sections/compose/components/PageBlocks/preview'

const { CPill, CSegmented } = components

// The block being configured, drawn from its unsaved settings at the width
// this card gives it. A record page's blocks are shown as viewed or as edited.
// Its clicks reach the block (drill-down, sorting, paging, tabs), which takes
// away its own writing controls (see PageBlocks/preview.js); a link that
// would replace this page does not, and the builder cancels any route change
// while the settings are open. A block whose content does not fit its page
// height (a list's rows, long text) grows to show it, up to what the card's
// height allows.

const REDRAW_DELAY = 300
const ROW_HEIGHT = 10

const props = defineProps({
  block: { type: Object, required: true },
  isNew: { type: Boolean, default: false },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  blocks: { type: Array, default: () => [] },
})

const emit = defineEmits(['hide'])

provide(BLOCK_PREVIEW, true)

// A link that opens a new tab still does; one that would replace the page
// does not. Router links leave a prevented click alone.
function keepLinksHere(e) {
  const link = e.target?.closest?.('a[href]')
  if (link && link.target !== '_blank') e.preventDefault()
}

// A form's own handlers run; the browser does not submit it.
function keepFormsHere(e) {
  e.preventDefault()
}

const { t } = useI18n()

const isRecordPage = computed(() => !!props.page?.isRecordPage)
const mode = ref('view')
provide('blockPreviewMode', mode)

const modeOptions = computed(() => [
  { value: 'view', label: t('page.build.preview.mode.view') },
  { value: 'edit', label: t('page.build.preview.mode.edit') },
])

function serialize(block) {
  return JSON.stringify(toRaw(block))
}

function snapshot() {
  return compose.PageBlockMaker(JSON.parse(serialize(props.block)))
}

// The settings as they stood once the dialog had opened; configurators fill
// in their defaults on mount, which is not a change of the author's.
const baseline = ref(null)
onMounted(async () => {
  await nextTick()
  baseline.value = serialize(props.block)
})

const shown = shallowRef(snapshot())
const drawKey = ref(0)

// Reading every value makes this follow each change to the draft.
const current = computed(() => JSON.stringify(props.block))
const dirty = computed(
  () => props.isNew || (baseline.value !== null && current.value !== baseline.value),
)

let timer = null
watch(current, () => {
  clearTimeout(timer)
  timer = setTimeout(() => {
    shown.value = snapshot()
    drawKey.value++
  }, REDRAW_DELAY)
})

// A mode switch draws the block again, so its field conditions run for the mode.
watch(mode, () => drawKey.value++)

onBeforeUnmount(() => clearTimeout(timer))

const component = computed(() => resolveBlock(shown.value?.kind))

const pageHeight = computed(() => (shown.value?.xywh?.[3] ?? 18) * ROW_HEIGHT)

// Height the block's content needs beyond its page height, found from the
// scrolling areas inside it once it has drawn; each draw starts from none.
const extraHeight = ref(0)
const heightCap = ref(Infinity)
const blockHeight = computed(() =>
  Math.max(pageHeight.value, Math.min(pageHeight.value + extraHeight.value, heightCap.value)),
)

const headerEl = ref(null)
const contentEl = ref(null)

function overflow(root) {
  let most = 0
  for (const el of root.querySelectorAll('*')) {
    if (!/auto|scroll/.test(getComputedStyle(el).overflowY)) continue
    most = Math.max(most, el.scrollHeight - el.clientHeight)
  }
  return most
}

function measure() {
  const root = contentEl.value
  if (!root) return
  // the card stops at 90% of the window: its header and padding come off that
  heightCap.value = Math.floor(
    window.innerHeight * 0.9 - (headerEl.value?.offsetHeight ?? 0) - 2 * ROW_HEIGHT - 8,
  )
  if (blockHeight.value >= heightCap.value) return
  const more = overflow(root)
  if (more > 1) extraHeight.value += more
}

const MEASURE_DELAY = 150
let measureTimer = null
let mutations = null
function scheduleMeasure() {
  clearTimeout(measureTimer)
  measureTimer = setTimeout(measure, MEASURE_DELAY)
}
onMounted(() => {
  if (!contentEl.value || typeof MutationObserver === 'undefined') return
  mutations = new MutationObserver(scheduleMeasure)
  mutations.observe(contentEl.value, { childList: true, subtree: true, characterData: true })
  scheduleMeasure()
})
watch(drawKey, () => {
  extraHeight.value = 0
  scheduleMeasure()
})
onBeforeUnmount(() => {
  clearTimeout(measureTimer)
  mutations?.disconnect()
})
</script>

<style scoped>
.block-preview-body {
  flex: 1 1 auto;
}

.block-content {
  position: relative;
  isolation: isolate;
  max-height: 100%;
}
</style>
