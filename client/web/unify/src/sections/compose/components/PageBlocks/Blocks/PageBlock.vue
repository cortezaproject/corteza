<template>
  <section
    :id="elementID"
    ref="cardRef"
    class="page-block flex flex-col min-w-0 overflow-hidden rounded-xl border"
    :class="rootClass"
    :aria-labelledby="showHeader ? titleID : undefined"
    :data-appearance="appearance"
  >
    <header
      v-if="showHeader"
      class="flex items-start gap-3 ps-4 pe-2 py-2.5"
      :class="collapsed ? '' : 'border-b border-surface'"
      data-block-part="header"
    >
      <CIconTile
        v-if="tileIcon"
        :icon="tileIcon"
        :hue="tileHue"
        tile="soft"
        size="sm"
        data-block-part="icon"
      />
      <div class="flex-1 min-w-0 self-center">
        <h2
          :id="titleID"
          class="text-base font-semibold leading-tight whitespace-normal break-words"
          :class="headerTextClass || 'text-color'"
          data-block-part="title"
        >
          <slot name="title">{{ blockTitle }}</slot>
        </h2>
        <p
          v-if="$slots.subtitle || block.description"
          class="text-description mt-0.5"
          data-block-part="description"
        >
          <slot name="subtitle">{{ blockDescription }}</slot>
        </p>
      </div>

      <div v-if="showHeaderActions" class="flex items-center gap-1 ms-auto shrink-0">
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
    </header>

    <!-- Folded content stays mounted, so the block keeps what it loaded. -->
    <div
      class="flex-1 flex flex-col min-h-0 overflow-hidden"
      :class="{ hidden: collapsed }"
      data-block-part="body"
    >
      <slot />
    </div>
    <div v-if="$slots.footer && !collapsed" data-block-part="footer">
      <slot name="footer" />
    </div>
  </section>

  <!-- Magnify dialog -->
  <CDialog
    v-if="showMagnifyButton"
    size="full"
    v-model:visible="magnified"
    class="magnify-dialog"
    :style="magnifyStyle"
    :pt="{
      content: { class: 'flex-1 flex flex-col overflow-hidden p-0' },
      header: { class: 'ps-3 py-2 pe-2 border-b border-surface gap-1' },
      headerActions: { class: 'ms-auto' },
    }"
  >
    <template #header>
      <div class="flex items-center gap-3 flex-1 min-w-0 pe-2">
        <CIconTile v-if="tileIcon" :icon="tileIcon" :hue="tileHue" tile="soft" size="sm" />
        <span class="text-base font-semibold whitespace-normal break-words min-w-0">
          {{ blockTitle }}
        </span>
        <Button
          v-if="block.options?.showRefresh"
          v-tooltip.bottom="$t('block.general.label.refresh')"
          icon="pi pi-refresh"
          text
          severity="secondary"
          size="small"
          class="p-1 border-0 ms-auto"
          @click="$emit('refreshBlock', { manual: true })"
        />
      </div>
    </template>

    <div class="flex flex-col flex-1 overflow-hidden h-full">
      <!-- Block content (toolbar + body, as in the card's body) -->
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
import {
  computed,
  inject,
  nextTick,
  ref,
  useId,
  useSlots,
  watch,
  onBeforeUnmount,
  onMounted,
} from 'vue'
import { NoID } from '@planetcrust/human-js'
import { components, isHue } from '@planetcrust/human-vue'
import { interpolateDisplayString } from '../../../lib/record-filter'
import { foldedRows, readFolded, writeFolded } from '../fold'

defineOptions({ inheritAttrs: false })

const { CIconTile } = components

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

// The card's look, from `style.wrap.kind`; a kind it does not know is a card.
const APPEARANCES = {
  card: 'bg-surface border-surface',
  borderless: 'bg-surface border-transparent',
  outline: 'bg-transparent border-surface',
  plain: 'bg-transparent border-transparent',
}

const appearance = computed(() => {
  const kind = props.block.style?.wrap?.kind
  return kind in APPEARANCES ? kind : 'card'
})

// The header's tile: the block's own icon, in its colour or muted without one.
const tileIcon = computed(() => props.block.meta?.icon || '')
const tileHue = computed(() => (isHue(props.block.meta?.color) ? props.block.meta.color : 'gray'))

const titleID = `${useId()}-title`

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

const showHeader = computed(() => {
  return !!($slots.title || props.block.title || tileIcon.value || showHeaderActions.value)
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
    const el = cardRef.value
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

// The root's classes: `page-block` and the kind reach every block, or every
// block of one kind, without the author naming each one (`page-block` rather
// than Corteza's `block`, which here is a tailwind utility).
const rootClass = computed(() => [
  props.block.kind,
  APPEARANCES[appearance.value],
  collapsed.value ? 'h-auto' : 'h-full',
  props.block.meta?.customCSSClass,
])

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
