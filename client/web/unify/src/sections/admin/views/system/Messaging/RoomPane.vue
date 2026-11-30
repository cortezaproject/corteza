<template>
  <aside class="flex flex-col gap-3 min-w-0" data-testid="admin-messaging-room-pane">
    <CLoadingState v-if="!room && !failed" />
    <CErrorState
      v-else-if="failed"
      :message="$t('system.messaging.pane.loadFailed')"
      :detail="failed"
    />

    <template v-else>
      <CPageHeader>
        <template #tile>
          <CMessagingRoomTile :room="room" size="lg" />
        </template>
        <template #title>
          <span data-testid="admin-messaging-pane-title">{{ title }}</span>
        </template>
        <template #description>{{ subtitle }}</template>
        <template #actions>
          <Button
            v-if="savable"
            :label="$t('general.label.save')"
            icon="pi pi-check"
            size="small"
            :disabled="!dirty"
            :loading="saving"
            data-testid="admin-messaging-pane-save"
            @click="save"
          />
          <CItemMenu
            :items="menu"
            :label="$t('system.messaging.pane.menu')"
            test-id="admin-messaging-pane-menu"
            @select="i => i.run()"
          />
          <Button
            v-tooltip.bottom="$t('general.label.close')"
            :aria-label="$t('general.label.close')"
            icon="pi pi-times"
            severity="secondary"
            variant="text"
            rounded
            size="small"
            data-testid="admin-messaging-pane-close"
            @click="$emit('close')"
          />
        </template>
        <template #toolbar>
          <PanelTabs v-model="tab" :tabs="tabs" test-id="admin-messaging-pane" />
        </template>
      </CPageHeader>

      <CNotice v-if="room.deletedAt" tone="negative" data-testid="admin-messaging-pane-deleted">
        {{ $t('system.messaging.pane.deleted', { when: formatDate(room.deletedAt, locale) }) }}
      </CNotice>

      <!-- People: roles and removal in a room; a private conversation's are fixed -->
      <CPanel v-if="tab === 'people'" flush data-testid="admin-messaging-pane-people">
        <CNotice
          v-if="!room.owned && !room.deletedAt"
          tone="attention"
          icon="pi pi-lock"
          class="m-3"
          data-testid="admin-messaging-pane-no-owner"
        >
          {{ $t('system.messaging.pane.noOwner') }}
        </CNotice>
        <p
          v-if="private_"
          class="mx-3 mt-3 text-description whitespace-normal break-words"
          data-testid="admin-messaging-pane-fixed"
        >
          {{ $t('system.messaging.pane.privateFixed') }}
        </p>
        <ul class="flex flex-col">
          <li
            v-for="m in room.members"
            :key="m.userID"
            class="flex items-center gap-2 px-3 py-2 border-t border-surface first:border-t-0"
            :data-testid="`admin-messaging-member-${m.userID}`"
          >
            <div class="flex-1 min-w-0 flex flex-col">
              <CUserAvatar :user-i-d="String(m.userID)" :name="m.name" with-name size="sm" />
              <span class="text-caption ms-9 whitespace-normal break-words">
                <template v-if="m.inactive">{{ $t('system.messaging.pane.inactive') }}</template>
                <template v-else-if="m.lastReadAt">
                  {{
                    $t('system.messaging.pane.lastRead', {
                      when: relativeTime(m.lastReadAt, locale),
                    })
                  }}
                </template>
              </span>
            </div>
            <template v-if="editable">
              <CInputSelect
                :model-value="m.role"
                :options="roleOptions"
                option-label="label"
                option-value="value"
                class="w-36 shrink-0"
                :input-id="`admin-messaging-role-${m.userID}`"
                :data-testid="`admin-messaging-role-${m.userID}`"
                @update:model-value="setRole(m, $event)"
              />
              <Button
                v-tooltip.bottom="$t('system.messaging.pane.remove')"
                :aria-label="$t('system.messaging.pane.remove')"
                icon="pi pi-user-minus"
                severity="secondary"
                variant="text"
                rounded
                size="small"
                :data-testid="`admin-messaging-remove-${m.userID}`"
                @click="remove(m)"
              />
            </template>
          </li>
        </ul>
        <div v-if="editable" class="flex items-center gap-2 border-t border-surface p-3">
          <CInputUser
            v-model="adding"
            class="flex-1 min-w-0"
            :placeholder="$t('system.messaging.pane.addPlaceholder')"
            data-testid="admin-messaging-add-person"
          />
          <Button
            :label="$t('system.messaging.pane.add')"
            icon="pi pi-user-plus"
            size="small"
            :disabled="!adding"
            data-testid="admin-messaging-add"
            @click="add"
          />
        </div>
      </CPanel>

      <!-- Details: a room's name, topic and tile -->
      <CPanel v-else-if="tab === 'details'" data-testid="admin-messaging-pane-details">
        <div class="flex flex-col gap-4">
          <CFormGroup
            :label="$t('system.messaging.pane.name')"
            input-id="admin-messaging-room-name"
          >
            <InputText
              id="admin-messaging-room-name"
              v-model="draft.name"
              class="w-full"
              maxlength="200"
              data-testid="admin-messaging-room-name-input"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('system.messaging.pane.topic')"
            input-id="admin-messaging-room-topic"
          >
            <Textarea
              id="admin-messaging-room-topic"
              v-model="draft.topic"
              class="w-full"
              rows="3"
              maxlength="500"
              auto-resize
            />
          </CFormGroup>
          <CItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :none-icon-label="$t('messaging.tile.noIcon')"
            :none-color-label="$t('messaging.tile.noColor')"
            test-id="admin-messaging-room-tile"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />
        </div>
      </CPanel>

      <!-- Assistant: who answers @Human here, where rooms may choose -->
      <CPanel v-else-if="tab === 'assistant'" data-testid="admin-messaging-pane-assistant">
        <div class="flex flex-col gap-4">
          <CFormGroup
            :label="$t('system.messaging.pane.assistant.agent')"
            input-id="admin-messaging-room-agent"
          >
            <CInputSelect
              v-model="draft.agentID"
              input-id="admin-messaging-room-agent"
              :options="agentOptions"
              option-label="label"
              option-value="value"
            />
          </CFormGroup>
          <CInputToggleCard
            v-model="draft.ownContext"
            :label="$t('system.messaging.pane.assistant.own.label')"
            :description="$t('system.messaging.pane.assistant.own.description')"
          />
          <CFormGroup
            v-if="draft.ownContext"
            :label="$t('system.messaging.pane.assistant.count')"
            input-id="admin-messaging-room-context"
          >
            <InputNumber
              v-model="draft.contextMessages"
              input-id="admin-messaging-room-context"
              :min="0"
              :max="100"
              show-buttons
            />
          </CFormGroup>
        </div>
      </CPanel>

      <!-- History: what was done to the conversation, as the event log keeps it -->
      <CPanel v-else-if="tab === 'history'" flush data-testid="admin-messaging-pane-history">
        <CLoadingState v-if="history === null" />
        <p v-else-if="!history.length" class="p-3 text-muted-color">
          {{ $t('system.messaging.pane.history.none') }}
        </p>
        <ul v-else class="flex flex-col">
          <li
            v-for="e in history"
            :key="e.actionID"
            class="px-3 py-2 border-t border-surface first:border-t-0 flex flex-col"
          >
            <span class="text-sm whitespace-normal break-words">{{ e.description }}</span>
            <span class="text-caption">
              <CUserAvatar
                :user-i-d="String(e.actorID || '')"
                with-name
                size="xs"
                class="inline-flex"
              />
              · {{ formatStamp(e.timestamp, locale) }}
            </span>
          </li>
        </ul>
        <div class="border-t border-surface p-3">
          <Button
            :label="$t('system.messaging.pane.history.open')"
            icon="pi pi-external-link"
            severity="secondary"
            size="small"
            outlined
            data-testid="admin-messaging-pane-history-open"
            @click="$emit('history', room)"
          />
        </div>
      </CPanel>

      <p v-if="error" class="text-sm text-red-600 whitespace-normal break-words" role="alert">
        {{ error }}
      </p>
    </template>
  </aside>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useUserStore } from '@planetcrust/human-vue'
