<template>
  <CDialog
    v-model:visible="showModal"
    :title="labels.label"
    :draggable="false"
    :dismissable-mask="true"
    position="top"
    :style="{ marginTop: '24vh', width: '640px', maxWidth: '95vw' }"
    :pt="{
      mask: { class: 'c-spotlight-layer' },
      header: { class: 'hidden' },
      content: { class: '!p-0 overflow-hidden' },
    }"
    @show="onShown"
  >
    <div
      class="flex flex-col"
      style="max-height: 58vh"
      data-testid="spotlight"
      @focusout="onFocusOut"
    >
      <div class="flex items-center border-b border-surface">
        <i class="pi pi-search text-muted-color ms-4" />
        <InputText
          ref="searchInputRef"
          v-model="query"
          :placeholder="labels.placeholder"
          :maxlength="MAX_QUERY"
          class="flex-1 border-0 shadow-none bg-transparent focus:ring-0 px-3 py-3"
          data-testid="spotlight-input"
          role="combobox"
          aria-autocomplete="list"
          :aria-label="labels.label"
          :aria-expanded="rows.length > 0"
          aria-controls="spotlight-list"
          :aria-activedescendant="activeRow ? `spotlight-row-${activeIndex}` : undefined"
          @keydown="onInputKeydown"
        />
        <ProgressSpinner
          v-if="loading"
          style="width: 1.25rem; height: 1.25rem"
          class="me-3"
          stroke-width="4"
        />
      </div>

      <div
        v-if="showing"
        class="flex flex-wrap gap-1.5 px-3 py-2 border-b border-surface"
        role="group"
        :aria-label="labels.filters"
      >
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          tabindex="-1"
          :aria-pressed="tab.id === activeGroup"
          :data-testid="`spotlight-kind-${tab.id}`"
          class="text-xs px-2.5 py-0.5 rounded-full cursor-pointer"
          :class="[
            tab.id === activeGroup
              ? 'bg-primary text-primary-contrast font-semibold'
              : 'bg-emphasis text-muted-color',
            tab.count === 0 && tab.id !== activeGroup ? 'opacity-50' : '',
          ]"
          @mousedown.prevent
          @click="pickGroup(tab.id)"
        >
          {{ tab.label }}
          <span
            v-if="tab.count !== undefined"
            class="ms-1 opacity-70"
            data-testid="spotlight-count"
          >
            {{ countLabel(tab.count, tab.more) }}
          </span>
        </button>
      </div>

      <div v-if="rows.length || emptyMessage" ref="listRef" class="flex-1 overflow-auto p-2">
        <div v-if="rows.length" id="spotlight-list" role="listbox" :aria-label="labels.label">
          <div
            v-for="section in sections"
            :key="section.id"
            role="group"
            :aria-label="section.title || undefined"
          >
            <div
              v-if="section.title"
              role="presentation"
              class="flex items-center justify-between px-2 pt-2 pb-1 text-xs font-semibold uppercase tracking-wider text-muted-color"
            >
              <span>{{ section.title }}</span>
              <button
                v-if="section.id === 'recent'"
                type="button"
                tabindex="-1"
                class="normal-case tracking-normal font-normal hover:text-color cursor-pointer"
                @mousedown.prevent
                @click="clearRecent"
              >
                {{ labels.clearHistory }}
              </button>
            </div>

            <div
              v-for="row in section.rows"
              :id="`spotlight-row-${row.index}`"
              :key="row.key"
              role="option"
              :aria-selected="row.index === activeIndex"
              :data-active="row.index === activeIndex"
              data-testid="spotlight-row"
              class="flex items-center gap-2.5 px-2 py-1.5 rounded-lg cursor-pointer"
              :class="row.index === activeIndex ? 'bg-emphasis' : ''"
              @mousemove="activeIndex = row.index"
              @click="openRow(row, $event.metaKey || $event.ctrlKey)"
            >
              <img
                v-if="row.image"
                :src="row.image"
                alt=""
                class="flex-none w-8 h-8 rounded-lg object-cover"
              />
              <CIconTile v-else :icon="row.icon" :hue="row.hue" tile="soft" size="sm" />

              <span class="flex-1 min-w-0 whitespace-normal break-words text-body">
                <template v-for="(part, at) in row.parts" :key="at">
                  <b
                    v-if="part.match"
                    class="font-semibold text-color"
                    data-testid="spotlight-match"
                  >
                    {{ part.text }}
                  </b>
                  <template v-else>{{ part.text }}</template>
                </template>
                <small v-if="row.sub" class="block text-caption" data-testid="spotlight-sub">
                  <template v-for="(part, at) in row.subParts" :key="at">
                    <b v-if="part.match" class="font-semibold text-color">{{ part.text }}</b>
                    <template v-else>{{ part.text }}</template>
                  </template>
                </small>
              </span>

              <small
                v-if="row.project"
                class="flex-none max-w-[40%] text-caption text-end whitespace-normal break-words"
                data-testid="spotlight-project"
              >
                {{ row.project }}
              </small>
              <CPill
                v-if="row.disabled"
                tone="attention"
                class="flex-none"
                data-testid="spotlight-disabled"
              >
                {{ labels.disabled }}
              </CPill>
              <CTypeChip v-if="row.chip" :label="row.chip" class="flex-none" />
              <kbd
                v-if="row.index === activeIndex"
                class="flex-none text-xs text-muted-color border border-surface rounded px-1"
              >
                ↵
              </kbd>
            </div>
          </div>
        </div>

        <div
          v-if="emptyMessage"
          class="px-6 py-8 text-center text-description whitespace-normal break-words"
          data-testid="spotlight-empty"
        >
          <strong class="block text-color mb-1">{{ emptyMessage }}</strong>
          {{ emptyHint }}
        </div>
      </div>

      <div class="sr-only" role="status" aria-live="polite" data-testid="spotlight-status">
        {{ announcement }}
      </div>

      <div
        v-if="notice"
        class="px-4 py-2 border-t border-surface text-caption whitespace-normal break-words"
        role="status"
        data-testid="spotlight-notice"
      >
        <i class="pi pi-exclamation-triangle me-1" />
        {{ notice }}
      </div>

      <div
        class="c-spotlight-keys flex flex-wrap gap-x-4 gap-y-1 px-4 py-2 border-t border-surface text-xs text-muted-color"
        data-testid="spotlight-keys"
      >
        <span v-if="showing">
          <kbd>{{ labels.keys.tab }}</kbd>
          {{ labels.hints.kind }}
        </span>
        <span>
          <kbd>↑</kbd>
          <kbd>↓</kbd>
          {{ labels.hints.move }}
        </span>
        <span>
          <kbd>↵</kbd>
          {{ labels.hints.open }}
        </span>
        <span>
          <kbd>{{ IS_MAC ? '⌘' : labels.keys.ctrl }}</kbd>
          <kbd>↵</kbd>
          {{ labels.hints.newTab }}
        </span>
        <span>
          <kbd>{{ labels.keys.esc }}</kbd>
          {{ labels.hints.close }}
        </span>
      </div>
    </div>
  </CDialog>
