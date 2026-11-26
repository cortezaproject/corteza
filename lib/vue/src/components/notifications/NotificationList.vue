<template>
  <div class="flex h-full min-h-0 flex-col">
    <CLoadingState v-if="loading" fill class="flex-1" />

    <div v-else-if="sections.length" class="flex min-h-0 flex-1 flex-col overflow-auto">
      <section
        v-for="section in sections"
        :key="section.day"
        :data-notification-day="section.day"
        class="flex flex-col"
      >
        <h3
          class="m-0 px-4 pb-1.5 pt-3.5 text-xs font-semibold uppercase tracking-widest text-muted-color"
        >
          {{ $t(`notifications.day.${section.day}`) }}
        </h3>
        <ul class="m-0 flex list-none flex-col p-0">
          <li
            v-for="g in section.groups"
            :key="g.latest.notificationID"
            class="border-b border-surface last:border-b-0"
            data-test-id="notification-item"
          >
            <NotificationRow
              :notification="g.latest"
              :count="g.members.length"
              :unread="unreadOf(g).length > 0"
              :place="placeOf(g.latest)"
              :now="now"
              @open="open(g)"
            >
              <template #menu>
                <Button
                  icon="pi pi-ellipsis-v"
                  severity="secondary"
                  variant="text"
                  rounded
                  size="small"
                  :aria-label="$t('notifications.actions')"
                  aria-haspopup="true"
                  :aria-expanded="menuFor === g.latest.notificationID ? 'true' : 'false'"
                  data-test-id="notification-menu"
                  @click="toggleMenu($event, g)"
                />
              </template>
            </NotificationRow>
          </li>
        </ul>
      </section>

      <Menu ref="menu" :model="menuItems" popup @hide="menuFor = ''" />

      <div v-if="hasMorePages" class="p-4 text-center">
        <Button
          :label="loadingMore ? '' : $t('notifications.loadMore')"
          severity="secondary"
          outlined
          :loading="loadingMore"
          @click="$emit('load-more')"
        />
      </div>
    </div>

    <div
      v-else
      class="flex flex-1 flex-col items-center justify-center gap-3 p-8 text-center text-muted-color"
      data-test-id="notifications-empty"
    >
      <i class="pi pi-bell text-4xl" />
      <div>{{ emptyText || $t('notifications.empty') }}</div>
      <Button
        v-if="hasMorePages"
        :label="loadingMore ? '' : $t('notifications.loadMore')"
        severity="secondary"
        outlined
        :loading="loadingMore"
        @click="$emit('load-more')"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import Menu from 'primevue/menu'
import NotificationRow from './NotificationRow.vue'
import CLoadingState from '../CLoadingState.vue'
import { groupNotifications } from './groupNotifications'
import { notificationDay } from './notificationTime'

// The drawer's list: notifications about the same thing as one row with a
// count, under Today, Yesterday and Earlier. A row's menu and click act on
// every notification it stands for.
const props = defineProps({
  items: { type: Array, default: () => [] },
  places: { type: Object, default: () => ({}) },
  loading: { type: Boolean, default: false },
  loadingMore: { type: Boolean, default: false },
  hasMorePages: { type: Boolean, default: false },
  emptyText: { type: String, default: '' },
  now: { type: Number, default: () => Date.now() },
})

const emit = defineEmits(['mark-read', 'mark-unread', 'delete', 'open', 'load-more'])

const { t } = useI18n()

const DAYS = ['today', 'yesterday', 'earlier']

const sections = computed(() => {
  const byDay = { today: [], yesterday: [], earlier: [] }
  for (const g of groupNotifications(props.items)) {
    byDay[notificationDay(g.latest.createdAt, props.now)].push(g)
  }
  return DAYS.filter(day => byDay[day].length).map(day => ({ day, groups: byDay[day] }))
})

const ids = list => list.map(n => n.notificationID)
const unreadOf = g => g.members.filter(n => !n.readAt)
const placeOf = n => props.places[String(n.projectID || '')] || ''

// A record notification opens its record; any other opens its link.
const opens = n => n.kind === 'record' || !!n.config?.link

function open(g) {
  const unread = unreadOf(g)
  if (unread.length) emit('mark-read', ids(unread))
  if (opens(g.latest)) emit('open', g.latest)
}

const menu = ref()
const menuFor = ref('')
const menuGroup = ref(null)

function toggleMenu(event, g) {
  menuGroup.value = g
  menuFor.value = g.latest.notificationID
  menu.value?.toggle?.(event)
}

const menuItems = computed(() => {
  const g = menuGroup.value
  if (!g) return []
  const n = g.members.length
  const unread = unreadOf(g)
  return [
    unread.length
      ? {
          label: t('notifications.markGroupAsRead', { count: unread.length }, unread.length),
          icon: 'pi pi-check-circle',
          command: () => emit('mark-read', ids(unread)),
        }
      : {
          label: t('notifications.markAsUnread'),
          icon: 'pi pi-envelope',
          command: () => emit('mark-unread', [g.latest.notificationID]),
        },
    ...(opens(g.latest)
      ? [
          {
            label: t('notifications.open'),
            icon: 'pi pi-external-link',
            command: () => open(g),
          },
        ]
      : []),
    {
      label: t('notifications.deleteGroup', { count: n }, n),
      icon: 'pi pi-trash',
      command: () => emit('delete', ids(g.members)),
    },
  ]
})
</script>
