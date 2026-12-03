<template>
  <div class="overflow-x-auto overflow-y-hidden pb-2" data-test-id="desk-board">
    <div class="flex items-start gap-3 min-w-max h-full">
      <section
        v-for="col in columns"
        :key="col.id || 'unassigned'"
        class="w-[26rem] max-h-full shrink-0 flex flex-col bg-emphasis border border-surface rounded-xl overflow-hidden transition-opacity"
        :class="dragging && !accepts(dragging, col) && !holds(dragging, col) ? 'opacity-50' : ''"
        :data-test-id="`board-column-${col.id || 'unassigned'}`"
        :data-drop="dragging ? (accepts(dragging, col) ? 'open' : 'closed') : undefined"
      >
        <header
          class="shrink-0 flex items-center gap-2 px-3 py-2.5 bg-surface border-b border-surface"
        >
          <template v-if="group === 'owner'">
            <CUserAvatar
              v-if="col.id"
              :userID="col.id"
              :name="col.name"
              :hidden="hiddenOf(col.id)"
            />
            <span
              v-else
              class="w-8 h-8 shrink-0 rounded-full border border-dashed border-surface grid place-items-center text-xs text-muted-color"
            >
              —
            </span>
            <span class="flex-1 min-w-0 text-sm font-semibold whitespace-normal break-words">
              {{ col.name }}
            </span>
          </template>
          <span v-else class="flex-1 min-w-0 flex">
            <CPill :tone="col.tone">{{ col.name }}</CPill>
          </span>
          <span class="text-xs font-semibold text-muted-color" data-test-id="board-column-count">
            {{ col.cards.length }}
          </span>
        </header>
        <CDraggableList
          v-model="lists[col.id]"
          :drag-key="col.id"
          :group="sortable"
          class="flex flex-col gap-2 min-h-16 p-2 overflow-y-auto"
          @start="onStart"
          @add="onAdd"
          @end="onEnd"
        >
          <article
            v-for="r in lists[col.id]"
            :key="r.id"
            class="shrink-0 bg-surface border border-surface rounded-lg overflow-hidden shadow-sm transition-shadow hover:shadow-md hover:border-surface-hover"
            :class="draggable(r) ? 'cursor-grab' : ''"
            :data-drag-item="draggable(r) ? '' : undefined"
            :data-request-id="r.id"
            :data-test-id="`board-card-${r.id}`"
          >
            <div
              role="button"
              tabindex="0"
              class="w-full flex flex-col gap-2 text-start hover:bg-emphasis focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-inset"
              :data-test-id="`board-open-${r.id}`"
              @click="$emit('open', r.id)"
              @keydown.enter.prevent="$emit('open', r.id)"
              @keydown.space.prevent="$emit('open', r.id)"
            >
              <span class="flex flex-col gap-2 px-3 pt-2.5">
                <span class="flex flex-wrap items-center gap-2" :data-test-id="`board-top-${r.id}`">
                  <CTypeChip
                    :icon="kindOf(r).icon"
                    :hue="kindOf(r).hue"
                    :label="kindOf(r).label"
                    filled
                    :data-test-id="`board-type-${r.id}`"
                  />
                  <span class="font-mono text-xs text-muted-color">{{ r.ref }}</span>
                  <span class="flex-1" />
                  <CPill
                    v-if="group !== 'status'"
                    :tone="STATUS_TONE[r.status]"
                    :data-test-id="`board-status-${r.id}`"
                  >
                    {{ statusLabel(r.status) }}
                  </CPill>
                </span>
                <span class="text-sm font-semibold whitespace-normal break-words">
                  {{ r.title }}
                </span>
                <CEntityTag
                  v-if="projectOf(r)"
                  class="self-start"
                  :name="projectOf(r).name"
                  :icon="projectOf(r).icon"
                  :hue="projectOf(r).hue"
                  :data-test-id="`board-project-${r.id}`"
                />
              </span>
              <span
                class="flex flex-wrap items-center gap-x-2 gap-y-1.5 px-3 py-2 border-t border-surface text-xs text-muted-color"
              >
                <span
                  v-if="group !== 'owner'"
                  class="inline-flex items-center gap-2 min-w-0 text-color"
                  :data-test-id="`board-owner-${r.id}`"
                >
                  <CUserAvatar
                    v-if="r.assigneeID"
                    :userID="r.assigneeID"
                    :name="nameOf(r.assigneeID)"
                    :hidden="hiddenOf(r.assigneeID)"
                    with-name
                  />
                  <span v-else class="text-muted-color">{{ $t(`${T}.unassigned`) }}</span>
                </span>
                <CPill
                  v-if="group !== 'priority'"
                  :tone="PRIORITY_TONE[r.priority]"
                  :data-test-id="`board-priority-${r.id}`"
                >
                  {{ priorityLabel(r.priority) }}
                </CPill>
                <RequestSlaClock
                  v-if="clockOf(r)"
                  :request="r"
                  :now="now"
                  :warn="warn"
                  plain
                  :hint="openedText(r)"
                  class="ms-auto"
                  :test-id="`board-sla-${r.id}`"
                />
                <span
                  v-else
                  class="ms-auto inline-flex items-center gap-1.5 whitespace-nowrap"
                  :title="formatDate(r.createdAt, locale)"
                  :data-test-id="`board-opened-${r.id}`"
                >
                  <i class="pi pi-clock text-xs" />
                  {{ openedText(r) }}
                </span>
              </span>
            </div>
          </article>
          <div
            v-if="!lists[col.id]?.length"
            class="shrink-0 px-3 py-4 text-center text-xs text-muted-color border border-dashed border-surface rounded-lg"
          >
            {{ $t(`${D}.board.nothing`) }}
          </div>
        </CDraggableList>
      </section>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { OPEN_STATUSES, PRIORITIES, PRIORITY_TONE, STATUS_TONE } from '../../config/requests'