</template>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import CIconTile from '../card/CIconTile.vue'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import { isHue } from '../../utils/hues'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import {
  SPOTLIGHT_GROUPS,
  SPOTLIGHT_KIND_RESOURCE,
  atLimit,
  countLabel,
  isSpotlightShortcut,
  pageStep,
  groupResults,
  highlightParts,
  itemKey,
  loadRecent,
  matchPlaces,
  saveRecent,
  withRecent,
} from './spotlight'

const MIN_QUERY = 2
const TYPING_PAUSE = 250
const MAX_QUERY = 100
const LIMIT_ALL = 5
const IS_MAC = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform || '')
const LIMIT_GROUP = 25

const props = defineProps({
  // screens the app can open, already narrowed to what the user may reach:
  // { name, to | link | href, icon, hue, keywords, about }
  places: {
    type: Array,
    default: () => [],
  },
  // whether record content can be searched, through the discovery service
  discovery: {
    type: Boolean,
    default: false,
  },
  labels: {
    type: Object,
    default: () => ({
      label: 'Search',
      filters: 'Kinds of result',
      placeholder: 'Search or jump to…',
      recentlyOpened: 'Recently opened',
      disabled: 'Disabled',
      clearHistory: 'Clear',
      all: 'All',
      groups: {
        places: 'Places',
        projects: 'Projects',
        apps: 'Apps & pages',
        modules: 'Modules',
        charts: 'Charts',
        automation: 'Automation',
        people: 'People',
        desk: 'Service desk',
        records: 'Records',
      },
      kinds: {
        place: 'Place',
        application: 'Application',
        project: 'Project',
        policy: 'Policy',
        aiSystem: 'AI system',
        namespace: 'Native app',
        module: 'Module',
        page: 'Page',
        chart: 'Chart',
        workflow: 'Workflow',
        taq: 'TAQ',
        agent: 'Agent',
        chatbot: 'Chatbot',
        user: 'User',
        role: 'Role',
        request: 'Request',
        record: 'Record',
      },
      searchRecords: q => `Search inside records for "${q}"`,
      noResults: q => `Nothing you can open is named "${q}"`,
      noResultsIn: (group, q) => `Nothing under ${group} is named "${q}"`,
      elsewhere: count => `Found under All: ${count}. Press Tab to change the kind.`,
      searching: 'Searching',
      resultCount: count => `Results found: ${count}`,
      noRecords: q => `No record holds "${q}"`,
      recordsUnavailable: 'Record search is unavailable right now',
      unavailable: 'Search is unavailable right now',
      retryHint: 'Press Enter to try again.',
      kindsFailed: kinds => `Could not be searched just now, so results may be missing: ${kinds}`,
      noResultsHint:
        'Names of screens, applications, native apps, projects, modules, pages, charts, automations, agents, chatbots, people, roles, policies, AI systems and requests are searched.',
      keys: {
        tab: 'Tab',
        ctrl: 'Ctrl',
        esc: 'Esc',
      },
      hints: {
        kind: 'next kind',
        move: 'move',
        open: 'open',
        newTab: 'new tab',
        close: 'close',
      },
      notFoundNamespace: 'Namespace not found',
      notFoundPage: 'Page not found',
      recordRedirectError: 'Could not navigate to record',
    }),
  },
})

