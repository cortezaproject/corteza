<template>
  <Card
    :id="elementID"
    ref="cardRef"
    class="overflow-hidden"
    :class="collapsed ? 'h-auto' : 'h-full'"
    :pt="cardPt"
  >
    <template v-if="showHeader" #title>
      <div class="flex items-center gap-2">
        <div class="flex-1 min-w-0 whitespace-normal break-words">
          <slot name="title">
            {{ blockTitle }}
          </slot>
        </div>

        <div v-if="showHeaderActions" class="flex items-center gap-1 ml-auto shrink-0">
          <Button
            v-if="block.options?.showRefresh"
            v-tooltip.bottom="$t('block.general.label.refresh')"
            icon="pi pi-refresh"
            text
            severity="secondary"
            size="small"
            class="p-1 border-0"
            @click="$emit('refreshBlock', { manual: true })"
          />
          <Button
            v-if="showMagnifyButton"
            v-tooltip.bottom="$t('block.general.label.magnify')"
            icon="pi pi-search-plus"
            text
            severity="secondary"
            size="small"
            class="p-1 border-0"
            @click="magnified = true"
          />
          <Button
            v-if="canCollapse"
            v-tooltip.bottom="
              $t(collapsed ? 'block.general.label.expand' : 'block.general.label.collapse')
            "
            :icon="collapsed ? 'pi pi-chevron-down' : 'pi pi-chevron-up'"
            :aria-expanded="!collapsed"
            :aria-label="
              $t(collapsed ? 'block.general.label.expand' : 'block.general.label.collapse')
            "
            text
            severity="secondary"
            size="small"
            class="p-1 border-0"
            data-test-id="block-collapse"
            @click="toggleCollapsed"
          />
        </div>
      </div>
    </template>
    <template v-if="$slots.subtitle || block.description" #subtitle>
      <slot name="subtitle">
        {{ blockDescription }}
      </slot>
    </template>
    <template #content>
      <slot />
    </template>
    <template v-if="$slots.footer && !collapsed" #footer>
      <slot name="footer" />
    </template>
  </Card>

  <!-- Magnify dialog -->
  <CDialog
    v-if="showMagnifyButton"
    size="full"
    v-model:visible="magnified"
    class="magnify-dialog"
    :style="magnifyStyle"
    :pt="{
      content: { class: 'flex-1 flex flex-col overflow-hidden p-0' },
      header: { class: 'pl-3 py-2 pr-2 border-b border-surface gap-1' },
      title: {
        style:
          'font-size: var(--p-card-title-font-size); font-weight: var(--p-card-title-font-weight)',
      },
      headerActions: { class: 'ml-auto' },
    }"
  >
    <template #header>
      <div class="flex items-center flex-1 min-w-0 pr-2">
        <span class="font-semibold text-lg whitespace-normal break-words min-w-0">
          {{ blockTitle }}
        </span>
        <Button
          v-if="block.options?.showRefresh"
          v-tooltip.bottom="$t('block.general.label.refresh')"
          icon="pi pi-refresh"
          text
          severity="secondary"
          size="small"
          class="p-1 border-0 ml-auto"
          @click="$emit('refreshBlock', { manual: true })"
        />
      </div>
    </template>

    <div class="flex flex-col flex-1 overflow-hidden h-full">
      <!-- Block content (toolbar + body, same as Card #content) -->
      <div class="p-0 flex-1 flex flex-col overflow-hidden">
        <slot />
      </div>

      <!-- Block footer (e.g. pagination) -->
      <div v-if="$slots.footer">
        <slot name="footer" />
      </div>
    </div>
  </CDialog>
</template>

<script setup>
import { computed, inject, nextTick, ref, useSlots, watch, onBeforeUnmount, onMounted } from 'vue'
import { NoID } from '@planetcrust/human-js'
import { interpolateDisplayString } from '../../../lib/record-filter'
import { foldedRows, readFolded, writeFolded } from '../fold'

defineOptions({ inheritAttrs: false })

const $slots = useSlots()

const emit = defineEmits(['refreshBlock'])

const props = defineProps({
  block: {
    type: Object,
    required: true,
  },
  // The record the block is rendered against, on a record page. Title and
  // description are author-typed templates that may read it.
  record: {
    type: Object,
    default: undefined,
  },
})

const $Auth = inject('$Auth', {})

const interpolationContext = computed(() => ({
  record: props.record,
  user: $Auth?.user || {},
}))

const blockTitle = computed(() =>
  interpolateDisplayString(props.block.title, interpolationContext.value),
)

const blockDescription = computed(() =>
  interpolateDisplayString(props.block.description, interpolationContext.value),
)

const magnified = ref(false)

const isPlain = computed(() => {
  return props.block.style?.wrap?.kind !== 'card'
})

// Map old Bootstrap variant names to PrimeVue CSS classes
const headerTextClass = computed(() => {
  const variant = props.block.style?.variants?.headerText
  const map = {
    dark: 'text-color',
    primary: 'text-primary',
    secondary: 'text-muted-color',
    success: 'text-green-500',
    warning: 'text-orange-500',
    danger: 'text-red-500',
  }
  return map[variant] || ''
})

const hasBorder = computed(() => {
  return props.block.style?.border?.enabled
})

const showHeader = computed(() => {
  return $slots.title || props.block.title || showHeaderActions.value
})

// 'modal' and 'fullscreen' both open the dialog. Anything else is off, '' as
// stored by the builder and 'disabled' as its select spells it.
const magnifyOption = computed(() => props.block.options?.magnifyOption || '')
const showMagnifyButton = computed(() => ['modal', 'fullscreen'].includes(magnifyOption.value))

// Fullscreen takes the whole viewport, edge to edge; modal is the dialog's
// own full size, floating inside it.
const magnifyStyle = computed(() =>
  magnifyOption.value === 'fullscreen'
    ? { width: '100vw', height: '100vh', maxHeight: '100vh', margin: 0, borderRadius: 0 }
    : undefined,
)

// The page grid this block sits on, when it does; it moves the blocks below
// out of the way. The builder edits the authored layout and never folds.
const fold = inject('pageBlockFold', null)

const savedBlockID = computed(() => {
  const { blockID } = props.block
  return blockID && blockID !== NoID ? blockID : undefined
})

const canCollapse = computed(() => !!props.block.meta?.collapsible && !fold?.editable.value)

// Where the viewer's choice is kept: only for a saved block on a saved page.
const foldPageID = computed(() => {
  const pageID = fold?.pageID?.value
  return savedBlockID.value && pageID && pageID !== NoID ? pageID : undefined
})

const collapsed = ref(false)

function initialCollapsed() {
  if (!canCollapse.value) return false
  const stored = foldPageID.value ? readFolded(foldPageID.value, savedBlockID.value) : undefined
  return stored ?? !!props.block.meta?.startCollapsed
}

collapsed.value = initialCollapsed()
watch(canCollapse, () => {
  collapsed.value = initialCollapsed()
})

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  if (foldPageID.value) writeFolded(foldPageID.value, savedBlockID.value, collapsed.value)
}