import { formatDate, relativeTime } from '../../utils/time'
import { activeClock, WARN } from '../../config/sla'
import RequestSlaClock from '../requests/RequestSlaClock.vue'
import { useMinuteNow } from '../requests/useSla'

// The Team board: the open requests shown in columns by `group` — who works
// them (one column for each person and one for nobody), their status, or
// their priority. A card names its type and status, then its owner, priority,
// where its service level stands or, with no clock running, when it was opened and,
// across projects, its project; the one the columns stand for is left off. A card opens its ticket; one the viewer may change is
// dragged onto another column: by owner onto another member of its project,
// or onto Unassigned; by status onto another of them. Priority comes from a
// request's impact and urgency, so by priority a card stays in its column,
// and one let go over another says where to change it. While a card is
// carried, the columns it cannot go to fade; a move that is refused or fails
// puts it back. Each column scrolls its own cards.
const props = defineProps({
  requests: { type: Array, required: true },
  // The share of a target that warns, as the desk sets it.
  warn: { type: Number, default: WARN },
  // What the columns are: `owner`, `status` or `priority`.
  group: { type: String, default: 'owner' },
  // Who gets a column even with nothing open: `{ id, name }`.
  people: { type: Array, default: () => [] },
  nameOf: { type: Function, required: true },
  // A request's type as its chip shows it: `{ label, icon, hue }`.
  kindOf: { type: Function, required: true },
  // The project a card names, `{ name, icon, hue }`; null leaves it off.
  projectOf: { type: Function, default: () => null },
  // The members a request may move to; none when the viewer cannot move it.
  optionsFor: { type: Function, required: true },
  // Whether a person is one the reader cannot see, drawn as a '?'.
  hiddenOf: { type: Function, default: () => false },
  // The request whose move is being saved.
  moving: { type: String, default: '' },
})

const emit = defineEmits(['open', 'move', 'change'])

const { CDraggableList, CEntityTag, CPill, CTypeChip, CUserAvatar } = components
const T = 'project.console.requests'
const D = 'project.console.desk'
const { t, locale } = useI18n()
const now = useMinuteNow()
const $toast = inject('$toast', null)

const priorityLabel = p => t(`${T}.priorities.${p}`)
const statusLabel = s => t(`${T}.statuses.${s}`)
const openedText = r => t(`${T}.opened`, { when: relativeTime(r.createdAt, locale) })
// A card's running clock takes the place of when it was opened.
const clockOf = r => activeClock(r, now.value, props.warn)

