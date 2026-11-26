<template>
  <div class="flex flex-col min-h-0 flex-1">
    <div class="flex items-center gap-2 px-4 py-3 border-b border-surface shrink-0">
      <CIconTile v-bind="RESOURCE_KINDS['system:notification']" tile="soft" size="sm" />
      <span class="font-semibold text-base text-color flex-1">
        {{ $t(notifications.muted ? 'notifications.titleMuted' : 'notifications.title') }}
      </span>
      <Menu ref="menu" :model="menuItems" popup @show="menuOpen = true" @hide="menuOpen = false" />
      <Button
        icon="pi pi-ellipsis-v"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        :aria-label="$t('notifications.actions')"
        aria-haspopup="true"
        :aria-expanded="menuOpen ? 'true' : 'false'"
        data-test-id="notifications-panel-menu"
        @click="menu.toggle($event)"
      />
      <slot name="actions" />
    </div>

    <div class="flex min-h-0 flex-1 flex-col">
      <div class="min-h-0 flex-1">
        <Notifications />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import Menu from 'primevue/menu'
import Notifications from './Notifications.vue'
import CIconTile from '../card/CIconTile.vue'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import { useNotificationsStore } from '../../stores/useNotificationsStore'
import { useSystemNotificationPermission } from '../../composables/useSystemNotifications'

// The notifications panel: its header, with Mark all as read and muting in
// its ⋮ beside the host's `actions`, over the drawer's body.
const notifications = useNotificationsStore()
const desktopPermission = useSystemNotificationPermission()
const $toast = inject('$toast')
const { t } = useI18n()

const menu = ref()
const menuOpen = ref(false)

async function markAllAsRead() {
  try {
    await notifications.markAllAsRead()
    $toast?.toastSuccess?.(t('notifications.allMarkedAsRead'))
  } catch {
    $toast?.toastDanger?.(t('notifications.markAllAsReadError'))
  }
}

// Unmuting is a click, so it is where the browser can be asked.
function toggleMuted() {
  notifications.toggleMuted()
  if (!notifications.muted) desktopPermission.request()
}

const menuItems = computed(() => [
  {
    label: t('notifications.markAllAsRead'),
    icon: 'pi pi-check-circle',
    disabled: !notifications.hasUnread,
    command: markAllAsRead,
  },
  {
    label: t(notifications.muted ? 'notifications.unmuteHere' : 'notifications.muteHere'),
    icon: notifications.muted ? 'pi pi-bell' : 'pi pi-bell-slash',
    command: toggleMuted,
  },
])
</script>