const $SystemAPI = inject('$SystemAPI')
const $DiscoveryAPI = inject('$DiscoveryAPI', null)
const $ComposeAPI = inject('$ComposeAPI', null)
const $toast = inject('$toast', null)
const $Auth = inject('$Auth', null)
const router = useRouter()

const showModal = ref(false)
const query = ref('')
const activeGroup = ref('all')
const activeIndex = ref(0)
const loading = ref(false)
// the query the list on show answers; it trails what is typed until that
// query's results arrive, so the list changes once, not piece by piece
const shownTerm = ref('')
// server hits of every kind, a few each, and of the chosen filter alone, more
const allHits = ref([])
const groupHits = ref([])
const groupHitsFor = ref('')
const recordHits = ref([])
const recordsSearched = ref('')
// whether the discovery service answered since the dialog opened, and
// whether the last record search failed
const recordsReachable = ref(false)
const recordsFailed = ref(false)
const recordSearch = computed(() => !!props.discovery && recordsReachable.value)
// whether the last search for names failed outright, and the kinds the
// server could not search in one that answered
const searchFailed = ref(false)
const failedKinds = ref([])
// the query every kind's answer on screen is for, and the kinds it could not search
const allAnswered = ref('')
const allFailedKinds = ref([])
const recent = ref([])

const searchInputRef = ref(null)
const listRef = ref(null)

let cancelRequest = null
let cancelRecords = null
let typingTimer = null
let offLogout = null

// Recents are kept in the browser for the signed-in user alone; a tab acting
// as someone else keeps them for the visit only
const recentUser = () => String($Auth?.user?.userID || '')
const recentStore = () => {
  if ($Auth?.impersonation) return null
  try {
    return window.localStorage
  } catch {
    return null
  }
}

const term = computed(() => query.value.trim())
const typing = computed(() => term.value.length >= MIN_QUERY)
const showing = computed(() => shownTerm.value.length >= MIN_QUERY)

