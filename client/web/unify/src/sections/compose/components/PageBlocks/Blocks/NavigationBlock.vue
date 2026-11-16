<template>
  <PageBlock :block="block" :record="record">
    <CEmptyState v-if="!navigationItems.length" bare class="h-full justify-center">
      {{ $t('block.navigation.noNavigationItems') }}
    </CEmptyState>

    <div
      v-else
      ref="container"
      class="h-full w-full py-2"
      :class="collapsed ? 'overflow-hidden' : 'overflow-auto'"
    >
      <div v-if="collapsed" class="flex h-full items-center px-2">
        <Button
          text
          icon="pi pi-bars"
          :label="currentItem ? itemLabel(currentItem) : undefined"
          :aria-label="$t('block.navigation.openMenu')"
          aria-haspopup="true"
          data-test-id="button-navigation-menu"
          class="!justify-start !text-start whitespace-normal break-words"
          @click="toggleOverflowMenu"
        />
      </div>

      <!-- Stays laid out while collapsed so its items can be measured -->
      <div
        ref="row"
        class="flex"
        :class="[navContainerClass, collapsed ? 'invisible h-0' : 'h-full']"
      >
        <template v-for="(navItem, index) in navigationItems" :key="`nav-${index}`">
          <!-- Dropdown type -->
          <template v-if="navItem.type === 'dropdown' || isComposeDropdownPage(navItem)">
            <div
              v-show="!hiddenItems.includes(index)"
              :data-nav-index="index"
              class="relative flex items-center"
              :class="itemClass(navItem)"
              :style="itemStyle(navItem)"
            >
              <!-- The trigger takes its size, weight and colour from the item
                   around it, so a dropdown reads as one of the links rather
                   than as a button that wandered into the row. -->
              <Button
                :label="displayDropdownText(navItem)"
                text
                icon="pi pi-chevron-down"
                icon-pos="right"
                class="!p-0 !font-normal !text-inherit"
                :style="{ color: navItem.options?.textColor, fontSize: 'inherit' }"
                @click="toggleDropdown(index, $event)"
              />
              <Menu
                :ref="el => setMenuRef(index, el)"
                :model="getDropdownItems(navItem)"
                :popup="true"
                @show="alignDropdown(index, navItem)"
              />
            </div>
          </template>

          <!-- Regular link -->
          <template v-else>
            <router-link
              v-if="getRouterLink(navItem)"
              v-show="!hiddenItems.includes(index)"
              :data-nav-index="index"
              :to="getRouterLink(navItem)"
              :target="selectTargetOption(navItem.options?.item?.target)"
              class="nav-link-item flex items-center justify-center no-underline"
              :class="[
                itemClass(navItem),
                { 'opacity-50 pointer-events-none': !navItem.options?.enabled },
              ]"
              :style="itemStyle(navItem)"
            >
              {{ navItem.options?.item?.label || '' }}
            </router-link>
            <a
              v-else-if="getHrefLink(navItem)"
              v-show="!hiddenItems.includes(index)"
              :data-nav-index="index"
              :href="getHrefLink(navItem)"
              :target="selectTargetOption(navItem.options?.item?.target)"
              class="nav-link-item flex items-center justify-center no-underline text-color"
              :class="[
                itemClass(navItem),
                { 'opacity-50 pointer-events-none': !navItem.options?.enabled },
              ]"
              :style="itemStyle(navItem)"
            >
              {{ navItem.options?.item?.label || '' }}
            </a>
            <!-- Text section: non-clickable label -->
            <span
              v-else-if="navItem.type === 'text-section'"
              v-show="!hiddenItems.includes(index)"
              :data-nav-index="index"
              class="flex items-center text-sm"
              :class="[paddingClass, oneLineClass]"
              :style="itemStyle(navItem)"
            >
              {{ navItem.options?.item?.label || '' }}
            </span>
          </template>
        </template>

        <div v-if="hiddenItems.length" class="flex shrink-0 items-center" :class="paddingClass">
          <Button
            :label="$t('block.navigation.more', { count: hiddenItems.length })"
            text
            icon="pi pi-chevron-down"
            icon-pos="right"
            aria-haspopup="true"
            data-test-id="button-navigation-more"
            class="!p-0 !font-normal !text-inherit whitespace-nowrap"
            :style="{ fontSize: 'inherit' }"
            @click="toggleOverflowMenu"
          />
        </div>
      </div>

      <Menu
        v-if="collapsed || hiddenItems.length"
        ref="overflowMenu"
        :model="overflowModel"
        data-test-id="navigation-overflow-menu"
        :popup="true"
      />
    </div>
  </PageBlock>
