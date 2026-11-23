<template>
  <div class="flex h-full min-h-0 flex-col" data-testid="messaging-rooms">
    <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
      <Button
        :label="t('messaging.new.action')"
        icon="pi pi-plus"
        severity="secondary"
        outlined
        size="small"
        v-if="mayStart"
        class="flex-1"
        data-testid="messaging-new"
        @click="newOpen = true"
      />
      <Button
        v-if="collapseIcon"
        :icon="collapseIcon"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        class="shrink-0"
        :aria-label="t('messaging.list.hide')"
        v-tooltip.bottom="{ value: t('messaging.list.hide'), showDelay: 500 }"
        data-testid="messaging-list-collapse"
        @click="emit('close')"
      />
    </div>

    <div ref="listEl" class="flex-1 min-h-0 overflow-y-auto py-1">
      <CLoadingState v-if="!chat.loaded && !failed" size="sm" />
      <CErrorState v-else-if="failed" bare retry @retry="load" />
      <div v-else-if="chat.rooms.length === 0" class="p-4 text-sm text-muted-color text-center">
        {{ t(mayStart ? 'messaging.list.empty' : 'messaging.list.emptyNoStart') }}
      </div>

      <template v-for="group in groups" :key="group.key">
        <div class="px-3 pt-3 pb-1 text-xs font-semibold uppercase text-muted-color">
          {{ group.label }}
        </div>
        <div
          v-for="row in group.rows"
          :key="row.roomID"
          class="mx-1.5 flex items-center gap-2 rounded-border px-2 py-1.5 cursor-pointer"
          :class="row.active ? 'bg-highlight' : 'hover:bg-emphasis'"
          role="button"
          tabindex="0"
          :aria-current="row.active ? 'true' : undefined"
          v-tooltip.right="faded.has(row.roomID) ? { value: row.title, showDelay: 500 } : undefined"
          :data-room-id="row.roomID"
          :data-faded="faded.has(row.roomID) || undefined"
          data-testid="messaging-room"
          @click="pick(row.roomID)"
          @keydown.enter.prevent="pick(row.roomID)"
          @keydown.space.prevent="pick(row.roomID)"
          @contextmenu.prevent="openRoomMenu($event, row)"
        >
          <CMessagingRoomTile :room="row.room" />
          <div
            class="room-fade min-w-0 flex-1 overflow-hidden whitespace-nowrap text-sm"
            :class="
              row.muted
                ? 'font-normal text-muted-color'
                : row.unread
                  ? 'font-semibold'
                  : 'font-medium'
            "
            data-testid="messaging-room-title"
          >
            {{ row.title }}
          </div>
          <i
            v-if="row.muted"
            class="pi pi-bell-slash shrink-0 text-xs text-muted-color"
            role="img"
            :aria-label="t('messaging.details.notifications.mutedMarker')"
            v-tooltip.top="{
              value: t('messaging.details.notifications.mutedMarker'),
              showDelay: 300,
            }"
            data-testid="messaging-room-muted"
          />
          <span
            v-if="row.muted && row.unread"
            class="muted-dot shrink-0"
            role="img"
            :aria-label="t('messaging.details.notifications.unreadMuted')"
            data-testid="messaging-room-unread-muted"
          />
          <span
            v-if="row.mentioned && !row.muted"
            class="mention-marker"
            role="img"
            :aria-label="t('messaging.mentions.marker')"
            v-tooltip.top="{ value: t('messaging.mentions.marker'), showDelay: 300 }"
            data-testid="messaging-room-mentioned"
          >
            @
          </span>
          <CCount
            v-if="row.unread && !row.muted"
            :value="row.unread > 99 ? '99+' : row.unread"
            tone="attention"
            class="shrink-0"
            data-testid="messaging-room-unread"
          />
        </div>
      </template>
      <Menu ref="roomMenu" :model="roomMenuItems" :popup="true" data-testid="messaging-room-menu" />
    </div>

    <CMessagingNewDialog
      v-if="newOpen"
      v-model:visible="newOpen"
      @created="emit('select', $event)"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { useNotificationsStore } from '../../stores/useNotificationsStore'
import { useUserStore } from '../../stores/useUserStore'
import CMessagingRoomTile from './CMessagingRoomTile.vue'
import CCount from '../chip/CCount.vue'
import CErrorState from '../CErrorState.vue'
import CLoadingState from '../CLoadingState.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import { isDirect, roomTitle } from './rooms'
import { useMessagingStarts } from './starts'

// The rooms and private conversations the person is in, most recently written
// first, each with what is unread. A pick becomes the conversation every
// messaging screen shows.
defineOptions({ name: 'CMessagingRooms' })

defineProps({
  // The icon that folds the list away, pointing where it goes; none for a
  // list that stays.
  collapseIcon: {
    type: String,
    default: '',
  },
})