const placeItems = computed(() => props.places.map(p => ({ ...p, kind: 'place' })))

const results = computed(() =>
  groupResults(
    [...matchPlaces(placeItems.value, shownTerm.value), ...allHits.value],
    shownTerm.value,
    LIMIT_ALL,
  ),
)

// A filter's own, longer answer for the shown query, once it has come
const narrowedFor = id =>
  groupHitsFor.value === `${id}:${shownTerm.value}` ? groupHits.value : null

const tabs = computed(() => {
  const list = [
    {
      id: 'all',
      label: props.labels.all,
      count: results.value.counts.all,
      more: results.value.more.all,
    },
    ...SPOTLIGHT_GROUPS.map(g => {
      const narrowed = narrowedFor(g.id)?.filter(i => g.kinds.includes(i.kind))
      return {
        id: g.id,
        label: props.labels.groups[g.id],
        count: narrowed ? narrowed.length : results.value.counts[g.id],
        more: narrowed ? atLimit(narrowed, g.kinds, LIMIT_GROUP) : results.value.more[g.id],
      }
    }),
  ]
  if (recordSearch.value) list.push({ id: 'records', label: props.labels.groups.records })
  return list
})

function toRow(item, { chip = false, plain = false } = {}) {
  const kind =
    RESOURCE_KINDS[SPOTLIGHT_KIND_RESOURCE[item.kind]] || RESOURCE_KINDS['console:search']
  const image = imageURL(item)
  const own = item.hue || item.color
  return {
    key: itemKey(item),
    item,
    icon: image ? '' : item.icon || kind.icon,
    image,
    hue: item.icon && isHue(own) ? own : kind.hue,
    parts: plain ? [{ text: item.name, match: false }] : highlightParts(item.name, shownTerm.value),
    sub: item.sub,
    project: item.project || '',
    subParts: highlightParts(item.sub || '', plain ? '' : shownTerm.value),
    disabled: !!item.disabled,
    chip: chip && item.kind !== 'place' ? props.labels.kinds[item.kind] : '',
  }
}

// An image icon's address: a URL as it is, a path under its resource's API
function imageURL(item) {
  const src = item.image
  if (!src) return ''
  if (/^(https?:|data:|blob:)/.test(src)) return src
  const compose = (SPOTLIGHT_KIND_RESOURCE[item.kind] || '').startsWith('compose:')
  return `${(compose ? $ComposeAPI : $SystemAPI)?.baseURL || ''}${src}`
}

const sections = computed(() => {
  let list = []

  if (!showing.value) {
    list = [
      {
        id: 'recent',
        title: props.labels.recentlyOpened,
        rows: recent.value.map(i => toRow(i, { chip: true, plain: true })),
      },
    ]
  } else if (activeGroup.value === 'records') {
    list = [{ id: 'records', rows: recordHits.value.map(i => toRow(i)) }]
  } else if (activeGroup.value === 'all') {
    results.value.sections.forEach(g => {
      list.push({
        id: g.id,
        title: props.labels.groups[g.id],
        rows: g.items.map(i => toRow(i, { chip: true })),
      })
    })
    if (recordSearch.value) {
      list.push({
        id: 'records',
        title: props.labels.groups.records,
        rows: [
          {
            key: 'search-records',
            action: 'records',
            icon: RESOURCE_KINDS['console:search'].icon,
            hue: RESOURCE_KINDS['console:search'].hue,
            parts: [{ text: props.labels.searchRecords(shownTerm.value), match: false }],
          },
        ],
      })
    }
  } else {
    const group = SPOTLIGHT_GROUPS.find(g => g.id === activeGroup.value)
    const items =
      group.id === 'places'
        ? matchPlaces(placeItems.value, shownTerm.value)
        : (narrowedFor(group.id) || allHits.value).filter(i => group.kinds.includes(i.kind))
    list = [{ id: group.id, rows: items.map(i => toRow(i, { chip: true })) }]
  }

  let index = 0
  return list
    .filter(s => s.rows.length > 0)
    .map(s => ({ ...s, rows: s.rows.map(r => ({ ...r, index: index++ })) }))
})

