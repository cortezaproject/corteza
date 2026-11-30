<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.messaging.area.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div class="flex gap-4 h-full min-h-0 items-start" data-testid="admin-messaging-rooms">
      <div class="flex-1 min-w-0 h-full">
        <CResourceList
          ref="listRef"
          primary-key="roomID"
          resource="system:chat-room"
          :title="$t('system.messaging.area.title')"
          :description="$t('system.messaging.area.description')"
          :fields="fields"
          :items="shown"
          :filter="filter"
          :filter-defaults="FILTER_DEFAULTS"
          :filter-labels="filterLabels"
          :sorting="sorting"
          :pagination="{ limit: shown.length || 1, total: shown.length, page: 1 }"
          :loading="loading"
          :action-items="actionItems"
          :row-class="rowClass"
          hide-pagination
          :translations="{
            searchPlaceholder: $t('system.messaging.rooms.search'),
            showingPagination: 'general.resourceList.pagination.showing',
            singlePluralPagination: 'general.resourceList.pagination.single',
            prevPagination: $t('general.resourceList.pagination.prev'),
            nextPagination: $t('general.resourceList.pagination.next'),
            recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
            resourceSingle: $t('general.label.conversation.single'),
            resourcePlural: $t('general.label.conversation.plural'),
          }"
          clickable
          class="h-full"
          @update:filter="setFilter"
          @sort="onSort"
          @row-click="({ data }) => open(data.roomID)"
        >
          <template #tabs>
            <MessagingTabs />
          </template>

          <template #filter>
            <Button
              :label="$t('general.filter.label')"
              icon="pi pi-filter"
              severity="secondary"
              size="small"
              outlined
              data-testid="admin-messaging-rooms-filter"
              @click="filterMenu.toggle($event)"
            />
          </template>

          <template #body-name="{ data }">
            <div class="flex items-center gap-3 min-w-0">
              <CMessagingRoomTile :room="data" />
              <div class="flex flex-col min-w-0">
                <span class="whitespace-normal break-words" data-testid="admin-messaging-room-name">
                  {{ titleOf(data) }}
                </span>
                <span v-if="data.meta?.topic" class="text-caption whitespace-normal break-words">
                  {{ data.meta.topic }}
                </span>
              </div>
            </div>
          </template>

          <template #body-kind="{ data }">
            <CTypeChip
              :icon="isPrivate(data) ? 'pi pi-users' : ROOM_KIND.icon"
              :label="$t(`system.messaging.rooms.kinds.${data.kind}`)"
            />
          </template>

          <template #body-people="{ data }">
            <CAvatarStack :people="avatarsOf(data)" :max="4" size="sm" />
          </template>

          <template #body-lastMessageAt="{ data }">
            <span class="whitespace-nowrap">
              {{
                data.lastMessageAt
                  ? relativeTime(data.lastMessageAt, locale)
                  : $t('system.messaging.rooms.nothingYet')
              }}
            </span>
          </template>

          <template #body-messages="{ data }">
            <span class="tabular-nums">
              {{ Number(data.messages || 0).toLocaleString(locale) }}
            </span>
          </template>

          <template #body-fileBytes="{ data }">
            <span
              class="tabular-nums whitespace-nowrap"
              :class="{ 'text-muted-color': !data.files }"
            >
              {{ data.files ? fileSize(data.fileBytes, locale) : '—' }}
            </span>
          </template>

          <template #body-status="{ data }">
            <CPill :tone="STATUS_TONES[statusOf(data)]" data-testid="admin-messaging-room-status">
              {{ $t(`system.messaging.rooms.status.${statusOf(data)}`) }}
            </CPill>
          </template>
        </CResourceList>

        <Popover ref="filterMenu">
          <div class="flex flex-col gap-4 p-2 w-64" data-testid="admin-messaging-rooms-filters">
            <CFormGroup
              :label="$t('system.messaging.rooms.filter.kind')"
              input-id="admin-messaging-filter-kind"
            >
              <CInputSelect
                :model-value="filter.kind"
                input-id="admin-messaging-filter-kind"
                :options="kindOptions"
                option-label="label"
                option-value="value"
                @update:model-value="setFilter({ ...filter, kind: $event || '' })"
              />
            </CFormGroup>
            <CFormGroup
              :label="$t('system.messaging.rooms.filter.status')"
              input-id="admin-messaging-filter-status"
            >
              <CInputSelect
                :model-value="filter.status"
                input-id="admin-messaging-filter-status"
                :options="statusOptions"
                option-label="label"
                option-value="value"
                data-testid="admin-messaging-filter-status"
                @update:model-value="setFilter({ ...filter, status: $event || '' })"
              />
            </CFormGroup>
          </div>
        </Popover>
      </div>

      <RoomPane
        v-if="openId"
        :key="openId"
        :id="openId"
        class="w-[380px] shrink-0"
        @close="close"
        @changed="onChanged"
        @history="openHistory"
        @delete="askDelete"
        @restore="restore"
        @purge="askPurge"
      />
    </div>
  </CViewContainer>

  <CDialog
    :visible="!!purging"
    :title="$t('system.messaging.rooms.purge.title')"
    size="sm"
    @update:visible="v => (v ? null : (purging = null))"
  >
    <div class="flex flex-col gap-3" data-testid="admin-messaging-purge">
      <p class="whitespace-normal break-words">
        {{ $t('system.messaging.rooms.purge.message', { name: purging ? titleOf(purging) : '' }) }}
      </p>
      <CFormGroup
        :label="$t('system.messaging.rooms.purge.confirm', { word: purgeWord })"
        input-id="admin-messaging-purge-word"
      >
        <InputText
          id="admin-messaging-purge-word"
          v-model="purgeTyped"
          class="w-full"
          autocomplete="off"
          data-testid="admin-messaging-purge-word"
        />
      </CFormGroup>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="purging = null"
        />
        <Button
          :label="$t('system.messaging.rooms.purge.accept')"
          severity="danger"
          size="small"
          :disabled="purgeTyped.trim() !== purgeWord"
          :loading="purgeBusy"
          data-testid="admin-messaging-purge-accept"
          @click="purge"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  components,
  fileSize,
  resourceKind,
  useConfirmDelete,
  userAvatarPerson,
  useUserStore,
} from '@planetcrust/human-vue'
import { useOpenPanel } from '../../../../project/composables/useOpenPanel'
import { relativeTime } from '../../../../project/utils/time'
import MessagingTabs from './MessagingTabs.vue'
import RoomPane from './RoomPane.vue'
import { STATUS_TONES, conversationTitle, isPrivate, lastActive, peopleOf, statusOf } from './rooms'