// Most urgent first, then newest.
const byUrgency = (a, b) =>
  PRIORITIES.indexOf(a.priority) - PRIORITIES.indexOf(b.priority) ||
  String(b.createdAt).localeCompare(String(a.createdAt))

// The value of request r the columns are keyed by.
const keyOf = r => (props.group === 'owner' ? r.assigneeID || '' : r[props.group])

const ownerColumns = () => {
  const ids = new Set(props.people.map(p => p.id))
  for (const r of props.requests) if (r.assigneeID) ids.add(r.assigneeID)
  const people = [...ids]
    .map(id => ({ id, name: props.nameOf(id) }))
    .sort((a, b) => a.name.localeCompare(b.name))
  return [{ id: '', name: t(`${T}.unassigned`) }, ...people]
}

const columns = computed(() => {
  const heads =
    props.group === 'status'
      ? OPEN_STATUSES.map(id => ({ id, name: statusLabel(id), tone: STATUS_TONE[id] }))
      : props.group === 'priority'
        ? PRIORITIES.map(id => ({ id, name: priorityLabel(id), tone: PRIORITY_TONE[id] }))
        : ownerColumns()
  return heads.map(col => ({
    ...col,
    cards: props.requests.filter(r => keyOf(r) === col.id).sort(byUrgency),
  }))
})

// The move option an owner column stands for: a member, or back to nobody.
const UNASSIGN = 'unassign'
const targetOf = col => col.id || UNASSIGN

const byID = computed(() => new Map(props.requests.map(r => [r.id, r])))

// Whether request r may be carried at all: by owner, when it has somewhere
// to go; by status or priority, when the viewer may change it.
const draggable = r =>
  props.group === 'owner' ? props.optionsFor(r).length > 0 : !!r.canUpdate && !r.archived

// Whether request r may be dropped on column col: by owner, one of its move
// options; by status, any column but its own; by priority, none.
const holds = (r, col) => keyOf(r) === col.id
const accepts = (r, col) =>
  !holds(r, col) &&
  (props.group === 'owner'
    ? props.optionsFor(r).some(o => o.id === targetOf(col))
    : props.group === 'status' && draggable(r))

// Whether the card being carried was held over a priority column it cannot
// go to, so letting it go says why.
let refused = false

// The request being carried.
const dragging = ref(null)

// What each column shows, kept apart from `columns` because a drop moves the
// card here before the server has answered. Rebuilt from the requests when
// they change, and when a pending move ends, so a refused one goes back; a
// change that arrives mid-drag waits for the drop.
const lists = ref({})
let stale = false
const rebuild = () => {
  stale = !!dragging.value
  if (stale) return
  lists.value = Object.fromEntries(columns.value.map(c => [c.id, [...c.cards]]))
}
watch(columns, rebuild, { immediate: true })
watch(
  () => props.moving,
  (now, was) => was && !now && rebuild(),
)

const onStart = e => {
  dragging.value = e.item || null
  refused = false
}

// A card dropped back into its own column keeps its place in urgency order.
const onEnd = ({ fromKey, toKey }) => {
  dragging.value = null
  if (stale || fromKey === toKey) rebuild()
  if (refused && props.group === 'priority')
    $toast?.toastInfo(t(`${D}.board.priorityFromClass`), t(`${D}.board.priorityFromClassTitle`))
  refused = false
}

const sortable = {
  name: 'desk-board',
  pull: true,
  put: (to, _from, el) => {
    const r = byID.value.get(el?.dataset?.requestId)
    const col = columns.value.find(c => c.id === (to.el?.dataset?.dragKey ?? ''))
    if (r && col && props.group === 'priority' && !holds(r, col)) refused = true
    return !!r && !!col && accepts(r, col)
  },
}

const onAdd = ({ item, toKey }) => {
  const col = columns.value.find(c => c.id === (toKey ?? ''))
  if (!item || !col || !accepts(item, col)) return rebuild()
  if (props.group === 'owner') emit('move', item, targetOf(col))
  else emit('change', item, { [props.group]: col.id })
}
</script>