import PanelTabs from '../../../../project/components/shared/PanelTabs.vue'
import { formatDate, formatStamp, relativeTime } from '../../../../project/utils/time'
import { conversationTitle, isPrivate } from './rooms'

// One room or private conversation as whoever manages every room sees it,
// beside the list: its people with their roles, a room's name, topic, tile
// and assistant, and what was done to it. Changes to people apply at once;
// details and assistant wait for Save. Never what anyone wrote.
const {
  CErrorState,
  CInputSelect,
  CInputToggleCard,
  CInputUser,
  CItemMenu,
  CItemTileInput,
  CLoadingState,
  CMessagingRoomTile,
  CNotice,
  CPageHeader,
  CPanel,
  CUserAvatar,
} = components

const props = defineProps({ id: { type: String, required: true } })
const emit = defineEmits(['close', 'changed', 'history', 'delete', 'restore', 'purge'])

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const users = useUserStore()

const room = ref(null)
const failed = ref('')
const error = ref('')
const tab = ref('people')
const adding = ref(null)
const saving = ref(false)
const history = ref(null)
const agents = ref([])

const draft = reactive({
  name: '',
  topic: '',
  icon: '',
  color: '',
  agentID: '',
  ownContext: false,
  contextMessages: 20,
})

const private_ = computed(() => isPrivate(room.value))
const editable = computed(() => !!room.value && !private_.value && !room.value.deletedAt)
const title = computed(() =>
  conversationTitle(
    room.value,
    id => users.findByID(id),
    locale.value,
    t('system.messaging.rooms.private'),
  ),
)
const subtitle = computed(() => {
  const r = room.value
  if (!r) return ''
  const kind = t(`system.messaging.rooms.kinds.${r.kind}`)
  const people = t('system.messaging.pane.people', { count: r.members.length }, r.members.length)
  return `${kind} · ${people}`
})