const rows = computed(() => sections.value.flatMap(s => s.rows))
// An empty kind while the whole list holds results
const foundElsewhere = computed(
  () =>
    activeGroup.value !== 'all' && activeGroup.value !== 'records' && results.value.counts.all > 0,
)
const activeRow = computed(() => rows.value[activeIndex.value] || null)

const emptyMessage = computed(() => {
  if (!showing.value) return ''
  if (activeGroup.value === 'records') {
    if (loading.value || recordsSearched.value !== term.value) return ''
    if (recordsFailed.value) return props.labels.recordsUnavailable
    return recordHits.value.length ? '' : props.labels.noRecords(term.value)
  }
  const named = activeGroup.value === 'all' ? results.value.counts.all : rows.value.length
  if (named !== 0) return ''
  if (searchFailed.value) return props.labels.unavailable
  return foundElsewhere.value
    ? props.labels.noResultsIn(props.labels.groups[activeGroup.value], shownTerm.value)
    : props.labels.noResults(shownTerm.value)
})

const emptyHint = computed(() => {
  if (activeGroup.value === 'records') return ''
  if (searchFailed.value) return props.labels.retryHint
  return foundElsewhere.value
    ? props.labels.elsewhere(countLabel(results.value.counts.all, results.value.more.all))
    : props.labels.noResultsHint
})

// What a screen reader is told as the list changes: that a search is running,
// that it found nothing, or how many results the chosen kind holds
const announcement = computed(() => {
  if (!showing.value) return ''
  if (loading.value) return props.labels.searching
  if (emptyMessage.value) return `${emptyMessage.value} ${emptyHint.value}`.trim()
  const tab = tabs.value.find(t => t.id === activeGroup.value)
  if (!tab || tab.count === undefined) return ''
  return props.labels.resultCount(countLabel(tab.count, tab.more))
})

// What the list is missing, said under what it does show
const notice = computed(() => {
  if (!showing.value || activeGroup.value === 'records') return ''
  if (searchFailed.value) return emptyMessage.value ? '' : props.labels.unavailable
  const group = SPOTLIGHT_GROUPS.find(g => g.id === activeGroup.value)
  const kinds = failedKinds.value.filter(k => !group || group.kinds.includes(k))
  if (!kinds.length) return ''
  return props.labels.kindsFailed(kinds.map(k => props.labels.kinds[k] || k).join(', '))
})

watch(showModal, val => {
  if (!val) return
  query.value = ''
  activeGroup.value = 'all'
  activeIndex.value = 0
  shownTerm.value = ''
  allHits.value = []
  allAnswered.value = ''
  groupHits.value = []
  groupHitsFor.value = ''
  recordHits.value = []
  searchFailed.value = false
  failedKinds.value = []
  if (recentStore()) recent.value = loadRecent(recentStore(), recentUser())
})

watch(term, () => {
  recordHits.value = []
  recordsSearched.value = ''
  clearTimeout(typingTimer)

  if (!typing.value) {
    cancelRequest?.()
    loading.value = false
    shownTerm.value = ''
    allHits.value = []
    allAnswered.value = ''
    groupHits.value = []
    groupHitsFor.value = ''
    searchFailed.value = false
    failedKinds.value = []
    activeGroup.value = 'all'
    activeIndex.value = 0
    return
  }

  typingTimer = setTimeout(search, TYPING_PAUSE)
})

watch(rows, list => {
  if (activeIndex.value >= list.length) activeIndex.value = Math.max(0, list.length - 1)
})

watch(activeIndex, () => {
  nextTick(() => {
    listRef.value?.querySelector('[data-active="true"]')?.scrollIntoView?.({ block: 'nearest' })
  })
})

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  offLogout = $Auth?.onLogout?.(() => saveRecent(recentStore(), recentUser(), []))
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  offLogout?.()
  clearTimeout(typingTimer)
  cancelRequest?.()
  cancelRecords?.()
})

function openSearch() {
  showModal.value = true
}

function onShown() {
  probeRecords()
  nextTick(focusInput)
}

function closeSearch() {
  showModal.value = false
}

