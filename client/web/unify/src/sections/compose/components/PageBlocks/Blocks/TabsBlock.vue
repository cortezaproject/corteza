<template>
  <PageBlock :block="block" :record="record">
    <CEmptyState v-if="!tabbedBlocks.length" bare class="h-full justify-center">
      {{ $t('block.tabs.noTabs') }}
    </CEmptyState>

    <Tabs
      v-else
      :key="tabsRemountKey"
      :value="activeTab"
      :orientation="tabStyle.orientation"
      :show-navigators="tabStyle.orientation !== 'vertical'"
      class="h-full tabs-block flex"
      :class="tabsClasses"
      @update:value="onTabChange"
    >
      <TabList :class="tabListClasses" :pt="tabListPt">
        <Tab
          v-for="(tab, index) in tabbedBlocks"
          :key="`tab-header-${index}`"
          :value="index"
          :class="tabClasses"
        >
          <span class="inline-flex items-center gap-2">
            <span>{{ tab.title || `${$t('block.tabs.tab')} ${index + 1}` }}</span>
            <i
              v-if="inEditMode"
              role="button"
              tabindex="0"
              class="pi pi-ellipsis-v text-sm cursor-pointer rounded p-1 -my-1 hover:bg-emphasis"
              @click.stop="openTabMenu($event, index)"
              @mousedown.stop
              @pointerdown.stop
              @keydown.enter.stop.prevent="openTabMenu($event, index)"
              @keydown.space.stop.prevent="openTabMenu($event, index)"
            />
          </span>
        </Tab>
      </TabList>

      <Menu v-if="inEditMode" ref="tabMenuRef" :model="tabMenuItems" popup>
        <template #item="{ item, props: itemProps }">
          <a v-ripple v-bind="itemProps.action" :class="item.class">
            <span :class="item.icon" />
            <span class="ms-2">{{ item.label }}</span>
          </a>
        </template>
      </Menu>

      <TabPanels :class="tabPanelsClasses">
        <TabPanel
          v-for="(tab, index) in tabbedBlocks"
          :key="`tab-panel-${index}`"
          :value="index"
          class="h-full p-0"
        >
          <div v-if="tab.block && shouldRenderTab(tab, index)" class="h-full">
            <ErrorBoundary v-if="resolveBlock(tab.block.kind)" scope="block" :reset-on="tab.block">
              <component
                :is="resolveBlock(tab.block.kind)"
                :block="tab.block"
                :blocks="blocks"
                :namespace="namespace"
                :page="page"
                :record="record"
              />
            </ErrorBoundary>
            <UnsupportedBlock v-else :kind="tab.block.kind" :empty="$t('block.tabs.noBlock')" />
          </div>
          <CEmptyState v-else bare class="h-full justify-center">
            {{ $t('block.tabs.noBlock') }}
          </CEmptyState>
        </TabPanel>
      </TabPanels>
    </Tabs>
  </PageBlock>
</template>

<script setup>
import { computed, ref, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import ErrorBoundary from '@/components/ErrorBoundary.vue'
import PageBlock from './PageBlock.vue'
import { resolveBlock } from '../registry'
import UnsupportedBlock from './UnsupportedBlock.vue'
import { interpolateDisplayString } from '../../../lib/record-filter'
import { useBlockPreview } from '../preview'

const { CEmptyState } = components

const { t } = useI18n()

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
  // All blocks on the page (needed to resolve tabbed block references)
  blocks: { type: Array, default: () => [] },
})

const $Auth = inject('$Auth', {})
const pageBuilder = inject('$pageBuilder', null)
// The builder's canvas edits tabs; its preview shows them as the page does.
const inPreview = useBlockPreview()
const inEditMode = computed(() => !!pageBuilder && !inPreview)

const tabMenuRef = ref(null)
const activeMenuIndex = ref(-1)

const activeTab = ref(0)
const visitedTabs = ref({ 0: true })

const tabStyle = computed(() => ({
  appearance: 'tabs',
  alignment: 'left',
  justify: 'none',
  orientation: 'horizontal',
  position: 'start',
  ...(props.block.options?.style || {}),
}))