const cardRef = ref(null)

// Tells the grid how many rows the block keeps: its header's, folded.
function reportFold() {
  if (!fold) return
  if (!collapsed.value) {
    fold.set(props.block, 0)
    return
  }
  nextTick(() => {
    const el = cardRef.value?.$el
    if (collapsed.value && el) fold.set(props.block, foldedRows(el.offsetHeight))
  })
}

watch(collapsed, reportFold)
onMounted(() => {
  if (collapsed.value) reportFold()
})

const showHeaderActions = computed(() => {
  return props.block.options?.showRefresh || showMagnifyButton.value || canCollapse.value
})

// The block root's custom-CSS hooks. The author's ID from the configurator,
// falling back to the block's own ID — which an unsaved block does not have, and
// several NoID blocks in the builder would all answer to the same id.
const elementID = computed(() => props.block.meta?.customID || savedBlockID.value)

const cardPt = computed(() => ({
  root: {
    class: [
      // Reach every block, or every block of one kind, without the author
      // naming each one. `page-block` rather than Corteza's `block`, which
      // here is a tailwind utility and would lay the card out as display:block.
      'page-block',
      props.block.kind,
      isPlain.value ? 'bg-transparent shadow-none' : '',
      hasBorder.value ? 'border border-surface' : '',
      props.block.meta?.customCSSClass,
    ],
  },
  body: { class: 'p-0 flex-1 flex flex-col overflow-hidden gap-0' },
  caption: {
    class: [
      'pl-3 py-2 pr-2 gap-1',
      collapsed.value ? '' : 'border-b border-surface',
      headerTextClass.value,
    ],
  },
  // Folded content stays mounted, so the block keeps what it loaded.
  content: { class: ['p-0 flex-1 flex flex-col overflow-hidden', collapsed.value ? 'hidden' : ''] },
}))

const refreshRate = computed(() => props.block.options?.refreshRate || 0)
let interval = null

watch(
  refreshRate,
  rate => {
    if (interval) clearInterval(interval)
    if (rate > 0) {
      interval = setInterval(() => {
        emit('refreshBlock')
      }, rate * 1000)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (interval) clearInterval(interval)
  if (collapsed.value) fold?.set(props.block, 0)
})
</script>

<style scoped>
.magnify-dialog :deep(.p-dialog-content) {
  min-height: 60vh;
}
</style>