</template>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NoID } from '@planetcrust/human-js'
import { components, usePageStore } from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'
import { evaluatePrefilter } from '../../../lib/record-filter'
import { SMALL_SCREEN_QUERY, itemsThatFit } from './navigationOverflow'

const { CEmptyState } = components

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $Auth = inject('$Auth', {})
const route = useRoute()
const router = useRouter()
const pageStore = usePageStore()
const menuRefs = ref({})

const options = computed(() => props.block.options || {})
const navigationItems = computed(() => options.value.navigationItems || [])
const display = computed(() => options.value.display || {})

const appearance = computed(() => display.value.appearance || '')
const isSmall = computed(() => appearance.value === 'small')

// Small is a tighter version of the same row, not a third shape.
const paddingClass = computed(() => (isSmall.value ? 'px-2 py-1 text-xs' : 'px-3 py-2'))

// On a small screen the row stays on one line and what does not fit goes under
// More, so its items keep their width instead of wrapping their labels.
const isSmallScreen = ref(false)
const oneLineClass = computed(() => (isSmallScreen.value ? 'shrink-0 whitespace-nowrap' : ''))

const navContainerClass = computed(() => {
  const classes = ['gap-1', isSmallScreen.value ? 'flex-nowrap' : 'flex-wrap']
  const { alignment, justify } = display.value

  if (justify === 'justify') classes.push('justify-around')
  else if (alignment === 'right') classes.push('justify-end')
  else if (alignment === 'left') classes.push('justify-start')
  else classes.push('justify-center')

  // Tabs are full-height so each one's underline meets the row's rule; the
  // other appearances centre their items in the block instead.
  if (appearance.value === 'tabs') classes.push('items-stretch', 'border-b', 'border-surface')
  else classes.push('items-center')

  return classes
})

// The appearance decoration for one item, active state included. Author-set
// colours are inline styles, so they still win over whatever this returns.
function itemClass(navItem) {
  const classes = [paddingClass.value, oneLineClass.value]
  const active = isActiveItem(navItem)

  if (appearance.value === 'tabs') {
    classes.push('-mb-px', 'border-b-2', 'hover:text-primary')
    classes.push(active ? 'border-primary text-primary' : 'border-transparent')
  } else if (appearance.value === 'pills') {
    classes.push('rounded-full')
    classes.push(active ? 'bg-primary text-primary-contrast' : 'hover:bg-emphasis')
  } else {
    classes.push('hover:underline')
    if (active) classes.push('text-primary')
  }

  return classes
}

// Only a compose item can be the page you are on — a URL leaves the app and a
// text section is not a destination. A sub-pages item also answers for its
// children, so the strip stays lit while you are inside one.
function isActiveItem(navItem) {
  if (navItem.type !== 'compose') return false

  const pageID = navItem.options?.item?.pageID
  const current = route.params?.pageID
  if (!pageID || !current) return false
  if (pageID === current) return true

  return isComposeDropdownPage(navItem) && subPages(pageID).some(p => p.pageID === current)
}

const container = ref(null)
const row = ref(null)
const overflowMenu = ref(null)

// Items folded under More; with collapsed, every item is in the menu instead
const hiddenItems = ref([])
const collapsed = ref(false)

const currentIndex = computed(() => navigationItems.value.findIndex(isActiveItem))
const currentItem = computed(() => navigationItems.value[currentIndex.value])

function itemLabel(navItem) {
  if (navItem.type === 'dropdown' || isComposeDropdownPage(navItem))
    return displayDropdownText(navItem)
  return navItem.options?.item?.label || ''
}

const overflowModel = computed(() =>
  navigationItems.value
    .filter((_, index) => collapsed.value || hiddenItems.value.includes(index))
    .map(overflowEntry),
)

// One item as the overflow menu shows it. A dropdown becomes a titled group,
// and a text section a title with nothing under it.
function overflowEntry(navItem) {
  const item = navItem.options?.item || {}
  const disabled = navItem.options?.enabled === false

  if (navItem.type === 'dropdown' || isComposeDropdownPage(navItem)) {
    return { label: displayDropdownText(navItem), items: getDropdownItems(navItem) }
  }

  if (navItem.type === 'text-section') return { label: item.label || '', items: [] }

  const entry = {
    label: item.label || '',
    disabled,
    class: isActiveItem(navItem) ? 'font-semibold text-primary' : undefined,
  }

  if (navItem.type === 'compose') {
    return { ...entry, ...composeEntry(item.pageID, item.pageLayoutID, item.target) }
  }

  return { ...entry, url: getHrefLink(navItem), target: selectTargetOption(item.target) }
}