const tabsClasses = computed(() => [
  {
    'tabs-block--vertical': tabStyle.value.orientation === 'vertical',
    'tabs-block--vertical-end':
      tabStyle.value.orientation === 'vertical' && tabStyle.value.position === 'end',
    'tabs-block--end':
      tabStyle.value.orientation !== 'vertical' && tabStyle.value.position === 'end',
    'tabs-block--pills': tabStyle.value.appearance === 'pills',
    'tabs-block--small': tabStyle.value.appearance === 'small',
  },
  tabStyle.value.orientation === 'vertical'
    ? tabStyle.value.position === 'end'
      ? 'flex-row-reverse'
      : 'flex-row'
    : tabStyle.value.position === 'end'
      ? 'flex-col-reverse'
      : 'flex-col',
])

const tabListClasses = computed(() => [
  'flex flex-nowrap',
  tabStyle.value.orientation === 'vertical'
    ? [
        'w-56 min-w-56',
        tabStyle.value.justify === 'justify'
          ? 'h-full overflow-hidden'
          : 'overflow-x-hidden overflow-y-auto',
      ]
    : 'overflow-x-auto',
  {
    'tabs-block__list--justify': tabStyle.value.justify === 'justify',
    'tabs-block__list--left':
      tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'left',
    'tabs-block__list--center':
      tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'center',
    'tabs-block__list--right':
      tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'right',
  },
])

const tabListPt = computed(() => ({
  root: {
    class:
      tabStyle.value.orientation === 'vertical'
        ? tabStyle.value.justify === 'justify'
          ? 'block h-full'
          : 'block'
        : undefined,
  },
  content: {
    class:
      tabStyle.value.orientation === 'vertical'
        ? tabStyle.value.justify === 'justify'
          ? 'h-full overflow-hidden'
          : 'overflow-x-hidden overflow-y-auto'
        : 'overflow-x-auto overflow-y-hidden',
  },
  tabList: {
    style: {
      borderWidth:
        tabStyle.value.orientation === 'vertical'
          ? tabStyle.value.position === 'end'
            ? '0 0 0 1px'
            : '0 1px 0 0'
          : tabStyle.value.position === 'end'
            ? '1px 0 0 0'
            : '0 0 1px 0',
    },
    class: [
      'flex w-full flex-nowrap border-solid border-surface',
      tabStyle.value.orientation === 'vertical'
        ? ['!flex-col !items-stretch', tabStyle.value.justify === 'justify' ? 'h-full' : undefined]
        : 'flex-row',
      {
        'justify-start':
          tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'left',
        'justify-center':
          tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'center',
        'justify-end': tabStyle.value.justify !== 'justify' && tabStyle.value.alignment === 'right',
      },
    ],
  },
  activeBar: {
    class:
      tabStyle.value.appearance === 'pills' || tabStyle.value.orientation === 'vertical'
        ? 'hidden'
        : undefined,
  },
}))

// The tab list draws the one rule under the row; a tab has no border of its own.
const tabClasses = computed(() => [
  'border-0 whitespace-nowrap',
  {
    'flex-1': tabStyle.value.justify === 'justify',
    'text-sm px-3 py-2': tabStyle.value.appearance === 'small',
  },
])

const tabPanelsClasses = computed(() => 'h-full flex-1 overflow-hidden !p-0')

// Force <Tabs> to remount when layout-affecting style settings change so
// PrimeVue's activeBar (which caches the active tab's measured width on
// mount) recomputes its position/size for the new tab widths.
const tabsRemountKey = computed(() =>
  [
    tabStyle.value.justify,
    tabStyle.value.orientation,
    tabStyle.value.position,
    tabStyle.value.appearance,
    tabStyle.value.alignment,
  ].join('|'),
)

const tabbedBlocks = computed(() => {
  const tabs = props.block.options?.tabs || []
  const ctx = { record: props.record, user: $Auth?.user || {} }

  return tabs.reduce((acc, { blockID, title, lazy = true }) => {
    let block = null

    if (blockID) {
      block = props.blocks.find(b => {
        const bid = b.blockID && b.blockID !== '0' ? b.blockID : b.meta?.tempID
        return bid === blockID
      })
    }

    // A tab whose block is not on the page, hidden by its visibility among
    // others, is no tab to the viewer; the builder keeps it so it can be fixed.
    if (!block && (blockID ? !inEditMode.value : !title)) return acc

    // Tab labels are author-typed templates, like block titles; an unlabelled
    // tab is named by its block.
    const label =
      interpolateDisplayString(title, ctx) ||
      (block && (interpolateDisplayString(block.title, ctx) || block.kind)) ||
      ''

    acc.push({ block: block ? asTabbed(block) : null, title: label, lazy })
    return acc
  }, [])
})

