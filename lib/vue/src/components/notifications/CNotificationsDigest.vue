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

    <ul v-if="shown.length" class="m-0 flex list-none flex-col p-0">
      <li
        v-for="g in shown"
        :key="g.latest.notificationID"
        class="border-b border-surface last:border-b-0"
        data-test-id="notifications-digest-item"
      >
        <NotificationRow
          :notification="g.latest"
          :count="g.members.length"
          :place="places[String(g.latest.projectID || '')] || ''"
          :now="now"
          compact
          @open="$emit('open', g.latest, g.members)"
        />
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
import NotificationRow from './NotificationRow.vue'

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
  // Each project's name by ID, for the source line.
  places: { type: Object, default: () => ({}) },
  now: { type: Number, default: () => Date.now() },
})

defineEmits(['see-all', 'open'])

const shown = computed(() => {
  const unread = props.notifications.filter(n => !n.readAt)
  const groups = props.grouped
    ? groupNotifications(unread)
    : unread.map(n => ({ latest: n, members: [n] }))
  return groups.slice(0, props.limit)
})
</script>