function toggleOverflowMenu(event) {
  overflowMenu.value?.toggle(event)
}

let moreWidth = 0
let fitting = false
let refit = false

async function fitRow() {
  if (fitting) {
    refit = true
    return
  }

  fitting = true
  try {
    await layoutRow()
  } finally {
    fitting = false
  }

  if (refit) {
    refit = false
    fitRow()
  }
}

// Keeps the items that fit on one line, the current page among them. The
// widths are summed rather than read off scrollWidth: a centred row overflows
// on both sides, and scrollWidth does not count the left one.
async function layoutRow() {
  const el = row.value
  if (!el || !isSmallScreen.value) {
    collapsed.value = false
    hiddenItems.value = []
    return
  }

  if (hiddenItems.value.length) {
    hiddenItems.value = []
    await nextTick()
  }

  const gap = parseFloat(getComputedStyle(el).columnGap) || 0
  const room = el.clientWidth
  const shownWidth = () => {
    const widths = [...el.children].map(child => child.offsetWidth).filter(Boolean)
    return widths.reduce((sum, width) => sum + width, 0) + gap * Math.max(widths.length - 1, 0)
  }

  if (shownWidth() <= room) {
    collapsed.value = false
    return
  }

  const widths = navigationItems.value.map(() => 0)
  el.querySelectorAll('[data-nav-index]').forEach(item => {
    widths[Number(item.dataset.navIndex)] = item.offsetWidth
  })

  const current = currentIndex.value
  const shown = itemsThatFit(widths, room - (moreWidth ? moreWidth + gap : 0), current, gap)
  if (!shown) {
    collapsed.value = true
    return
  }

  collapsed.value = false
  hiddenItems.value = widths.map((_, index) => index).filter(index => !shown.includes(index))
  await nextTick()

  // More can be wider than the room kept for it
  while (shownWidth() > room && shown.length > 1) {
    const last = Math.max(...shown.filter(index => index !== current))
    shown.splice(shown.indexOf(last), 1)
    hiddenItems.value = [...hiddenItems.value, last].sort((a, b) => a - b)
    await nextTick()
  }

  moreWidth =
    el.querySelector('[data-test-id="button-navigation-more"]')?.parentElement.offsetWidth || 0

  if (shownWidth() > room) {
    hiddenItems.value = []
    collapsed.value = true
  }
}

let screenQuery = null
let rowObserver = null

function onScreenChange({ matches }) {
  isSmallScreen.value = matches
}

onMounted(() => {
  screenQuery = window.matchMedia?.(SMALL_SCREEN_QUERY) || null
  isSmallScreen.value = !!screenQuery?.matches
  screenQuery?.addEventListener('change', onScreenChange)

  if (typeof ResizeObserver !== 'undefined') rowObserver = new ResizeObserver(() => fitRow())
  if (container.value) rowObserver?.observe(container.value)
  nextTick(fitRow)
})

onBeforeUnmount(() => {
  screenQuery?.removeEventListener('change', onScreenChange)
  rowObserver?.disconnect()
})

watch(container, (el, old) => {
  if (old) rowObserver?.unobserve(old)
  if (el) rowObserver?.observe(el)
})

watch([isSmallScreen, currentIndex, navigationItems], () => nextTick(fitRow), { deep: true })

function setMenuRef(index, el) {
  menuRefs.value[index] = el
}

function toggleDropdown(index, event) {
  menuRefs.value[index]?.toggle(event)
}

// Opens a dropdown on the side of its trigger the author picked; below is
// where the menu opens by itself.
function alignDropdown(index, navItem) {
  const align = navItem.options?.item?.align
  const menu = menuRefs.value[index]
  const el = menu?.container
  const target = menu?.target
  if (!el || !target || !['top', 'left', 'right'].includes(align)) return

  const rect = target.getBoundingClientRect()
  const top = window.scrollY + rect.top
  const left = window.scrollX + rect.left

  if (align === 'top') {
    el.style.top = `${top - el.offsetHeight}px`
    el.style.left = `${left}px`
  } else if (align === 'left') {
    el.style.top = `${top}px`
    el.style.left = `${left - el.offsetWidth}px`
  } else {
    el.style.top = `${top}px`
    el.style.left = `${window.scrollX + rect.right}px`
  }
}

