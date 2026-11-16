<template>
  <div class="flex h-full min-h-0 flex-col" data-testid="messaging-rooms">
    <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
      <Button
        :label="t('messaging.new.action')"
        icon="pi pi-plus"
        severity="secondary"
        outlined
        size="small"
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

    <div class="flex-1 min-h-0 overflow-y-auto py-1">
      <CLoadingState v-if="!chat.loaded && !failed" size="sm" />
      <CErrorState v-else-if="failed" bare retry @retry="load" />
      <div v-else-if="chat.rooms.length === 0" class="p-4 text-sm text-muted-color text-center">
        {{ t('messaging.list.empty') }}
      </div>

      <template v-for="group in groups" :key="group.key">
        <div class="px-3 pt-3 pb-1 text-xs font-semibold uppercase text-muted-color">
          {{ group.label }}
        </div>
        <div
          v-for="row in group.rows"
          :key="row.roomID"
          class="mx-1.5 flex items-start gap-2 rounded-border px-2 py-1.5 cursor-pointer"
          :class="row.active ? 'bg-highlight' : 'hover:bg-emphasis'"
          role="button"
          tabindex="0"
          data-testid="messaging-room"
          @click="pick(row.roomID)"
          @keydown.enter.prevent="pick(row.roomID)"
        >
          <CUserAvatar v-if="row.avatarID" :userID="row.avatarID" size="sm" tooltip="" />
          <span
            v-else
            class="grid h-6 w-6 shrink-0 place-items-center rounded-md bg-emphasis text-muted-color"
            aria-hidden="true"
          >
            <i :class="row.direct ? 'pi pi-user' : 'pi pi-hashtag'" class="text-xs" />
          </span>
          <div class="min-w-0 flex-1">
            <div
              class="text-sm whitespace-normal break-words"
              :class="row.unread ? 'font-semibold' : 'font-medium'"
            >
              {{ row.title }}
            </div>
            <div v-if="row.preview" class="text-caption whitespace-normal break-words line-clamp-2">
              {{ row.preview }}
            </div>
          </div>
          <CCount
            v-if="row.unread"
            :value="row.unread > 99 ? '99+' : row.unread"
            tone="attention"
            class="shrink-0"
            data-testid="messaging-room-unread"
          />
        </div>
      </template>
    </div>

    <CMessagingNewDialog
      v-if="newOpen"
      v-model:visible="newOpen"
      @created="emit('select', $event)"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { useUserStore } from '../../stores/useUserStore'
import { userDisplayName } from '../../utils/avatars'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CCount from '../chip/CCount.vue'
import CErrorState from '../CErrorState.vue'
import CLoadingState from '../CLoadingState.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import { isDirect, messagePreview, otherMemberIDs, roomTitle } from './rooms'

// The rooms and private conversations the person is in, most recently written
// first, each with its last message and what is unread. A pick becomes the
// conversation every messaging screen shows.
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

const { t } = useI18n()
const chat = useChatStore()
const users = useUserStore()
const $Auth = inject<any>('$Auth', null)
const me = computed(() => String($Auth?.user?.userID || ''))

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
  const direct = isDirect(room)
  const others = otherMemberIDs(room, me.value)
  const last = room.lastMessage
  const text = last?.deletedAt ? t('messaging.thread.deleted') : messagePreview(last)
  const mine = last && String(last.createdBy) === me.value
  const author = mine
    ? t('messaging.you')
    : userDisplayName(users.findByID(String(last?.createdBy)))
  return {
    roomID: String(room.roomID),
    direct,
    // One other person is pictured; several, or a room, get the kind's mark.
    avatarID: direct && others.length === 1 ? others[0] : '',
    title:
      roomTitle(room, me.value, users.findByID, t('messaging.list.onlyYou')) ||
      t('messaging.list.unnamed'),
    preview: text ? (author ? `${author}: ${text}` : text) : '',
    unread: room.unread || 0,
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

function pick(roomID: string) {
  chat.activeRoomID = roomID
  emit('select', roomID)
}
</script>
