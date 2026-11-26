<template>
  <div class="flex flex-col min-w-0">
    <div v-if="!items.length" class="text-base text-muted-color px-4 py-3">{{ emptyText }}</div>
    <ul v-else class="m-0 p-0 list-none flex flex-col divide-y divide-surface">
      <li v-for="r in rows" :key="r.item.id">
        <button
          type="button"
          class="block w-full text-start hover:bg-emphasis transition-colors"
          @click="$emit('select', r.item)"
        >
          <EventRow
            :icon="r.icon"
            :hue="r.hue"
            :failed="r.failed"
            :title="r.event"
            :subject="r.subject"
            :detail="r.detail"
            :at="r.at"
          >
            <template v-if="r.actorID" #aside>
              <CUserAvatar :userID="r.actorID" :name="nameOf(r)" with-name />
            </template>
          </EventRow>
        </button>
      </li>
    </ul>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { components } from '@planetcrust/human-vue'
import EventRow from './EventRow.vue'
import { eventRow } from './eventRow'

const { CUserAvatar } = components

// The dashboard's event lists (Needs attention, a chart bucket's entries),
// each item an Event log row; a click opens the item.
const props = defineProps({
  // [{ id, kind, title, detail, time, at, to, color, raw }]
  items: { type: Array, default: () => [] },
  emptyText: { type: String, default: '' },
  // the name an actor's ID reads as, shown until (or unless) the avatar
  // finds the user
  actorName: { type: Function, default: () => '' },
})
defineEmits(['select'])

const rows = computed(() => props.items.map(item => ({ item, ...eventRow(item) })))
const nameOf = r => props.actorName(r.actorID) || r.item.raw?.meta?.email || ''
</script>
