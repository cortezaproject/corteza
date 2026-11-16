<template>
  <div class="flex flex-col min-h-0">
    <div v-if="!bare" class="flex items-center gap-2 px-4 py-3 border-b border-surface">
      <CIconTile v-bind="RESOURCE_KINDS['system:notification']" tile="soft" size="sm" />
      <span class="text-item-title flex-1">{{ title }}</span>
      <Button
        :label="seeAllLabel"
        variant="link"
        size="small"
        class="!p-0"
        data-test-id="notifications-digest-see-all"
        @click="$emit('see-all')"
      />
    </div>

    <ul v-if="shown.length" class="flex flex-col gap-2 p-3 m-0 list-none">
      <li v-for="g in shown" :key="g.latest.notificationID">
        <button
          type="button"
          class="w-full text-start rounded-lg border border-surface p-3 hover:bg-emphasis hover:border-primary transition-colors cursor-pointer bg-transparent text-color"
          data-test-id="notifications-digest-item"
          @click="$emit('open', g.latest, g.members)"
        >
          <span class="flex items-start gap-2">
            <span class="block flex-1 min-w-0 text-item-title whitespace-normal break-words">
              {{ g.latest.config?.title || '' }}
            </span>
            <span
              v-if="g.members.length > 1"
              class="shrink-0 rounded-full bg-emphasis px-2 py-0.5 text-caption"
              data-test-id="notifications-digest-count"
            >
              {{ countLabel(g.members.length) }}
            </span>
          </span>
          <span
            v-if="g.latest.config?.description"
            class="block mt-0.5 text-description whitespace-normal break-words"
          >
            {{ g.latest.config.description }}
          </span>
          <span class="block mt-1 text-caption">{{ when(g.latest.createdAt) }}</span>
        </button>
      </li>
    </ul>

    <p v-else class="m-0 p-4 text-description" data-test-id="notifications-digest-empty">
      {{ emptyText }}
    </p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import Button from 'primevue/button'
import CIconTile from '../card/CIconTile.vue'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import { groupNotifications } from './groupNotifications'

// A short list of notifications for a page that has other things on it: the
// newest unread ones, each opened by the host; the full list lives elsewhere.
// Grouped, the unread ones about the same thing are one row under the newest,
// and opening it hands the host every one of them.
const props = defineProps({
  notifications: { type: Array, default: () => [] },
  limit: { type: Number, default: 4 },
  grouped: { type: Boolean, default: false },
  // Without its own header, for a host that heads the list itself.
  bare: { type: Boolean, default: false },
  title: { type: String, default: 'Needs your attention' },
  seeAllLabel: { type: String, default: 'See all' },
  emptyText: { type: String, default: 'Nothing needs you right now.' },
  countLabel: { type: Function, default: n => `${n} updates` },
})

defineEmits(['see-all', 'open'])

const shown = computed(() => {
  const unread = props.notifications.filter(n => !n.readAt)
  const groups = props.grouped
    ? groupNotifications(unread)
    : unread.map(n => ({ latest: n, members: [n] }))
  return groups.slice(0, props.limit)
})

function when(value) {
  if (!value) return ''
  const date = value instanceof Date ? value : new Date(value)
  return date.toLocaleString()
}
</script>