const tabs = computed(() => {
  const out = [{ key: 'people', label: t('system.messaging.pane.tabs.people') }]
  if (editable.value) out.push({ key: 'details', label: t('system.messaging.pane.tabs.details') })
  if (editable.value && room.value.assistantChoice) {
    out.push({ key: 'assistant', label: t('system.messaging.pane.tabs.assistant') })
  }
  out.push({ key: 'history', label: t('system.messaging.pane.tabs.history') })
  return out
})

const roleOptions = computed(() =>
  ['owner', 'moderator', 'member'].map(value => ({
    value,
    label: t(`system.messaging.pane.roles.${value}`),
  })),
)

const SHIPPED = ''
const agentOptions = computed(() => [
  { value: SHIPPED, label: t('system.messaging.pane.assistant.instance') },
  ...agents.value.map(a => ({
    value: String(a.agentID),
    label: a.meta?.short || a.handle || String(a.agentID),
  })),
])

const menu = computed(() => {
  const r = room.value
  if (!r) return []
  const items = [
    {
      label: t('system.messaging.rooms.actions.history'),
      icon: 'pi pi-history',
      run: () => emit('history', r),
    },
  ]
  if (r.deletedAt) {
    items.push(
      {
        label: t('system.messaging.rooms.actions.restore'),
        icon: 'pi pi-replay',
        run: () => emit('restore', r),
      },
      {
        label: t('system.messaging.rooms.actions.purge'),
        icon: 'pi pi-trash',
        danger: true,
        run: () => emit('purge', r),
      },
    )
  } else {
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      danger: true,
      run: () => emit('delete', r),
    })
  }
  return items
})

