<template>
  <section
    class="block-preview bg-surface-0 dark:bg-surface-900 flex flex-col min-h-0"
    :class="strip ? 'border-b border-surface' : 'rounded-xl shadow-xl'"
    data-test-id="block-preview"
  >
    <header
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
      </div>
    </header>

    <div
      ref="bodyEl"
      class="block-preview-body bg-surface-50 dark:bg-surface-950 p-3 min-h-0 overflow-auto"
    >
      <div class="block-content" :style="{ height: `${blockHeight}px` }">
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

    <footer class="px-4 py-2 border-t border-surface text-xs text-muted-color">
      {{ widthNote }}
    </footer>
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

const { CPill, CSegmented } = components

// The block being configured, drawn from its unsaved settings at the width
// this card gives it. A record page's blocks are shown as viewed or as edited.

const REDRAW_DELAY = 300
const GRID_COLUMNS = 48
const ROW_HEIGHT = 10

const props = defineProps({
  block: { type: Object, required: true },
  isNew: { type: Boolean, default: false },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  blocks: { type: Array, default: () => [] },
  strip: { type: Boolean, default: false },
})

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

const columns = computed(() => shown.value?.xywh?.[2] ?? GRID_COLUMNS)
const blockHeight = computed(() => (shown.value?.xywh?.[3] ?? 18) * ROW_HEIGHT)

const bodyEl = ref(null)
const layoutWidth = ref(0)
let resizeObserver = null
onMounted(() => {
  if (!bodyEl.value || typeof ResizeObserver === 'undefined') return
  resizeObserver = new ResizeObserver(([entry]) => {
    layoutWidth.value = Math.round(entry.contentRect.width)
  })
  resizeObserver.observe(bodyEl.value)
})
onBeforeUnmount(() => resizeObserver?.disconnect())

const widthNote = computed(() => {
  const note = t('page.build.preview.width', {
    px: layoutWidth.value,
    columns: columns.value,
    total: GRID_COLUMNS,
  })
  return isRecordPage.value ? `${note} ${t('page.build.preview.noRecord')}` : note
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
