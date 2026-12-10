<template>
  <div class="flex h-full min-h-0 flex-col" data-testid="messaging-rooms">
    <div class="flex items-center gap-2 px-3 h-[48px] border-b border-surface shrink-0">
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
        size="small"
        class="!w-8 !h-8 shrink-0"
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
          class="room-row mx-1.5 flex items-center gap-2 rounded-border px-2 py-1.5 cursor-pointer"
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
          <CMessagingRoomTile :room="row.room" live />
          <div
            class="room-fade min-w-0 flex-1 overflow-hidden whitespace-nowrap text-sm"
            :class="
              row.muted
                ? 'font-normal text-muted-color'
                : row.unread || row.marked
                  ? 'font-semibold'
                  : 'font-normal'
            "
            data-testid="messaging-room-title"
          >
            {{ row.title }}
          </div>
          <!-- What the row has to say, in the place its two buttons take
               while it is under the pointer or reached by keyboard -->
          <span class="row-marks">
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
              :value="row.unread > 9 ? '9+' : row.unread"
              tone="primary"
              class="shrink-0"
              data-testid="messaging-room-unread"
            />
            <span
              v-else-if="row.marked && !row.muted"
              class="marked-dot shrink-0"
              role="img"
              :aria-label="t('messaging.menu.markedUnread')"
              data-testid="messaging-room-marked-unread"
            />
          </span>
          <!-- ⋯ for what else the room offers, then the bell for how loudly
               it reaches the person; a muted room keeps its crossed bell -->
          <span class="row-acts" :class="{ 'is-muted': row.muted }">
            <button
              type="button"
              class="row-act act-more"
              :aria-label="t('messaging.menu.options')"
              aria-haspopup="menu"
              v-tooltip.top="{ value: t('messaging.menu.options'), showDelay: 500 }"
              data-testid="messaging-room-options"
              @click.stop="openRoomMenu($event, row)"
              @keydown.enter.stop
              @keydown.space.stop
            >
              <i class="pi pi-ellipsis-h" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="row-act act-bell"
              :aria-label="
                row.muted
                  ? t('messaging.details.notifications.mutedMarker')
                  : t('messaging.menu.notifications')
              "
              aria-haspopup="menu"
              v-tooltip.top="{
                value: row.muted
                  ? t('messaging.details.notifications.mutedMarker')
                  : t('messaging.menu.notifications'),
                showDelay: 500,
              }"
              :data-testid="row.muted ? 'messaging-room-muted' : 'messaging-room-bell'"
              @click.stop="openBellMenu($event, row)"
              @keydown.enter.stop
              @keydown.space.stop
            >
              <i :class="row.muted ? 'pi pi-bell-slash' : 'pi pi-bell'" aria-hidden="true" />
            </button>
          </span>
        </div>
      </template>
      <Menu ref="roomMenu" :model="roomMenuItems" :popup="true" data-testid="messaging-room-menu">
        <template #item="{ item, props: bound }">
          <a
            v-bind="bound.action"
            class="flex items-center gap-2"
            :class="item.key === 'leave' ? 'text-red-600 dark:text-red-400' : ''"
            :data-menu-item="item.key"
          >
            <i :class="item.icon" aria-hidden="true" />
            <span class="flex-1 whitespace-normal break-words">{{ item.label }}</span>
            <i v-if="item.checked" class="pi pi-check text-primary" aria-hidden="true" />
          </a>
        </template>
      </Menu>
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
import ToastEventBus from 'primevue/toasteventbus'
import { useChatStore } from '../../stores/useChatStore'
import { useNotificationsStore } from '../../stores/useNotificationsStore'
import { useUserStore } from '../../stores/useUserStore'
import CMessagingRoomTile from './CMessagingRoomTile.vue'
import CCount from '../chip/CCount.vue'
import CErrorState from '../CErrorState.vue'
import CLoadingState from '../CLoadingState.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import { isDirect, ownName, roomTitle } from './rooms'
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
// The reader's conversation with only themselves, by their name.
const ownTitle = computed(() =>
  t('messaging.list.you', {
    name: ownName(me.value, users.findByID, $Auth?.user) || t('messaging.you'),
  }),
)

// A row's two menus share one popup: ⋯ (and a right click) for what else
// the room offers, the bell for how loudly it reaches the person. An item the
// person may not use is left out.
type Row = ReturnType<typeof rowOf>
const roomMenu = ref<any>(null)
const roomMenuItems = ref<any[]>([])
const quietly = (work: Promise<unknown>) => work.catch(() => {})

function showMenu(event: Event, items: any[]) {
  roomMenuItems.value = items
  roomMenu.value?.hide()
  nextTick(() => roomMenu.value?.show(event))
}