// A tabbed block draws inside the tab, so without a card or border of its own.
const tabbedCopies = new WeakMap()
function asTabbed(block) {
  let copy = tabbedCopies.get(block)
  if (!copy) {
    copy = Object.assign(Object.create(Object.getPrototypeOf(block)), block, {
      style: {
        ...block.style,
        wrap: { ...block.style?.wrap, kind: 'plain' },
        border: { ...block.style?.border, enabled: false },
      },
    })
    tabbedCopies.set(block, copy)
  }
  return copy
}

function onTabChange(index) {
  activeTab.value = index
  visitedTabs.value[index] = true
}

function shouldRenderTab(tab, index) {
  if (!tab.lazy) return true
  return !!visitedTabs.value[index]
}

function getTabsBlockID() {
  const b = props.block
  return b.blockID && b.blockID !== '0' ? b.blockID : b.meta?.tempID || ''
}

function getInnerBlockID(tab) {
  const b = tab?.block
  if (!b) return null
  return b.blockID && b.blockID !== '0' ? b.blockID : b.meta?.tempID || null
}

function openTabMenu(event, index) {
  activeMenuIndex.value = index
  tabMenuRef.value?.show(event)
}

const tabMenuItems = computed(() => {
  const i = activeMenuIndex.value
  const tab = tabbedBlocks.value[i]
  const tabsBlockID = getTabsBlockID()
  const innerBlockID = getInnerBlockID(tab)

  return [
    {
      label: t('block.tabs.menu.edit'),
      icon: 'pi pi-pencil',
      disabled: !innerBlockID,
      command: () => {
        if (innerBlockID) pageBuilder?.editTabbedBlock(innerBlockID)
      },
    },
    {
      label: t('block.tabs.menu.clone'),
      icon: 'pi pi-copy',
      disabled: !innerBlockID,
      command: () => pageBuilder?.cloneTabbedBlock(tabsBlockID, i),
    },
    { separator: true },
    {
      label: t('block.tabs.menu.remove'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => pageBuilder?.removeTabEntry(tabsBlockID, i),
    },
  ]
})
</script>

<style scoped>
.tabs-block :deep(.p-tabpanel) {
  height: 100%;
}

/* Tabs under the content: the bar lies on the rule above them. */
.tabs-block--end :deep(.p-tablist-active-bar) {
  inset-block: -1px auto;
}

/* Vertical: a column of left-aligned labels, the active one marked by a bar
   beside it, the rule between tabs and content as tall as the block. */
.tabs-block--vertical :deep(.p-tablist-content) {
  height: 100%;
}

.tabs-block--vertical :deep(.p-tablist-tab-list) {
  flex-direction: column;
  align-items: stretch;
  gap: 0.125rem;
  min-height: 100%;
  padding: 0.5rem 0;
}

.tabs-block--vertical :deep(.p-tab) {
  width: 100%;
  margin: 0;
  text-align: start;
  border-inline-start: 2px solid transparent;
  padding-block: 0.5625rem;
  padding-inline-start: calc(1rem - 2px);
}

.tabs-block--vertical.tabs-block--small :deep(.p-tab) {
  padding-block: 0.5rem;
  padding-inline-start: calc(0.75rem - 2px);
}

.tabs-block--vertical :deep(.p-tab-active) {
  border-inline-start-color: currentColor;
}

/* Pills: every tab a soft pill, the active one in the primary tint. */
.tabs-block--pills :deep(.p-tablist-tab-list) {
  gap: 0.25rem;
  padding: 0.5rem 1rem;
}

.tabs-block--pills :deep(.p-tab) {
  margin: 0;
  border: 0;
  border-radius: var(--p-border-radius-md);
  padding: 0.3125rem 0.75rem;
  font-weight: 500;
}

.tabs-block--pills :deep(.p-tab:not(.p-tab-active):not(.p-disabled):hover) {
  background: var(--p-content-hover-background);
}

.tabs-block--pills :deep(.p-tab-active) {
  background: color-mix(in srgb, var(--p-primary-color) 12%, transparent);
  color: var(--p-primary-700);
  font-weight: 600;
}

.dark .tabs-block--pills :deep(.p-tab-active) {
  background: color-mix(in srgb, var(--p-primary-color) 20%, transparent);
  color: var(--p-primary-300);
}

.tabs-block--pills.tabs-block--vertical :deep(.p-tablist-tab-list) {
  gap: 0.125rem;
  padding: 0.5rem;
}

.tabs-block--pills.tabs-block--vertical :deep(.p-tab) {
  padding: 0.4375rem 0.75rem;
}
</style>