// The form as the room holds it.
function fromRoom(r) {
  const a = r.meta?.assistant || {}
  Object.assign(draft, {
    name: r.name || '',
    topic: r.meta?.topic || '',
    icon: r.meta?.icon || '',
    color: r.meta?.color || '',
    agentID: a.agentID ? String(a.agentID) : SHIPPED,
    ownContext: !!a.ownContext,
    contextMessages: a.ownContext ? Number(a.contextMessages || 0) : 20,
  })
}

const detailsDirty = computed(() => {
  const r = room.value
  if (!r) return false
  return (
    draft.name !== (r.name || '') ||
    draft.topic !== (r.meta?.topic || '') ||
    draft.icon !== (r.meta?.icon || '') ||
    draft.color !== (r.meta?.color || '')
  )
})
const assistantDirty = computed(() => {
  const a = room.value?.meta?.assistant || {}
  return (
    draft.agentID !== (a.agentID ? String(a.agentID) : SHIPPED) ||
    draft.ownContext !== !!a.ownContext ||
    (draft.ownContext && Number(draft.contextMessages) !== Number(a.contextMessages || 0))
  )
})
const savable = computed(() => tab.value === 'details' || tab.value === 'assistant')
const dirty = computed(() => (tab.value === 'details' ? detailsDirty.value : assistantDirty.value))

function took(r) {
  room.value = r
  fromRoom(r)
  error.value = ''
  users.resolveUsers(r.members.map(m => String(m.userID))).catch(() => {})
  emit('changed', r)
}

function failure(e) {
  error.value = String(e?.message || e || '')
}

async function load() {
  try {
    const r = await $SystemAPI.chatAdminRoomRead({ roomID: props.id })
    await users.resolveUsers(r.members.map(m => String(m.userID))).catch(() => {})
    room.value = r
    fromRoom(r)
  } catch (e) {
    failed.value = String(e?.message || '')
  }
}

async function setRole(m, role) {
  if (!role || role === m.role) return
  try {
    took(await $SystemAPI.chatAdminMemberRole({ roomID: props.id, userID: m.userID, role }))
  } catch (e) {
    failure(e)
  }
}

async function remove(m) {
  try {
    took(await $SystemAPI.chatAdminMemberRemove({ roomID: props.id, userID: m.userID }))
  } catch (e) {
    failure(e)
  }
}

async function add() {
  const userID = adding.value?.userID || adding.value
  if (!userID) return
  try {
    took(await $SystemAPI.chatAdminMemberAdd({ roomID: props.id, userID: String(userID) }))
    adding.value = null
  } catch (e) {
    failure(e)
  }
}

async function save() {
  saving.value = true
  try {
    if (tab.value === 'details') {
      took(
        await $SystemAPI.chatAdminRoomUpdate({
          roomID: props.id,
          name: draft.name,
          topic: draft.topic,
          icon: draft.icon,
          color: draft.color,
        }),
      )
    } else {
      took(
        await $SystemAPI.chatAdminRoomAssistant({
          roomID: props.id,
          agentID: draft.agentID || '0',
          ownContext: draft.ownContext,
          contextMessages: draft.ownContext ? Number(draft.contextMessages || 0) : 0,
        }),
      )
    }
  } catch (e) {
    failure(e)
  } finally {
    saving.value = false
  }
}

watch(tab, async t => {
  if (t === 'history' && history.value === null) {
    try {
      const res = await $SystemAPI.actionlogList({
        resource: `corteza::system:chat-room/${props.id}`,
        limit: 20,
      })
      history.value = res?.set || []
      users
        .resolveUsers(history.value.map(e => String(e.actorID || '')).filter(Boolean))
        .catch(() => {})
    } catch {
      history.value = []
    }
  }
  if (t === 'assistant' && !agents.value.length) {
    const res = await $SystemAPI.agentList({ limit: 200 }).catch(() => ({ set: [] }))
    agents.value = (res?.set || []).filter(
      a =>
        a.status === 'active' &&
        !a.deletedAt &&
        !Number(a.projectID || 0) &&
        a.meta?.system !== 'human_assistant',
    )
  }
})

onMounted(load)
defineExpose({ room })
</script>