function handleKeydown(e) {
  if (isSpotlightShortcut(e)) {
    e.preventDefault()
    if (showModal.value) closeSearch()
    else openSearch()
    return
  }

  if (showModal.value && e.key === 'Escape') {
    closeSearch()
  }
}

function onInputKeydown(e) {
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const count = rows.value.length
    if (!count) return
    const step = e.key === 'ArrowDown' ? 1 : -1
    activeIndex.value = (activeIndex.value + step + count) % count
    return
  }

  // with Ctrl or ⌘, Home and End go to the first and last row; alone they
  // move the caret in the box
  if ((e.key === 'Home' || e.key === 'End') && (e.metaKey || e.ctrlKey)) {
    e.preventDefault()
    activeIndex.value = e.key === 'Home' ? 0 : Math.max(0, rows.value.length - 1)
    return
  }

  if (e.key === 'PageDown' || e.key === 'PageUp') {
    e.preventDefault()
    activeIndex.value = pageStep(activeIndex.value, rows.value.length, e.key === 'PageDown')
    return
  }

  if (e.key === 'Tab' && typing.value) {
    e.preventDefault()
    const ids = tabs.value.map(t => t.id)
    const step = e.shiftKey ? -1 : 1
    selectGroup(ids[(ids.indexOf(activeGroup.value) + step + ids.length) % ids.length])
    return
  }

  if (e.key === 'Enter') {
    e.preventDefault()
    if (activeGroup.value === 'records' && recordsSearched.value !== term.value) {
      searchRecords()
      return
    }
    const newTab = e.metaKey || e.ctrlKey
    if (searchFailed.value && !activeRow.value) {
      search()
      return
    }
    // Enter ahead of the results opens what the typed query finds
    if (typing.value && shownTerm.value !== term.value) {
      clearTimeout(typingTimer)
      search().then(() => activeRow.value && openRow(activeRow.value, newTab))
      return
    }
    if (activeRow.value) openRow(activeRow.value, newTab)
  }
}

function focusInput() {
  searchInputRef.value?.$el?.focus?.() || searchInputRef.value?.focus?.()
}

// While the spotlight is open the keyboard is its box's: focus taken by
// anything outside it, a sidebar opening behind it say, comes back
function onFocusOut(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  nextTick(() => showModal.value && focusInput())
}

// A filter picked with the pointer leaves the keyboard in the box
function pickGroup(id) {
  selectGroup(id)
  focusInput()
}

function selectGroup(id) {
  activeGroup.value = id
  activeIndex.value = 0

  if (id === 'records') {
    if (recordsSearched.value !== term.value) searchRecords()
    return
  }
  if (id !== 'all' && id !== 'places') search()
}

// Names matching the query: every kind for the whole list and its counts,
// and the chosen filter's kinds again with room for more of them
async function search() {
  const q = term.value
  if (q.length < MIN_QUERY) return

  cancelRequest?.()
  loading.value = true

  // Every kind's answer for q is asked for once; choosing a filter after it
  // has come asks for that filter's kinds alone
  const group = SPOTLIGHT_GROUPS.find(g => g.id === activeGroup.value && g.id !== 'places')
  const haveAll = !!group && allAnswered.value === q
  const find = params => $SystemAPI.searchListCancellable({ query: q, ...params })
  const allCall = haveAll ? null : find({ limit: LIMIT_ALL })
  const groupCall = group ? find({ kinds: group.kinds, limit: LIMIT_GROUP }) : null
  const calls = [allCall, groupCall].filter(Boolean)
  cancelRequest = () => calls.forEach(c => c.cancel())

  let all = null
  let narrowed = null
  let failed = false
  try {
    ;[all, narrowed] = await Promise.all([allCall?.response(), groupCall?.response()])
  } catch (e) {
    if (axios.isCancel(e)) return
    failed = true
  }
  if (q !== term.value) return

  if (!haveAll) {
    allHits.value = all?.set || []
    allFailedKinds.value = all?.failed || []
    allAnswered.value = failed ? '' : q
  }

  searchFailed.value = failed
  failedKinds.value = [...new Set([...allFailedKinds.value, ...(narrowed?.failed || [])])]

  const moved = shownTerm.value !== q
  groupHits.value = narrowed?.set || []
  groupHitsFor.value = group ? `${group.id}:${q}` : ''
  shownTerm.value = q
  if (moved) activeIndex.value = 0
  loading.value = false
}

