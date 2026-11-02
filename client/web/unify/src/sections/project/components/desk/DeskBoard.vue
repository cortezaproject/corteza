<template>
  <div class="overflow-x-auto pb-2" data-test-id="desk-board">
    <div class="flex items-start gap-3 min-w-max">
      <section
        v-for="col in columns"
        :key="col.id || 'unassigned'"
        class="w-72 shrink-0 flex flex-col gap-2 p-2 bg-emphasis border border-surface rounded-xl transition-opacity"
        :class="dragging && !accepts(dragging, col) && !holds(dragging, col) ? 'opacity-50' : ''"
        :data-test-id="`board-column-${col.id || 'unassigned'}`"
        :data-drop="dragging ? (accepts(dragging, col) ? 'open' : 'closed') : undefined"
      >
        <header class="flex items-center gap-2 px-1 pt-1 pb-2">
          <CUserAvatar v-if="col.id" :userID="col.id" :name="col.name" />
          <span
            v-else
            class="w-8 h-8 shrink-0 rounded-full border border-dashed border-surface grid place-items-center text-xs text-muted-color"
          >
            —
          </span>
          <span class="flex-1 min-w-0 text-sm font-semibold whitespace-normal break-words">
            {{ col.name }}
          </span>
          <span class="text-xs font-semibold text-muted-color" data-test-id="board-column-count">
            {{ col.cards.length }}
          </span>
        </header>
        <CDraggableList
          v-model="lists[col.id]"
          :drag-key="col.id"
          :group="group"
          class="flex flex-col gap-2 min-h-16"
          @start="onStart"
          @add="onAdd"
          @end="onEnd"
        >
          <article
            v-for="r in lists[col.id]"
            :key="r.id"
            class="bg-surface border border-surface rounded-lg overflow-hidden shadow-sm transition-shadow hover:shadow-md hover:border-surface-hover"
            :class="optionsFor(r).length ? 'cursor-grab' : ''"
            :data-drag-item="optionsFor(r).length ? '' : undefined"
            :data-request-id="r.id"
            :data-test-id="`board-card-${r.id}`"
          >
            <div
              role="button"
              tabindex="0"
              class="w-full flex flex-col gap-1.5 px-3 py-2.5 text-left hover:bg-emphasis focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-inset"
              :data-test-id="`board-open-${r.id}`"
              @click="$emit('open', r.id)"
              @keydown.enter.prevent="$emit('open', r.id)"
              @keydown.space.prevent="$emit('open', r.id)"
            >
              <span class="flex items-center gap-2">
                <CPill :tone="PRIORITY_TONE[r.priority]">{{ priorityLabel(r.priority) }}</CPill>
                <span class="font-mono text-xs text-muted-color">{{ r.ref }}</span>
              </span>
              <span class="text-sm font-semibold whitespace-normal break-words">{{ r.title }}</span>
              <span class="text-caption whitespace-normal break-words">{{ lineOf(r) }}</span>
            </div>
            <div
              v-if="optionsFor(r).length"
              class="flex items-center gap-2 px-3 py-2 border-t border-surface"
            >
              <span class="text-xs font-bold uppercase tracking-wide text-muted-color">
                {{ $t(`${D}.board.moveTo`) }}
              </span>
              <CInputSelect
                :model-value="r.assigneeID || null"
                :options="optionsFor(r)"
                option-label="name"
                option-value="id"
                :placeholder="$t(`${T}.unassigned`)"
                :disabled="moving === r.id"
                size="small"
                class="flex-1 min-w-0"
                :aria-label="$t(`${D}.board.moveRef`, { ref: r.ref })"
                :data-test-id="`board-move-${r.id}`"
                @update:model-value="$emit('move', r, $event)"
              />
            </div>
          </article>
          <div
            v-if="!lists[col.id]?.length"
            class="px-3 py-4 text-center text-xs text-muted-color border border-dashed border-surface rounded-lg"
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
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PRIORITIES, PRIORITY_TONE } from '../../config/requests'

// The Team board: the open requests shown, one column for each person
// working them and one for those nobody is. A card opens its ticket; one the
// viewer may change moves to another member of its project, dragged onto
// their column or picked in Move to. While a card is carried, the columns it
// cannot go to fade; a move that is refused or fails puts it back.
const props = defineProps({
  requests: { type: Array, required: true },
  // Who gets a column even with nothing open: `{ id, name }`.
  people: { type: Array, default: () => [] },
  nameOf: { type: Function, required: true },
  lineOf: { type: Function, required: true },
  // The members a request may move to; none when the viewer cannot move it.
  optionsFor: { type: Function, required: true },
  // The request whose move is being saved.
  moving: { type: String, default: '' },
})

const emit = defineEmits(['open', 'move'])

const { CDraggableList, CInputSelect, CPill, CUserAvatar } = components
const T = 'project.console.requests'
const D = 'project.console.desk'
const { t } = useI18n()

const priorityLabel = p => t(`${T}.priorities.${p}`)

// Most urgent first, then newest.
const byUrgency = (a, b) =>
  PRIORITIES.indexOf(a.priority) - PRIORITIES.indexOf(b.priority) ||
  String(b.createdAt).localeCompare(String(a.createdAt))

const columns = computed(() => {
  const ids = new Set(props.people.map(p => p.id))
  for (const r of props.requests) if (r.assigneeID) ids.add(r.assigneeID)
  const people = [...ids]
    .map(id => ({ id, name: props.nameOf(id) }))
    .sort((a, b) => a.name.localeCompare(b.name))
  return [{ id: '', name: t(`${T}.unassigned`) }, ...people].map(col => ({
    ...col,
    cards: props.requests.filter(r => (r.assigneeID || '') === col.id).sort(byUrgency),
  }))
})

// The move option a column stands for: a member, or back to nobody.
const UNASSIGN = 'unassign'
const targetOf = col => col.id || UNASSIGN

const byID = computed(() => new Map(props.requests.map(r => [r.id, r])))

// Whether request r may be dropped on column col: one of its move options,
// other than the column it is in.
const holds = (r, col) => (r.assigneeID || '') === col.id
const accepts = (r, col) => !holds(r, col) && props.optionsFor(r).some(o => o.id === targetOf(col))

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
}

// A card dropped back into its own column keeps its place in urgency order.
const onEnd = ({ fromKey, toKey }) => {
  dragging.value = null
  if (stale || fromKey === toKey) rebuild()
}

const group = {
  name: 'desk-board',
  pull: true,
  put: (to, _from, el) => {
    const r = byID.value.get(el?.dataset?.requestId)
    const col = columns.value.find(c => c.id === (to.el?.dataset?.dragKey ?? ''))
    return !!r && !!col && accepts(r, col)
  },
}

const onAdd = ({ item, toKey }) => {
  const col = columns.value.find(c => c.id === (toKey ?? ''))
  if (!item || !col || !accepts(item, col)) return rebuild()
  emit('move', item, targetOf(col))
}
</script>
