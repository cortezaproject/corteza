<template>
  <div class="overflow-x-auto pb-2" data-test-id="desk-board">
    <div class="flex items-start gap-3 min-w-max">
      <section
        v-for="col in columns"
        :key="col.id || 'unassigned'"
        class="w-72 shrink-0 flex flex-col gap-2 p-2 bg-emphasis border border-surface rounded-xl"
        :data-test-id="`board-column-${col.id || 'unassigned'}`"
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
        <div
          v-if="!col.cards.length"
          class="px-3 py-4 text-center text-xs text-muted-color border border-dashed border-surface rounded-lg"
        >
          {{ $t(`${D}.board.nothing`) }}
        </div>
        <article
          v-for="r in col.cards"
          :key="r.id"
          class="bg-surface border border-surface rounded-lg overflow-hidden"
          :data-test-id="`board-card-${r.id}`"
        >
          <button
            type="button"
            class="w-full flex flex-col gap-1.5 px-3 py-2.5 text-left hover:bg-emphasis"
            @click="$emit('open', r.id)"
          >
            <span class="flex items-center gap-2">
              <CPill :tone="PRIORITY_TONE[r.priority]">{{ priorityLabel(r.priority) }}</CPill>
              <span class="font-mono text-xs text-muted-color">{{ r.ref }}</span>
            </span>
            <span class="text-sm font-semibold whitespace-normal break-words">{{ r.title }}</span>
            <span class="text-caption whitespace-normal break-words">{{ lineOf(r) }}</span>
          </button>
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
      </section>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PRIORITIES, PRIORITY_TONE } from '../../config/requests'

// The Team board: the open requests shown, one column for each person
// working them and one for those nobody is. A card opens its ticket; one the
// viewer may change moves to another member of its project.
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

defineEmits(['open', 'move'])

const { CInputSelect, CPill, CUserAvatar } = components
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
</script>