const emit = defineEmits<{
  (_e: 'select', _roomID: string): void
  (_e: 'close'): void
}>()

const { t, locale } = useI18n()
const chat = useChatStore()
const { any: mayStart } = useMessagingStarts()
const users = useUserStore()
const notifications = useNotificationsStore()

// The rooms with a mention the person has not read: their unread bells.
const mentionedRooms = computed(
  () =>
    new Set(
      notifications.notifications
        .filter((n: any) => !n.readAt && n.chat?.roomID && !n.chat.message)
        .map((n: any) => String(n.chat.roomID)),
    ),
)
const $Auth = inject<any>('$Auth', null)
const me = computed(() => String($Auth?.user?.userID || ''))

// A row's own menu, on a right click: mute the conversation or take that back.
const roomMenu = ref<any>(null)
const roomMenuItems = ref<any[]>([])
function openRoomMenu(event: Event, row: { roomID: string; muted: boolean; room: any }) {
  roomMenuItems.value = [
    {
      label: t(`messaging.details.notifications.${row.muted ? 'unmute' : 'mute'}`),
      icon: row.muted ? 'pi pi-bell' : 'pi pi-bell-slash',
      command: () =>
        chat
          .setNotifications(row.roomID, row.muted ? 'mentions' : 'muted', row.room?.email !== false)
          .catch(() => {}),
    },
  ]
  roomMenu.value?.show(event)
}

const newOpen = ref(false)
const failed = ref(false)

async function load() {
  failed.value = false
  try {
    await chat.loadRooms()
  } catch {
    failed.value = true
  }
}

onMounted(() => {
  if (!chat.loaded && !chat.loading) load()
})

// The people the list names, fetched when the shell has not cached them.
watch(
  () => chat.rooms.flatMap(r => (r.members || []).map((m: any) => String(m.userID))).join(),
  ids => {
    if (!ids) return
    Promise.resolve()
      .then(() => users.resolveUsers(ids.split(',')))
      .catch(() => {})
  },
  { immediate: true },
)

function rowOf(room: any) {
  return {
    roomID: String(room.roomID),
    // drawn by its tile: a room's icon or initials, a conversation's people
    room,
    title:
      roomTitle(room, me.value, users.findByID, t('messaging.list.onlyYou'), locale.value) ||
      t('messaging.list.unnamed'),
    unread: room.unread || 0,
    muted: room.notify === 'muted',
    mentioned: mentionedRooms.value.has(String(room.roomID)),
    active: String(room.roomID) === chat.activeRoomID,
  }
}

const groups = computed(() =>
  [
    { key: 'room', label: t('messaging.list.rooms'), rows: [] as ReturnType<typeof rowOf>[] },
    { key: 'direct', label: t('messaging.list.private'), rows: [] as ReturnType<typeof rowOf>[] },
  ]
    .map(g => ({
      ...g,
      rows: chat.sortedRooms.filter(r => isDirect(r) === (g.key === 'direct')).map(rowOf),
    }))
    .filter(g => g.rows.length > 0),
)

// The rows whose name is longer than its line, so fades: each shows its whole
// name in a tooltip. Measured whenever the list or its width changes.
const listEl = ref<HTMLElement | null>(null)
const faded = ref(new Set<string>())

function measure() {
  const next = new Set<string>()
  listEl.value?.querySelectorAll<HTMLElement>('[data-testid="messaging-room"]').forEach(row => {
    const name = row.querySelector<HTMLElement>('[data-testid="messaging-room-title"]')
    if (name && name.scrollWidth > name.clientWidth) next.add(String(row.dataset.roomId))
  })
  faded.value = next
}

watch(groups, () => nextTick(measure), { flush: 'post' })

let resizes: ResizeObserver | undefined
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !listEl.value) return
  resizes = new ResizeObserver(measure)
  resizes.observe(listEl.value)
})
onBeforeUnmount(() => resizes?.disconnect())

function pick(roomID: string) {
  chat.activeRoomID = roomID
  emit('select', roomID)
}
</script>

<style scoped>
/* A name longer than its row fades out instead of being cut with an ellipsis. */
.room-fade {
  mask-image: linear-gradient(to right, #000 calc(100% - 2rem), transparent);
}

/* A room that mentions the person: an outlined @ in the room's colour, before
   the unread count. */
.muted-dot {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 999px;
  background-color: var(--p-text-muted-color);
}
.mention-marker {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  min-width: 1.25rem;
  height: 1.25rem;
  border: 1.5px solid var(--p-primary-color);
  border-radius: 999px;
  color: var(--p-primary-color);
  font-size: 0.75rem;
  font-weight: 600;
  line-height: 1;
}
</style>