// Every room and private conversation on the instance: who is in it, when
// it was last written to, how many messages and how much in files, and its
// state. A row opens in the pane beside the list. Never what anyone wrote.
const {
  CAvatarStack,
  CDialog,
  CInputSelect,
  CMessagingRoomTile,
  CPill,
  CResourceList,
  CTypeChip,
  CViewContainer,
} = components

const ROOM_KIND = resourceKind('system:chat-room')
const FILTER_DEFAULTS = Object.freeze({ query: '', kind: '', status: '' })

const { t, locale } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')
const users = useUserStore()
const { confirmDelete } = useConfirmDelete()
const { openId, open, close } = useOpenPanel()

const listRef = ref()
const filterMenu = ref()
const rooms = ref([])
const loading = ref(false)
const filter = reactive({ ...FILTER_DEFAULTS })
const sorting = reactive({ sortBy: 'lastMessageAt', sortDesc: true })

// With a conversation open beside it, the list keeps what tells rows apart.
const NARROW = ['name', 'kind', 'status']
const fields = computed(() => allFields.value.filter(f => !openId.value || NARROW.includes(f.key)))
const allFields = computed(() => [
  { key: 'name', sortable: true, header: t('system.messaging.rooms.columns.name') },
  { key: 'kind', header: t('system.messaging.rooms.columns.kind'), wrap: false },
  { key: 'people', header: t('system.messaging.rooms.columns.people'), wrap: false },
  {
    key: 'lastMessageAt',
    sortable: true,
    header: t('system.messaging.rooms.columns.lastMessage'),
    wrap: false,
  },
  {
    key: 'messages',
    sortable: true,
    header: t('system.messaging.rooms.columns.messages'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
    wrap: false,
  },
  {
    key: 'fileBytes',
    sortable: true,
    header: t('system.messaging.rooms.columns.files'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
    wrap: false,
  },
  { key: 'status', header: t('system.messaging.rooms.columns.status'), wrap: false },
])

const kindOptions = computed(() => [
  { value: '', label: t('system.messaging.rooms.filter.anyKind') },
  { value: 'room', label: t('system.messaging.rooms.kinds.room') },
  { value: 'direct', label: t('system.messaging.rooms.kinds.direct') },
])
const statusOptions = computed(() => [
  { value: '', label: t('system.messaging.rooms.filter.anyStatus') },
  ...['noOwner', 'quiet', 'deleted'].map(value => ({
    value,
    label: t(`system.messaging.rooms.status.${value}`),
  })),
])
const filterLabels = computed(() => ({
  kind: {
    label: t('system.messaging.rooms.filter.kind'),
    value: v => t(`system.messaging.rooms.kinds.${v}`),
  },
  status: {
    label: t('system.messaging.rooms.filter.status'),
    value: v => t(`system.messaging.rooms.status.${v}`),
  },
}))

const findUser = id => users.findByID(id)
const titleOf = r =>
  conversationTitle(r, findUser, locale.value, t('system.messaging.rooms.private'))
const avatarsOf = r =>
  (r.members || []).map(m => {
    const u = users.findByID(String(m.userID))
    return u
      ? userAvatarPerson($SystemAPI?.baseURL || '', u)
      : { id: String(m.userID), name: m.name || '' }
  })
const rowClass = r => (r.deletedAt ? 'opacity-70' : '')

const SORTERS = {
  name: r => titleOf(r).toLocaleLowerCase(locale.value),
  lastMessageAt: r => Date.parse(lastActive(r) || '') || 0,
  messages: r => Number(r.messages || 0),
  fileBytes: r => Number(r.fileBytes || 0),
}
const shown = computed(() => {
  const by = SORTERS[sorting.sortBy] || SORTERS.lastMessageAt
  const dir = sorting.sortDesc ? -1 : 1
  return [...rooms.value].sort((a, b) => {
    const x = by(a)
    const y = by(b)
    return x < y ? -dir : x > y ? dir : 0
  })
})

function onSort({ sortField }) {
  if (!sortField) return
  if (sorting.sortBy === sortField) sorting.sortDesc = !sorting.sortDesc
  else Object.assign(sorting, { sortBy: sortField, sortDesc: sortField !== 'name' })
}

let seq = 0
async function load() {
  const mine = ++seq
  loading.value = true
  try {
    const { set = [] } = await $SystemAPI.chatAdminRoomList({ ...filter })
    // names first: a private conversation's tile draws its people once
    await users.resolveUsers(peopleOf(set)).catch(() => {})
    if (mine !== seq) return
    rooms.value = set
  } catch (e) {
    if (mine === seq) $toast.toastErrorHandler(t('system.messaging.rooms.loadFailed'))(e)
  } finally {
    if (mine === seq) loading.value = false
  }
}

let typing
function setFilter(next) {
  const queryOnly =
    next.query !== filter.query && next.kind === filter.kind && next.status === filter.status
  Object.assign(filter, { ...FILTER_DEFAULTS, ...next })
  clearTimeout(typing)
  if (queryOnly) typing = setTimeout(load, 250)
  else load()
}

// A row in the list stands for the room as the pane last changed it.
function onChanged(room) {
  if (!room) return load()
  const i = rooms.value.findIndex(r => r.roomID === room.roomID)
  const belongs = filter.status === 'deleted' ? !!room.deletedAt : !room.deletedAt
  if (i >= 0 && belongs) rooms.value.splice(i, 1, room)
  else load()
}

function openHistory(r) {
  router.push({
    name: 'system.actionLog',
    query: { resource: `corteza::system:chat-room/${r.roomID}` },
  })
}

function askDelete(r) {
  confirmDelete({
    header: t('system.messaging.rooms.delete.title'),
    message: t(`system.messaging.rooms.delete.message.${r.kind}`, { name: titleOf(r) }),
    onConfirm: async () => {
      try {
        onChanged(await $SystemAPI.chatAdminRoomDelete({ roomID: r.roomID }))
        $toast.toastSuccess(t('system.messaging.rooms.delete.done'))
      } catch (e) {
        $toast.toastErrorHandler(t('system.messaging.rooms.delete.failed'))(e)
      }
    },
  })
}

async function restore(r) {
  try {
    onChanged(await $SystemAPI.chatAdminRoomUndelete({ roomID: r.roomID }))
    $toast.toastSuccess(t('system.messaging.rooms.restore.done'))
  } catch (e) {
    $toast.toastErrorHandler(t('system.messaging.rooms.restore.failed'))(e)
  }
}

const purging = ref(null)
const purgeTyped = ref('')
const purgeBusy = ref(false)
// What is typed to erase: a room's name, or the word for a private one.
const purgeWord = computed(() =>
  purging.value && !isPrivate(purging.value)
    ? purging.value.name
    : t('system.messaging.rooms.purge.word'),
)

function askPurge(r) {
  purgeTyped.value = ''
  purging.value = r
}

async function purge() {
  const r = purging.value
  if (!r) return
  purgeBusy.value = true
  try {
    await $SystemAPI.chatAdminRoomPurge({ roomID: r.roomID })
    purging.value = null
    if (openId.value === r.roomID) close()
    rooms.value = rooms.value.filter(x => x.roomID !== r.roomID)
    $toast.toastSuccess(t('system.messaging.rooms.purge.done'))
  } catch (e) {
    $toast.toastErrorHandler(t('system.messaging.rooms.purge.failed'))(e)
  } finally {
    purgeBusy.value = false
  }
}

function actionItems(r) {
  const hide = () => listRef.value?.hideActionsMenu?.()
  const items = [
    {
      label: t('system.messaging.rooms.actions.open'),
      icon: 'pi pi-pencil',
      command: () => (hide(), open(r.roomID)),
    },
    {
      label: t('system.messaging.rooms.actions.history'),
      icon: 'pi pi-history',
      command: () => (hide(), openHistory(r)),
    },
  ]
  if (r.deletedAt) {
    items.push(
      {
        label: t('system.messaging.rooms.actions.restore'),
        icon: 'pi pi-replay',
        command: () => (hide(), restore(r)),
      },
      {
        label: t('system.messaging.rooms.actions.purge'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => (hide(), askPurge(r)),
      },
    )
  } else {
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => (hide(), askDelete(r)),
    })
  }
  return items
}

watch(openId, id => {
  if (id && !rooms.value.some(r => r.roomID === id) && filter.status !== 'deleted') {
    // a link to a room the list does not show, a deleted one most likely
    $SystemAPI
      .chatAdminRoomRead({ roomID: id })
      .then(r => r?.deletedAt && setFilter({ ...filter, status: 'deleted' }))
      .catch(() => {})
  }
})

onMounted(load)
</script>