function openRoomMenu(event: Event, row: Row) {
  const room = row.room
  const items: any[] = []
  if (row.unread || row.marked) {
    items.push({
      key: 'mark-read',
      label: t('messaging.menu.markRead'),
      icon: 'pi pi-envelope',
      command: () => quietly(chat.markRead(row.roomID)),
    })
  } else if (room.lastSeq) {
    items.push({
      key: 'mark-unread',
      label: t('messaging.menu.markUnread'),
      icon: 'pi pi-envelope',
      command: () => quietly(chat.markUnread(row.roomID)),
    })
  }
  if (room.canManageMembers) {
    items.push({
      key: 'invite',
      label: t('messaging.menu.invite'),
      icon: 'pi pi-user-plus',
      command: () => {
        chat.askDetails(row.roomID, 'people')
        emit('select', row.roomID)
      },
    })
  }
  if (room.canClose) {
    items.push(
      { separator: true },
      {
        key: 'close',
        label: t('messaging.menu.close'),
        icon: 'pi pi-eye-slash',
        command: () => closeRoom(row.roomID),
      },
    )
  }
  if (room.canLeave) {
    items.push(
      { separator: true },
      {
        key: 'leave',
        label: t('messaging.menu.leave'),
        icon: 'pi pi-sign-out',
        command: () => {
          chat.askDetails(row.roomID, 'leave')
          emit('select', row.roomID)
        },
      },
    )
  }
  showMenu(event, items)
}

// Closing says how the conversation comes back, or why it could not close.
async function closeRoom(roomID: string) {
  try {
    await chat.closeRoom(roomID)
    ToastEventBus.emit('add', {
      severity: 'success',
      summary: t('messaging.close.done'),
      detail: t('messaging.close.back'),
      life: 5000,
    })
  } catch (e: any) {
    ToastEventBus.emit('add', {
      severity: 'error',
      summary: t('messaging.close.failed'),
      detail: e?.message || '',
    })
  }
}

function openBellMenu(event: Event, row: Row) {
  const room = row.room
  const level = ['all', 'muted'].includes(room.notify) ? room.notify : 'mentions'
  const email = room.email !== false
  const set = (to: string, mail: boolean) => quietly(chat.setNotifications(row.roomID, to, mail))
  showMenu(event, [
    ...['all', 'mentions', 'muted'].map(to => ({
      key: `notify-${to}`,
      label: t(`messaging.details.notifications.${to}`),
      icon: to === 'all' ? 'pi pi-megaphone' : to === 'muted' ? 'pi pi-bell-slash' : 'pi pi-at',
      checked: level === to,
      disabled: to === 'all' && room.bellsOn === false,
      command: () => set(to, email),
    })),
    { separator: true },
    {
      key: 'notify-email',
      label: t('messaging.details.notifications.email'),
      icon: 'pi pi-envelope',
      checked: email && room.emailsOn !== false,
      disabled: room.emailsOn === false || level === 'muted',
      command: () => set(level, !email),
    },
  ])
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

// The people the list names, fetched when the store does not hold them.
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
      roomTitle(room, me.value, users.findByID, ownTitle.value, locale.value) ||
      t('messaging.list.unnamed'),
    unread: room.unread || 0,
    muted: room.notify === 'muted',
    marked: !!room.markedUnread,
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
/* A person's online dot is cut out of the row in the row's own colour. */
.room-row:hover {
  --avatar-ring: var(--p-content-hover-background);
}
.room-row[aria-current='true'] {
  --avatar-ring: var(--p-highlight-background);
}

/* A name longer than its row fades out instead of being cut with an ellipsis. */
.room-fade {
  mask-image: linear-gradient(to right, #000 calc(100% - 2rem), transparent);
}

/* A room that mentions the person: an outlined @ in the room's colour, before
   the unread count. */
/* The marks and the two buttons share the row's end: the buttons show on a
   row under the pointer or reached by keyboard, and the marks give way. A
   muted room's crossed bell always shows. */
.row-marks,
.row-acts {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.25rem;
}
.row-act {
  display: none;
  width: 1.5rem;
  height: 1.5rem;
  align-items: center;
  justify-content: center;
  padding: 0;
  font-size: 0.75rem;
  color: var(--p-text-muted-color);
  background: transparent;
  border: 0;
  border-radius: var(--p-border-radius-sm);
  cursor: pointer;
}
/* A row and its buttons ease in under the pointer; the buttons fade in as
   they appear, and hold still for reduced motion. A muted room's crossed
   bell is already there and does not. */
.room-row,
.row-act {
  transition: background-color 180ms cubic-bezier(0.2, 0, 0, 1);
}
.room-row:hover .row-acts:not(.is-muted) .row-act,
.room-row:hover .row-acts.is-muted .act-more,
.room-row:has(:focus-visible) .row-acts:not(.is-muted) .row-act,
.room-row:has(:focus-visible) .row-acts.is-muted .act-more {
  animation: row-act-in 180ms cubic-bezier(0.2, 0, 0, 1);
}
@keyframes row-act-in {
  from {
    opacity: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .room-row,
  .row-act {
    transition: none;
    animation: none !important;
  }
}
.row-act:hover,
.row-act:focus-visible {
  color: var(--p-text-color);
  background: color-mix(in srgb, var(--p-text-color) 10%, transparent);
}
.row-act:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: -2px;
}
.row-acts.is-muted .act-bell,
.room-row:hover .row-act,
.room-row:focus-visible .row-act,
.room-row:has(:focus-visible) .row-act {
  display: inline-flex;
}
.room-row:hover .row-marks,
.room-row:focus-visible .row-marks,
.room-row:has(:focus-visible) .row-marks {
  display: none;
}
.marked-dot {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 999px;
  background-color: var(--p-primary-color);
}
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