async function searchRecords() {
  const q = term.value
  if (q.length < MIN_QUERY || !$DiscoveryAPI) return

  cancelRecords?.()
  loading.value = true

  const { response, cancel } = $DiscoveryAPI.queryCancellable({
    query: q,
    resourceTypes: ['compose:record'],
    size: 20,
  })
  cancelRecords = cancel

  try {
    const { hits = [] } = await response()
    recordHits.value = (hits || []).filter(h => h.type === 'compose:record').map(recordItem)
    recordsFailed.value = false
  } catch (e) {
    if (axios.isCancel(e)) return
    recordHits.value = []
    recordsFailed.value = true
  }
  recordsSearched.value = q
  activeIndex.value = 0
  loading.value = false
}

// One small record query: Records is offered only when the service answers it
async function probeRecords() {
  recordsReachable.value = false
  recordsFailed.value = false
  if (!props.discovery || !$DiscoveryAPI) return
  try {
    await $DiscoveryAPI.query({ query: 'probe', resourceTypes: ['compose:record'], size: 1 })
    recordsReachable.value = true
  } catch {
    recordsReachable.value = false
  }
}

// A discovery hit as a row: the value that matched, under its module and field
function recordItem(hit) {
  const matching = hit.value?.matching_fields || {}
  const fieldName = Object.keys(matching)[0]
  const values = hit.value?.values || []
  const field = fieldName ? values.find(v => v.name === fieldName) : values[0]
  const value = field?.value?.[0]
  const label = field ? field.label || field.name : ''

  return {
    kind: 'record',
    name: String(value || hit.value?.recordID || ''),
    link: `record:${hit.value?.recordID}`,
    sub: [hit.value?.module?.name, label].filter(Boolean).join(' · '),
    hit,
  }
}

function keepRecent(list) {
  recent.value = list
  saveRecent(recentStore(), recentUser(), list)
}

function clearRecent() {
  keepRecent([])
}

async function resolveRecordNav(hit) {
  const { recordID, module, namespace } = hit.value
  const { namespaceID } = namespace
  const { moduleID } = module

  const ns = await $ComposeAPI.namespaceRead({ namespaceID })
  if (!ns) {
    $toast?.add({ severity: 'error', summary: props.labels.notFoundNamespace, life: 3000 })
    return null
  }

  const slug = ns.slug || ns.namespaceID
  const { set: recordPages = [] } = await $ComposeAPI.pageList({ namespaceID, moduleID })
  if (!recordPages.length) {
    $toast?.add({ severity: 'error', summary: props.labels.notFoundPage, life: 3000 })
    return null
  }

  const pageID = recordPages[0].pageID
  return `/compose/namespace/${slug}/pages/${pageID}/records/${recordID}`
}

async function openRow(row, newTab = false) {
  if (row.action === 'records') {
    selectGroup('records')
    return
  }

  const { item } = row
  if (item.href) {
    keepRecent(withRecent(recent.value, item, item.href))
    window.open(item.href, '_blank', 'noopener')
    if (!newTab) closeSearch()
    return
  }

  let target = item.to || item.link

  if (item.hit) {
    try {
      target = await resolveRecordNav(item.hit)
    } catch {
      target = null
      $toast?.add({ severity: 'error', summary: props.labels.recordRedirectError, life: 3000 })
    }
    if (!target) return
  }

  const resolved = router.resolve(target)
  keepRecent(withRecent(recent.value, item, resolved.fullPath))

  if (newTab) {
    window.open(resolved.href, '_blank', 'noopener')
    return
  }

  closeSearch()
  router.push(target)
}

defineExpose({ open: openSearch, visible: showModal })
</script>

<style>
/* Over a dialog the page behind opens after the spotlight, under the toasts */
.c-spotlight-layer {
  z-index: 1150 !important;
}

/* Key hints only where there are keys: not on a touch screen */
@media (pointer: coarse) {
  .c-spotlight-keys {
    display: none;
  }
}
</style>
