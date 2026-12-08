<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.messaging.area.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div class="h-full" data-testid="admin-messaging-files">
      <CResourceList
        ref="listRef"
        primary-key="attachmentID"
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
        hide-pagination
        :translations="{
          searchPlaceholder: $t('system.messaging.files.search'),
          showingPagination: 'general.resourceList.pagination.showing',
          singlePluralPagination: 'general.resourceList.pagination.single',
          prevPagination: $t('general.resourceList.pagination.prev'),
          nextPagination: $t('general.resourceList.pagination.next'),
          recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
          resourceSingle: $t('general.label.file.single'),
          resourcePlural: $t('general.label.file.plural'),
        }"
        class="h-full"
        @update:filter="setFilter"
        @sort="onSort"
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
            data-testid="admin-messaging-files-filter"
            @click="filterMenu.toggle($event)"
          />
        </template>

        <template #body-type="{ data }">
          <div class="flex items-center gap-2 min-w-0">
            <CTypeChip :icon="FILE_KIND.icon" :label="data.type || $t('messaging.files.file')" />
            <span
              class="whitespace-normal break-words first-letter:uppercase"
              data-testid="admin-messaging-file-kind"
            >
              {{ kindOf(data) }}
            </span>
          </div>
        </template>

        <template #body-room="{ data }">
          <span v-if="!data.messageID" class="text-muted-color whitespace-normal break-words">
            {{ $t('system.messaging.files.unsentIn', { room: placeOf(data) }) }}
          </span>
          <CNewTabLink
            v-else
            :to="{ name: 'system.messaging.rooms', query: { panel: data.roomID } }"
            class="whitespace-normal break-words hover:underline"
          >
            {{ placeOf(data) }}
          </CNewTabLink>
        </template>

        <template #body-ownerID="{ data }">
          <CUserAvatar :user-i-d="String(data.ownerID)" with-name size="xs" />
        </template>

        <template #body-size="{ data }">
          <span class="tabular-nums whitespace-nowrap">{{ fileSize(data.size, locale) }}</span>
        </template>

        <template #body-createdAt="{ data }">
          <span class="whitespace-nowrap">{{ formatDate(data.createdAt, locale) }}</span>
        </template>
      </CResourceList>

      <Popover ref="filterMenu">
        <div class="flex flex-col gap-4 p-2 w-64" data-testid="admin-messaging-files-filters">
          <CFormGroup
            :label="$t('system.messaging.files.filter.size')"
            input-id="admin-messaging-filter-size"
          >
            <CInputSelect
              :model-value="filter.minSize"
              input-id="admin-messaging-filter-size"
              :options="sizeOptions"
              option-label="label"
              option-value="value"
              @update:model-value="setFilter({ ...filter, minSize: $event || '' })"
            />
          </CFormGroup>
          <CInputToggleCard
            :model-value="filter.unsent"
            :label="$t('system.messaging.files.filter.unsent.label')"
            :description="$t('system.messaging.files.filter.unsent.description')"
            data-testid="admin-messaging-filter-unsent"
            @update:model-value="setFilter({ ...filter, unsent: !!$event })"
          />
        </div>
      </Popover>
    </div>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  components,
  fileSize,
  resourceKind,
  roomTitle,
  useConfirmDelete,
  useUserStore,
} from '@planetcrust/human-vue'
import { formatDate } from '../../../../project/utils/time'
import MessagingTabs from './MessagingTabs.vue'
import { fileKind } from './rooms'

// Every file sent or uploaded in Messaging: its name and type, where and by
// whom it was sent, its size and date. A file can be deleted; its message
// then says it was removed. Never a file's contents.
const {
  CInputSelect,
  CInputToggleCard,
  CNewTabLink,
  CResourceList,
  CTypeChip,
  CUserAvatar,
  CViewContainer,
} = components

const FILE_KIND = resourceKind('system:attachment')
const FILTER_DEFAULTS = Object.freeze({ query: '', minSize: '', unsent: false })
const MB = 1024 * 1024

const { t, locale } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')
const users = useUserStore()
const { confirmDelete } = useConfirmDelete()

const listRef = ref()
const filterMenu = ref()
const files = ref([])
const loading = ref(false)
const filter = reactive({ ...FILTER_DEFAULTS })
const sorting = reactive({ sortBy: 'size', sortDesc: true })

