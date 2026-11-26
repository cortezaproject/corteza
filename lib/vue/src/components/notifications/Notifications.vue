<template>
  <div class="flex h-full min-h-0 flex-col">
    <div class="flex flex-col gap-2 border-b border-surface px-4 py-2.5">
      <div class="flex flex-wrap items-center gap-2">
        <CSegmented
          v-model="show"
          :options="showOptions"
          :aria-label="$t('notifications.show')"
          test-id="notifications-show"
        />
        <Button
          :label="$t('general.filter.label')"
          icon="pi pi-filter"
          severity="secondary"
          size="small"
          outlined
          class="ms-auto"
          :badge="sources.length ? String(sources.length) : undefined"
          data-test-id="notifications-filter"
          @click="panel.toggle($event)"
        />
      </div>

      <div
        v-if="sources.length"
        class="flex flex-wrap items-center gap-2"
        data-test-id="notifications-chips"
      >
        <Chip
          removable
          class="text-sm rounded-border"
          data-test-id="notifications-chip-source"
          @remove="sources = []"
        >
          <span class="font-semibold text-primary">{{ $t('notifications.sourceLabel') }}</span>
          <span>{{ sourcesText }}</span>
        </Chip>
        <Button
          :label="$t('general.resourceList.filter.reset')"
          icon="pi pi-filter-slash"
          severity="secondary"
          text
          size="small"
          data-test-id="notifications-reset"
          @click="sources = []"
        />
      </div>

      <Popover ref="panel">
        <div class="flex w-64 flex-col gap-2 p-2" data-test-id="notifications-filter-panel">
          <span class="text-sm font-semibold">{{ $t('notifications.sourceLabel') }}</span>
          <CInputChoices
            v-model="sources"
            :options="sourceOptions"
            option-icon="icon"
            multiple
            input-id="notifications-filter-source"
            data-test-id="notifications-filter-source"
          />
        </div>
      </Popover>

      <CDesktopNotificationsPrompt />
    </div>

    <NotificationList
      class="min-h-0 flex-1"
      :items="shown"
      :places="notifications.places"
      :loading="loading"
      :loading-more="loadingMore"
      :has-more-pages="notifications.hasMorePages"
      :empty-text="sources.length ? $t('notifications.emptyFiltered') : ''"
      :now="now"
      @mark-read="handleMarkAsRead"
      @mark-unread="handleMarkAsUnread"
      @delete="handleDelete"
      @open="handleOpen"
      @load-more="loadMore"
    />
  </div>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import Chip from 'primevue/chip'
import Popover from 'primevue/popover'
import { useNotificationsStore } from '../../stores/useNotificationsStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { useOpenNotification } from '../../composables/useOpenNotification'
import CSegmented from '../input/CSegmented.vue'
import CInputChoices from '../input/CInputChoices.vue'
import CDesktopNotificationsPrompt from './CDesktopNotificationsPrompt.vue'
import NotificationList from './NotificationList.vue'
import { NOTIFICATION_SOURCES, sourceLook } from './notificationSource'

// The drawer's body: Unread or All as a quick switch, the Source filter in
// its popover with a chip and Reset beneath, and the list.
const notifications = useNotificationsStore()
const rightSidebar = useRightSidebarStore()
const openNotification = useOpenNotification()
const $toast = inject('$toast')
const { t } = useI18n()

const show = ref('unread')
const sources = ref([])
const panel = ref()
const loading = ref(false)
const loadingMore = ref(false)

// The clock the relative times are read against, a minute at a time.
const now = ref(Date.now())
const tick = setInterval(() => (now.value = Date.now()), 60_000)
onBeforeUnmount(() => clearInterval(tick))

const showOptions = computed(() => [
  { label: t('notifications.unread'), value: 'unread' },
  { label: t('notifications.all'), value: 'all' },
])

const sourceOptions = computed(() =>
  NOTIFICATION_SOURCES.map(value => ({
    value,
    label: t(`notifications.source.${value}`),
    icon: sourceLook(value).icon,
  })),
)

const sourcesText = computed(() =>
  sources.value.map(s => t(`notifications.source.${s}`)).join(', '),
)

// The filter narrows what is loaded, so the bell keeps counting everything;
// Load more brings in further pages to narrow.
const shown = computed(() =>
  sources.value.length
    ? notifications.notifications.filter(n => sources.value.includes(n.source))
    : notifications.notifications,
)

async function loadNotifications() {
  await notifications.fetchNotifications({ unreadOnly: show.value === 'unread' })
}

async function loadMore() {
  loadingMore.value = true
  try {
    await loadNotifications()
  } finally {
    loadingMore.value = false
  }
}

async function handleMarkAsRead(ids) {
  await Promise.all(ids.map(id => notifications.markAsRead(String(id))))
}

async function handleMarkAsUnread(ids) {
  await Promise.all(ids.map(id => notifications.markAsUnread(String(id))))
}

async function handleDelete(ids) {
  try {
    await Promise.all(ids.map(id => notifications.deleteNotification(String(id))))
    $toast?.toastSuccess?.(t('notifications.notificationDeleted'))
  } catch {
    $toast?.toastDanger?.(t('notifications.notificationDeletedError'))
  }
}

// What a notification points at, with the drawer out of its way.
function handleOpen(notification) {
  rightSidebar.close('notifications')
  return openNotification(notification)
}

watch(
  show,
  async () => {
    notifications.setPageCursor(null)
    loading.value = true
    try {
      await loadNotifications()
    } finally {
      loading.value = false
    }
  },
  { immediate: true },
)
</script>