// A sub-pages item only becomes a dropdown once there is something to drop:
// the flag can outlive the children it was set for, and a menu that opens on
// nothing is worse than the plain link it replaced.
function isComposeDropdownPage(navItem) {
  if (navItem.type !== 'compose' || !navItem.options?.item?.displaySubPages) return false
  return subPages(navItem.options?.item?.pageID).length > 0
}

function displayDropdownText(navItem) {
  const item = navItem.options?.item || {}
  if (navItem.type === 'dropdown') return item.dropdown?.label || ''
  if (item.label) return item.label
  return isComposeDropdownPage(navItem) ? pageStore.getByID?.(item.pageID)?.title || '' : ''
}

// The pages nested under a compose page. Record pages are excluded: they need
// a record to show, so they are not somewhere a menu entry can send you.
function subPages(pageID) {
  return (pageStore.set || []).filter(p => p.selfID === pageID && p.moduleID === NoID)
}

function getDropdownItems(navItem) {
  // An entry is a link the menu draws as an anchor, so the browser opens it
  // where its target says; a delimiter draws a rule below it.
  if (navItem.type === 'dropdown') {
    return (navItem.options?.item?.dropdown?.items || []).flatMap(item => {
      const entry = {
        label: item.label,
        url: evaluateUrl(item.url),
        target: selectTargetOption(item.target),
      }
      return item.delimiter ? [entry, { separator: true }] : [entry]
    })
  }

  if (!isComposeDropdownPage(navItem)) return []

  // A sub-pages menu leads with the page it was configured for, so the item
  // still reaches its own destination once it has become a dropdown. Every
  // entry opens where the item's target says.
  const item = navItem.options?.item || {}

  return [
    {
      label: displayDropdownText(navItem),
      ...composeEntry(item.pageID, item.pageLayoutID, item.target),
    },
    { separator: true },
    ...subPages(item.pageID).map(child => ({
      label: child.title || child.handle || child.pageID,
      ...composeEntry(child.pageID, undefined, item.target),
    })),
  ]
}

// How a menu entry reaches a compose page: in this tab through the router, in
// a new one as a link.
function composeEntry(pageID, pageLayoutID, target) {
  if (selectTargetOption(target) === '_blank') {
    const to = composeRoute(pageID, pageLayoutID)
    return { url: to ? router.resolve(to).href : undefined, target: '_blank' }
  }
  return { command: () => goToPage(pageID, pageLayoutID) }
}

function goToPage(pageID, pageLayoutID) {
  const to = composeRoute(pageID, pageLayoutID)
  if (to) router.push(to)
}

// A URL that isn't a valid template (or uses record vars without a record) keeps working unchanged.
function evaluateUrl(url) {
  if (!url) return url

  const record = props.record
  if (!record && (url.includes('${record') || url.includes('${ownerID}'))) {
    return url
  }

  try {
    const user = $Auth?.user || {}
    return evaluatePrefilter(url, {
      record,
      user,
      recordID: record?.recordID || '0',
      ownerID: record?.ownedBy || '0',
      userID: user?.userID || '0',
    })
  } catch {
    return url
  }
}

function selectTargetOption(target) {
  switch (target) {
    case 'sameTab':
      return '_self'
    case 'newTab':
      return '_blank'
    default:
      return '_self'
  }
}

function itemStyle(navItem) {
  const style = {}
  const { textColor, backgroundColor } = navItem.options || {}
  if (textColor) style.color = textColor
  if (backgroundColor) style.backgroundColor = backgroundColor
  return style
}

// Where a compose page is reached. The namespace slug is not passed: it is the
// one the strip is already rendering in, and the router keeps it.
function composeRoute(pageID, pageLayoutID) {
  if (!pageID) return null

  const query = pageLayoutID ? { layoutID: pageLayoutID } : {}
  const page = pageStore.getByID?.(pageID)

  // A record page draws one record. Reached from a navigation item there is
  // none yet, so it opens on a blank one — the route records are created at.
  if (page?.moduleID && page.moduleID !== NoID) {
    return { name: 'page.record', params: { pageID, recordID: NoID }, query }
  }

  return { name: 'page', params: { pageID }, query }
}

function getRouterLink(navItem) {
  if (['dropdown', 'text-section'].includes(navItem.type) || isComposeDropdownPage(navItem))
    return null

  if (navItem.type === 'compose') {
    return composeRoute(navItem.options?.item?.pageID, navItem.options?.item?.pageLayoutID)
  }

  return null
}

function getHrefLink(navItem) {
  if (['dropdown', 'text-section'].includes(navItem.type) || isComposeDropdownPage(navItem))
    return null
  return navItem.type === 'url' ? evaluateUrl(navItem.options?.item?.url) : null
}
</script>