const fields = computed(() => [
  { key: 'type', header: t('system.messaging.files.columns.name') },
  { key: 'room', header: t('system.messaging.files.columns.room') },
  { key: 'ownerID', header: t('system.messaging.files.columns.owner'), wrap: false },
  {
    key: 'size',
    sortable: true,
    header: t('system.messaging.files.columns.size'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
    wrap: false,
  },
  {
    key: 'createdAt',
    sortable: true,
    header: t('system.messaging.files.columns.sent'),
    wrap: false,
  },
])

const sizeOptions = computed(() => [
  { value: '', label: t('system.messaging.files.filter.anySize') },
  ...[1, 10, 20].map(n => ({
    value: String(n * MB),
    label: t('system.messaging.files.filter.atLeast', { n }),
  })),
])
const filterLabels = computed(() => ({
  minSize: {
    label: t('system.messaging.files.filter.size'),
    value: v => t('system.messaging.files.filter.atLeast', { n: Math.round(Number(v) / MB) }),
  },
  unsent: {
    label: t('system.messaging.files.filter.unsent.label'),
    value: () => t('system.messaging.files.filter.unsent.chip'),
  },
}))

// The kind of file in words: "PNG image", "Spreadsheet".
const kindOf = f =>
  t(`system.messaging.files.kinds.${fileKind(f.type, f.mimetype)}`, { type: f.type })

// A room by its name, a private conversation by its people.
const placeOf = f =>
  f.roomKind === 'direct'
    ? roomTitle(
        { kind: 'direct', members: (f.people || []).map(userID => ({ userID })) },
        '',
        id => users.findByID(id),
        '',
        locale.value,
      ) || t('system.messaging.rooms.private')
    : f.roomName || t('system.messaging.files.unknownRoom')

const SORTERS = {
  size: f => Number(f.size || 0),
  createdAt: f => Date.parse(f.createdAt || '') || 0,
}
const shown = computed(() => {
  const by = SORTERS[sorting.sortBy] || SORTERS.size
  const dir = sorting.sortDesc ? -1 : 1
  return [...files.value].sort((a, b) => {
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
    const { set = [] } = await $SystemAPI.chatAdminFileList({
      query: filter.query || undefined,
      minSize: filter.minSize || undefined,
      unsent: filter.unsent || undefined,
    })
    if (mine !== seq) return
    files.value = set
    const people = new Set([
      ...set.map(f => String(f.ownerID)),
      ...set.flatMap(f => f.people || []),
    ])
    users.resolveUsers([...people]).catch(() => {})
  } catch (e) {
    if (mine === seq) $toast.toastErrorHandler(t('system.messaging.files.loadFailed'))(e)
  } finally {
    if (mine === seq) loading.value = false
  }
}

let typing
function setFilter(next) {
  const queryOnly =
    next.query !== filter.query && next.minSize === filter.minSize && next.unsent === filter.unsent
  Object.assign(filter, { ...FILTER_DEFAULTS, ...next })
  clearTimeout(typing)
  if (queryOnly) typing = setTimeout(load, 250)
  else load()
}

function askDelete(f) {
  confirmDelete({
    header: t('system.messaging.files.delete.title'),
    message: t(
      f.messageID ? 'system.messaging.files.delete.sent' : 'system.messaging.files.delete.unsent',
      {
        kind: kindOf(f),
        size: fileSize(f.size, locale.value),
        person: users.findByID(String(f.ownerID))?.name || t('system.messaging.files.someone'),
        room: placeOf(f),
        date: formatDate(f.createdAt, locale.value),
      },
    ),
    onConfirm: async () => {
      try {
        await $SystemAPI.chatAdminFileDelete({ attachmentID: f.attachmentID })
        files.value = files.value.filter(x => x.attachmentID !== f.attachmentID)
        $toast.toastSuccess(t('system.messaging.files.delete.done'))
      } catch (e) {
        $toast.toastErrorHandler(t('system.messaging.files.delete.failed'))(e)
      }
    },
  })
}

function actionItems(f) {
  const hide = () => listRef.value?.hideActionsMenu?.()
  const items = []
  if (f.messageID) {
    items.push({
      label: t('system.messaging.files.actions.room'),
      icon: 'pi pi-comments',
      command: () => (
        hide(),
        router.push({ name: 'system.messaging.rooms', query: { panel: f.roomID } })
      ),
    })
  }
  items.push({
    label: t('general.label.delete'),
    icon: 'pi pi-trash',
    class: 'text-red-500',
    command: () => (hide(), askDelete(f)),
  })
  return items
}

onMounted(load)
</script>
